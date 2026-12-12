package converter

import (
	"fmt"
	"os"

	"github.com/tamnd/gopapy/v2/parser2"
)

func (self *Converter) convertElementMatchSingleton(element *parser2.MatchSingleton) {
	// "Match singleton" pattern: Contains True, False or None. No need for any processing.
}

func unparseMatchSingleton(element *parser2.MatchSingleton) string {
	if element.Value == nil {
		return "None"
	} else if element.Value == true {
		return "True"
	} else if element.Value == false {
		return "False"
	} else {
		fmt.Printf("Error: unknown value for match singleton: %v\n", element.Value)
		os.Exit(1)
	}
	return ""
}
