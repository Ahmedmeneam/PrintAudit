package main

import (
	"fmt"
	"syscall"
)

func runAgent(c agentCfg, dir string) { runLiveAgent(c, dir) }

// ReadDirectoryChangesW is a dedicated reader. It does not perform HTTP, audit queries or image decoding.
func watchRaw(root string, emit func([]fileNotice)) error {
	p, err := syscall.UTF16PtrFromString(root)
	if err != nil {
		return err
	}
	h, err := syscall.CreateFile(p, 1, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE, nil, syscall.OPEN_EXISTING, syscall.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if err != nil {
		return err
	}
	defer syscall.CloseHandle(h)
	// A large buffer absorbs bursts of hundreds of changes. Windows limits
	// network folders to 64 KB, so fall back to that if it refuses.
	buf := make([]byte, 1<<20)
	for {
		var n uint32
		err = syscall.ReadDirectoryChanges(h, &buf[0], uint32(len(buf)), true, 0x1|0x2|0x8|0x10, &n, nil, 0)
		if err != nil {
			if len(buf) > 64<<10 && err == syscall.Errno(87) { // ERROR_INVALID_PARAMETER
				buf = buf[:64<<10]
				continue
			}
			return err
		}
		if n == 0 || n > uint32(len(buf)) {
			return fmt.Errorf("Windows notification overflow")
		}
		ns, e := parseNotices(root, buf[:n])
		if e != nil {
			return e
		}
		emit(ns)
	}
}
