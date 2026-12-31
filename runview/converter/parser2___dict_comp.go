package converter

import (
	"slices"

	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementDictComp(element *parser2.DictComp, args *convertBlockArgs) {
	// Dict Comprehension: process the comprehension clause(s),
	// then convert the result expression to a temp function.

	// Process the for loop(s), which have their own AST component parser2.Comprehension.
	for _, gen := range element.Gens {
		self.convertBlock(gen, &convertBlockArgs{})
	}

	// Process the result expression.
	tempKey := self.getExprFunc(element.Key, "", false)
	if tempKey != nil {
		element.Key = tempKey
	}
	tempValue := self.getExprFunc(element.Value, "", false)
	if tempValue != nil {
		element.Value = tempValue
	}

	// Replace the comprehension with a temp var.
	startLine, startCol, endLine, endCol := self.getPosition(element)
	tempVar := self.assignTempVar(unparse(element), [4]int{startLine, startCol, endLine, endCol})
	self.setParentElement(tempVar, args.parentObj, args.parentAttr, args.parentIndexPtr)
}

func (self *Converter) getPositionDictComp(element *parser2.DictComp) (int, int, int, int, bool) {
	startLine := element.P.Line - 1
	startCol := element.P.Col

	// Find end of last Comprehension element.
	_, _, innerEndLine, innerEndCol := self.getPosition(element.Gens[len(element.Gens)-1])

	// Find the closing curly brace.
	endLine, endCol := self.findStrEnd("}", innerEndLine, innerEndCol)

	return startLine, startCol, endLine, endCol, true
}

func unparseDictComp(element *parser2.DictComp) string {
	outStr := sf("{%s: %s", unparse(element.Key), unparse(element.Value))

	for _, gen := range element.Gens {
		outStr += sf(" %s", unparseComprehension(gen))
	}

	outStr += "}"

	return outStr
}

func getExpressionsDictComp(expressions *[]parser2.Expr, element *parser2.DictComp) {
	startIndex := len(*expressions)

	comprehensionLocalVars := []string{}
	for _, gen := range element.Gens {
		getExpressionsComprehension(expressions, gen, &comprehensionLocalVars)
	}

	// Get expressions inside the result expression.
	getExpressions(expressions, element.Key)
	getExpressions(expressions, element.Value)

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
