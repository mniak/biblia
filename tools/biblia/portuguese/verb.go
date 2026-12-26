// Package portuguese holds everything in the verb generator that depends on the target language being Portuguese.
package portuguese

import (
	"fmt"
	"strings"
)

// endings lists, for each verb class, the suffixes added to the stem.
type endings struct {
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
		preterite:   [6]string{"ei", "aste", "ou", "amos", "astes", "aram"},
		future:      [6]string{"arei", "arás", "ará", "aremos", "areis", "arão"},
		subjunctive: [6]string{"e", "es", "e", "emos", "eis", "em"},
		imperative:  [2]string{"a", "ai"},
		gerund:      "ando",
		participle:  "ad",
	},
	"er": {
		preterite:   [6]string{"i", "este", "eu", "emos", "estes", "eram"},
		future:      [6]string{"erei", "erás", "erá", "eremos", "ereis", "erão"},
		subjunctive: [6]string{"a", "as", "a", "amos", "ais", "am"},
		imperative:  [2]string{"e", "ei"},
		gerund:      "endo",
		participle:  "id",
	},
	"ir": {
		preterite:   [6]string{"i", "iste", "iu", "imos", "istes", "iram"},
		future:      [6]string{"irei", "irás", "irá", "iremos", "ireis", "irão"},
		subjunctive: [6]string{"a", "as", "a", "amos", "ais", "am"},
		imperative:  [2]string{"e", "i"},
		gerund:      "indo",
		participle:  "id",
	},
	// based on "pôr" and its compounds
	"or": {
		preterite:   [6]string{"us", "useste", "ôs", "usemos", "usestes", "useram"},
		future:      [6]string{"orei", "orás", "orá", "oremos", "oreis", "orão"},
		subjunctive: [6]string{"onha", "onhas", "onha", "onhamos", "onhais", "onham"},
		imperative:  [2]string{"õe", "onde"},
		gerund:      "ondo",
		participle:  "ost",
	},
}

type verb struct {
	stem, class, rest string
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
			return verb{stem: string(runes[:len(runes)-2]), class: class, rest: rest}, nil
		}
	}
	return verb{}, fmt.Errorf("not a Portuguese infinitive: %q", base)
}
