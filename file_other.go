//go:build !windows

package main

import (
	"fmt"
	"os"
	"syscall"
)

func fileID(p string) string {
	i, err := os.Lstat(p)
	if err != nil {
		return ""
	}
	return fmt.Sprint(i.Sys().(*syscall.Stat_t).Ino)
}

func fileBeingWritten(p string) bool { return false }
