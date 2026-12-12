package converter

import (
	"fmt"

	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementBinOp(element *parser2.BinOp, args *convertBlockArgs) {
	// Convert both sides of the operation.
	self.convertBlock(element.Left, &convertBlockArgs{parentObj: element, parentAttr: "Left"})
	self.convertBlock(element.Right, &convertBlockArgs{parentObj: element, parentAttr: "Right"})

	// Store the result of the operation in a temp variable.
	startLine, startCol, endLine, endCol := self.getPosition(element)
	tempVar := self.assignTempVar(unparse(element), [4]int{startLine, startCol, endLine, endCol})

	// Replace the BinOp struct with a temp struct in the parent struct.
	self.setParentElement(tempVar, args.parentObj, args.parentAttr, args.parentIndexPtr)
}

func (self *Converter) getPositionBinOp(element *parser2.BinOp) (int, int, int, int, bool) {
	startLine, startCol, _, _ := self.getPosition(element.Left)
	_, _, endLine, endCol := self.getPosition(element.Right)

	return startLine, startCol, endLine, endCol, true
}

func unparseBinOp(element *parser2.BinOp) string {
	return fmt.Sprintf("%s %s %s", unparse(element.Left), binOpStrings[element.Op], unparse(element.Right))
}

func getExpressionsBinOp(expressions *[]parser2.Expr, element *parser2.BinOp) {
	getExpressions(expressions, element.Left)
	getExpressions(expressions, element.Right)
}
