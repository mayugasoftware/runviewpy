package converter

import (
	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementAsyncWith(element *parser2.AsyncWith) {
	// With statement: process the WithItem elements left to right, then the body.

	if self.detailed {
		// Record a With event.
		startLine, startCol, _, _ := self.getPosition(element)
		_, _, endLine, endCol := self.getPosition(element.Items[len(element.Items)-1])
		endLine, endCol = self.findStrEnd(":", endLine, endCol)
		endLine, endCol, _ = self.findPreviousChar(endLine, endCol-1)
		self.addEvent("with", &eventArgs{loc: [4]int{startLine, startCol, endLine, endCol + 1}})
	}

	// Generate the with header line.
	withStr := "async with "
	for i, withItem := range element.Items {
		self.convertBlock(withItem, nil)
		withStr += unparse(withItem)
		if i < len(element.Items)-1 {
			withStr += ", "
		}
	}
	withStr += ":"

	self.addCode(withStr)
	self.increaseIndent()
	self.convertBlockSlice(element.Body)
	self.decreaseIndent()
}

func (self *Converter) getPositionAsyncWith(element *parser2.AsyncWith) (int, int, int, int, bool) {
	startLine := element.P.Line - 1
	startCol := element.P.Col
	startLine, startCol = self.findStrStart("async", startLine, startCol)

	// Find end of last element of the body.
	_, _, endLine, endCol := self.getPosition(element.Body[len(element.Body)-1])

	return startLine, startCol, endLine, endCol, false
}

func getExpressionsAsyncWith(expressions *[]parser2.Expr, element *parser2.AsyncWith) {
	for _, item := range element.Items {
		getExpressions(expressions, item)
	}
	getExpressions(expressions, element.Body)
}
