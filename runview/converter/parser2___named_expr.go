package converter

import (
	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementNamedExpr(element *parser2.NamedExpr, args *convertBlockArgs) {
	// Named expression (walrus operator): assigns then returns the value.
	// We only convert the RHS.
	// No need for a get operator on the whole expression because it's the same as the RHS.

	// Process the value (RHS).
	self.convertBlock(element.Value, &convertBlockArgs{parentObj: element, parentAttr: "Value"})

	// No need to process the target, since it can only be a simple name.

	if self.detailed {
		// Record a set operation on the target.
		self.addSet(self.getPosition4int(element.Target))
	}
}

func (self *Converter) getPositionNamedExpr(element *parser2.NamedExpr) (int, int, int, int, bool) {
	startLine := element.P.Line - 1
	startCol := element.P.Col

	// Find the end of the value expression.
	_, _, endLine, endCol := self.getPosition(element.Value)

	return startLine, startCol, endLine, endCol, true
}

func unparseNamedExpr(element *parser2.NamedExpr) string {
	return sf("(%s := %s)", unparse(element.Target), unparse(element.Value))
}

func getExpressionsNamedExpr(expressions *[]parser2.Expr, element *parser2.NamedExpr) {
	getExpressions(expressions, element.Value)
	getExpressions(expressions, element.Target)
}
