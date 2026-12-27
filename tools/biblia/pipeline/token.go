package pipeline

type Token struct {
	Ref    string
	WordID string
	Lang   string
	Text   string
	Lemma  string
	// LemmaHebrew is the lemma written in Hebrew.
	LemmaHebrew      string
	Morph            string
	English          string
	TranslitAcademic string
	TranslitSimple   string
}

var tokenHeader = []string{
	"ref", "word_id", "lang", "text", "lemma", "lemma_hebrew", "morph", "english", "translit_academic", "translit_simple",
}

func WriteTokens(path string, tokens []Token) error {
	rows := make([][]string, len(tokens))
	for i, t := range tokens {
		rows[i] = []string{
			t.Ref, t.WordID, t.Lang, t.Text, t.Lemma, t.LemmaHebrew, t.Morph, t.English, t.TranslitAcademic, t.TranslitSimple,
		}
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
		tokens[i] = Token{r[0], r[1], r[2], r[3], r[4], r[5], r[6], r[7], r[8], r[9]}
	}
	return tokens, nil
}
