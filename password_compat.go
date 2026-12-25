//go:build !go1.24

package main

import (
	"crypto/hmac"
	"crypto/sha256"
)

func passwordKey(pw string, salt []byte) []byte {
	h := hmac.New(sha256.New, []byte(pw))
	h.Write(salt)
	h.Write([]byte{0, 0, 0, 1})
	u := h.Sum(nil)
	out := append([]byte(nil), u...)
	for i := 1; i < 600000; i++ {
		h.Reset()
		h.Write(u)
		u = h.Sum(u[:0])
		for j := range out {
			out[j] ^= u[j]
		}
	}
	return out
}
