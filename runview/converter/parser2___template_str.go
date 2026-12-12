package converter

import (
	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementTemplateStr(element *parser2.TemplateStr, args *convertBlockArgs) {
	// Template strings: not yet fully supported.
	// We record an event for the entire string, but the expressions inside it are not converted and evaluated.
	// The only exception is simple names, because we can read the value of those without risking unwanted state changes.

	// Get all child nodes and record get events for the simple names.
	expressions := []parser2.Expr{}
	getExpressionsTemplateStr(&expressions, element)
	for _, expr := range expressions {
		nameExpr, isName := expr.(*parser2.Name)
		if isName {
			self.addGet(nameExpr.Id, self.getPosition4int(nameExpr))
		}
	}

	// Assign the template string to a temp variable.
	startLine, startCol, endLine, endCol := self.getPosition(element)
	templateText := self.extractCode(startLine, startCol, endLine, endCol)
	if startLine != endLine {
		// Wrap multiline strings in parentheses.
		templateText = sf("(%s)", templateText)
	}
	tempVar := self.assignTempVar(templateText, [4]int{startLine, startCol, endLine, endCol})

	// Replace the template string struct with a temp struct in the parent struct.
	self.setParentElement(tempVar, args.parentObj, args.parentAttr, args.parentIndexPtr)
}

func (self *Converter) getPositionTemplateStr(element *parser2.TemplateStr) (int, int, int, int, bool) {
	startLine := element.P.Line - 1
	startCol := element.P.Col
	endLine := element.EndP.Line - 1
	endCol := element.EndP.Col
	return startLine, startCol, endLine, endCol, true
}

func getExpressionsTemplateStr(expressions *[]parser2.Expr, element *parser2.TemplateStr) {
	for _, interp := range element.Interpolations {
		tmpl, isTmpl := interp.Value.(*parser2.TemplateStr)
		if isTmpl {
			getExpressionsTemplateStr(expressions, tmpl) // nested t-strings
		} else {
			getExpressions(expressions, interp.Value)
		}
		if interp.FormatSpec != nil {
			getExpressionsJoinedStr(expressions, interp.FormatSpec.(*parser2.JoinedStr))
		}
	}
}
