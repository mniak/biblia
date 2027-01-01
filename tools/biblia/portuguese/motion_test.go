package portuguese

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mniak/biblia/tools/biblia/bible"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMotionRealization(t *testing.T) {
	tables, err := ReadMotionTables("../../../tables/portuguese")
	require.NoError(t, err)
	require.NoError(t, tables.Validate("descend", "destination"))
	require.Error(t, tables.Validate("missing", "destination"))
	require.Error(t, tables.Validate("descend", "missing"))
	for _, base := range []string{"cair", "descer", "", "-", "Cair", " cair", "cair ", "cair cedo", "caiu", "outro"} {
		for _, article := range []string{"o", "a", "para a", "", "-", "O", " a", "a ", "custom phrase"} {
			for _, noun := range []string{"eira", "", "-", "Eira", " eira", "eira ", "outra", "a eira"} {
				b, a, ok := tables.Realize("descend", "destination", base, article, noun)
				eligible := (base == "cair" || base == "descer") && (article == "o" || article == "a" || article == "para a") && noun == "eira"
				assert.Equal(t, eligible, ok)
				if ok {
					assert.Equal(t, "descer", b)
					assert.Equal(t, "para a", a)
					b2, a2, ok2 := tables.Realize("descend", "destination", b, a, noun)
					assert.True(t, ok2)
					assert.Equal(t, b, b2)
					assert.Equal(t, a, a2)
				} else {
					assert.Empty(t, b)
					assert.Empty(t, a)
				}
			}
		}
	}
	c := regular(t)
	for _, test := range []struct{ morph, want string }{{"Vqq2fs", "descerás"}, {"Vqw3fs", "desceu"}, {"Vqj3ms", "que desça"}} {
		got, ok := c.Conjugate("descer", test.morph)
		assert.True(t, ok)
		assert.Equal(t, test.want, got)
	}
	c, err = Conjugator(tablesForMotionTest(t), bible.VerbForm{Verb: "descer", Form: "perfect", Person: "3s", Translated: "desceu explicitamente"})
	require.NoError(t, err)
	got, ok := c.Conjugate("descer", "Vqw3fs")
	assert.True(t, ok)
	assert.Equal(t, "desceu explicitamente", got)
}

func tablesForMotionTest(t *testing.T) Tables { t.Helper(); return tables(t) }

func TestMotionTablesInvalid(t *testing.T) {
	names := []string{verbSensesTable, relationsTable, nounsTable, articlesTable}
	for _, test := range []struct{ file, old, new string }{
		{verbSensesTable, "descer", "casa"}, {verbSensesTable, "descer", "descer cedo"}, {nounsTable, "eira\tf\ts\t", "eira\tx\ts\t"},
		{nounsTable, "\tf\ts\t", "\tf\tp\t"}, {nounsTable, "eira\tf\ts\teira\t-", "eira\tf\ts\teiras\t-"},
		{articlesTable, "\ta", "\t"}, {relationsTable, "para", " para"},
	} {
		dir := t.TempDir()
		for _, name := range names {
			data, err := os.ReadFile(filepath.Join("../../../tables/portuguese", name))
			require.NoError(t, err)
			if name == test.file {
				data = []byte(strings.Replace(string(data), test.old, test.new, 1))
			}
			require.NoError(t, os.WriteFile(filepath.Join(dir, name), data, 0o644))
		}
		_, err := ReadMotionTables(dir)
		require.Error(t, err, "%+v", test)
	}
	for _, target := range names {
		for _, duplicate := range []bool{false, true} {
			dir := t.TempDir()
			for _, name := range names {
				if name == target && !duplicate {
					continue
				}
				data, err := os.ReadFile(filepath.Join("../../../tables/portuguese", name))
				require.NoError(t, err)
				if name == target {
					data = append(data, []byte(strings.Split(string(data), "\n")[1]+"\n")...)
				}
				require.NoError(t, os.WriteFile(filepath.Join(dir, name), data, 0o644))
			}
			_, err := ReadMotionTables(dir)
			require.Error(t, err)
		}
	}
}
