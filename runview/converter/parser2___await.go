package converter

import (
	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementAwait(element *parser2.Await, args *convertBlockArgs) {
	// Await keyword: Convert the value and assign the whole exrpression to a temp var.

	self.convertBlock(element.Value, &convertBlockArgs{parentObj: element, parentAttr: "Value"})

	if self.detailed {
		// Add an event when entering the await period.
		self.addEvent("await", &eventArgs{loc: self.getPosition4int(element)})
	}

	tempVar := self.assignTempVar(unparse(element), self.getPosition4int(element))
	self.setParentElement(tempVar, args.parentObj, args.parentAttr, args.parentIndexPtr)
}

func (self *Converter) getPositionAwait(element *parser2.Await) (int, int, int, int, bool) {
	startLine := element.P.Line - 1
	startCol := element.P.Col
	_, _, endLine, endCol := self.getPosition(element.Value)
	return startLine, startCol, endLine, endCol, true
}

func unparseAwait(element *parser2.Await) string {
	return "await " + unparse(element.Value)
}

func getExpressionsAwait(expressions *[]parser2.Expr, element *parser2.Await) {
	getExpressions(expressions, element.Value)
}
