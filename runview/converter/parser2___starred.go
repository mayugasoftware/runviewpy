package converter

import (
	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementStarred(element *parser2.Starred, args *convertBlockArgs) {
	// Starred expression: process the expression.
	// No get operation on the unpacked result.

	self.convertBlock(element.Value, &convertBlockArgs{parentObj: element, parentAttr: "Value",
		inAssignTarget: args.inAssignTarget})
}

func (self *Converter) getPositionStarred(element *parser2.Starred) (int, int, int, int, bool) {
	startLine := element.P.Line - 1
	startCol := element.P.Col
	_, _, endLine, endCol := self.getPosition(element.Value)
	return startLine, startCol, endLine, endCol, false
}

func unparseStarred(element *parser2.Starred) string {
	return "*" + unparse(element.Value)
}

func getExpressionsStarred(expressions *[]parser2.Expr, element *parser2.Starred) {
	getExpressions(expressions, element.Value)
}
