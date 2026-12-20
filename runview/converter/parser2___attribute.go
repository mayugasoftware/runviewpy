package converter

import (
	"fmt"

	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementAttribute(element *parser2.Attribute, args *convertBlockArgs) {
	// Object attribute: obj.attr

	// Process the object name (could be a complex element like a function call).
	self.convertBlock(element.Value, &convertBlockArgs{parentObj: element, parentAttr: "Value"})

	if !args.inAssignTarget {

		// Store the attribute in a temp variable.
		startLine, startCol, endLine, endCol := self.getPosition(element)
		tempVar := self.assignTempVar(unparse(element), [4]int{startLine, startCol, endLine, endCol})

		// Replace the attribute struct with a temp struct in the parent struct.
		self.setParentElement(tempVar, args.parentObj, args.parentAttr, args.parentIndexPtr)
	}
}

func (self *Converter) getPositionAttribute(element *parser2.Attribute) (int, int, int, int, bool) {
	// Find coordinates of object name.
	startLine, startCol, endLine, endCol := self.getPosition(element.Value)

	// Find end of attribute starting from the dot (there may be some whitespace in between).
	_, _, endLine, endCol = self.getPosition(element.Value)
	endLine, endCol = self.findStrEnd(element.Attr, endLine, endCol)

	return startLine, startCol, endLine, endCol, true
}

func unparseAttribute(element *parser2.Attribute) string {
	unparsedValue := unparse(element.Value)
	_, isConst := element.Value.(*parser2.Constant)
	if isConst {
		unparsedValue = sf("(%s)", unparsedValue)
	}
	return fmt.Sprintf("%s.%s", unparsedValue, element.Attr)
}

func getExpressionsAttribute(expressions *[]parser2.Expr, element *parser2.Attribute) {
	getExpressions(expressions, element.Value)
}
