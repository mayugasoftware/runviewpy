package converter

import (
	"fmt"
	"runtime"
	"strings"
)

var sf = fmt.Sprintf

func get_safe_path_str(path string) string {
	if runtime.GOOS == "windows" {
		return strings.ReplaceAll(strings.ReplaceAll(path, "\\", "\\\\"), "'", "\\'")
	}
	return path
}
