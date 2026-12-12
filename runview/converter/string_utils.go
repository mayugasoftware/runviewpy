package converter

import (
	"strings"
	"unicode/utf8"
)

func (self *Converter) findStrEnd(str string, startLine int, startCol int) (int, int) {
	// Find the end position of a string in the code, searching forward from a given position.

	var retLine int
	var retCol int = -1
	for lineIndex := startLine; lineIndex < len(self.codeLines); lineIndex++ {
		if self.commentLines[lineIndex] && lineIndex != startLine {
			continue
		}
		var pos int
		line := self.codeLines[lineIndex]

		if lineIndex == startLine {
			if strings.HasPrefix(strings.TrimLeft(line[startCol:], " \t"), "#") {
				continue // Rest of starting line is a comment.
			}
			pos = strings.Index(line[startCol:], str)
			if pos != -1 {
				pos += startCol
			}

		} else {
			pos = strings.Index(line, str)
		}

		if pos != -1 {
			retLine = lineIndex
			retCol = pos + len(str)
			break
		}
	}
	return retLine, retCol
}

func (self *Converter) findStrStart(str string, endLine int, endCol int) (int, int) {
	// Find the start position of a string in the code, searching backwards from a given position.

	var retLine int
	var retCol int = -1
	for lineIndex := endLine; lineIndex >= 0; lineIndex-- {
		if self.commentLines[lineIndex] {
			continue
		}
		var pos int
		line := self.codeLines[lineIndex]

		if lineIndex == endLine {
			pos = strings.LastIndex(line[:endCol], str)

		} else {
			// Ignore the part of the line that is a comment.
			// Warning: if there is a string with the "#" character it would be mistaken for a comment.
			commentPos := strings.Index(line, "#")
			if commentPos != -1 {
				line = line[:commentPos]
			}

			pos = strings.LastIndex(line, str)
		}

		if pos != -1 {
			retLine = lineIndex
			retCol = pos
			break
		}
	}
	return retLine, retCol

} // findStrStart

func (self *Converter) findNextChar(startLine int, startCol int) (int, int, rune) {
	// Find the next non-whitespace, non-comment character, searching forward from a given position.

	for lineIndex := startLine; lineIndex < len(self.codeLines); lineIndex++ {
		if self.commentLines[lineIndex] {
			continue
		}

		var colOffset int
		line := self.codeLines[lineIndex]
		if lineIndex == startLine {
			line = line[startCol:]
			colOffset = startCol
		} else {
			colOffset = 0
		}

		byteOffset := 0
		for _, char := range line {
			if char == '#' {
				break // Skip to next line
			} else if char != ' ' && char != '\t' {
				return lineIndex, colOffset + byteOffset, char
			}
			byteOffset += utf8.RuneLen(char)
		}
	}
	return -1, -1, 0
}

func (self *Converter) findPreviousChar(endLine int, endCol int) (int, int, rune) {
	// Find the previous non-whitespace, non-comment character, searching backwards from a given position.

	var char rune

	for lineIndex := endLine; lineIndex >= 0; lineIndex-- {
		if self.commentLines[lineIndex] {
			continue
		}

		line := self.codeLines[lineIndex]
		if lineIndex == endLine {
			line = line[:endCol]

		} else {
			// Ignore the part of the line that is a comment.
			// Warning: if there is a string with the '#' character, everything after '#' will be discarded.
			commentPos := strings.Index(line, "#")
			if commentPos != -1 {
				line = line[:commentPos]
			}
		}

		runes := []rune(line)
		byteOffset := len(line)
		for col := len(runes) - 1; col >= 0; col-- {
			char = runes[col]
			byteOffset -= utf8.RuneLen(char)
			if char != ' ' && char != '\t' && char != '\r' && char != '\n' {
				return lineIndex, byteOffset, char
			}
		}
	}

	// Nothing but whitespace found.
	return -1, -1, 0
}

func (self *Converter) extractCode(startLine, startCol, endLine, endCol int) string {
	outputStr := ""
	for lineIndex := startLine; lineIndex <= endLine; lineIndex++ {
		line := self.codeLines[lineIndex]
		if lineIndex == startLine {
			if startLine == endLine {
				outputStr += line[startCol:endCol]
			} else {
				outputStr += line[startCol:] + "\n"
			}
		} else if lineIndex == endLine {
			outputStr += line[:endCol]
		} else {
			outputStr += line + "\n"
		}
	}
	return outputStr
}

func escapeString(str string) string {
	str = strings.ReplaceAll(str, "\\", "\\\\")
	str = strings.ReplaceAll(str, "\t", "\\t")
	str = strings.ReplaceAll(str, "\r", "\\r")
	str = strings.ReplaceAll(str, "\n", "\\n")
	return str
}
