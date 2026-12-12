package htmlgen

import (
	tu "runview/testutils"
	"testing"
)

func TestWriteHtml(t *testing.T) {
	hg := HtmlGenerator{
		ProjectRoot: "test_data",
		ProjectTree: "['test_data', ['src', 'file1.py', 'file2.py'], 'run.py', 'data.csv']",
		PythonCode: map[string]string{
			"run.py":    "This is run.py code line 1\nline 2\n    line 3",
			"server.py": "This is server.py code",
		},
		EventTypes: []string{"get", "set", "call", "post", "return"},
		EventFiles: []string{"run.py", "src/file1.py", "src/file2.py"},
	}

	htmlCode := hg.WriteHtml("temp.html")

	// css styles should be embedded in the script section.
	tu.AssertStringsInIgnoreIndent(t, htmlCode, []string{
		"<style>", "html, body {", ".main-view {", ".events-table {", "</style>"})

	// Python project information
	tu.AssertStringsInIgnoreIndent(t, htmlCode, []string{hg.ProjectTree, hg.PythonCode["server.py"]})
	tu.AssertStringsInIgnoreIndent(t, htmlCode, []string{
		hg.PythonCode["run.py"], "['run.py', 'src/file1.py', 'src/file2.py']",
	})

	// Recorded events
	tu.AssertStringsInIgnoreIndent(t, htmlCode, []string{
		"recordedEvents = [", "1,2,16,23,16,26,'int',5", "3,0,4,13,4", "0,1,5,11,5,13,'float',3.14159",
		"['get', 'set', 'call', 'post', 'return']",
	})
}
