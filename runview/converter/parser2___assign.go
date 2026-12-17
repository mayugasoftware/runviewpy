package converter

import (
	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementAssign(element *parser2.Assign, args *convertBlockArgs) {
	// Data assignment

	// Process the right side (sources).
	self.convertBlock(element.Value, &convertBlockArgs{parentObj: element, parentAttr: "Value",
		inAssignTarget: args.inAssignTarget})

	assignStr := ""

	// Loop over targets (can be multiple, e.g., x = y = z).
	for _, target := range element.Targets {

		// Recursively process the loop targets.
		self.convertAssignmentTarget(target)

		assignStr += unparse(target) + " = "
	} // Targets

	assignStr += unparse(element.Value)
	self.addCode(assignStr)

	if self.detailed {
		// Add a set event for each target (single event, even if the target is a collection).
		for _, target := range element.Targets {
			self.addSet(self.getPosition4int(target))
		}
	}

}

func (self *Converter) getPositionAssign(element *parser2.Assign) (int, int, int, int, bool) {
	startLine, startCol, _, _ := self.getPosition(element.Targets[0])
	_, _, endLine, endCol := self.getPosition(element.Value)
	return startLine, startCol, endLine, endCol, false
}

func getExpressionsAssign(expressions *[]parser2.Expr, element *parser2.Assign) {
	getExpressions(expressions, element.Value)
	getExpressions(expressions, element.Targets)
}
