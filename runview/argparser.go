package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

func getCommandLineArgs() map[string]any {
	// Parse command line arguments into an agrument name ==> argument value map.

	// === Define arguments ===

	fs := flag.NewFlagSet(execName, flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	// Source project
	projectRoot := fs.String("project-root", "", "Project root directory (required)")
	includeCode := fs.String("include-code", "",
		"Comma-separated list of files and directories to include (default: all included)")
	excludeCode := fs.String("exclude-code", "",
		"Comma-separated list of files and directories to exclude (default: none excluded)")

	// Running after conversion
	scriptFile := fs.String("script-file", "", "Script to run, if not specifying a command line")

	// Recorded events
	detailed := fs.Bool("detailed", false, "Record all event types (default: only expressions and function calls)")
	dataTypes := fs.String("data-types", "", "Comma-separated list of data types to capture value from in addition to primitives")
	maxOccurrences := fs.Int("max-occurrences", 1000, "Maximum number of occurrences per event, 0 for unlimited")
	floatPrecision := fs.Int("float-precision", 6, "Precision for rounding recorded float values, 0 for no rounding")
	strMaxChars := fs.Int("str-max-chars", 100, "Maximum number of characters to keep in recorded strings, 0 for no limit")

	// HTML output
	outputFile := fs.String("output-file", "", sf("Output HTML file (default: %s.html)", execName))
	noLaunch := fs.Bool("no-launch", false, "Suppress autolaunch of HTML output")

	// General
	dryRun := fs.Bool("dry-run", false, "Run the project from the temp directory without instrumentation and event recording")
	verbose := fs.Bool("verbose", false, "Enable verbose output")
	keepTempFiles := fs.Bool("keep-temp-files", false, "Retain temporary files after run is completed")

	// Key registration (commercial version only)
	key := fs.String("key", "", "License registration key (for commercial use only)")
	reset := fs.Bool("reset", false, "Delete all usage type and license information")

	fs.Usage = func() {
		prev := fs.Output()
		fs.SetOutput(os.Stdout)
		defer fs.SetOutput(prev)

		fmt.Fprintf(os.Stdout, "Usage: %s [options] [command]\n\n", execName)
		fmt.Fprintf(os.Stdout, "Viewing and analysis tool for Python code.\n\n")
		fmt.Fprintf(os.Stdout, "Options:\n")
		fs.PrintDefaults()
		fmt.Fprintf(os.Stdout, "\nSee full documentation at: %s\n\n", url)
	}

	// Parse flags, making sure that Python arguments (e.g., -m) are not accidentally parsed as own arguments.
	err := fs.Parse(os.Args[1:])

	// Everything that comes after parsed args (Python command line)
	afterArgs := fs.Args()

	if err != nil {

		if errors.Is(err, flag.ErrHelp) {
			os.Exit(0)
		}

		// If the parser doesn't recognize a Python argument, pass it through.
		if rest, ok := strings.CutPrefix(err.Error(), "flag provided but not defined: -"); ok {
			switch rest {
			case "m", "c", "u", "B", "E", "I", "O", "OO", "P", "S", "s", "W", "X", "q", "v", "vv", "vvv":
				afterArgs = slices.Insert(afterArgs, 0, "-"+rest)
				err = nil
			}
		}

		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			fmt.Fprintln(os.Stderr, "")
			os.Exit(1)
		}
	}

	// === Validate and assign arguments ===

	args := make(map[string]any)

	setFlagCount := 0
	fs.Visit(func(f *flag.Flag) {
		setFlagCount++
	})

	if *key != "" {
		if setFlagCount > 1 {
			fmt.Print("\n--key cannot be used with other arguments\n\n")
			os.Exit(1)
		} else {
			args["key"] = *key
			return args
		}
	}

	if *reset {
		if setFlagCount > 1 {
			fmt.Print("\n--reset cannot be used with other arguments\n\n")
			os.Exit(1)
		} else {
			args["reset"] = *reset
			return args
		}
	}

	if len(os.Args) == 1 {
		fs.Usage()
		os.Exit(0)
	}

	if *projectRoot == "" {
		fmt.Print("\n--project-root is required\n\n")
		fs.Usage()
		os.Exit(1)
	}
	validatePath(*projectRoot, "project root", "dir")
	if runtime.GOOS == "windows" {
		args["project-root"] = strings.TrimSuffix(*projectRoot, "\\")
		*includeCode = strings.ReplaceAll(*includeCode, "\\", "/")
		*excludeCode = strings.ReplaceAll(*excludeCode, "\\", "/")
	} else {
		args["project-root"] = *projectRoot
	}

	args["include-code"] = validateFilter(includeCode, projectRoot, "code to include (relative path)")
	args["exclude-code"] = validateFilter(excludeCode, projectRoot, "code to exclude (relative path)")

	// Script to execute or explicit command line.
	if *scriptFile == "" {
		if len(afterArgs) == 0 {
			log.Fatal("Either --script-file or a command are required")
		}
		args["script-file"] = ""
		args["command"] = afterArgs
	} else if len(afterArgs) > 0 {
		log.Fatal("--script-file cannot be specified together with a command")
	} else {
		validatePath(*scriptFile, "script file", "file")
		args["script-file"] = *scriptFile
		args["command"] = []string{}
	}

	args["detailed"] = *detailed
	args["data-types"] = *dataTypes
	args["max-occurrences"] = *maxOccurrences
	args["float-precision"] = *floatPrecision
	args["str-max-chars"] = *strMaxChars

	validatePath(filepath.Dir(*outputFile), "output file", "dir")
	args["output-file"] = *outputFile
	args["no-launch"] = *noLaunch

	args["dry-run"] = *dryRun
	args["verbose"] = *verbose
	args["keep-temp-files"] = *keepTempFiles
	args["key"] = *key
	args["reset"] = *reset

	// This is only for testing, not controlled by user.
	args["working-dir"] = ""

	return args
}

func validatePath(path, argName, requiredType string) {
	if path == "" {
		return
	}
	info, err := os.Stat(path)
	if err != nil {
		log.Fatalf("Error parsing %s: %s is not a valid path", argName, path)
	}
	if requiredType == "dir" && !info.IsDir() {
		log.Fatalf("Error parsing %s: %s is not a directory", argName, path)
	}
	if requiredType == "file" && info.IsDir() {
		log.Fatalf("Error parsing %s: %s is not a file", argName, path)
	}
}

func validateFilter(filter, projectRoot *string, msg string) []string {
	// Make sure all the paths in the inclusion/exclusion filters are valid,
	// and return them as a slice of paths.
	validPaths := []string{}
	parts := strings.Split(*filter, ",")
	for _, part := range parts {
		if part == "" {
			continue
		}
		part = strings.TrimRight(part, string(filepath.Separator))
		validatePath(filepath.Join(*projectRoot, part), msg, "")
		validPaths = append(validPaths, part)
	}
	return validPaths
}
