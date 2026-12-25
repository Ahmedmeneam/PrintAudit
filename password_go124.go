//go:build go1.24

package main

import (
	"crypto/pbkdf2"
	"crypto/sha256"
)

func passwordKey(pw string, salt []byte) []byte {
	k, _ := pbkdf2.Key(sha256.New, pw, salt, 600000, 32)
	return k
}
