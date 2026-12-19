package converter

import (
	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementMatchOr(element *parser2.MatchOr) {
	// "Match or" pattern: process the candidate patterns left to right.
	// TODO: implement short-circuiting behavior that stops evaluation after the first True.

	for i, pattern := range element.Patterns {
		self.convertBlock(pattern, &convertBlockArgs{parentObj: element, parentAttr: "Patterns", parentIndexPtr: &i})
	}
}

func unparseMatchOr(element *parser2.MatchOr) string {
	outStr := ""

	for i, pattern := range element.Patterns {
		outStr += unparse(pattern)
		if i < len(element.Patterns)-1 {
			outStr += " | "
		}
	}

	return outStr
}

func getExpressionsMatchOr(expressions *[]parser2.Expr, element *parser2.MatchOr) {
	for _, pattern := range element.Patterns {
		getExpressions(expressions, pattern)
	}
}
