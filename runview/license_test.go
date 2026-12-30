package main

import (
	"errors"
	"os"
	"path/filepath"
	tu "runview/testutils"
	"testing"
	"time"
)

func TestCheckTrialPeriod(t *testing.T) {
	tempDir := tu.TestSetup(t)
	now := time.Now().UTC()

	stateFile := filepath.Join(tempDir, "state.json")
	_, err := os.Stat(stateFile)
	tu.AssertEqual(t, err != nil, true) // doesn't exist

	// Create a JSON file with commercial mode and current time as first use.
	st := stateData{Commercial: true, FirstUse: now}
	writeState(stateFile, st)

	// Same day as first use
	status, commercial := checkLicense(stateFile)
	tu.AssertEqual(t, status, 0) // no days elapsed
	tu.AssertEqual(t, commercial, true)

	// One day since first use
	currentTime = now.AddDate(0, 0, 1)
	status, _ = checkLicense(stateFile)
	tu.AssertEqual(t, status, 1)

	// Full trial period
	currentTime = now.AddDate(0, 0, evalDays)
	status, _ = checkLicense(stateFile)
	tu.AssertEqual(t, status, evalDays)

	// One day expired.
	currentTime = now.AddDate(0, 0, evalDays+1)
	status, _ = checkLicense(stateFile)
	tu.AssertEqual(t, status, evalDays+1)

	// Set to free mode: days should not be counted.
	st = stateData{Commercial: false, FirstUse: now}
	writeState(stateFile, st)
	currentTime = now.AddDate(0, 0, 10)
	status, _ = checkLicense(stateFile)
	tu.AssertEqual(t, status, -2)
}

func TestLicenseKey(t *testing.T) {
	tempDir := tu.TestSetup(t)
	now := time.Now().UTC()

	stateFile := filepath.Join(tempDir, "state.json")
	registerLicenseKey(stateFile, "my_license_key")
	bytesIn, _ := os.ReadFile(stateFile)
	state := string(bytesIn)
	tu.AssertStringIn(t, state, "my_license_key")

	// Days from first use should indicate that product is registered.
	currentTime = now.AddDate(0, 0, evalDays+100)
	status, _ := checkLicense(stateFile)
	tu.AssertEqual(t, status, -1)

	// Reset the key and verify that the state file is gone.
	_, err := os.Stat(stateFile)
	tu.AssertEqual(t, errors.Is(err, os.ErrNotExist), false)
	resetRegistration(stateFile)
	_, err = os.Stat(stateFile)
	tu.AssertEqual(t, errors.Is(err, os.ErrNotExist), true)
}
