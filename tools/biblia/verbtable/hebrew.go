package verbtable

var (
	// Persons are ordered as I, you, he/she, we, you, they.
	suffixedPersons = []string{"1cs", "2ms", "2fs", "3ms", "3fs", "1cp", "2mp", "2fp", "3cp"}
	prefixedPersons = []string{"1cs", "2ms", "2fs", "3ms", "3fs", "1cp", "2mp", "2fp", "3mp", "3fp"}
	participleSlots = []string{"ms", "fs", "mp", "fp"}
)

var Hebrew = Language{
	Stems: []string{
		"qal", "niphal", "piel", "pual", "hiphil", "hophal", "hithpael",
		"qal_passive", "polel", "polal", "hithpolel", "poel", "poal", "palel", "pulal",
		"pilel", "pilpel", "polpal", "hithpalpel", "nithpael", "pealal", "hothpaal",
		"tiphil", "hishtaphel", "hithpoel",
	},
	Forms: []Form{
		{Name: "perfect", Slots: suffixedPersons},
		{Name: "weqatal", Slots: suffixedPersons},
		{Name: "imperfect", Slots: prefixedPersons},
		{Name: "wayyiqtol", Slots: prefixedPersons},
		{Name: "cohortative", Slots: []string{"1cs", "1cp"}},
		{Name: "jussive", Slots: []string{"2ms", "2fs", "3ms", "3fs", "2mp", "2fp", "3mp", "3fp"}},
		{Name: "imperative", Slots: []string{"2ms", "2fs", "2mp", "2fp"}},
		{Name: "participle_active", Slots: participleSlots},
		{Name: "participle_passive", Slots: participleSlots},
		{Name: "infinitive_construct"},
		{Name: "infinitive_absolute"},
	},
}

// HebrewStemCodes maps the stem letter of the OSHM morphology codes to the stem name.
var HebrewStemCodes = map[byte]string{
	'q': "qal", 'N': "niphal", 'p': "piel", 'P': "pual", 'h': "hiphil", 'H': "hophal", 't': "hithpael",
	'Q': "qal_passive", 'o': "polel", 'O': "polal", 'r': "hithpolel", 'm': "poel", 'M': "poal",
	'k': "palel", 'K': "pulal", 'i': "pilel", 'l': "pilpel", 'L': "polpal", 'f': "hithpalpel",
	'D': "nithpael", 'j': "pealal", 'u': "hothpaal", 'c': "tiphil", 'v': "hishtaphel", 'z': "hithpoel",
}
