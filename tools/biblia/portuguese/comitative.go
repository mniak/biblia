package portuguese

func Comitative(preposition, suffix string) (string, bool) {
	if preposition == "com" && suffix == "meu" {
		return "comigo", true
	}
	return "", false
}
