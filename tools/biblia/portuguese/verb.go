// Package portuguese holds everything that depends on the target language being Portuguese.
package portuguese

import (
	"fmt"
	"strings"
)

// endings lists, for each verb class, the suffixes added to the stem.
type endings struct {
	// present has only the third persons, singular and plural
	present     [2]string
	preterite   [6]string
	future      [6]string
	subjunctive [6]string
	imperative  [2]string
	gerund      string
	participle  string
}

// Persons: I, you, he, we, you (plural), they.
var classes = map[string]endings{
	"ar": {
		present:     [2]string{"a", "am"},
		preterite:   [6]string{"ei", "aste", "ou", "amos", "astes", "aram"},
		future:      [6]string{"arei", "arás", "ará", "aremos", "areis", "arão"},
		subjunctive: [6]string{"e", "es", "e", "emos", "eis", "em"},
		imperative:  [2]string{"a", "ai"},
		gerund:      "ando",
		participle:  "ad",
	},
	"er": {
		present:     [2]string{"e", "em"},
		preterite:   [6]string{"i", "este", "eu", "emos", "estes", "eram"},
		future:      [6]string{"erei", "erás", "erá", "eremos", "ereis", "erão"},
		subjunctive: [6]string{"a", "as", "a", "amos", "ais", "am"},
		imperative:  [2]string{"e", "ei"},
		gerund:      "endo",
		participle:  "id",
	},
	"ir": {
		present:     [2]string{"e", "em"},
		preterite:   [6]string{"i", "iste", "iu", "imos", "istes", "iram"},
		future:      [6]string{"irei", "irás", "irá", "iremos", "ireis", "irão"},
		subjunctive: [6]string{"a", "as", "a", "amos", "ais", "am"},
		imperative:  [2]string{"e", "i"},
		gerund:      "indo",
		participle:  "id",
	},
	// only "pôr" and its compounds end like this, and their forms come from their tables
	"or": {
		present:     [2]string{"o", "oem"},
		preterite:   [6]string{"oi", "oste", "oou", "omos", "ostes", "oram"},
		future:      [6]string{"orei", "orás", "orá", "oremos", "oreis", "orão"},
		subjunctive: [6]string{"oa", "oas", "oa", "oamos", "oais", "oam"},
		imperative:  [2]string{"o", "oi"},
		gerund:      "ondo",
		participle:  "oid",
	},
}

type verb struct {
	stem, class, rest string
	// infinitive is the first word as written, accents included
	infinitive string
}

// parse splits "fazer o bem" into the stem "faz", the class "er" and the rest " o bem".
func parse(base string) (verb, error) {
	first, rest, hasRest := strings.Cut(base, " ")
	if hasRest {
		rest = " " + rest
	}
	runes := []rune(first)
	if len(runes) >= 2 {
		class := string(runes[len(runes)-2:])
		if class == "ôr" {
			class = "or"
		}
		if _, ok := classes[class]; ok {
			return verb{stem: string(runes[:len(runes)-2]), class: class, rest: rest, infinitive: first}, nil
		}
	}
	return verb{}, fmt.Errorf("not a Portuguese infinitive: %q", base)
}
