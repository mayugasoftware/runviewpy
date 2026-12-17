package converter

import (
	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementRaise(element *parser2.Raise) {
	// Raise statement: process the exception expression, then the cause expression.

	if element.Exc != nil {
		self.convertBlock(element.Exc, &convertBlockArgs{parentObj: element, parentAttr: "Exc"})
	}

	if element.Cause != nil {
		self.convertBlock(element.Cause, &convertBlockArgs{parentObj: element, parentAttr: "Cause"})
	}

	if self.detailed {
		// Record a raise event.
		self.addEvent("raise", &eventArgs{loc: self.getPosition4int(element)})
	}

	// Raise the exeption.
	self.addCode(unparse(element))
}

func (self *Converter) getPositionRaise(element *parser2.Raise) (int, int, int, int, bool) {
	startLine := element.P.Line - 1
	startCol := element.P.Col

	var endLine, endCol int
	if element.Cause != nil {
		_, _, endLine, endCol = self.getPosition(element.Cause)

	} else if element.Exc != nil {
		// Raise without a cause
		_, _, endLine, endCol = self.getPosition(element.Exc)

	} else {
		endLine = startLine
		endCol = startCol + 5
	}

	return startLine, startCol, endLine, endCol, false
}

func unparseRaise(element *parser2.Raise) string {
	raiseStr := "raise"

	if element.Exc != nil {
		raiseStr += " " + unparse(element.Exc)

		if element.Cause != nil {
			raiseStr += " from " + unparse(element.Cause)
		}
	}

	return raiseStr
}

func getExpressionsRaise(expressions *[]parser2.Expr, element *parser2.Raise) {
	if element.Exc != nil {
		getExpressions(expressions, element.Exc)
	}
	if element.Cause != nil {
		getExpressions(expressions, element.Cause)
	}
}
