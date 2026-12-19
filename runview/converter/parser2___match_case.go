package converter

import (
	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) getPositionMatchCase(element *parser2.MatchCase) (int, int, int, int, bool) {
	startLine := element.P.Line - 1
	startCol := element.P.Col

	// Find the end of the last body element.
	_, _, endLine, endCol := self.getPosition(element.Body[len(element.Body)-1])

	return startLine, startCol, endLine, endCol, false
}

func getExpressionsMatchCase(expressions *[]parser2.Expr, element *parser2.MatchCase) {
	getExpressions(expressions, element.Pattern)
	getExpressions(expressions, element.Body)
	getExpressions(expressions, element.Guard)
}
