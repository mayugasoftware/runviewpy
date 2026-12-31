package converter

import (
	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementIfExp(element *parser2.IfExp, args *convertBlockArgs) {
	// Ternary (inline) if: <true value> if test else <false value>

	// The test is always evaluated.
	self.convertBlock(element.Test, &convertBlockArgs{parentObj: element, parentAttr: "Test"})

	// Process the True case.
	tempTrue := self.getExprFunc(element.Body, "", false)
	if tempTrue != nil {
		element.Body = tempTrue
	}

	// Process the False case.
	tempFalse := self.getExprFunc(element.OrElse, "", false)
	if tempFalse != nil {
		element.OrElse = tempFalse
	}

	// Replace the whole expression with the a temp variable.
	startLine, startCol, endLine, endCol := self.getPosition(element)
	tempVar := self.assignTempVar(unparse(element), [4]int{startLine, startCol, endLine, endCol})
	self.setParentElement(tempVar, args.parentObj, args.parentAttr, args.parentIndexPtr)
}

func (self *Converter) getPositionIfExp(element *parser2.IfExp) (int, int, int, int, bool) {
	startLine, startCol, _, _ := self.getPosition(element.Body)
	_, _, endLine, endCol := self.getPosition(element.OrElse)

	return startLine, startCol, endLine, endCol, true
}

func unparseIfExp(element *parser2.IfExp) string {
	return sf("%s if %s else %s", unparse(element.Body), unparse(element.Test), unparse(element.OrElse))
}

func getExpressionsIfExp(expressions *[]parser2.Expr, element *parser2.IfExp) {
	getExpressions(expressions, element.Test)
	getExpressions(expressions, element.Body)
	getExpressions(expressions, element.OrElse)
}
