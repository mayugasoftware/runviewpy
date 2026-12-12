package converter

import (
	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementTypeAlias(element *parser2.TypeAlias) {
	// Type declaration: everything here is evaluated lazily, so no need to convert anything.
	// Just record a set event so the statement is marked as executed.

	// Find literal strings that need to be processed, because we are not otherwise processing anything.
	expressions := []parser2.Expr{}
	for _, typeParam := range element.TypeParams {
		getExpressions(&expressions, typeParam)
	}
	getExpressions(&expressions, element.Value)
	for _, expr := range expressions {
		constExpr, isConst := expr.(*parser2.Constant)
		if isConst {
			self.convertElementConstant(constExpr)
		}
	}

	self.addCode(unparse(element))

	if self.detailed {
		self.addSet(self.getPosition4int(element.Name))
	}
}

func (self *Converter) getPositionTypeAlias(element *parser2.TypeAlias) (int, int, int, int, bool) {
	startLine := element.P.Line - 1
	startCol := element.P.Col
	var endLine, endCol int
	_, _, endLine, endCol = self.getPosition(element.Value)

	return startLine, startCol, endLine, endCol, false
}

func unparseTypeAlias(element *parser2.TypeAlias) string {
	outStr := "type " + element.Name.Id

	if len(element.TypeParams) > 0 {
		outStr += "["
		for i, typeParam := range element.TypeParams {
			outStr += unparse(typeParam)
			if i < len(element.TypeParams)-1 {
				outStr += ", "
			}
		}
		outStr += "]"
	}

	outStr += " = " + unparse(element.Value)

	return outStr
}
