package portuguese

import "strings"

const (
	genderMasculine = "m"
	genderFeminine  = "f"
	numberSingular  = "s"
	numberPlural    = "p"
	numberDual      = "d"
	byteSingular    = 's'
	bytePlural      = 'p'
	byteDual        = 'd'
	emptyForm       = "-"
	toPreposition   = "para"
)

type NominalTables struct {
	nouns       map[string]nounForm
	articles    map[string]string
	possessives map[string]map[string]string
}

func (t NominalTables) Realize(noun, article, possessive string, targetNumber byte) (string, string, string, bool) {
	form, ok := t.nouns[noun]
	if !ok {
		return "", "", "", false
	}
	number := numberSingular
	translatedNoun := form.singular
	if targetNumber == bytePlural {
		if form.plural == "" || form.plural == emptyForm {
			return "", "", "", false
		}
		number = numberPlural
		translatedNoun = form.plural
	} else if targetNumber != byteSingular && targetNumber != byteDual {
		return "", "", "", false
	}
	translatedArticle := article
	if article != "" && article != emptyForm {
		translatedArticle = t.articles[form.gender+"/"+number]
		if translatedArticle == "" {
			return "", "", "", false
		}
		if !isDefiniteArticle(article, t.articles) {
			return "", "", "", false
		}
		if strings.HasPrefix(article, toPreposition+" ") {
			translatedArticle = toPreposition + " " + translatedArticle
		}
	}
	translatedPossessive := possessive
	if possessive != "" && possessive != emptyForm {
		forms := t.possessives[possessive]
		translatedPossessive = forms[form.gender+"/"+number]
		if translatedPossessive == "" {
			return "", "", "", false
		}
	}
	return translatedNoun, translatedArticle, translatedPossessive, true
}

func isDefiniteArticle(article string, articles map[string]string) bool {
	for _, definite := range articles {
		if article == definite || article == toPreposition+" "+definite {
			return true
		}
	}
	return false
}
