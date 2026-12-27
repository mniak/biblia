package portuguese

import (
	"testing"

	"github.com/mniak/biblia/tools/biblia/bible"
	"github.com/mniak/biblia/tools/biblia/hebrew"
	"github.com/stretchr/testify/assert"
)

var (
	_ bible.Transliterator      = PhoneticTransliterator()
	_ bible.ChunkTransliterator = PhoneticTransliterator()
)

type example struct{ word, academic, simple, phonetic string }

var examples = map[string][]example{
	"initial sheva is pronounced": {
		{"בְּרֵאשִׁ֖ית", "bərēʾšîṯ", "bereshit", "berechít"},
		{"שְׁפֹ֣ט", "šəp̄ōṭ", "shefot", "chefôt"},
		{"יְהוּדָ֗ה", "yəhûḏâ", "yehuda", "iehudá"},
		{"שְׁנֵ֥י", "šənê", "shene", "chené"},
		{"יְלָדֶ֖יהָ", "yəlāḏêhā", "yeladeha", "ieladéha"},
	},
	"final sheva is silent": {
		{"מֶ֖לֶךְ", "meleḵ", "melekh", "mélerr"},
		{"וַיֵּ֨לֶךְ", "wayyēleḵ", "vayelekh", "vaiélerr"},
		{"אַ֣תְּ", "ʾatt", "at", "at"},
	},
	"sheva after a short vowel is silent": {
		{"מַחְל֤וֹן", "maḥlôn", "machlon", "marrlôn"},
		{"אֶפְרָתִ֔ים", "ʾep̄rāṯîm", "efratim", "efratím"},
		{"וַיְהִ֗י", "wayhî", "vayhi", "vaihí"},
		{"וַיִּשְׂא֣וּ", "wayyiśʾû", "vayisu", "vaisú"},
		{"אִשְׁתּ֖וֹ", "ʾištô", "ishto", "ichtô"},
		{"וּשְׁנֵ֥י", "ûšnê", "ushne", "uchné"},
	},
	"sheva after a long vowel is pronounced": {
		{"שֹׁפְטִ֔ים", "šōp̄əṭîm", "shofetim", "chofetím"},
		{"הָֽיְתָ֗ה", "hāyəṯâ", "hayeta", "haietá"},
		{"הֹלְכ֖וֹת", "hōləḵôṯ", "holekhot", "holerrôt"},
	},
	"second of two shevas is pronounced": {
		{"יִשְׁמְר֖וּ", "yišmərû", "yishmeru", "ichmerú"},
		{"תֵּלַ֣כְנָה", "tēlaḵnâ", "telakhna", "telárrna"},
		{"תִּמְצֶ֤אןָ", "timṣeʾnā", "timtsena", "timtséna"},
	},
	"sheva under a doubled or repeated letter is pronounced": {
		{"הַֽמְדַבְּרִ֖ים", "hamḏabbərîm", "hamdaberim", "hamdaberím"},
		{"הַֽלְלוּ", "haləlû", "halelu", "halelu"},
	},
	"dagesh changes the sound of b, k and p": {
		{"בֵּ֧ית", "bêṯ", "bet", "bét"},
		{"אָ֣ב", "ʾāḇ", "av", "av"},
		{"כִּ֤י", "kî", "ki", "ki"},
		{"לְכִ֣י", "ləḵî", "lekhi", "lerrí"},
		{"פָקַ֤ד", "p̄āqaḏ", "faqad", "fakád"},
		{"פִּ֖י", "pî", "pi", "pi"},
	},
	"dagesh forte": {
		{"הַשָּׁמַ֖יִם", "haššāmayim", "hashamayim", "hachamáim"},
		{"הָֽאִשָּׁ֔ה", "hāʾiššâ", "haisha", "haichá"},
		{"כַלֹּתֶ֔יהָ", "ḵallōṯêhā", "khaloteha", "ralotéha"},
	},
	"aspirated sounds": {
		{"אַהֲבָ֑ה", "ʾahăḇâ", "ahava", "ahavá"},
		{"חֶ֗סֶד", "ḥeseḏ", "chessed", "réssed"},
		{"לֶ֣חֶם", "leḥem", "lechem", "lérrem"},
		{"הַיּ֔וֹם", "hayyôm", "hayom", "haiôm"},
		{"לָ֔הּ", "lāh", "lah", "lah"},
		{"אֱלֹהַ֖יִךְ", "ʾĕlōhayiḵ", "elohayikh", "eloháirr"},
	},
	"furtive patah": {
		{"ר֖וּחַ", "rûaḥ", "ruach", "ṙúarr"},
		{"נ֗וֹחַ", "nôaḥ", "noach", "nôarr"},
		{"גָּבֹ֗הַּ", "gāḇōah", "gavoah", "gavôah"},
		{"רֵ֔עַ", "rēaʿ", "rea", "ṙéa"},
	},
	"resh": {
		{"ר֑וּת", "rûṯ", "rut", "ṙut"},
		{"יִשְׂרָאֵ֑ל", "yiśrāʾēl", "yisrael", "isṙaél"},
		{"א֑וֹר", "ʾôr", "or", "ôr"},
		{"שָׂרָ֖ה", "śārâ", "sara", "sará"},
		{"בָּרָ֣א", "bārāʾ", "bara", "bará"},
	},
	"vowel letters": {
		{"תֹ֙הוּ֙", "ṯōhû", "tohu", "tôhu"},
		{"מוֹאָ֔ב", "môʾāḇ", "moav", "moáv"},
		{"בָנָֽיו", "ḇānāyw", "vanav", "vanáv"},
		{"שְׂדֵ֣ה", "śəḏê", "sede", "sedé"},
		{"נָעֳמִ֑י", "noʿŏmî", "noomi", "noomí"},
		{"מִצְוֹ֖ת", "miṣwōṯ", "mitsvot", "mitsvôt"},
	},
	"qamats qatan": {
		{"חָכְמָ֖ה", "ḥoḵmâ", "chokhma", "rorrmá"},
		{"וַיָּ֥מָת", "wayyāmoṯ", "vayamot", "vaiámot"},
		{"וַתָּ֖שָׁב", "wattāšoḇ", "vatashov", "vatáchov"},
		{"כָּל־", "kol", "kol", "kol"},
		{"צָהֳרָ֑יִם", "ṣohŏrāyim", "tsohorayim", "tsohoráim"},
	},
	"words of Ruth": {
		{"רָעָ֖ב", "rāʿāḇ", "raav", "ṙaáv"},
		{"בָּאָ֑רֶץ", "bāʾāreṣ", "baarets", "baárets"},
		{"אִ֜ישׁ", "ʾîš", "ish", "ich"},
		{"לָגוּר֙", "lāḡûr", "lagur", "lagúr"},
		{"בִּשְׂדֵ֣י", "biśḏê", "bisde", "bisdé"},
		{"אִשְׁתּוֹ", "ʾištô", "ishto", "ichto"},
		{"כִלְיוֹן֙", "ḵilyôn", "khilyon", "riliôn"},
		{"וַתִּשָּׁאֵ֥ר", "wattiššāʾēr", "vatishaer", "vatichaér"},
		{"נָשִׁים֙", "nāšîm", "nashim", "nachím"},
		{"מֹֽאֲבִיּ֔וֹת", "mōʾăḇiyyôṯ", "moaviyot", "moaviiôt"},
		{"וַיֵּ֥שְׁבוּ", "wayyēšḇû", "vayeshvu", "vaiéchvu"},
		{"שָׁנִֽים", "šānîm", "shanim", "chaním"},
		{"וַתָּ֤קָם", "wattāqom", "vataqom", "vatákom"},
		{"שָֽׁמְעָה֙", "šāməʿâ", "shamea", "chameá"},
		{"יְהוָה֙", "yəhwâ", "yehva", "iehvá"},
		{"עַמּ֔וֹ", "ʿammô", "amo", "amô"},
		{"לָֽחֶם", "lāḥem", "lachem", "lárrem"},
		{"וַתֵּצֵ֗א", "wattēṣēʾ", "vatetse", "vatetsé"},
	},
	"single s between vowels": {
		{"חֶ֗סֶד", "ḥeseḏ", "chessed", "réssed"},
		{"יוֹסֵ֥ף", "yôsēp̄", "yossef", "iosséf"},
		{"עָשִׂ֖יתִי", "ʿāśîṯî", "assiti", "assíti"},
		{"כִּסֵּ֖א", "kissēʾ", "kisse", "kissé"},
		{"סוּס֙", "sûs", "sus", "sus"},
		{"יִסְעוּ֙", "yisʿû", "yisu", "isú"},
		{"אֶ֫רֶץ", "ʾereṣ", "erets", "érets"},
	},
	"other words": {
		{"אֱלֹהִ֑ים", "ʾĕlōhîm", "elohim", "elohím"},
		{"הָאָֽרֶץ׃", "hāʾāreṣ", "haarets", "haárets"},
		{"אֱלִימֶ֖לֶךְ", "ʾĕlîmeleḵ", "elimelekh", "elimélerr"},
		{"בֹּ֫עַז", "bōʿaz", "boaz", "bôaz"},
		{"עָרְפָּ֔ה", "ʿorpâ", "orpa", "orpá"},
		{"יְרוּשָׁלִַ֖ם", "yərûšālaim", "yerushalaim", "ieruchaláim"},
		{"עַל־פְּנֵ֣י", "ʿal-pənê", "al-pene", "al-pené"},
		{"גֹּאֵ֖ל", "gōʾēl", "goel", "goél"},
		{"שָׂדֶ֑ה", "śāḏê", "sade", "sadé"},
	},
}

func TestTransliterators(t *testing.T) {
	for name, list := range examples {
		t.Run(name, func(t *testing.T) {
			for _, e := range list {
				assert.Equal(t, e.academic, hebrew.AcademicTransliterator().TransliterateWord(e.word), "academic %s", e.word)
				assert.Equal(t, e.simple, hebrew.SimpleTransliterator().TransliterateWord(e.word), "simple %s", e.word)
				assert.Equal(t, e.phonetic, PhoneticTransliterator().TransliterateWord(e.word), "phonetic %s", e.word)
			}
		})
	}
}

func TestTransliterators_Chunks(t *testing.T) {
	tests := []struct {
		name             string
		segments         []string
		from, to         int
		simple, phonetic string
	}{
		{"prefix alone", []string{"וַ", "יְהִ֗י"}, 0, 1, "va", "va"},
		{"sheva opening a chunk is pronounced", []string{"וַ", "יְהִ֗י"}, 1, 2, "yehi", "iehí"},
		{"whole word", []string{"וַ", "יְהִ֗י"}, 0, 2, "vayhi", "vaihí"},
		{"stem before its suffix", []string{"וְ", "אִשְׁתּ֖", "וֹ"}, 1, 2, "isht", "icht"},
		{"suffix alone", []string{"וְ", "אִשְׁתּ֖", "וֹ"}, 2, 3, "o", "ô"},
		{"dagesh forte after an article", []string{"הַ", "שֹּׁפְטִ֔ים"}, 0, 2, "hashofetim", "hachofetím"},
		{"yod after a hiriq prefix", []string{"בִּ", "ימֵי֙"}, 1, 2, "yeme", "iemé"},
		{"yod together with its prefix", []string{"בִּ", "ימֵי֙"}, 0, 2, "bime", "bimé"},
		{"he after n is not read as nh", []string{"מִנְהָ֑ג"}, 0, 1, "minhag", "min-hág"},
		{"word initial r", []string{"וְ", "רוּת֙"}, 1, 2, "rut", "ṙut"},
		{"aspirated sound opening a chunk", []string{"לָ", "הֶ֗ם"}, 1, 2, "hem", "hém"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.simple, hebrew.SimpleTransliterator().TransliterateChunk(test.segments, test.from, test.to))
			assert.Equal(t, test.phonetic, PhoneticTransliterator().TransliterateChunk(test.segments, test.from, test.to))
		})
	}
}

func TestAcademic_DoubledLetterOpeningAChunk(t *testing.T) {
	segments := []string{"וַ", "תֹּ֥אמֶר"}

	assert.Equal(t, "tōʾmer", hebrew.AcademicTransliterator().TransliterateChunk(segments, 1, 2))
	assert.Equal(t, "wattōʾmer", hebrew.AcademicTransliterator().TransliterateChunk(segments, 0, 2))
}

func TestTransliterators_Empty(t *testing.T) {
	for _, word := range []string{"", "׃", "abc"} {
		assert.Empty(t, PhoneticTransliterator().TransliterateWord(word), word)
		assert.Empty(t, hebrew.SimpleTransliterator().TransliterateWord(word), word)
		assert.Empty(t, hebrew.AcademicTransliterator().TransliterateWord(word), word)
	}
}
