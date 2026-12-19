package converter

import (
	"strings"

	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementConstant(element *parser2.Constant) {
	// If this is a string and it has other strings concatenated to it (e.g., x = 'abc' f'def'),
	// process them recursively.
	if element.Concat != nil {
		self.convertBlock(element.Concat, &convertBlockArgs{parentObj: element, parentAttr: "Concat"})
	}
}

func (self *Converter) getPositionConstant(element *parser2.Constant) (int, int, int, int, bool) {
	startLine := element.P.Line - 1
	startCol := element.P.Col

	var endLine, endCol int

	switch element.Kind {
	case "str", "bytes", "int", "float":
		endLine = element.EndP.Line - 1
		endCol = element.EndP.Col

	case "True", "False", "None":
		endLine = element.P.Line - 1
		endCol = element.P.Col + len(unparse(element))

	default:
		endLine = startLine
		// Advance until hitting whitespace or a comment.
		endCol = startCol
		line := self.codeLines[endLine]
		for true {
			if endCol > len(self.codeLines[endLine])-1 {
				break
			}
			char := line[endCol]
			if !(isNumericChar[char] || ((char == '+' || char == '-') && (line[endCol-1] == 'e' || line[endCol-1] == 'E'))) {
				break
			}
			endCol++
		}
	}

	return startLine, startCol, endLine, endCol, true
}

func unparseConstant(element *parser2.Constant, isLiteral bool) string {
	// Constant is an int, float, complex, string, bytes, None, True,
	// False, or Ellipsis literal.
	switch element.Kind {

	case "str":
		unparsed := ""
		if isLiteral {
			if element.IsRawString {
				unparsed += "r"
			}
			if element.IsBytes {
				unparsed += "b"
			}
			unparsed += sf("%s%s%s", element.QuoteString, element.Value, element.QuoteString)
		} else {
			unparsed += sf("%s", element.Value)
		}
		if element.Concat != nil {
			unparsed += sf(" %s", unparse(element.Concat))
		}
		return unparsed

	case "int", "float":
		return sf("%s", element.Value)

	case "True", "False", "None":
		return element.Kind

	case "Ellipsis":
		return "..."

	default:
		return sf("%v", element.Value)
	}
}

func (self *Converter) scanQuoteString(element *parser2.Constant) {
	startLine := element.P.Line - 1
	startCol := element.P.Col

	// Determine if this is a raw string and/or bytes array.
	firstLine := self.codeLines[startLine]

	preString := ""
	var i int
	for i = startCol; i < len(firstLine); i++ {
		char := firstLine[i]
		if char == '\'' || char == '"' {
			break
		}
		preString += string(char)
	}
	element.IsRawString = strings.Contains(preString, "r") || strings.Contains(preString, "R")
	element.IsBytes = strings.Contains(preString, "b") || strings.Contains(preString, "B")

	// Determine the quote string.
	cursor := i
	if cursor < len(firstLine)-2 && firstLine[cursor+1] == firstLine[cursor] && firstLine[cursor+2] == firstLine[cursor] {
		element.QuoteString = firstLine[cursor : cursor+3]
	} else if cursor < len(firstLine) {
		element.QuoteString = string(firstLine[cursor])
	}
}

func (self *Converter) findHashCharsInString(element *parser2.Constant) {
	// Find '#' characters in strings and remember their location
	// so they are not mistakenly classified as comment indicators.

	startLine, startCol, endLine, endCol, _ := self.getPositionConstant(element)
	var firstPos, lastPos int
	for lineIdx := startLine; lineIdx <= endLine; lineIdx++ {
		line := self.codeLines[lineIdx]
		if lineIdx == startLine {
			firstPos = startCol
		} else {
			firstPos = 0
		}
		if lineIdx == endLine {
			lastPos = endCol
		} else {
			lastPos = len(line)
		}
		for colIdx := firstPos; colIdx < lastPos; colIdx++ {
			if line[colIdx] == '#' {
				self.hashChars[pos{lineIdx, colIdx}] = struct{}{}
			}
		}
	}
}

func getExpressionsConstant(expressions *[]parser2.Expr, element *parser2.Constant) {
	if element.Concat != nil {
		getExpressions(expressions, element.Concat)
	}
}
