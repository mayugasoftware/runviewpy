package converter

import (
	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementMatchSequence(element *parser2.MatchSequence) {
	// "Match Sequence" pattern: process the patterns slice left to right.
	// TODO: implement short-circuiting behavior.

	for i, pattern := range element.Patterns {
		self.convertBlock(pattern, &convertBlockArgs{parentObj: element, parentAttr: "Patterns", parentIndexPtr: &i})
	}
}

func unparseMatchSequence(element *parser2.MatchSequence) string {

	outStr := "["

	for i, pattern := range element.Patterns {
		outStr += unparse(pattern)
		if i < len(element.Patterns)-1 {
			outStr += ", "
		}
	}

	outStr += "]"

	return outStr
}

func getExpressionsMatchSequence(expressions *[]parser2.Expr, element *parser2.MatchSequence) {
	for _, pattern := range element.Patterns {
		getExpressions(expressions, pattern)
	}
}
