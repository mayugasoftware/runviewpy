package converter

import (
	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementSet(element *parser2.Set) {
	// List literal: convert each element from left to right.
	for i, elt := range element.Elts {
		self.convertBlock(elt, &convertBlockArgs{parentObj: element, parentAttr: "Elts", parentIndexPtr: &i})
	}
}

func (self *Converter) getPositionSet(element *parser2.Set) (int, int, int, int, bool) {

	startLine := element.P.Line - 1
	startCol := element.P.Col

	// Find the closing brace after the end of the last element.
	_, _, endLine, endCol := self.getPosition(element.Elts[len(element.Elts)-1])
	endLine, endCol = self.findStrEnd("}", endLine, endCol)

	return startLine, startCol, endLine, endCol, true
}

func unparseSet(element *parser2.Set) string {
	outStr := "{"
	numElts := len(element.Elts)
	for i, elt := range element.Elts {
		outStr += unparse(elt)
		if i < numElts-1 {
			outStr += ", "
		}
	}
	outStr += "}"

	return outStr
}

func getExpressionsSet(expressions *[]parser2.Expr, element *parser2.Set) {
	for _, elt := range element.Elts {
		getExpressions(expressions, elt)
	}
}
