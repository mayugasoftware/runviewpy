package converter

import (
	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementList(element *parser2.List, args *convertBlockArgs) {

	// If the list contains named expressions (walrus operators), do not add get events.
	expressions := []parser2.Expr{}
	getExpressions(&expressions, element)
	foundNamed := false
	for _, expr := range expressions {
		_, isNamed := expr.(*parser2.NamedExpr)
		if isNamed {
			foundNamed = true
			break
		}
	}

	// Convert each element from left to right.
	for i, elt := range element.Elts {
		_, isConst := elt.(*parser2.Constant)
		if isConst || !foundNamed {
			self.convertBlock(elt, &convertBlockArgs{parentObj: element, parentAttr: "Elts", parentIndexPtr: &i,
				inAssignTarget: args.inAssignTarget})
		}
	}
}

func (self *Converter) getPositionList(element *parser2.List) (int, int, int, int, bool) {

	startLine := element.P.Line - 1
	startCol := element.P.Col

	// Find the closing bracket.
	var endLine, endCol int
	if len(element.Elts) > 0 {
		// Find the end of the last element.
		_, _, lastEltLine, lastEltCol := self.getPosition(element.Elts[len(element.Elts)-1])
		endLine, endCol = self.findStrEnd("]", lastEltLine, lastEltCol)
	} else {
		// Empty list
		endLine, endCol = self.findStrEnd("]", startLine, startCol+1)
	}

	return startLine, startCol, endLine, endCol, true
}

func unparseList(element *parser2.List) string {
	outStr := "["
	numElts := len(element.Elts)
	for i, elt := range element.Elts {
		outStr += unparse(elt)
		if i < numElts-1 {
			outStr += ", "
		}
	}
	outStr += "]"

	return outStr
}

func getExpressionsList(expressions *[]parser2.Expr, element *parser2.List) {
	for _, elt := range element.Elts {
		getExpressions(expressions, elt)
	}
}
