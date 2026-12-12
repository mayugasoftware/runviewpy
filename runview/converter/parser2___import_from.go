package converter

import (
	"fmt"

	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementImportFrom(element *parser2.ImportFrom) {
	self.addCode(unparse(element))

	if element.Module == "__future__" {
		// Special case that must be at the top of the file.
		len_ := len(self.outputBuffer)
		last := self.outputBuffer[len_-1]
		copy(self.outputBuffer[1:], self.outputBuffer[0:len_-1])
		self.outputBuffer[0] = last
	}

	if self.detailed {
		startLine, startCol, endLine, endCol := self.getPosition(element)
		self.addEvent("import", &eventArgs{loc: [4]int{startLine, startCol, endLine, endCol}})
	}

}

func (self *Converter) getPositionImportFrom(element *parser2.ImportFrom) (int, int, int, int, bool) {
	startLine := element.P.Line - 1
	startCol := element.P.Col

	// Find the position of the last imported name.
	alias := element.Names[len(element.Names)-1]
	endLine, endCol := self.findStrEnd(alias.Name, alias.P.Line-1, alias.P.Col)

	// Find the position of the last "as" name if it exists.
	if alias.Asname != "" {
		endLine, endCol = self.findStrEnd("as", endLine, endCol)
		if endCol == -1 {
			self.parseError(element)
		}
		endLine, endCol = self.findStrEnd(alias.Asname, endLine, endCol+1)
		if endCol == -1 {
			self.parseError(element)
		}
	}

	return startLine, startCol, endLine, endCol, false
}

func unparseImportFrom(element *parser2.ImportFrom) string {

	dots := ""
	for range element.Level {
		dots += "."
	}
	importStr := fmt.Sprintf("from %s import ", dots+element.Module)

	for index, alias := range element.Names {
		if index > 0 {
			importStr += ", "
		}
		if alias.Asname != "" {
			importStr += fmt.Sprintf("%s as %s", alias.Name, alias.Asname)
		} else {
			importStr += alias.Name
		}
	}

	return importStr
}
