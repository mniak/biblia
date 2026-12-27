package macula

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const header = "xml:id\tref\ttext\tstrongnumberx\tstronglemma\tsdbh\tenglish\tmorph\tlang\n"

func TestParse(t *testing.T) {
	source := header +
		"o1\tRUT 1:1!7\tבָּ\t0871a\tבְּ\t\tin\tRd\tH\n" +
		"o1ה\tRUT 1:1!7\t\t1886a\tהַ\t\tthe\tTd\tH\n" +
		"o2\tRUT 1:1!7\tאָ֑רֶץ\t0776\tאֶרֶץ\t000715\tland\tNcbsa\tH\n" +
		"o3\tRUT 1:2!1\tוַ\t2050b\tוְ\t\tand\tC\tH\n" +
		"o4\tGEN 1:1!1\tבְּ\t0871a\tבְּ\t\tin\tR\tH\n"

	tokens, err := Parse(strings.NewReader(source), "RUT")

	require.NoError(t, err)
	var got []string
	for _, tk := range tokens {
		got = append(got, strings.Join([]string{tk.Ref, tk.Lemma, tk.Text, tk.Morph, tk.English, tk.TranslitAcademic}, "|"))
	}
	assert.Equal(t, []string{
		"RUT.1.1.7.1|871a|בָּ|Rd|in|bā",
		"RUT.1.1.7.2|1886a||Td|the|",
		"RUT.1.1.7.3|776|אָ֑רֶץ|Ncbsa|land|ʾāreṣ",
		"RUT.1.2.1.1|2050b|וַ|C|and|wa",
	}, got)

	_, err = Parse(strings.NewReader(source), "EXO")
	assert.Error(t, err)
	_, err = Parse(strings.NewReader("ref\ttext\n"), "RUT")
	assert.Error(t, err)
}

func TestParse_WholeTable(t *testing.T) {
	data, err := os.ReadFile("../../../assets/macula-hebrew/macula-hebrew.tsv")
	if os.IsNotExist(err) {
		t.Skip("run \"biblia build\" to download the table")
	}
	require.NoError(t, err)

	total := 0
	for _, book := range Books {
		tokens, err := Parse(strings.NewReader(string(data)), book)
		require.NoError(t, err, book)
		total += len(tokens)
	}

	assert.Equal(t, strings.Count(strings.TrimRight(string(data), "\n"), "\n"), total)
}
