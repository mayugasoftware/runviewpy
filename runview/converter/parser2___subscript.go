package converter

import (
	"fmt"

	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementSubscript(element *parser2.Subscript, args *convertBlockArgs) {
	// Subscript, e.g. array[index]

	// Convert the reference to the collection.
	self.convertBlock(element.Value, &convertBlockArgs{parentObj: element, parentAttr: "Value"})

	// Convert the slice (index) part.
	self.convertBlock(element.Slice, &convertBlockArgs{parentObj: element, parentAttr: "Slice"})

	if !args.inAssignTarget {

		// Store the subscript in a temp variable.
		startLine, startCol, endLine, endCol := self.getPosition(element)
		tempVar := self.assignTempVar(unparse(element), [4]int{startLine, startCol, endLine, endCol})

		// Replace the subscript struct with a temp struct in the parent struct.
		self.setParentElement(tempVar, args.parentObj, args.parentAttr, args.parentIndexPtr)
	}
}

func (self *Converter) getPositionSubscript(element *parser2.Subscript) (int, int, int, int, bool) {
	// Get the position of the slice (collection name).
	startLine, startCol := element.P.Line-1, element.P.Col

	// Get the end of the index (inside []).
	_, _, endLine, endCol := self.getPosition(element.Slice)

	// Find the closing square bracket.
	endLine, endCol = self.findStrEnd("]", endLine, endCol)

	return startLine, startCol, endLine, endCol, true
}

func unparseSubscript(element *parser2.Subscript) string {

	// Remove parentheses from the slice if it's a tuple (not allowed inside a subscript).
	sliceUnparsed := unparse(element.Slice)
	_, isTuple := element.Slice.(*parser2.Tuple)
	if isTuple {
		sliceUnparsed = sliceUnparsed[1 : len(sliceUnparsed)-1]
	}

	return fmt.Sprintf("%s[%s]", unparse(element.Value), sliceUnparsed)
}

func getExpressionsSubscript(expressions *[]parser2.Expr, element *parser2.Subscript) {
	getExpressions(expressions, element.Value)
	getExpressions(expressions, element.Slice)
}
