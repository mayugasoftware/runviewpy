package converter

import (
	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementMatchValue(element *parser2.MatchValue) {
	// "Match value" pattern: process the value, which can be a constant literal (binding) or an attribute (lookup).

	attrObj, isAttr := element.Value.(*parser2.Attribute)
	if isAttr {
		// Convert attribute to a temp object that returns the attribute on demand.
		tempAttr := self.getTempAttr(attrObj)
		element.Value = tempAttr
	} else {
		// If this is a constant, process it to popoulate string constants with the appropriate quotes.
		self.convertBlock(element.Value, nil)
	}

}

func unparseMatchValue(element *parser2.MatchValue) string {
	return unparse(element.Value)
}

func getExpressionsMatchValue(expressions *[]parser2.Expr, element *parser2.MatchValue) {
	getExpressions(expressions, element.Value)
}
