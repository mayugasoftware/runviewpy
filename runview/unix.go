//go:build unix

package main

import (
	"os"

	"golang.org/x/sys/unix"
)

func getUnixCommand(scriptFile string) []string {
	// If a file is executable and starts with a shebang, call it directly.
	// Otherwise, run using sh.
	if unix.Access(scriptFile, unix.X_OK) == nil {
		bytesIn, _ := os.ReadFile(scriptFile)
		scriptText := string(bytesIn)
		if len(scriptText) >= 2 && scriptText[0:2] == "#!" {
			return []string{scriptFile}
		} else {
			return []string{"sh", scriptFile}
		}
	} else {
		return []string{"sh", scriptFile}
	}
}
