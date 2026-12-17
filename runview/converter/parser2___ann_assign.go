package converter

import (
	"fmt"

	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementAnnAssign(element *parser2.AnnAssign) {
	// Annotated assignment
	// The annotation is evaluated lazily, so not processed here.

	// Find literal strings in the annotation that need to be processed, because we are not otherwise processing it.
	expressions := []parser2.Expr{}
	getExpressions(&expressions, element.Annotation)
	for _, expr := range expressions {
		constExpr, isConst := expr.(*parser2.Constant)
		if isConst {
			self.convertElementConstant(constExpr)
		}
	}

	// Process the right side (may not exist).
	if element.Value != nil {
		self.convertBlock(element.Value, &convertBlockArgs{parentObj: element, parentAttr: "Value"})
	}

	// If the value was converted into a temp variable, it should have the same annotation as the target.
	temp, isTemp := element.Value.(*tempStruct)
	if isTemp {
		self.addCode(sf("%s: %s", temp.name, unparse(element.Annotation)))
	}

	// Process the target (always a single target).
	self.convertBlock(element.Target, &convertBlockArgs{parentObj: element, parentAttr: "Target",
		inAssignTarget: true})

	if element.Value != nil {
		self.addCode(fmt.Sprintf("%s: %s = %s", unparse(element.Target), unparse(element.Annotation),
			unparse(element.Value)))

		// Add set event for target (ignore annotation position).
		if self.detailed {
			trgStartLine, trgStartCol, trgEndLine, trgEndCol := self.getPosition(element.Target)
			self.addSet([4]int{trgStartLine, trgStartCol, trgEndLine, trgEndCol})
		}

	} else {
		// No value, just generate the declaration.
		self.addCode(fmt.Sprintf("%s: %s", unparse(element.Target), unparse(element.Annotation)))
	}
}

func (self *Converter) getPositionAnnAssign(element *parser2.AnnAssign) (int, int, int, int, bool) {
	startLine, startCol, endLine, endCol := self.getPosition(element.Target)
	if element.Value != nil {
		_, _, endLine, endCol = self.getPosition(element.Value)
	} else {
		_, _, endLine, endCol = self.getPosition(element.Annotation)
	}
	return startLine, startCol, endLine, endCol, false
}

func getExpressionsAnnAssign(expressions *[]parser2.Expr, element *parser2.AnnAssign) {
	getExpressions(expressions, element.Value)
	getExpressions(expressions, element.Target)
	getExpressions(expressions, element.Annotation)
}
