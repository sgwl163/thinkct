package sys

import (
	"fmt"
	"os"
	"syscall"
)

func outputDirIdentity(path string) (string, error) {
	var stat syscall.Stat_t
	if err := syscall.Lstat(path, &stat); err != nil {
		return "", err
	}
	if stat.Mode&syscall.S_IFMT != syscall.S_IFDIR {
		return "", os.ErrInvalid
	}
	return fmt.Sprintf("darwin:%x:%x:%x:%x", stat.Dev, stat.Ino, stat.Birthtimespec.Sec, stat.Birthtimespec.Nsec), nil
}
