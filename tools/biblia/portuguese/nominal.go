package portuguese

import (
	"unicode"
	"unicode/utf8"

	"github.com/mniak/biblia/tools/biblia/hebrew"
)

func NominalPossessive(referent hebrew.Referent, host, suffix string) string {
	if host == "" || !utf8.ValidString(host) {
		return suffix
	}
	for i, r := range host {
		if !unicode.IsLetter(r) && (i == 0 || !unicode.IsMark(r)) {
			return suffix
		}
	}
	switch referent {
	case hebrew.MasculineSingular:
		if suffix == "ele" || suffix == "dele" {
			return "dele"
		}
	case hebrew.FeminineSingular:
		if suffix == "ela" || suffix == "dela" {
			return "dela"
		}
	case hebrew.MasculinePlural:
		if suffix == "eles" || suffix == "deles" {
			return "deles"
		}
	case hebrew.FemininePlural:
		if suffix == "elas" || suffix == "eles" || suffix == "delas" {
			return "delas"
		}
	}
	return suffix
}
