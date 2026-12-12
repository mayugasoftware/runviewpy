package converter

import (
	"fmt"

	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementArguments(element *parser2.Arguments) {
	// Arguments: internal component of FunctionDef and Lambda.

	defaultIndex := 0

	// Positional only args: some or all could have default values.
	nPosWithDefaults := len(element.Defaults) - len(element.Args)
	for i := range element.PosOnly {
		posOnlyLeft := len(element.PosOnly) - i
		if posOnlyLeft <= nPosWithDefaults {
			// This pos-only argument has a default value.
			self.convertBlock(element.Defaults[defaultIndex],
				&convertBlockArgs{parentObj: element, parentAttr: "Defaults", parentIndexPtr: &defaultIndex})
			defaultIndex++
		}
	}

	// Regular arguments, can have defaults.
	defaultsLeft := len(element.Defaults) - defaultIndex
	for i, arg := range element.Args {
		self.convertBlock(arg, &convertBlockArgs{parentObj: element, parentAttr: "Args", parentIndexPtr: &i})
		argsLeft := len(element.Args) - i
		if argsLeft <= defaultsLeft {
			self.convertBlock(element.Defaults[defaultIndex],
				&convertBlockArgs{parentObj: element, parentAttr: "Defaults", parentIndexPtr: &defaultIndex})
			defaultIndex++
		}
	}

	// vararg (*arg)
	if element.Vararg != nil {
		self.convertBlock(element.Vararg, &convertBlockArgs{parentObj: element, parentAttr: "Vararg"})
	}

	for i, kwonly := range element.KwOnly {
		self.convertBlock(kwonly, &convertBlockArgs{parentObj: element, parentAttr: "KwOnly", parentIndexPtr: &i})
		if element.KwOnlyDef[i] != nil {
			self.convertBlock(element.KwOnlyDef[i],
				&convertBlockArgs{parentObj: element, parentAttr: "KwOnlyDef", parentIndexPtr: &i})
		}
	}

	// kwarg (**kwarg)
	if element.Kwarg != nil {
		self.convertBlock(element.Kwarg, &convertBlockArgs{parentObj: element, parentAttr: "Kwarg"})
	}
}

func (self *Converter) getPositionArguments(element *parser2.Arguments) (int, int, int, int, bool) {
	// Note: will return all zeros if there are no arguments, because it has no other indication of position.

	// Find start position.
	var startLine, startCol int
	if len(element.PosOnly) > 0 {
		startLine, startCol, _, _ = self.getPosition(element.PosOnly[0])
	} else if len(element.Args) > 0 {
		startLine, startCol, _, _ = self.getPosition(element.Args[0])
	} else if element.Vararg != nil {
		startLine, startCol, _, _ = self.getPosition(element.Vararg)
	} else if len(element.KwOnly) > 0 {
		startLine, startCol, _, _ = self.getPosition(element.KwOnly[0])
	} else if element.Kwarg != nil {
		startLine, startCol, _, _ = self.getPosition(element.Kwarg)
	}

	// Find end position.
	var endLine, endCol int
	if element.Kwarg != nil {
		_, _, endLine, endCol = self.getPosition(element.Kwarg)
	} else if len(element.KwOnly) > 0 {
		if element.KwOnlyDef[len(element.KwOnly)-1] != nil {
			_, _, endLine, endCol = self.getPosition(element.KwOnlyDef[len(element.KwOnly)-1])
		} else {
			_, _, endLine, endCol = self.getPosition(element.KwOnly[len(element.KwOnly)-1])
		}
	} else if element.Vararg != nil {
		_, _, endLine, endCol = self.getPosition(element.Vararg)
	} else if len(element.Args) > 0 {
		if len(element.Defaults) > 0 {
			_, _, endLine, endCol = self.getPosition(element.Defaults[len(element.Defaults)-1])
		} else {
			_, _, endLine, endCol = self.getPosition(element.Args[len(element.Args)-1])
		}
	} else if len(element.PosOnly) > 0 {
		if len(element.Defaults) > 0 {
			_, _, endLine, endCol = self.getPosition(element.Defaults[len(element.Defaults)-1])
		} else {
			_, _, endLine, endCol = self.getPosition(element.PosOnly[len(element.PosOnly)-1])
		}
	}

	return startLine, startCol, endLine, endCol, false
}

func unparseArguments(element *parser2.Arguments) string {

	funcStr := ""

	nPosOnlyDefaults := max(0, len(element.Defaults)-len(element.Args))
	nArgsDefaults := len(element.Defaults) - nPosOnlyDefaults
	defaultIndex := 0

	// Positional only arguments
	for i, posOnly := range element.PosOnly {
		if i >= len(element.PosOnly)-nPosOnlyDefaults {
			// has default
			funcStr += fmt.Sprintf("%s = %s, ", unparse(posOnly), unparse(element.Defaults[defaultIndex]))
			defaultIndex++
		} else {
			// no default
			funcStr += unparse(posOnly) + ", "
		}
	}
	if len(element.PosOnly) > 0 {
		funcStr += "/, "
	}

	// Regular arguments
	for i, arg := range element.Args {
		if i >= len(element.Args)-nArgsDefaults {
			// has default
			funcStr += fmt.Sprintf("%s = %s, ", unparse(arg), unparse(element.Defaults[defaultIndex]))
			defaultIndex++
		} else {
			// no default
			funcStr += unparse(arg) + ", "
		}
	}

	// *args
	if element.Vararg != nil {
		funcStr += fmt.Sprintf("*%s, ", unparse(element.Vararg))
	}

	// Keyword-only arguments, all have defaults.
	if len(element.KwOnly) > 0 && element.Vararg == nil {
		// Indicate the start of keyword-only args.
		funcStr += "*, "
	}

	// Keyword-only args: all have default values
	for i, kwOnly := range element.KwOnly {
		if element.KwOnlyDef[i] == nil {
			funcStr += fmt.Sprintf("%s, ", unparse(kwOnly))
		} else {
			funcStr += fmt.Sprintf("%s = %s, ", unparse(kwOnly), unparse(element.KwOnlyDef[i]))
		}
	}

	// **kwargs
	if element.Kwarg != nil {
		funcStr += fmt.Sprintf("**%s, ", unparse(element.Kwarg))
	}

	// Remove last comma if there are any arguments.
	if len(funcStr) > 0 {
		funcStr = funcStr[:len(funcStr)-2]
	}

	return funcStr
}

func getExpressionsArguments(expressions *[]parser2.Expr, element *parser2.Arguments) {
	for _, arg := range element.PosOnly {
		getExpressions(expressions, arg)
	}
	for _, arg := range element.Args {
		getExpressions(expressions, arg)
	}
	if element.Vararg != nil {
		getExpressions(expressions, element.Vararg)
	}
	for _, arg := range element.KwOnly {
		getExpressions(expressions, arg)
	}
	for _, def := range element.KwOnlyDef {
		getExpressions(expressions, def)
	}
	if element.Kwarg != nil {
		getExpressions(expressions, element.Kwarg)
	}
	for _, def := range element.Defaults {
		getExpressions(expressions, def)
	}
}

func getArgumentNames(element *parser2.Arguments) []string {
	argNames := []string{}
	for _, arg := range element.PosOnly {
		argNames = append(argNames, arg.Name)
	}
	for _, arg := range element.Args {
		argNames = append(argNames, arg.Name)
	}
	if element.Vararg != nil {
		argNames = append(argNames, element.Vararg.Name)
	}
	for _, arg := range element.KwOnly {
		argNames = append(argNames, arg.Name)
	}
	if element.Kwarg != nil {
		argNames = append(argNames, element.Kwarg.Name)
	}
	return argNames
}
