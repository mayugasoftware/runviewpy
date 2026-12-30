package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Defined here so it can be set in testing.
var currentTime = time.Now().UTC()

type stateData struct {
	Commercial bool      `json:"commercial"`
	FirstUse   time.Time `json:"first_use"`
	LicenseKey string    `json:"license_key,omitempty"`
}

func writeState(stateFile string, st stateData) error {
	if err := os.MkdirAll(filepath.Dir(stateFile), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(stateFile, data, 0o600)
}

func getState(stateFile string) stateData {
	var st stateData
	if raw, err := os.ReadFile(stateFile); err == nil {
		_ = json.Unmarshal(raw, &st)
	}
	return st
}

func isInteractiveStdin() bool {
	info, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return (info.Mode() & os.ModeCharDevice) != 0
}

func promptUsageMode(testMode bool) string {
	if !isInteractiveStdin() || testMode {
		return ""
	}

	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Fprint(os.Stderr, sf("Is %s being used for commercial purposes? [y/n]: ", appName))
		line, err := reader.ReadString('\n')
		if err != nil {
			return ""
		}

		switch strings.ToLower(strings.TrimSpace(line)) {
		case "y", "yes":
			return "commercial"
		case "n", "no":
			return "free"
		default:
			fmt.Fprintln(os.Stderr, "Please enter 'y' or 'n'.")
		}
	}
}

func checkLicense(stateFile string) (int, bool) {
	// For commercial version, check the number of days left in trial period,
	// or register a license key if provided.
	// Returns day count (or status for testing) and license key if registered.

	cfgDir, _ := os.UserConfigDir()
	var testMode bool
	if stateFile == "" {
		stateFile = filepath.Join(cfgDir, appName, "state_x6ci86e7igkxat46l38k.json")
	} else {
		testMode = true
	}

	st := getState(stateFile)

	if st.LicenseKey != "" {
		// License key already registered.
		return -1, true
	}

	// First use: create a state file.
	if st.FirstUse.IsZero() {
		// Ask the user for their type of use.
		useType := promptUsageMode(testMode)
		switch useType {
		case "":
			return -3, false // Something wrong
		case "commercial":
			// Set start of trial period.
			st.Commercial = true
			st.FirstUse = currentTime
			_ = writeState(stateFile, st)
		case "free":
			st.Commercial = false
			st.FirstUse = currentTime
			_ = writeState(stateFile, st)
			return -2, false
		}
	}

	if st.Commercial {
		// Check number of days left in the trial period.
		daysFromFirstUse := max(0, int(currentTime.Sub(st.FirstUse)/(24*time.Hour)))
		return daysFromFirstUse, true
	} else {
		return -2, false
	}
}

func registerLicenseKey(stateFile, key string) {
	cfgDir, _ := os.UserConfigDir()
	if stateFile == "" {
		stateFile = filepath.Join(cfgDir, appName, "state_x6ci86e7igkxat46l38k.json")
	}
	st := getState(stateFile)
	st.LicenseKey = key
	writeState(stateFile, st)
}

func resetRegistration(stateFile string) error {
	cfgDir, _ := os.UserConfigDir()
	if stateFile == "" {
		stateFile = filepath.Join(cfgDir, appName, "state_x6ci86e7igkxat46l38k.json")
	}
	return os.Remove(stateFile)
}
