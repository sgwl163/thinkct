package addons

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

var sourceMu sync.Mutex

type sourceHashes map[string]string

type SourceRemovalItem struct {
	Path string `json:"path"`
}

type SourceRemovalPlan struct {
	Digest string              `json:"digest"`
	Items  []SourceRemovalItem `json:"items"`
}

type pendingSourceDeletion struct {
	Digest string              `json:"digest"`
	Items  []SourceRemovalItem `json:"items"`
}

func sourceName(name string) error {
	if !identifier.MatchString(name) || token.Lookup(name).IsKeyword() || strings.EqualFold(name, "modules") || !filepath.IsLocal(name) {
		return fmt.Errorf("invalid addon name %q", name)
	}
	return nil
}
func sourceRoots(name string) []string {
	return []string{"addons/" + name, "addons/modules/" + name + ".go", "../web/src/api/addons/" + name, "../web/src/views/addons/" + name, "resource/addons/" + name}
}
func sourceRecord(name string) string  { return "addons/.sources/" + name + ".json" }
func sourcePending(name string) string { return sourceRecord(name) + ".pending" }
func sourceHash(b []byte) string       { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func (h sourceHashes) bytes() []byte   { b, _ := json.Marshal(h); return b }

// RebuiltSource 仅用于已删除的安装记录。返回新源码信息及当前进程能否安装它。
func RebuiltSource(name string) (*Skeleton, bool) {
	compiled, _ := Inventory(name)
	var built time.Time
	if exe, err := os.Executable(); err == nil {
		if info, err := os.Stat(exe); err == nil {
			built = info.ModTime()
		}
	}
	return rebuiltSource(name, compiled, built)
}

func rebuiltSource(name string, compiled Manifest, built time.Time) (*Skeleton, bool) {
	sourceMu.Lock()
	defer sourceMu.Unlock()
	if sourceName(name) != nil {
		return nil, false
	}
	if _, err := sourceStat(sourcePending(name)); !errors.Is(err, os.ErrNotExist) {
		return nil, false
	}
	roots := sourceRoots(name)
	registration, err := sourceStat(roots[1])
	if err != nil || !registration.Mode().IsRegular() {
		return nil, false
	}
	record, err := readSource(sourceRecord(name))
	var hashes sourceHashes
	if err != nil || json.Unmarshal(record, &hashes) != nil || hashes[roots[0]+"/main.go"] == "" || checkSource(roots[1], hashes[roots[1]]) != nil {
		return nil, false
	}
	path := roots[0] + "/addon.json"
	data, err := readSourceLimited(path, 16<<20)
	var disk Manifest
	if err != nil || sourceHash(data) != hashes[path] || json.Unmarshal(data, &disk) != nil || !disk.Independent(name) {
		return nil, false
	}
	// 注册文件最后生成，同版本重建也必须先重新编译。
	compiled.RootPath = ""
	disk.RootPath = ""
	a, _ := json.Marshal(compiled)
	b, _ := json.Marshal(disk)
	return &disk.Skeleton, built.After(registration.ModTime()) && string(a) == string(b)
}

// SourcePlan retains the build inventory API used by generators and tests.
// Removal previews use RemovalSourcePlan, which lists every file to be deleted.
func SourcePlan(name string) ([]string, string, error) {
	sourceMu.Lock()
	defer sourceMu.Unlock()
	inventory, _, err := inspectSources(name, true)
	if err != nil {
		return nil, "", err
	}
	paths := make([]string, 0, len(inventory))
	for path := range inventory {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	return paths, sourceHash(inventory.bytes()), nil
}

// RemovalSourcePlan lists every file under the plugin's source roots for full removal.
func RemovalSourcePlan(name string) (SourceRemovalPlan, error) {
	sourceMu.Lock()
	defer sourceMu.Unlock()
	return removalSourcePlanLocked(name)
}

func removalSourcePlanLocked(name string) (SourceRemovalPlan, error) {
	if err := sourceName(name); err != nil {
		return SourceRemovalPlan{}, err
	}
	if data, err := readSource(sourcePending(name)); err == nil {
		var saved pendingSourceDeletion
		if json.Unmarshal(data, &saved) != nil || saved.Digest == "" || sourceHash(sourcePlanBytes(saved.Items)) != saved.Digest {
			return SourceRemovalPlan{}, fmt.Errorf("invalid pending source deletion")
		}
		return SourceRemovalPlan{Digest: saved.Digest, Items: saved.Items}, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return SourceRemovalPlan{}, err
	}

	plan := SourceRemovalPlan{Items: make([]SourceRemovalItem, 0)}
	roots := sourceRoots(name)
	for _, root := range roots {
		if root == roots[1] {
			if _, err := sourceStat(root); errors.Is(err, os.ErrNotExist) {
				continue
			} else if err != nil {
				return SourceRemovalPlan{}, err
			}
			plan.Items = append(plan.Items, SourceRemovalItem{Path: root})
			continue
		}
		err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
			if errors.Is(walkErr, os.ErrNotExist) {
				return filepath.SkipAll
			}
			if walkErr != nil {
				return walkErr
			}
			if path == root {
				return nil
			}
			if entry.IsDir() {
				_, err := sourceStat(path)
				return err
			}
			plan.Items = append(plan.Items, SourceRemovalItem{Path: filepath.ToSlash(path)})
			return nil
		})
		if err != nil {
			return SourceRemovalPlan{}, err
		}
	}
	sort.Slice(plan.Items, func(i, j int) bool { return plan.Items[i].Path < plan.Items[j].Path })
	plan.Digest = sourceHash(sourcePlanBytes(plan.Items))
	return plan, nil
}

func sourcePlanBytes(items []SourceRemovalItem) []byte {
	b, _ := json.Marshal(items)
	return b
}

func inspectSources(name string, allowChanges ...bool) (sourceHashes, bool, error) {
	allowSourceChanges := len(allowChanges) > 0 && allowChanges[0]
	if err := sourceName(name); err != nil {
		return nil, false, err
	}
	roots := sourceRoots(name)
	_, err := readSource(sourcePending(name))
	resume := err == nil
	if !resume && !errors.Is(err, os.ErrNotExist) {
		return nil, false, err
	}
	record, err := readSource(sourceRecord(name))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, false, err
	}
	if resume {
		return nil, false, fmt.Errorf("plugin source deletion is pending")
	}
	h := sourceHashes{}
	if record == nil {
		// Legacy builds have no trusted inventory. Accept only a complete exact match
		// against a known template generation; never derive trust from disk contents.
		data, err := readSource(roots[0] + "/addon.json")
		if err != nil {
			return nil, false, err
		}
		var m Manifest
		if err = json.Unmarshal(data, &m); err != nil {
			return nil, false, err
		}
		if err = m.Validate(name); err != nil {
			return nil, false, err
		}
		_, pubErr := sourceStat(roots[4] + "/public/default")
		_, viewErr := sourceStat(roots[4] + "/template/home/index.html")
		var matchErrors []string
		for _, templateDir := range []string{"resource/generate/default/addon", "resource/generate/legacy/addon-v1"} {
			outputs, renderErr := renderSources(m.Skeleton, templateDir, pubErr == nil, viewErr == nil)
			if renderErr != nil {
				matchErrors = append(matchErrors, renderErr.Error())
				continue
			}
			candidate := sourceHashes{}
			for path, contents := range outputs {
				candidate[path] = sourceHash(contents)
			}
			if verifyErr := validateSourceInventory(name, roots, candidate); verifyErr == nil {
				return candidate, false, nil
			} else {
				matchErrors = append(matchErrors, verifyErr.Error())
			}
		}
		return nil, false, fmt.Errorf("legacy addon sources do not match a known template version: %s", strings.Join(matchErrors, "; "))
	} else if err := json.Unmarshal(record, &h); err != nil || h == nil {
		return nil, false, fmt.Errorf("invalid source record")
	}
	if err := validateSourceRecord(name, roots, h); err != nil {
		return nil, false, err
	}
	if allowSourceChanges {
		if resume {
			if record != nil {
				var original sourceHashes
				if json.Unmarshal(record, &original) != nil || !sameSourceInventory(original, h) {
					return nil, false, fmt.Errorf("conflicting source records")
				}
			}
			return h, true, nil
		}
		if h[roots[0]+"/addon.json"] == "" || h[roots[1]] != sourceHash([]byte(strings.ReplaceAll(importModules, "@{.name}", name))) {
			return nil, false, fmt.Errorf("missing addon identity or nonstandard module import")
		}
		if _, err := h.directories(roots); err != nil {
			return nil, false, err
		}
		for _, root := range roots {
			info, err := sourceStat(root)
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			if err != nil || info.IsDir() != (root != roots[1]) || sourceReparse(info) {
				return nil, false, fmt.Errorf("unsafe source root %s", root)
			}
		}
	} else if err := validateSourceTree(name, roots, h, resume); err != nil {
		return nil, false, err
	}
	if err := checkSourceReferences(name, roots); err != nil {
		return nil, false, err
	}
	return h, resume, nil
}

func validateSourceRecord(name string, roots []string, inventory sourceHashes) error {
	if inventory[roots[0]+"/addon.json"] == "" || inventory[roots[1]] != sourceHash([]byte(strings.ReplaceAll(importModules, "@{.name}", name))) {
		return fmt.Errorf("missing addon identity or nonstandard module import")
	}
	for path, hash := range inventory {
		decoded, err := hex.DecodeString(hash)
		if err != nil || len(decoded) != sha256.Size {
			return fmt.Errorf("invalid source hash for %s", path)
		}
	}
	_, err := inventory.directories(roots)
	return err
}

func sameSourceInventory(a, b sourceHashes) bool {
	if len(a) != len(b) {
		return false
	}
	for path, hash := range a {
		if b[path] != hash {
			return false
		}
	}
	return true
}

func validateSourceInventory(name string, roots []string, h sourceHashes) error {
	if h[roots[0]+"/addon.json"] == "" || h[roots[1]] != sourceHash([]byte(strings.ReplaceAll(importModules, "@{.name}", name))) {
		return fmt.Errorf("missing addon identity or nonstandard module import")
	}
	dirs, err := h.directories(roots)
	if err != nil {
		return err
	}
	for _, root := range roots {
		info, err := sourceStat(root)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil || info.IsDir() != (root != roots[1]) {
			return fmt.Errorf("unsafe source root %s", root)
		}
		if root == roots[1] {
			if _, err := readSource(root); err != nil {
				return err
			}
			continue
		}
		err = filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			path = filepath.ToSlash(path)
			if d.IsDir() {
				if !dirs[path] {
					return fmt.Errorf("unowned directory %s", path)
				}
				_, err := sourceStat(path)
				return err
			}
			_, err := readSource(path)
			return err
		})
		if err != nil {
			return err
		}
	}
	return checkSourceReferences(name, roots)
}

func validateSourceTree(name string, roots []string, h sourceHashes, resume bool) error {
	if h[roots[0]+"/addon.json"] == "" || h[roots[1]] != sourceHash([]byte(strings.ReplaceAll(importModules, "@{.name}", name))) {
		return fmt.Errorf("missing addon identity or nonstandard module import")
	}
	dirs, err := h.directories(roots)
	if err != nil {
		return err
	}
	seen := 0
	for _, root := range roots {
		info, err := sourceStat(root)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if info.IsDir() != (root != roots[1]) {
			return fmt.Errorf("unexpected source type %s", root)
		}
		err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			path = filepath.ToSlash(path)
			if d.IsDir() {
				if !dirs[path] {
					return fmt.Errorf("unowned directory %s", path)
				}
				_, err = sourceStat(path)
				return err
			}
			if h[path] == "" {
				return fmt.Errorf("unowned source %s", path)
			}
			if err := checkSource(path, h[path]); err != nil {
				return err
			}
			seen++
			return nil
		})
		if err != nil {
			return err
		}
	}
	if !resume && seen != len(h) {
		return fmt.Errorf("missing generated sources for %s", name)
	}
	return checkSourceReferences(name, roots)
}

func checkSource(path, hash string) error {
	data, err := readSource(path)
	if err != nil {
		return err
	}
	if sourceHash(data) != hash {
		return fmt.Errorf("modified source %s", path)
	}
	return nil
}

// Never take directory boundaries from a record, even when resuming.
func (h sourceHashes) directories(roots []string) (map[string]bool, error) {
	dirs := map[string]bool{}
	for path := range h {
		if path == roots[1] {
			continue
		}
		found := false
		for i, root := range roots {
			rel, ok := strings.CutPrefix(path, root+"/")
			if !ok || i == 1 {
				continue
			}
			if rel == "." || !fs.ValidPath(rel) || strings.ContainsAny(rel, "\\:") || !filepath.IsLocal(rel) {
				break
			}
			for dir := filepath.ToSlash(filepath.Dir(path)); ; dir = filepath.ToSlash(filepath.Dir(dir)) {
				dirs[dir] = true
				if dir == root {
					break
				}
			}
			found = true
			break
		}
		if !found {
			return nil, fmt.Errorf("invalid source path %s", path)
		}
	}
	return dirs, nil
}

// RemoveSources removes the plugin sources listed by the approved digest.
// Retry with the same digest after fixing an interruption.
func RemoveSources(name, digest string) error {
	if err := StageSourceDeletion(name, digest); err != nil {
		return err
	}
	return FinishSourceDeletion(name, digest)
}

// Keep the pending file until the database commit succeeds so interrupted deletes can resume.
func StageSourceDeletion(name, digest string) error {
	sourceMu.Lock()
	defer sourceMu.Unlock()
	plan, err := removalSourcePlanLocked(name)
	if err != nil {
		return err
	}
	if digest != plan.Digest {
		return fmt.Errorf("source approval digest mismatch")
	}
	pending := sourcePending(name)
	if _, err = sourceStat(pending); errors.Is(err, os.ErrNotExist) {
		saved := pendingSourceDeletion{Digest: plan.Digest, Items: plan.Items}
		data, _ := json.Marshal(saved)
		if err = createSource(pending, data, 0600); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}
	for _, root := range sourceRoots(name) {
		if _, err = sourceStat(root); errors.Is(err, os.ErrNotExist) {
			continue
		} else if err != nil {
			return err
		}
		if err = os.RemoveAll(root); err != nil {
			return err
		}
	}
	if err = os.Remove(sourceRecord(name)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func FinishSourceDeletion(name, digest string) error {
	sourceMu.Lock()
	defer sourceMu.Unlock()
	if err := sourceName(name); err != nil {
		return err
	}
	pending, err := readSource(sourcePending(name))
	if err != nil {
		return err
	}
	var saved pendingSourceDeletion
	if json.Unmarshal(pending, &saved) != nil || saved.Digest != digest || sourceHash(sourcePlanBytes(saved.Items)) != digest {
		return fmt.Errorf("invalid pending source deletion")
	}
	return os.Remove(sourcePending(name))
}
func unlinkSource(path string) error {
	parent, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer parent.Close()
	return parent.Remove(filepath.Base(path))
}
