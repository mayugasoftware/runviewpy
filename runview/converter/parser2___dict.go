package converter

import (
	"fmt"

	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementDict(element *parser2.Dict) {
	// Dict literal: Convert each key and value from left to right.

	for i, key := range element.Keys {
		if key != nil {
			// nil means it's an expansion ** operator.
			self.convertBlock(key,
				&convertBlockArgs{parentObj: element, parentAttr: "Keys", parentIndexPtr: &i})
		}
		self.convertBlock(element.Values[i],
			&convertBlockArgs{parentObj: element, parentAttr: "Values", parentIndexPtr: &i})
	}
}

func (self *Converter) getPositionDict(element *parser2.Dict) (int, int, int, int, bool) {

	startLine := element.P.Line - 1
	startCol := element.P.Col

	// Find the closing brace.
	var endLine, endCol int
	if len(element.Values) > 0 {
		// Find the end of the last value.
		_, _, endLine, endCol = self.getPosition(element.Values[len(element.Values)-1])
		endLine, endCol = self.findStrEnd("}", endLine, endCol)
	} else {
		// Empty dict
		endLine, endCol = self.findStrEnd("}", startLine, startCol+1)
	}

	return startLine, startCol, endLine, endCol, true
}

func unparseDict(element *parser2.Dict) string {
	outStr := "{"

	numKeys := len(element.Keys)
	for i, key := range element.Keys {
		if key != nil {
			outStr += fmt.Sprintf("%s: %s", unparse(key), unparse(element.Values[i]))
		} else {
			outStr += fmt.Sprintf("**%s", unparse(element.Values[i]))
		}
		if i < numKeys-1 {
			outStr += ", "
		}
	}

	outStr += "}"

	return outStr
}

func getExpressionsDict(expressions *[]parser2.Expr, element *parser2.Dict) {
	for _, key := range element.Keys {
		getExpressions(expressions, key)
	}
	for _, value := range element.Values {
		getExpressions(expressions, value)
	}
}
