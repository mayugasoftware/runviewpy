package converter

import (
	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementGlobal(element *parser2.Global) {
	self.addCode(unparse(element))
	startLine, startCol, endLine, endCol := self.getPosition(element)
	if self.detailed {
		self.addEvent("global", &eventArgs{loc: [4]int{startLine, startCol, endLine, endCol}})
	}
}

func (self *Converter) getPositionGlobal(element *parser2.Global) (int, int, int, int, bool) {
	startLine := element.P.Line - 1
	startCol := element.P.Col

	endLine := startLine
	endCol := startCol + 7
	// Find the position of the last global variable.
	for _, globalVar := range element.Names {
		endLine, endCol = self.findStrEnd(globalVar, endLine, endCol)
	}

	return startLine, startCol, endLine, endCol, false
}

func unparseGlobal(element *parser2.Global) string {
	outStr := "global "

	for i, globalVar := range element.Names {
		outStr += globalVar
		if i < len(element.Names)-1 {
			outStr += ", "
		}
	}

	return outStr
}
