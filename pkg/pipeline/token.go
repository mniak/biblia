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

var tokenHeader = []string{"ref", "word_id", "kq", "lang", "text", "lemma", "morph", "translit_simple", "translit_academic"}

func WriteTokens(path string, tokens []Token) error {
	rows := make([][]string, len(tokens))
	for i, t := range tokens {
		rows[i] = []string{t.Ref, t.WordID, t.KQ, t.Lang, t.Text, t.Lemma, t.Morph, t.TranslitSimple, t.TranslitAcademic}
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
		tokens[i] = Token{r[0], r[1], r[2], r[3], r[4], r[5], r[6], r[7], r[8]}
	}
	return tokens, nil
}
