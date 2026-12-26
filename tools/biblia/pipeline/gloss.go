package pipeline

type Glossed struct {
	Ref         string
	KQ          string
	Lemma       string
	Text        string
	Translation string
}

var glossedHeader = []string{"ref", "kq", "lemma", "text", "translation"}

func Gloss(tokens []Token, glossary []GlossaryEntry) []Glossed {
	translations := map[string]string{}
	for _, e := range glossary {
		if e.Translation != "" {
			translations[e.Lemma] = e.Translation
		}
	}
	glossed := make([]Glossed, len(tokens))
	for i, t := range tokens {
		glossed[i] = Glossed{t.Ref, t.KQ, t.Lemma, t.Text, translations[t.Lemma]}
	}
	return glossed
}

func WriteGlossed(path string, glossed []Glossed) error {
	rows := make([][]string, len(glossed))
	for i, g := range glossed {
		rows[i] = []string{g.Ref, g.KQ, g.Lemma, g.Text, g.Translation}
	}
	return writeTSV(path, glossedHeader, rows)
}

func ReadGlossed(path string) ([]Glossed, error) {
	rows, err := readTSV(path, glossedHeader)
	if err != nil {
		return nil, err
	}
	glossed := make([]Glossed, len(rows))
	for i, r := range rows {
		glossed[i] = Glossed{r[0], r[1], r[2], r[3], r[4]}
	}
	return glossed, nil
}
