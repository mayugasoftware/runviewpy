// Unit test for parser2 processing utils

package converter

import (
	"path/filepath"
	tu "runview/testutils"
	"strings"
	"testing"

	"github.com/tamnd/gopapy/v2/parser2"
)

var elements []parser2.Expr

func TestStrings(t *testing.T) {

	for _, isJoined := range [2]bool{false, true} {
		// Verify behavior for both regular and joined strings (f-strings), which should behave similarly
		// even if they don't contain formatted values.

		for _, isBytes := range [2]bool{false, true} {
			if isBytes && isJoined {
				continue
			}

			for _, isRaw := range [2]bool{false, true} {

				var fPrefix = ""
				var offset = 0
				if isJoined {
					if isRaw {
						fPrefix = "fr"
					} else {
						fPrefix = "f"
					}
					offset = len(fPrefix)
				} else if isRaw {
					fPrefix = "r"
					offset = 1
				}
				if isBytes {
					fPrefix += "b"
					offset += 1
				}

				testStrings := []string{
					"'This is a string'",
					"'''triple quotes'''",

					// Escaped characters
					"'\\ttabs\\n'",
					"'The great esc\\n\\r\\r\\nape\\t'",
					"'the great \\'escape\\''",
					"\"(f\\\"\\\"\\\"\\*)\"",

					// Quote characters in the string
					"'\"double\" in single'",
					"\"\"\"\"double\" in triple double\"\"\"",
					"'''triple double in triple single: \"\"\"'''",
					"'\\001?\\033\\\\[((?:\\\\d|;)*)([a-zA-Z])\\002?'",

					// Empty strings
					"\"\"",
					"''",
					"''''''",
				}

				codeStrings := []string{}
				for i := range testStrings {
					// Add some offset so that we don't start at 0 for more robust testing.
					codeStrings = append(codeStrings, sf("'prefix' + %s", fPrefix)+testStrings[i])
				}

				code = tu.GenerateCode(codeStrings)
				elements := getElements(t, code)

				// Verify that strings are converted back to their original form and have the right coordinates.
				for i := range elements {
					testElement := elements[i].(*parser2.BinOp).Right // BinOp because we added a prefix

					_, startCol, _, endCol := cc.getPosition(testElement)
					tu.AssertEqual(t, startCol, 11)
					tu.AssertEqual(t, endCol, 11+len(testStrings[i])+offset)
					allQuotes := true
					for _, r := range testStrings[i] {
						if r != '"' && r != '\'' {
							allQuotes = false
							break
						}
					}
					if !allQuotes {
						tu.AssertEqual(t, unparse(testElement), fPrefix+testStrings[i])
					} else {
						// Formatted empty strings are converted to regular empty strings.
						if !isRaw {
							if !isBytes {
								tu.AssertEqual(t, unparse(testElement), strings.TrimLeft(testStrings[i], "fr"))
							} else {
								tu.AssertEqual(t, unparse(testElement), "b"+strings.TrimLeft(testStrings[i], "fr"))
							}
						}
					}
				}

			} // is raw

		} // isBytes

	} // Regular / joined
}

func TestConcatenatedStrings(t *testing.T) {

	for _, isBytes := range [2]bool{false, true} {

		for _, isRaw := range [2]bool{false, true} {

			var rawPrefix = ""
			if isRaw {
				rawPrefix = "r"
			}

			testStrings := []([]string){
				[]string{"'abc'", "'''def'''", "\"ghi\""},
				[]string{"\"\"\"{x}'y'{z}\"\"\"", "'a\"{b}\"c'"},
				[]string{"\"'''\"", "'\"\"'"},
			}

			codeStrings := []string{}
			expStrings := []string{}
			expPositions := []int{}
			for _, testString := range testStrings {
				// Add some offset so that we don't start at 0 for more robust testing.
				codeString := "b'prefi' + "
				expString := ""
				expPosition := 0
				if isBytes {
					for _, s := range testString {
						codeString += sf("%sb%s", rawPrefix, s)
						expString += sf("%s ", codeString)
						expPosition += len(s) + 1 + len(rawPrefix)
					}
					codeStrings = append(codeStrings, codeString)
					expStrings = append(expStrings, expString)
					expPositions = append(expPositions, expPosition)
				} else {
					index := len(codeStrings)
					for i, s := range testString {
						// First and last strings are a combination of regular and f-strings.
						if i == 0 {
							for range 2 {
								// Regular string
								codeStrings = append(codeStrings, sf("'prefix' + %s%s", rawPrefix, s))
								expStrings = append(expStrings, sf("%s ", codeStrings[index]))
								expPositions = append(expPositions, len(s)+len(rawPrefix))
								// f-string
								codeStrings = append(codeStrings, sf("'prefix' + f%s%s", rawPrefix, s))
								expStrings = append(expStrings, sf("%s ", codeStrings[index+1]))
								expPositions = append(expPositions, len(s)+1+len(rawPrefix))
							}
						} else if i == len(testString)-1 {
							for j := range 2 {
								// Regular string
								str := sf("%s%s", rawPrefix, s)
								codeStrings[index+j] += str
								expStrings[index+j] += sf("%s ", str)
								expPositions[index+j] += len(s) + len(rawPrefix)
								// f-string
								str = sf("f%s%s", rawPrefix, s)
								codeStrings[index+2+j] += str
								expStrings[index+2+j] += sf("%s ", str)
								expPositions[index+2+j] += len(s) + 1 + len(rawPrefix)
							}
						} else {
							for j := range 4 {
								str := sf("%s%s", rawPrefix, s)
								codeStrings[index+j] += str
								expStrings[index+j] += sf("%s ", str)
								expPositions[index+j] += len(s) + len(rawPrefix)
							}
						}
					}
				} // bytes or regular+f-strings
			} // test strings

			code = tu.GenerateCode(codeStrings)
			elements := getElements(t, code)

			// Verify that strings are converted back to their original form and have the right coordinates.
			for i := range elements {
				testElement := elements[i].(*parser2.BinOp).Right // BinOp because we added a prefix
				cc.convertBlock(testElement, &convertBlockArgs{parentObj: elements[i], parentAttr: "Right"})
				_, startCol, _, endCol := cc.getPosition(testElement)
				tu.AssertEqual(t, startCol, 11)
				tu.AssertEqual(t, endCol, 11+expPositions[i])
			}
		} // isRaw

	} // isBytes

}

func TestNonAscii(t *testing.T) {
	code = tu.GenerateCode([]string{
		"'··· non-äscii ···'",
		"path = '''š'''",
		"expected_path = b'%C5%A1'",
	})
	elements = getElements(t, code)
	_, startCol, _, endCol := cc.getPosition(elements[0])
	tu.AssertEqual(t, startCol, 0)
	tu.AssertEqual(t, endCol, 26)
	tu.AssertEqual(t, unparse(elements[0]), "'··· non-äscii ···'")
	_, startCol, _, endCol = cc.getPosition(elements[1])
	tu.AssertEqual(t, startCol, 7)
	tu.AssertEqual(t, endCol, 15)
	tu.AssertEqual(t, unparse(elements[1]), "'''š'''")
	_, startCol, _, endCol = cc.getPosition(elements[2])
	tu.AssertEqual(t, startCol, 16)
	tu.AssertEqual(t, endCol, 25)
	tu.AssertEqual(t, unparse(elements[2]), "b'%C5%A1'")

}

func TestNumbers(t *testing.T) {
	// Positions should encompass the whole string,
	// but unparsing returns the reduced decimal or float representation.

	// Integers
	code = tu.GenerateCode([]string{
		"1_000_199", "0xaf", "0O76", "0b11001",
		"680564733841876926926749214863536422912", // > 64 bits
		"0xffdffaffbcbcbddbdbda557933addd3322"})   // > 64 bits
	elements = getElements(t, code)

	expectedEnd := []int{9, 4, 4, 7, 39, 36}
	expectedUnparsed := []string{"1_000_199", "0xaf", "0O76", "0b11001",
		"680564733841876926926749214863536422912",
		"0xffdffaffbcbcbddbdbda557933addd3322",
	}
	for i := range elements {
		tu.AssertEqual(t, elements[i].(*parser2.Constant).Kind, "int")
		_, startCol, _, endCol := cc.getPosition(elements[i])
		tu.AssertEqual(t, startCol, 0)
		tu.AssertEqual(t, endCol, expectedEnd[i])
		tu.AssertEqual(t, unparse(elements[i]), expectedUnparsed[i])
	}

	// Floats
	code = tu.GenerateCode([]string{
		"0.12300", "1e+3 ", "1e-6", "0.000001", "4.3E-06 ", "-1.555366", "1.1 + 2.2j", "-99j"})
	elements = getElements(t, code)

	expectedEnd = []int{7, 4, 4, 8, 7, 9, 10, 4}
	expectedUnparsed = []string{"0.12300", "1e+3", "1e-6", "0.000001", "4.3E-06", "-1.555366", "1.1 + 2.2j", "-99j"}
	for i := range elements {
		_, startCol, _, endCol := cc.getPosition(elements[i])
		tu.AssertEqual(t, startCol, 0)
		tu.AssertEqual(t, endCol, expectedEnd[i])
		tu.AssertEqual(t, unparse(elements[i]), expectedUnparsed[i])
	}
}

func TestConstants(t *testing.T) {
	// Constant values other than strings and numbers.
	code = tu.GenerateCode([]string{
		"...", "arr[..., 1]", "boo + True", "do(False)", "none_var is None"})
	elements = getElements(t, code)

	_, startCol, _, endCol := cc.getPosition(elements[0])
	tu.AssertEqual(t, startCol, 0)
	tu.AssertEqual(t, endCol, 3)
	tu.AssertEqual(t, unparse(elements[0]), "...")

	ellipsis := elements[1].(*parser2.Subscript).Slice.(*parser2.Tuple).Elts[0]
	_, startCol, _, endCol = cc.getPosition(ellipsis)
	tu.AssertEqual(t, startCol, 4)
	tu.AssertEqual(t, endCol, 7)
	tu.AssertEqual(t, unparse(ellipsis), "...")

	tr := elements[2].(*parser2.BinOp).Right
	_, startCol, _, endCol = cc.getPosition(tr)
	tu.AssertEqual(t, startCol, 6)
	tu.AssertEqual(t, endCol, 10)
	tu.AssertEqual(t, unparse(tr), "True")

	fa := elements[3].(*parser2.Call).Args[0].(*parser2.Constant)
	fa.P.InSingleFuncArg = true
	_, startCol, _, endCol = cc.getPosition(fa)
	tu.AssertEqual(t, startCol, 3)
	tu.AssertEqual(t, endCol, 8)
	tu.AssertEqual(t, unparse(fa), "False")

	nn := elements[4].(*parser2.Compare).Comparators[0]
	_, startCol, _, endCol = cc.getPosition(nn)
	tu.AssertEqual(t, startCol, 12)
	tu.AssertEqual(t, endCol, 16)
	tu.AssertEqual(t, unparse(nn), "None")
}

func TestSlices(t *testing.T) {
	code = tu.GenerateCode([]string{
		"arr[lower:upper:step]",
		"arr[lower:upper:]",
		"arr[lower:upper]",
		"arr[lower:]",
		"arr[:upper:step]",
		"arr[:upper:]",
		"arr[:upper]",
		"arr[::step]",
		"arr[::]",
		"arr[:]",
	})
	elements = getElements(t, code)
	var positions [10][4]int
	var unparsed [10]string
	for i := range 10 {
		sub, _ := elements[i].(*parser2.Subscript)
		slice := sub.Slice
		positions[i] = cc.getPosition4int(slice)
		unparsed[i] = unparse(slice)
	}

	tu.AssertEqual(t, positions[0], [4]int{0, 4, 0, 20})
	tu.AssertEqual(t, unparsed[0], "lower:upper:step")
	tu.AssertEqual(t, positions[1], [4]int{1, 4, 1, 16})
	tu.AssertEqual(t, unparsed[1], "lower:upper")
	tu.AssertEqual(t, positions[2], [4]int{2, 4, 2, 15})
	tu.AssertEqual(t, unparsed[2], "lower:upper")
	tu.AssertEqual(t, positions[3], [4]int{3, 4, 3, 10})
	tu.AssertEqual(t, unparsed[3], "lower:")
	tu.AssertEqual(t, positions[4], [4]int{4, 4, 4, 15})
	tu.AssertEqual(t, unparsed[4], ":upper:step")
	tu.AssertEqual(t, positions[5], [4]int{5, 4, 5, 11})
	tu.AssertEqual(t, unparsed[5], ":upper")
	tu.AssertEqual(t, positions[6], [4]int{6, 4, 6, 10})
	tu.AssertEqual(t, unparsed[6], ":upper")
	tu.AssertEqual(t, positions[7], [4]int{7, 4, 7, 10})
	tu.AssertEqual(t, unparsed[7], "::step")
	tu.AssertEqual(t, positions[8], [4]int{8, 4, 8, 6})
	tu.AssertEqual(t, unparsed[8], ":")
	tu.AssertEqual(t, positions[9], [4]int{9, 4, 9, 5})
	tu.AssertEqual(t, unparsed[9], ":")
}

func TestListTupleSetDict(t *testing.T) {
	code = tu.GenerateCode([]string{
		"[]", "({})", "((x,))", "{x, {y, z}}", "((([v1, v2])))", "()"})
	elements = getElements(t, code)

	expectedEnd := []int{2, 4, 6, 11, 14, 2}
	expectedUnparsed := []string{"[]", "{}", "(x, )", "{x, {y, z}}", "[v1, v2]", "()"}
	for i := range elements {
		_, startCol, _, endCol := cc.getPosition(elements[i])
		tu.AssertEqual(t, startCol, 0)
		tu.AssertEqual(t, endCol, expectedEnd[i])
		tu.AssertEqual(t, unparse(elements[i]), expectedUnparsed[i])
	}
}

func TestGetExpressions(t *testing.T) {
	// Recursively get all child expressions from an expression.
	code = tu.GenerateCode([]string{"func_1(func2([a.b + c.d])[arg_dict['ready', 1]]) + offset"})
	elements = getElements(t, code)
	expressions := []parser2.Expr{}

	// Expected:
	// func_1(func2([a.b + c.d])[arg_dict['ready', 1]]) + offset,
	// func_1(func2([a.b + c.d])[arg_dict['ready', 1]]), func1,
	// func2([a.b + c.d])[arg_dict['ready', 1]], func2([a.b + c.d]), func2,
	// [a.b + c.d], a.b + c.d, a.b, a, c.d., c,
	// arg_dict['ready', 1], arg_dict, ('ready', 1), 'ready', 1,
	// offset
	getExpressions(&expressions, elements[0])
	tu.AssertEqual(t, len(expressions), 18)
	// Verify that the constants are found.
	ready := expressions[15].(*parser2.Constant)
	tu.AssertEqual(t, ready.Kind, "str")
	tu.AssertEqual(t, ready.Value.(string), "ready")
	one := expressions[16].(*parser2.Constant)
	tu.AssertEqual(t, one.Kind, "int")
}

// Helpers to get parser2 objects from code strings

func getElements(t *testing.T, code string) []parser2.Expr {
	tempDir := tu.TestSetup(t)
	cc = NewConverter("root", "file.py", tempDir, "const", true, false)
	cc.Convert(filepath.Join(tempDir, "file.py"), code)
	stmts, _ := parser2.ParseString(cc.filename, code)
	exprs := stmts.Body
	elements := []parser2.Expr{}
	for _, expr := range exprs {
		cc.processStrings(expr)
		elements = append(elements, getExprValue(expr))
	}
	return elements
}
