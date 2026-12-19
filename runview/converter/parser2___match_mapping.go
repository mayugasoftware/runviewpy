package converter

import (
	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementMatchCMapping(element *parser2.MatchMapping) {
	// "Match mapping" pattern: Matches key-value pairs. Process key 1, value pattern 1, key 2, value pattern 2, ...

	for i, key := range element.Keys {

		// Keys can be any expression and are replaced with temp attribute for on-demand evaluation.
		constKey, isConst := key.(*parser2.Constant)
		if !isConst {
			tempAttr := self.getTempAttr(key)
			element.Keys[i] = tempAttr
		} else {
			self.convertBlock(constKey, nil)
		}

		// Convert the value, which can only be a match pattern.
		self.convertBlock(element.Patterns[i],
			&convertBlockArgs{parentObj: element, parentAttr: "Patterns", parentIndexPtr: &i})
	}
}

func unparseMatchMapping(element *parser2.MatchMapping) string {
	outStr := "{"

	for i, key := range element.Keys {
		outStr += unparse(key) + ": " + unparse(element.Patterns[i])
		if i < len(element.Patterns)-1 {
			outStr += ", "
		}
	}

	if element.Rest != "" {
		outStr += ", **" + element.Rest
	}

	outStr += "}"

	return outStr
}

func getExpressionsMatchMapping(expressions *[]parser2.Expr, element *parser2.MatchMapping) {
	for _, key := range element.Keys {
		getExpressions(expressions, key)
	}
	for _, pattern := range element.Patterns {
		getExpressions(expressions, pattern)
	}
}
