package converter

import (
	"fmt"

	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementFunctionDef(element *parser2.FunctionDef) {
	// Process an entire function definition.
	// Type parameters and return type annotation are not converted.

	// Process the decorators.
	for index, decorator := range element.DecoratorList {
		self.convertBlock(decorator,
			&convertBlockArgs{parentObj: element, parentAttr: "DecoratorList", parentIndexPtr: &index})
	}

	// Process the arguments. Default values could be complex expressions
	// that get evelutated during function definition.
	self.convertBlock(element.Args, nil)

	for _, decorator := range element.DecoratorList {
		self.addCode("@" + unparse(decorator))
	}

	// Add function declaration: from beginning of "def" to the last colon character.
	funcStr := fmt.Sprintf("def %s", element.Name)

	// Type parameters.
	if len(element.TypeParams) > 0 {
		funcStr += "["
		for i, typeParam := range element.TypeParams {
			funcStr += unparse(typeParam)
			if i < len(element.TypeParams)-1 {
				funcStr += ", "
			}
		}
		funcStr += "]"
	}

	// All arguments.
	funcStr += "(" + unparse(element.Args) + ")"

	// Return type
	if element.Returns != nil {
		funcStr += " -> " + unparse(element.Returns)
	}

	funcStr += ":"

	self.addCode(funcStr)
	self.increaseIndent()

	// Mark that we are no longer in a class scope.
	// Temp functions do not have to go in the global scope because functions are included in the resolution path.
	inClassScopeBefore := self.inClassScope
	self.inClassScope = false

	// If the first element in the body is a string literal, keep it first so it can become __doc__.
	exprStmt, isExprStmt := element.Body[0].(*parser2.ExprStmt)
	hasDocStr := false
	if isExprStmt {
		docStr, hasDocStr := exprStmt.Value.(*parser2.Constant)
		if hasDocStr && docStr.Kind == "str" {
			self.addCode(unparse(docStr))
		}
	}

	// Update the scope ID for function calls because we are entering a new scope.
	self.addScope()

	// Process the body.
	if hasDocStr && len(element.Body) > 1 {
		self.convertBlockSlice(element.Body[1:])
	} else {
		self.convertBlockSlice(element.Body)
	}
	self.decreaseIndent()

	self.inClassScope = inClassScopeBefore

	if self.detailed {
		// Record the function definition after it is done.

		// Find the end of the header line.
		var defEndLine, defEndCol int
		if element.Returns != nil {
			_, _, defEndLine, defEndCol = self.getPosition(element.Returns)
		} else {
			_, _, defEndLine, defEndCol = self.getPosition(element.Args)
			if defEndLine == 0 && defEndCol == 0 {
				// No arguments
				defEndLine, defEndCol = element.P.Line-1, element.P.Col+len(element.Name)
				defEndLine, defEndCol = self.findStrEnd("(", defEndLine, defEndCol)
			}
			defEndLine, defEndCol = self.findStrEnd(")", defEndLine, defEndCol)
		}

		self.addEvent("func_def", &eventArgs{loc: [4]int{element.P.Line - 1, element.P.Col, defEndLine, defEndCol}})
	}
}

func (self *Converter) getPositionFunctionDef(element *parser2.FunctionDef) (int, int, int, int, bool) {
	var startLine, startCol int
	if len(element.DecoratorList) > 0 {
		// First decorator
		startLine, startCol, _, _ = self.getPosition(element.DecoratorList[0])
	} else {
		// Position of "def"
		startLine = element.P.Line - 1
		startCol = element.P.Col
	}

	// Find end of last body element.
	_, _, endLine, endCol := self.getPosition(element.Body[len(element.Body)-1])

	return startLine, startCol, endLine, endCol, false
}

func getExpressionsFunctionDef(expressions *[]parser2.Expr, element *parser2.FunctionDef) {
	getExpressions(expressions, element.DecoratorList)
	getExpressions(expressions, element.Args)
	getExpressions(expressions, element.Body)
	getExpressions(expressions, element.Returns)
}
