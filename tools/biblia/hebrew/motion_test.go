package hebrew

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func motionFixture() ([]SourceSegment, []string, []MotionEvidence, []MotionConstruction) {
	return []SourceSegment{
		{Ref: "EXO.2.3.8.1", Lang: "H", Lemma: "2050b", Morph: "C"},
		{Ref: "EXO.2.3.8.2", Lang: "H", Lemma: "3381", Morph: "Vqq2fs"},
		{Ref: "EXO.2.3.9.1", Lang: "H", Lemma: "1886a", Morph: "Td"},
		{Ref: "EXO.2.3.9.2", Lang: "H", Lemma: "1637", Morph: "Ncbsa"},
	}, []string{"prefix", "verb", "article", "noun"}, []MotionEvidence{{"verb", "article", "noun"}}, []MotionConstruction{{"H", "3381", "verb", "qal", "1637", "noun", "descend", "destination"}}
}

func TestMotionMatches(t *testing.T) {
	source, ids, evidence, cs := motionFixture()
	original := slices.Clone(source)
	for _, mode := range "pqiw" {
		for _, ending := range []string{"1cs", "1cp", "2ms", "2fs", "2mp", "2fp", "3ms", "3fs", "3cs", "3mp", "3fp", "3cp"} {
			source[1].Morph = "Vq" + string(mode) + ending
			got, err := MotionMatches(source, ids, evidence, cs)
			require.NoError(t, err)
			assert.Equal(t, []MotionMatch{{1, 2, 3, "descend", "destination"}}, got)
		}
	}
	source = original
	bare := slices.Clone(source[1:])
	bare[0].Ref = "EXO.2.3.8.1"
	got, err := MotionMatches(bare, ids[1:], evidence, cs)
	require.NoError(t, err)
	require.Len(t, got, 1)
	got, err = MotionMatches(source, ids, nil, cs)
	require.NoError(t, err)
	assert.Empty(t, got)
	for _, morph := range []string{"Vqj2fs", "Vqh1cs", "Vqv2fs", "Vqc", "Vqrmsa", "Vqsmsa", "Vhp3ms", "VHp3ms", "Vqp2cs", "Vqp3md", "Vqp2f", "Vqp2fsx", "HVqp2fs", "Vxp2fs"} {
		bad := slices.Clone(source)
		bad[1].Morph = morph
		got, err := MotionMatches(bad, ids, evidence, cs)
		require.NoError(t, err)
		assert.Empty(t, got, morph)
	}
	for _, test := range []struct {
		index        int
		field, value string
	}{
		{0, "lemma", "other"}, {0, "morph", "R"}, {1, "lemma", "5307"}, {2, "lemma", "other"}, {2, "morph", "To"}, {3, "lemma", "other"}, {3, "morph", "Ncmsa"},
		{1, "ref", "EXO.2.3.8.1"}, {2, "ref", "EXO.2.3.9.2"}, {3, "ref", "EXO.2.3.9.3"}, {3, "ref", "EXO.2.4.9.2"}, {3, "ref", "GEN.2.3.9.2"}, {3, "ref", "bad"},
	} {
		bad := slices.Clone(source)
		switch test.field {
		case "lemma":
			bad[test.index].Lemma = test.value
		case "morph":
			bad[test.index].Morph = test.value
		case "ref":
			bad[test.index].Ref = test.value
		}
		got, err := MotionMatches(bad, ids, evidence, cs)
		require.NoError(t, err)
		assert.Empty(t, got, "%+v", test)
	}
	for i := range source {
		for _, lang := range []string{"", "A", "G", "h"} {
			bad := slices.Clone(source)
			bad[i].Lang = lang
			got, err := MotionMatches(bad, ids, evidence, cs)
			require.NoError(t, err)
			assert.Empty(t, got)
		}
	}
	for _, word := range []string{"10", "7", "08"} {
		bad := slices.Clone(source)
		bad[2].Ref = "EXO.2.3." + word + ".1"
		bad[3].Ref = "EXO.2.3." + word + ".2"
		got, err := MotionMatches(bad, ids, evidence, cs)
		require.NoError(t, err)
		assert.Empty(t, got)
	}
	for _, position := range []int{1, 2, 3, 4} {
		bad := slices.Insert(slices.Clone(source), position, SourceSegment{Ref: "EXO.2.3.9.3", Lang: "H", Lemma: "853", Morph: "To"})
		badIDs := slices.Insert(slices.Clone(ids), position, "interposed")
		got, err := MotionMatches(bad, badIDs, evidence, cs)
		require.NoError(t, err)
		assert.Empty(t, got)
	}
	bad := append(slices.Clone(source), SourceSegment{Ref: "EXO.2.3.10.1", Lang: "H"}, source[2], source[3])
	got, err = MotionMatches(bad, append(slices.Clone(ids), "barrier", "a2", "n2"), evidence, cs)
	require.NoError(t, err)
	assert.Empty(t, got)
	_, err = MotionMatches(source, ids[:3], evidence, cs)
	require.Error(t, err)
	_, err = MotionMatches(source, []string{"prefix", "verb", "verb", "noun"}, evidence, cs)
	require.Error(t, err)
	_, err = MotionMatches(source, ids, []MotionEvidence{{"missing", "article", "noun"}}, cs)
	require.Error(t, err)
	assert.Equal(t, original, source)
}

func TestMotionConstructionData(t *testing.T) {
	data, err := os.ReadFile("../../../tables/hebrew/motion_constructions.tsv")
	require.NoError(t, err)
	cs, err := ReadMotionConstructions("../../../tables/hebrew/motion_constructions.tsv")
	require.NoError(t, err)
	require.Len(t, cs, 1)
	for _, text := range []string{
		"bad\n", strings.Replace(string(data), "\tqal\t", "\thiphil\t", 1), strings.Replace(string(data), "H\t3381", "G\t3381", 1),
		strings.Replace(string(data), "3381", "03381", 1), strings.Replace(string(data), "destination", " destination", 1),
		string(data) + strings.Split(string(data), "\n")[1] + "\n", strings.Replace(string(data), "\tdescend\t", "\t\t", 1),
	} {
		file := filepath.Join(t.TempDir(), "motion.tsv")
		require.NoError(t, os.WriteFile(file, []byte(text), 0o644))
		_, err := ReadMotionConstructions(file)
		require.Error(t, err)
	}
	_, err = ReadMotionConstructions(filepath.Join(t.TempDir(), "missing.tsv"))
	require.Error(t, err)
	source, ids, e, cs := motionFixture()
	source[1].Lemma = "42"
	source[3].Lemma = "43"
	cs[0].VerbLemma = "42"
	cs[0].ComplementLemma = "43"
	got, err := MotionMatches(source, ids, e, cs)
	require.NoError(t, err)
	assert.Len(t, got, 1, fmt.Sprint(got))
}
