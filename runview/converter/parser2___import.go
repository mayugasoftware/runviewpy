package converter

import (
	"fmt"

	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementImport(element *parser2.Import) {
	self.addCode(unparse(element))

	if self.detailed {
		startLine, startCol, endLine, endCol := self.getPosition(element)
		self.addEvent("import", &eventArgs{loc: [4]int{startLine, startCol, endLine, endCol}})
	}
}

func (self *Converter) getPositionImport(element *parser2.Import) (int, int, int, int, bool) {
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

func unparseImport(element *parser2.Import) string {

	importStr := "import "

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
