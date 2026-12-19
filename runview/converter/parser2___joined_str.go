package converter

import (
	"strings"

	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementJoinedStr(element *parser2.JoinedStr) {
	// Joined string: process each value (string or formatted value) from left to right.

	for i, value := range element.Values {
		// Process the dynamic values (interpolations).
		_, isStr := value.(*parser2.Constant)
		if !isStr {
			self.convertBlock(value, &convertBlockArgs{parentObj: element, parentAttr: "Values", parentIndexPtr: &i})
		}
	}

	// If the element has other strings concatenated to it (e.g., x = f'abc_{x}_' 'def'),
	// process them recursively.
	if element.Concat != nil {
		self.convertBlock(element.Concat, &convertBlockArgs{parentObj: element, parentAttr: "Concat"})
	}
}

func (self *Converter) getPositionJoinedStr(element *parser2.JoinedStr) (int, int, int, int, bool) {

	startLine := element.P.Line - 1
	startCol := element.P.Col
	endLine := element.EndP.Line - 1
	endCol := element.EndP.Col

	return startLine, startCol, endLine, endCol, true
}

func unparseJoinedStr(element *parser2.JoinedStr, inFormatSpec bool) string {
	unparsed := ""

	if !inFormatSpec {
		// JoinedStr inside the spec part of a formatted value doesn't need quotes.
		if element.IsRawString {
			unparsed += sf("fr%s", element.QuoteString)
		} else {
			unparsed += sf("f%s", element.QuoteString)
		}
	}

	for _, value := range element.Values {
		// After conversion, values can be either a constrant string or a formatted value.
		strValue, isStr := value.(*parser2.Constant)
		if isStr {
			unparsedStr := unparseConstant(strValue, false)
			unparsedStr = strings.ReplaceAll(unparsedStr, "{", "{{")
			unparsedStr = strings.ReplaceAll(unparsedStr, "}", "}}")
			unparsed += unparsedStr
		} else {
			form := value.(*parser2.FormattedValue)
			if form.SelfDoc == "" {
				unparsed += sf("{%s}", unparse(value))
			} else {
				// If this is a self-documenting expression (f'{ x= }'), prepend a string to the actual evaluation.
				unparsed += sf("{'%s'}{%s}", form.SelfDoc, unparse(value))
			}
		}
	}

	if !inFormatSpec {
		unparsed += element.QuoteString
	}

	if element.Concat != nil {
		concatUnparsed := unparse(element.Concat)
		unparsed += sf(" %s", concatUnparsed)
	}

	return unparsed
}

func (self *Converter) scanQuoteJoinedStr(element *parser2.JoinedStr) {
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

	// Determine the quote string.
	cursor := i
	if cursor < len(firstLine)-2 && firstLine[cursor+1] == firstLine[cursor] && firstLine[cursor+2] == firstLine[cursor] {
		element.QuoteString = firstLine[cursor : cursor+3]
	} else if cursor < len(firstLine) {
		element.QuoteString = string(firstLine[cursor])
	}
}

func getExpressionsJoinedStr(expressions *[]parser2.Expr, element *parser2.JoinedStr) {
	getExpressions(expressions, element.Values)
	getExpressions(expressions, element.Concat)
}
