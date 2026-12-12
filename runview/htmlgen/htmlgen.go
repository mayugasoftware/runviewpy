package htmlgen

import (
	"bufio"
	"embed"
	"encoding/base64"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

var sf = fmt.Sprintf

//go:embed javascript/*
var javascriptFS embed.FS

type HtmlGenerator struct {
	AppName string

	ProjectRoot string

	// Project directory tree.
	// Directories are represented by slices with dir name as first element, files are represented by strings.
	ProjectTree string

	// All possible event types (recorded as numbers to reduce output size).
	EventTypes []string

	// All project files (recorded as numbers to reduce output size).
	EventFiles []string

	// Original python code of the analyzed project files (already read for conversion).
	PythonCode map[string]string

	Verbose bool
}

func (self *HtmlGenerator) WriteHtml(htmlFilename string) string {
	// Create the main HTML output file that contains everything required for browsing events,
	// including the original source code.

	var htmlCode strings.Builder
	ind1 := "    "
	ind2 := ind1 + ind1
	ind3 := ind2 + ind1
	ind4 := ind3 + ind1

	htmlCode.WriteString(sf("<!DOCTYPE html>\n<html lang=\"en\">\n%s<head>\n%s<style>\n", ind1, ind2))

	jsDir := "javascript"

	// CSS styles
	htmlCode.WriteString(self.getTextFromFile(sf("%s/%s", jsDir, "styles.css"), ind3))
	htmlCode.WriteString(sf("%s</style>\n%s</head>\n\n", ind2, ind1))

	htmlCode.WriteString(sf("%s<body>\n%s<script>\n", ind1, ind2))

	// Add images as base64 arrays.
	htmlCode.WriteString(sf("%simages_base64 = {}\n", ind3))
	imgNames := []string{"close", "dir", "downstream", "file", "from", "go", "home", "next", "parent", "previous", "to"}
	for _, imgName := range imgNames {
		base64Str := self.getImageBase64(sf("%s/%s/%s.png", jsDir, "images", imgName))
		htmlCode.WriteString(sf("%simages_base64['%s'] = %s", ind3, imgName, base64Str))
	}
	htmlCode.WriteByte('\n')

	// Add JavaScript code for the GUI.
	jsFiles := []string{"config", "utils", "events", "code", "code-display", "events-display", "file-view",
		"file-selector", "browser-view", "main-view"}

	for _, jsFile := range jsFiles {
		jsStr := self.getTextFromFile(sf("%s/%s/%s.js", jsDir, "src", jsFile), ind3)

		// Replace image file references with references to the converted base64 strings.
		jsStr = strings.Replace(jsStr, "`images/${name}.png`", "images_base64[name]", 1)
		pos := 0
		for pos != -1 {
			nextPos := strings.Index(jsStr[pos:], "'images/")
			if nextPos != -1 {
				pos = nextPos + pos
				imgRef := jsStr[pos+8 : pos+strings.Index(jsStr[pos:], ".png")]
				jsStr = jsStr[0:pos] + sf("images_base64['%s']", imgRef) + jsStr[pos+len(imgRef)+13:]
			} else {
				pos = -1
			}
		}

		htmlCode.WriteString(jsStr)
		htmlCode.WriteByte('\n')
	}
	htmlCode.WriteByte('\n')

	// Add project tree in JavaScript syntax.
	htmlCode.WriteString(sf("%sprojectTree = %s\n\n", ind3, self.ProjectTree))

	// Add code for all the Python files included in the analysis.
	htmlCode.WriteString(sf("%spythonCode = {\n", ind3))
	for filename, code := range self.PythonCode {
		htmlCode.WriteString(sf("'%s':\n", filename))
		// The whole code string is inside backticks, so three things need to be escaped:
		// backticks, interpolation sequences, backslashes.
		// Also specifically handle strings that look like "script" tags.
		code = strings.ReplaceAll(code, "\\", "\\\\")
		code = strings.ReplaceAll(code, "`", "\\`")
		code = strings.ReplaceAll(code, "${", "\\${")
		codeLower := strings.ToLower(code)
		scriptPos := []int{}
		offset := 0
		for {
			pos := strings.Index(codeLower, "script")
			if pos == -1 {
				break
			}
			scriptPos = append(scriptPos, pos+offset)
			offset += pos + 6
			codeLower = codeLower[pos+6:]
		}
		offset = 0
		for _, pos := range scriptPos {
			code = code[:pos+3+offset] + "`+`" + code[pos+3+offset:]
			offset += 3
		}
		htmlCode.WriteString(sf("`%s`,\n\n", code))
	}
	htmlCode.WriteString(sf("%s}\n\n", ind3))

	// Add arrays with recorded events.
	htmlCode.WriteString(sf("%srecordedEvents = [\n", ind3))
	recordedFiles, err := os.ReadDir(filepath.Join(self.ProjectRoot, "recorder_output"))
	if err != nil || len(recordedFiles) == 0 {
		log.Fatalf("Error reading recorded events from: %s", self.ProjectRoot)
	}

	for _, recFile := range recordedFiles {
		htmlCode.WriteString(self.getRecordedEvents(recFile.Name(), ind4))
	}
	htmlCode.WriteString(sf("%s]\n\n", ind3))

	// Write the event types into the JavaScript code so it can translate indices in events to event types.
	htmlCode.WriteString(sf("%seventTypeCodes = [", ind3))
	for i, eventType := range self.EventTypes {
		if i > 0 {
			htmlCode.WriteString(", ")
		}
		htmlCode.WriteString(sf("'%s'", eventType))
	}
	htmlCode.WriteString("]\n\n")

	// Write the python filenames into the JavaScript code so it can translate indices in events to filenames.
	htmlCode.WriteString(sf("%seventFileCodes = [", ind3))
	for i, eventFile := range self.EventFiles {
		if i > 0 {
			htmlCode.WriteString(", ")
		}
		htmlCode.WriteString(sf("'%s'", eventFile))
	}
	htmlCode.WriteString("]\n\n")

	// Write main app code.
	jsStr := self.getTextFromFile(sf("%s/%s", jsDir, "app.js"), ind3)
	jsStr = strings.Replace(jsStr, "appName = ''", sf("appName = '%s'", self.AppName), 1)
	htmlCode.WriteString(sf("%s\n", jsStr))

	htmlCode.WriteString("\n\t\t</script>\n\t</body>\n</html>\n")

	// Write the output file.
	if htmlFilename != "" {
		err = os.WriteFile(htmlFilename, []byte(htmlCode.String()), 0644)
		if err != nil {
			panic(err)
		}
	}

	return htmlCode.String()
}

func (self *HtmlGenerator) getTextFromFile(fileName string, indent string) string {
	// Read a template file (JavaScript or CSS) and return the indented text.
	file, _ := javascriptFS.Open(fileName)
	defer file.Close()
	scanner := bufio.NewScanner(file)
	var text strings.Builder
	for scanner.Scan() {
		text.WriteString(sf("%s%s\n", indent, scanner.Text()))
	}
	return text.String()
}

func (self *HtmlGenerator) getImageBase64(imageFilename string) string {
	// Convert an image file to a base64 array that goes into the output HTML as text.
	// Assumes all images are PNG.
	data, err := javascriptFS.ReadFile(imageFilename)
	_ = err
	encoded := base64.StdEncoding.EncodeToString(data)
	return sf("'data:image/png;base64,%s'\n", encoded)
}

func (self *HtmlGenerator) getRecordedEvents(eventsFilename string, indent string) string {
	// Read a file with events written by the recorder and output them in JavaScript array syntax.
	file, _ := os.Open(filepath.Join(self.ProjectRoot, "recorder_output", eventsFilename))
	defer file.Close()
	scanner := bufio.NewScanner(file)
	var eventsStr strings.Builder
	for scanner.Scan() {
		eventsStr.WriteString(sf("%s[%s],\n", indent, scanner.Text()))
	}
	return eventsStr.String()
}
