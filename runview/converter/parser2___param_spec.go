package converter

import (
	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementParamSpec(element *parser2.ParamSpec) {
	// Param spec: the default value is evaluated lazily, so no covnersion.
}

func (self *Converter) getPositionParamSpec(element *parser2.ParamSpec) (int, int, int, int, bool) {

	startLine := element.P.Line - 1
	startCol := element.P.Col
	var endLine, endCol int
	if element.DefaultValue != nil {
		_, _, endLine, endCol = self.getPosition(element.DefaultValue)
	} else {
		endLine = startLine
		endCol = startCol + len(element.Name) + 2 // +2 for '**'
	}

	return startLine, startCol, endLine, endCol, false
}

func unparseParamSpec(element *parser2.ParamSpec) string {
	outStr := "**" + element.Name

	if element.DefaultValue != nil {
		outStr += " = " + unparse(element.DefaultValue)
	}

	return outStr
}

func getExpressionsParamSpec(expressions *[]parser2.Expr, element *parser2.ParamSpec) {
	getExpressions(expressions, element.DefaultValue)
}