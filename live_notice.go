package main

import (
	"encoding/binary"
	"fmt"
	"path/filepath"
	"strings"
	"unicode/utf16"
)

type fileNotice struct {
	action uint32
	path   string
}

func parseNotices(root string, b []byte) ([]fileNotice, error) {
	var out []fileNotice
	for len(b) > 0 {
		if len(b) < 12 {
			return nil, fmt.Errorf("short notification")
		}
		next := int(binary.LittleEndian.Uint32(b))
		action := binary.LittleEndian.Uint32(b[4:])
		n := int(binary.LittleEndian.Uint32(b[8:]))
		if n < 2 || n%2 != 0 || n > len(b)-12 {
			return nil, fmt.Errorf("invalid notification name")
		}
		u := make([]uint16, n/2)
		for i := range u {
			u[i] = binary.LittleEndian.Uint16(b[12+i*2:])
		}
		name := string(utf16.Decode(u))
		p := filepath.Join(root, name)
		rel, err := filepath.Rel(root, p)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return nil, fmt.Errorf("notification outside folder")
		}
		out = append(out, fileNotice{action, p})
		if next == 0 {
			return out, nil
		}
		if next < 12+n || next >= len(b) {
			return nil, fmt.Errorf("invalid notification offset")
		}
		b = b[next:]
	}
	return out, nil
}
