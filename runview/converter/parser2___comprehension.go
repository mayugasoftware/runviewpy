package converter

import (
	"slices"

	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementComprehension(element *parser2.Comprehension) {
	// Comprehension: internal component of ListComp, SetComp, DictComp or GeneratorExp.
	// Convert the evaluation of the loop targets, iterators and if conditions to temp functions.

	asyncStr := ""
	if element.IsAsync {
		asyncStr = "async "
	}

	if self.detailed {
		// Record a For event.
		startLine, startCol, _, _ := self.getPosition(element.Target)
		_, _, endLine, endCol := self.getPosition(element.Iter)
		startLine, startCol = self.findStrStart(asyncStr+"for", startLine, startCol)
		self.addEvent("for", &eventArgs{loc: [4]int{startLine, startCol, endLine, endCol}})
	}

	// Process the iterator.
	tempFunc := self.getExprFunc(element.Iter, "", false)
	if tempFunc != nil {
		element.Iter = tempFunc
	}

	// Process the target variable to convert possible complex expressions.
	// Recursively process the loop targets.
	self.convertAssignmentTarget(element.Target)

	// Process the If condition(s).
	for i, ifElement := range element.Ifs {
		if self.detailed {
			// Record an If event.
			startLine, startCol, endLine, endCol := self.getPosition(element.Ifs[i])
			startLine, startCol = self.findStrStart("if", startLine, startCol)
			self.addEvent("if", &eventArgs{loc: [4]int{startLine, startCol, endLine, endCol}})
		}
		tempFunc := self.getExprFunc(ifElement, "", false)
		if tempFunc != nil {
			element.Ifs[i] = tempFunc
		}
	}
}

func (self *Converter) getPositionComprehension(element *parser2.Comprehension) (int, int, int, int, bool) {

	// Find the initial "for" or "async for" keyword.
	startLine, startCol, _, _ := self.getPosition(element.Target)
	startLine, startCol = self.findStrStart("for", startLine, startCol)
	if element.IsAsync {
		startLine, startCol = self.findStrStart("async", startLine, startCol)
	}

	var endLine, endCol int
	if len(element.Ifs) > 0 {
		_, _, endLine, endCol = self.getPosition(element.Ifs[len(element.Ifs)-1])
	} else {
		_, _, endLine, endCol = self.getPosition(element.Iter)
	}

	return startLine, startCol, endLine, endCol, false
}

func unparseComprehension(element *parser2.Comprehension) string {
	outStr := "for "
	if element.IsAsync {
		outStr = "async " + outStr
	}

	outStr += sf("%s in %s", unparse(element.Target), unparse(element.Iter))

	for _, ifElement := range element.Ifs {
		outStr += sf(" if %s", unparse(ifElement))
	}

	return outStr
}

func getExpressionsComprehension(expressions *[]parser2.Expr, element *parser2.Comprehension, comprehensionLocalVars *[]string) {

	// Targets that are name references are local to the comprehension, otherwise public.
	// Pass along only the public expressions.
	comprehensionTargets := []parser2.Expr{}

	getComprehensionTargets(element.Target, comprehensionTargets, comprehensionLocalVars)
	*expressions = append(*expressions, comprehensionTargets...)

	for _, if_ := range element.Ifs {
		// Add expressions used in the ifs only if they are not local comprehension targets.
		ifExpressions := []parser2.Expr{}
		getExpressions(&ifExpressions, if_)
		for _, expr := range ifExpressions {
			nameExpr, isName := expr.(*parser2.Name)
			if !(isName && slices.Contains(*comprehensionLocalVars, nameExpr.Id)) {
				*expressions = append(*expressions, expr)
			}

		}
	}
	getExpressions(expressions, element.Iter)
}

func getComprehensionTargets(element any, targetList []parser2.Expr, comprehensionVars *[]string) {
	// Find all comprehension targets so they can be marked as internal.
	switch element := element.(type) {
	case *parser2.List, *parser2.Tuple:
		for _, elt := range getElts(element) {
			getComprehensionTargets(elt, targetList, comprehensionVars)
		}
	case *parser2.Name:
		*comprehensionVars = append(*comprehensionVars, element.Id)
	case *parser2.Expr:
		targetList = append(targetList, *element)
	}
}
