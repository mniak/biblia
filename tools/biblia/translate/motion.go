package translate

import (
	"fmt"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/mniak/biblia/tools/biblia/hebrew"
	"github.com/mniak/biblia/tools/biblia/pipeline"
	"github.com/mniak/biblia/tools/biblia/portuguese"
)

type motionPlan struct {
	matches []hebrew.MotionMatch
	tables  portuguese.MotionTables
}

type motionLoader func(string, int, []pipeline.Token) ([]hebrew.MotionEvidence, error)

func prepareMotion(tokens []pipeline.Token, tablesDir string, load motionLoader) (*motionPlan, error) {
	constructions, err := hebrew.ReadMotionConstructions(filepath.Join(tablesDir, "hebrew", "motion_constructions.tsv"))
	if err != nil {
		return nil, err
	}
	tables, err := portuguese.ReadMotionTables(filepath.Join(tablesDir, "portuguese"))
	if err != nil {
		return nil, err
	}
	for _, c := range constructions {
		if err := tables.Validate(c.Sense, c.Relation); err != nil {
			return nil, err
		}
	}
	chapters, err := motionChapters(tokens, constructions)
	if err != nil {
		return nil, err
	}
	var evidence []hebrew.MotionEvidence
	for _, ch := range chapters {
		e, err := load(ch.book, ch.number, tokens)
		if err != nil {
			return nil, err
		}
		evidence = append(evidence, e...)
	}
	source := make([]hebrew.SourceSegment, len(tokens))
	ids := make([]string, len(tokens))
	for i, t := range tokens {
		source[i] = sourceSegment(t)
		ids[i] = t.WordID
	}
	matches, err := hebrew.MotionMatches(source, ids, evidence, constructions)
	if err != nil {
		return nil, err
	}
	return &motionPlan{matches, tables}, nil
}

type motionChapter struct {
	book   string
	number int
}

func motionChapters(tokens []pipeline.Token, constructions []hebrew.MotionConstruction) ([]motionChapter, error) {
	type lexicalPresence struct {
		verb, noun bool
		chapter    motionChapter
	}
	chapters := map[motionChapter]bool{}
	for _, c := range constructions {
		verses := map[string]lexicalPresence{}
		for _, t := range tokens {
			verb := t.Lang == c.Language && t.Lemma == c.VerbLemma && strings.HasPrefix(t.Morph, "Vq")
			noun := t.Lang == c.Language && t.Lemma == c.ComplementLemma && strings.HasPrefix(t.Morph, "N") && !strings.HasPrefix(t.Morph, "Np")
			if !verb && !noun {
				continue
			}
			parts := strings.Split(t.Ref, ".")
			if len(parts) != 5 || parts[0] == "" || strings.ContainsFunc(parts[0], unicode.IsSpace) {
				return nil, fmt.Errorf("invalid motion reference %q", t.Ref)
			}
			for _, p := range parts[1:] {
				for _, r := range p {
					if r < '0' || r > '9' {
						return nil, fmt.Errorf("invalid motion reference %q", t.Ref)
					}
				}
				n, err := strconv.Atoi(p)
				if err != nil || n < 1 {
					return nil, fmt.Errorf("invalid motion reference %q", t.Ref)
				}
			}
			ch, _ := strconv.Atoi(parts[1])
			key := strings.Join(parts[:3], ".")
			v := verses[key]
			v.verb = v.verb || verb
			v.noun = v.noun || noun
			v.chapter = motionChapter{parts[0], ch}
			verses[key] = v
		}
		for _, v := range verses {
			if v.verb && v.noun {
				chapters[v.chapter] = true
			}
		}
	}
	result := make([]motionChapter, 0, len(chapters))
	for ch := range chapters {
		result = append(result, ch)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].book != result[j].book {
			return result[i].book < result[j].book
		}
		return result[i].number < result[j].number
	})
	return result, nil
}

func glossBookData(tokens []pipeline.Token, glossaries map[string][]pipeline.GlossaryEntry, conjugator pipeline.Conjugator,
	negative func(string) pipeline.Conjugator, dataDir, output string, load motionLoader) error {
	plan, err := prepareMotion(tokens, dataDir, load)
	if err != nil {
		return err
	}
	tables, err := portuguese.ReadTables(dataDir)
	if err != nil {
		return err
	}
	glossed, err := glossTokens(tokens, glossaries, conjugator, negative, tables, plan)
	if err != nil {
		return err
	}
	return pipeline.WriteGlossed(output, glossed)
}
