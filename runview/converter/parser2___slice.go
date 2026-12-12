package converter

import (
	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementSlice(element *parser2.Slice) {
	// Indexing slice: process lower bound, then upper bound, then step.
	// Each of them may or may not exist.

	if element.Lower != nil {
		self.convertBlock(element.Lower, &convertBlockArgs{parentObj: element, parentAttr: "Lower"})
	}

	if element.Upper != nil {
		self.convertBlock(element.Upper, &convertBlockArgs{parentObj: element, parentAttr: "Upper"})
	}

	if element.Step != nil {
		self.convertBlock(element.Step, &convertBlockArgs{parentObj: element, parentAttr: "Step"})
	}
}

func (self *Converter) getPositionSlice(element *parser2.Slice) (int, int, int, int, bool) {
	startLine := element.P.Line - 1
	startCol := element.P.Col

	// Find the end of the rightmost existing component.
	var endLine, endCol, nextCharLine, nextCharCol int
	var nextChar rune
	if element.Step != nil {
		_, _, endLine, endCol = self.getPosition(element.Step)
	} else if element.Upper != nil {
		_, _, endLine, endCol = self.getPosition(element.Upper)
		nextCharLine, nextCharCol, nextChar = self.findNextChar(endLine, endCol)
		// Colon may or may not exist after upper bound
		if nextChar == ':' {
			endLine = nextCharLine
			endCol = nextCharCol + 1
		}
	} else if element.Lower != nil {
		_, _, endLine, endCol = self.getPosition(element.Lower)
		// Colon always exists after lower bound.
		endLine, endCol = self.findStrEnd(":", endLine, endCol)
	} else {
		// Empty slice can have one or two colons.
		endLine, endCol = self.findStrEnd(":", startLine, startCol)
		nextCharLine, nextCharCol, nextChar = self.findNextChar(endLine, endCol)
		if nextChar == ':' {
			endLine = nextCharLine
			endCol = nextCharCol + 1
		}
	}

	return startLine, startCol, endLine, endCol, false
}

func unparseSlice(element *parser2.Slice) string {
	sliceStr := ""

	if element.Lower != nil {
		sliceStr += unparse(element.Lower)
	}

	sliceStr += ":"

	if element.Upper != nil {
		sliceStr += unparse(element.Upper)
	}

	if element.Step != nil {
		sliceStr += ":" + unparse(element.Step)
	}

	return sliceStr
}

func getExpressionsSlice(expressions *[]parser2.Expr, element *parser2.Slice) {
	getExpressions(expressions, element.Lower)
	getExpressions(expressions, element.Upper)
	getExpressions(expressions, element.Step)
}
