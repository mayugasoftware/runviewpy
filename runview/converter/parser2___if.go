package converter

import (
	"fmt"

	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementIf(element *parser2.If) {
	// Regular if statement: process the condition, then body, then else block.

	if self.detailed {
		// Record an If event.
		startLine, startCol, _, _ := self.getPosition(element)
		_, _, endLine, endCol := self.getPosition(element.Test)
		self.addEvent("if", &eventArgs{loc: [4]int{startLine, startCol, endLine, endCol}})
	}

	// Process the if condition.
	self.convertBlock(element.Test, &convertBlockArgs{parentObj: element, parentAttr: "Test"})
	self.addCode(fmt.Sprintf("if %s:", unparse(element.Test)))
	self.increaseIndent()

	// Process the if body.
	self.convertBlockSlice(element.Body)
	self.decreaseIndent()

	// Process the else block (elifs will translate to additional nested if blocks).
	if len(element.Orelse) > 0 {
		self.addCode("else:")
		self.increaseIndent()

		if self.detailed {
			// Record an Else event.
			_, _, startLine, startCol := self.getPosition(element.Body[len(element.Body)-1])
			startLine, startCol = self.findStrEnd("el", startLine, startCol) // else of elif
			self.addEvent("else", &eventArgs{loc: [4]int{startLine, startCol - 2, startLine, startCol + 2}})
		}

		self.convertBlockSlice(element.Orelse)
		self.decreaseIndent()
	}
}

func (self *Converter) getPositionIf(element *parser2.If) (int, int, int, int, bool) {
	startLine := element.P.Line - 1
	startCol := element.P.Col

	// Find end of last body element.
	var endLine, endCol int
	if len(element.Orelse) > 0 {
		_, _, endLine, endCol = self.getPosition(element.Orelse[len(element.Orelse)-1])
	} else {
		_, _, endLine, endCol = self.getPosition(element.Body[len(element.Body)-1])
	}

	return startLine, startCol, endLine, endCol, false
}

func getExpressionsIf(expressions *[]parser2.Expr, element *parser2.If) {
	getExpressions(expressions, element.Test)
	getExpressions(expressions, element.Body)
	getExpressions(expressions, element.Orelse)
}
