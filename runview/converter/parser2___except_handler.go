package converter

import (
	"github.com/tamnd/gopapy/v2/parser2"
)

func getExpressionsExceptHandler(expressions *[]parser2.Expr, element *parser2.ExceptHandler) {
	getExpressions(expressions, element.Body)
	getExpressions(expressions, element.Type)
}
