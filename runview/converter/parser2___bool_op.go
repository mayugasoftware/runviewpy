package converter

import (
	"strings"

	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementBoolOp(element *parser2.BoolOp, args *convertBlockArgs) {
	// Boolean operator: Not all elements are evaluated, it depends on the result of the operators so far.
	// e.g., (1 == 2 and x) => x is not evaluated.
	// Use wrapper functions that will evaluate the expressions only when needed.

	// Process the first value (always evaluated).
	var i int = 0
	self.convertBlock(element.Values[0], &convertBlockArgs{parentObj: element.Values, parentIndexPtr: &i})
	startLine, startCol, endLine, endCol := self.getPosition(element.Values[0])

	// Temp variable to track the end position of the last evaluated element.
	// Initialize with first element position.
	var tempLastPos string
	tempLastPos = self.getTempVar()
	self.addCode(sf("%s = [%d, %d]", tempLastPos, endLine, endCol))

	for i, value := range element.Values {
		if i == 0 {
			continue // Already processed
		}

		// Replace 2nd to last values with calls to temp functions that will return these expressions
		// only if needed for evaluation.
		tempFunc := self.getExprFunc(value, tempLastPos, false)
		if tempFunc != nil {
			element.Values[i] = tempFunc
		}
	}

	// Replace the BoolOp struct with a temp variable in the parent struct.
	tempVar := self.assignTempVarNoGet(unparse(element), self.getPosition4int(element))
	self.setParentElement(tempVar, args.parentObj, args.parentAttr, args.parentIndexPtr)

	// Add get operation for the part of the boolean operator that got evaluated.
	self.addCode(sf("%s.record_event('get', loc=('%s', %d, %d, %s[0], %s[1]), include_value=True, value=%s)",
		self.recorder, self.filename, startLine, startCol, tempLastPos, tempLastPos, tempVar.name))
}

func (self *Converter) getPositionBoolOp(element *parser2.BoolOp) (int, int, int, int, bool) {
	startLine, startCol, _, _ := self.getPosition(element.Values[0])
	_, _, endLine, endCol := self.getPosition(element.Values[len(element.Values)-1])

	return startLine, startCol, endLine, endCol, true
}

func unparseBoolOp(element *parser2.BoolOp) string {
	outStr := ""
	for i, value := range element.Values {
		if i > 0 {
			outStr += sf(" %s ", strings.ToLower(element.Op))
		}
		outStr += unparse(value)
	}
	return outStr
}

func getExpressionsBoolOp(expressions *[]parser2.Expr, element *parser2.BoolOp) {
	for _, value := range element.Values {
		getExpressions(expressions, value)
	}
}
