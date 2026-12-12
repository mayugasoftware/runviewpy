package converter

import (
	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementContinue(element *parser2.Continue) {
	if self.detailed {
		self.addEvent("continue", &eventArgs{
			loc: [4]int{element.P.Line - 1, element.P.Col, element.P.Line - 1, element.P.Col + 8}})
	}
	self.addCode("continue")
}

func (self *Converter) getPositionContinue(element *parser2.Continue) (int, int, int, int, bool) {
	startLine := element.P.Line - 1
	startCol := element.P.Col
	endLine := startLine
	endCol := startCol + 8

	return startLine, startCol, endLine, endCol, false
}
