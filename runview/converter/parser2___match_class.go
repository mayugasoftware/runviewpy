package converter

import (
	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementMatchClass(element *parser2.MatchClass) {
	// "Match Sequence" pattern: process the class name, then the positional arguments, then keyword expressions.

	// Replace class reference with a temp attribute.
	tempAttr := self.getTempAttr(element.Cls)
	element.Cls = tempAttr

	for i, pattern := range element.Patterns {
		self.convertBlock(pattern, &convertBlockArgs{parentObj: element, parentAttr: "Patterns", parentIndexPtr: &i})
	}

	for i, kwdPattern := range element.KwdPatterns {
		self.convertBlock(kwdPattern, &convertBlockArgs{parentObj: element, parentAttr: "KwdPatterns", parentIndexPtr: &i})
	}
}

func unparseMatchClass(element *parser2.MatchClass) string {
	outStr := unparse(element.Cls) + "("

	for i, pattern := range element.Patterns {
		outStr += unparse(pattern)
		if i < len(element.Patterns)-1 || len(element.KwdAttrs) > 0 {
			outStr += ", "
		}
	}

	for i, KwdAttr := range element.KwdAttrs {
		outStr += KwdAttr + "=" + unparse(element.KwdPatterns[i])
		if i < len(element.KwdAttrs)-1 {
			outStr += ", "
		}
	}

	outStr += ")"

	return outStr
}

func getExpressionsMatchClass(expressions *[]parser2.Expr, element *parser2.MatchClass) {
	getExpressions(expressions, element.Cls)
	for _, pattern := range element.Patterns {
		getExpressions(expressions, pattern)
	}
	for _, kwdPattern := range element.KwdPatterns {
		getExpressions(expressions, kwdPattern)
	}
}
