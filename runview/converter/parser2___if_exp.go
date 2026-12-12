package converter

import (
	"fmt"

	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementIfExp(element *parser2.IfExp, args *convertBlockArgs) {
	// Ternary (inline) if: <true value> if test else <false value>
	// Convert to a regular if/else block.

	// The test is always evaluated.
	self.convertBlock(element.Test, &convertBlockArgs{parentObj: element, parentAttr: "Test"})

	self.addCode(fmt.Sprintf("if %s:", unparse(element.Test)))

	// Temp variable to store the end result.
	tempName := self.getTempVar()

	// Process the True case.
	self.increaseIndent()
	self.convertBlock(element.Body, &convertBlockArgs{parentObj: element, parentAttr: "Body"})
	self.addCode(fmt.Sprintf("%s = %s", tempName, unparse(element.Body)))
	self.decreaseIndent()

	self.addCode("else:")

	// Process the False case.
	self.increaseIndent()
	self.convertBlock(element.OrElse, &convertBlockArgs{parentObj: element, parentAttr: "OrElse"})
	self.addCode(fmt.Sprintf("%s = %s", tempName, unparse(element.OrElse)))
	self.decreaseIndent()

	// Get event for entire expression.
	startLine, startCol, endLine, endCol := self.getPosition(element)
	tempVar := tempStruct{name: tempName,
		startLine: startLine, startCol: startCol, endLine: endLine, endCol: endCol}
	self.addGet(tempName, [4]int{startLine, startCol, endLine, endCol})

	// Replace the whole expression with the temp variable.
	self.setParentElement(&tempVar, args.parentObj, args.parentAttr, args.parentIndexPtr)
}

func (self *Converter) getPositionIfExp(element *parser2.IfExp) (int, int, int, int, bool) {
	startLine, startCol, _, _ := self.getPosition(element.Body)
	_, _, endLine, endCol := self.getPosition(element.OrElse)

	return startLine, startCol, endLine, endCol, true
}

func getExpressionsIfExp(expressions *[]parser2.Expr, element *parser2.IfExp) {
	getExpressions(expressions, element.Test)
	getExpressions(expressions, element.Body)
	getExpressions(expressions, element.OrElse)
}
