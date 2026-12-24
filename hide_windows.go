package main

import (
	"os/exec"
	"syscall"
)

// no console window, below-normal priority: helper processes never compete with the people working
func hide(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08004000}
}
