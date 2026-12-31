package converter

import (
	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementCompare(element *parser2.Compare, args *convertBlockArgs) {
	// Comparison operator: Not all elements are evaluated, it depends on the result of the comparison so far.
	// e.g., for 1 > 2 < 3, the first comparison is false and the evaluation stops.
	// Use wrapper functions that will evaluate the expressions only when needed.

	// Process the first and second elements (always evaluated).
	self.convertBlock(element.Left, &convertBlockArgs{parentObj: element, parentAttr: "Left"})
	var i int = 0
	self.convertBlock(element.Comparators[0], &convertBlockArgs{parentObj: element, parentAttr: "Comparators", parentIndexPtr: &i})

	_, _, endLine, endCol := self.getPosition(element.Comparators[0])
	var tempLastPos string
	if len(element.Comparators) > 1 {
		// Temp variable to track the end position of the last evaluated element.
		// Initialize with second element position.
		tempLastPos = self.getTempVar()
		self.addCode(sf("%s = [%d, %d]", tempLastPos, endLine, endCol))
	}

	for i, comp := range element.Comparators {
		if i == 0 {
			continue // Already processed
		}

		// Replace 3rd to last compared values with calls to temp functions that will return these expressions
		// only if needed for evaluation.
		tempFunc := self.getExprFunc(comp, tempLastPos, false)
		if tempFunc != nil {
			element.Comparators[i] = tempFunc
		}
	}

	// Replace the Compare struct with a temp variable in the parent struct.
	tempVar := self.assignTempVarNoGet(unparse(element), self.getPosition4int(element))
	self.setParentElement(tempVar, args.parentObj, args.parentAttr, args.parentIndexPtr)

	// Add get operation for the part of the compare operator that got evaluated.
	startLine, startCol, _, _ := self.getPosition(element.Left)
	if len(element.Comparators) > 1 {
		self.addCode(sf("%s.record_event('get', loc=('%s', %d, %d, %s[0], %s[1]), include_value=True, value=%s)",
			self.recorder, self.filename, startLine, startCol, tempLastPos, tempLastPos, tempVar.name))
	} else {
		self.addGet(tempVar.name, [4]int{startLine, startCol, endLine, endCol})
	}
}

func (self *Converter) getPositionCompare(element *parser2.Compare) (int, int, int, int, bool) {
	startLine, startCol, _, _ := self.getPosition(element.Left)
	_, _, endLine, endCol := self.getPosition(element.Comparators[len(element.Comparators)-1])

	return startLine, startCol, endLine, endCol, true
}

func unparseCompare(element *parser2.Compare) string {
	outStr := unparse(element.Left)
	for i, comp := range element.Comparators {
		outStr += compareStrings[element.Ops[i]] + unparse(comp)
	}
	return outStr
}

func getExpressionsCompare(expressions *[]parser2.Expr, element *parser2.Compare) {
	getExpressions(expressions, element.Left)
	for _, comp := range element.Comparators {
		getExpressions(expressions, comp)
	}
}
