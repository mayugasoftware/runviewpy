package main

import (
	"fmt"
	"log"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runview/converter"
	"runview/htmlgen"
	"runview/runner"
	"strings"
	"time"
)

var appName = "RunView.py"
var execName = "runview"
var url = "https://github.com/mayugasoftware/runviewpy"
var version = "" // populated by the build script
var evalDays = 30

// Can be changed for testing. If left blank will use user's system config.
var stateFile string

var sf = fmt.Sprintf

func run(args map[string]any) {
	// CLI entry point.

	// Create a random ID string to guarantee unique file and dir names.
	charset := "0123456789abcdefghijklmnopqrstuvwxyz_"
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	var b [10]byte
	for i := range b {
		b[i] = charset[rng.Intn(len(charset))]
	}
	id := string(b[:])

	detailed := args["detailed"].(bool)
	dryRun := args["dry-run"].(bool)
	verbose := args["verbose"].(bool)
	keepTempFiles := args["keep-temp-files"].(bool)

	// Make a temporary copy of the project.
	projectRoot := args["project-root"].(string)
	fmt.Printf("Project root directory: %s\n", projectRoot)
	workingDir := copyProject(projectRoot, args["working-dir"].(string))
	if keepTempFiles {
		fmt.Printf("Temporary project directory: %s\n", workingDir)
	}

	// Map to hold original Python code.
	pythonCode := make(map[string]string)

	// Python files to analyze.
	includeCode := args["include-code"].([]string)
	excludeCode := args["exclude-code"].([]string)
	srcFiles, projectTree := getProjectFiles(projectRoot, includeCode, excludeCode)

	for _, relPath := range srcFiles {

		// Read the original code each source file being analyzed.
		fullPath := filepath.Join(projectRoot, relPath)
		bytesIn, err := os.ReadFile(fullPath)
		if err != nil {
			log.Fatalf("Error: could not read file %s", fullPath)
		}
		pythonCode[relPath] = string(bytesIn)

		if !dryRun {
			// Convert each source file to generate real time events.
			cc := converter.NewConverter(projectRoot, relPath, workingDir, id, detailed, verbose)
			if verbose {
				fmt.Printf("Converting file: %s\n", relPath)
			}
			cc.Convert(filepath.Join(workingDir, relPath), pythonCode[relPath])
		}
	}

	// Determine which system command to run.
	var command []string
	cmdArg := args["command"].([]string)
	scriptFile := args["script-file"].(string)
	if len(cmdArg) > 0 {
		command = cmdArg
	} else {
		// Copy the script file to the conversion directory.
		data, _ := os.ReadFile(scriptFile)
		copyPath := filepath.Join(workingDir, filepath.Base(scriptFile))
		if runtime.GOOS == "windows" && !strings.HasSuffix(scriptFile, ".bat") {
			copyPath += ".bat"
		}
		os.WriteFile(copyPath, data, 0644)
		scriptFile = copyPath
		if runtime.GOOS == "windows" {
			command = []string{scriptFile}
		} else {
			command = getUnixCommand(scriptFile)
		}
	}

	// All possible recorded event types. Will be stored using their index in this list.
	var eventTypes []string
	if detailed {
		eventTypes = []string{"get", "set", "call", "post", "return", "if", "for", "while", "else",
			"with", "try", "except", "finally", "assert", "raise", "break", "continue", "pass", "yield", "await",
			"func_def", "class_def", "import", "global", "nonlocal", "del"}
	} else {
		eventTypes = []string{"get", "call", "post"}
	}

	// Run the execution script or the command line.
	r := runner.Runner{
		ProjectDir:     workingDir,
		Id:             id,
		Command:        command,
		EventTypes:     eventTypes,
		EventFiles:     srcFiles,
		DataTypes:      args["data-types"].(string),
		MaxOccurrences: args["max-occurrences"].(int),
		FloatPrecision: args["float-precision"].(int),
		StrMaxChars:    args["str-max-chars"].(int),
		Verbose:        verbose,
	}
	r.Run()

	if !dryRun {
		// Generate HTML output from the run results.
		hg := htmlgen.HtmlGenerator{
			AppName:     appName,
			ProjectRoot: workingDir,
			ProjectTree: projectTree,
			EventTypes:  eventTypes,
			EventFiles:  srcFiles,
			PythonCode:  pythonCode,
			Verbose:     verbose,
		}
		htmlName := args["output-file"].(string)
		if htmlName == "" {
			htmlName = sf("%s.html", execName)
		}
		hg.WriteHtml(htmlName)

		if !args["no-launch"].(bool) {
			// Open the HTML output with the system default browser.
			var cmd *exec.Cmd
			switch runtime.GOOS {
			case "darwin":
				cmd = exec.Command("open", htmlName)
			case "windows":
				// rundll32 runs directly as an executable, avoiding cmd.exe shell wrappers.
				cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", htmlName)
			case "linux":
				cmd = exec.Command("xdg-open", htmlName)
			}
			cmd.Start()
		}
	} // !dryRun

	if !keepTempFiles {
		// Remove temporary directory used for conversion and recording events.
		os.RemoveAll(workingDir)
	} else {
		fmt.Println(sf("Temporary file are in: %s", workingDir))
	}

	if dryRun {
		fmt.Println("Dry run passed!")
	}
}

func main() {

	msg := sf("\n%s, version %s", appName, version)

	daysUsed, commercial := checkLicense(stateFile)
	if commercial {
		// Non-negative number means this is a commercial version.
		msg += " (commercial)"
	}
	fmt.Printf("%s\n\n", msg)

	args := getCommandLineArgs()

	if args["reset"].(bool) {
		// Remove all registration info.
		err := resetRegistration(stateFile)
		if err == nil {
			fmt.Printf("%s: all registration information removed.\n\n", appName)
		} else {
			fmt.Printf("%s: no registration information found.\n\n", appName)
		}
		os.Exit(0)
	}

	if args["key"].(string) != "" {
		// Register license key.
		registerLicenseKey(stateFile, args["key"].(string))
		fmt.Printf("%s is now registered and can be used without restrictions.\n\n", appName)
		os.Exit(0)
	}

	if daysUsed >= 0 {
		// If commercial, display evaluation period status.
		if daysUsed <= evalDays {
			fmt.Printf("Days left in evaluation period: %d\n\n", evalDays-daysUsed)
		} else {
			fmt.Printf("*** %d-day evaluation period expired!\n", evalDays)
			fmt.Printf("If you are using %s for commercial work, please purchase a license at ...\n", appName)
			fmt.Printf("Once you do so, register your license using %s --key <license key>\n\n", appName)
			time.Sleep(3 * time.Second)
		}
	}

	run(args)
}
