package converter

import (
	"github.com/tamnd/gopapy/v2/parser2"
)

func getExpressionsKeyword(expressions *[]parser2.Expr, element *parser2.Keyword) {
	getExpressions(expressions, element.Value)
}
