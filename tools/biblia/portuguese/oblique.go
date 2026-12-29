package portuguese

func ObliquePronoun(lemma, preposition, suffix string) string {
	if ((lemma == "871a" && preposition == "em") || (lemma == "996" && preposition == "entre")) &&
		(suffix == "meu" || suffix == "mim") {
		return "mim"
	}
	return suffix
}
