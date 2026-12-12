package main

import (
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

func getProjectFiles(projectRoot string, includeCode, excludeCode []string) ([]string, string) {
	// Collect Python files to include in conversion and analysis.
	// filter can limit included file to certain directories or specific filenames.
	// Also return a project tree string in JavaScript format that will later be used by the HTML output.

	// Trim trailing file separator from all paths.
	projectRoot = strings.TrimSuffix(projectRoot, string(filepath.Separator))
	for i := range includeCode {
		includeCode[i] = strings.TrimSuffix(includeCode[i], string(filepath.Separator))
	}
	for i := range excludeCode {
		excludeCode[i] = strings.TrimSuffix(excludeCode[i], string(filepath.Separator))
	}

	projectFiles := []string{}
	projectTree := ""
	getFilesInDir(projectRoot, projectRoot, includeCode, excludeCode, &projectFiles, &projectTree)
	projectTree = strings.ReplaceAll(projectTree, ", ]", "")

	if len(projectFiles) == 0 {
		log.Fatalf("No Python files found in project: %s", projectRoot)
	}

	for i := range projectFiles {
		// Trim root dir from file paths so that all paths are relative to the root,
		projectFiles[i] = strings.TrimPrefix(projectFiles[i], projectRoot+"/")
	}

	return projectFiles, projectTree
}

func getFilesInDir(projectRoot, dir string, includeCode, excludeCode []string, collector *[]string, projectTree *string) {
	// Recursive function to find files.

	entries, _ := os.ReadDir(dir)
	if len(entries) == 0 {
		// Don't include empty directories in the project tree.
		return
	}

	if dir != projectRoot {
		parts := strings.Split(dir, "/")
		*projectTree += sf("['%s', ", parts[len(parts)-1])
	} else {
		rootStr := projectRoot
		if runtime.GOOS == "windows" {
			rootStr = strings.ReplaceAll(rootStr, "\\", "\\\\")
		}
		*projectTree += sf("['%s', ", rootStr)
	}

	for _, entry := range entries {
		fullPath := sf("%s/%s", dir, entry.Name())
		relPath := strings.TrimPrefix(fullPath, projectRoot+"/")
		skip := false
		for _, excl := range excludeCode {
			if strings.HasPrefix(relPath, excl) {
				// Directory of file on the exclusion list.
				skip = true
				break
			}
		}
		if skip {
			continue
		}
		if entry.IsDir() {
			// Recurse into a subdirectory.
			dirTree := ""
			getFilesInDir(projectRoot, fullPath, includeCode, excludeCode, collector, &dirTree)
			// Check that some files were included in this directory before adding to tree.
			if dirTree != sf("['%s'], ", entry.Name()) {
				*projectTree += dirTree
			}

		} else if strings.HasSuffix(entry.Name(), ".py") {
			skip := len(includeCode) > 0
			if skip {
				for _, incl := range includeCode {
					if strings.HasPrefix(relPath, incl) {
						// file not in the inclusion list.
						skip = false
						break
					}
				}
			}
			if skip {
				continue
			}

			// Add file to project tree.
			*collector = append(*collector, relPath)
			*projectTree += sf("'%s', ", entry.Name())
		}
	}

	// Remove trailing commas.
	treeCopy := *projectTree
	if dir != projectRoot {
		*projectTree = treeCopy[:len(treeCopy)-2] + "], "
	} else {
		*projectTree = treeCopy[:len(treeCopy)-2] + "]"
	}
}

func copyProject(projectRoot, tempDir string) string {
	// Copy the project to a temp directory.

	if tempDir == "" {
		tempDir, _ = os.MkdirTemp("", "")
	}
	err := os.CopyFS(tempDir, os.DirFS(projectRoot))
	if err != nil {
		log.Fatalf("Error copying directory: %s", projectRoot)
	}
	return tempDir
}
