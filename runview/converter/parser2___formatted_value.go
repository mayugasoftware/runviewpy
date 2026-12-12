package converter

import (
	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementFormattedValue(element *parser2.FormattedValue, args *convertBlockArgs) {
	// Formatted value: convert the main expression, then the format specifier expression.

	// Process the value expression.
	self.convertBlock(element.Value, &convertBlockArgs{parentObj: element, parentAttr: "Value"})

	if element.FormatSpec != nil {
		// Process the format specification (always a JoinedStr if not nil).
		self.convertElementJoinedStr(element.FormatSpec.(*parser2.JoinedStr))
		joined, _ := element.FormatSpec.(*parser2.JoinedStr)
		if joined.QuoteString == "" {
			joined.QuoteString = "'"
		}
	}

	// If this is a self-documenting expression (f'{ x= }'), prepend a string to the actual evaluation.
	if element.SelfDoc != "" {
		endLine, endCol := element.EndP.Line-1, element.EndP.Col-1
		if element.FormatSpec != nil {
			endLine, endCol, _, _ = self.getPosition(element.FormatSpec)
			endLine, endCol = self.findStrStart(":", endLine, endCol)
		}
		if element.Conversion != -1 {
			endLine, endCol = self.findStrStart("!", endLine, endCol)
		}
		element.SelfDoc = self.extractCode(element.P.Line-1, element.P.Col+1, endLine, endCol)
	}
}

func (self *Converter) getPositionFormattedValue(element *parser2.FormattedValue) (int, int, int, int, bool) {
	startLine := element.P.Line - 1
	startCol := element.P.Col
	endLine := element.EndP.Line - 1
	endCol := element.EndP.Col

	if self.codeLines[endLine][endCol-1] != '}' {
		endLine, endCol = self.findStrStart("}", endLine, endCol-1)
		endCol += 1
	}

	return startLine, startCol, endLine, endCol, true
}

func unparseFormattedValue(element *parser2.FormattedValue) string {

	outStr := unparse(element.Value)

	if element.Conversion != -1 {
		outStr += "!" + string(rune(element.Conversion))
	}

	if element.FormatSpec != nil {
		outStr += ":{" + unparse(element.FormatSpec) + "}"
	}

	return outStr
}

func getExpressionsFormattedValue(expressions *[]parser2.Expr, element *parser2.FormattedValue) {
	getExpressions(expressions, element.Value)
	if element.FormatSpec != nil {
		getExpressionsJoinedStr(expressions, element.FormatSpec.(*parser2.JoinedStr))
	}
}
