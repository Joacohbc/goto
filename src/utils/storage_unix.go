//go:build !windows

package utils

import (
	"fmt"
	"os"
	"syscall"
)

func verifyDirOwnership(info os.FileInfo, dir string) error {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return nil
	}
	if stat.Uid != uint32(os.Getuid()) {
		return fmt.Errorf("%s is not owned by the current user", dir)
	}
	return nil
}
