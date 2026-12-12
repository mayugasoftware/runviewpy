package converter

import (
	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementPass(element *parser2.Pass) {
	if self.detailed {
		self.addEvent("pass", &eventArgs{
			loc: [4]int{element.P.Line - 1, element.P.Col, element.P.Line - 1, element.P.Col + 4}})
	}

	self.addCode("pass")
}

func (self *Converter) getPositionPass(element *parser2.Pass) (int, int, int, int, bool) {
	startLine := element.P.Line - 1
	startCol := element.P.Col
	endLine := startLine
	endCol := startCol + 4

	return startLine, startCol, endLine, endCol, false
}
