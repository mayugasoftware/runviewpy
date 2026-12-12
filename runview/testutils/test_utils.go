package testutils

import (
	"os"
	"strings"
	"testing"
)

func TestSetup(t *testing.T) string {
	t.Helper()
	tempDir := t.TempDir()

	t.Cleanup(func() {
		os.RemoveAll(tempDir)
	})

	return tempDir
}

func AssertEqual[T comparable](t *testing.T, actual, expected T) {
	t.Helper()
	if actual != expected {
		t.Fatalf("\nGot:\n%v\nExpected:\n%v\n", actual, expected)
	}
}

func AssertStringsIn(t *testing.T, text string, expected []string) {
	// Verify that strings appear in the text in the order they are in the slice.
	// Also verify the accuracy of the amount of whitespace from the beginning of the line they are in.

	var positions []int

	for i, str := range expected {

		// Verify that string is there.
		pos := strings.Index(text, str)
		if pos == -1 {
			t.Fatalf("String not found in text:\n%s", str)
		}
		positions = append(positions, pos)

		// Verify indent.
		if pos > 0 && (text[pos-1] == ' ' || text[pos-1] == '\t') {
			// No indent when indent expected.
			t.Fatalf("Too much indent found for string:\n%s", str)
		}

		// Replace substring with a blank string, in case the same substring repeats in the slice.
		text = text[:pos] + strings.Repeat("-", len(str)) + text[pos+len(str):]

		// Verify order of strings.
		if str != "" && i > 0 && positions[i] <= positions[i-1] {
			t.Fatalf("String unexpectedly appears before a previous string:\n%s\nbefore:\n%s", str, expected[i-1])
		}
	}
}

func AssertStringsInIgnoreIndent(t *testing.T, text string, expected []string) {
	var positions []int
	for i, str := range expected {
		pos := strings.Index(text, str)
		if pos == -1 {
			t.Fatalf("String not found in text:\n%s", str)
		}
		positions = append(positions, pos)
		text = text[:pos] + strings.Repeat("-", len(str)) + text[pos+len(str):]
		if str != "" && i > 0 && positions[i] <= positions[i-1] {
			t.Fatalf("String unexpectedly appears before a previous string:\n%s\nbefore:\n%s", str, expected[i-1])
		}
	}
}

func AssertStringIn(t *testing.T, text string, expected string) {
	AssertStringsInIgnoreIndent(t, text, []string{expected})
}

func AssertStringsNotIn(t *testing.T, text string, unexpected []string) {
	for _, str := range unexpected {
		pos := strings.Index(text, str)
		if pos != -1 {
			t.Fatalf("String unexpectedly found: %s", str)
		}
	}
}

func GenerateCode(elements []string) string {
	// Generate a code string from string slice.
	// "+" increades indentation by one level, "-" unindents.
	indent := ""
	codeStr := ""
	for _, element := range elements {
		switch element {
		case "+":
			indent += "    "
		case "-":
			indent = indent[:len(indent)-4]
		default:
			codeStr += indent + element + "\n"
		}
	}
	return codeStr
}
