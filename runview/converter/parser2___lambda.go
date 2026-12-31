package converter

import (
	"slices"

	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementLambda(element *parser2.Lambda, args *convertBlockArgs) {
	// Labmda definition: move the expression evaluation to a temp function.

	// Process the lambda arguments.
	self.convertBlock(element.Args, nil)

	// Process the expression.
	// If it's a yield expression, keep it in place and convert the yielded value.
	body := element.Body
	switch body := body.(type) {
	case *parser2.Yield:
		body.InParens = true
		if body.Value != nil {
			tempFunc := self.getExprFunc(body.Value, "", true)
			if tempFunc != nil {
				element.Body = tempFunc
			}
		}
	case *parser2.YieldFrom:
		body.InParens = true
		if body.Value != nil {
			tempFunc := self.getExprFunc(body.Value, "", true)
			if tempFunc != nil {
				element.Body = tempFunc
			}
		}
	default:
		tempFunc := self.getExprFunc(element.Body, "", true)
		if tempFunc != nil {
			element.Body = tempFunc
		}
	}

	// Replace the lambda declaration with a temp variable.
	tempVar := self.assignTempVar(unparse(element), self.getPosition4int(element))
	self.setParentElement(tempVar, args.parentObj, args.parentAttr, args.parentIndexPtr)
}

func (self *Converter) getPositionLambda(element *parser2.Lambda) (int, int, int, int, bool) {

	// Find the beginning of the lambda declaration.
	startLine := element.P.Line - 1
	startCol := element.P.Col

	// Find the end of the lambda expression.
	_, _, endLine, endCol := self.getPosition(element.Body)

	return startLine, startCol, endLine, endCol, true
}

func unparseLambda(element *parser2.Lambda) string {
	return sf("lambda %s: %s", unparse(element.Args), unparse(element.Body))
}

func getExpressionsLambda(expressions *[]parser2.Expr, element *parser2.Lambda) {

	startIndex := len(*expressions)
	getExpressions(expressions, element.Body)
	getExpressions(expressions, element.Args)

	if len(*expressions) > startIndex {
		// Remove names that are internal to the lambda.
		argNames := getArgumentNames(element.Args)
		for i := len(*expressions) - 1; i >= startIndex; i-- {
			expr := (*expressions)[i]
			nameStruct, isName := expr.(*parser2.Name)
			if isName && slices.Contains(argNames, nameStruct.Id) {
				*expressions = append((*expressions)[:i], (*expressions)[i+1:]...)
			}
		}
	}
}
