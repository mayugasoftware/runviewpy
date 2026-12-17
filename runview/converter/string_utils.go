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

		var strPos int
		line := self.codeLines[lineIndex]

		for colIndex, char := range line {
			if lineIndex == startLine && colIndex < startCol {
				continue
			}
			if char == '#' {
				_, inString := self.hashChars[pos{lineIndex, colIndex}]
				if !inString {
					// Rest of line is a comment, trim.
					line = line[:colIndex]
					break
				}
			}
		}

		if lineIndex == startLine {
			strPos = strings.Index(line[startCol:], str)
			if strPos != -1 {
				strPos += startCol
			}

		} else {
			strPos = strings.Index(line, str)
		}

		if strPos != -1 {
			retLine = lineIndex
			retCol = strPos + len(str)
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

		var strPos int
		line := self.codeLines[lineIndex]

		if lineIndex == endLine {
			strPos = strings.LastIndex(line[:endCol], str)

		} else {
			// Ignore the part of the line that is a comment.
			// Warning: if there is a string with the "#" character it would be mistaken for a comment.
			// Ignore the part of the line that is a comment.
			offset := 0
			for {
				hashPos := strings.Index(line[offset:], "#")
				if hashPos != -1 {
					_, inString := self.hashChars[pos{lineIndex, hashPos + offset}]
					if !inString {
						// This is the beginning of a comment.
						line = line[:hashPos+offset]
					} else {
						// Hash character in a string, not a comment.
						offset += hashPos + 1
					}
				} else {
					break
				}
			}
			strPos = strings.LastIndex(line, str)
		}

		if strPos != -1 {
			retLine = lineIndex
			retCol = strPos
			break
		}
	}
	return retLine, retCol

} // findStrStart

func (self *Converter) findNextChar(startLine int, startCol int) (int, int, rune) {
	// Find the next non-whitespace, non-comment character, searching forward from a given position.

	for lineIndex := startLine; lineIndex < len(self.codeLines); lineIndex++ {

		var colOffset int
		line := self.codeLines[lineIndex]
		if lineIndex == startLine {
			line = line[startCol:]
			colOffset = startCol
		} else {
			colOffset = 0
		}

		byteOffset := 0
		for colIndex, char := range line {
			if char == '#' {
				_, inString := self.hashChars[pos{lineIndex, colIndex}]
				if !inString {
					break // Start of a comment, skip to next line
				}
			}
			if char != ' ' && char != '\t' {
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

		line := self.codeLines[lineIndex]
		if lineIndex == endLine {
			line = line[:endCol]

		} else {
			// Ignore the part of the line that is a comment.
			offset := 0
			for {
				hashPos := strings.Index(line[offset:], "#")
				if hashPos != -1 {
					_, inString := self.hashChars[pos{lineIndex, hashPos + offset}]
					if !inString {
						// This is the beginning of a comment.
						line = line[:hashPos+offset]
					} else {
						// Hash character in a string, not a comment.
						offset += hashPos + 1
					}
				} else {
					break
				}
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
