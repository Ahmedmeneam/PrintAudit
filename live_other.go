//go:build !windows

package main

import "errors"

func runAgent(c agentCfg, dir string) { runAgentPolling(c, dir) }
func watchRaw(root string, emit func([]fileNotice)) error {
	return errors.New("Windows watcher unavailable")
}
