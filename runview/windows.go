//go:build windows

package main

// Just a stub to enable build on Windows.
func getUnixCommand(scriptFile string) []string {
	return []string{}
}
