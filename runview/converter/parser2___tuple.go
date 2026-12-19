package converter

import (
	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementTuple(element *parser2.Tuple, args *convertBlockArgs) {

	// If the tuple contains named expressions (walrus operators), do not add get events.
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

	for i, elt := range element.Elts {
		_, isConst := elt.(*parser2.Constant)
		if isConst || !foundNamed {
			self.convertBlock(elt, &convertBlockArgs{parentObj: element, parentAttr: "Elts", parentIndexPtr: &i,
				inAssignTarget: args.inAssignTarget})
		}
	}
}

func (self *Converter) getPositionTuple(element *parser2.Tuple) (int, int, int, int, bool) {

	startLine := element.P.Line - 1
	startCol := element.P.Col

	// A tuple may be specified with or without parentheses.
	hasParens := self.codeLines[startLine][startCol] == '('

	if !hasParens {
		// Find the start of the first element.
		startLine, startCol, _, _ = self.getPosition(element.Elts[0])
	}

	// Find the closing parenthesis if exists, otherwise the end of the last element.
	var endLine, endCol int
	if len(element.Elts) > 0 {
		_, _, endLine, endCol = self.getPosition(element.Elts[len(element.Elts)-1])
		if hasParens {
			endLine, endCol = self.findStrEnd(")", endLine, endCol)
		}
	} else {
		// Empty tuple
		endLine, endCol = self.findStrEnd(")", startLine, startCol+1)
	}

	return startLine, startCol, endLine, endCol, true
}

func unparseTuple(element *parser2.Tuple) string {
	outStr := "("
	numElts := len(element.Elts)
	for i, elt := range element.Elts {
		outStr += unparse(elt)
		if i < numElts-1 || numElts == 1 {
			outStr += ", "
		}
	}
	outStr += ")"

	return outStr
}

func getExpressionsTuple(expressions *[]parser2.Expr, element *parser2.Tuple) {
	for _, elt := range element.Elts {
		getExpressions(expressions, elt)
	}
}
