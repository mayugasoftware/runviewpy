package converter

import (
	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementMatch(element *parser2.Match) {
	// Match sequence: convert expressions in cases to temp functions,
	// because we don't know in advance if they will be evaluated.

	// Process the subject so it gets evaluated only once.
	self.convertBlock(element.Subject, &convertBlockArgs{parentObj: element, parentAttr: "Subject"})

	// Process the cases without producing any case outputs yet, just add conversion logic.
	for _, case_ := range element.Cases {
		self.convertBlock(case_.Pattern, &convertBlockArgs{parentObj: case_, parentAttr: "Pattern"})

		if case_.Guard != nil {
			// Convert the guards (can be any expression) to temp functions for on-demand evaluation.
			tempFunc := self.getExprFunc(case_.Guard, "", false)
			if tempFunc != nil {
				case_.Guard = tempFunc
			}
		}
	}

	// Output the match logic after all conversions to temp functions are complete.
	self.addCode(sf("match %s:", unparse(element.Subject)))
	self.increaseIndent()

	for _, case_ := range element.Cases {
		// Add the case header.
		if case_.Guard != nil {
			self.addCode(sf("case %s if %s:", unparse(case_.Pattern), unparse(case_.Guard)))
		} else {
			self.addCode(sf("case %s:", unparse(case_.Pattern)))
		}

		// Process the case body.
		self.increaseIndent()
		self.convertBlockSlice(case_.Body)
		self.decreaseIndent()
	}

	self.decreaseIndent()
}

func (self *Converter) getPositionMatch(element *parser2.Match) (int, int, int, int, bool) {
	startLine := element.P.Line - 1
	startCol := element.P.Col

	// Find end position of the last case.
	_, _, endLine, endCol := self.getPosition(element.Cases[len(element.Cases)-1])

	return startLine, startCol, endLine, endCol, false
}

func getExpressionsMatch(expressions *[]parser2.Expr, element *parser2.Match) {
	getExpressions(expressions, element.Subject)
	for _, matchCase := range element.Cases {
		getExpressions(expressions, matchCase)
	}
}
