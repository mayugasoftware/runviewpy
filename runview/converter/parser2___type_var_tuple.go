package converter

import (
	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementTypeVarTuple(element *parser2.TypeVarTuple) {
	// Type var tuple: the default value is evaluated lazily, so no covnersion.
}

func (self *Converter) getPositionTypeVarTuple(element *parser2.TypeVarTuple) (int, int, int, int, bool) {

	startLine := element.P.Line - 1
	startCol := element.P.Col
	var endLine, endCol int
	if element.DefaultValue != nil {
		_, _, endLine, endCol = self.getPosition(element.DefaultValue)
	} else {
		endLine = startLine
		endCol = startCol + len(element.Name) + 1 // +1 for '*'
	}

	return startLine, startCol, endLine, endCol, false
}

func unparseTypeVarTuple(element *parser2.TypeVarTuple) string {
	outStr := "*" + element.Name

	if element.DefaultValue != nil {
		outStr += " = " + unparse(element.DefaultValue)
	}

	return outStr
}

func getExpressionsTypeVarTuple(expressions *[]parser2.Expr, element *parser2.TypeVarTuple) {
	getExpressions(expressions, element.DefaultValue)
}
