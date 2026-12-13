package sys

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"hotgo/internal/consts"
	"hotgo/internal/model/input/sysin"
)

// 调用方持有项目生成锁。每次发布独立提交，service 或菜单失败后仍可清理文件。
type buildArtifact struct {
	AttemptAt   time.Time `json:"attemptAt"`          // 同次生成使用相同的 UTC 时间标识
	Hash        string    `json:"sha256,omitempty"`   // 空摘要表示跳过或覆盖的既有文件
	Previous    string    `json:"previous,omitempty"` // 原子替换中断时旧版本仍属于该配置
	Stage       string    `json:"stage,omitempty"`    // 首次创建通过同目录硬链接发布，用文件身份恢复中断的创建
	LogicScope  *string   `json:"logicScope,omitempty"`
	MenuPending bool      `json:"menuPending,omitempty"`
}
type buildArtifactManifest struct {
	Version int                      `json:"version"`
	ID      int64                    `json:"id"`
	Files   map[string]buildArtifact `json:"files"`
	Dirs    map[string]string        `json:"directories,omitempty"`
	attempt time.Time
	present bool
}
type buildArtifactInspection struct {
	Manifest, HasMenuSQL      bool
	Owned, Missing, Protected int
	ModifiedFiles             []sysin.GenCodesModifiedFile
	LogicScopes               []string
}

func checkArtifactPath(path string) error { return checkArtifactType(path, false) }

func checkArtifactType(path string, directory bool) error {
	// 包括已存在的父目录，防止链接将原本合法的相对路径指向项目外。
	for p := path; ; p = filepath.Dir(p) {
		info, err := os.Lstat(p)
		if err == nil && (info.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0 || (p == path && !directory && !info.Mode().IsRegular()) || ((p != path || directory) && !info.IsDir())) {
			return gerror.Newf("生成路径不是普通文件或目录：%s", p)
		}
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		if filepath.Dir(p) == p {
			return nil
		}
	}
}

var artifactRoots = []string{"api", "internal/controller", "internal/logic", "internal/model/input", "internal/router", "addons", "storage/data/generate", "../web/src/api", "../web/src/views"}

func artifactKey(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	server, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for _, dir := range artifactRoots {
		root := filepath.Join(server, dir)
		rel, err := filepath.Rel(root, abs)
		if err != nil || rel == "." || !filepath.IsLocal(rel) {
			continue
		}
		if err = checkArtifactPath(abs); err != nil {
			return "", err
		}
		return filepath.ToSlash(filepath.Join(dir, rel)), nil
	}
	return "", gerror.Newf("文件超出允许的生成目录：%s", path)
}

// 根本身和仓库父目录属于共享基础设施。只有根以下的实际创建者可登记目录。
func outputDirKey(path string) (string, string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", "", err
	}
	for _, root := range append(slices.Clone(artifactRoots), "internal/service") {
		base, err := filepath.Abs(root)
		if err != nil {
			return "", "", err
		}
		rel, err := filepath.Rel(base, abs)
		if err == nil && filepath.IsLocal(rel) {
			return root, filepath.ToSlash(filepath.Join(root, rel)), nil
		}
	}
	return "", "", gerror.Newf("目录超出允许的生成范围：%s", path)
}

func (m *buildArtifactManifest) ensureOutputDir(path string) error {
	root, key, err := outputDirKey(path)
	if err != nil {
		return err
	}
	abs, err := filepath.Abs(key)
	if err != nil {
		return err
	}
	if err = checkArtifactType(abs, true); err != nil {
		return err
	}
	if _, err = os.Lstat(abs); err == nil {
		return nil
	} else if !os.IsNotExist(err) {
		return err
	}
	if key == root {
		// Shared roots retain their original creation behavior and are never claimed.
		return os.MkdirAll(abs, 0755)
	}
	if err = m.ensureOutputDir(filepath.Dir(abs)); err != nil {
		return err
	}
	if err = os.Mkdir(abs, 0755); os.IsExist(err) {
		return checkArtifactType(abs, true)
	} else if err != nil {
		return err
	}
	created, err := os.Lstat(abs)
	if err != nil {
		return err
	}
	identity, err := outputDirIdentity(abs)
	if err != nil {
		return errors.Join(err, rollbackCreatedDir(abs, created))
	}
	verified, err := os.Lstat(abs)
	if err != nil {
		return errors.Join(err, rollbackCreatedDir(abs, created))
	}
	if !os.SameFile(created, verified) {
		return gerror.Newf("新建生成目录在记录前已被替换：%s", abs)
	}
	if identity == "" {
		return nil
	}
	if m.Dirs == nil {
		m.Dirs = make(map[string]string)
	}
	previous, known := m.Dirs[key]
	m.Dirs[key] = identity
	if err = m.save(); err != nil {
		if known {
			m.Dirs[key] = previous
		} else {
			delete(m.Dirs, key)
		}
		return errors.Join(err, rollbackCreatedDir(abs, created))
	}
	return nil
}

func rollbackCreatedDir(path string, created os.FileInfo) error {
	if err := checkArtifactType(path, true); err != nil {
		return err
	}
	current, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if !created.IsDir() || !os.SameFile(created, current) {
		return nil
	}
	err = syscall.Rmdir(path)
	if os.IsNotExist(err) || os.IsExist(err) || err == syscall.ENOTEMPTY {
		return nil
	}
	return err
}

func (m *buildArtifactManifest) checkRecordedDirs(path string) error {
	return m.checkDirectoryIdentities(path, false)
}

// Recursive service staging also reads recorded directories below the source and destination.
func (m *buildArtifactManifest) checkDirectoryIdentities(path string, includeChildren bool) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	for dir, expected := range m.Dirs {
		owned, err := filepath.Abs(dir)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(owned, abs)
		if err != nil {
			continue
		}
		if !filepath.IsLocal(rel) {
			if !includeChildren {
				continue
			}
			rel, err = filepath.Rel(abs, owned)
			if err != nil || !filepath.IsLocal(rel) {
				continue
			}
		}
		if err = checkArtifactType(owned, true); err != nil {
			return err
		}
		current, err := outputDirIdentity(owned)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		if current != expected {
			return gerror.Newf("生成目录已被替换，请核对后重试：%s", dir)
		}
	}
	return nil
}

func (m *buildArtifactManifest) removeOutputDirs() error {
	keys := make([]string, 0, len(m.Dirs))
	for key := range m.Dirs {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool { return strings.Count(keys[i], "/") > strings.Count(keys[j], "/") })
	for _, key := range keys {
		abs, err := filepath.Abs(key)
		if err != nil {
			return err
		}
		if err = checkArtifactType(abs, true); err != nil {
			return err
		}
		identity, err := outputDirIdentity(abs)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		if identity == "" || identity != m.Dirs[key] {
			continue
		}
		// Rmdir cannot unlink a regular file swapped in after the identity check.
		if err = syscall.Rmdir(abs); err != nil && !os.IsNotExist(err) && !os.IsExist(err) && err != syscall.ENOTEMPTY {
			return err
		}
	}
	return nil
}

func artifactManifestPath(id int64) (string, error) {
	if id <= 0 {
		return "", gerror.New("生成配置 ID 不合法")
	}
	p, err := filepath.Abs(filepath.Join("storage", "data", "gen_codes_artifacts", fmt.Sprintf("%d.json", id)))
	if err != nil {
		return "", err
	}
	return p, checkArtifactPath(p)
}

func loadBuildArtifacts(id int64) (*buildArtifactManifest, error) {
	path, err := artifactManifestPath(id)
	if err != nil {
		return nil, err
	}
	m := &buildArtifactManifest{Version: 1, ID: id, Files: map[string]buildArtifact{}, attempt: time.Now().UTC()}
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return m, nil
	}
	if err != nil {
		return nil, err
	}
	var saved buildArtifactManifest
	if err = json.Unmarshal(b, &saved); err != nil {
		return nil, err
	}
	if saved.Version != 1 || saved.ID != id || saved.Files == nil {
		return nil, gerror.New("生成文件清单不匹配")
	}
	for key, token := range saved.Dirs {
		root, canonical, err := outputDirKey(key)

		if err != nil || canonical != key || key == root || token == "" {
			return nil, gerror.New("生成目录清单不合法")
		}
	}
	saved.present = true
	saved.attempt = m.attempt
	for key, a := range saved.Files {
		k, e := artifactKey(key)
		if e != nil {
			return nil, e
		}
		if k != key {
			return nil, gerror.New("生成文件清单路径不规范")
		}
		if a.Stage != "" && (!strings.HasPrefix(a.Stage, ".hotgo-create-") || filepath.Base(a.Stage) != a.Stage) {
			return nil, gerror.New("暂存文件名不合法")
		}
		if a.LogicScope != nil && !validLogicScope(*a.LogicScope) {
			return nil, gerror.New("服务范围不合法")
		}
	}
	return &saved, nil
}

func validLogicScope(scope string) bool {
	return scope == "" || (filepath.IsLocal(scope) && scope != "." && filepath.Base(scope) == scope && !strings.ContainsAny(scope, "/\\:"))
}

func (m *buildArtifactManifest) save() error {
	path, err := artifactManifestPath(m.ID)
	if err != nil {
		return err
	}
	b, err := json.Marshal(m)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".manifest-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(b); err == nil {
		err = f.Sync()
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	if err = os.Rename(f.Name(), path); err == nil {
		m.present = true
	}
	return err
}

func artifactDigest(path string) (string, error) {
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err = io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// stagedOwner 区分已建立的硬链接与预览后其他进程创建的同名文件，即使内容相同。
func (a buildArtifact) stagedOwner(key string) (bool, error) {
	if a.Stage == "" {
		return true, nil
	}
	stage := filepath.Join(filepath.Dir(key), a.Stage)
	if err := checkArtifactPath(stage); err != nil {
		return false, err
	}
	si, err := os.Stat(stage)
	if err != nil {
		return false, err
	}
	di, err := os.Lstat(key)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return os.SameFile(si, di), nil
}

func (a buildArtifact) state(key string) (string, string, error) {
	if _, err := artifactKey(key); err != nil {
		return "", "", err
	}
	digest, err := artifactDigest(key)
	if err != nil {
		return "", "", err
	}
	if digest == "" {
		return "missing", digest, nil
	}
	if a.Hash == "" {
		return "protected", digest, nil
	}
	ours, err := a.stagedOwner(key)
	if err != nil {
		return "", "", err
	}
	if !ours {
		return "protected", digest, nil
	}
	if digest == a.Hash || digest == a.Previous {
		return "owned", digest, nil
	}
	return "modified", digest, nil
}

func inspectBuildArtifacts(id int64) (buildArtifactInspection, error) {
	m, err := loadBuildArtifacts(id)
	var r buildArtifactInspection
	if err != nil {
		return r, err
	}
	return m.inspect()
}

func (m *buildArtifactManifest) inspect() (buildArtifactInspection, error) {
	r := buildArtifactInspection{Manifest: m.present, ModifiedFiles: []sysin.GenCodesModifiedFile{}}
	for k, a := range m.Files {
		if strings.HasSuffix(k, "_menu.sql") {
			r.HasMenuSQL = true
		}
		if err := m.checkRecordedDirs(k); err != nil {
			return r, err
		}
		state, digest, e := a.state(k)
		if e != nil {
			return r, e
		}
		switch state {
		case "owned":
			r.Owned++
		case "missing":
			if a.Hash != "" {
				r.Missing++
			}
		case "protected":
			r.Protected++
		case "modified":
			r.ModifiedFiles = append(r.ModifiedFiles, sysin.GenCodesModifiedFile{Path: k, SHA256: digest})
		}
		if a.LogicScope != nil && a.Hash != "" && state != "protected" && (state != "missing" || a.Stage == "") && !slices.Contains(r.LogicScopes, *a.LogicScope) {
			r.LogicScopes = append(r.LogicScopes, *a.LogicScope)
		}
	}
	sort.Slice(r.ModifiedFiles, func(i, j int) bool { return r.ModifiedFiles[i].Path < r.ModifiedFiles[j].Path })
	sort.Strings(r.LogicScopes)
	return r, nil
}

func (r buildArtifactInspection) confirmations(files []sysin.GenCodesModifiedFile) (map[string]string, error) {
	if !r.Manifest {
		return nil, gerror.New("缺少产物归属清单，无法自动清理")
	}
	if len(files) != len(r.ModifiedFiles) {
		return nil, gerror.New("修改文件清单不一致，请刷新并重新核对")
	}
	confirmed := make(map[string]string, len(files))
	for _, f := range files {
		if _, exists := confirmed[f.Path]; exists {
			return nil, gerror.New("确认清单中有重复路径，请重新核对")
		}
		confirmed[f.Path] = f.SHA256
	}
	for _, f := range r.ModifiedFiles {
		if confirmed[f.Path] != f.SHA256 {
			return nil, gerror.Newf("修改文件确认已失效，请重新核对：%s", f.Path)
		}
	}
	return confirmed, nil
}

func cleanBuildArtifacts(id int64, files []sysin.GenCodesModifiedFile) error {
	m, err := loadBuildArtifacts(id)
	if err != nil {
		return err
	}
	inspection, err := m.inspect()
	if err != nil {
		return err
	}
	confirmed, err := inspection.confirmations(files)
	if err != nil {
		return err
	}
	for k := range m.Files {
		if err = m.remove(k, confirmed); err != nil {
			return err
		}
	}
	return nil
}

func (m *buildArtifactManifest) remove(key string, confirmed map[string]string) error {
	state, digest, err := m.Files[key].state(key)
	if err != nil {
		return err
	}
	expected, acknowledged := confirmed[key]
	if acknowledged && (state != "modified" || digest != expected) || state == "modified" && !acknowledged {
		return gerror.Newf("清理期间文件已变化，请重新核对：%s", key)
	}
	if state == "owned" || state == "modified" {
		if err = m.checkRecordedDirs(key); err != nil {
			return err
		}
		if err = os.Remove(key); err != nil && (acknowledged || !os.IsNotExist(err)) {
			return err
		}
	}
	return nil
}

func (m *buildArtifactManifest) removeStage(path string) error {
	if err := m.checkRecordedDirs(path); err != nil {
		return err
	}
	if _, _, err := outputDirKey(filepath.Dir(path)); err != nil {
		return err
	}
	if err := checkArtifactType(path, false); err != nil {
		return err
	}
	return os.Remove(path)
}

func finishBuildCleanup(id int64, markWaiting func() error) error {
	m, err := loadBuildArtifacts(id)
	if err != nil {
		return err
	}
	for k, a := range m.Files {
		if a.Stage != "" {
			if err = m.checkRecordedDirs(k); err != nil {
				return err
			}
		}
	}
	for k, a := range m.Files {
		if a.Stage != "" {
			if err = m.removeStage(filepath.Join(filepath.Dir(k), a.Stage)); err != nil && !os.IsNotExist(err) {
				return err
			}
		}
	}
	// File and service cleanup is complete. Persist that phase before removing
	// directories so a retry never needs a deleted service source tree.
	m.Files = map[string]buildArtifact{}
	if err = m.save(); err != nil {
		return err
	}
	if err = m.removeOutputDirs(); err != nil {
		return err
	}
	if err = markWaiting(); err != nil {
		return err
	}
	path, err := artifactManifestPath(id)
	if err != nil {
		return err
	}
	if err = os.Remove(path); os.IsNotExist(err) {
		return nil
	}
	return err
}

// publish 返回本次需要导入的菜单 SQL；中断后使用磁盘上已核对摘要的内容重试。
func (m *buildArtifactManifest) publish(name string, file *sysin.GenFile, scope string) (string, error) {
	if file == nil || file.Meth == consts.GenCodesBuildIgnore {
		return "", nil
	}
	key, err := artifactKey(file.Path)
	if err != nil {
		return "", err
	}
	key = m.existingKey(key)
	if err = m.checkRecordedDirs(key); err != nil {
		return "", err
	}
	a, known := m.Files[key]
	state, _, err := a.state(key)
	if err != nil {
		return "", err
	}
	content := []byte(strings.TrimSpace(file.Content))
	menu := name == "source.sql"
	if file.Meth == consts.GenCodesBuildMethSkip {
		if !known && state != "missing" {
			m.Files[key] = buildArtifact{AttemptAt: m.attempt}
			return "", m.save()
		}
		if menu && a.MenuPending {
			if state != "owned" {
				return "", gerror.New("待导入菜单 SQL 已发生变化")
			}
			data, e := os.ReadFile(key)
			if e != nil {
				return "", e
			}
			if fmt.Sprintf("%x", sha256.Sum256(data)) != a.Hash {
				return "", gerror.New("菜单 SQL 摘要不一致")
			}
			return string(data), nil
		}
		return "", nil
	}
	if !shouldWriteBuildFile(file) {
		return "", nil
	}
	if state == "modified" {
		return "", gerror.Newf("生成后文件已修改：%s", key)
	}
	if file.Meth == consts.GenCodesBuildMethCreate && state != "missing" {
		return "", gerror.Newf("生成目标已存在，请重新预览：%s", key)
	}
	if err = m.checkOtherOwners(key); err != nil {
		return "", err
	}
	if state == "missing" || state == "owned" {
		a.Previous = a.Hash
		a.Hash = fmt.Sprintf("%x", sha256.Sum256(content))
		if name == "logic.go" {
			a.LogicScope = &scope
		}
		a.MenuPending = menu
	} else {
		a = buildArtifact{}
	}
	a.AttemptAt = m.attempt
	if state == "missing" {
		if err = m.ensureOutputDir(filepath.Dir(key)); err != nil {
			return "", err
		}
		stage, e := os.CreateTemp(filepath.Dir(key), ".hotgo-create-*")
		if e != nil {
			return "", e
		}
		if e = stage.Chmod(0644); e == nil {
			_, e = stage.Write(content)
		}
		if closeErr := stage.Close(); e == nil {
			e = closeErr
		}
		if e != nil {
			m.removeStage(stage.Name())
			return "", e
		}
		a.Stage = filepath.Base(stage.Name())
		m.Files[key] = a
		if err = m.save(); err != nil {
			m.removeStage(stage.Name())
			return "", err
		}
		if err = os.Link(stage.Name(), key); err != nil {
			return "", err
		}
		a.Stage = ""
		a.Previous = ""
		m.Files[key] = a
		if err = m.save(); err != nil {
			return "", err
		}
		if err = m.removeStage(stage.Name()); err != nil {
			return "", err
		}
	} else {
		m.Files[key] = a
		if err = m.save(); err != nil {
			return "", err
		}
		if err = m.publishGeneratedFile(key, content); err != nil {
			return "", err
		}
		a.Previous = ""
		m.Files[key] = a
		if err = m.save(); err != nil {
			return "", err
		}
	}
	if menu {
		return string(content), nil
	}
	return "", nil
}

func (m *buildArtifactManifest) checkOtherOwners(key string) error {
	p, err := artifactManifestPath(m.ID)
	if err != nil {
		return err
	}
	entries, err := os.ReadDir(filepath.Dir(p))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, entry := range entries {
		var id int64
		if _, err := fmt.Sscanf(entry.Name(), "%d.json", &id); err != nil || entry.Name() != fmt.Sprintf("%d.json", id) || id == m.ID {
			continue
		}
		other, err := loadBuildArtifacts(id)
		if err != nil {
			return err
		}
		if a := other.Files[other.existingKey(key)]; a.Hash != "" {
			return gerror.Newf("生成文件已有配置 %d 归属：%s", id, key)
		}
	}
	return nil
}

func (m *buildArtifactManifest) existingKey(key string) string {
	if runtime.GOOS == "windows" {
		for p := range m.Files {
			if strings.EqualFold(p, key) {
				return p
			}
		}
	}
	return key
}
