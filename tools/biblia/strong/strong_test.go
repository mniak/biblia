package strong

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDefine(t *testing.T) {
	dictionary, err := Parse(strings.NewReader(`<lexicon>
		<entry id="H776"><w pos="n-f">אֶרֶץ</w><source>from <w src="H1">x</w></source>
			<meaning>the <def>earth</def>
			(at large)</meaning><usage>land.</usage></entry>
		<entry id="H871"><w>אֲתָרִים</w><meaning>places</meaning></entry>
		<entry id="H9"><w>אָב</w><usage>only usage.</usage></entry>
	</lexicon>`))
	require.NoError(t, err)

	assert.Equal(t, "the earth (at large)", dictionary.Define("776", "אֶרֶץ"))
	assert.Equal(t, "the earth (at large)", dictionary.Define("776a", "ארץ"))
	assert.Equal(t, "only usage.", dictionary.Define("9", "אָב"))
	assert.Empty(t, dictionary.Define("871a", "בְּ"), "the number of a prefix is not a Strong number")
	assert.Empty(t, dictionary.Define("+x", "אָב"))
}

func TestParse_Lexicon(t *testing.T) {
	file, err := os.Open("../../../assets/hebrew-lexicon/HebrewStrong.xml")
	require.NoError(t, err)
	defer file.Close()

	dictionary, err := Parse(file)

	require.NoError(t, err)
	assert.Greater(t, len(dictionary), 8600)
	assert.Contains(t, dictionary.Define("776", "אֶרֶץ"), "earth")
	assert.Contains(t, dictionary.Define("1254a", "בָּרָא"), "create")
}
