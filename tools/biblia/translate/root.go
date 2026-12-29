package translate

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/mniak/biblia/tools/biblia/bible"
	"github.com/mniak/biblia/tools/biblia/macula"
	"github.com/mniak/biblia/tools/biblia/pipeline"
	"github.com/mniak/biblia/tools/biblia/portuguese"
	"github.com/mniak/biblia/tools/biblia/verbtable"
	"github.com/spf13/cobra"
)

const (
	maculaPath    = "assets/macula-hebrew/macula-hebrew.tsv"
	maculaGreek   = "assets/macula-greek/macula-greek.tsv"
	tokensDir     = "gen/intermediate/1-tokens"
	booknamesPath = "tables/booknames.tsv"
	verbsDir      = "tables/verbs"
	constantsPath = "tables/constants.tsv"
)

func Commands() []*cobra.Command {
	return []*cobra.Command{buildCmd(), glossaryCmd(), verbCmd(), serveCmd()}
}

func buildCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "build",
		Short: "Generate the text files and the site of every book in tables/booknames.tsv",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, args []string) {
			cobra.CheckErr(SetupSources(cmd))
			cobra.CheckErr(build(cmd))
		},
	}
}

func build(cmd *cobra.Command) error {
	books, err := pipeline.ReadBookNames(booknamesPath)
	if err != nil {
		return err
	}
	for _, b := range books {
		book := bookCode(b.Code)
		if err := importBook(book); err != nil {
			return err
		}
		if err := glossBook(cmd, book); err != nil {
			return err
		}
		if err := renderBook(cmd, book); err != nil {
			return err
		}
	}
	return buildSite(cmd)
}

func glossaryCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "glossary",
		Short: "Add the lemmas of every book of the sources to the glossary of each language",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, args []string) {
			cobra.CheckErr(updateGlossary(cmd))
		},
	}
	cmd.AddCommand(fillCmd())
	return cmd
}

func updateGlossary(cmd *cobra.Command) error {
	byLanguage, err := readSources(cmd)
	if err != nil {
		return err
	}
	for _, language := range pipeline.Languages {
		if err := pipeline.UpdateGlossary(glossaryPath(language), byLanguage[language]); err != nil {
			return err
		}
		cmd.Println(glossaryPath(language))
	}
	return nil
}

// readSources reads every book of the sources, grouped by original language.
func readSources(cmd *cobra.Command) (map[string][]pipeline.Token, error) {
	if err := SetupSources(cmd); err != nil {
		return nil, err
	}
	file, err := os.Open(maculaPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	old, err := macula.Parse(file, macula.Books...)
	if err != nil {
		return nil, err
	}
	greek, err := readGreek()
	if err != nil {
		return nil, err
	}
	byLanguage := map[string][]pipeline.Token{}
	for _, t := range append(old, greek...) {
		byLanguage[t.Language()] = append(byLanguage[t.Language()], t)
	}
	return byLanguage, nil
}

func readGreek() ([]pipeline.Token, error) {
	file, err := os.Open(maculaGreek)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return macula.ParseGreek(file)
}

func glossaryPath(language string) string {
	return filepath.Join(tablesDir, language, "glossary.tsv")
}

func importBook(book bible.BookCode) error {
	file, err := os.Open(maculaPath)
	if err != nil {
		return err
	}
	defer file.Close()

	tokens, err := macula.Parse(file, book)
	if err != nil {
		return err
	}
	return pipeline.WriteTokens(tokensPath(book), tokens)
}

func glossBook(cmd *cobra.Command, book bible.BookCode) error {
	tokens, err := pipeline.ReadTokens(tokensPath(book))
	if err != nil {
		return err
	}
	glossaries := map[string][]pipeline.GlossaryEntry{}
	for _, language := range pipeline.Languages {
		glossary, err := pipeline.ReadGlossary(glossaryPath(language))
		if err != nil {
			return err
		}
		glossaries[language] = glossary
	}
	forms, err := verbtable.ReadDir(verbsDir)
	if err != nil {
		return err
	}
	tables, err := portuguese.ReadTables(tablesDir)
	if err != nil {
		return err
	}
	conjugator, err := portuguese.Conjugator(tables, forms...)
	if err != nil {
		return fmt.Errorf("%s: %w", verbsDir, err)
	}
	negativeConjugator := func(translation string) pipeline.Conjugator {
		return conjugator.WithNegativeJussive(translation)
	}
	loader, err := macula.NewLowfatLoader("assets/macula-hebrew/lowfat", cmd.ErrOrStderr())
	if err != nil {
		return err
	}
	return glossBookData(tokens, glossaries, conjugator, negativeConjugator, tablesDir, glossedPath(book), loader.Load)
}

func renderBook(cmd *cobra.Command, code bible.BookCode) error {
	constants, err := pipeline.ReadConstants(constantsPath, "chapter")
	if err != nil {
		return err
	}
	book, coverage, err := assembleBook(code)
	if err != nil {
		return err
	}
	usfm := filepath.Join("gen/output/usfm", book.Code+".usfm")
	if err := pipeline.WriteText(usfm, pipeline.USFM(book)); err != nil {
		return err
	}
	plaintext := filepath.Join("gen/output/plaintext", book.Code+".txt")
	if err := pipeline.WriteText(plaintext, pipeline.PlainText(book, constants["chapter"])); err != nil {
		return err
	}
	debug := filepath.Join("gen/output/debug", book.Code+".md")
	if err := pipeline.WriteText(debug, pipeline.DebugMarkdown(book, constants["chapter"])); err != nil {
		return err
	}
	cmd.Printf("%s: %d/%d segments translated (%.1f%%)\n", book.Code, coverage.Translated, coverage.Total, coverage.Percent())
	return nil
}

func assembleBook(code bible.BookCode) (pipeline.Book, pipeline.Coverage, error) {
	glossed, err := pipeline.ReadGlossed(glossedPath(code))
	if err != nil {
		return pipeline.Book{}, pipeline.Coverage{}, err
	}
	book, coverage, err := pipeline.Assemble(glossed, portuguese.PhoneticTransliterator())
	if err != nil {
		return book, coverage, err
	}
	names, err := pipeline.ReadBookNames(booknamesPath)
	if err != nil {
		return book, coverage, err
	}
	for _, n := range names {
		if bookCode(n.Code) == code && n.Name != "" {
			book.Name = n.Name
		}
	}
	return book, coverage, nil
}

func bookCode(arg string) bible.BookCode {
	return bible.BookCode(strings.ToUpper(arg))
}

func tokensPath(book bible.BookCode) string {
	return filepath.Join(tokensDir, string(book)+".tsv")
}

func glossedPath(book bible.BookCode) string {
	return filepath.Join("gen/intermediate/2-glossed", string(book)+".tsv")
}
