package converter

import (
	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementArg(element *parser2.Arg) {
	// The only expression in arguments is annotation, which is evaluated lazily. No processing needed.
}

func (self *Converter) getPositionArg(element *parser2.Arg) (int, int, int, int, bool) {

	startLine := element.P.Line - 1
	startCol := element.P.Col
	var endLine, endCol int
	if element.Annotation != nil {
		_, _, endLine, endCol = self.getPosition(element.Annotation)
	} else {
		endLine = startLine
		endCol = startCol + len(element.Name)
	}

	return startLine, startCol, endLine, endCol, false
}

func unparseArg(element *parser2.Arg) string {
	outStr := element.Name
	if element.Annotation != nil {
		outStr += ": " + unparse(element.Annotation)
	}
	return outStr
}

func getExpressionsArg(expressions *[]parser2.Expr, element *parser2.Arg) {
	if element.Annotation != nil {
		getExpressions(expressions, element.Annotation)
	}
}
