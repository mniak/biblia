package pipeline

const (
	Ketiv = "k"
	Qere  = "q"
)

type Token struct {
	Ref              string
	WordID           string
	KQ               string
	Lang             string
	Text             string
	Lemma            string
	Morph            string
	TranslitSimple   string
	TranslitAcademic string
}

var tokenHeader = []string{"ref", "word_id", "kq", "lang", "text", "lemma", "morph", "translit_academic", "translit_simple"}

func WriteTokens(path string, tokens []Token) error {
	rows := make([][]string, len(tokens))
	for i, t := range tokens {
		rows[i] = []string{t.Ref, t.WordID, t.KQ, t.Lang, t.Text, t.Lemma, t.Morph, t.TranslitAcademic, t.TranslitSimple}
	}
	return writeTSV(path, tokenHeader, rows)
}

func ReadTokens(path string) ([]Token, error) {
	rows, err := readTSV(path, tokenHeader)
	if err != nil {
		return nil, err
	}
	tokens := make([]Token, len(rows))
	for i, r := range rows {
		tokens[i] = Token{r[0], r[1], r[2], r[3], r[4], r[5], r[6], r[8], r[7]}
	}
	return tokens, nil
}
