package converter

import (
	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementTypeVar(element *parser2.TypeVar) {
	// Type variables: the bound type and default value are evaluated lazily, so no covnersion.
}

func (self *Converter) getPositionTypeVar(element *parser2.TypeVar) (int, int, int, int, bool) {

	startLine := element.P.Line - 1
	startCol := element.P.Col
	var endLine, endCol int
	if element.DefaultValue != nil {
		_, _, endLine, endCol = self.getPosition(element.DefaultValue)
	} else if element.Bound != nil {
		_, _, endLine, endCol = self.getPosition(element.Bound)
	} else {
		endLine = startLine
		endCol = startCol + len(element.Name)
	}

	return startLine, startCol, endLine, endCol, false
}

func unparseTypeVar(element *parser2.TypeVar) string {
	outStr := element.Name

	if element.Bound != nil {
		outStr += ": " + unparse(element.Bound)
	}

	if element.DefaultValue != nil {
		outStr += " = " + unparse(element.DefaultValue)
	}

	return outStr
}

func getExpressionsTypeVar(expressions *[]parser2.Expr, element *parser2.TypeVar) {
	getExpressions(expressions, element.Bound)
	getExpressions(expressions, element.DefaultValue)
}
