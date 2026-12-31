package converter

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/tamnd/gopapy/v2/parser2"
)

type pos struct {
	line, col int
}

type Converter struct {

	// Root directory of the project.
	projectRoot string

	// Source file to be converted.
	filename string

	// Directory to hold all the converted files.
	coverageDir string

	// Unique run ID to append to files and directories to make sure they are unique.
	id string

	// Include all events or just "get" and "call" events.
	detailed bool

	verbose bool

	// Structures used in code conversion.
	outputBuffer []string
	globalBuffer []string
	codeLines    []string
	hashChars    map[pos]struct{}
	indent       string
	globalIndent string
	inClassScope bool

	// Name of python file for recording events in real time.
	recorder string

	// Some code elements are converted to temp variables. This ensures those have unique names.
	tempVarCounter uint

	// Save temp var names for testing.
	tempVars []string

	// When this is set, output generated code to top (module) level,
	// to get around class scoping restrictions and make the code available everywhere.
	writeToGlobal bool
}

func NewConverter(projectRoot string, filename string, coverageDir string, id string, detailed, verbose bool) *Converter {
	return &Converter{
		projectRoot: projectRoot,
		filename:    filename,
		coverageDir: coverageDir,
		id:          id,
		recorder:    fmt.Sprintf("recorder_%v", id),
		hashChars:   make(map[pos]struct{}),
		detailed:    detailed,
		verbose:     verbose,
	}
}

func (self *Converter) Convert(output_file string, code string) string {

	var codeStr string
	if code == "" {
		// Read input file.

		if self.verbose {
			fmt.Printf("Converting source file: %v\n", self.filename)
		}

		// Read code as a single block for parsing.
		bytesIn, err := os.ReadFile(filepath.Join(self.projectRoot, self.filename))
		if err != nil {
			fmt.Printf("Error reading file: %v\n", self.filename)
			fmt.Println(err)
			os.Exit(1)
		}
		codeStr = string(bytesIn)
	} else {
		codeStr = code
	}

	// Break the code into lines for use in unparsing.
	self.codeLines = strings.Split(codeStr, "\n")

	// Keep the Shebang for execution in Unix-based systems.
	shebangStr := ""
	if len(self.codeLines) > 0 && len(self.codeLines[0]) >= 2 && self.codeLines[0][:2] == "#!" {
		shebangStr = self.codeLines[0] + "\n"
	}

	// Start the converted file with an import of the recorder code.
	self.outputBuffer = append(self.outputBuffer, sf("import sys\nsys.path.insert(0, '%s')\n",
		get_safe_path_str(self.coverageDir)))
	self.outputBuffer = append(self.outputBuffer, sf("import %s\n", self.recorder))

	// import builtins so we can use some builtins in real time (in case anything gets shadowed).
	self.outputBuffer = append(self.outputBuffer, sf("import builtins as builtins_%s\n", self.id))

	// Initiate the scope ID for function calls with the root scope.
	self.addScope()

	// This is where any code generated at the module level will be inserted.
	globalInsertionPoint := len(self.outputBuffer)

	// Parse the code read from the file.
	stmts, err := parser2.ParseString(self.filename, codeStr)
	if err != nil {
		log.Fatalf("Parse error: %v\n", err)
	}

	// If the first element in the body is a string literal, keep it first so it can become __doc__.
	docStr := ""
	if len(stmts.Body) > 0 {
		exprStmt, isExprStmt := stmts.Body[0].(*parser2.ExprStmt)
		if isExprStmt {
			docStrStruct, hasDocStr := exprStmt.Value.(*parser2.Constant)
			if hasDocStr && docStrStruct.Kind == "str" {
				self.scanQuoteString(docStrStruct)
				docStr = unparse(docStrStruct) + "\n"
			}
		}
	}

	// Start the recursive process to convert all the code.
	self.convertBlockSlice(stmts.Body)

	// Add converted code placed in the global (module) level.
	self.outputBuffer = append(self.outputBuffer[:globalInsertionPoint], append(self.globalBuffer, self.outputBuffer[globalInsertionPoint:]...)...)

	// Add shebang and/or docstring at beginning.
	self.outputBuffer = append([]string{shebangStr, docStr}, self.outputBuffer...)

	// Splice the converted code buffer into a single string.
	outputStr := strings.Join(self.outputBuffer, "")

	// fmt.Print(outputStr)

	// Write buffer to output file.
	err = os.WriteFile(output_file, []byte(outputStr), 0644)
	if err != nil {
		panic(err)
	}

	// Return the string written to the converted file for testing.
	return outputStr
}

// Internal function to recursively convert data blocks.
// obj and attr refer to the parent object and attribute name being converted, in case we are creating a new object.

type convertBlockArgs struct {
	parentObj      any
	parentAttr     string
	parentIndexPtr *int
	inAssignTarget bool
}

func (self *Converter) convertBlockSlice(elementSlice []parser2.Stmt) {
	for _, element := range elementSlice {

		self.processStrings(element)
		self.convertBlock(element, &convertBlockArgs{})
	}
}

func (self *Converter) processStrings(element parser2.Stmt) {
	expressions := []parser2.Expr{}

	getExpressions(&expressions, element)
	for _, expr := range expressions {

		strVal, isStr := expr.(*parser2.Constant)
		if isStr && strVal.Kind == "str" {

			// Populate quote strings and preamble (r, b) for all strings.
			if !strVal.InJoinedStr {
				self.scanQuoteString(strVal)
			}

			// Scan all the strings for '#' characters so they don't get mistaken for comments.
			self.findHashCharsInString(strVal)
		}

		joinedVal, isJoined := expr.(*parser2.JoinedStr)
		if isJoined {
			self.scanQuoteJoinedStr(joinedVal)
		}
	}
}

func (self *Converter) convertBlock(element any, args *convertBlockArgs) {

	switch element := element.(type) {

	case *parser2.ExprStmt:
		// A general container for expressions.

		// Process the inner expression.
		self.convertBlock(element.Value, &convertBlockArgs{parentObj: element, parentAttr: "Value"})
		self.addCode(unparse(element))

	case *tempStruct:
		// tempStruct is a temp variable replacing other code structures.
		// Any necessary events have already been recorded, so do nothing.

	case *parser2.AnnAssign:
		self.convertElementAnnAssign(element)

	case *parser2.Arg:
		self.convertElementArg(element)

	case *parser2.Arguments:
		self.convertElementArguments(element)

	case *parser2.Assert:
		self.convertElementAssert(element)

	case *parser2.Assign:
		self.convertElementAssign(element, args)

	case *parser2.AsyncFor:
		self.convertElementAsyncFor(element)

	case *parser2.AsyncFunctionDef:
		self.convertElementAsyncFunctionDef(element)

	case *parser2.AsyncWith:
		self.convertElementAsyncWith(element)

	case *parser2.Attribute:
		self.convertElementAttribute(element, args)

	case *parser2.AugAssign:
		self.convertElementAugAssign(element)

	case *parser2.Await:
		self.convertElementAwait(element, args)

	case *parser2.BinOp:
		self.convertElementBinOp(element, args)

	case *parser2.BoolOp:
		self.convertElementBoolOp(element, args)

	case *parser2.Break:
		self.convertElementBreak(element)

	case *parser2.Call:
		self.convertElementCall(element, args)

	case *parser2.ClassDef:
		self.convertElementClassDef(element)

	case *parser2.Compare:
		self.convertElementCompare(element, args)

	case *parser2.Comprehension:
		self.convertElementComprehension(element)

	case *parser2.Continue:
		self.convertElementContinue(element)

	case *parser2.Constant:
		self.convertElementConstant(element)

	case *parser2.Delete:
		self.convertElementDelete(element)

	case *parser2.Dict:
		self.convertElementDict(element)

	case *parser2.DictComp:
		self.convertElementDictComp(element, args)

	case *parser2.For:
		self.convertElementFor(element)

	case *parser2.FormattedValue:
		self.convertElementFormattedValue(element, args)

	case *parser2.FunctionDef:
		self.convertElementFunctionDef(element)

	case *parser2.GeneratorExp:
		self.convertElementGeneratorExp(element, args)

	case *parser2.Global:
		self.convertElementGlobal(element)

	case *parser2.Import:
		self.convertElementImport(element)

	case *parser2.ImportFrom:
		self.convertElementImportFrom(element)

	case *parser2.If:
		self.convertElementIf(element)

	case *parser2.IfExp:
		self.convertElementIfExp(element, args)

	case *parser2.JoinedStr:
		self.convertElementJoinedStr(element)

	case *parser2.Lambda:
		self.convertElementLambda(element, args)

	case *parser2.List:
		self.convertElementList(element, args)

	case *parser2.ListComp:
		self.convertElementListComp(element, args)

	case *parser2.Match:
		self.convertElementMatch(element)

	case *parser2.MatchAs:
		self.convertElementMatchAs(element)

	case *parser2.MatchClass:
		self.convertElementMatchClass(element)

	case *parser2.MatchMapping:
		self.convertElementMatchCMapping(element)

	case *parser2.MatchOr:
		self.convertElementMatchOr(element)

	case *parser2.MatchSequence:
		self.convertElementMatchSequence(element)

	case *parser2.MatchSingleton:
		self.convertElementMatchSingleton(element)

	case *parser2.MatchStar:
		self.convertElementMatchStar(element)

	case *parser2.MatchValue:
		self.convertElementMatchValue(element)

	case *parser2.Name:
		self.convertElementName(element, args)

	case *parser2.NamedExpr:
		self.convertElementNamedExpr(element, args)

	case *parser2.Nonlocal:
		self.convertElementNonlocal(element)

	case *parser2.ParamSpec:
		self.convertElementParamSpec(element)

	case *parser2.Raise:
		self.convertElementRaise(element)

	case *parser2.Pass:
		self.convertElementPass(element)

	case *parser2.Return:
		self.convertElementReturn(element)

	case *parser2.Set:
		self.convertElementSet(element)

	case *parser2.SetComp:
		self.convertElementSetComp(element, args)

	case *parser2.Slice:
		self.convertElementSlice(element)

	case *parser2.Starred:
		self.convertElementStarred(element, args)

	case *parser2.Subscript:
		self.convertElementSubscript(element, args)

	case *parser2.TemplateStr:
		self.convertElementTemplateStr(element, args)

	case *parser2.Try:
		self.convertElementTry(element)

	case *parser2.Tuple:
		self.convertElementTuple(element, args)

	case *parser2.TypeAlias:
		self.convertElementTypeAlias(element)

	case *parser2.TypeVar:
		self.convertElementTypeVar(element)

	case *parser2.TypeVarTuple:
		self.convertElementTypeVarTuple(element)

	case *parser2.UnaryOp:
		self.convertElementUnaryOp(element, args)

	case *parser2.While:
		self.convertElementWhile(element)

	case *parser2.With:
		self.convertElementWith(element)

	case *parser2.WithItem:
		self.convertElementWithItem(element)

	case *parser2.Yield:
		self.convertElementYield(element)

	case *parser2.YieldFrom:
		self.convertElementYieldFrom(element)

	default:
		log.Fatalf("Unrecognized type: %T\n", element)
	}

} // convertBlock

func (self *Converter) assignTempVar(codeStr string, loc [4]int) *tempStruct {
	// Store an expression in a temp variable so it is eveluated only once
	// instead of once in the original code and once for the recording the get event.

	tempVarName := self.getTempVar()
	self.addCode(sf("%s = %s", tempVarName, codeStr))

	// Add get operation for the expression result replaced by the temp var.
	self.addGet(tempVarName, loc)

	// The temp var is assigned into a "converted" struct that replaces the original element in the parsed tree.
	tempVar := &tempStruct{name: tempVarName, startLine: loc[0], startCol: loc[1], endLine: loc[2], endCol: loc[3]}
	return tempVar
}

func (self *Converter) assignTempVarNoGet(codeStr string, loc [4]int) *tempStruct {
	// Store an expression in a temp variable so it is eveluated only once
	// instead of once in the original code and once for the recording the get event.

	tempVarName := self.getTempVar()
	self.addCode(sf("%s = %s", tempVarName, codeStr))

	// The temp var is assigned into a "converted" struct that replaces the original element in the parsed tree.
	tempVar := &tempStruct{name: tempVarName, startLine: loc[0], startCol: loc[1], endLine: loc[2], endCol: loc[3]}
	return tempVar
}

func (self *Converter) getTempVar() string {
	// Get a temp variable name, which includes the coverage engine ID and a unique ID.
	tempVarName := sf("temp_%s_%d", self.id, self.tempVarCounter)
	self.tempVarCounter++
	self.tempVars = append(self.tempVars, tempVarName)
	return tempVarName
}

func (self *Converter) getExprFunc(element parser2.Expr, endPosVar string, newScope bool) *tempStruct {
	// Create a wrapper function that returns an expression when its evaluation is uncertain or deferred.
	// Examples:
	// Short-circuiting: BoolOp, chained comparisons, message expression in assert
	// Blocks skipped after a condition is met: try-except, match-case
	// Lazy evaluation: type variable expressions

	// We write this function at the module (global) level, so that it's accessible to
	// caller with their own scope that are defined inside class bodies.
	inGlobalOnEntry := self.writeToGlobal
	self.writeToGlobal = self.inClassScope

	// Collect all the child expressions.
	args := ""
	includedArgs := []string{}
	expressions := []parser2.Expr{}
	getExpressions(&expressions, element)

	// If the expression contains named expressions (walrus operators), the assigned variables
	// need to be set in the calling scope, so only convert the value of the named expression(s).
	foundNamed := false
	for _, expr := range expressions {
		namedExpr, isNamed := expr.(*parser2.NamedExpr)
		if isNamed {
			_, isConverted := namedExpr.Value.(*tempStruct)
			if !isConverted {
				tempFunc := self.getExprFunc(namedExpr.Value, endPosVar, newScope)
				if tempFunc != nil {
					namedExpr.Value = tempFunc
				}
			}
			foundNamed = true
		}
	}
	if foundNamed {
		// Special handling of named expressions.
		return nil
	}

	tempName := self.getTempVar()
	// This struct exists just for converting the element.
	constStruct := parser2.Constant{Value: element}

	// If the function replaces an async comprehension, it needs an "async" prefix.
	isAsync := false
	switch element := element.(type) {
	case *parser2.ListComp, *parser2.GeneratorExp, *parser2.SetComp, *parser2.DictComp:
		gens := getGens(element)
		for _, gen := range gens {
			if gen.IsAsync {
				isAsync = true
				break
			}
		}
	}

	// If there are any "await" expressions in the converted expression, the function needs to be async.
	for _, expr := range expressions {
		_, isAwait := expr.(*parser2.Await)
		if isAwait {
			isAsync = true
			break
		}
	}

	// Add the function to the code.
	var funcHeader string
	if !isAsync {
		funcHeader = sf("def %s(", tempName)
	} else {
		funcHeader = sf("async def %s(", tempName)
	}

	// Find all the name references used in the expression and pass to the function,
	// because it's in a different scope.
	for _, expr := range expressions {
		nameExpr, isName := expr.(*parser2.Name)
		if isName {
			name := nameExpr.Id
			if !slices.Contains(includedArgs, name) {
				args += sf("%s, ", name)
				includedArgs = append(includedArgs, name)
			}
		}
	}
	funcHeader += sf("%s", args)

	// Some elements (e.g., BoolOp, chained comparisons) need to know the position of the last evaluated element.
	// The end position variable is a list with line and column elements.
	if endPosVar != "" {
		args += sf("%s, ", endPosVar)
		funcHeader += sf("end_pos_%s, ", self.id)
	}

	if len(args) > 0 {
		args = args[:len(args)-2] // last comma
	}

	if funcHeader[len(funcHeader)-2:] == ", " {
		funcHeader = funcHeader[:len(funcHeader)-2] // last comma
	}
	funcHeader += "):"

	self.addCode(funcHeader)
	self.increaseIndent()

	// New scope required (e.g., for lambdas, so that they don't corrupt the scope tracker).
	if newScope {
		self.addScope()
	}

	// Process the element in case it has complex components.
	self.convertBlock(element, &convertBlockArgs{parentObj: &constStruct, parentAttr: "Value"})

	// Update end position for expressions that require it for short-circuiting.
	if endPosVar != "" {
		_, _, endLine, endCol := self.getPosition(element)
		self.addCode(sf("end_pos_%s[:] = [%d, %d]", self.id, endLine, endCol))
	}

	unparsed := unparse(constStruct.Value)
	self.addCode("return " + unparsed)

	self.decreaseIndent() // function body

	// Check if the converted expression is an await expression.
	_, isAwait := element.(*parser2.Await)

	// Create a temp struct with the function name.
	startLine, startCol, endLine, endCol := self.getPosition(element)
	tempVar := tempStruct{name: tempName, isFunc: true, funcArg: args, await: isAwait,
		startLine: startLine, startCol: startCol, endLine: endLine, endCol: endCol}

	self.writeToGlobal = inGlobalOnEntry

	return &tempVar
}

func (self *Converter) getTempAttr(element parser2.Expr) *tempStruct {
	// Temporary object and attribute for replacing patterns.

	tempName := self.getTempVar()

	self.addCode(sf("class %s:", tempName))
	self.increaseIndent()

	// Return the attribute element when any attribute is requested.
	self.addCode("def __getattr__(self, _):")
	self.increaseIndent()

	// Process the element, since some patterns can include complex expressions.
	attr := parser2.Attribute{Value: element}
	self.convertBlock(element, &convertBlockArgs{parentObj: &attr, parentAttr: "Value"})

	// Return a reference to the converted element.
	self.addCode("return " + unparse(attr.Value))
	self.decreaseIndent()
	self.decreaseIndent()

	// Instantiate an instance with the same temp name.
	self.addCode(sf("%s = %s()", tempName, tempName))

	// Return a temp struct marked as an attribute replacement.
	startLine, startCol, endLine, endCol := self.getPosition(element)
	tempVar := tempStruct{name: tempName, isAttr: true,
		startLine: startLine, startCol: startCol, endLine: endLine, endCol: endCol}

	return &tempVar
}

func (self *Converter) convertAssignmentTarget(element any) {
	// Convert assignment targets (Assign, For, AsyncFor) to use temp functions when they get resolved.
	switch element := element.(type) {
	case *parser2.List, *parser2.Tuple:
		for _, elt := range getElts(element) {
			self.convertAssignmentTargetElement(elt)
		}
	default:
		self.convertBlock(element, &convertBlockArgs{inAssignTarget: true})
	}
}

func (self *Converter) convertAssignmentTargetElement(element any) {
	switch element := element.(type) {
	case *parser2.Attribute:
		tempVar := self.getExprFunc(element.Value, "", false)
		if tempVar != nil {
			element.Value = tempVar
		}
	case *parser2.Subscript:
		tempVar := self.getExprFunc(element.Value, "", false)
		if tempVar != nil {
			element.Value = tempVar
		}
		constSlice, isConst := element.Slice.(*parser2.Constant)
		if !isConst {
			tempVar = self.getExprFunc(element.Slice, "", false)
			if tempVar != nil {
				element.Slice = tempVar
			}
		} else {
			// Process a constant slice to get the quote character in case it's a string.
			self.convertBlock(constSlice, nil)
		}
	case *parser2.Starred:
		self.convertAssignmentTargetElement(element.Value)
	case *parser2.List, *parser2.Tuple:
		for _, elt := range getElts(element) {
			self.convertAssignmentTargetElement(elt)
		}
	}
}

func (self *Converter) setParentElement(newElement any, parentObj any, parentAttr string, parentIndexPtr *int) {

	parent := reflect.ValueOf(parentObj)
	temp := reflect.ValueOf(newElement)

	if parentIndexPtr == nil {
		parent.Elem().FieldByName(parentAttr).Set(temp)
	} else if parentAttr == "" {
		parent.Index(*parentIndexPtr).Set(temp)
	} else {
		parent.Elem().FieldByName(parentAttr).Index(*parentIndexPtr).Set(temp)
	}
}

type tempStruct struct {
	parser2.Name
	name      string
	isFunc    bool
	funcArg   string
	await     bool
	isAttr    bool
	startLine int
	startCol  int
	endLine   int
	endCol    int
}

// Helpers for adding recorder calls to output buffer.

type eventArgs struct {
	loc           [4]int // start line+col, end line+col
	includeCallId bool
	includeValue  bool
	value         string
}

func (self *Converter) addGet(value string, loc [4]int) string {
	// Record a data read from any reference.
	return self.addEvent("get", &eventArgs{loc: loc, includeValue: true, value: value})
}

func (self *Converter) addSet(loc [4]int) string {
	// Record an assignment.
	// Only has a location and not associated with a value.
	return self.addEvent("set", &eventArgs{loc: loc})
}

func (self *Converter) addCall(loc [4]int) string {
	// Record a function call before the call is executed.
	return self.addEvent("call", &eventArgs{loc: loc, includeCallId: true})
}

func (self *Converter) addFuncPost(value string) string {
	// Record the returned value from a function call after it is done running.
	// No location recorder because it is matched to the call event with a matching call ID.
	return self.addEvent("post", &eventArgs{includeCallId: true, includeValue: true, value: value})
}

func (self *Converter) addEvent(eventType string, args *eventArgs) string {
	eventStr := sf("%s.record_event('%s'", self.recorder, eventType)

	if args.includeCallId {
		// Add Id for function call so we can match the return value to it after it completes running.
		eventStr += sf(", call_id=scope_id_%s", self.id)
	}

	if args.loc != [4]int{0, 0, 0, 0} {
		// Add element's location in the original code after adjusting for unicode character length.

		stringPart := self.codeLines[args.loc[0]][:args.loc[1]]
		startCol := utf8.RuneCountInString(stringPart)
		stringPart = self.codeLines[args.loc[2]][:args.loc[3]]
		endCol := utf8.RuneCountInString(stringPart)

		eventStr += sf(", loc=('%s', %d, %d, %d, %d)", self.filename, args.loc[0], startCol, args.loc[2], endCol)
	}

	if args.includeValue {
		// Add the element itself so that data type and value can be recorded.
		eventStr += sf(", include_value=True, value=%s", args.value)
	}

	eventStr += ")"

	self.addCode(eventStr)

	// Return the recorded string for testing.
	return eventStr
}

func (self *Converter) addCode(code string) {
	if !self.writeToGlobal {
		self.outputBuffer = append(self.outputBuffer, self.indent+code+"\n")
	} else {
		self.globalBuffer = append(self.globalBuffer, self.globalIndent+code+"\n")
	}
}

func (self *Converter) increaseIndent() {
	if !self.writeToGlobal {
		self.indent += "    "
	} else {
		self.globalIndent += "    "
	}
}

func (self *Converter) decreaseIndent() {
	if !self.writeToGlobal {
		self.indent = self.indent[:len(self.indent)-4]
	} else {
		self.globalIndent = self.globalIndent[:len(self.globalIndent)-4]
	}
}

func (self *Converter) addScope() {
	self.addCode(sf("scope_id_%v = %v.get_scope_id()", self.id, self.recorder))
}

func main() {
}
