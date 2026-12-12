package converter

import (
	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementBreak(element *parser2.Break) {
	if self.detailed {
		self.addEvent("break", &eventArgs{
			loc: [4]int{element.P.Line - 1, element.P.Col, element.P.Line - 1, element.P.Col + 5}})
	}
	self.addCode("break")
}

func (self *Converter) getPositionBreak(element *parser2.Break) (int, int, int, int, bool) {
	startLine := element.P.Line - 1
	startCol := element.P.Col
	endLine := startLine
	endCol := startCol + 5

	return startLine, startCol, endLine, endCol, false
}
