package converter

import (
	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementWithItem(element *parser2.WithItem) {
	// With item: process the context manager object, then process the target.
	// Both can be complex expressions.

	self.convertBlock(element.ContextExpr, &convertBlockArgs{parentObj: element, parentAttr: "ContextExpr"})

	if element.OptionalVars != nil {
		// Optional variable ("as X") should be processed as an assignment.
		self.convertBlock(element.OptionalVars, &convertBlockArgs{parentObj: element, parentAttr: "OptionalVars", inAssignTarget: true})
		startLine, startCol, endLine, endCol := self.getPosition(element.OptionalVars)
		if self.detailed {
			self.addSet([4]int{startLine, startCol, endLine, endCol})
		}
	}
}

func (self *Converter) getPositionWithItem(element *parser2.WithItem) (int, int, int, int, bool) {
	startLine, startCol, endLine, endCol := self.getPosition(element.ContextExpr)

	if element.OptionalVars != nil {
		_, _, endLine, endCol = self.getPosition(element.OptionalVars)
	}

	return startLine, startCol, endLine, endCol, true
}

func unparseWithItem(element *parser2.WithItem) string {
	outStr := unparse(element.ContextExpr)

	if element.OptionalVars != nil {
		outStr += " as " + unparse(element.OptionalVars)
	}

	return outStr
}

func getExpressionsWithItem(expressions *[]parser2.Expr, element *parser2.WithItem) {
	getExpressions(expressions, element.ContextExpr)
	getExpressions(expressions, element.OptionalVars)
}
