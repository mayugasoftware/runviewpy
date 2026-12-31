package converter

import (
	"fmt"

	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementClassDef(element *parser2.ClassDef) {
	// Process an entire function definition.

	// Update the scope ID for because we are entering a new scope.
	// For class definition, we define the scope ID outside the class in order to not
	// add a new attribute, which would mess with isinstance() calls.
	// After the class def is done, we restore the enclosing scope ID from a temp var.
	scopeTempVar := self.getTempVar()
	self.addCode(sf("%s = scope_id_%s", scopeTempVar, self.id))
	self.addScope()

	// Process decorators.
	for index, decorator := range element.DecoratorList {
		self.convertBlock(decorator,
			&convertBlockArgs{parentObj: element, parentAttr: "DecoratorList", parentIndexPtr: &index})
	}

	// Process type parameters.
	for _, typeParam := range element.TypeParams {
		self.convertBlock(typeParam, nil)
	}

	// Process base classes (can be complex expressions).
	for i, baseClass := range element.Bases {
		tempFunc := self.getExprFunc(baseClass, "", false)
		if tempFunc != nil {
			element.Bases[i] = tempFunc
		}
	}

	// Process keywords (Value can be a complex expression).
	for _, keyword := range element.Keywords {
		tempFunc := self.getExprFunc(keyword.Value, "", false)
		if tempFunc != nil {
			keyword.Value = tempFunc
		}
	}

	for _, decorator := range element.DecoratorList {
		self.addCode("@" + unparse(decorator))
	}

	// Add function declaration: from beginning of "class" to the last colon character.
	classStr := fmt.Sprintf("class %s", element.Name)

	// Type parameters.
	if len(element.TypeParams) > 0 {
		classStr += "["
		for i, typeParam := range element.TypeParams {
			classStr += unparse(typeParam)
			if i < len(element.TypeParams)-1 {
				classStr += ", "
			}
		}
		classStr += "]"
	}

	if len(element.Bases) > 0 || len(element.Keywords) > 0 {
		classStr += "("
	}

	// Base classes
	for i, base := range element.Bases {
		classStr += unparse(base)
		if i < len(element.Bases)-1 || len(element.Keywords) > 0 {
			classStr += ", "
		}
	}

	// Keywords
	for i, keyword := range element.Keywords {
		classStr += fmt.Sprintf("%s=%s", keyword.Arg, unparse(keyword.Value))
		if i < len(element.Keywords)-1 {
			classStr += ", "
		}
	}

	if len(element.Bases) > 0 || len(element.Keywords) > 0 {
		classStr += ")"
	}

	classStr += ":"

	self.addCode(classStr)
	self.increaseIndent()

	// Mark that we are in a top class scope (not a class method),
	// Temp functions have to go in the global scope because the class scope is not available to inner scopes.
	inClassScopeBefore := self.inClassScope
	self.inClassScope = true

	// Process the body.
	self.convertBlockSlice(element.Body)
	self.decreaseIndent()

	self.inClassScope = inClassScopeBefore

	// Locate the end of the declaration (colon). Work backwards from the start of the body.
	bodyStartLine, bodyStartCol, _, _ := self.getPosition(element.Body[0])
	defEndLine, defEndCol := self.findStrStart(":", bodyStartLine, bodyStartCol)
	defEndLine, defEndCol, _ = self.findPreviousChar(defEndLine, defEndCol) // Remove whitespace
	defEndCol += 1

	if self.detailed {
		// Record the class definition after it is done.
		self.addEvent("class_def", &eventArgs{loc: [4]int{element.P.Line - 1, element.P.Col, defEndLine, defEndCol}})
	}

	// Restore the enclosing scope ID.
	self.addCode(sf("scope_id_%s = %s", self.id, scopeTempVar))
}

func (self *Converter) getPositionClassDef(element *parser2.ClassDef) (int, int, int, int, bool) {
	var startLine, startCol int
	if len(element.DecoratorList) > 0 {
		// First decorator
		startLine, startCol, _, _ = self.getPosition(element.DecoratorList[0])
	} else {
		// Position of "class"
		startLine = element.P.Line - 1
		startCol = element.P.Col
	}

	// Find end of last body element.
	_, _, endLine, endCol := self.getPosition(element.Body[len(element.Body)-1])

	return startLine, startCol, endLine, endCol, false
}

func getExpressionsClassDef(expressions *[]parser2.Expr, element *parser2.ClassDef) {
	getExpressions(expressions, element.DecoratorList)
	for _, keyword := range element.Keywords {
		getExpressions(expressions, keyword)
	}
	for _, typeParam := range element.TypeParams {
		getExpressions(expressions, typeParam)
	}
	getExpressions(expressions, element.Bases)
	getExpressions(expressions, element.Body)
}
