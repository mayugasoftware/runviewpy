package converter

import (
	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementTry(element *parser2.Try) {
	// Try-except block: convert the exception expressions to temp functions, so that evaluation
	// happens only when necessary.

	// Distinguish between regular (single exception) and starred (exception groups) mode.
	var starStr string
	if len(element.Handlers) > 0 {
		exceptEndLine, exceptEndCol := self.findStrEnd("except",
			element.Handlers[0].P.Line-1, element.Handlers[0].P.Col)
		_, _, charAfterExcept := self.findNextChar(exceptEndLine, exceptEndCol)
		if charAfterExcept == '*' {
			starStr = "*"
		}
	}

	for _, handler := range element.Handlers {
		if handler.Type != nil {
			// Relegate the handler type expression to a temp function, so that it's only evaluated
			// if the except cascade hits this block.
			tempFunc := self.getExprFunc(handler.Type, "", false)
			if tempFunc != nil {
				handler.Type = tempFunc
			}
		}
	}

	self.addCode("try:")
	self.increaseIndent()

	if self.detailed {
		// Recorded event entering the try block.
		self.addEvent("try", &eventArgs{loc: [4]int{
			element.P.Line - 1, element.P.Col, element.P.Line - 1, element.P.Col + 3}})
	}

	// Process the try body.
	self.convertBlockSlice(element.Body)
	self.decreaseIndent()

	for _, handler := range element.Handlers {
		// Process each handler, potentially with an assigned alias.

		endLine := handler.P.Line - 1
		endCol := handler.P.Col + 6
		if handler.Type != nil {
			_, _, endLine, endCol = self.getPosition(handler.Type)
			if handler.Name != "" {
				self.addCode(sf("except%s %s as %s:", starStr, unparse(handler.Type), handler.Name))
				endLine, endCol = self.findStrEnd("as", endLine, endCol)
				endLine, endCol = self.findStrEnd(handler.Name, endLine, endCol)
			} else {
				self.addCode(sf("except%s %s:", starStr, unparse(handler.Type)))
			}
		} else {
			self.addCode("except:")
		}
		self.increaseIndent()

		if self.detailed {
			// Record an Except event.
			self.addEvent("except", &eventArgs{loc: [4]int{
				handler.P.Line - 1, handler.P.Col, endLine, endCol}})
		}

		if handler.Name != "" {
			// Add a set operation to the bound name.
			_, _, line, col := self.getPosition(handler.Type)
			line, col = self.findStrEnd("as", line, col)
			line, col, _ = self.findNextChar(line, col)
			if self.detailed {
				self.addSet([4]int{line, col, line, col + len(handler.Name)})
			}
		}

		// Process the except body, which will execute if the exception is of the type.
		self.convertBlockSlice(handler.Body)
		self.decreaseIndent()

	} // Handlers

	// Orelse block: executes if try block completes peacefully.
	if len(element.Orelse) > 0 {
		self.addCode("else:")
		self.increaseIndent()

		if self.detailed {
			// Record an Else event.
			startLine, startCol, _, _ := self.getPosition(element.Orelse[0])
			startLine, startCol = self.findStrStart("else", startLine, startCol)
			self.addEvent("else", &eventArgs{loc: [4]int{startLine, startCol, startLine, startCol + 4}})
		}

		self.convertBlockSlice(element.Orelse)
		self.decreaseIndent()
	}

	// Finally block: always executes.
	if len(element.Finalbody) > 0 {
		self.addCode("finally:")
		self.increaseIndent()

		if self.detailed {
			// Record a Finally event.
			startLine, startCol, _, _ := self.getPosition(element.Finalbody[0])
			startLine, startCol = self.findStrStart("finally", startLine, startCol)
			self.addEvent("finally", &eventArgs{loc: [4]int{startLine, startCol, startLine, startCol + 7}})
		}

		self.convertBlockSlice(element.Finalbody)
		self.decreaseIndent()
	}
}

func (self *Converter) getPositionTry(element *parser2.Try) (int, int, int, int, bool) {
	startLine := element.P.Line - 1
	startCol := element.P.Col

	// Find end of last body element.
	var endLine, endCol int
	if len(element.Finalbody) > 0 {
		_, _, endLine, endCol = self.getPosition(element.Finalbody[len(element.Finalbody)-1])
	} else if len(element.Orelse) > 0 {
		_, _, endLine, endCol = self.getPosition(element.Orelse[len(element.Orelse)-1])
	} else {
		// Find end of last except block.
		lastHandler := element.Handlers[len(element.Handlers)-1]
		_, _, endLine, endCol = self.getPosition(lastHandler.Body[len(lastHandler.Body)-1])
	}

	return startLine, startCol, endLine, endCol, false
}

func getExpressionsTry(expressions *[]parser2.Expr, element *parser2.Try) {
	getExpressions(expressions, element.Body)
	for _, handler := range element.Handlers {
		getExpressions(expressions, handler)
	}
	getExpressions(expressions, element.Orelse)
	getExpressions(expressions, element.Finalbody)
}
