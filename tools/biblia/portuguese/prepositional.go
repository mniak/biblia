package portuguese

import "github.com/mniak/biblia/tools/biblia/hebrew"

func PrepositionalPronoun(referent hebrew.Referent, lemma, preposition, suffix string) string {
	switch lemma {
	case "3807a", "413":
		if preposition != "para" {
			return suffix
		}
	case "5973", "854":
		if preposition != "com" {
			return suffix
		}
	default:
		return suffix
	}
	switch referent {
	case hebrew.MasculineSingular:
		if suffix == "ele" || suffix == "dele" {
			return "ele"
		}
	case hebrew.FeminineSingular:
		if suffix == "ela" || suffix == "dela" {
			return "ela"
		}
	case hebrew.MasculinePlural:
		if suffix == "eles" || suffix == "deles" {
			return "eles"
		}
	case hebrew.FemininePlural:
		if suffix == "elas" || suffix == "eles" || suffix == "delas" {
			return "elas"
		}
	}
	return suffix
}
