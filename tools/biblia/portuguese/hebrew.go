package portuguese

import (
	"strings"

	"github.com/mniak/biblia/tools/biblia/verbtable"
)

var persons = map[string]int{
	"1cs": 0, "2ms": 1, "2fs": 1, "3ms": 2, "3fs": 2, "1cp": 3, "2mp": 4, "2fp": 4, "3mp": 5, "3fp": 5, "3cp": 5,
}

var participles = map[string]string{"ms": "o", "fs": "a", "mp": "os", "fp": "as"}

// FillHebrew drafts every form of a Hebrew stem from a Portuguese infinitive, following only the regular rules.
func FillHebrew(stem *verbtable.Stem, base string) error {
	v, err := parse(base)
	if err != nil {
		return err
	}
	class := classes[v.class]
	word := func(ending string) string { return v.stem + ending + v.rest }

	stem.Base = base
	for _, form := range verbtable.Hebrew.Forms {
		values := stem.Values[form.Name]
		if len(form.Slots) == 0 {
			values[""] = base
			continue
		}
		for _, slot := range form.Slots {
			person := persons[slot]
			switch form.Name {
			case "perfect":
				values[slot] = word(class.preterite[person])
			case "weqatal", "imperfect":
				values[slot] = word(class.future[person])
			case "wayyiqtol":
				values[slot] = word(class.preterite[person])
			case "cohortative", "jussive":
				values[slot] = "que " + word(class.subjunctive[person])
			case "imperative":
				values[slot] = word(class.imperative[strings.Index("sp", slot[2:])])
			case "participle_active":
				values[slot] = word(class.gerund)
			case "participle_passive":
				values[slot] = word(class.participle + participles[slot])
			}
		}
	}
	return nil
}
