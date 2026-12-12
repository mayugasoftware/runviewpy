package converter

import (
	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementCall(element *parser2.Call, args *convertBlockArgs) {
	// Function call: process the function reference and the arguments,
	// then call the function and store the result in a temp var.

	// The function name can be a complex expression (e.g., attribute or the output of another function),
	// so convert it to a temp var if necessary.
	self.convertBlock(element.Func, &convertBlockArgs{parentObj: element, parentAttr: "Func"})

	if len(element.Args) == 1 && len(element.Keywords) == 0 {
		// Prevent mistaking the function call parentheses for wrappers around a single argument.
		p := getP(element.Args[0])
		p.InSingleFuncArg = true
	}

	// Process positional arguments.
	for i, arg := range element.Args {
		self.convertBlock(arg, &convertBlockArgs{parentObj: element, parentAttr: "Args", parentIndexPtr: &i})
	}

	// Process keyword args. Keyword is a constant string, but value can be a complex expression.
	for _, keyword := range element.Keywords {
		self.convertBlock(keyword.Value, &convertBlockArgs{parentObj: keyword, parentAttr: "Value"})
	}

	// Record a call event before entering the function.
	funcLoc := self.getPosition4int(element)
	self.addCall(funcLoc)

	// Generate the function call code and assign to a temp var.
	tempVar := self.assignTempVarNoGet(unparse(element), funcLoc)

	// Record the returned value from the function call.
	self.addFuncPost(tempVar.name)

	// Replace the function call with the temp result.
	self.setParentElement(tempVar, args.parentObj, args.parentAttr, args.parentIndexPtr)
}

func (self *Converter) getPositionCall(element *parser2.Call) (int, int, int, int, bool) {
	startLine, startCol := element.P.Line-1, element.P.Col
	_, _, endLine, endCol := self.getPosition(element.Func)

	openParensLine, openParensCol := self.findStrEnd("(", endLine, endCol)
	openParensCol--

	if len(element.Keywords) > 0 {
		_, _, endLine, endCol = self.getPosition(element.Keywords[len(element.Keywords)-1].Value)
	} else if len(element.Args) > 0 {
		var argStartLine, argStartCol int
		argStartLine, argStartCol, endLine, endCol = self.getPosition(element.Args[len(element.Args)-1])
		if len(element.Args) == 1 && argStartLine == openParensLine && argStartCol == openParensCol {
			// Function call parens mistakenly picked up as wrappers, drop one level.
			endLine, endCol = self.findStrStart(")", endLine, endCol)
		}
	}

	// Find the end of the call (closing parenthesis).
	endLine, endCol = self.findStrEnd(")", endLine, endCol)

	return startLine, startCol, endLine, endCol, true
}

func unparseCall(element *parser2.Call) string {

	callStr := unparse(element.Func) + "("

	// Add arguments.
	lenBeforeArgs := len(callStr)
	for _, arg := range element.Args {
		callStr += unparse(arg) + ", "
	}
	for _, keyword := range element.Keywords {
		if keyword.Arg != "" {
			callStr += keyword.Arg + "=" + unparse(keyword.Value) + ", "
		} else { // **kwargs dict
			callStr += "**" + unparse(keyword.Value) + ", "
		}
	}

	// Remove last comma.
	if len(callStr) > lenBeforeArgs {
		callStr = callStr[:len(callStr)-2]
	}

	callStr += ")"
	return callStr
}

func getExpressionsCall(expressions *[]parser2.Expr, element *parser2.Call) {
	getExpressions(expressions, element.Func)
	for _, arg := range element.Args {
		getExpressions(expressions, arg)
	}
	for _, kw := range element.Keywords {
		getExpressions(expressions, kw)
	}
}
