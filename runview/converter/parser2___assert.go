package converter

import (
	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementAssert(element *parser2.Assert) {
	// Assertion: convert the assertion expression to a temp function so it's evaluated only if the assertion fails.

	if element.Msg != nil {
		// Replace the message expression with a call to a temp function that will return the expression.
		tempFunc := self.getExprFunc(element.Msg, "", false)
		if tempFunc != nil {
			element.Msg = tempFunc
		}
	}

	// Process the test condition, which is always evaluated.
	self.convertBlock(element.Test, &convertBlockArgs{parentObj: element, parentAttr: "Test"})

	// Record an assert event.
	if self.detailed {
		loc := self.getPosition4int(element)
		self.addEvent("assert", &eventArgs{loc: loc})
	}

	if element.Msg != nil {
		self.addCode(sf("assert %s, %s", unparse(element.Test), unparse(element.Msg)))
	} else {
		self.addCode("assert " + unparse(element.Test))
	}
}

func (self *Converter) getPositionAssert(element *parser2.Assert) (int, int, int, int, bool) {
	startLine := element.P.Line - 1
	startCol := element.P.Col

	var endLine, endCol int
	if element.Msg != nil {
		_, _, endLine, endCol = self.getPosition(element.Msg)
	} else {
		_, _, endLine, endCol = self.getPosition(element.Test)
	}

	return startLine, startCol, endLine, endCol, false
}

func getExpressionsAssert(expressions *[]parser2.Expr, element *parser2.Assert) {
	getExpressions(expressions, element.Test)
	getExpressions(expressions, element.Msg)
}
