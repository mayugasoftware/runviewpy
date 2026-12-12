package converter

import (
	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementNonlocal(element *parser2.Nonlocal) {
	self.addCode(unparse(element))

	if self.detailed {
		startLine, startCol, endLine, endCol := self.getPosition(element)
		self.addEvent("nonlocal", &eventArgs{loc: [4]int{startLine, startCol, endLine, endCol}})
	}
}

func (self *Converter) getPositionNonlocal(element *parser2.Nonlocal) (int, int, int, int, bool) {
	startLine := element.P.Line - 1
	startCol := element.P.Col

	endLine := startLine
	endCol := startCol + 7
	// Find the position of the last nonlocal variable.
	for _, nonlocalVar := range element.Names {
		endLine, endCol = self.findStrEnd(nonlocalVar, endLine, endCol)
	}

	return startLine, startCol, endLine, endCol, false
}

func unparseNonlocal(element *parser2.Nonlocal) string {
	outStr := "nonlocal "

	for i, nonlocalVar := range element.Names {
		outStr += nonlocalVar
		if i < len(element.Names)-1 {
			outStr += ", "
		}
	}

	return outStr
}
