package morphhb

import (
	"os"
	"strings"
	"testing"

	"github.com/mniak/biblia/tools/biblia/pipeline"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParse_KetivQereAndSuffixes(t *testing.T) {
	source := `<osis><verse osisID="Ruth.1.8">
		<w lemma="c/802" morph="HC/Ncfsc/Sp3ms">וְ/אִשְׁתּ/וֹ</w>
		<w type="x-ketiv" lemma="6213 a" morph="HVqi3ms">יעשה</w>
		<note type="variant"><catchWord>יעשה</catchWord><rdg type="x-qere"><w lemma="6213 a" morph="HVqj3ms">יַעַשׂ</w></rdg></note>
		<note><w lemma="1" morph="HNcmsa">א</w></note>
		<w lemma="3068" morph="HNp">יְהוָה</w>
	</verse></osis>`

	tokens, err := Parse(strings.NewReader(source), "RUT")
	require.NoError(t, err)

	var got []string
	for _, tk := range tokens {
		got = append(got, tk.Ref+" "+tk.Lemma+" "+tk.KQ)
	}
	assert.Equal(t, []string{
		"RUT.1.8.1.1 c ",
		"RUT.1.8.1.2 802 ",
		"RUT.1.8.1.3 +Sp3ms ",
		"RUT.1.8.2.1 6213 a k",
		"RUT.1.8.3.1 6213 a q",
		"RUT.1.8.4.1 3068 ",
	}, got)
}

func TestParse_Ruth(t *testing.T) {
	file, err := os.Open("../../../assets/morphhb/wlc/Ruth.xml")
	require.NoError(t, err)
	defer file.Close()

	tokens, err := Parse(file, "RUT")
	require.NoError(t, err)

	verses := map[string]bool{}
	words := map[string]string{}
	for _, tk := range tokens {
		parts := strings.Split(tk.Ref, ".")
		verses[parts[1]+":"+parts[2]] = true
		words[strings.Join(parts[:4], ".")] = tk.KQ
	}
	count := map[string]int{}
	for _, kq := range words {
		count[kq]++
	}

	assert.Len(t, verses, 85)
	assert.Equal(t, 11, count[pipeline.Ketiv])
	assert.Equal(t, 1295, count[""]+count[pipeline.Qere])
}

func TestParse_WholeOldTestament(t *testing.T) {
	for book, filename := range FileNames {
		file, err := os.Open("../../../assets/morphhb/wlc/" + filename)
		require.NoError(t, err)

		tokens, err := Parse(file, book)
		file.Close()

		assert.NoError(t, err, book)
		assert.NotEmpty(t, tokens, book)
	}
}
