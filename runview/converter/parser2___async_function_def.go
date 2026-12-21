package converter

import (
	"fmt"

	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementAsyncFunctionDef(element *parser2.AsyncFunctionDef) {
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
	funcStr := fmt.Sprintf("async def %s", element.Name)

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

	// Locate the end of the declaration (colon). Work backwards from the start of the body.
	bodyStartLine, bodyStartCol, _, _ := self.getPosition(element.Body[0])
	defEndLine, defEndCol := self.findStrStart(":", bodyStartLine, bodyStartCol)
	defEndLine, defEndCol, _ = self.findPreviousChar(defEndLine, defEndCol) // Remove whitespace
	defEndCol += 1

	self.inClassScope = inClassScopeBefore

	if self.detailed {
		// Record the function definition after it is done.
		startLine, startCol := self.findStrStart("async", element.P.Line-1, element.P.Col)
		self.addEvent("func_def", &eventArgs{loc: [4]int{startLine, startCol, defEndLine, defEndCol}})
	}
}

func (self *Converter) getPositionAsyncFunctionDef(element *parser2.AsyncFunctionDef) (int, int, int, int, bool) {
	var startLine, startCol int
	if len(element.DecoratorList) > 0 {
		// First decorator
		startLine, startCol, _, _ = self.getPosition(element.DecoratorList[0])
	} else {
		// Position of "async"
		startLine, startCol = self.findStrStart("async", element.P.Line-1, element.P.Col)
	}

	// Find end of last body element.
	_, _, endLine, endCol := self.getPosition(element.Body[len(element.Body)-1])

	return startLine, startCol, endLine, endCol, false
}

func getExpressionsAsyncFunctionDef(expressions *[]parser2.Expr, element *parser2.AsyncFunctionDef) {
	getExpressions(expressions, element.DecoratorList)
	getExpressions(expressions, element.Args)
	getExpressions(expressions, element.Body)
	getExpressions(expressions, element.Returns)
}
