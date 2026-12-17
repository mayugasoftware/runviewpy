package converter

import (
	"fmt"

	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementAugAssign(element *parser2.AugAssign) {
	// Augmented assignment, e.g., x += 1. The left side is both a source and a target.
	// We can only record a set operation on the target because getting its value can change the internal state.
	// AugAssign behavior is independent of regular BinOp behavior, depending on how the object is implemented
	// (__iadd__ vs __add__).

	// Process the left side as an assignment target (not source).
	self.convertBlock(element.Target, &convertBlockArgs{parentObj: element, parentAttr: "Target",
		inAssignTarget: true})

	// Process the right side (value).
	self.convertBlock(element.Value, &convertBlockArgs{parentObj: element, parentAttr: "Value"})

	trgStartLine, trgStartCol, trgEndLine, trgEndCol := self.getPosition(element.Target)
	_, _, valEndLine, valEndCol := self.getPosition(element.Value)

	// if this is a name reference, add a get operation on the target before the assignment.
	// If it's a different type, it is unsafe because it can invoke unwanted internal logic.
	name, isName := element.Target.(*parser2.Name)
	if isName {
		// Make the coordinates include the operand so that the get doesn't overlap with the target set.
		get1EndLine, get1EndCol := self.findStrEnd(binOpStrings[element.Op], trgEndLine, trgEndCol)
		self.addGet(name.Id, [4]int{trgStartLine, trgStartCol, get1EndLine, get1EndCol})
	}

	// Generate the assignment code.
	self.addCode(fmt.Sprintf("%s %s= %s",
		unparse(element.Target), binOpStrings[element.Op], unparse(element.Value)))

	// Record a set operation.
	if self.detailed {
		self.addSet([4]int{trgStartLine, trgStartCol, trgEndLine, trgEndCol})
	}

	// if this is a name reference, add a get operation on the result,
	// spanning the entire assignment so it doens't overlap with the "before" get.
	if isName {
		self.addGet(name.Id, [4]int{trgStartLine, trgStartCol, valEndLine, valEndCol})
	}
}

func (self *Converter) getPositionAugAssign(element *parser2.AugAssign) (int, int, int, int, bool) {
	startLine, startCol, _, _ := self.getPosition(element.Target)
	_, _, endLine, endCol := self.getPosition(element.Value)
	return startLine, startCol, endLine, endCol, false
}

func getExpressionsAugAssign(expressions *[]parser2.Expr, element *parser2.AugAssign) {
	getExpressions(expressions, element.Value)
	getExpressions(expressions, element.Target)
}
