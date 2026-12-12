package converter

import (
	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementName(element *parser2.Name, args *convertBlockArgs) {
	// Simple variable reference
	startLine, startCol, endLine, endCol := self.getPosition(element)

	if !args.inAssignTarget {
		self.addGet(element.Id, [4]int{startLine, startCol, endLine, endCol})
	}
}

func (self *Converter) getPositionName(element *parser2.Name) (int, int, int, int, bool) {
	startLine := element.P.Line - 1
	startCol := element.P.Col
	endLine, endCol := self.findStrEnd(element.Id, startLine, startCol)

	return startLine, startCol, endLine, endCol, true
}

func unparseName(element *parser2.Name) string {
	return element.Id
}
