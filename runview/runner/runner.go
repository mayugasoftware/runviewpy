package runner

import (
	_ "embed"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

var sf = fmt.Sprintf

//go:embed python/recorder.py
var recorderFile []byte

type Runner struct {

	// Root directory of the converted project.
	ProjectDir string

	// Unique run ID to ensure unique names.
	Id string

	// Set of Python Commands to run.
	Command []string

	// All possible event types (will be converted to numbers in recorded events to reduce output size).
	EventTypes []string

	// All converted files (will be converted to numbers in recorded events to reduce output size).
	EventFiles []string

	// Data types to record values for (in addition to primitives). Comma-separated list, e.g.: list,tuple
	DataTypes string

	// Maximum occurrences per event.
	MaxOccurrences int

	// Parameters controlling data capture in the recorder files.
	FloatPrecision int
	StrMaxChars    int

	testMode bool
	testData string

	Verbose bool
}

func (self *Runner) configureRecorder() {
	// Copy the recorder template file to the converted project dir,
	// while modifying some placeholders with run parameters.

	recorderStr := string(recorderFile)

	// dict mapping recorded event types to int codes.
	eventTypeCodesStr := "event_type_codes = {"
	for i, eventType := range self.EventTypes {
		if i > 0 {
			eventTypeCodesStr += ", "
		}
		eventTypeCodesStr += sf("'%s': %d", eventType, i)
	}
	eventTypeCodesStr += "}"
	recorderStr = strings.Replace(recorderStr, "event_type_codes = {'placeholder'}", eventTypeCodesStr, 1)

	// dict mapping filenames associated with events to int codes.
	eventFileCodesStr := "event_file_codes = {"
	for i, eventFile := range self.EventFiles {
		if i > 0 {
			eventFileCodesStr += ", "
		}
		eventFileCodesStr += sf("'%s': %d", eventFile, i)
	}
	eventFileCodesStr += "}"
	recorderStr = strings.Replace(recorderStr, "event_file_codes = {'placeholder'}", eventFileCodesStr, 1)

	// Additional data types to capture values from.
	dataTypesStr := "data_types = {"
	if len(self.DataTypes) > 0 {
		parts := strings.Split(self.DataTypes, ",")
		for i, part := range parts {
			if i > 0 {
				dataTypesStr += ", "
			}
			dataTypesStr += sf("'%s'", part)
		}
		dataTypesStr += "}"
		recorderStr = strings.Replace(recorderStr, "data_types = {'placeholder'}", dataTypesStr, 1)
	}

	// Maximum occurrences per event. If not defined, set to largest 64 bit integer.
	maxOccurrencesStr := "max_occurrences = "
	if self.MaxOccurrences == 0 {
		maxOccurrencesStr += "9223372036854775807"
	} else {
		maxOccurrencesStr += sf("%d", self.MaxOccurrences)
	}
	recorderStr = strings.Replace(recorderStr, "max_occurrences = 'placeholder'", maxOccurrencesStr, 1)

	// Event recording parameters.
	recorderStr = strings.Replace(recorderStr, "float_precision = 'placeholder'",
		sf("float_precision = %d", self.FloatPrecision), 1)
	recorderStr = strings.Replace(recorderStr, "str_max_chars = 'placeholder'",
		sf("str_max_chars = %d", self.StrMaxChars), 1)

	// Write the modified Python code to a recorder file in the converted project dir.
	_ = os.WriteFile(filepath.Join(self.ProjectDir, sf("recorder_%s.py", self.Id)), []byte(recorderStr), 0644)
}

func (self *Runner) Run() {
	// Run the set of commands on the converted code to record events.

	self.configureRecorder()

	// Set the converted project directory as the working dir.
	origDir, _ := os.Getwd()
	os.Chdir(self.ProjectDir)

	python := GetPythonExec(self.Command[0])

	// Run the command.
	var cmd *exec.Cmd
	if python == self.Command[0] {
		// User provided Python executable
		cmd = exec.Command(python, self.Command[1:]...)
	} else {
		// Python executable resolved another way
		cmd = exec.Command(python, self.Command...)
	}
	if self.Verbose {
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		err := cmd.Run()
		if err != nil {
			os.Chdir(origDir)
			log.Fatalf("\nError running command: %s\n%v\nTemporary files are in: %s",
				strings.Join(self.Command, " "), err, self.ProjectDir)
		}
	} else {
		output, err := cmd.CombinedOutput()
		if err != nil {
			os.Chdir(origDir)
			log.Fatalf("\nError running command: %s\n%v\n%s\nTemporary files are in: %s",
				strings.Join(self.Command, " "), err, string(output), self.ProjectDir)
		}

		if self.testMode {
			self.testData = string(output)
		}
	}

	os.Chdir(origDir)
}

func GetPythonExec(userCommand string) string {
	// Find the Python executable to use in the system command following an order of priority
	// starting with explicit user direction, then package installs, then system path.
	// This is invoked when the user specifies a Python command line without providing an executable.

	if userCommand != "" {
		// Implicit (python, python3 etc)
		if _, err := exec.LookPath(userCommand); err == nil {
			return userCommand
		}
		// Direct path to a Python executable
		if isPythonExecFile(userCommand) {
			return userCommand
		}
	}

	var candidates []string

	// Active virtualenv
	if venv := os.Getenv("VIRTUAL_ENV"); venv != "" {
		if runtime.GOOS == "windows" {
			candidates = append(candidates,
				filepath.Join(venv, "Scripts", "python3.exe"),
				filepath.Join(venv, "Scripts", "python.exe"),
			)
		} else {
			candidates = append(candidates,
				filepath.Join(venv, "bin", "python3"),
				filepath.Join(venv, "bin", "python"),
			)
		}
	}

	// Active Conda / Mamba environment
	if conda := os.Getenv("CONDA_PREFIX"); conda != "" {
		if runtime.GOOS == "windows" {
			candidates = append(candidates,
				filepath.Join(conda, "python3.exe"),
				filepath.Join(conda, "python.exe"),
				filepath.Join(conda, "Scripts", "python3.exe"),
				filepath.Join(conda, "Scripts", "python.exe"),
			)
		} else {
			candidates = append(candidates,
				filepath.Join(conda, "bin", "python3"),
				filepath.Join(conda, "bin", "python"),
			)
		}
	}

	// PATH lookup fallback
	if runtime.GOOS == "windows" {
		for _, name := range []string{"python3.exe", "python.exe"} {
			if p, err := exec.LookPath(name); err == nil {
				fmt.Printf("Running Python from: %s\n", p)
				return p
			}
		}
	} else {
		for _, name := range []string{"python3", "python"} {
			if p, err := exec.LookPath(name); err == nil {
				fmt.Printf("Running Python from: %s\n", p)
				return p
			}
		}
	}

	for _, candidate := range candidates {
		if isPythonExecFile(candidate) {
			return candidate
		}
	}

	fmt.Println("Error: Could not locate a python executable")
	os.Exit(1)
	return ""
}

func isPythonExecFile(path string) bool {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return false
	}
	baseName := strings.ToLower(filepath.Base(path))
	if runtime.GOOS == "windows" {
		return strings.HasPrefix(baseName, "python") &&
			!strings.HasSuffix(baseName, ".py") && strings.HasSuffix(baseName, ".exe")
	}
	return info.Mode()&0111 != 0 && strings.HasPrefix(baseName, "python")
}
