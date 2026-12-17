package converter

import (
	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementYield(element *parser2.Yield) {
	// Yield expression / statement: process the value and record a yield event.

	if element.Value != nil {
		self.convertBlock(element.Value, &convertBlockArgs{parentObj: element, parentAttr: "Value"})
	}

	// Record a yield event.
	if self.detailed {
		self.addEvent("yield", &eventArgs{loc: self.getPosition4int(element)})
	}

	// If this is used as an expression in another expression, we preserve the parentheses around it.
	startLine, startCol, endLine, endCol := self.getPosition(element)
	if self.codeLines[startLine][startCol] == '(' && self.codeLines[endLine][endCol-1] == ')' {
		element.InParens = true
	}

}

func (self *Converter) getPositionYield(element *parser2.Yield) (int, int, int, int, bool) {
	startLine := element.P.Line - 1
	startCol := element.P.Col

	var endLine, endCol int
	if element.Value != nil {
		_, _, endLine, endCol = self.getPosition(element.Value)
	} else {
		// "yield" keyword without a value
		endLine = startLine
		endCol = startCol + 5
	}

	return startLine, startCol, endLine, endCol, true
}

func unparseYield(element *parser2.Yield) string {
	outStr := ""

	if element.InParens {
		outStr += "("
	}

	outStr += "yield"

	if element.Value != nil {
		outStr += sf(" %s", unparse(element.Value))
	}

	if element.InParens {
		outStr += ")"
	}

	return outStr
}

func getExpressionsYield(expressions *[]parser2.Expr, element *parser2.Yield) {
	getExpressions(expressions, element.Value)
}
