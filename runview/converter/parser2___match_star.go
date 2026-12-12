package converter

import (
	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementMatchStar(element *parser2.MatchStar) {
	// "Match star" pattern: Captures multiple elements into a single element.
	// The element name is a literal string, so no need for any processing.
}

func unparseMatchStar(element *parser2.MatchStar) string {
	return "*" + element.Name
}
