package converter

import (
	"bytes"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	tu "runview/testutils"
	"strings"
	"testing"
)

var scriptToRun = flag.String("script", "", "single script to run (empty for all)")

// Variable used in multiple test cases.
var cc *Converter
var code string
var out string
var tmp []string

// Indent levels for testing
var ind1 string = "    "
var ind2 string = "        "
var ind3 string = "            "
var ind4 string = "                "
var ind5 string = "                    "
var ind6 string = "                        "

func TestParentheses(t *testing.T) {
	// Check that file coordinates are correctly adjusted when elements are wrapped in parentheses.

	tempDir := tu.TestSetup(t)

	code = tu.GenerateCode([]string{"( # comment 1", "((var)", "+", ") # comment 2 (with parens)", "+", ")"})
	cc = NewConverter("root", "file.py", tempDir, "-parentheses-test-", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tu.AssertStringsIn(t, out, []string{recordGet("var", 0, 0, 3, 9, "")})

	code = tu.GenerateCode([]string{"((x) & ( await y))"})
	cc = NewConverter("root", "file.py", tempDir, "-parentheses-test-", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 2)
	// The unparsing should discard the parentheses around the variables and the binary op,
	// but the coordinates in the file should take them into account.
	tu.AssertStringsIn(t, out, []string{
		recordGet("x", 0, 1, 0, 4, ""), recordGet("y", 0, 15, 0, 16, ""),
		recordEvent("await", 0, 7, 0, 17, ""),
		recordTempVar(0, "await y", 0, 7, 0, 17, ""),
		recordTempVar(1, sf("x & %s", tmp[0]), 0, 0, 0, 18, ""), tmp[1],
	})

	code = tu.GenerateCode([]string{"(index,)"})
	cc = NewConverter("root", "file.py", tempDir, "-parentheses-test-", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	// The parentheses do not wrap the variable but define a tuple.
	tu.AssertStringsIn(t, out, []string{recordGet("index", 0, 1, 0, 6, "")})
}

func TestShebang(t *testing.T) {
	// Check that first line is preserved if it has a #! execution directive (Shebang).
	tempDir := tu.TestSetup(t)
	code = tu.GenerateCode([]string{
		"#!/usr/bin/python",
		"'''this is",
		"a docstring'''",
		"print('some more code')",
		"pass"})
	cc = NewConverter("root", "file.py", tempDir, "shebang", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	// Shebang line comes before the docstring.
	tu.AssertEqual(t, strings.HasPrefix(out, "#!/usr/bin/python\n'''this is\na docstring'''"), true)
}

func TestSoftKeywords(t *testing.T) {
	// Some keywords in Python can be shadowed by local variables.
	// This required some fixes to the gopapy parser.

	tempDir := tu.TestSetup(t)

	for _, word := range []string{"match", "type", "case", "_"} {
		off := len(word)

		code = tu.GenerateCode([]string{
			"x = " + word,
			word + " = x",
			word + "[-1] = val",
			sf("m = %s()", word),
			sf("run(%s=val)", word),
		})
		cc = NewConverter("root", "file.py", tempDir, "soft_keywords", true, false)
		out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
		tmp = cc.tempVars
		tu.AssertEqual(t, len(tmp), 2)
		tu.AssertStringsIn(t, out, []string{
			recordGet(word, 0, 4, 0, 4+off, ""), recordSet(0, 0, 0, 1, ""),
			recordGet("x", 1, 3+off, 1, 4+off, ""), recordSet(1, 0, 1, off, ""),
			recordGet("val", 2, 7+off, 2, 10+off, ""),
			recordGet(word, 2, 0, 2, off, ""), recordSet(2, 0, 2, 4+off, ""),
			recordGet(word, 3, 4, 3, 4+off, ""), recordFunc(0, word, "", 3, 4, 3, 6+off, ""),
			recordSet(3, 0, 3, 1, ""),
			recordGet("run", 4, 0, 4, 3, ""), recordGet("val", 4, 5+off, 4, 8+off, ""),
			recordFunc(1, "run", word+"=val", 4, 0, 4, 9+off, ""),
		})
	}
}

func TestName(t *testing.T) {
	// Simple variable references

	tempDir := tu.TestSetup(t)
	code = tu.GenerateCode([]string{
		"\"docstring\"",
		"abracadabra",
		"中nøn_àsçii", // non-ASCII
	})
	cc = NewConverter("root", "file.py", tempDir, "123name321", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tu.AssertStringsIn(t, out, []string{
		"\"docstring\"\n",
		recordGet("abracadabra", 1, 0, 1, 11, ""), "abracadabra\n",
		recordGet("中nøn_àsçii", 2, 0, 2, 10, ""), "中nøn_àsçii\n",
	})
}

func TestConstant(t *testing.T) {
	// Simple variable references

	tempDir := tu.TestSetup(t)

	code = tu.GenerateCode([]string{"9844.3", "25", "54j", "'Stringy!'", "rb\"This is bytes\"", "True", "False", "None", "..."})
	cc = NewConverter("root", "file.py", tempDir, "const", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tu.AssertStringsIn(t, out, []string{
		"9844.3\n", "25\n", "54j\n", "'Stringy!'\n", "rb\"This is bytes\"\n", "True\n", "False\n", "None\n", "...\n",
	})

	// Joined strings
	code = tu.GenerateCode([]string{
		"'abc''def'",
		"(\"dou'ble\"   's\\'in\"gle' \n \t\"\"\"tr\"iple_do'''uble\"\"\" '''trip''le_si\"ngle''')",
	})
	cc = NewConverter("root", "file.py", tempDir, "const", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tu.AssertStringsIn(t, out, []string{
		"'abc' 'def'\n",
		"\"dou'ble\" 's\\'in\"gle' \"\"\"tr\"iple_do'''uble\"\"\" '''trip''le_si\"ngle'''\n",
	})

}

func TestNonAsciiDocString(t *testing.T) {
	tempDir := tu.TestSetup(t)

	code = tu.GenerateCode([]string{"'''Thís funçtion ··· handles non-äsciï characters···'''"})
	cc = NewConverter("root", "file.py", tempDir, "const", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	// Just checking that standalone strings are allowed to have non-ASCII characters.
	tu.AssertStringsIn(t, out, []string{code})
}

func TestJoinedStr(t *testing.T) {
	tempDir := tu.TestSetup(t)

	code = tu.GenerateCode([]string{
		// Simple combos without formatting.
		"js = f'{\"123\"}'",
		"f\"{'abc'}def{'ghi'}\"",
		"f'hello {world}'",
		"x = f'''hello {world()}'''",
	})
	cc = NewConverter("root", "file.py", tempDir, "joined", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 1)
	tu.AssertStringsIn(t, out, []string{
		"js = f'{\"123\"}'\n", recordSet(0, 0, 0, 2, ""),
		"f\"{'abc'}def{'ghi'}\"\n",
		recordGet("world", 2, 9, 2, 14, ""),
		"f'hello {world}'\n",
		recordGet("world", 3, 15, 3, 20, ""), recordFunc(0, "world", "", 3, 15, 3, 22, ""),
		sf("x = f'''hello {%s}'''\n", tmp[0]),
		recordSet(3, 0, 3, 1, ""),
	})

	// With a formatted expression.
	code = tu.GenerateCode([]string{
		"result = f'expression: {expr:.{spec}f}, ok?'",
		"f'{x:<8}'",
		"f\"\"\"abc{n:,}def\"\"\"",
	})
	cc = NewConverter("root", "file.py", tempDir, "-joined-", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tu.AssertEqual(t, len(cc.tempVars), 0)
	tu.AssertStringsIn(t, out, []string{
		recordGet("expr", 0, 24, 0, 28, ""),
		recordGet("spec", 0, 31, 0, 35, ""),
		"result = f'expression: {expr:{f'.{spec}f'}}, ok?'\n",
		recordSet(0, 0, 0, 6, ""),
		recordGet("x", 1, 3, 1, 4, ""),
		"f'{x:{f'<8'}}'\n",
		recordGet("n", 2, 8, 2, 9, ""),
		"f\"\"\"abc{n:{f','}}def\"\"\"",
	})

	// Nested formatted values.
	code = tu.GenerateCode([]string{
		"num = 3.14", "s1 = 'is'",
		"print(f'val \\", "   {s1 + f' {f'{num!s:{get_spec()}}'}'}!'  )",
	})
	cc = NewConverter("root", "file.py", tempDir, "-joined-", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 3)
	tu.AssertStringsIn(t, out, []string{
		"num = 3.14", recordSet(0, 0, 0, 3, ""), "s1 = 'is'", recordSet(1, 0, 1, 2, ""),
		recordGet("print", 2, 0, 2, 5, ""),
		recordGet("s1", 3, 4, 3, 6, ""),
		recordGet("num", 3, 16, 3, 19, ""),
		recordGet("get_spec", 3, 23, 3, 31, ""),
		recordFunc(0, "get_spec", "", 3, 23, 3, 33, ""),
		recordTempVar(1, "s1 + "+sf("f' {f'{num!s:{f'{%s}'}}'}'", tmp[0]), 3, 4, 3, 38, ""),
		recordFunc(2, "print", sf("f'val \\\n   {%s}!'", tmp[1]), 2, 0, 3, 44, ""),
	})

	// Self-documenting expressions for debugging.
	code = tu.GenerateCode([]string{
		"f'{user  =   !r}'",
		"f'With attribute: { obj.attr=:.3} it is'",
	})
	cc = NewConverter("root", "file.py", tempDir, "-joined-", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 1)
	tu.AssertStringsIn(t, out, []string{
		recordGet("user", 0, 3, 0, 7, ""),
		"f'{'user  =   '}{user!r}'\n", // formatted value with self-documenting expression
		recordGet("obj", 1, 19, 1, 23, ""), recordTempVar(0, "obj.attr", 1, 19, 1, 28, ""),
		sf("f'With attribute: {' obj.attr='}{%s:{f'.3'}} it is'", tmp[0]), // formatted value with self-documenting expression
	})

	// Curly brace handling
	code = tu.GenerateCode([]string{
		"f'Two curly braces: {{}}'",
		"f\"{{{expr_str}{conversion_str}{format_spec_str}}}\"",
	})
	cc = NewConverter("root", "file.py", tempDir, "-joined-", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tu.AssertEqual(t, len(cc.tempVars), 0)
	tu.AssertStringsIn(t, out, []string{
		"f'Two curly braces: {{}}'\n",
		recordGet("expr_str", 1, 5, 1, 13, ""),
		recordGet("conversion_str", 1, 15, 1, 29, ""),
		recordGet("format_spec_str", 1, 31, 1, 46, ""),
		"f\"{{{expr_str}{conversion_str}{format_spec_str}}}\"\n",
	})

	// With line breaks
	code = tu.GenerateCode([]string{
		"return f\"\"\"*", "+",
		"type {struct.name} struct {{", "+",
		"{fields}", "-",
		"}}", "-",
		"", "+",
		"*\"\"\"",
	})
	cc = NewConverter("root", "file.py", tempDir, "-joined-", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 1)
	tu.AssertStringsIn(t, out, []string{
		recordGet("struct", 1, 10, 1, 16, ""), recordTempVar(0, "struct.name", 1, 10, 1, 21, ""),
		recordGet("fields", 2, 9, 2, 15, ""),
		sf("return f\"\"\"*\n%stype {%s} struct {{\n%s{fields}\n%s}}\n\n%s*\"\"\"",
			ind1, tmp[0], ind2, ind1, ind1),
	})

	// Concatenated
	code = tu.GenerateCode([]string{
		"'1st, 'f'2nd'",
		"a = f'first, '   \"second, \"f'''{third}'''",
		"x = 56",
		"run(f'12'  \"3'4\"\t\tf'{x}''78'f'9')",
		"multi(f'line1+'", "+", "+", "+",
		"f'line2')",
	})
	cc = NewConverter("root", "file.py", tempDir, "-joined-", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 2)
	tu.AssertStringsIn(t, out, []string{
		"'1st, ' f'2nd'",
		recordGet("third", 1, 32, 1, 37, ""),
		"a = f'first, ' \"second, \" f'''{third}'''\n",
		recordSet(1, 0, 1, 1, ""), // a
		recordSet(2, 0, 2, 1, ""), // x
		recordGet("run", 3, 0, 3, 3, ""),
		recordGet("x", 3, 21, 3, 22, ""),
		recordFunc(0, "run", "f'12' \"3'4\" f'{x}' '78' f'9'", 3, 0, 3, 33, ""),
		recordGet("multi", 4, 0, 4, 5, ""),
		recordFunc(1, "multi", "f'line1+' f'line2'", 4, 0, 5, 21, ""), tmp[1] + "\n",
	})

	// Inside a line that starts with "#": should not be skipped as a comment line.
	code = tu.GenerateCode([]string{
		"fstring_with_comment  =f'''this is",
		"# a comment with {expr}'''",
	})
	cc = NewConverter("root", "file.py", tempDir, "-joined-", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tu.AssertEqual(t, len(cc.tempVars), 0)
	tu.AssertStringsIn(t, out, []string{
		recordGet("expr", 1, 18, 1, 22, ""),
		"fstring_with_comment = f'''this is\n# a comment with {expr}'''\n",
		recordSet(0, 0, 0, 20, ""),
	})
}

func TestTemplateStr(t *testing.T) {
	tempDir := tu.TestSetup(t)

	// Simple cases without formatting
	code = tu.GenerateCode([]string{
		"single = t''",
		"triple=t\"\"\"\\", "\"\"\"",
		"def template():", "+", "y = t'{var} is var'", "-",
		"rt'var1\\ is {(var)  }'",
		"t'''{array[index]} is {var := \t7} too'''",
		"s = t'my_string'",
		"t'''{'quote char'}'''",
		"t\"{\"quote char\"}\"",
		"t\"{(lambda: 42)}\"",
	})
	cc = NewConverter("root", "file.py", tempDir, "-template-str-", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 9)
	tu.AssertStringsIn(t, out, []string{
		recordTempVar(0, "t''", 0, 9, 0, 12, ""), recordSet(0, 0, 0, 6, ""),
		recordTempVar(1, "(t\"\"\"\\\n\"\"\")", 1, 7, 2, 3, ""), recordSet(1, 0, 1, 6, ""),
		"def template():\n", recordGet("var", 4, 11, 4, 14, ind1),
		recordTempVar(2, "t'{var} is var'", 4, 8, 4, 23, ind1), recordSet(4, 4, 4, 5, ind1),
		recordFuncDef(3, 0, 3, 14, ""),
		recordGet("var", 5, 13, 5, 18, ""),
		recordTempVar(3, "rt'var1\\ is {(var)  }'", 5, 0, 5, 22, ""),
		recordGet("array", 6, 5, 6, 10, ""), recordGet("index", 6, 11, 6, 16, ""),
		recordGet("var", 6, 23, 6, 26, ""),
		recordTempVar(4, "t'''{array[index]} is {var := \t7} too'''", 6, 0, 6, 40, ""),
		recordTempVar(5, "t'my_string'", 7, 4, 7, 16, ""), recordSet(7, 0, 7, 1, ""),
		recordTempVar(6, "t'''{'quote char'}'''", 8, 0, 8, 21, ""),
		recordTempVar(7, "t\"{\"quote char\"}\"", 9, 0, 9, 17, ""),
		recordTempVar(8, "t\"{(lambda: 42)}\"", 10, 0, 10, 17, ""),
	})

	// With formatting
	code = tu.GenerateCode([]string{
		"tmpl = t'sum: {a + b:.{spec}f} = {c}'",
		"t\"\"\"{xyz!a:>10}\"\"\"",
	})
	cc = NewConverter("root", "file.py", tempDir, "-template-str-", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 2)
	tu.AssertStringsIn(t, out, []string{
		recordGet("a", 0, 15, 0, 16, ""), recordGet("b", 0, 19, 0, 20, ""),
		recordGet("spec", 0, 23, 0, 27, ""), recordGet("c", 0, 34, 0, 35, ""),
		recordTempVar(0, "t'sum: {a + b:.{spec}f} = {c}'", 0, 7, 0, 37, ""),
		recordSet(0, 0, 0, 4, ""),
	})

	// Nested + quote characters in expression.
	code = tu.GenerateCode([]string{
		"t'abc {t\"\"\"--{x}--\"\"\"} def'",
	})
	cc = NewConverter("root", "file.py", tempDir, "t_str", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 1)
	tu.AssertStringsIn(t, out, []string{
		recordGet("x", 0, 14, 0, 15, ""),
		recordTempVar(0, "t'abc {t\"\"\"--{x}--\"\"\"} def'", 0, 0, 0, 27, ""), tmp[0],
	})

	// Concatenated t-strings
	code = tu.GenerateCode([]string{
		"t'{first}'t'''{second}'''", "t\"third,\"\tt'fourth'",
		"t'a't'b't'{c}'t'd't'e't'{f}'t'{g}'",
	})
	cc = NewConverter("root", "file.py", tempDir, "t_str", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 3)
	tu.AssertStringsIn(t, out, []string{
		recordGet("first", 0, 3, 0, 8, ""), recordGet("second", 0, 15, 0, 21, ""),
		recordTempVar(0, "t'{first}'t'''{second}'''", 0, 0, 0, 25, ""),
		recordTempVar(1, "t\"third,\"\tt'fourth'", 1, 0, 1, 19, ""),
		recordGet("c", 2, 11, 2, 12, ""), recordGet("f", 2, 25, 2, 26, ""),
		recordGet("g", 2, 31, 2, 32, ""),
		recordTempVar(2, "t'a't'b't'{c}'t'd't'e't'{f}'t'{g}'", 2, 0, 2, 34, ""),
	})

	// Concatenated with line breaks
	code = tu.GenerateCode([]string{
		"node = parse_root(t\"<!DOCTYPE html>\"", "+",
		"t\"<!-- Comment -->\"",
		"t'<div class=\"container\">'",
		"t\"Hello, <br class='funky' />world <!-- neato -->!\"",
		"t\"</div>\"", "-",
		")",
	})
	cc = NewConverter("root", "file.py", tempDir, "t_str", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 2)
	tu.AssertStringsIn(t, out, []string{
		recordGet("parse_root", 0, 7, 0, 17, ""),
		recordTempVar(0, sf("(t\"<!DOCTYPE html>\"\n%st\"<!-- Comment -->\"\n%st'<div class=\"container\">'\n"+
			"%st\"Hello, <br class='funky' />world <!-- neato -->!\"\n%st\"</div>\")", ind1, ind1, ind1, ind1), 0, 18, 4, 13, ""),
		recordFunc(1, "parse_root", tmp[0], 0, 7, 5, 1, ""),
		"node = " + tmp[1], recordSet(0, 0, 0, 4, ""),
	})

	// Self-documenting expressions for debugging.
	code = tu.GenerateCode([]string{
		"t'{user  =   !r}'",
		"t'With attribute: { (obj.attr)=:.3} !!!'",
	})
	cc = NewConverter("root", "file.py", tempDir, "t_str", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 2)
	tu.AssertStringsIn(t, out, []string{
		recordGet("user", 0, 3, 0, 7, ""),
		recordTempVar(0, "t'{user  =   !r}'", 0, 0, 0, 17, ""),
		recordGet("obj", 1, 20, 1, 24, ""),
		recordTempVar(1, "t'With attribute: { (obj.attr)=:.3} !!!'", 1, 0, 1, 40, ""),
	})
}

func TestClassDef(t *testing.T) {
	tempDir := tu.TestSetup(t)

	code = tu.GenerateCode([]string{
		"def my_func():", "+",
		"class MyClass:", "+",
		"var = b'yes' + b\"no\"",
		"-", "static_var = -4",
		"-", "pass",
	})
	cc = NewConverter("root", "file.py", tempDir, "-class-def-", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 2)
	tu.AssertStringsIn(t, out, []string{
		getScope(""), "def my_func():\n", getScope(ind1),
		sf("%s%s = scope_id_%s", ind1, tmp[0], cc.id), getScope(ind1), // class scope ID defined outside class
		ind1 + "class MyClass:\n",
		recordTempVar(1, "b'yes' + b\"no\"", 2, 14, 2, 28, ind2),
		recordSet(2, 8, 2, 11, ind2),
		recordClassDef(1, 4, 1, 17, ind1),
		sf("%sscope_id_%s = %s", ind1, cc.id, tmp[0]), // enclosing scope ID restored
		recordSet(3, 4, 3, 14, ind1),
		recordFuncDef(0, 0, 0, 13, ""),
		recordEvent("pass", 4, 0, 4, 4, ""), "pass",
	})

	// Inheritance
	code = tu.GenerateCode([]string{
		"@get_decorator(decor # decor decorator", ")", "# defining a class",
		"class Child\\", "[ T:   int](Mom, Dad[T], grandparent\\", "=family.granny):", "+",
		"p = family.papa", "",
		"def call_granny(self,*,t=get_time(\"g\")):", "+", "self.call(92248)", "self.granny_calls += 1",
	})
	cc = NewConverter("root", "file.py", tempDir, "-class-def-", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(cc.tempVars), 11)
	tu.AssertStringsIn(t, out, []string{
		getScope(""),
		sf("%s = scope_id_%s", tmp[0], cc.id), getScope(""), // class scope
		recordGet("get_decorator", 0, 1, 0, 14, ""), recordGet("decor", 0, 15, 0, 20, ""),
		recordFunc(1, "get_decorator", "decor", 0, 1, 1, 1, ""), // base class 1
		recordTempFunc(2, "Mom", "Mom", []string{recordGet("Mom", 4, 12, 4, 15, ind1)}, ""),
		recordTempFunc(3, "Dad, T", tmp[4], []string{ // base class 2
			recordGet("Dad", 4, 17, 4, 20, ind1), recordGet("T", 4, 21, 4, 22, ind1),
			recordTempVar(4, "Dad[T]", 4, 17, 4, 23, ind1)}, ""),
		recordTempFunc(5, "family", tmp[6], []string{ // keyword
			recordGet("family", 5, 1, 5, 7, ind1), recordTempVar(6, "family.granny", 5, 1, 5, 14, ind1)}, ""),
		"@" + tmp[1], // decorator
		sf("class Child[T: int](%s(Mom), %s(Dad, T), grandparent=%s(family)):\n", tmp[2], tmp[3], tmp[5]), // class header
		recordGet("family", 6, 8, 6, 14, ind1), recordTempVar(7, "family.papa", 6, 8, 6, 19, ind1),
		sf("%sp = %s", ind1, tmp[7]), recordSet(6, 4, 6, 5, ind1), // p
		recordGet("get_time", 8, 29, 8, 37, ind1), recordFunc(8, "get_time", "\"g\"", 8, 29, 8, 42, ind1),
		sf("%sdef call_granny(self, *, t = %s):", ind1, tmp[8]), // method header
		getScope(ind2), // method scope
		recordGet("self", 9, 8, 9, 12, ind2), recordTempVar(9, "self.call", 9, 8, 9, 17, ind2),
		recordFunc(10, tmp[9], "92248", 9, 8, 9, 24, ind2),
		recordGet("self", 10, 8, 10, 12, ind2), recordSet(10, 8, 10, 25, ind2),
		recordFuncDef(8, 4, 8, 43, ind1),      // function definition event
		recordClassDef(3, 0, 5, 15, ""),       // class definition event
		sf("scope_id_%s = %s", cc.id, tmp[0]), // enclosing scope ID restored
	})

	// Nested classes
	code = tu.GenerateCode([]string{
		"class Outer:", "+",
		"@decorator1", "class Inner1:", "+",
		"v1 = 4", "-",
		"class Inner2:", "+",
		"v2 = 5", "-",
		"v_outer = Inner1.v1 * Inner2.v2", "-",
		"v_module = 0",
	})
	cc = NewConverter("root", "file.py", tempDir, "-class-def-", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(cc.tempVars), 6)
	tu.AssertStringsIn(t, out, []string{
		getScope(""), sf("%s = scope_id_%s", tmp[0], cc.id), getScope(""), // Outer class scope
		"class Outer:\n",
		sf("%s%s = scope_id_%s", ind1, tmp[1], cc.id), getScope(ind1), // Inner1 class scope
		recordGet("decorator1", 1, 5, 1, 15, ind1),
		ind1 + "@decorator1\n", ind1 + "class Inner1:\n",
		ind2 + "v1 = 4\n", recordSet(3, 8, 3, 10, ind2),
		recordClassDef(2, 4, 2, 16, ind1),
		sf("%sscope_id_%s = %s", ind1, cc.id, tmp[1]),                 // Outer scope ID restored
		sf("%s%s = scope_id_%s", ind1, tmp[2], cc.id), getScope(ind1), // Inner2 class scope
		ind1 + "class Inner2:\n",
		ind2 + "v2 = 5\n", recordSet(5, 8, 5, 10, ind2),
		recordClassDef(4, 4, 4, 16, ind1),
		sf("%sscope_id_%s = %s", ind1, cc.id, tmp[2]), // Outer scope ID restored
		recordGet("Inner1", 6, 14, 6, 20, ind1), recordTempVar(3, "Inner1.v1", 6, 14, 6, 23, ind1),
		recordGet("Inner2", 6, 26, 6, 32, ind1), recordTempVar(4, "Inner2.v2", 6, 26, 6, 35, ind1),
		recordTempVar(5, sf("%s * %s", tmp[3], tmp[4]), 6, 14, 6, 35, ind1),
		sf("%sv_outer = %s", ind1, tmp[5]), recordSet(6, 4, 6, 11, ind1),
		recordClassDef(0, 0, 0, 11, ""),
		sf("scope_id_%s = %s", cc.id, tmp[0]), // main scope ID restored
		"v_module = 0", recordSet(7, 0, 7, 8, ""),
	})

	// Data type class with annotated assignments.
	code = tu.GenerateCode([]string{
		"@dataclass",
		"class OpenTElement:", "+",
		"tag: str",
		"attrs: tuple[TAttribute, 'T', ...]",
		"children: list[TNode] = field(default_factory=list)",
	})
	cc = NewConverter("root", "file.py", tempDir, "-class-def-", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(cc.tempVars), 2)
	tu.AssertStringsIn(t, out, []string{
		sf("%s = scope_id_%s", tmp[0], cc.id),
		"@dataclass\n", "class OpenTElement:\n",
		ind1 + "tag: str\n", ind1 + "attrs: tuple[TAttribute, 'T', ...]\n", // T string has quotes
		recordGet("field", 4, 28, 4, 33, ind1), recordGet("list", 4, 50, 4, 54, ind1),
		recordFunc(1, "field", "default_factory=list", 4, 28, 4, 55, ind1),
		sf("%schildren: list[TNode] = %s\n", ind1, tmp[1]),
		recordSet(4, 4, 4, 12, ind1),
		recordClassDef(1, 0, 1, 18, ""),
		sf("scope_id_%s = %s", cc.id, tmp[0]), // main scope ID restored
	})
}

func TestFunctionDef(t *testing.T) {
	tempDir := tu.TestSetup(t)

	for _, isAsync := range [2]bool{false, true} {

		var asyncStr string
		if !isAsync {
			// Regular function
			asyncStr = ""
		} else {
			// Async function
			asyncStr = "async "
		}
		shift := len(asyncStr)

		code = tu.GenerateCode([]string{asyncStr + "def func():", "+", "return"})
		cc = NewConverter("root", "file.py", tempDir, "-func-def-", true, false)
		out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
		tu.AssertEqual(t, len(cc.tempVars), 0)
		tu.AssertStringsIn(t, out, []string{
			asyncStr + "def func():\n", recordEvent("return", 1, 4, 1, 10, ind1),
			recordFuncDef(0, 0, 0, 10+shift, ""),
		})

		code = tu.GenerateCode([]string{"@decorum", asyncStr + "def negate(x):", "+", "'''This is a doc string'''", "return (-x)"})
		cc = NewConverter("root", "file.py", tempDir, "-func-def-", true, false)
		out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
		tu.AssertEqual(t, len(cc.tempVars), 1)
		tu.AssertStringsIn(t, out, []string{
			recordGet("decorum", 0, 1, 0, 8, ""),
			asyncStr + "def negate(x):\n",
			ind1 + "'''This is a doc string'''\n", getScope(ind1), // doc string goes first in the function body
			recordGet("x", 3, 13, 3, 14, ind1), recordTempVar(0, "-x", 3, 11, 3, 15, ind1), // return value
			recordEvent("return", 3, 4, 3, 15, ind1), // return event
			recordFuncDef(1, 0, 1, 13+shift, ""),     // function defintion event
		})

		// Pos-only args, some with defaults and annotations that require conversion.
		code = tu.GenerateCode([]string{
			asyncStr + "def func(v1, v2: int|float, v3=get_v3_default(), v4: types.v4_type = obj[4], v5=5, # comment",
			" /):", "+",
			"pass",
		})
		cc = NewConverter("root", "file.py", tempDir, "-func-def-", true, false)
		out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
		tmp = cc.tempVars
		tu.AssertEqual(t, len(tmp), 2)
		tu.AssertStringsIn(t, out, []string{
			recordGet("get_v3_default", 0, 31+shift, 0, 45+shift, ""), // v3 default
			recordFunc(0, "get_v3_default", "", 0, 31+shift, 0, 47+shift, ""),
			recordGet("obj", 0, 69+shift, 0, 72+shift, ""), // v4 default
			recordTempVar(1, "obj[4]", 0, 69+shift, 0, 75+shift, ""),
			sf("%sdef func(v1, v2: int | float, v3 = %s, v4: types.v4_type = %s, v5 = 5, /):", asyncStr, tmp[0], tmp[1]),
			getScope(ind1), recordEvent("pass", 2, 4, 2, 8, ind1), ind1 + "pass\n",
			recordFuncDef(0, 0, 1, 3, ""),
		})

		// Combination of pos-only and regular args + return type.
		for _, yieldStr := range [2]string{"yield", "yield from"} {
			code = tu.GenerateCode([]string{asyncStr + "def func(arg1, arg2=a, /, func_in=None) -> my_type:", "+",
				"func_in.run(arg1, arg2)", yieldStr + " result[0]"})
			cc = NewConverter("root", "file.py", tempDir, "-func-def-", true, false)
			out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
			tmp = cc.tempVars
			tu.AssertEqual(t, len(tmp), 3)
			tu.AssertStringsIn(t, out, []string{
				recordGet("a", 0, 20+shift, 0, 21+shift, ""), // arg2 default
				asyncStr + "def func(arg1, arg2 = a, /, func_in = None) -> my_type:\n",
				recordGet("func_in", 1, 4, 1, 11, ind1),
				recordTempVar(0, "func_in.run", 1, 4, 1, 15, ind1), // function reference
				recordGet("arg1", 1, 16, 1, 20, ind1), recordGet("arg2", 1, 22, 1, 26, ind1),
				recordFunc(1, tmp[0], "arg1, arg2", 1, 4, 1, 27, ind1), // function call
				recordTempVar(2, "result[0]", 2, len(yieldStr)+5, 2, len(yieldStr)+14, ind1),
				recordEvent("yield", 2, 4, 2, len(yieldStr)+14, ind1), sf("%s%s %s\n", ind1, yieldStr, tmp[2]),
				recordFuncDef(0, 0, 0, 50+shift, ""),
			})
		}

		// More argument types + nested definitions.
		code = tu.GenerateCode([]string{asyncStr + "def   func(arg1, *args, kwarg1=x, kwarg2: int=0, **kwargs):", "+",
			"def func2():", "+", "x = kwarg2", "z = yield"})
		cc = NewConverter("root", "file.py", tempDir, "-func-def-", true, false)
		out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
		tu.AssertEqual(t, len(cc.tempVars), 0)
		tu.AssertStringsIn(t, out, []string{
			recordGet("x", 0, 31+shift, 0, 32+shift, ""),                                 // kwarg1 default
			asyncStr + "def func(arg1, *args, kwarg1 = x, kwarg2: int = 0, **kwargs):\n", // outer function
			ind1 + "def func2():\n",                                                      // inner function declaration
			recordGet("kwarg2", 2, 12, 2, 18, ind2), recordSet(2, 8, 2, 9, ind2),
			recordEvent("yield", 3, 12, 3, 17, ind2), recordSet(3, 8, 3, 9, ind2),
			recordFuncDef(1, 4, 1, 15, ind1),     // inner function creation event
			recordFuncDef(0, 0, 0, 58+shift, ""), // outer function creation event
		})

		// No varargin, which means a * is required to indicate keyword only args.
		// Also multi-line definition
		code = tu.GenerateCode([]string{asyncStr + "def \\", "kw_func \\", "+", "+", " (arg1, *, arg2=2, arg3=", "   -3):", "-", "pass"})
		cc = NewConverter("root", "file.py", tempDir, "-func-def-", true, false)
		out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
		tu.AssertEqual(t, len(cc.tempVars), 0)
		tu.AssertStringsIn(t, out, []string{
			asyncStr + "def kw_func(arg1, *, arg2 = 2, arg3 = (-3)):\n", ind1 + "pass\n",
		})

		// With type params
		code = tu.GenerateCode([]string{
			asyncStr + "def type_func [T: my_type, *Ts=[ str,bool, ], **P={get_types(x, y)}] (x):", "+", "x: T = 1"})
		cc = NewConverter("root", "file.py", tempDir, "-func-def-", true, false)
		out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
		tu.AssertEqual(t, len(cc.tempVars), 0)
		tu.AssertStringsIn(t, out, []string{
			asyncStr + "def type_func[T: my_type, *Ts = [str, bool], **P = {get_types(x, y)}](x):\n",
			ind1 + "x: T = 1\n", recordSet(1, 4, 1, 5, ind1),
			recordFuncDef(0, 0, 0, 72+shift, ""),
		})

	} // async false/true
}

func TestLambda(t *testing.T) {
	tempDir := tu.TestSetup(t)

	code = tu.GenerateCode([]string{"lamb = lambda x :x - 1"})
	cc = NewConverter("root", "file.py", tempDir, "lambda-test", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 3) // 1 for lambda expression, 1 for BinOP, 1 for lambda
	tu.AssertStringsIn(t, out, []string{
		getScope(""), // Top scope
		recordTempFunc(0, "x", tmp[1], []string{
			getScope(ind1),
			recordGet("x", 0, 17, 0, 18, ind1), recordTempVar(1, "x - 1", 0, 17, 0, 22, ind1)}, ""),
		recordTempVar(2, sf("lambda x: %s(x)", tmp[0]), 0, 7, 0, 22, ""),
		sf("lamb = %s\n", tmp[2]), recordSet(0, 0, 0, 4, ""),
	})

	// Nested lambda with multiple arguments.
	code = tu.GenerateCode([]string{"class employee:", "+", "lambda x, y=y_default, *, z=defaults.z: lambda w: w[x | z] ^ y"})
	cc = NewConverter("root", "file.py", tempDir, "lambda-test", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 9)
	tu.AssertStringsIn(t, out, []string{
		// The lambdas are defined inside a class body and have no access to its scope from their own scope,
		// so the temp functions serving them should be in the global scope before the class def.
		recordTempFunc(2, "x, z, y", tmp[7], []string{ // outer lambda conversion
			getScope(ind1),
			recordTempFunc(3, "w, x, z, y", tmp[6], []string{ // inner lambda conversion
				getScope(ind2),
				recordGet("w", 1, 54, 1, 55, ind2),
				recordGet("x", 1, 56, 1, 57, ind2), recordGet("z", 1, 60, 1, 61, ind2),
				recordTempVar(4, "x | z", 1, 56, 1, 61, ind2), recordTempVar(5, sf("w[%s]", tmp[4]), 1, 54, 1, 62, ind2),
				recordGet("y", 1, 65, 1, 66, ind2), recordTempVar(6, tmp[5]+" ^ y", 1, 54, 1, 66, ind2)}, ind1),
			recordTempVar(7, sf("lambda w: %s(w, x, z, y)", tmp[3]), 1, 44, 1, 66, ind1)}, ""), // inner lambda evaluation
		sf("%s = scope_id_%s\n", tmp[0], cc.id),
		"class employee:\n",
		recordGet("y_default", 1, 16, 1, 25, ind1),
		recordGet("defaults", 1, 32, 1, 40, ind1), recordTempVar(1, "defaults.z", 1, 32, 1, 42, ind1),
		recordTempVar(8, sf("lambda x, y = y_default, *, z = %s: %s(x, z, y)", tmp[1], tmp[2]), 1, 4, 1, 66, ind1),
		sf("%s%s\n", ind1, tmp[8]),
		recordEvent("class_def", 0, 0, 0, 14, ""),
	})

	// Lambda returning a yield expression.
	code = tu.GenerateCode([]string{
		"Threaded(lambda: (  yield ))",
	})
	cc = NewConverter("root", "file.py", tempDir, "lambda-test", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 2)
	tu.AssertStringsIn(t, out, []string{
		recordGet("Threaded", 0, 0, 0, 8, ""),
		recordTempVar(0, "lambda : (yield)", 0, 9, 0, 27, ""),
		recordFunc(1, "Threaded", tmp[0], 0, 0, 0, 28, ""), tmp[1],
	})

	// Internal lambda argument: should not leak into temp function calls outside the lambda.
	code = tu.GenerateCode([]string{
		"[map(lambda x: (x[i], rows)) for _ in [1,2,3]]",
	})
	cc = NewConverter("root", "file.py", tempDir, "lambda-test", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 7)
	tu.AssertStringsIn(t, out, []string{
		recordTempFunc(0, "", "[1, 2, 3]", []string{}, ""),
		recordTempFunc(1, "map, i, rows", tmp[5], []string{
			recordGet("map", 0, 1, 0, 4, ind1),
			recordTempFunc(2, "x, i, rows", sf("(%s, rows)", tmp[3]), []string{
				getScope(ind2),
				recordGet("x", 0, 16, 0, 17, ind2), recordGet("i", 0, 18, 0, 19, ind2),
				recordTempVar(3, "x[i]", 0, 16, 0, 20, ind2),
				recordGet("rows", 0, 22, 0, 26, ind2),
			}, ind1),
			recordTempVar(4, sf("lambda x: %s(x, i, rows)", tmp[2]), 0, 5, 0, 27, ind1),
			recordFunc(5, "map", tmp[4], 0, 1, 0, 28, ind1),
		}, ""),
		recordTempVar(6, sf("[%s(map, i, rows) for _ in %s()]", tmp[1], tmp[0]), 0, 0, 0, 46, ""),
		tmp[6] + "\n",
	})
}

func TestTypeAlias(t *testing.T) {
	tempDir := tu.TestSetup(t)

	code = tu.GenerateCode([]string{
		"type FormatStyle = Literal[\"%\", \"{\", '$']",
		"type ListOrSet[T: my_type = v8, S: (str, byte)] =   list[T] |set[ T]"})
	cc = NewConverter("root", "file.py", tempDir, "---type_alias---", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tu.AssertStringsIn(t, out, []string{
		"type FormatStyle = Literal[\"%\", \"{\", '$']\n",
		recordSet(0, 5, 0, 16, ""),
		"type ListOrSet[T: my_type = v8, S: (str, byte)] = list[T] | set[T]\n",
		recordSet(1, 5, 1, 14, ""),
	})
}

func TestAssign(t *testing.T) {
	tempDir := tu.TestSetup(t)

	code = tu.GenerateCode([]string{"(x[i]) = y"})
	cc = NewConverter("root", "file.py", tempDir, "assign", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 0)
	tu.AssertStringsIn(t, out, []string{
		recordGet("y", 0, 9, 0, 10, ""),
		recordGet("x", 0, 1, 0, 2, ""), recordGet("i", 0, 3, 0, 4, ""),
		"x[i] = y\n", recordSet(0, 0, 0, 6, ""),
	})

	// Chained assignment
	code = tu.GenerateCode([]string{"#comment", "a[b] = c = d = e"})
	cc = NewConverter("root", "file.py", tempDir, "assign", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tu.AssertStringsIn(t, out, []string{
		recordGet("e", 1, 15, 1, 16, ""),
		recordGet("a", 1, 0, 1, 1, ""), recordGet("b", 1, 2, 1, 3, ""),
		recordSet(1, 0, 1, 4, ""), recordSet(1, 7, 1, 8, ""), recordSet(1, 11, 1, 12, ""),
	})

	// Single source into multiple targets
	code = tu.GenerateCode([]string{"def assign_iterator(iter):", "+", "# one to many", "self.data.x, y, obj.z = iterator"})
	cc = NewConverter("root", "file.py", tempDir, "assign", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 3)
	tu.AssertStringsIn(t, out, []string{
		"def assign_iterator(iter):\n",
		recordGet("iterator", 2, 28, 2, 36, ind1),
		recordTempFunc(0, "self", tmp[1], []string{
			recordGet("self", 2, 4, 2, 8, ind2), recordTempVar(1, "self.data", 2, 4, 2, 13, ind2)}, ind1),
		recordTempFunc(2, "obj", "obj", []string{recordGet("obj", 2, 20, 2, 23, ind2)}, ind1),
		sf("%s(%s(self).x, y, %s(obj).z) = iterator\n", ind1, tmp[0], tmp[2]), recordSet(2, 4, 2, 25, ind1),
	})
	// No get operations on assignment targets.
	tu.AssertStringsNotIn(t, out, []string{"value=y"})

	// Assignment from iterables to multiple targets, two levels of iteration.
	code = tu.GenerateCode([]string{"v1 = (v2, [v3.v4, get_v5()[0]]) = iter1, (iter2)"})
	cc = NewConverter("root", "file.py", tempDir, "assign", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 3)
	tu.AssertStringsIn(t, out, []string{
		recordGet("iter1", 0, 34, 0, 39, ""), recordGet("iter2", 0, 41, 0, 48, ""),
		recordTempFunc(0, "v3", "v3", []string{recordGet("v3", 0, 11, 0, 13, ind1)}, ""),
		recordTempFunc(1, "get_v5", tmp[2], []string{
			recordGet("get_v5", 0, 18, 0, 24, ind1), recordFunc(2, "get_v5", "", 0, 18, 0, 26, ind1)}, ""),
		sf("v1 = (v2, [%s(v3).v4, %s(get_v5)[0]]) = (iter1, iter2)\n", tmp[0], tmp[1]),
		recordSet(0, 0, 0, 2, ""), recordSet(0, 5, 0, 31, ""), // Two set events for two targets
	})

	// Assignment to a starred (variable size) variable.
	code = tu.GenerateCode([]string{"a, *b[a], c, d = my_array", "([a, *[part1, *part2], b]) = my_array"})
	cc = NewConverter("root", "file.py", tempDir, "assign", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(cc.tempVars), 2)
	tu.AssertStringsIn(t, out, []string{
		recordGet("my_array", 0, 17, 0, 25, ""),
		recordTempFunc(0, "b", "b", []string{recordGet("b", 0, 4, 0, 5, ind1)}, ""),
		recordTempFunc(1, "a", "a", []string{recordGet("a", 0, 6, 0, 7, ind1)}, ""),
		sf("(a, *%s(b)[%s(a)], c, d) = my_array\n", tmp[0], tmp[1]), recordSet(0, 0, 0, 14, ""), // Set event on entire tuple
		recordGet("my_array", 1, 29, 1, 37, ""),
		"[a, *[part1, *part2], b] = my_array\n", recordSet(1, 0, 1, 26, ""),
	})

	// Assignment to dict elements.
	code = tu.GenerateCode([]string{"self['SCRIPT_NAME'], self[r\"\"\"PATH_INFO\"\"\"] = script, path"})
	cc = NewConverter("root", "file.py", tempDir, "assign", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(cc.tempVars), 2)
	tu.AssertStringsIn(t, out, []string{
		recordGet("script", 0, 46, 0, 52, ""), recordGet("path", 0, 54, 0, 58, ""),
		recordTempFunc(0, "self", "self", []string{recordGet("self", 0, 0, 0, 4, ind1)}, ""),
		recordTempFunc(1, "self", "self", []string{recordGet("self", 0, 21, 0, 25, ind1)}, ""),
		sf("(%s(self)['SCRIPT_NAME'], %s(self)[r\"\"\"PATH_INFO\"\"\"]) = (script, path)\n", tmp[0], tmp[1]),
		recordSet(0, 0, 0, 43, ""),
	})
}

func TestAnnAssign(t *testing.T) {

	tempDir := tu.TestSetup(t)

	// Annotated assignment
	code = tu.GenerateCode([]string{"my_list: list = [abc, 2, \"hello\"]"})
	cc = NewConverter("root", "file.py", tempDir, "assign", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tu.AssertEqual(t, len(cc.tempVars), 0)
	tu.AssertStringsIn(t, out, []string{
		recordGet("abc", 0, 17, 0, 20, ""),
		"my_list: list = [abc, 2, \"hello\"]\n", recordSet(0, 0, 0, 7, ""),
	})

	// Assignment to a complex expression: converted temp var should get the same annotation.
	code = tu.GenerateCode([]string{"var: float | int = get_me()"})
	cc = NewConverter("root", "file.py", tempDir, "assign", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tu.AssertEqual(t, len(cc.tempVars), 1)
	tu.AssertStringsIn(t, out, []string{
		recordGet("get_me", 0, 19, 0, 25, ""), recordFunc(0, "get_me", "", 0, 19, 0, 27, ""),
		sf(cc.tempVars[0] + ": float | int\n"), // temp var annotation
		sf("var: float | int = %s\n", cc.tempVars[0]), recordSet(0, 0, 0, 3, ""),
	})

	// Annotated assignment without a value.
	code = tu.GenerateCode([]string{"my_obj[5].my_int: int"})
	cc = NewConverter("root", "file.py", tempDir, "assign", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tu.AssertEqual(t, len(cc.tempVars), 1)
	tu.AssertStringsIn(t, out, []string{
		recordGet("my_obj", 0, 0, 0, 6, ""),
		recordTempVar(0, "my_obj[5]", 0, 0, 0, 9, ""), // target
		sf("%s.my_int: int\n", cc.tempVars[0]),
	})
}

func TestAugAssign(t *testing.T) {
	tempDir := tu.TestSetup(t)

	code = tu.GenerateCode([]string{"var **= 4.2"})
	cc = NewConverter("root", "file.py", tempDir, "Augie", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tu.AssertEqual(t, len(cc.tempVars), 0)
	tu.AssertStringsIn(t, out, []string{
		// Non-overlapping get operations before and after the assignment.
		recordGet("var", 0, 0, 0, 6, ""),           // Start to end of operation
		"var **= 4.2\n", recordSet(0, 0, 0, 3, ""), // Set operation has the target coordinates
		recordGet("var", 0, 0, 0, 11, ""), // Get operation with the result spanning the entire statement
	})

	code = tu.GenerateCode([]string{"foo.bar |= 0xfa"})
	cc = NewConverter("root", "file.py", tempDir, "Augie", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tu.AssertEqual(t, len(cc.tempVars), 0)
	tu.AssertStringsIn(t, out, []string{
		recordGet("foo", 0, 0, 0, 3, ""),
		"foo.bar |= 0xfa\n", recordSet(0, 0, 0, 7, ""),
	})
	// No get operations on the whole target because it's not a simple name reference.
	tu.AssertEqual(t, strings.Count(out, "'get'"), 1)

	// With multiple levels of parsing on both sides.
	code = tu.GenerateCode([]string{"foo.bar[i] |= array[index]"})
	cc = NewConverter("root", "file.py", tempDir, "Augie", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 2)
	tu.AssertStringsIn(t, out, []string{
		recordGet("foo", 0, 0, 0, 3, ""),
		recordTempVar(0, "foo.bar", 0, 0, 0, 7, ""),
		recordGet("i", 0, 8, 0, 9, ""),
		recordGet("array", 0, 14, 0, 19, ""),
		recordGet("index", 0, 20, 0, 25, ""),
		recordTempVar(1, "array[index]", 0, 14, 0, 26, ""),
		sf("%s[i] |= %s\n", tmp[0], tmp[1]),
		recordSet(0, 0, 0, 10, ""),
	})
}

func TestNamedExpr(t *testing.T) {
	tempDir := tu.TestSetup(t)

	code = tu.GenerateCode([]string{"# comment", "y.z = (x := get_x(index))"})
	cc = NewConverter("root", "file.py", tempDir, "--named_expr--", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(cc.tempVars), 1)
	tu.AssertStringsIn(t, out, []string{
		recordGet("get_x", 1, 12, 1, 17, ""), recordGet("index", 1, 18, 1, 23, ""),
		recordFunc(0, "get_x", "index", 1, 12, 1, 24, ""), // Inner expression
		recordSet(1, 7, 1, 8, ""),                         // Walrus assignment part
		recordGet("y", 1, 0, 1, 1, ""), sf("y.z = (x := %s)\n", tmp[0]),
		recordSet(1, 0, 1, 3, ""), // Outer assignment
	})

	// Named expression in other expressions.
	// Only the value of the named expression should be relegated to a temp function.
	code = tu.GenerateCode([]string{"passing = test or (x := get_it()) or y == connect(zyx := w) > (zzzy := 8)"})
	cc = NewConverter("root", "file.py", tempDir, "--named_expr--", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 6)
	tu.AssertStringsIn(t, out, []string{
		recordGet("test", 0, 10, 0, 14, ""),
		recordTempVarNoGet(0, "[0, 14]", ""), // End position for BoolOp
		recordTempFuncWithEndPos(1, "get_it", tmp[2], []string{ // Temp func for parts 1 & 2 of BoolOp
			recordGet("get_it", 0, 24, 0, 30, ind1),
			recordFunc(2, "get_it", "", 0, 24, 0, 32, ind1),
		}, 0, 32, ""),
		recordTempFuncWithEndPos(3, "w", "w", []string{ // Only the value of (zyx :=) gets converted for chained comparison part 2
			recordGet("w", 0, 57, 0, 58, ind1)}, 0, 58, ""),
		recordTempFuncWithEndPos(4, "", "8", []string{ // Only the value of (zzzy :=) gets converted for chained comparison part 3
		}, 0, 72, ""),
		recordTempVarNoGet(5, sf("test or (x := %s(get_it, %s)) or y == connect((zyx := %s(w, %s))) > (zzzy := %s(%s))",
			tmp[1], tmp[0], tmp[3], tmp[0], tmp[4], tmp[0]), ""), // Final BoolOp (tmp[0] is the end position)
		sf("%s.record_event('get', loc=('%s', 0, 10, %s[0], %s[1]), include_value=True, value=%s)\n",
			cc.recorder, cc.filename, tmp[0], tmp[0], tmp[5]),
		sf("passing = %s\n", tmp[5]), recordSet(0, 0, 0, 7, ""),
	})

	code = tu.GenerateCode([]string{"[name for name in names if name == '''this''' and (status := get_status())]"})
	cc = NewConverter("root", "file.py", tempDir, "--named_expr--", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 5)
	tu.AssertStringsIn(t, out, []string{
		recordEvent("for", 0, 6, 0, 23, ""),
		recordTempFunc(0, "names", "names", []string{recordGet("names", 0, 18, 0, 23, ind1)}, ""),
		recordEvent("if", 0, 24, 0, 74, ""),
		recordTempFunc(1, "get_status", tmp[2], []string{
			recordGet("get_status", 0, 61, 0, 71, ind1),
			recordFunc(2, "get_status", "", 0, 61, 0, 73, ind1)}, ""),
		recordTempFunc(3, "name", "name", []string{recordGet("name", 0, 1, 0, 5, ind1)}, ""),
		recordTempVar(4, sf("[%s(name) for name in %s(names) if name == '''this''' and (status := %s(get_status))]",
			tmp[3], tmp[0], tmp[1]), 0, 0, 0, 75, ""), tmp[4] + "\n",
	})

	// Nested
	code = tu.GenerateCode([]string{
		"var1 := (var2 := var3) + 1",
		"[i for i in (array1 := (array2 := array3))]",
	})
	cc = NewConverter("root", "file.py", tempDir, "--named_expr--", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 4)
	tu.AssertStringsIn(t, out, []string{
		recordGet("var3", 0, 17, 0, 21, ""), recordSet(0, 9, 0, 13, ""), // var2
		recordTempVar(0, "(var2 := var3) + 1", 0, 8, 0, 26, ""), // + 1
		recordSet(0, 0, 0, 4, ""), sf("(var1 := %s)\n", tmp[0]), // var1
		recordTempFunc(1, "array3", "array3", []string{recordGet("array3", 1, 34, 1, 40, ind1)}, ""),
		recordTempFunc(2, "i", "i", []string{recordGet("i", 1, 1, 1, 2, ind1)}, ""),
		recordTempVar(3, sf("[%s(i) for i in (array1 := (array2 := %s(array3)))]", tmp[2], tmp[1]), 1, 0, 1, 43, ""),
		tmp[3] + "\n",
	})
}

func TestFor(t *testing.T) {
	tempDir := tu.TestSetup(t)

	for _, isAsync := range [2]bool{false, true} {

		var asyncStr string
		if isAsync {
			asyncStr = "async "
		}
		shift := len(asyncStr)

		code = tu.GenerateCode([]string{asyncStr + "for i in iter:", "+", "bool_array[i] = True", "-",
			"else: # else:", "+", "bool[0] = 'done!'"})
		cc = NewConverter("root", "file.py", tempDir, "--for--", true, false)
		out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
		tu.AssertEqual(t, len(cc.tempVars), 0)
		tu.AssertStringsIn(t, out, []string{
			recordEvent("for", 0, 0, 0, 13+shift, ""),
			recordGet("iter", 0, 9+shift, 0, 13+shift, ""), // Iterator eval
			asyncStr + "for i in iter:\n",
			recordGet("bool_array", 1, 4, 1, 14, ind1), // Loop body
			recordGet("i", 1, 15, 1, 16, ind1), ind1 + "bool_array[i] = True",
			recordSet(1, 4, 1, 17, ind1),
			"else:", // Else block
			recordEvent("else", 2, 0, 2, 4, ind1),
			recordGet("bool", 3, 4, 3, 8, ind1), ind1 + "bool[0] = 'done!'\n",
		})

		// Generic _ target with some weird line breaks and spaces
		code = tu.GenerateCode([]string{asyncStr + "for    _ in \\", "()  :", "+", "pass"})
		cc = NewConverter("root", "file.py", tempDir, "--for--", true, false)
		out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
		tu.AssertEqual(t, len(cc.tempVars), 0)
		tu.AssertStringsIn(t, out, []string{
			recordEvent("for", 0, 0, 1, 2, ""),
			asyncStr + "for _ in ():\n",
			recordEvent("pass", 2, 4, 2, 8, ind1), ind1 + "pass\n",
		})
		tu.AssertStringsNotIn(t, out, []string{"'get'"})

		// One-liner with a subscript used as a loop variable
		code = tu.GenerateCode([]string{asyncStr + "for arr[index] in numbers:", "+", "continue"})
		cc = NewConverter("root", "file.py", tempDir, "--for--", true, false)
		out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
		tu.AssertEqual(t, len(cc.tempVars), 0)
		tu.AssertStringsIn(t, out, []string{
			recordEvent("for", 0, 0, 0, 25+shift, ""),
			recordGet("numbers", 0, 18+shift, 0, 25+shift, ""),
			recordGet("arr", 0, 4+shift, 0, 7+shift, ""), recordGet("index", 0, 8+shift, 0, 13+shift, ""),
			asyncStr + "for arr[index] in numbers:\n",
			recordEvent("continue", 1, 4, 1, 12, ind1), ind1 + "continue\n",
		})

		// Starred target.
		code = tu.GenerateCode([]string{asyncStr + "for [a,* get_starred().b,  c] in (-1, -2, d, -89, 42, 9,   11):", "+", "a"})
		cc = NewConverter("root", "file.py", tempDir, "--for--", true, false)
		out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
		tmp = cc.tempVars
		tu.AssertEqual(t, len(tmp), 2)
		tu.AssertStringsIn(t, out, []string{
			recordEvent("for", 0, 0, 0, 62+shift, ""),
			recordGet("d", 0, 42+shift, 0, 43+shift, ""),
			recordTempFunc(0, "get_starred", tmp[1], []string{
				recordGet("get_starred", 0, 9+shift, 0, 20+shift, ind1),
				recordFunc(1, "get_starred", "", 0, 9+shift, 0, 22+shift, ind1)}, ""),
			sf("%sfor [a, *%s(get_starred).b, c] in ((-1), (-2), d, (-89), 42, 9, 11):\n", asyncStr, tmp[0]),
			recordGet("a", 1, 4, 1, 5, ind1), ind1 + "a",
		})

	} // async false/true
}

func TestWhile(t *testing.T) {
	tempDir := tu.TestSetup(t)

	code = tu.GenerateCode([]string{"while x not in y:", "+", "x //= -8", "-", "else:", "+", "z = x % 17"})
	cc = NewConverter("root", "file.py", tempDir, "--while--", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 3)
	tu.AssertStringsIn(t, out, []string{
		recordEvent("while", 0, 0, 0, 16, ""),
		recordTempFunc(0, "x, y", tmp[1], []string{
			recordGet("x", 0, 6, 0, 7, ind1), recordGet("y", 0, 15, 0, 16, ind1),
			recordTempVar(1, "x not in y", 0, 6, 0, 16, ind1)}, ""), // Convert BinOp condition
		sf("while %s(x, y):\n", tmp[0]),                    // Loop header with converted condition
		ind1 + "x //= (-8)\n", recordSet(1, 4, 1, 5, ind1), // Main body
		"else:\n", // Else block
		recordEvent("else", 2, 0, 2, 4, ind1),
		recordGet("x", 3, 8, 3, 9, ind1), recordTempVar(2, "x % 17", 3, 8, 3, 14, ind1),
		sf("%sz = %s\n", ind1, tmp[2]), recordSet(3, 4, 3, 5, ind1),
	})

	// With a complex condition.
	code = tu.GenerateCode([]string{"while ((test1 ^ test2) >=   (get_test3(test4))):", "+", "print('Processing!')"})
	cc = NewConverter("root", "file.py", tempDir, "--while--", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 5)
	tu.AssertStringsIn(t, out, []string{
		recordEvent("while", 0, 0, 0, 47, ""),
		recordTempFunc(0, "test1, test2, get_test3, test4", tmp[3], []string{
			recordGet("test1", 0, 8, 0, 13, ind1), recordGet("test2", 0, 16, 0, 21, ind1),
			recordTempVar(1, "test1 ^ test2", 0, 7, 0, 22, ind1), // xor
			recordGet("get_test3", 0, 29, 0, 38, ind1), recordGet("test4", 0, 39, 0, 44, ind1),
			recordFunc(2, "get_test3", "test4", 0, 28, 0, 46, ind1),             // get_test3 function call
			recordTempVar(3, sf("%s >= %s", tmp[1], tmp[2]), 0, 7, 0, 46, ind1), // full condition
		}, ""),
		sf("while %s(test1, test2, get_test3, test4):\n", tmp[0]), // Loop header with converted condition
		recordGet("print", 1, 4, 1, 9, ind1),
		recordFunc(4, "print", "'Processing!'", 1, 4, 1, 24, ind1), // print call
	})

	// One-liner
	code = tu.GenerateCode([]string{"class cls:", "+", "while needed: provide()"})
	cc = NewConverter("root", "file.py", tempDir, "--while--", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 3)
	tu.AssertStringsIn(t, out, []string{
		// Temp func is defined in the global scope because it is called from a top class scope.
		recordTempFunc(1, "needed", "needed", []string{recordGet("needed", 1, 10, 1, 16, ind1)}, ""),
		sf("%s = scope_id_%s", tmp[0], cc.id), "class cls:\n",
		recordEvent("while", 1, 4, 1, 16, ind1),
		sf("%swhile %s(needed):\n", ind1, tmp[1]),
		recordGet("provide", 1, 18, 1, 25, ind2), recordFunc(2, "provide", "", 1, 18, 1, 27, ind2),
	})
}

func TestWith(t *testing.T) {
	tempDir := tu.TestSetup(t)

	for _, isAsync := range [2]bool{false, true} {

		var asyncStr string
		if !isAsync {
			// Regular function
			asyncStr = ""
		} else {
			// Async function
			asyncStr = "async "
		}
		shift := len(asyncStr)

		code = tu.GenerateCode([]string{asyncStr + "with my_func(var1) as handle:", "+", "handle.do(123)"})
		cc = NewConverter("root", "file.py", tempDir, "--with--", true, false)
		out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
		tmp = cc.tempVars
		tu.AssertEqual(t, len(tmp), 3)
		tu.AssertStringsIn(t, out, []string{
			recordEvent("with", 0, 0, 0, 28+shift, ""),
			recordGet("my_func", 0, 5+shift, 0, 12+shift, ""), recordGet("var1", 0, 13+shift, 0, 17+shift, ""),
			recordFunc(0, "my_func", "var1", 0, 5+shift, 0, 18+shift, ""), // Context expression
			recordSet(0, 22+shift, 0, 28+shift, ""),                       // Set operation on the target
			sf("%swith %s as handle:\n", asyncStr, tmp[0]),
			recordGet("handle", 1, 4, 1, 10, ind1), recordTempVar(1, "handle.do", 1, 4, 1, 13, ind1),
			recordFunc(2, tmp[1], "123", 1, 4, 1, 18, ind1), ind1 + tmp[2],
		})

		// Multiple contexts expressions, some complex.
		// Run with and without parentheses around the contexts.

		for _, parens := range [2]bool{false, true} {
			var left, right string
			var pShift = shift
			withEnd := 54 + shift
			if parens {
				left = "("
				right = ")"
				pShift += 1
				withEnd += 2
			}

			code = tu.GenerateCode([]string{asyncStr +
				sf("with %smanager1 as m[1][1], manager2, obj.manager3 as m3%s: await manage()", left, right)})
			cc = NewConverter("root", "file.py", tempDir, "--with--", true, false)
			out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
			tmp = cc.tempVars
			tu.AssertEqual(t, len(tmp), 4)
			tu.AssertEqual(t, strings.Count(out, "'set'"), 2) // m[1][1], m3
			tu.AssertStringsIn(t, out, []string{
				recordEvent("with", 0, 0, 0, withEnd, ""),
				recordGet("manager1", 0, 5+pShift, 0, 13+pShift, ""),
				recordGet("m", 0, 17+pShift, 0, 18+pShift, ""),
				recordTempVar(0, "m[1]", 0, 17+pShift, 0, 21+pShift, ""),
				recordSet(0, 17+pShift, 0, 24+pShift, ""),
				recordGet("manager2", 0, 26+pShift, 0, 34+pShift, ""),
				recordGet("obj", 0, 36+pShift, 0, 39+pShift, ""),
				recordTempVar(1, "obj.manager3", 0, 36+pShift, 0, 48+pShift, ""),
				recordSet(0, 52+pShift, 0, 54+pShift, ""),
				sf("%swith manager1 as %s[1], manager2, %s as m3:\n", asyncStr, tmp[0], tmp[1]),
				recordGet("manage", 0, withEnd+8, 0, withEnd+14, ind1),
				recordFunc(2, "manage", "", 0, withEnd+8, 0, withEnd+16, ind1),
				recordTempVar(3, "await "+tmp[2], 0, withEnd+2, 0, withEnd+16, ind1), ind1 + tmp[3],
			})
		}

		// Expression with parentheses
		cc = NewConverter("root", "file.py", tempDir, "_with_", true, false)
		code = tu.GenerateCode([]string{asyncStr + "with (parens_obj).attr:", "+", "go()"})
		out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
		tmp = cc.tempVars
		tu.AssertEqual(t, len(tmp), 2)
		tu.AssertStringsIn(t, out, []string{
			recordEvent("with", 0, 0, 0, 22+shift, ""),
			recordGet("parens_obj", 0, 5+shift, 0, 17+shift, ""),
			recordTempVar(0, "parens_obj.attr", 0, 5+shift, 0, 22+shift, ""),
			sf("%swith %s:\n", asyncStr, tmp[0]),
			recordGet("go", 1, 4, 1, 6, ind1),
			recordFunc(1, "go", "", 1, 4, 1, 8, ind1), sf("%s%s\n", ind1, tmp[1]),
		})

	} // async false/true
}

func TestFunctionCall(t *testing.T) {
	tempDir := tu.TestSetup(t)

	code = tu.GenerateCode([]string{"result = func  ()"})
	cc = NewConverter("root", "file.py", tempDir, "_x_call_x_", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tu.AssertEqual(t, len(cc.tempVars), 1)
	tu.AssertStringsIn(t, out, []string{
		recordGet("func", 0, 9, 0, 13, ""),
		recordFunc(0, "func", "", 0, 9, 0, 17, ""),
		"result = " + cc.tempVars[0], recordSet(0, 0, 0, 6, ""),
	})

	// With keywords
	code = tu.GenerateCode([]string{"a(b, c=d)"})
	cc = NewConverter("root", "file.py", tempDir, "_x_call_x_", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tu.AssertEqual(t, len(cc.tempVars), 1)
	tu.AssertStringsIn(t, out, []string{
		recordGet("a", 0, 0, 0, 1, ""),
		recordGet("b", 0, 2, 0, 3, ""),
		recordGet("d", 0, 7, 0, 8, ""),
		recordFunc(0, "a", "b, c=d", 0, 0, 0, 9, ""),
	})

	// Nested functions
	code = tu.GenerateCode([]string{"# comment", "", "first(second(third(arg)))"})
	cc = NewConverter("root", "file.py", tempDir, "_x_call_x_", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 3)
	tu.AssertStringsIn(t, out, []string{
		recordGet("first", 2, 0, 2, 5, ""),
		recordGet("second", 2, 6, 2, 12, ""),
		recordGet("third", 2, 13, 2, 18, ""),
		recordGet("arg", 2, 19, 2, 22, ""),
		recordFunc(0, "third", "arg", 2, 13, 2, 23, ""),  // Innermost function call
		recordFunc(1, "second", tmp[0], 2, 6, 2, 24, ""), // 2nd call
		recordFunc(2, "first", tmp[1], 2, 0, 2, 25, ""),  // Outer call
	})

	// Complex expression calling a function that returns a function reference.
	code = tu.GenerateCode([]string{"result = obj.get_func((x))(y)"})
	cc = NewConverter("root", "file.py", tempDir, "_x_call_x_", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(cc.tempVars), 3)
	tu.AssertStringsIn(t, out, []string{
		recordGet("obj", 0, 9, 0, 12, ""), recordTempVar(0, "obj.get_func", 0, 9, 0, 21, ""), // get_func reference
		recordGet("x", 0, 22, 0, 25, ""),
		recordFunc(1, tmp[0], "x", 0, 9, 0, 26, ""), // Function call to get the final function reference
		recordGet("y", 0, 27, 0, 28, ""),
		recordFunc(2, tmp[1], "y", 0, 9, 0, 29, ""),            // Final function call
		sf("result = %s\n", tmp[2]), recordSet(0, 0, 0, 6, ""), // Final result
	})

	// Wrapping parentheses inside call.
	code = tu.GenerateCode([]string{"func(( ( ~arg)", ") )"})
	cc = NewConverter("root", "file.py", tempDir, "_x_call_x_", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(cc.tempVars), 2)
	tu.AssertStringsIn(t, out, []string{
		recordGet("func", 0, 0, 0, 4, ""),
		recordGet("arg", 0, 10, 0, 13, ""),
		recordTempVar(0, "~arg", 0, 5, 1, 1, ""), // function call parentheses not included in unary op coordinates
		recordFunc(1, "func", tmp[0], 0, 0, 1, 3, ""), tmp[1] + "\n",
	})

	// vararg and kwargs
	code = tu.GenerateCode([]string{
		"def arg_func(self,  *arg ) :", "+", "another_func(*arg)", "-",
		"def kw_func(self, **kwargs):", "+", "another_func(**kwargs)", "-",
	})
	cc = NewConverter("root", "file.py", tempDir, "_x_call_x_", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(cc.tempVars), 2)
	tu.AssertStringsIn(t, out, []string{
		"def arg_func(self, *arg):\n", getScope(ind1),
		recordGet("arg", 1, 18, 1, 21, ind1), recordFunc(0, "another_func", "*arg", 1, 4, 1, 22, ind1),
		recordFuncDef(0, 0, 0, 26, ""),
		"def kw_func(self, **kwargs):\n", getScope(ind1),
		recordGet("kwargs", 3, 19, 3, 25, ind1), recordFunc(1, "another_func", "**kwargs", 3, 4, 3, 26, ind1),
		recordFuncDef(2, 0, 2, 27, ""),
	})

	// Single arguments (to check that they don't "eat" the function parentheses).
	code = tu.GenerateCode([]string{
		"bool_func(False)", "bool_func(( True))", "run((yield from me))",
	})
	cc = NewConverter("root", "file.py", tempDir, "_x_call_x_", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(cc.tempVars), 3)
	tu.AssertStringsIn(t, out, []string{
		recordGet("bool_func", 0, 0, 0, 9, ""), recordFunc(0, "bool_func", "False", 0, 0, 0, 16, ""),
		recordGet("bool_func", 1, 0, 1, 9, ""), recordFunc(1, "bool_func", "True", 1, 0, 1, 18, ""),
		recordGet("run", 2, 0, 2, 3, ""),
		recordGet("me", 2, 16, 2, 18, ""), recordEvent("yield", 2, 4, 2, 19, ""),
		recordFunc(2, "run", "(yield from me)", 2, 0, 2, 20, ""),
	})

	// With non-ASCII names and arguments.
	code = tu.GenerateCode([]string{
		"fôö = my_fúnc(â, ß= '㒨 𣔕૩')",
	})
	cc = NewConverter("root", "file.py", tempDir, "_x_call_x_", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(cc.tempVars), 1)
	tu.AssertStringsIn(t, out, []string{
		recordGet("my_fúnc", 0, 6, 0, 13, ""),
		recordGet("â", 0, 14, 0, 15, ""),
		recordFunc(0, "my_fúnc", "â, ß='㒨 𣔕૩'", 0, 6, 0, 27, ""),
		sf("fôö = %s\n", tmp[0]), recordSet(0, 0, 0, 3, ""),
	})
}

func TestYield(t *testing.T) {
	tempDir := tu.TestSetup(t)

	code = tu.GenerateCode([]string{
		"return (yield from range(*args))"})
	cc = NewConverter("root", "file.py", tempDir, "--if--", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 1)
	tu.AssertStringsIn(t, out, []string{
		recordGet("range", 0, 19, 0, 24, ""), recordGet("args", 0, 26, 0, 30, ""),
		recordFunc(0, "range", "*args", 0, 19, 0, 31, ""),
		recordEvent("yield", 0, 7, 0, 32, ""),
		recordEvent("return", 0, 0, 0, 32, ""), sf("return (yield from %s)\n", tmp[0]),
	})
}

func TestIf(t *testing.T) {
	tempDir := tu.TestSetup(t)

	code = tu.GenerateCode([]string{"if x == ~y:", "+", "break", "-", "else:", "+", "run(42)", "-", "pass"})
	cc = NewConverter("root", "file.py", tempDir, "--if--", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 3)
	tu.AssertStringsIn(t, out, []string{
		recordEvent("if", 0, 0, 0, 10, ""),
		recordGet("x", 0, 3, 0, 4, ""), recordGet("y", 0, 9, 0, 10, ""),
		recordTempVar(0, "~y", 0, 8, 0, 10, ""),
		recordTempVar(1, "x == "+tmp[0], 0, 3, 0, 10, ""),        // Process condition
		sf("if %s:", tmp[1]),                                     // Condition
		recordEvent("break", 1, 4, 1, 9, ind1), ind1 + "break\n", // Body
		"else:\n", recordEvent("else", 2, 0, 2, 4, ind1),
		recordGet("run", 3, 4, 3, 7, ind1),
		recordFunc(2, "run", "42", 3, 4, 3, 11, ind1), // Else
		recordEvent("pass", 4, 0, 4, 4, ""),
	})

	// One-liner if and else.
	code = tu.GenerateCode([]string{"if condition: x=1; do_1()", "else: do_2()"})
	cc = NewConverter("root", "file.py", tempDir, "--if--", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 2)
	tu.AssertStringsIn(t, out, []string{
		recordEvent("if", 0, 0, 0, 12, ""),
		recordGet("condition", 0, 3, 0, 12, ""), "if condition:\n",
		ind1 + "x = 1\n", recordSet(0, 14, 0, 15, ind1),
		recordGet("do_1", 0, 19, 0, 23, ind1),
		recordFunc(0, "do_1", "", 0, 19, 0, 25, ind1),
		"else:\n", recordEvent("else", 1, 0, 1, 4, ind1),
		recordGet("do_2", 1, 6, 1, 10, ind1),
		recordFunc(1, "do_2", "", 1, 6, 1, 12, ind1),
	})

	// Elifs
	code = tu.GenerateCode([]string{"if c1:", "+", "var = 1", "-", "elif c2:", "+", "var = 2", "-",
		"else:", "+", "var = -1"})
	cc = NewConverter("root", "file.py", tempDir, "--if--", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tu.AssertEqual(t, len(cc.tempVars), 0)
	tu.AssertStringsIn(t, out, []string{
		recordEvent("if", 0, 0, 0, 5, ""),
		recordGet("c1", 0, 3, 0, 5, ""), "if c1:\n",
		ind1 + "var = 1\n", recordSet(1, 4, 1, 7, ind1),
		"else:\n", recordEvent("else", 2, 0, 2, 4, ind1),
		recordEvent("if", 2, 0, 2, 7, ind1),
		recordGet("c2", 2, 5, 2, 7, ind1), ind1 + "if c2:\n",
		ind2 + "var = 2\n", recordSet(3, 4, 3, 7, ind2),
		ind1 + "else:\n", recordEvent("else", 4, 0, 4, 4, ind2),
		ind2 + "var = (-1)", recordSet(5, 4, 5, 7, ind2),
	})

}

func TestIfExp(t *testing.T) {
	tempDir := tu.TestSetup(t)

	code = tu.GenerateCode([]string{"result = x if get_x else 0"})
	cc = NewConverter("root", "file.py", tempDir, "--inline-if--", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 3)
	tu.AssertStringsIn(t, out, []string{
		recordGet("get_x", 0, 14, 0, 19, ""),
		recordTempFunc(0, "x", "x", []string{recordGet("x", 0, 9, 0, 10, ind1)}, ""), // true
		recordTempFunc(1, "", "0", []string{}, ""),                                   // false
		recordTempVar(2, sf("%s(x) if get_x else %s()", tmp[0], tmp[1]), 0, 9, 0, 26, ""),
		"result = " + tmp[2], recordSet(0, 0, 0, 6, ""),
	})

	code = tu.GenerateCode([]string{"(process_true() if is_true() else process_false())"})
	cc = NewConverter("root", "file.py", tempDir, "--inline-if--", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 6)
	tu.AssertStringsIn(t, out, []string{
		recordGet("is_true", 0, 19, 0, 26, ""),
		recordFunc(0, "is_true", "", 0, 19, 0, 28, ""), // Function call for condition
		recordTempFunc(1, "process_true", tmp[2], []string{ // true
			recordGet("process_true", 0, 1, 0, 13, ind1),
			recordFunc(2, "process_true", "", 0, 1, 0, 15, ind1),
		}, ""),
		recordTempFunc(3, "process_false", tmp[4], []string{ // false
			recordGet("process_false", 0, 34, 0, 47, ind1),
			recordFunc(4, "process_false", "", 0, 34, 0, 49, ind1),
		}, ""),
		recordTempVar(5, sf("%s(process_true) if %s else %s(process_false)", tmp[1], tmp[0], tmp[3]), 0, 0, 0, 50, ""),
		tmp[5] + "\n",
	})
}

func TestMatch(t *testing.T) {
	tempDir := tu.TestSetup(t)

	code = tu.GenerateCode([]string{
		"if True:", "+", "match data[0]:", "+",
		"case obj.attr as const:", "+", "pass", "-", // case 1
		"case simple as s:", "+", "print(s)", "-", // case 2
		"case [(my_type   ,5), float() ] as z:", "+", "print('int + float')", "-", // case 3
		"case [x, (y, obj.z)] if condition:", "+", "data = []", "-", // case 4
		"case {'status': status_cls() as st, keys.key: payload} as d if is_dict():", "+", "pay(st)", "-", //case 5
		"case MyClass(kw=value): ", "+", "flush(kw, value)", "-", // case 6
		"case True:", "+", "styles = {}", "-", // case 7
		"case None:", "+", "pass", "-", // case 8
		"case '''my_string''':", "+", "break", "-", // case 9
		"case _:", "+", "raise", "-", // default
		"-", "break", "-", "pass",
	})
	cc = NewConverter("root", "file.py", tempDir, "-match-", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 17)
	tu.AssertStringsIn(t, out, []string{

		recordGet("data", 1, 10, 1, 14, ind1),
		recordTempVar(0, "data[0]", 1, 10, 1, 17, ind1), // Match subject
		recordTempAttr(1, tmp[2], []string{ // case 1 pattern
			recordGet("obj", 2, 13, 2, 16, ind3), recordTempVar(2, "obj.attr", 2, 13, 2, 21, ind3)}, ind1),
		recordTempAttr(3, "float", []string{recordGet("float", 6, 30, 6, 35, ind3)}, ind1), // case 3 pattern
		recordTempAttr(4, tmp[5], []string{ // case 4 pattern
			recordGet("obj", 8, 21, 8, 24, ind3), recordTempVar(5, "obj.z", 8, 21, 8, 26, ind3)}, ind1),
		recordTempFunc(6, "condition", "condition", []string{
			recordGet("condition", 8, 32, 8, 41, ind2)}, ind1), // case 4 guard
		recordTempAttr(7, "status_cls", []string{recordGet("status_cls", 10, 24, 10, 34, ind3)}, ind1), // case 5 pattern 1 value
		recordTempAttr(8, tmp[9], []string{ // case 5 pattern 2 key
			recordGet("keys", 10, 44, 10, 48, ind3), recordTempVar(9, "keys.key", 10, 44, 10, 52, ind3)}, ind1),
		recordTempFunc(10, "is_dict", tmp[11], []string{ // case 5 guard
			recordGet("is_dict", 10, 71, 10, 78, ind2), recordFunc(11, "is_dict", "", 10, 71, 10, 80, ind2)}, ind1),
		recordTempAttr(12, "MyClass", []string{ // case 6 pattern
			recordGet("MyClass", 12, 13, 12, 20, ind3)}, ind1),

		sf("%smatch %s:\n", ind1, tmp[0]),                    // subject
		sf("%scase %s.%s as const:\n", ind2, tmp[1], tmp[1]), // case 1
		recordEvent("pass", 3, 12, 3, 16, ind3), ind3 + "pass\n",
		ind2 + "case simple as s:\n", // case 2
		recordGet("print", 5, 12, 5, 17, ind3), recordGet("s", 5, 18, 5, 19, ind3),
		recordFunc(13, "print", "s", 5, 12, 5, 20, ind3),
		sf("%scase [[my_type, 5], %s.%s()] as z:\n", ind2, tmp[3], tmp[3]), // case 3
		recordGet("print", 7, 12, 7, 17, ind3), recordFunc(14, "print", "'int + float'", 7, 12, 7, 32, ind3),
		sf("%scase [x, [y, %s.%s]] if %s(condition):\n", ind2, tmp[4], tmp[4], tmp[6]), // case 4
		ind3 + "data = []\n", recordSet(9, 12, 9, 16, ind3),
		sf("%scase {'status': %s.%s() as st, %s.%s: payload} as d if %s(is_dict):\n",
			ind2, tmp[7], tmp[7], tmp[8], tmp[8], tmp[10]), // case 5
		recordGet("pay", 11, 12, 11, 15, ind3), recordGet("st", 11, 16, 11, 18, ind3),
		recordFunc(15, "pay", "st", 11, 12, 11, 19, ind3),
		sf("%scase %s.%s(kw=value):\n", ind2, tmp[12], tmp[12]), // case 6
		recordGet("flush", 13, 12, 13, 17, ind3),
		recordGet("kw", 13, 18, 13, 20, ind3), recordGet("value", 13, 22, 13, 27, ind3),
		recordFunc(16, "flush", "kw, value", 13, 12, 13, 28, ind3),
		sf("%scase True:\n", ind2), recordSet(15, 12, 15, 18, ind3), // case 7
		sf("%scase None:\n", ind2), // case 8
		recordEvent("pass", 17, 12, 17, 16, ind3), ind3 + "pass\n",
		sf("%scase '''my_string''':\n", ind2), // case 9
		recordEvent("break", 19, 12, 19, 17, ind3), ind3 + "break\n",
		ind2 + "case _:\n", // default case
		recordEvent("raise", 21, 12, 21, 17, ind3), ind3 + "raise\n",
		recordEvent("break", 22, 4, 22, 9, ind1), ind1 + "break\n", // Just checking indentation
		recordEvent("pass", 23, 0, 23, 4, ""), "pass\n",
	})
}

func TestTryExcept(t *testing.T) {
	tempDir := tu.TestSetup(t)

	code = tu.GenerateCode([]string{"try:", "+", "run()", "-", "except:", "+", "handle_error()", "-", "pass"})
	cc = NewConverter("root", "file.py", tempDir, "-try-except-", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 2) // 1 for block conversion, 2 for functions
	tu.AssertStringsIn(t, out, []string{
		"try:\n", recordEvent("try", 0, 0, 0, 3, ind1),
		recordGet("run", 1, 4, 1, 7, ind1), recordFunc(0, "run", "", 1, 4, 1, 9, ind1),
		"except:\n", recordEvent("except", 2, 0, 2, 6, ind1),
		recordGet("handle_error", 3, 4, 3, 16, ind1),
		recordFunc(1, "handle_error", "", 3, 4, 3, 18, ind1), recordEvent("pass", 4, 0, 4, 4, ""), "pass\n",
	})

	// With else and finally block and complex expressions for types.
	code = tu.GenerateCode([]string{
		"if try_catch:", "+",
		"try:", "+", "run()", "-",
		"except type1:", "+", "ty = 1", "process(ty)", "-",
		"except get_type(2) as ty:", "+", "process(ty)", "-",
		"except:", "+", "ty = 0", "-",
		"else:", "+", "block.result = 'good!'", "-",
		"finally:", "+", "block.result = 'finally!'", "always()", "-",
		"# Done with try-except", "break", "-",
		"# Done with if", "continue",
	})
	cc = NewConverter("root", "file.py", tempDir, "-try-except-", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 7)
	tu.AssertStringsIn(t, out, []string{
		recordGet("try_catch", 0, 3, 0, 12, ""), "if try_catch:\n",
		recordTempFunc(0, "type1", "type1", []string{recordGet("type1", 3, 11, 3, 16, ind2)}, ind1), // Temp func for type1
		recordTempFunc(1, "get_type", tmp[2], []string{recordGet("get_type", 6, 11, 6, 19, ind2),
			recordFunc(2, "get_type", "2", 6, 11, 6, 22, ind2)}, ind1), // Temp func for get_type(2)
		ind1 + "try:\n", recordEvent("try", 1, 4, 1, 7, ind2),
		recordGet("run", 2, 8, 2, 11, ind2),
		recordFunc(3, "run", "", 2, 8, 2, 13, ind2),                                         // try block
		sf("%sexcept %s(type1):\n", ind1, tmp[0]), recordEvent("except", 3, 4, 3, 16, ind2), // converted except type1
		recordSet(4, 8, 4, 10, ind2), recordGet("process", 5, 8, 5, 15, ind2), // type 1 body
		recordGet("ty", 5, 16, 5, 18, ind2), recordFunc(4, "process", "ty", 5, 8, 5, 19, ind2),
		sf("%sexcept %s(get_type) as ty:\n", ind1, tmp[1]), recordEvent("except", 6, 4, 6, 28, ind2), // converted except get_type(2)
		recordSet(6, 26, 6, 28, ind2),                                                // type 2 name binding
		recordGet("process", 7, 8, 7, 15, ind2), recordGet("ty", 7, 16, 7, 18, ind2), // type 2 body
		recordFunc(5, "process", "ty", 7, 8, 7, 19, ind2),
		ind1 + "except:\n", recordEvent("except", 8, 4, 8, 10, ind2), // General except
		ind2 + "ty = 0\n", recordSet(9, 8, 9, 10, ind2),
		ind1 + "else:\n", recordEvent("else", 10, 4, 10, 8, ind2), // else block
		recordGet("block", 11, 8, 11, 13, ind2),
		ind2 + "block.result = 'good!'\n", recordSet(11, 8, 11, 20, ind2),
		ind1 + "finally:\n", recordEvent("finally", 12, 4, 12, 11, ind2), // finally block
		recordGet("block", 13, 8, 13, 13, ind2),
		ind2 + "block.result = 'finally!'\n", recordSet(13, 8, 13, 20, ind2),
		recordGet("always", 14, 8, 14, 14, ind2), recordFunc(6, "always", "", 14, 8, 14, 16, ind2),
		recordEvent("break", 16, 4, 16, 9, ind1), ind1 + "break\n", // Out of the try-except block
		recordEvent("continue", 18, 0, 18, 8, ""), "continue\n", // Out of the try-except block
	})

	// Starret try-except (catches exception groups).
	// Same workflow as regular except, just verify that the star is detected.
	code = tu.GenerateCode([]string{
		"try:", "+", "raise e", "-",
		"except* type1 as ty1:", "+", "ty = 1",
	})
	cc = NewConverter("root", "file.py", tempDir, "-try-except-", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tu.AssertStringsIn(t, out, []string{"except* temp", recordEvent("except", 2, 0, 2, 20, ind1)})
	tu.AssertStringsNotIn(t, out, []string{"except "})
}

func TestRaise(t *testing.T) {
	tempDir := tu.TestSetup(t)

	code = tu.GenerateCode([]string{"raise get_error(error_code, msg)"})
	cc = NewConverter("root", "file.py", tempDir, "bin-id", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tu.AssertEqual(t, len(cc.tempVars), 1)
	tu.AssertStringsIn(t, out, []string{
		recordGet("get_error", 0, 6, 0, 15, ""),
		recordGet("error_code", 0, 16, 0, 26, ""), recordGet("msg", 0, 28, 0, 31, ""),
		recordFunc(0, "get_error", "error_code, msg", 0, 6, 0, 32, ""),
		recordEvent("raise", 0, 0, 0, 32, ""), sf("raise %s\n", cc.tempVars[0]),
	})

	code = tu.GenerateCode([]string{"if wrong:", "+", "raise exc_obj from errors[i]"})
	cc = NewConverter("root", "file.py", tempDir, "bin-id", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tu.AssertEqual(t, len(cc.tempVars), 1)
	tu.AssertStringsIn(t, out, []string{
		recordGet("wrong", 0, 3, 0, 8, ""), "if wrong:\n",
		recordGet("exc_obj", 1, 10, 1, 17, ind1), // exception
		recordGet("errors", 1, 23, 1, 29, ind1), recordGet("i", 1, 30, 1, 31, ind1),
		recordTempVar(0, "errors[i]", 1, 23, 1, 32, ind1), // cause
		recordEvent("raise", 1, 4, 1, 32, ind1), sf("%sraise exc_obj from %s\n", ind1, cc.tempVars[0]),
	})
}

func TestDelete(t *testing.T) {
	tempDir := tu.TestSetup(t)

	code = tu.GenerateCode([]string{"del get_element_to_delete(data.indices)[(i+1)]"})
	cc = NewConverter("root", "file.py", tempDir, "bin-id", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 3)
	tu.AssertStringsIn(t, out, []string{
		recordGet("get_element_to_delete", 0, 4, 0, 25, ""),
		recordGet("data", 0, 26, 0, 30, ""),
		recordTempVar(0, "data.indices", 0, 26, 0, 38, ""),
		recordFunc(1, "get_element_to_delete", tmp[0], 0, 4, 0, 39, ""),
		recordGet("i", 0, 41, 0, 42, ""), recordTempVar(2, "i + 1", 0, 40, 0, 45, ""),
		sf("del %s[%s]\n", tmp[1], tmp[2]),
		recordEvent("del", 0, 0, 0, 46, ""),
	})
}

func TestAssert(t *testing.T) {
	tempDir := tu.TestSetup(t)

	code = tu.GenerateCode([]string{"assert is_ok"})
	cc = NewConverter("root", "file.py", tempDir, "-assert-", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tu.AssertEqual(t, len(cc.tempVars), 0)
	tu.AssertStringsIn(t, out, []string{
		recordGet("is_ok", 0, 7, 0, 12, ""),
		recordEvent("assert", 0, 0, 0, 12, ""),
		"assert is_ok\n",
	})

	code = tu.GenerateCode([]string{"assert a or b, get_message(c)"})
	cc = NewConverter("root", "file.py", tempDir, "-assert-", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 5)
	tu.AssertStringsIn(t, out, []string{
		recordTempFunc(0, "get_message, c", tmp[1], []string{
			recordGet("get_message", 0, 15, 0, 26, ind1), recordGet("c", 0, 27, 0, 28, ind1),
			recordFunc(1, "get_message", "c", 0, 15, 0, 29, ind1)}, ""),
		recordGet("a", 0, 7, 0, 8, ""), tmp[2] + " = [0, 8]",
		recordTempFuncWithEndPos(3, "b", "b", []string{
			recordGet("b", 0, 12, 0, 13, ind1)}, 0, 13, ""), // temp func for BoolOp
		sf("%s = a or %s(b, %s)", tmp[4], tmp[3], tmp[2]),
		sf("%s.record_event('get', loc=('%s', 0, 7, %s[0], %s[1]), include_value=True, value=%s)\n",
			cc.recorder, cc.filename, tmp[2], tmp[2], tmp[4]),
		recordEvent("assert", 0, 0, 0, 29, ""),
		sf("assert %s, %s(get_message, c)\n", tmp[4], tmp[0]),
	})
}

func TestBinOp(t *testing.T) {
	tempDir := tu.TestSetup(t)

	code = tu.GenerateCode([]string{"(12+   15j)", "14 // 4", "x << y >> z"})
	cc = NewConverter("root", "file.py", tempDir, "bin-id", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 4)
	tu.AssertStringsIn(t, out, []string{
		recordTempVar(0, "12 + 15j", 0, 0, 0, 11, ""), tmp[0] + "\n",
		recordTempVar(1, "14 // 4", 1, 0, 1, 7, ""),
		recordGet("x", 2, 0, 2, 1, ""), recordGet("y", 2, 5, 2, 6, ""),
		recordTempVar(2, "x << y", 2, 0, 2, 6, ""),
		recordGet("z", 2, 10, 2, 11, ""), recordTempVar(3, tmp[2]+" >> z", 2, 0, 2, 11, ""),
		tmp[3] + "\n",
	})

	// Check that order is preserved.
	code = tu.GenerateCode([]string{"v1 - (v2 - v3) * (v4 @ v5)"})
	cc = NewConverter("root", "file.py", tempDir, "binbinbin", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 4)
	tu.AssertStringsIn(t, out, []string{
		recordGet("v1", 0, 0, 0, 2, ""),
		recordGet("v2", 0, 6, 0, 8, ""), recordGet("v3", 0, 11, 0, 13, ""),
		recordTempVar(0, "v2 - v3", 0, 5, 0, 14, ""), // 1st parentheses
		recordGet("v4", 0, 18, 0, 20, ""), recordGet("v5", 0, 23, 0, 25, ""),
		recordTempVar(1, "v4 @ v5", 0, 17, 0, 26, ""),                           // 2st parentheses
		recordTempVar(2, sf("%s * %s", tmp[0], tmp[1]), 0, 5, 0, 26, ""),        // Multiplication
		recordTempVar(3, sf("v1 - %s", tmp[2]), 0, 0, 0, 26, ""), tmp[3] + "\n", // Final subtraction
	})
}

func TestCompare(t *testing.T) {

	tempDir := tu.TestSetup(t)

	code = tu.GenerateCode([]string{"abc == def"})
	cc = NewConverter("root", "file.py", tempDir, "compare-id", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 1)
	tu.AssertStringsIn(t, out, []string{
		recordGet("abc", 0, 0, 0, 3, ""), recordGet("def", 0, 7, 0, 10, ""),
		recordTempVar(0, "abc == def", 0, 0, 0, 10, ""), tmp[0] + "\n",
	})

	code = tu.GenerateCode([]string{"# comment", "a < b.attr == (c) >= d"})
	cc = NewConverter("root", "file.py", tempDir, "compare-id", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 5)
	tu.AssertStringsIn(t, out, []string{
		recordGet("a", 1, 0, 1, 1, ""), recordGet("b", 1, 4, 1, 5, ""), // 1st expression always evaluates
		recordTempVar(0, "b.attr", 1, 4, 1, 10, ""), // 2nd expression always evaluates
		tmp[1] + " = [1, 10]\n",                     // Tracker for end of last evaluated expression
		recordTempFuncWithEndPos(2, "c", "c", []string{
			recordGet("c", 1, 14, 1, 17, ind1)}, 1, 17, ""), // 3rd expression evaluated inside a function calls
		recordTempFuncWithEndPos(3, "d", "d", []string{
			recordGet("d", 1, 21, 1, 22, ind1)}, 1, 22, ""), // 4th expression evaluated inside a function calls
		sf("%s = a < %s == %s(c, %s) >= %s(d, %s)\n", tmp[4], tmp[0], tmp[2], tmp[1], tmp[3], tmp[1]), // Converted compare expression
		sf("%s.record_event('get', loc=('%s', 1, 0, %s[0], %s[1]), include_value=True, value=%s)\n", // get event for evaluated part
			cc.recorder, cc.filename, tmp[1], tmp[1], tmp[4]),
	})
}

func TestBoolOp(t *testing.T) {

	tempDir := tu.TestSetup(t)

	code = tu.GenerateCode([]string{"a or (b) or c.d"})
	cc = NewConverter("root", "file.py", tempDir, "boolbool", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 5)
	tu.AssertStringsIn(t, out, []string{
		recordGet("a", 0, 0, 0, 1, ""), // a is always evaluated
		tmp[0] + " = [0, 1]\n",         // temp var keeping the end position of the evaluated portion
		recordTempFuncWithEndPos(1, "b", "b", []string{
			recordGet("b", 0, 5, 0, 8, ind1)}, 0, 8, ""), // b is evaluated only if a is false
		recordTempFuncWithEndPos(2, "c", tmp[3], // c.d is evaluated only if (a or b) is false
			[]string{recordGet("c", 0, 12, 0, 13, ind1), recordTempVarNoGet(3, "c.d", ind1),
				recordGet(tmp[3], 0, 12, 0, 15, ind1)}, 0, 15, ""),
		sf("%s = a or %s(b, %s) or %s(c, %s)\n", tmp[4], tmp[1], tmp[0], tmp[2], tmp[0]), // Converted boolean expression
		sf("%s.record_event('get', loc=('%s', 0, 0, %s[0], %s[1]), include_value=True, value=%s)\n", // get event for evaluated part
			cc.recorder, cc.filename, tmp[0], tmp[0], tmp[4]),
		tmp[4],
	})
}

func TestUnaryOp(t *testing.T) {

	tempDir := tu.TestSetup(t)

	code = tu.GenerateCode([]string{"-10", "+10", "-x", "(-(x))", "+x", "not valid", "~bits"})
	cc = NewConverter("root", "file.py", tempDir, "_unary_", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 5)

	// No events for the first two elements (numeric constants),
	// and parentheses should not be included in the unparsed code.
	tu.AssertStringsNotIn(t, out, []string{"file.py', 0", "file.py', 1", "(-x)"})

	tu.AssertStringsIn(t, out, []string{
		recordGet("x", 2, 1, 2, 2, ""), recordTempVar(0, "-x", 2, 0, 2, 2, ""), tmp[0],
		recordGet("x", 3, 2, 3, 5, ""), recordTempVar(1, "-x", 3, 0, 3, 6, ""), tmp[1],
		recordGet("x", 4, 1, 4, 2, ""), recordTempVar(2, "+x", 4, 0, 4, 2, ""), tmp[2],
		recordGet("valid", 5, 4, 5, 9, ""),
		recordTempVar(3, "not valid", 5, 0, 5, 9, ""), tmp[3],
		recordGet("bits", 6, 1, 6, 5, ""),
		recordTempVar(4, "~bits", 6, 0, 6, 5, ""), tmp[4],
	})

	// in parentheses: must be preserved if it's a constant.
	code = tu.GenerateCode([]string{"pow = (-1) ** n", "~12"})
	cc = NewConverter("root", "file.py", tempDir, "_unary_", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 1)
	tu.AssertStringsIn(t, out, []string{
		recordGet("n", 0, 14, 0, 15, ""), recordTempVar(0, "(-1) ** n", 0, 6, 0, 15, ""),
		"pow = " + tmp[0], recordSet(0, 0, 0, 3, ""),
		"(~12)\n",
	})
}

func TestAttribute(t *testing.T) {
	// Object attribute

	tempDir := tu.TestSetup(t)

	cc = NewConverter("root", "file.py", tempDir, "attr-id", true, false)
	code = tu.GenerateCode([]string{"obj.attr"})
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 1)
	tu.AssertStringsIn(t, out, []string{
		recordGet("obj", 0, 0, 0, 3, ""), recordTempVar(0, "obj.attr", 0, 0, 0, 8, ""),
	})

	// Nested attribute
	cc = NewConverter("root", "file.py", tempDir, "attr-id", true, false)
	code = tu.GenerateCode([]string{"# comment", "level1.level2.level3"})
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 2)
	tu.AssertStringsIn(t, out, []string{
		recordGet("level1", 1, 0, 1, 6, ""),
		recordTempVar(0, "level1.level2", 1, 0, 1, 13, ""),
		recordTempVar(1, tmp[0]+".level3", 1, 0, 1, 20, ""), tmp[1] + "\n",
	})

	// Attribute combined with a subscript.
	cc = NewConverter("root", "file.py", tempDir, "attr-id", true, false)
	code = tu.GenerateCode([]string{"obj_array[index].attr"})
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 2)
	tu.AssertStringsIn(t, out, []string{
		recordGet("obj_array", 0, 0, 0, 9, ""),
		recordTempVar(0, "obj_array[index]", 0, 0, 0, 16, ""),
		recordTempVar(1, sf("%s.attr", tmp[0]), 0, 0, 0, 21, ""), tmp[1] + "\n",
	})

	// Object returned from a function.
	cc = NewConverter("root", "file.py", tempDir, "etubirtta", true, false)
	code = tu.GenerateCode([]string{"parent_obj.get_child_obj().the_attribute"})
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 3)
	tu.AssertStringsIn(t, out, []string{
		recordGet("parent_obj", 0, 0, 0, 10, ""), // parent object reference
		recordTempVar(0, "parent_obj.get_child_obj", 0, 0, 0, 24, ""),
		recordFunc(1, tmp[0], "", 0, 0, 0, 26, ""), // child object reference
		recordTempVar(2, sf("%s.the_attribute", tmp[1]), 0, 0, 0, 40, ""),
		tmp[2] + "\n", // final attribute
	})

	// Object name in parentheses
	cc = NewConverter("root", "file.py", tempDir, "etubirtta", true, false)
	code = tu.GenerateCode([]string{"el = (struct).element"})
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 1)
	tu.AssertStringsIn(t, out, []string{
		recordGet("struct", 0, 5, 0, 13, ""),
		recordTempVar(0, "struct.element", 0, 5, 0, 21, ""),
		sf("el = %s\n", tmp[0]), recordSet(0, 0, 0, 2, ""),
	})

	// With non-ASCII characters
	cc = NewConverter("root", "file.py", tempDir, "etubirtta", true, false)
	code = tu.GenerateCode([]string{"ôbj.àttr"})
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 1)
	tu.AssertStringsIn(t, out, []string{
		recordGet("ôbj", 0, 0, 0, 3, ""),
		recordTempVar(0, "ôbj.àttr", 0, 0, 0, 8, ""), tmp[0] + "\n",
	})

	// With constant object
	cc = NewConverter("root", "file.py", tempDir, "etubirtta", true, false)
	code = tu.GenerateCode([]string{
		"'''abcdefg'''.func",
		"(13).tobytes()",
		"(None).__str__",
	})
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 4)
	tu.AssertStringsIn(t, out, []string{
		recordTempVar(0, "('''abcdefg''').func", 0, 0, 0, 18, ""),
		recordTempVar(1, "(13).tobytes", 1, 0, 1, 12, ""),
		recordFunc(2, tmp[1], "", 1, 0, 1, 14, ""),
		recordTempVar(3, "(None).__str__", 2, 0, 2, 14, ""),
	})
}

func TestSubscript(t *testing.T) {
	// Subscript indexing

	tempDir := tu.TestSetup(t)

	cc = NewConverter("root", "file.py", tempDir, "sub-id", true, false)
	code = tu.GenerateCode([]string{"array[index]"})
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tu.AssertStringsIn(t, out, []string{
		recordGet("array", 0, 0, 0, 5, ""), recordGet("index", 0, 6, 0, 11, ""),
		recordTempVar(0, "array[index]", 0, 0, 0, 12, ""), cc.tempVars[0]})

	// Subscript combined with attributes + BinOp in slice.
	cc = NewConverter("root", "file.py", tempDir, "sub-id", true, false)
	code = tu.GenerateCode([]string{"obj1.array[obj2.index + 1]"})
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 4)
	tu.AssertStringsIn(t, out, []string{
		recordGet("obj1", 0, 0, 0, 4, ""), recordTempVar(0, "obj1.array", 0, 0, 0, 10, ""),
		recordGet("obj2", 0, 11, 0, 15, ""),
		recordTempVar(1, "obj2.index", 0, 11, 0, 21, ""),
		recordTempVar(2, tmp[1]+" + 1", 0, 11, 0, 25, ""),
		recordTempVar(3, sf("%s[%s]", tmp[0], tmp[2]), 0, 0, 0, 26, ""),
		tmp[3] + "\n"})

	// Subscript combined with functions.
	cc = NewConverter("root", "file.py", tempDir, "sub-id", true, false)
	code = tu.GenerateCode([]string{"get_slice()[get_index()]"})
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 3)
	tu.AssertStringsIn(t, out, []string{
		recordGet("get_slice", 0, 0, 0, 9, ""), recordFunc(0, "get_slice", "", 0, 0, 0, 11, ""),
		recordGet("get_index", 0, 12, 0, 21, ""), recordFunc(1, "get_index", "", 0, 12, 0, 23, ""),
		recordTempVar(2, sf("%s[%s]", tmp[0], tmp[1]), 0, 0, 0, 24, ""),
		tmp[2],
	})

	// Nested subscript + multiple elements in slice.
	cc = NewConverter("root", "file.py", tempDir, "sub-id", true, false)
	code = tu.GenerateCode([]string{"array[index1, index2][index3]"})
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 2)
	tu.AssertStringsIn(t, out, []string{
		recordGet("array", 0, 0, 0, 5, ""),
		recordGet("index1", 0, 6, 0, 12, ""), recordGet("index2", 0, 14, 0, 20, ""),
		recordTempVar(0, "array[index1, index2]", 0, 0, 0, 21, ""),
		recordGet("index3", 0, 22, 0, 28, ""),
		recordTempVar(1, sf("%s[index3]", tmp[0]), 0, 0, 0, 29, ""), tmp[1] + "\n",
	})

	// Subscript with slice indexing.
	cc = NewConverter("root", "file.py", tempDir, "sub-id", true, false)
	code = tu.GenerateCode([]string{"array[x:y:z()]"})
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 2)
	tu.AssertStringsIn(t, out, []string{
		recordGet("array", 0, 0, 0, 5, ""),
		recordGet("x", 0, 6, 0, 7, ""),                                             // lower
		recordGet("y", 0, 8, 0, 9, ""),                                             // upper
		recordGet("z", 0, 10, 0, 11, ""), recordFunc(0, "z", "", 0, 10, 0, 13, ""), // step
		recordTempVar(1, sf("array[x:y:%s]", tmp[0]), 0, 0, 0, 14, ""), tmp[1],
	})

	// Tuple of slices.
	cc = NewConverter("root", "file.py", tempDir, "sub-id", true, false)
	code = tu.GenerateCode([]string{"my_slice = lst[a:b:, :c:d, e:  f, :g:, : h ,::i, : :, :]"})
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tu.AssertEqual(t, len(cc.tempVars), 1)
	tu.AssertStringsIn(t, out, []string{
		recordGet("lst", 0, 11, 0, 14, ""),
		recordGet("a", 0, 15, 0, 16, ""), recordGet("b", 0, 17, 0, 18, ""),
		recordGet("c", 0, 22, 0, 23, ""), recordGet("d", 0, 24, 0, 25, ""),
		recordGet("e", 0, 27, 0, 28, ""), recordGet("f", 0, 31, 0, 32, ""),
		recordGet("g", 0, 35, 0, 36, ""), recordGet("h", 0, 41, 0, 42, ""),
		recordGet("i", 0, 46, 0, 47, ""),
		recordTempVar(0, "lst[a:b, :c:d, e:f, :g, :h, ::i, :, :]", 0, 11, 0, 56, ""),
		"my_slice = " + cc.tempVars[0],
	})
}

func TestCollections(t *testing.T) {
	tempDir := tu.TestSetup(t)

	cc = NewConverter("root", "file.py", tempDir, "tuplist", true, false)
	code = tu.GenerateCode([]string{"(1, [a, 3, b.c[d]], e)"})
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 2)
	tu.AssertStringsIn(t, out, []string{
		recordGet("a", 0, 5, 0, 6, ""), recordGet("b", 0, 11, 0, 12, ""),
		recordTempVar(0, "b.c", 0, 11, 0, 14, ""),
		recordTempVar(1, sf("%s[d]", tmp[0]), 0, 11, 0, 17, ""),
		recordGet("e", 0, 20, 0, 21, ""), sf("(1, [a, 3, %s], e)", tmp[1]),
	})

	// Empty collections (no literal for empty set)
	cc = NewConverter("root", "empty.py", tempDir, "tuplist", true, false)
	code = tu.GenerateCode([]string{"()", "[]", "x * []", "4 * (())"})
	out = cc.Convert(filepath.Join(tempDir, "empty.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 2)
	tu.AssertStringsIn(t, out, []string{
		"()\n", "[]\n",
		recordGet("x", 2, 0, 2, 1, ""), recordTempVar(0, "x * []", 2, 0, 2, 6, ""), tmp[0],
		recordTempVar(1, "4 * ()", 3, 0, 3, 8, ""), tmp[1],
	})
	tu.AssertEqual(t, strings.Count(out, "'get'"), 3) // x and BinOps, no gets on the empty collections.

	// With starred expressions.
	cc = NewConverter("root", "starred.py", tempDir, "tuplist", true, false)
	code = tu.GenerateCode([]string{
		"star = (* x,)",
		"[*get_starred(5), v1]",
		"new_attrs = {'id': third_arg, 'data': {\"first\": first, 'second': second}, **attrs}",
	})
	out = cc.Convert(filepath.Join(tempDir, "empty.py"), code)
	tu.AssertEqual(t, len(cc.tempVars), 1)
	tu.AssertStringsIn(t, out, []string{
		recordGet("x", 0, 10, 0, 11, ""),
		"star = (*x, )\n", recordSet(0, 0, 0, 4, ""),
		recordGet("get_starred", 1, 2, 1, 13, ""), recordFunc(0, "get_starred", "5", 1, 2, 1, 16, ""),
		recordGet("v1", 1, 18, 1, 20, ""), sf("[*%s, v1]\n", cc.tempVars[0]),
		recordGet("third_arg", 2, 19, 2, 28, ""), recordGet("first", 2, 48, 2, 53, ""),
		recordGet("second", 2, 65, 2, 71, ""), recordGet("attrs", 2, 76, 2, 81, ""),
		"new_attrs = {'id': third_arg, 'data': {\"first\": first, 'second': second}, **attrs}\n",
		recordSet(2, 0, 2, 9, ""),
	})

	// With named expressions.
	cc = NewConverter("root", "named.py", tempDir, "tuplist", true, false)
	code = tu.GenerateCode([]string{
		"[ob1 := object(), ob2 :=x, [ob1, ob3],  ob2]",
	})
	out = cc.Convert(filepath.Join(tempDir, "empty.py"), code)
	tu.AssertEqual(t, len(cc.tempVars), 0)
	tu.AssertStringsIn(t, out, []string{
		"[(ob1 := object()), (ob2 := x), [ob1, ob3], ob2]\n",
	})
	// No get operations because of the presence of named expressions.
	tu.AssertEqual(t, strings.Contains(out, "'get'"), false)
}

func TestDict(t *testing.T) {
	tempDir := tu.TestSetup(t)

	cc = NewConverter("root", "dict.py", tempDir, "dict_test", true, false)
	code = tu.GenerateCode([]string{"{key1: {1,v, 2}, 'string key'  :'string value', -3: +4}"})
	out = cc.Convert(filepath.Join(tempDir, "dict.py"), code)
	tu.AssertEqual(t, len(cc.tempVars), 0)
	tu.AssertStringsIn(t, out, []string{
		recordGet("key1", 0, 1, 0, 5, ""), recordGet("v", 0, 10, 0, 11, ""),
		"{key1: {1, v, 2}, 'string key': 'string value', (-3): (+4)}\n"})

	// Empty dict
	cc = NewConverter("root", "empty.py", tempDir, "dict_test", true, false)
	code = tu.GenerateCode([]string{"# this is an empty dict", "{}"})
	out = cc.Convert(filepath.Join(tempDir, "empty.py"), code)
	tu.AssertEqual(t, len(cc.tempVars), 0)
	tu.AssertStringsIn(t, out, []string{"{}\n"})
	tu.AssertStringsNotIn(t, out, []string{"empty.py"})
}

func TestListComp(t *testing.T) {
	tempDir := tu.TestSetup(t)

	cc = NewConverter("root", "comp.py", tempDir, "list_comp_test", true, false)
	code = tu.GenerateCode([]string{"result = [run(x) for x in (loop_var)]"})
	out = cc.Convert(filepath.Join(tempDir, "comp.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 4) // run() + 2 for comprehension
	tu.AssertStringsIn(t, out, []string{
		recordTempFunc(0, "loop_var", "loop_var", []string{
			recordGet("loop_var", 0, 26, 0, 36, ind1)}, ""),
		recordTempFunc(1, "run, x", tmp[2], []string{
			recordGet("run", 0, 10, 0, 13, ind1), recordGet("x", 0, 14, 0, 15, ind1),
			recordFunc(2, "run", "x", 0, 10, 0, 16, ind1)}, ""),
		recordTempVar(3, sf("[%s(run, x) for x in %s(loop_var)]", tmp[1], tmp[0]), 0, 9, 0, 37, ""),
		"result = " + tmp[3] + "\n", recordSet(0, 0, 0, 6, ""),
	})

	cc = NewConverter("root", "comp.py", tempDir, "list_comp_test", true, false)
	code = tu.GenerateCode([]string{"[i | 7 for row in mat if row is good_row if sum(row & 255) > 0 for i in row if (not i)]"})
	out = cc.Convert(filepath.Join(tempDir, "comp.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 13) // run() + 2 for comprehension
	tu.AssertStringsIn(t, out, []string{
		recordEvent("for", 0, 7, 0, 21, ""),
		recordTempFunc(0, "mat", "mat", []string{recordGet("mat", 0, 18, 0, 21, ind1)}, ""), // loop 1
		recordEvent("if", 0, 22, 0, 40, ""),
		recordTempFunc(1, "row, good_row", tmp[2], []string{ // loop 1, if 1
			recordGet("row", 0, 25, 0, 28, ind1), recordGet("good_row", 0, 32, 0, 40, ind1),
			recordTempVar(2, "row is good_row", 0, 25, 0, 40, ind1)}, ""),
		recordEvent("if", 0, 41, 0, 62, ""),
		recordTempFunc(3, "sum, row", tmp[6], []string{ // loop 1, if 2
			recordGet("sum", 0, 44, 0, 47, ind1), recordGet("row", 0, 48, 0, 51, ind1),
			recordTempVar(4, "row & 255", 0, 48, 0, 57, ind1),
			recordFunc(5, "sum", tmp[4], 0, 44, 0, 58, ind1),
			recordTempVar(6, sf("%s > 0", tmp[5]), 0, 44, 0, 62, ind1)}, ""),
		recordEvent("for", 0, 63, 0, 75, ""),
		recordTempFunc(7, "row", "row", []string{recordGet("row", 0, 72, 0, 75, ind1)}, ""), // loop 2
		recordEvent("if", 0, 76, 0, 86, ""),
		recordTempFunc(8, "i", tmp[9], []string{ // loop 2, if 1
			recordGet("i", 0, 84, 0, 85, ind1), recordTempVar(9, "not i", 0, 79, 0, 86, ind1)}, ""),
		recordTempFunc(10, "i", tmp[11], []string{
			recordGet("i", 0, 1, 0, 2, ind1), recordTempVar(11, "i | 7", 0, 1, 0, 6, ind1)}, ""),
		recordTempVar(12, sf("[%s(i) for row in %s(mat) if %s(row, good_row) if %s(sum, row) for i in %s(row) if %s(i)]",
			tmp[10], tmp[0], tmp[1], tmp[3], tmp[7], tmp[8]), 0, 0, 0, 87, ""), tmp[12] + "\n",
	})

	// Multiple loop variables with complex expressions, async.
	cc = NewConverter("root", "comp.py", tempDir, "list_comp_test", true, false)
	code = tu.GenerateCode([]string{"([(a.b, c[d]) async for _ in [1,2,3]])"})
	out = cc.Convert(filepath.Join(tempDir, "comp.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 5)
	tu.AssertStringsIn(t, out, []string{
		recordEvent("for", 0, 14, 0, 36, ""),
		recordTempFunc(0, "", "[1, 2, 3]", []string{}, ""),
		recordTempFunc(1, "a, c, d", sf("(%s, %s)", tmp[2], tmp[3]), []string{
			recordGet("a", 0, 3, 0, 4, ind1), recordTempVar(2, "a.b", 0, 3, 0, 6, ind1),
			recordGet("c", 0, 8, 0, 9, ind1), recordGet("d", 0, 10, 0, 11, ind1),
			recordTempVar(3, "c[d]", 0, 8, 0, 12, ind1)}, ""),
		recordTempVar(4, sf("[%s(a, c, d) async for _ in %s()]", tmp[1], tmp[0]), 0, 0, 0, 38, ""),
		tmp[4] + "\n",
	})

	// Another comprehension as a result expression.
	// Make sure internal comprehension var (a, b) are not passed to temp functions outside the comprehension.
	cc = NewConverter("root", "comp.py", tempDir, "list_comp_test", true, false)
	code = tu.GenerateCode([]string{"[{(a, b) for a, b, in c if b} for lg2 in ops]"})
	out = cc.Convert(filepath.Join(tempDir, "comp.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 7)
	tu.AssertStringsIn(t, out, []string{
		recordEvent("for", 0, 30, 0, 44, ""),
		recordTempFunc(0, "ops", "ops", []string{recordGet("ops", 0, 41, 0, 44, ind1)}, ""),
		recordTempFunc(1, "c", tmp[5], []string{
			recordEvent("for", 0, 9, 0, 23, ind1),
			recordTempFunc(2, "c", "c", []string{recordGet("c", 0, 22, 0, 23, ind2)}, ind1),
			recordEvent("if", 0, 24, 0, 28, ind1),
			recordTempFunc(3, "b", "b", []string{recordGet("b", 0, 27, 0, 28, ind2)}, ind1),
			recordTempFunc(4, "a, b", "(a, b)", []string{
				recordGet("a", 0, 3, 0, 4, ind2), recordGet("b", 0, 6, 0, 7, ind2)}, ind1),
			recordTempVar(5, sf("{%s(a, b) for (a, b) in %s(c) if %s(b)}", tmp[4], tmp[2], tmp[3]), 0, 1, 0, 29, ind1)}, ""),
		recordTempVar(6, sf("[%s(c) for lg2 in %s(ops)]", tmp[1], tmp[0]), 0, 0, 0, 45, ""), tmp[6] + "\n",
	})
}

func TestSetComp(t *testing.T) {
	tempDir := tu.TestSetup(t)

	cc = NewConverter("root", "comp.py", tempDir, "set_comp_test", true, false)
	code = tu.GenerateCode([]string{"result = {run(x) for x in (loop_var)}"})
	out = cc.Convert(filepath.Join(tempDir, "comp.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 4) // run() + 2 for comprehension
	tu.AssertStringsIn(t, out, []string{
		recordEvent("for", 0, 17, 0, 36, ""),
		recordTempFunc(0, "loop_var", "loop_var", []string{
			recordGet("loop_var", 0, 26, 0, 36, ind1)}, ""),
		recordTempFunc(1, "run, x", tmp[2], []string{
			recordGet("run", 0, 10, 0, 13, ind1), recordGet("x", 0, 14, 0, 15, ind1),
			recordFunc(2, "run", "x", 0, 10, 0, 16, ind1)}, ""),
		recordTempVar(3, sf("{%s(run, x) for x in %s(loop_var)}", tmp[1], tmp[0]), 0, 9, 0, 37, ""),
		sf("result = %s\n", tmp[3]), recordSet(0, 0, 0, 6, ""),
	})

	// Multiple loop variables with complex expressions.
	cc = NewConverter("root", "comp.py", tempDir, "set_comp_test", true, false)
	code = tu.GenerateCode([]string{"({(a.b, c[d]) for _ in (1,2,3)})"})
	out = cc.Convert(filepath.Join(tempDir, "comp.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 5)
	tu.AssertStringsIn(t, out, []string{
		recordTempFunc(0, "", "(1, 2, 3)", []string{}, ""),
		recordTempFunc(1, "a, c, d", sf("(%s, %s)", tmp[2], tmp[3]), []string{
			recordGet("a", 0, 3, 0, 4, ind1), recordTempVar(2, "a.b", 0, 3, 0, 6, ind1),
			recordGet("c", 0, 8, 0, 9, ind1), recordGet("d", 0, 10, 0, 11, ind1),
			recordTempVar(3, "c[d]", 0, 8, 0, 12, ind1)}, ""),
		recordTempVar(4, sf("{%s(a, c, d) for _ in %s()}", tmp[1], tmp[0]), 0, 0, 0, 32, ""),
		tmp[4] + "\n",
	})

	// Two comprehensions, one async.
	cc = NewConverter("root", "comp.py", tempDir, "set_comp_test", true, false)
	code = tu.GenerateCode([]string{"{x for y in z async for x in y}"})
	out = cc.Convert(filepath.Join(tempDir, "comp.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 4)
	tu.AssertStringsIn(t, out, []string{
		recordTempFunc(0, "z", "z", []string{recordGet("z", 0, 12, 0, 13, ind1)}, ""),
		recordTempFunc(1, "y", "y", []string{recordGet("y", 0, 29, 0, 30, ind1)}, ""),
		recordTempFunc(2, "x", "x", []string{recordGet("x", 0, 1, 0, 2, ind1)}, ""),
		recordTempVar(3, sf("{%s(x) for y in %s(z) async for x in %s(y)}", tmp[2], tmp[0], tmp[1]), 0, 0, 0, 31, ""),
		tmp[3] + "\n",
	})

	// With a named expression: only the named expression value is converted in the if.
	cc = NewConverter("root", "comp.py", tempDir, "set_comp_test", true, false)
	code = tu.GenerateCode([]string{"{x for x in array if (y := move(x)) is None or y == 1}"})
	out = cc.Convert(filepath.Join(tempDir, "comp.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 5)
	tu.AssertStringsIn(t, out, []string{
		recordTempFunc(0, "array", "array", []string{recordGet("array", 0, 12, 0, 17, ind1)}, ""),
		recordEvent("if", 0, 18, 0, 53, ""),
		recordTempFunc(1, "move, x", tmp[2], []string{ // comprehension if clause
			recordGet("move", 0, 27, 0, 31, ind1), recordGet("x", 0, 32, 0, 33, ind1),
			recordFunc(2, "move", "x", 0, 27, 0, 34, ind1),
		}, ""),
		recordTempFunc(3, "x", "x", []string{recordGet("x", 0, 1, 0, 2, ind1)}, ""),
		recordTempVar(4, sf("{%s(x) for x in %s(array) if (y := %s(move, x)) is None or y == 1}",
			tmp[3], tmp[0], tmp[1]), 0, 0, 0, 54, ""), tmp[4] + "\n",
	})
}

func TestGeneratorExp(t *testing.T) {
	tempDir := tu.TestSetup(t)

	cc = NewConverter("root", "expgen.py", tempDir, "generator_exp_test", true, false)
	code = tu.GenerateCode([]string{"result = (run(x) for x in (loop_var))"})
	out = cc.Convert(filepath.Join(tempDir, "expgen.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 4) // run() + 2 for comprehension
	tu.AssertStringsIn(t, out, []string{
		recordTempFunc(0, "loop_var", "loop_var", []string{
			recordGet("loop_var", 0, 26, 0, 36, ind1)}, ""),
		recordTempFunc(1, "run, x", tmp[2], []string{
			recordGet("run", 0, 10, 0, 13, ind1), recordGet("x", 0, 14, 0, 15, ind1),
			recordFunc(2, "run", "x", 0, 10, 0, 16, ind1)}, ""),
		recordTempVar(3, sf("(%s(run, x) for x in %s(loop_var))", tmp[1], tmp[0]), 0, 9, 0, 37, ""),
		"result = " + tmp[3] + "\n", recordSet(0, 0, 0, 6, ""),
	})

	// Multiple loop variables with complex expressions.
	cc = NewConverter("root", "genexp.py", tempDir, "generator_exp_test", true, false)
	code = tu.GenerateCode([]string{"(((a, b) async for _ in c.d))"})
	out = cc.Convert(filepath.Join(tempDir, "genexp.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 4)
	tu.AssertStringsIn(t, out, []string{
		recordTempFunc(0, "c", tmp[1], []string{
			recordGet("c", 0, 24, 0, 25, ind1), recordTempVar(1, "c.d", 0, 24, 0, 27, ind1)}, ""),
		recordTempFunc(2, "a, b", "(a, b)", []string{
			recordGet("a", 0, 3, 0, 4, ind1), recordGet("b", 0, 6, 0, 7, ind1)}, ""),
		recordTempVar(3, sf("(%s(a, b) async for _ in %s(c))", tmp[2], tmp[0]), 0, 0, 0, 29, ""),
	})

	// Without parentheses (allowed only when it's a single function argument).
	cc = NewConverter("root", "genexp.py", tempDir, "generator_exp_test", true, false)
	code = tu.GenerateCode([]string{"process_gen_exp(x**2 for x in array)"})
	out = cc.Convert(filepath.Join(tempDir, "genexp.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 5)
	tu.AssertStringsIn(t, out, []string{
		recordGet("process_gen_exp", 0, 0, 0, 15, ""),
		recordTempFunc(0, "array", "array", []string{recordGet("array", 0, 30, 0, 35, ind1)}, ""),
		recordTempFunc(1, "x", tmp[2], []string{
			recordGet("x", 0, 16, 0, 17, ind1), recordTempVar(2, "x ** 2", 0, 16, 0, 20, ind1)}, ""),
		recordTempVar(3, sf("(%s(x) for x in %s(array))", tmp[1], tmp[0]), 0, 16, 0, 35, ""),
		recordFunc(4, "process_gen_exp", tmp[3], 0, 0, 0, 36, ""),
	})
}

func TestDictComp(t *testing.T) {
	tempDir := tu.TestSetup(t)

	cc = NewConverter("root", "comp.py", tempDir, "dict_comp_test", true, false)
	code = tu.GenerateCode([]string{"result = {get_key()  : get_value() async for x in (loop_var ) if x}"})
	out = cc.Convert(filepath.Join(tempDir, "comp.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 7)
	tu.AssertStringsIn(t, out, []string{
		recordTempFunc(0, "loop_var", "loop_var", []string{recordGet("loop_var", 0, 50, 0, 61, ind1)}, ""),
		recordTempFunc(1, "x", "x", []string{recordGet("x", 0, 65, 0, 66, ind1)}, ""),
		recordTempFunc(2, "get_key", tmp[3], []string{
			recordGet("get_key", 0, 10, 0, 17, ind1), recordFunc(3, "get_key", "", 0, 10, 0, 19, ind1)}, ""),
		recordTempFunc(4, "get_value", tmp[5], []string{
			recordGet("get_value", 0, 23, 0, 32, ind1), recordFunc(5, "get_value", "", 0, 23, 0, 34, ind1)}, ""),
		recordTempVar(6, sf("{%s(get_key): %s(get_value) async for x in %s(loop_var) if %s(x)}",
			tmp[2], tmp[4], tmp[0], tmp[1]), 0, 9, 0, 67, ""),
	})

	// Other comprehensions inside a dict comp.
	cc = NewConverter("root", "comp.py", tempDir, "dict_comp_test", true, false)
	code = tu.GenerateCode([]string{
		"{n: {k: [p for p in self.partitions[n] if len(p) == k] for k in range(1, n+1)} for n in range(self.max_saved_partition + 1)}",
	})
	out = cc.Convert(filepath.Join(tempDir, "comp.py"), code)
	tmp = cc.tempVars
	// Verify that internal comprehension variables are not being accessed by outer functions.
	tu.AssertStringsIn(t, out, []string{
		tmp[0][1:] + "(range, self):", // outer dict comp iterator
		"(range, n, len, self):",      // inner dict comp: no p or k, which are internal comprehension targets
		"(len, k, self, n):",          // list comp: k is passed because it's external, p is not because it's internal
		"(len, p, k):",                // list comp if: internal list comp target is passed
	})

	cc = NewConverter("root", "comp.py", tempDir, "dict_comp_test", true, false)
	code = tu.GenerateCode([]string{
		"combined: dict = {bucket: [item for r in held for item in r.get(bucket, [])] for bucket in ('nodes', 'edges', 'hyperedges')}",
	})
	out = cc.Convert(filepath.Join(tempDir, "comp.py"), code)
	tmp = cc.tempVars
	tu.AssertEqual(t, len(tmp), 10)
	// Verify that internal comprehension variables are not being accessed by outer functions.
	// Specifically, r should not be accessed by the 2nd gneerator in the list comprehension
	// because it is internal and defined in the 1st generator.
	tu.AssertStringsIn(t, out, []string{
		recordTempFunc(0, "", "('nodes', 'edges', 'hyperedges')", []string{}, ""),                    // DictComp iter
		recordTempFunc(1, "bucket", "bucket", []string{recordGet("bucket", 0, 18, 0, 24, ind1)}, ""), // DictComp key
		recordTempFunc(2, "held, bucket", tmp[8], []string{
			recordEvent("for", 0, 32, 0, 45, ind1),
			recordTempFunc(3, "held", "held", []string{recordGet("held", 0, 41, 0, 45, ind2)}, ind1), // 1st gen iter
			recordEvent("for", 0, 46, 0, 75, ind1),
			recordTempFunc(4, "r, bucket", tmp[6], []string{ // 2nd gen iter
				recordGet("r", 0, 58, 0, 59, ind2), recordTempVar(5, "r.get", 0, 58, 0, 63, ind2),
				recordGet("bucket", 0, 64, 0, 70, ind2),
				recordFunc(6, tmp[5], "bucket, []", 0, 58, 0, 75, ind2),
			}, ind1),
			recordTempFunc(7, "item", "item", []string{recordGet("item", 0, 27, 0, 31, ind2)}, ind1),
			recordTempVar(8, sf("[%s(item) for r in %s(held) for item in %s(r, bucket)]", // DictComp value (ListComp)
				tmp[7], tmp[3], tmp[4]), 0, 26, 0, 76, ind1),
		}, ""),
		recordTempVar(9, sf("{%s(bucket): %s(held, bucket) for bucket in %s()}", // Full DictComp
			tmp[1], tmp[2], tmp[0]), 0, 17, 0, 124, ""),
		tmp[9] + ": dict\n", sf("combined: dict = %s\n", tmp[9]), recordSet(0, 0, 0, 8, ""),
	})
}

func TestImport(t *testing.T) {
	// Import statements in various scopes and with line breaks.
	tempDir := tu.TestSetup(t)

	code = tu.GenerateCode([]string{"from pandas import   DataFrame", "def func():", "+", " import \\", " os, numpy as \\", "-", "np"})
	cc = NewConverter("root", "import_test.py", tempDir, "import_id", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tu.AssertStringsIn(t, out, []string{
		"from pandas import DataFrame", recordEvent("import", 0, 0, 0, 30, ""),
		ind1 + "import os, numpy as np", recordEvent("import", 2, 5, 4, 2, ind1),
	})
}

func TestGlobal(t *testing.T) {
	// Import statements in various scopes and with line breaks.
	tempDir := tu.TestSetup(t)

	code = tu.GenerateCode([]string{"global x", "global var1, var2,   var3"})
	cc = NewConverter("root", "global_test.py", tempDir, "-global-", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tu.AssertStringsIn(t, out, []string{
		"global x", recordEvent("global", 0, 0, 0, 8, ""),
		"global var1, var2, var3", recordEvent("global", 1, 0, 1, 25, ""),
	})
}

func TestNonlocal(t *testing.T) {
	// Import statements in various scopes and with line breaks.
	tempDir := tu.TestSetup(t)

	code = tu.GenerateCode([]string{"nonlocal var1, var2,   var3", "nonlocal x"})
	cc = NewConverter("root", "nonlocal_test.py", tempDir, "-nonlocal-", true, false)
	out = cc.Convert(filepath.Join(tempDir, "file.py"), code)
	tu.AssertStringsIn(t, out, []string{
		"nonlocal var1, var2, var3", recordEvent("nonlocal", 0, 0, 0, 27, ""),
		"nonlocal x", recordEvent("nonlocal", 1, 0, 1, 10, ""),
	})
}

func TestScripts(t *testing.T) {
	// Convert and run scripts in the test_scripts directory.
	// Conversion problem will likely result in an error while running the converted script.
	// In addition, the tests contain expected print outputs in "#test: " comments.
	tempDir := tu.TestSetup(t)
	id := "___scripts___"

	// Copy a recorder stub for the recorder calls in the converted code.
	bytesIn, _ := os.ReadFile("recorder_for_script_testing.py")
	recorderStr := string(bytesIn)
	// Insert test's temp dir as the recorder's output dir.
	index := strings.Index(recorderStr, "output_dir = ")
	recorderStr = recorderStr[:index+13] + "r'" + tempDir + "'" + recorderStr[index+13:]
	_ = os.WriteFile(filepath.Join(tempDir, sf("recorder_%s.py", id)), []byte(recorderStr), 0644)

	scriptsDir := filepath.Join(".", "test_scripts")
	files, _ := os.ReadDir(scriptsDir)
	for _, entry := range files {
		filename := entry.Name()

		if !entry.IsDir() && strings.HasSuffix(filename, ".py") && strings.HasPrefix(filename, *scriptToRun) {

			os.Remove(filepath.Join(tempDir, "recorder_output.txt"))

			// Convert the source script.
			id := "___scripts___"
			cc = NewConverter(scriptsDir, filename, tempDir, id, true, false)
			convertedFile := filepath.Join(tempDir, filename)
			cc.Convert(convertedFile, "")

			// Execute the converted file.
			cmd := exec.Command("python3", convertedFile)

			// Buffers to capture stdout and stderr.
			var outBuf, errBuf bytes.Buffer
			cmd.Stdout = &outBuf
			cmd.Stderr = &errBuf

			// Run the command.
			err := cmd.Run()
			if err != nil {
				t.Fatalf("\n%s: %v\n", convertedFile, errBuf.String())
			}

			// Scan the test script for expected data contained in comments starting with "#test: " or "#event: ".
			bytesIn, _ = os.ReadFile(filepath.Join(scriptsDir, filename))
			codeStr := string(bytesIn)
			expStdOut := ""
			expEvents := []string{}
			offset := 0
			for {
				// Find next expected output.
				expType := 0
				pos := strings.Index(codeStr[offset:], "#test: ")
				eventPos := strings.Index(codeStr[offset:], "#event: ")
				if pos == -1 && eventPos == -1 {
					break
				}
				if eventPos != -1 && (eventPos < pos || pos == -1) {
					pos = eventPos
					expType = 1
				}

				pos += offset
				if codeStr[pos-1] != '\n' {
					// "#test: " or "#event: " line with expected data is itself commented out.
					offset = pos + 7 + expType
					continue
				}
				offset = pos + 7 + expType

				// Find next line break.
				lbPos := strings.Index(codeStr[offset:], "\n")
				if lbPos != -1 {
					lbPos += offset
					if codeStr[lbPos-1] == '\r' {
						lbPos += 1 // Windows line breaks
					}
					strToAdd := codeStr[offset:lbPos]
					if expType == 0 {
						expStdOut += strToAdd // Expected stdout
					} else {
						expEvents = append(expEvents, strings.TrimRight(strToAdd, "\r\n")) // Expected recorded event
					}
					offset = lbPos
				} else { // EOF
					strToAdd := codeStr[offset:]
					if expType == 0 {
						expStdOut += strToAdd // Expected stdout
					} else {
						expEvents = append(expEvents, strings.TrimRight(strToAdd, "\r\n")) // Expected recorded event
					}
					break
				}
			}

			// Verify that all expected strings are in the run output in the correct order.
			actual := strings.ReplaceAll(strings.TrimRight(outBuf.String(), "\r\n"), "\r", "")
			expStdOut = strings.ReplaceAll(strings.TrimRight(expStdOut, "\r\n"), "\r", "")
			diffIndex := -1
			marker := "<<<<<>>>>>"
			if actual != expStdOut {
				// Find the first difference and insert some text to mark it.
				for i := range expStdOut {
					if len(actual) < i+1 || actual[i] != expStdOut[i] {
						// Found the first different character or reached the end of actual output
						expStdOut = expStdOut[:i] + marker + expStdOut[i:]
						diffIndex = i
						break
					}
				}
				if diffIndex == -1 {
					// expected is shorter than output.
					expStdOut += marker
				}

				// Failure message
				failStr := sf("\n\nScript %s failed!\n\n", filename)
				failStr += sf("Got:\n%v\n\nExpected:\n%v\n", actual, expStdOut)
				t.Fatal(failStr)
			}

			// Verify that all expected events are in the recorded event file.
			bytesIn, _ = os.ReadFile(filepath.Join(tempDir, "recorder_output.txt"))
			recordedEvents := string(bytesIn)
			recordedEventsFull := recordedEvents
			for _, eventStr := range expEvents {
				eventPos := -1
				if eventStr[:2] == "r/" { // regular expression
					eventStr = eventStr[2:]
					re := regexp.MustCompile(eventStr)
					loc := re.FindStringIndex(recordedEvents)
					if loc == nil {
						t.Fatalf("%s: Regular expression:\n\n%s\n\nnot found or is in the wrong order in recorded events file:\n\n%s",
							filename, eventStr, recordedEventsFull)
					}
					eventPos = loc[0]
				} else { // plain string
					eventPos = strings.Index(recordedEvents, eventStr)
					if eventPos == -1 {
						t.Fatalf("String:\n\n%s\n\nnot found or is in the wrong order in recorded events file:\n\n%s", eventStr, recordedEventsFull)
					}
				}
				recordedEvents = recordedEvents[eventPos+len(eventStr):]
			}
		}
	}
}

// }

func recordGet(name string, startLine, startCol, endLine, endCol int, indent string) string {
	// Expected recorder code for variable references.
	return sf("%srecorder_%s.record_event('get', loc=('%s', %d, %d, %d, %d), include_value=True, value=%s)\n",
		indent, cc.id, cc.filename, startLine, startCol, endLine, endCol, name)
}

func recordSet(startLine, startCol, endLine, endCol int, indent string) string {
	// Expected recorder code for assignments.
	return sf("%srecorder_%s.record_event('set', loc=('%s', %d, %d, %d, %d))\n",
		indent, cc.id, cc.filename, startLine, startCol, endLine, endCol)
}

func recordFunc(tempIndex int, funcName, args string, startLine, startCol, endLine, endCol int, indent string) string {
	// Set of expected code lines for a function call.
	// endLine and endCol should be for the entire call, the end position of the name is calculated here.

	// Record the call
	funcStr := sf("%srecorder_%s.record_event('call', call_id=scope_id_%s, loc=('%s', %d, %d, %d, %d))\n",
		indent, cc.id, cc.id, cc.filename, startLine, startCol, endLine, endCol)
	// Capture the return value in a temp variable
	funcStr += recordTempVarNoGet(tempIndex, sf("%s(%s)", funcName, args), indent)
	// Associate the return value with the call
	funcStr += sf("%srecorder_%s.record_event('post', call_id=scope_id_%s, include_value=True, value=%s)\n",
		indent, cc.id, cc.id, cc.tempVars[tempIndex])

	return funcStr
}

func recordCall(startLine, startCol, endLine, endCol int, indent string) string {
	// Expected recorder code for function calls (before).
	return indent + cc.addCall([4]int{startLine, startCol, endLine, endCol}) + "\n"
}

func recordFuncPost(tempIndex int, indent string) string {
	// Expected recorder code for function calls (before).
	return indent + cc.addFuncPost(cc.tempVars[tempIndex]) + "\n"
}

func recordFuncDef(startLine, startCol, endLine, endCol int, indent string) string {
	return sf("%s%s.record_event('func_def', loc=('%s', %d, %d, %d, %d))\n",
		indent, cc.recorder, cc.filename, startLine, startCol, endLine, endCol)
}

func recordClassDef(startLine, startCol, endLine, endCol int, indent string) string {
	return sf("%s%s.record_event('class_def', loc=('%s', %d, %d, %d, %d))\n",
		indent, cc.recorder, cc.filename, startLine, startCol, endLine, endCol)
}

func recordTempVar(tempIndex int, expr string,
	startLine, startCol, endLine, endCol int, indent string) string {
	return sf("%s%s = %s\n", indent, cc.tempVars[tempIndex], expr) +
		recordGet(cc.tempVars[tempIndex], startLine, startCol, endLine, endCol, indent)
}

func recordTempFunc(tempIndex int, args, expr string, exprCode []string, indent string) string {
	return recordTempFuncWithEndPos(tempIndex, args, expr, exprCode, -1, -1, indent)
}

func recordTempFuncWithEndPos(tempIndex int, args, expr string, exprCode []string, endLine, endCol int, indent string) string {
	var endPosUpdate string
	if endLine != -1 {
		if len(args) > 0 {
			args += sf(", end_pos_%s", cc.id)
		} else {
			args = "end_pos_" + cc.id
		}
		endPosUpdate = sf("%send_pos_%s[:] = [%d, %d]\n", indent+ind1, cc.id, endLine, endCol)
	}
	funcStr := sf("%sdef %s(%s):\n", indent, cc.tempVars[tempIndex], args)
	indent += ind1
	for _, exprCodeLine := range exprCode {
		funcStr += exprCodeLine // Any required processing if expression is complex
	}
	funcStr += endPosUpdate
	funcStr += sf("%sreturn %s\n", indent, expr)

	return funcStr
}

func recordTempAttr(tempIndex int, expr string, exprCode []string, indent string) string {
	attrStr := sf("%sclass %s:\n%s%sdef __getattr__(self, _):\n", indent, cc.tempVars[tempIndex], indent, ind1)
	for _, exprCodeLine := range exprCode {
		attrStr += exprCodeLine // Any required processing if expression is complex
	}
	attrStr += sf("%s%sreturn %s\n", indent, ind2, expr)
	attrStr += sf("%s%s = %s()\n", indent, cc.tempVars[tempIndex], cc.tempVars[tempIndex])

	return attrStr
}

func recordTempVarNoGet(temp_index int, expr string, indent string) string {
	return sf("%s%s = %s\n", indent, cc.tempVars[temp_index], expr)
}

func recordEvent(eventType string, startLine, startCol, endLine, endCol int, indent string) string {
	return sf("%s%s.record_event('%s', loc=('%s', %d, %d, %d, %d))\n",
		indent, cc.recorder, eventType, cc.filename, startLine, startCol, endLine, endCol)
}

func getScope(indent string) string {
	return sf("%sscope_id_%s = %s.get_scope_id()\n", indent, cc.id, cc.recorder)
}
