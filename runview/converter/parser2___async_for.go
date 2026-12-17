package converter

import (
	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementAsyncFor(element *parser2.AsyncFor) {
	// Asynchronous for loop: process like a regular for loop with a few changes to use asynchronous logic.

	// Record a For event.
	if self.detailed {
		startLine, startCol, _, _ := self.getPosition(element)
		_, _, endLine, endCol := self.getPosition(element.Iter)
		self.addEvent("for", &eventArgs{loc: [4]int{startLine, startCol, endLine, endCol}})
	}

	// Process the iterator.
	self.convertBlock(element.Iter, &convertBlockArgs{parentObj: element, parentAttr: "Iter"})

	// Recursively process the loop targets.
	self.convertAssignmentTarget(element.Target)

	self.addCode(sf("async for %s in %s:", unparse(element.Target), unparse(element.Iter)))

	// Process the loop body.
	self.increaseIndent()
	self.convertBlockSlice(element.Body)
	self.decreaseIndent()

	// Else block at end of for loop, always executes after the loop is done (unless a break occurs).
	if len(element.Orelse) > 0 {
		self.addCode("else:\n")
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

func (self *Converter) getPositionAsyncFor(element *parser2.AsyncFor) (int, int, int, int, bool) {
	startLine := element.P.Line - 1
	startCol := element.P.Col
	startLine, startCol = self.findStrStart("async", startLine, startCol)

	// Find end of last body element.
	var endLine, endCol int
	if len(element.Orelse) > 0 {
		_, _, endLine, endCol = self.getPosition(element.Orelse[len(element.Orelse)-1])
	} else {
		_, _, endLine, endCol = self.getPosition(element.Body[len(element.Body)-1])
	}

	return startLine, startCol, endLine, endCol, false
}

func getExpressionsAsyncFor(expressions *[]parser2.Expr, element *parser2.AsyncFor) {
	getExpressions(expressions, element.Iter)
	getExpressions(expressions, element.Target)
	getExpressions(expressions, element.Body)
	getExpressions(expressions, element.Orelse)
}
