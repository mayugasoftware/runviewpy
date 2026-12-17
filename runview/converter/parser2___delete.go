package converter

import (
	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementDelete(element *parser2.Delete) {
	// Delete: Process the target in case they are complex expressions.
	// No get operation on the final deleted element, just a del event without a value.

	delStr := "del "
	for i, target := range element.Targets {
		self.convertBlock(target, &convertBlockArgs{inAssignTarget: true})
		delStr += unparse(target)
		if i < len(element.Targets)-1 {
			delStr += ", "
		}
	}
	self.addCode(delStr)

	if self.detailed {
		startLine, startCol, endLine, endCol := self.getPosition(element)
		self.addEvent("del", &eventArgs{loc: [4]int{startLine, startCol, endLine, endCol}})
	}
}

func (self *Converter) getPositionDelete(element *parser2.Delete) (int, int, int, int, bool) {
	startLine := element.P.Line - 1
	startCol := element.P.Col
	// Get end of last deletion target.
	_, _, endLine, endCol := self.getPosition(element.Targets[len(element.Targets)-1])
	return startLine, startCol, endLine, endCol, false
}

func getExpressionsDelete(expressions *[]parser2.Expr, element *parser2.Delete) {
	getExpressions(expressions, element.Targets)
}
