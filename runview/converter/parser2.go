// Logic to handle gopapy parser2 structs.

package converter

import (
	"fmt"
	"log"
	"os"
	"reflect"

	"github.com/tamnd/gopapy/v2/parser2"
)

// Get the end position of an element (gopapy only provides beginning and sometimes not accurately).
func (self *Converter) getPosition(element any) (int, int, int, int) {

	var startLine, startCol, endLine, endCol int

	// Some element types may be wrapped in parentheses, in which case the start and end coordinates
	// need to be adjusted to before and after the parentheses.
	var checkParentheses bool

	switch element := element.(type) {

	case *parser2.ExprStmt:
		// A general container for expressions. Get the position of the element inside it.
		return self.getPosition(element.Value)

	case *tempStruct:
		// Struct used for elements converted to temp variables, already populated with the right coordinates.
		startLine = element.startLine
		startCol = element.startCol
		endLine = element.endLine
		endCol = element.endCol

	case *parser2.AnnAssign:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionAnnAssign(element)

	case *parser2.Arg:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionArg(element)

	case *parser2.Arguments:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionArguments(element)

	case *parser2.Assert:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionAssert(element)

	case *parser2.Assign:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionAssign(element)

	case *parser2.AsyncFor:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionAsyncFor(element)

	case *parser2.AsyncFunctionDef:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionAsyncFunctionDef(element)

	case *parser2.AsyncWith:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionAsyncWith(element)

	case *parser2.Attribute:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionAttribute(element)

	case *parser2.AugAssign:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionAugAssign(element)

	case *parser2.Await:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionAwait(element)

	case *parser2.BinOp:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionBinOp(element)

	case *parser2.BoolOp:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionBoolOp(element)

	case *parser2.Break:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionBreak(element)

	case *parser2.Call:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionCall(element)

	case *parser2.ClassDef:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionClassDef(element)

	case *parser2.Compare:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionCompare(element)

	case *parser2.Comprehension:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionComprehension(element)

	case *parser2.Constant:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionConstant(element)

	case *parser2.Continue:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionContinue(element)

	case *parser2.Delete:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionDelete(element)

	case *parser2.Dict:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionDict(element)

	case *parser2.DictComp:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionDictComp(element)

	case *parser2.FormattedValue:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionFormattedValue(element)

	case *parser2.For:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionFor(element)

	case *parser2.FunctionDef:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionFunctionDef(element)

	case *parser2.GeneratorExp:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionGeneratorExp(element)

	case *parser2.Global:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionGlobal(element)

	case *parser2.If:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionIf(element)

	case *parser2.IfExp:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionIfExp(element)

	case *parser2.Import:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionImport(element)

	case *parser2.ImportFrom:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionImportFrom(element)

	case *parser2.JoinedStr:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionJoinedStr(element)

	case *parser2.Lambda:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionLambda(element)

	case *parser2.List:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionList(element)

	case *parser2.ListComp:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionListComp(element)

	case *parser2.Match:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionMatch(element)

	case *parser2.MatchCase:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionMatchCase(element)

	case *parser2.Name:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionName(element)

	case *parser2.NamedExpr:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionNamedExpr(element)

	case *parser2.Nonlocal:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionNonlocal(element)

	case *parser2.Pass:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionPass(element)

	case *parser2.ParamSpec:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionParamSpec(element)

	case *parser2.Raise:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionRaise(element)

	case *parser2.Return:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionReturn(element)

	case *parser2.Set:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionSet(element)

	case *parser2.SetComp:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionSetComp(element)

	case *parser2.Slice:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionSlice(element)

	case *parser2.Starred:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionStarred(element)

	case *parser2.Subscript:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionSubscript(element)

	case *parser2.TemplateStr:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionTemplateStr(element)

	case *parser2.Try:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionTry(element)

	case *parser2.Tuple:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionTuple(element)

	case *parser2.TypeAlias:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionTypeAlias(element)

	case *parser2.TypeVar:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionTypeVar(element)

	case *parser2.TypeVarTuple:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionTypeVarTuple(element)

	case *parser2.UnaryOp:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionUnaryOp(element)

	case *parser2.While:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionWhile(element)

	case *parser2.With:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionWith(element)

	case *parser2.WithItem:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionWithItem(element)

	case *parser2.Yield:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionYield(element)

	case *parser2.YieldFrom:
		startLine, startCol, endLine, endCol, checkParentheses = self.getPositionYieldFrom(element)

	default:
		fmt.Println("Error: getPosition called with an unexpected type")
		self.parseError(element)
	}

	if checkParentheses {
		// Extend the coordinates if the element if wrapped in parentheses (potenitally multiple pairs).
		pairsFound := 0
		revertStartLine := startLine
		revertStartCol := startCol
		revertEndLine := endLine
		revertEndCol := endCol
		for {
			leftLine, leftCol, leftChar := self.findPreviousChar(startLine, startCol)
			rightLine, rightCol, rightChar := self.findNextChar(endLine, endCol)
			if leftChar == '(' && rightChar == ')' {
				revertStartLine = startLine
				startLine = leftLine
				revertStartCol = startCol
				startCol = leftCol
				revertEndLine = endLine
				endLine = rightLine
				revertEndCol = endCol
				endCol = rightCol + 1
				pairsFound++
			} else {
				break
			}
		}
		p := getP(element)
		if p.InSingleFuncArg && pairsFound > 0 {
			// If this is a single argument to a function, then the outermost parentheses belong to the function call
			// and are not wrappers. Revert to the closest pair.
			startLine = revertStartLine
			startCol = revertStartCol
			endLine = revertEndLine
			endCol = revertEndCol
		}
	}

	return startLine, startCol, endLine, endCol

} // getEndPos

func (self *Converter) getPosition4int(element any) [4]int {
	startLine, startCol, endLine, endCol := self.getPosition(element)
	return [4]int{startLine, startCol, endLine, endCol}
}

func unparse(element any) string {

	// Recreate Python code from parser2 structs.
	// It is not the same as the original source code but functionally identical.

	switch element := element.(type) {

	case *parser2.ExprStmt:
		// General expression struct, parse what's inside it.
		return unparse(element.Value)

	case *tempStruct:
		// Struct used for elements converted to temp variables.

		if element.isFunc {
			if !element.await {
				return sf("%s(%s)", element.name, element.funcArg)
			} else {
				return sf("await %s(%s)", element.name, element.funcArg)
			}
		}
		if element.isAttr {
			return sf("%s.%s", element.name, element.name)
		}
		return element.name

	case *parser2.Arg:
		return unparseArg(element)

	case *parser2.Arguments:
		return unparseArguments(element)

	case *parser2.Attribute:
		return unparseAttribute(element)

	case *parser2.Await:
		return unparseAwait(element)

	case *parser2.BoolOp:
		return unparseBoolOp(element)

	case *parser2.Call:
		return unparseCall(element)

	case *parser2.Compare:
		return unparseCompare(element)

	case *parser2.Dict:
		return unparseDict(element)

	case *parser2.DictComp:
		return unparseDictComp(element)

	case *parser2.BinOp:
		return unparseBinOp(element)

	case *parser2.Constant:
		return unparseConstant(element, true)

	case *parser2.FormattedValue:
		return unparseFormattedValue(element)

	case *parser2.Global:
		return unparseGlobal(element)

	case *parser2.GeneratorExp:
		return unparseGeneratorExp(element)

	case *parser2.IfExp:
		return unparseIfExp(element)

	case *parser2.Import:
		return unparseImport(element)

	case *parser2.ImportFrom:
		return unparseImportFrom(element)

	case *parser2.JoinedStr:
		return unparseJoinedStr(element, false)

	case *parser2.Lambda:
		return unparseLambda(element)

	case *parser2.List:
		return unparseList(element)

	case *parser2.ListComp:
		return unparseListComp(element)

	case *parser2.MatchAs:
		return unparseMatchAs(element)

	case *parser2.MatchClass:
		return unparseMatchClass(element)

	case *parser2.MatchMapping:
		return unparseMatchMapping(element)

	case *parser2.MatchOr:
		return unparseMatchOr(element)

	case *parser2.MatchSequence:
		return unparseMatchSequence(element)

	case *parser2.MatchSingleton:
		return unparseMatchSingleton(element)

	case *parser2.MatchStar:
		return unparseMatchStar(element)

	case *parser2.MatchValue:
		return unparseMatchValue(element)

	case *parser2.Name:
		return unparseName(element)

	case *parser2.NamedExpr:
		return unparseNamedExpr(element)

	case *parser2.Nonlocal:
		return unparseNonlocal(element)

	case *parser2.ParamSpec:
		return unparseParamSpec(element)

	case *parser2.Raise:
		return unparseRaise(element)

	case *parser2.Set:
		return unparseSet(element)

	case *parser2.SetComp:
		return unparseSetComp(element)

	case *parser2.Slice:
		return unparseSlice(element)

	case *parser2.Starred:
		return unparseStarred(element)

	case *parser2.Subscript:
		return unparseSubscript(element)

	case *parser2.Tuple:
		return unparseTuple(element)

	case *parser2.TypeAlias:
		return unparseTypeAlias(element)

	case *parser2.TypeVar:
		return unparseTypeVar(element)

	case *parser2.TypeVarTuple:
		return unparseTypeVarTuple(element)

	case *parser2.UnaryOp:
		return unparseUnaryOp(element)

	case *parser2.WithItem:
		return unparseWithItem(element)

	case *parser2.Yield:
		return unparseYield(element)

	case *parser2.YieldFrom:
		return unparseYieldFrom(element)

	default:
		fmt.Printf("Error: unparse called with an unexpected type: %T\n", element)
		os.Exit(1)
	}

	return ""

} // unparse

// Recursively get all child expression nodes of an element.
func getExpressions(expressions *[]parser2.Expr, element any) {

	// If slice of expressions, iterate.
	exprs, isExprs := element.([]parser2.Expr)
	if isExprs {
		for _, expr := range exprs {
			getExpressions(expressions, expr)
		}
		return
	}
	stmts, isStmts := element.([]parser2.Stmt)
	if isStmts {
		for _, stmt := range stmts {
			getExpressions(expressions, stmt)
		}
		return
	}

	expr, isExpr := element.(parser2.Expr)
	if isExpr {
		*expressions = append(*expressions, expr)
	}

	switch element := element.(type) {

	case *parser2.ExprStmt:
		// Expression container
		getExpressions(expressions, element.Value)

	case *parser2.AnnAssign:
		getExpressionsAnnAssign(expressions, element)

	case *parser2.Arg:
		getExpressionsArg(expressions, element)

	case *parser2.Arguments:
		getExpressionsArguments(expressions, element)

	case *parser2.Assert:
		getExpressionsAssert(expressions, element)

	case *parser2.Assign:
		getExpressionsAssign(expressions, element)

	case *parser2.AsyncFor:
		getExpressionsAsyncFor(expressions, element)

	case *parser2.AsyncFunctionDef:
		getExpressionsAsyncFunctionDef(expressions, element)

	case *parser2.AsyncWith:
		getExpressionsAsyncWith(expressions, element)

	case *parser2.Attribute:
		getExpressionsAttribute(expressions, element)

	case *parser2.AugAssign:
		getExpressionsAugAssign(expressions, element)

	case *parser2.Await:
		getExpressionsAwait(expressions, element)

	case *parser2.BinOp:
		getExpressionsBinOp(expressions, element)

	case *parser2.BoolOp:
		getExpressionsBoolOp(expressions, element)

	case *parser2.Call:
		getExpressionsCall(expressions, element)

	case *parser2.ClassDef:
		getExpressionsClassDef(expressions, element)

	case *parser2.Compare:
		getExpressionsCompare(expressions, element)

	case *parser2.Constant:
		getExpressionsConstant(expressions, element)

	case *parser2.Delete:
		getExpressionsDelete(expressions, element)

	case *parser2.Dict:
		getExpressionsDict(expressions, element)

	case *parser2.DictComp:
		getExpressionsDictComp(expressions, element)

	case *parser2.ExceptHandler:
		getExpressionsExceptHandler(expressions, element)

	case *parser2.For:
		getExpressionsFor(expressions, element)

	case *parser2.FormattedValue:
		getExpressionsFormattedValue(expressions, element)

	case *parser2.FunctionDef:
		getExpressionsFunctionDef(expressions, element)

	case *parser2.GeneratorExp:
		getExpressionsGeneratorExp(expressions, element)

	case *parser2.If:
		getExpressionsIf(expressions, element)

	case *parser2.IfExp:
		getExpressionsIfExp(expressions, element)

	case *parser2.JoinedStr:
		getExpressionsJoinedStr(expressions, element)

	case *parser2.Keyword:
		getExpressionsKeyword(expressions, element)

	case *parser2.Lambda:
		getExpressionsLambda(expressions, element)

	case *parser2.List:
		getExpressionsList(expressions, element)

	case *parser2.ListComp:
		getExpressionsListComp(expressions, element)

	case *parser2.Match:
		getExpressionsMatch(expressions, element)

	case *parser2.MatchAs:
		getExpressionsMatchAs(expressions, element)

	case *parser2.MatchCase:
		getExpressionsMatchCase(expressions, element)

	case *parser2.MatchClass:
		getExpressionsMatchClass(expressions, element)

	case *parser2.MatchMapping:
		getExpressionsMatchMapping(expressions, element)

	case *parser2.MatchOr:
		getExpressionsMatchOr(expressions, element)

	case *parser2.MatchSequence:
		getExpressionsMatchSequence(expressions, element)

	case *parser2.MatchValue:
		getExpressionsMatchValue(expressions, element)

	case *parser2.NamedExpr:
		getExpressionsNamedExpr(expressions, element)

	case *parser2.ParamSpec:
		getExpressionsParamSpec(expressions, element)

	case *parser2.Raise:
		getExpressionsRaise(expressions, element)

	case *parser2.Return:
		getExpressionsReturn(expressions, element)

	case *parser2.Set:
		getExpressionsSet(expressions, element)

	case *parser2.SetComp:
		getExpressionsSetComp(expressions, element)

	case *parser2.Slice:
		getExpressionsSlice(expressions, element)

	case *parser2.Starred:
		getExpressionsStarred(expressions, element)

	case *parser2.Subscript:
		getExpressionsSubscript(expressions, element)

	case *parser2.TemplateStr:
		getExpressionsTemplateStr(expressions, element)

	case *parser2.Try:
		getExpressionsTry(expressions, element)

	case *parser2.Tuple:
		getExpressionsTuple(expressions, element)

	case *parser2.TypeAlias:
		getExpressionsTypeAlias(expressions, element)

	case *parser2.TypeVar:
		getExpressionsTypeVar(expressions, element)

	case *parser2.TypeVarTuple:
		getExpressionsTypeVarTuple(expressions, element)

	case *parser2.UnaryOp:
		getExpressionsUnaryOp(expressions, element)

	case *parser2.While:
		getExpressionsWhile(expressions, element)

	case *parser2.With:
		getExpressionsWith(expressions, element)

	case *parser2.WithItem:
		getExpressionsWithItem(expressions, element)

	case *parser2.Yield:
		getExpressionsYield(expressions, element)

	case *parser2.YieldFrom:
		getExpressionsYieldFrom(expressions, element)

	}

}

// Helpers to get certain element attributes by reflection.

func getExprValue(element any) parser2.Expr {
	val := reflect.ValueOf(element)
	if val.Kind() == reflect.Pointer {
		val = val.Elem()
	}
	return val.FieldByName("Value").Interface().(parser2.Expr)
}

func getConstantValue(element *parser2.Constant) string {
	val := reflect.ValueOf(element)
	if val.Kind() == reflect.Pointer {
		val = val.Elem()
	}
	return val.FieldByName("Value").Interface().(string)
}

func getElts(element any) []parser2.Expr {
	// For collections (tuples, lists etc)
	val := reflect.ValueOf(element)
	if val.Kind() == reflect.Pointer {
		val = val.Elem()
	}
	return val.FieldByName("Elts").Interface().([]parser2.Expr)
}

func getGens(element any) []*parser2.Comprehension {
	// For comprehensions
	val := reflect.ValueOf(element)
	if val.Kind() == reflect.Pointer {
		val = val.Elem()
	}
	return val.FieldByName("Gens").Interface().([]*parser2.Comprehension)
}

func getP(element any) *parser2.Pos {
	val := reflect.ValueOf(element)
	if val.Kind() == reflect.Pointer {
		val = val.Elem()
	}
	return val.FieldByName("P").Addr().Interface().(*parser2.Pos)
}

func getElementPValues(element any) (int, int) {

	// Extract the content of the P field using reflection.

	// Temp structures already have the position calculated.
	temp, isTemp := element.(*tempStruct)
	if isTemp {
		return temp.startLine, temp.startCol
	}

	attr, isAttr := element.(*parser2.Attribute)
	if isAttr {
		element = attr.Value
	} else {
		sub, isSub := element.(*parser2.Subscript)
		if isSub {
			element = sub.Value
		}
	}

	// Extract line and column from the P struct in implementations of parser2.Stmt.
	val := reflect.ValueOf(element).Elem()

	p := val.FieldByName("P")
	line := int(p.FieldByName("Line").Int())
	col := int(p.FieldByName("Col").Int())
	return line - 1, col
}

func (self *Converter) parseError(element any) {
	errorLine, errorCol := getElementPValues(element)
	log.Panicf("Error parsing element of Type %T, file: %s, line: %d, col: %d\n", element, self.filename, errorLine, errorCol)
}

// Translation from binary operators to their unparsed string.
var binOpStrings = map[string]string{
	"Add": "+", "Sub": "-", "Mult": "*", "Div": "/", "Mod": "%", "Pow": "**", "MatMult": "@",
	"LShift": "<<", "RShift": ">>", "BitOr": "|", "BitXor": "^", "BitAnd": "&", "FloorDiv": "//"}

// Translation from comparison operators to their unparsed string.
var compareStrings = map[string]string{
	"Eq": " == ", "NotEq": " != ", "Lt": " < ", "LtE": " <= ", "Gt": " > ", "GtE": " >= ",
	"Is": " is ", "IsNot": " is not ", "In": " in ", "NotIn": " not in "}

// Translation from unary operators to their unparsed string.
var unaryOpStrings = map[string]string{
	"USub": "-", "UAdd": "+", "Not": "not ", "Invert": "~"}

// Lookup table to determine if a character can be part of a numeric literal.
var isNumericChar = [256]bool{
	'0': true, '1': true, '2': true, '3': true, '4': true, '5': true, '6': true, '7': true, '8': true, '9': true,
	'a': true, 'b': true, 'c': true, 'd': true, 'e': true, 'f': true, 'j': true, 'o': true, 'x': true,
	'A': true, 'B': true, 'C': true, 'D': true, 'E': true, 'F': true, 'J': true, 'O': true, 'X': true,
	'.': true, '_': true,
}
