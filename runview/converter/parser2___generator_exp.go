package converter

import (
	"slices"

	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementGeneratorExp(element *parser2.GeneratorExp, args *convertBlockArgs) {
	// Generator expression: process the comprehension clause(s),
	// then convert the result expression to a temp function.

	// Process the for loop(s), which have their own AST component parser2.Comprehension.
	for _, gen := range element.Gens {
		self.convertBlock(gen, &convertBlockArgs{})
	}

	// Process the result expression.
	tempFunc := self.getExprFunc(element.Elt, "", false)
	if tempFunc != nil {
		element.Elt = tempFunc
	}

	// Replace the comprehension with a temp var.
	startLine, startCol, endLine, endCol := self.getPosition(element)
	tempVar := self.assignTempVar(unparse(element), [4]int{startLine, startCol, endLine, endCol})
	self.setParentElement(tempVar, args.parentObj, args.parentAttr, args.parentIndexPtr)
}

func (self *Converter) getPositionGeneratorExp(element *parser2.GeneratorExp) (int, int, int, int, bool) {
	// Generator expressions can be defined with or without parentheses,
	// so we don't look for them here.
	// We will find them in the main getPosition() if the whole expression is wrapped.

	startLine, startCol, _, _ := self.getPosition(element.Elt)
	_, _, endLine, endCol := self.getPosition(element.Gens[len(element.Gens)-1])

	return startLine, startCol, endLine, endCol, true
}

func unparseGeneratorExp(element *parser2.GeneratorExp) string {
	outStr := "(" + unparse(element.Elt)

	for _, gen := range element.Gens {
		outStr += sf(" %s", unparseComprehension(gen))
	}

	outStr += ")"

	return outStr
}

func getExpressionsGeneratorExp(expressions *[]parser2.Expr, element *parser2.GeneratorExp) {
	startIndex := len(*expressions)

	comprehensionLocalVars := []string{}
	for _, gen := range element.Gens {
		getExpressionsComprehension(expressions, gen, &comprehensionLocalVars)
	}

	// Get expressions inside the result expression.
	getExpressions(expressions, element.Elt)

	if len(*expressions) > startIndex {
		for i := len(*expressions) - 1; i >= startIndex; i-- {
			expr := (*expressions)[i]
			nameStruct, isName := expr.(*parser2.Name)
			if isName && slices.Contains(comprehensionLocalVars, nameStruct.Id) {
				// Remove internal comprehension variables used in the result expression.
				*expressions = append((*expressions)[:i], (*expressions)[i+1:]...)
			}
		}
	}
}
