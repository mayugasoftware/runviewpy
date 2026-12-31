package converter

import (
	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementWhile(element *parser2.While) {
	// While loop: convert the test expression to a temp function for evaluation.

	if self.detailed {
		// Record a While event.
		startLine, startCol, _, _ := self.getPosition(element)
		_, _, endLine, endCol := self.getPosition(element.Test)
		self.addEvent("while", &eventArgs{loc: [4]int{startLine, startCol, endLine, endCol}})
	}

	// Process the loop condition.
	tempFunc := self.getExprFunc(element.Test, "", false)
	if tempFunc != nil {
		element.Test = tempFunc
	}

	self.addCode(sf("while %s:", unparse(element.Test)))

	// Process the loop body.
	self.increaseIndent()
	self.convertBlockSlice(element.Body)
	self.decreaseIndent()

	// Else block
	if len(element.Orelse) > 0 {
		self.addCode("else:")
		self.increaseIndent()

		if self.detailed {
			// Record an Else event.
			startLine, startCol, _, _ := self.getPosition(element.Orelse[0])
			startLine, startCol = self.findStrStart("else", startLine, startCol)
			self.addEvent("else", &eventArgs{loc: [4]int{startLine, startCol, startLine, startCol + 4}})
		}

		self.convertBlockSlice(element.Orelse)
		self.decreaseIndent()
	}
}

func (self *Converter) getPositionWhile(element *parser2.While) (int, int, int, int, bool) {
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

func getExpressionsWhile(expressions *[]parser2.Expr, element *parser2.While) {
	getExpressions(expressions, element.Test)
	getExpressions(expressions, element.Body)
	getExpressions(expressions, element.Orelse)
}
