package portuguese

func FirstPersonPrepositionalPronoun(preposition, suffix string) string {
	if preposition == "para" && (suffix == "meu" || suffix == "mim") {
		return "mim"
	}
	return suffix
}
