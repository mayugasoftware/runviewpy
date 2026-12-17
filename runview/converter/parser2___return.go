package converter

import (
	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementReturn(element *parser2.Return) {
	// Return statement: process the value and record a return event.

	var returnStr string
	if element.Value != nil {
		self.convertBlock(element.Value, &convertBlockArgs{parentObj: element, parentAttr: "Value"})
		returnStr = "return " + unparse(element.Value)
	} else {
		returnStr = "return"
	}

	if self.detailed {
		// Record a return event for the whole statement just before the return executes.
		startLine, startCol, endLine, endCol := self.getPosition(element)
		self.addEvent("return", &eventArgs{loc: [4]int{startLine, startCol, endLine, endCol}})
	}

	self.addCode(returnStr)
}

func (self *Converter) getPositionReturn(element *parser2.Return) (int, int, int, int, bool) {
	startLine := element.P.Line - 1
	startCol := element.P.Col

	var endLine, endCol int
	if element.Value != nil {
		_, _, endLine, endCol = self.getPosition(element.Value)
	} else {
		// "return" keyword without a value
		endLine = startLine
		endCol = startCol + 6
	}

	return startLine, startCol, endLine, endCol, false
}

func getExpressionsReturn(expressions *[]parser2.Expr, element *parser2.Return) {
	getExpressions(expressions, element.Value)
}
