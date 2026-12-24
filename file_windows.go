package main

import (
	"fmt"
	"syscall"
)

// fileID opens for attributes only with full sharing, so it never blocks the workers.
func fileID(p string) string {
	n, err := syscall.UTF16PtrFromString(p)
	if err != nil {
		return ""
	}
	h, err := syscall.CreateFile(n, 0, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE, nil, syscall.OPEN_EXISTING, syscall.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if err != nil {
		return ""
	}
	defer syscall.CloseHandle(h)
	var i syscall.ByHandleFileInformation
	if syscall.GetFileInformationByHandle(h, &i) != nil {
		return ""
	}
	return fmt.Sprintf("%d-%d", i.FileIndexHigh, i.FileIndexLow)
}
