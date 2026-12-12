package converter

import (
	tu "runview/testutils"
	"testing"
)

func TestFindStrEnd(t *testing.T) {

	var line, col int
	tempDir := tu.TestSetup(t)
	cc = NewConverter("root", "file", tempDir, "get_test", true, false)

	cc.codeLines = []string{"# comment", "Expression   # find me", "  , find me"}
	cc.commentLines = []bool{true, false, false}
	line, col = cc.findStrEnd("find me", 1, 10)
	// String in comment should be ignored.
	tu.AssertEqual(t, line, 2)
	tu.AssertEqual(t, col, 11)

	// Closing parenthesis for a tuple defined across multiple lines
	cc.codeLines = []string{"my_tuple = (1, 2", ", ", "  # Et tu, tuple? ()", "   3, # three", "4", "             )"}
	cc.commentLines = []bool{false, false, true, false, false, false}
	line, col = cc.findStrEnd(")", 0, 0)
	tu.AssertEqual(t, line, 5)
	tu.AssertEqual(t, col, 14)
}

func TestFindStrStart(t *testing.T) {

	var line, col int
	tempDir := tu.TestSetup(t)
	cc = NewConverter("root", "file", tempDir, "get_test", true, false)

	cc.codeLines = []string{"# comment", " find me here!", "Expression   # find me", "  , find me"}
	cc.commentLines = []bool{true, false, false, false}
	// Start at the very end.
	line, col = cc.findStrStart("find me", 3, 11)
	tu.AssertEqual(t, line, 3)
	tu.AssertEqual(t, col, 4)
	// Start one character before.
	// Should find the string in the 2nd line, skipping the instance in the comment.
	line, col = cc.findStrStart("find me", 3, 10)
	tu.AssertEqual(t, line, 1)
	tu.AssertEqual(t, col, 1)
}

func TestFindNextChar(t *testing.T) {

	tempDir := tu.TestSetup(t)
	cc = NewConverter("root", "file", tempDir, "get_test", true, false)

	cc.codeLines = []string{" (x, y, z  \t", ")", "func_call() # comment", "\tx = 13"}
	cc.commentLines = []bool{false, false, false, false}

	line, col, char := cc.findNextChar(0, 8)
	tu.AssertEqual(t, line, 0)
	tu.AssertEqual(t, col, 8)
	tu.AssertEqual(t, char, 'z')

	// Should traverse to the 2nd line.
	line, col, char = cc.findNextChar(0, 9)
	tu.AssertEqual(t, line, 1)
	tu.AssertEqual(t, col, 0)
	tu.AssertEqual(t, char, ')')

	// Should skip the comment.
	line, col, char = cc.findNextChar(2, 11)
	tu.AssertEqual(t, line, 3)
	tu.AssertEqual(t, col, 1)
	tu.AssertEqual(t, char, 'x')
}

func TestFindPreviousChar(t *testing.T) {

	tempDir := tu.TestSetup(t)
	cc = NewConverter("root", "file", tempDir, "get_test", true, false)

	cc.codeLines = []string{" (x, y, z  \t", ")", "func_call() + 4 # comment", "\tx = 13"}
	cc.commentLines = []bool{false, false, false, false}

	line, col, char := cc.findPreviousChar(1, 1)
	tu.AssertEqual(t, line, 1)
	tu.AssertEqual(t, col, 0)
	tu.AssertEqual(t, char, ')')

	// Should traverse back to the 1st line.
	line, col, char = cc.findPreviousChar(1, 0)
	tu.AssertEqual(t, line, 0)
	tu.AssertEqual(t, col, 8)
	tu.AssertEqual(t, char, 'z')

	// Should skip the tab and the comment.
	line, col, char = cc.findPreviousChar(3, 1)
	tu.AssertEqual(t, line, 2)
	tu.AssertEqual(t, col, 14)
	tu.AssertEqual(t, char, '4')
}
