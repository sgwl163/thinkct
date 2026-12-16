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
func openSourceFile(path string) (*os.File, error) {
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
	current, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, err
	}
	if !os.SameFile(info, current) || !singleSourceLink(f, current) {
		f.Close()
		return nil, fmt.Errorf("linked or replaced file %s", path)
	}
	return f, nil
}

func readSourceLimited(path string, limit int64) ([]byte, error) {
	f, err := openSourceFile(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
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
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	if _, err := sourceStat(filepath.Dir(path)); err != nil {
		return err
	}
	if _, err := sourceStat(path); err == nil {
		return writeSourceFile(path, data, mode)
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return writeSourceFile(path, data, mode)
}

func writeSourceFile(path string, data []byte, mode os.FileMode) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	if _, err = f.Write(data); err == nil {
		err = f.Sync()
	}
	return errors.Join(err, f.Close())
}
