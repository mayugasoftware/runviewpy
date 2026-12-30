package main

import (
	"os"
	"path/filepath"
	"runtime"
	"runview/runner"
	tu "runview/testutils"
	"strings"
	"testing"
)

func TestProjects(t *testing.T) {
	// Run each test project using an exec script and from the command line.

	tempDir := tu.TestSetup(t)
	stateFile = filepath.Join(tempDir, "state.json")

	testProjects, _ := os.ReadDir("test_projects")
	for _, testProject := range testProjects {

		root := filepath.Join("test_projects", testProject.Name())

		if !testProject.IsDir() {
			continue
		}

		var scriptFile string
		var command []string
		scriptFile = filepath.Join(root, "exec_script")
		htmlFile := filepath.Join(tempDir, "output.html")

		args := getArgs(map[string]any{
			"project-root":    root,
			"script-file":     scriptFile,
			"command":         command,
			"detailed":        true,
			"max-occurrences": 100,
			"verbose":         true,
			"output-file":     htmlFile,
		})
		run(args)

		bytesIn, _ := os.ReadFile(htmlFile)
		htmlText := string(bytesIn)

		// Some rudimentary checks that JavaScript code injection worked.
		tu.AssertEqual(t, strings.Count(htmlText, "[0,") > 100, true)
		tu.AssertStringsInIgnoreIndent(t, htmlText, []string{
			"projectTree = [",
			"pythonCode = {",
			"recordedEvents = [",
			"eventFileCodes = [",
			"document.title = appName",
		})
	} // project
}

func TestIncludeCode(t *testing.T) {
	// Including only a subset of the files in the analysis.

	tempDir := tu.TestSetup(t)
	root := filepath.Join("test_projects", "physics")
	htmlFile := filepath.Join(tempDir, "output.html")

	args := getArgs(map[string]any{
		"project-root":    root,
		"command":         []string{"python3", "-m", "test.physics_test"},
		"include-code":    []string{"src/engine.py", "test/physics_test.py"},
		"output-file":     htmlFile,
		"working-dir":     tempDir,
		"keep-temp-files": true,
	})
	run(args)

	// All project files should be in the temp dir, even if they are not analyzed.
	entries, _ := os.ReadDir(filepath.Join(tempDir, "src"))
	tu.AssertEqual(t, len(entries), 3) // __pycache__ + 2 source files

	bytesIn, _ := os.ReadFile(htmlFile)
	htmlText := string(bytesIn)

	// Only code for included files should be in the HTML.
	tu.AssertStringIn(t, htmlText, "'src/engine.py':\n")
	tu.AssertStringIn(t, htmlText, "'test/physics_test.py':\n")
	tu.AssertStringIn(t, htmlText, "eventFileCodes = ['src/engine.py', 'test/physics_test.py']\n")
	tu.AssertStringsNotIn(t, htmlText, []string{"formulas.py"})

	// Include a subdirectory.
	tempDir = tu.TestSetup(t)
	args = getArgs(map[string]any{
		"project-root":    root,
		"command":         []string{"python3", "-m", "test.physics_test"},
		"include-code":    []string{"test/"},
		"output-file":     htmlFile,
		"working-dir":     tempDir,
		"keep-temp-files": true,
	})
	run(args)
	bytesIn, _ = os.ReadFile(htmlFile)
	htmlText = string(bytesIn)
	tu.AssertStringIn(t, htmlText, "physics', ['test', '__init__.py', 'physics_test.py']]\n")
	tu.AssertStringIn(t, htmlText, "eventFileCodes = ['test/__init__.py', 'test/physics_test.py']\n")
	tu.AssertStringsNotIn(t, htmlText, []string{"src/", "formulas.py", "engine.py"})
}

func TestExcludeCode(t *testing.T) {
	// Including all but a subset of the files in the analysis.

	tempDir := tu.TestSetup(t)
	root := filepath.Join("test_projects", "physics")
	htmlFile := filepath.Join(tempDir, "output.html")

	args := getArgs(map[string]any{
		"project-root":    root,
		"command":         []string{"python3", "-m", "test.physics_test"},
		"exclude-code":    []string{"src/engine.py", "test/physics_test.py"},
		"output-file":     htmlFile,
		"working-dir":     tempDir,
		"keep-temp-files": true,
	})
	run(args)
	entries, _ := os.ReadDir(filepath.Join(tempDir, "src"))
	tu.AssertEqual(t, len(entries), 3) // __pycache__ + 2 source files

	bytesIn, _ := os.ReadFile(htmlFile)
	htmlText := string(bytesIn)

	// Code for excluded files should not be in the HTML.
	tu.AssertStringIn(t, htmlText, "'src/formulas.py':\n")
	tu.AssertStringsNotIn(t, htmlText, []string{"src/engine.py"})
	tu.AssertStringsNotIn(t, htmlText, []string{"test/physics_test.py"})
	tu.AssertStringIn(t, htmlText, "eventFileCodes = ['src/formulas.py', 'test/__init__.py']\n")

	// Exclude a subdirectory.
	tempDir = tu.TestSetup(t)
	args = getArgs(map[string]any{
		"project-root":    root,
		"command":         []string{"python3", "-m", "test.physics_test"},
		"exclude-code":    []string{"test/"},
		"output-file":     htmlFile,
		"working-dir":     tempDir,
		"keep-temp-files": true,
	})
	run(args)
	bytesIn, _ = os.ReadFile(htmlFile)
	htmlText = string(bytesIn)
	tu.AssertStringIn(t, htmlText, "eventFileCodes = ['src/engine.py', 'src/formulas.py']\n")
	tu.AssertStringsNotIn(t, htmlText, []string{"test/", "physics_"})

}

func TestDatatypes(t *testing.T) {
	// Add object types to record values for, and limit the number of event occurences.

	tempDir := tu.TestSetup(t)
	root := filepath.Join("test_projects", "physics")
	htmlFile := filepath.Join(tempDir, "output.html")

	args := getArgs(map[string]any{
		"project-root":    root,
		"command":         []string{"python3", "-m", "test.physics_test"},
		"data-types":      "list,dict",
		"max-occurrences": 3,
		"float-precision": 0,
		"output-file":     htmlFile,
	})
	run(args)

	bytesIn, _ := os.ReadFile(htmlFile)
	htmlText := string(bytesIn)

	tu.AssertStringsIn(t, htmlText, []string{
		// Added types
		"'list','[(10, 2, 5, 20.0)",   // list of test cases gets recorded
		"'dict','{\\'temp_delta_k\\'", // dicts get recorded
	})

	tu.AssertStringsIn(t, htmlText, []string{
		// other non-primitive types don't get recorded (type only)
		"'module',''],\n", "'function',''],\n",
	})

	tu.AssertStringsIn(t, htmlText, []string{
		// Primitives always get recorded with value
		"'bool','False'],\n", "'float','0.", "'int','0'],\n",
	})

	// This event occurs 8 times during the run, but only 3 should be recorded.
	tu.AssertEqual(t, strings.Count(htmlText, "21,65,21,68"), 3)
}

func TestDryRun(t *testing.T) {
	// Copy the project to the temp dir and run it without any changes.

	tempDir := tu.TestSetup(t)
	root := filepath.Join("test_projects", "physics")
	htmlFile := filepath.Join(tempDir, "output.html")

	args := getArgs(map[string]any{
		"project-root":    root,
		"command":         []string{"-m", "test.physics_test"}, // Auto-resolve python
		"output-file":     htmlFile,
		"working-dir":     tempDir,
		"keep-temp-files": true,
		"dry-run":         true,
	})
	run(args)

	// All project files should be in the temp dir, even if they are not analyzed.
	entries, _ := os.ReadDir(filepath.Join(tempDir, "src"))
	tu.AssertEqual(t, len(entries), 3) // __pycache__ + 2 source files

	// No HTML output expected.
	_, err := os.Stat(htmlFile)
	tu.AssertEqual(t, err != nil, true)

	// Source files and files in the temp directory should be identical (no instrumentation).
	bytesIn, _ := os.ReadFile(filepath.Join(root, "src", "formulas.py"))
	origText := string(bytesIn)
	tu.AssertEqual(t, len(origText) > 0, true)
	bytesIn, _ = os.ReadFile(filepath.Join(tempDir, "src", "formulas.py"))
	tempText := string(bytesIn)
	tu.AssertEqual(t, origText, tempText)
}

func TestExecutableScript(t *testing.T) {
	// Unix only: --script-file is an executable starting with a shebang.

	if runtime.GOOS != "windows" {

		tempDir := tu.TestSetup(t)

		// Create a script with a shebang calling Python.
		python := runner.GetPythonExec("")
		code := sf("#!%s\n", python)
		code += sf("with open('%s', 'w') as fid:\n", filepath.Join(tempDir, "test.txt"))
		code += sf("    fid.write('test')\n") // To verify that it ran as an executable
		scriptFile := filepath.Join(tempDir, "script.py")
		os.WriteFile(scriptFile, []byte(code), 0777)

		// Run with the newly created script file.
		workingDir := tu.TestSetup(t)
		args := getArgs(map[string]any{
			"project-root":    tempDir,
			"command":         []string{},
			"script-file":     scriptFile,
			"output-file":     filepath.Join(tempDir, "output.html"),
			"working-dir":     workingDir,
			"dry-run":         true,
			"keep-temp-files": true,
		})
		run(args)

		// If the script ran as an executable and invoked Python using the shebang,
		// This file should be there.
		_, err := os.Stat(filepath.Join(tempDir, "test.txt"))
		tu.AssertEqual(t, err == nil, true)
	}
}

func getArgs(argsToChange map[string]any) map[string]any {
	// Default args for testing
	args := map[string]any{
		"project-root":    "",
		"include-code":    []string{},
		"exclude-code":    []string{},
		"script-file":     "",
		"detailed":        true,
		"data-types":      "",
		"max-occurrences": 1000,
		"float-precision": 6,
		"str-max-chars":   100,
		"no-launch":       true,
		"dry-run":         false,
		"verbose":         false,
		"keep-temp-files": false,
		"working-dir":     "",
		"key":             "",
		"reset":           false,
	}
	for key, value := range argsToChange {
		args[key] = value
	}
	return args
}
