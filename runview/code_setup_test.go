package main

import (
	"path/filepath"
	tu "runview/testutils"
	"strings"
	"testing"
)

func TestGetProjectFiles(t *testing.T) {
	projectFiles, projectTree := getProjectFiles("code_setup_test_project", []string{}, []string{})
	expected := []string{
		"__init__.py", "src/GUI/gui.py", "src/audio_player.py", "src/audio_to_arrays.py", "src/board.py",
		"src/game.py", "src/piece.py", "src/piece_container.py", "src/segment.py",
		"test/__init__.py", "test/abstract_test.py", "test/test_audio_player.py", "test/test_board.py",
		"test/test_game.py", "test/test_segment.py"}
	tu.AssertEqual(t, len(projectFiles), len(expected))
	for i, file := range projectFiles {
		tu.AssertEqual(t, file, expected[i])
	}

	// With inclusion
	projectFiles, projectTree = getProjectFiles("code_setup_test_project",
		[]string{"test/", "src/GUI", "src/board.py"}, []string{})
	expected = []string{
		"src/GUI/gui.py", "src/board.py", "test/__init__.py", "test/abstract_test.py",
		"test/test_audio_player.py", "test/test_board.py", "test/test_game.py", "test/test_segment.py"}
	tu.AssertEqual(t, len(projectFiles), len(expected))
	for i, file := range projectFiles {
		tu.AssertEqual(t, file, expected[i])
		tu.AssertEqual(t, strings.Contains(projectTree, filepath.Base(file)), true)
	}

	// With exclusion
	projectFiles, projectTree = getProjectFiles("code_setup_test_project",
		[]string{}, []string{"test/", "src/GUI", "src/board.py"})
	expected = []string{
		"__init__.py", "src/audio_player.py", "src/audio_to_arrays.py", "src/game.py", "src/piece.py",
		"src/piece_container.py", "src/segment.py"}
	tu.AssertEqual(t, len(projectFiles), len(expected))
	for i, file := range projectFiles {
		tu.AssertEqual(t, file, expected[i])
		tu.AssertEqual(t, strings.Contains(projectTree, filepath.Base(file)), true)
	}
}
