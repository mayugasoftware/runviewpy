package runner

import (
	"os"
	"path/filepath"
	"runtime"
	tu "runview/testutils"
	"strings"
	"testing"
)

func TestConfigureRecorder(t *testing.T) {
	tempDir := tu.TestSetup(t)

	run := Runner{
		ProjectDir:     tempDir,
		Id:             "_config_recorder_",
		Command:        []string{"python test", "main_test.py"},
		EventTypes:     []string{"get", "set", "call", "return"},
		EventFiles:     []string{"setup.py", "src/src1.py", "src/src2.py", "test/test1.py", "test/test2.py"},
		DataTypes:      "list,tuple",
		MaxOccurrences: 17,
		FloatPrecision: 6,
		StrMaxChars:    100,
	}

	run.configureRecorder()

	// Verify the modified recorder code.
	bytesIn, _ := os.ReadFile(filepath.Join(run.ProjectDir, sf("recorder_%s.py", run.Id)))
	recorderStr := string(bytesIn)

	tu.AssertStringIn(t, recorderStr, "event_type_codes = {'get': 0, 'set': 1, 'call': 2, 'return': 3}")
	tu.AssertStringIn(t, recorderStr,
		"event_file_codes = {'setup.py': 0, 'src/src1.py': 1, 'src/src2.py': 2, 'test/test1.py': 3, 'test/test2.py': 4}")
	tu.AssertStringIn(t, recorderStr, "data_types = {'list', 'tuple'}")
	tu.AssertStringIn(t, recorderStr, "max_occurrences = 17")
	tu.AssertStringIn(t, recorderStr, "float_precision = 6")
	tu.AssertStringIn(t, recorderStr, "str_max_chars = 100")
}

func TestRun(t *testing.T) {
	tempDir := tu.TestSetup(t)

	run := Runner{
		ProjectDir:     tempDir,
		Id:             "_run_",
		Command:        []string{"python3", "src/file2.py"},
		EventTypes:     []string{"get", "set", "call", "post", "return", "func_def", "if"},
		EventFiles:     []string{"file1.py", "src/file2.py", "function_calls.py"}, // file2 references function_calls
		FloatPrecision: 6,
		StrMaxChars:    100,
		testMode:       true,
	}

	// Create a copy of the converted project.
	os.CopyFS(tempDir, os.DirFS("test_project"))

	run.Run()

	// There should be one file with recorded events after running file2.
	entries, _ := os.ReadDir(filepath.Join(tempDir, "recorder_output"))
	tu.AssertEqual(t, len(entries), 1)
	tu.AssertEqual(t, strings.HasSuffix(entries[0].Name(), ".txt"), true)

	// Output from running file2.py
	tu.AssertStringIn(t, run.testData, "Message inside file2.py")

	run = Runner{
		ProjectDir:     tempDir,
		Id:             "_run_",
		Command:        []string{"python3", "-c", "print('Successful!')"},
		EventTypes:     []string{"get", "set", "call", "post", "return", "func_def", "if"},
		EventFiles:     []string{"file1.py", "src/file2.py", "function_calls.py"}, // file2 references function_calls
		FloatPrecision: 6,
		StrMaxChars:    100,
		testMode:       true,
	}
	os.CopyFS(tempDir, os.DirFS("test_project"))
	run.Run()
	os.Stat(filepath.Join(tempDir, sf("recorder_%s.py", run.Id)))
	entries, _ = os.ReadDir(filepath.Join(tempDir, "recorder_output"))
	tu.AssertEqual(t, len(entries), 1) // from before
	tu.AssertStringIn(t, run.testData, "Successful!")
}

func TestGetPythonExec(t *testing.T) {
	// Python executable resolver

	// User-provided
	tu.AssertEqual(t, GetPythonExec("python3"), "python3")

	// Not an actual file, should not be assumed to be a Python binary.
	// Instead, it should return whatever it finds on the path.
	python := "/my/dir/python3"
	if runtime.GOOS == "windows" {
		python += ".exe"
	}
	pythonExec := GetPythonExec(python)
	baseName := strings.ToLower(filepath.Base(pythonExec))
	tu.AssertEqual(t, strings.HasPrefix(baseName, "python"), true)
	tu.AssertEqual(t, pythonExec, GetPythonExec(""))
}
