package addons

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// Check ancestors first, including those above a missing output directory.
func sourceStat(path string) (os.FileInfo, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	return statAbsolute(abs)
}
func statAbsolute(path string) (os.FileInfo, error) {
	if parent := filepath.Dir(path); parent != path {
		if _, err := statAbsolute(parent); err != nil {
			return nil, err
		}
	}
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if (!info.IsDir() && !info.Mode().IsRegular()) || sourceReparse(info) {
		return nil, fmt.Errorf("unsafe source path %s", path)
	}
	return info, nil
}
func readSource(path string) ([]byte, error) {
	return readSourceLimited(path, -1)
}
func readSourceLimited(path string, limit int64) ([]byte, error) {
	info, err := sourceStat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("expected regular file %s", path)
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	current, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !os.SameFile(info, current) || !singleSourceLink(f, current) {
		return nil, fmt.Errorf("linked or replaced file %s", path)
	}
	if limit < 0 {
		return io.ReadAll(f)
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if int64(len(data)) > limit {
		return nil, errors.New("插件源码超过大小限制")
	}
	return data, err
}
func createSource(path string, data []byte, mode os.FileMode) error {
	if _, err := sourceStat(path); !errors.Is(err, os.ErrNotExist) {
		if err != nil {
			return err
		}
		return fmt.Errorf("source exists: %s", path)
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	if _, err := sourceStat(dir); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	if _, err = f.Write(data); err == nil {
		err = f.Sync()
	}
	return errors.Join(err, f.Close())
}
