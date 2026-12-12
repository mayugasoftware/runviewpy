package main

import (
	"flag"
	"os"
	"path/filepath"
	"runtime"
	tu "runview/testutils"
	"testing"
)

func TestGetCommandLineArgs(t *testing.T) {
	tempDir := tu.TestSetup(t)

	// This test mocks the command line to test the argument parser.
	oldArgs := os.Args
	oldCommandLine := flag.CommandLine
	defer func() {
		os.Args = oldArgs
		flag.CommandLine = oldCommandLine
	}()

	root := "./converter/test_scripts/"

	var includeCode string
	var excludeCode string
	if runtime.GOOS == "windows" {
		includeCode = "comprehensions.py,.\\definitions.py"
		excludeCode = "comprehensions.py,.\\definitions.py,errors.py,./matches.py,../test_scripts/walrus.py"
	} else {
		includeCode = "comprehensions.py,./definitions.py"
		excludeCode = "comprehensions.py,./definitions.py,errors.py,./matches.py,../test_scripts/walrus.py"
	}

	script := "./code_setup.go"

	// Running from a script, specific paths included.
	os.Args = []string{"", "--project-root", root, "--include-code", includeCode,
		"-script-file", script, "--float-precision", "11", "-no-launch",
		"--output-file", filepath.Join(tempDir, "index.html"),
		"--detailed", "-max-occurrences", "22",
	}
	args := getCommandLineArgs()
	tu.AssertEqual(t, args["project-root"].(string), root)
	incl := args["include-code"].([]string)
	tu.AssertEqual(t, len(incl), 2)
	tu.AssertEqual(t, incl[0], "comprehensions.py")
	tu.AssertEqual(t, incl[1], "./definitions.py")
	tu.AssertEqual(t, len(args["exclude-code"].([]string)), 0)
	tu.AssertEqual(t, args["script-file"].(string), script)
	tu.AssertEqual(t, args["max-occurrences"].(int), 22)
	tu.AssertEqual(t, args["detailed"].(bool), true)
	tu.AssertEqual(t, args["float-precision"].(int), 11)
	tu.AssertEqual(t, args["str-max-chars"].(int), 100)
	tu.AssertEqual(t, args["output-file"].(string), filepath.Join(tempDir, "index.html"))
	tu.AssertEqual(t, args["no-launch"].(bool), true)
	tu.AssertEqual(t, args["verbose"].(bool), false)
	tu.AssertEqual(t, args["keep-temp-files"].(bool), false)

	// Running a command specified directly after the arguments, specific paths excluded
	flag.CommandLine = flag.NewFlagSet("test", flag.ContinueOnError)
	os.Args = []string{"", "--project-root", root, "--str-max-chars", "68", "-exclude-code", excludeCode,
		"python3", "-m", "test.process.run_test"}
	args = getCommandLineArgs()
	tu.AssertEqual(t, args["str-max-chars"].(int), 68)
	tu.AssertEqual(t, args["script-file"].(string), "")
	cmd := args["command"].([]string)
	tu.AssertEqual(t, len(cmd), 3)
	excl := args["exclude-code"].([]string)
	tu.AssertEqual(t, len(excl), 5)
	tu.AssertEqual(t, excl[0], "comprehensions.py")
	tu.AssertEqual(t, excl[1], "./definitions.py")
	tu.AssertEqual(t, excl[2], "errors.py")
	tu.AssertEqual(t, excl[3], "./matches.py")
	tu.AssertEqual(t, excl[4], "../test_scripts/walrus.py")
	tu.AssertEqual(t, len(args["include-code"].([]string)), 0)
	tu.AssertEqual(t, cmd[0], "python3")
	tu.AssertEqual(t, cmd[1], "-m")
	tu.AssertEqual(t, cmd[2], "test.process.run_test")
	tu.AssertEqual(t, args["no-launch"].(bool), false)
	tu.AssertEqual(t, args["detailed"].(bool), false)
	tu.AssertEqual(t, args["max-occurrences"].(int), 1000)
}
