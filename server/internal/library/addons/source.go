package addons

import (
	"crypto/sha256"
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
)

var sourceMu sync.Mutex

type sourceHashes map[string]string

func sourceName(name string) error {
	if !identifier.MatchString(name) || token.Lookup(name).IsKeyword() || strings.EqualFold(name, "modules") || !filepath.IsLocal(name) {
		return fmt.Errorf("invalid addon name %q", name)
	}
	return nil
}
func sourceRoots(name string) []string {
	return []string{"addons/" + name, "addons/modules/" + name + ".go", "../web/src/api/addons/" + name, "../web/src/views/addons/" + name, "resource/addons/" + name}
}
func sourceRecord(name string) string                     { return "addons/.sources/" + name + ".json" }
func sourcePending(name string) string                    { return sourceRecord(name) + ".pending" }
func sourceHash(b []byte) string                          { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func (h sourceHashes) bytes() []byte                      { b, _ := json.Marshal(h); return b }
func writeSourceRecord(path string, h sourceHashes) error { return createSource(path, h.bytes(), 0600) }

// SourcePlan returns sorted paths relative to the server working directory.
// A pending removal retains the original approval digest across retries.
func SourcePlan(name string) (files []string, digest string, err error) {
	sourceMu.Lock()
	defer sourceMu.Unlock()
	h, _, err := inspectSources(name)
	if err != nil {
		return nil, "", err
	}
	for path := range h {
		files = append(files, path)
	}
	sort.Strings(files)
	return files, sourceHash(h.bytes()), nil
}

func inspectSources(name string) (sourceHashes, bool, error) {
	if err := sourceName(name); err != nil {
		return nil, false, err
	}
	roots := sourceRoots(name)
	pending, err := readSource(sourcePending(name))
	resume := err == nil
	if !resume && !errors.Is(err, os.ErrNotExist) {
		return nil, false, err
	}
	record, err := readSource(sourceRecord(name))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, false, err
	}
	if resume && record != nil && string(record) != string(pending) {
		return nil, false, fmt.Errorf("conflicting source records")
	}
	if resume {
		record = pending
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
			if verifyErr := validateSourceTree(name, roots, candidate, false); verifyErr == nil {
				return candidate, false, nil
			} else {
				matchErrors = append(matchErrors, verifyErr.Error())
			}
		}
		return nil, false, fmt.Errorf("legacy addon sources do not match a known template version: %s", strings.Join(matchErrors, "; "))
	} else if json.Unmarshal(record, &h) != nil || string(record) != string(h.bytes()) {
		return nil, false, fmt.Errorf("invalid source record")
	}
	if err := validateSourceTree(name, roots, h, resume); err != nil {
		return nil, false, err
	}
	return h, resume, nil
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

// RemoveSources rechecks the approved inventory before unlinking any files.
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
	h, resume, err := inspectSources(name)
	if err != nil {
		return err
	}
	if digest != sourceHash(h.bytes()) {
		return fmt.Errorf("source approval digest mismatch")
	}
	if !resume {
		if err = writeSourceRecord(sourcePending(name), h); err != nil {
			return err
		}
	}
	roots := sourceRoots(name)
	paths := []string{roots[1]}
	for path := range h {
		if path != roots[1] {
			paths = append(paths, path)
		}
	}
	sort.Strings(paths[1:])
	for _, path := range paths {
		if err = checkSource(path, h[path]); err != nil {
			if resume && errors.Is(err, os.ErrNotExist) {
				continue
			}
			return err
		}
		if err = unlinkSource(path); err != nil {
			return err
		}
	}
	dirs, err := h.directories(roots)
	if err != nil {
		return err
	}
	paths = nil
	for dir := range dirs {
		paths = append(paths, dir)
	}
	sort.Sort(sort.Reverse(sort.StringSlice(paths)))
	for _, dir := range paths {
		info, err := sourceStat(dir)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if !info.IsDir() {
			return fmt.Errorf("replaced directory %s", dir)
		}
		if err = unlinkSource(dir); err != nil {
			return err
		}
	}
	if err = checkSource(sourceRecord(name), digest); err == nil {
		if err = unlinkSource(sourceRecord(name)); err != nil {
			return err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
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
	if err := checkSource(sourcePending(name), digest); err != nil {
		return err
	}
	return unlinkSource(sourcePending(name))
}
func unlinkSource(path string) error {
	parent, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer parent.Close()
	return parent.Remove(filepath.Base(path))
}
