package converter

import (
	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementYieldFrom(element *parser2.YieldFrom) {
	// "yield from" expression / statement: process the value and record a yield event.

	self.convertBlock(element.Value, &convertBlockArgs{parentObj: element, parentAttr: "Value"})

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

func (self *Converter) getPositionYieldFrom(element *parser2.YieldFrom) (int, int, int, int, bool) {
	startLine := element.P.Line - 1
	startCol := element.P.Col
	_, _, endLine, endCol := self.getPosition(element.Value)

	return startLine, startCol, endLine, endCol, true
}

func unparseYieldFrom(element *parser2.YieldFrom) string {
	outStr := ""

	if element.InParens {
		outStr += "("
	}

	outStr += sf("yield from %s", unparse(element.Value))

	if element.InParens {
		outStr += ")"
	}

	return outStr
}

func getExpressionsYieldFrom(expressions *[]parser2.Expr, element *parser2.YieldFrom) {
	getExpressions(expressions, element.Value)
}
