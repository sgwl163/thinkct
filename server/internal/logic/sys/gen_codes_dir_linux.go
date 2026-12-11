package sys

import (
	"errors"
	"fmt"
	"golang.org/x/sys/unix"
	"os"
)

// Birth time distinguishes recycled inodes. Filesystems without it are left unmanaged.
func outputDirIdentity(path string) (string, error) {
	var stat unix.Statx_t
	const fields = unix.STATX_TYPE | unix.STATX_INO | unix.STATX_BTIME
	err := unix.Statx(unix.AT_FDCWD, path, unix.AT_SYMLINK_NOFOLLOW, fields, &stat)
	if errors.Is(err, unix.ENOSYS) || errors.Is(err, unix.EOPNOTSUPP) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if stat.Mask&fields != fields {
		return "", nil
	}
	if stat.Mode&unix.S_IFMT != unix.S_IFDIR {
		return "", os.ErrInvalid
	}
	return fmt.Sprintf("linux:%x:%x:%x:%x:%x", stat.Dev_major, stat.Dev_minor, stat.Ino, stat.Btime.Sec, stat.Btime.Nsec), nil
}
