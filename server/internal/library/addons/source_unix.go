//go:build unix

package addons

import (
	"os"
	"syscall"
)

func sourceReparse(os.FileInfo) bool { return false }
func singleSourceLink(_ *os.File, info os.FileInfo) bool {
	return info.Sys().(*syscall.Stat_t).Nlink == 1
}
