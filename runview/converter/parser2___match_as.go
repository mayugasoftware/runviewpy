package converter

import (
	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementMatchAs(element *parser2.MatchAs) {
	// "Match as" pattern: convert the pattern, which can include complex expressions.

	if element.Pattern != nil {
		self.convertBlock(element.Pattern, &convertBlockArgs{parentObj: element, parentAttr: "Pattern"})
	}
}

func unparseMatchAs(element *parser2.MatchAs) string {

	outStr := ""

	if element.Pattern != nil {
		outStr += unparse(element.Pattern)

		if element.Name != "" {
			outStr += " as " + element.Name // pattern as name
		}
	} else {
		if element.Name != "" {
			outStr += element.Name // Simple name identifier
		} else {
			outStr += "_" // Default
		}
	}

	return outStr
}

func getExpressionsMatchAs(expressions *[]parser2.Expr, element *parser2.MatchAs) {
	getExpressions(expressions, element.Pattern)
}
