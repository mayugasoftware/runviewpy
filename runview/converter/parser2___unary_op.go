package converter

import (
	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementUnaryOp(element *parser2.UnaryOp, args *convertBlockArgs) {
	// +, -, ~ or "not" before a constant should be treated as a regular number, So no event is recorded.
	// Such unary ops are evaluated by Python before compilation (folded).
	// Otherwise, process the operand and assign to a temp variable.
	_, isConst := element.Operand.(*parser2.Constant)
	if !isConst {
		self.convertBlock(element.Operand, &convertBlockArgs{parentObj: element, parentAttr: "Operand"})
		startLine, startCol, endLine, endCol := self.getPosition(element)
		tempVar := self.assignTempVar(unparse(element), [4]int{startLine, startCol, endLine, endCol})
		self.setParentElement(tempVar, args.parentObj, args.parentAttr, args.parentIndexPtr)
	} else {
		element.IsConst = true
	}
}

func (self *Converter) getPositionUnaryOp(element *parser2.UnaryOp) (int, int, int, int, bool) {
	startLine := element.P.Line - 1
	startCol := element.P.Col
	_, _, endLine, endCol := self.getPosition(element.Operand)

	return startLine, startCol, endLine, endCol, true
}

func unparseUnaryOp(element *parser2.UnaryOp) string {
	if element.IsConst {
		return sf("(%s%s)", unaryOpStrings[element.Op], unparse(element.Operand))
	} else {
		return unaryOpStrings[element.Op] + unparse(element.Operand)
	}
}

func getExpressionsUnaryOp(expressions *[]parser2.Expr, element *parser2.UnaryOp) {
	getExpressions(expressions, element.Operand)
}
