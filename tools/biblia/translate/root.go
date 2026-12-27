package translate

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/mniak/biblia/tools/biblia/bible"
	"github.com/mniak/biblia/tools/biblia/macula"
	"github.com/mniak/biblia/tools/biblia/pipeline"
	"github.com/mniak/biblia/tools/biblia/portuguese"
	"github.com/mniak/biblia/tools/biblia/strong"
	"github.com/spf13/cobra"
)

const (
	maculaPath     = "assets/macula-hebrew/macula-hebrew.tsv"
	maculaGreek    = "assets/macula-greek/macula-greek.tsv"
	lexiconPath    = "assets/hebrew-lexicon/HebrewStrong.xml"
	tokensDir      = "gen/intermediate/1-tokens"
	booknamesPath  = "tables/booknames.tsv"
	exceptionsPath = "tables/verb-exceptions.tsv"
	constantsPath  = "tables/constants.tsv"
)

func Commands() []*cobra.Command {
	return []*cobra.Command{buildCmd(), importCmd(), glossaryCmd(), glossCmd(), renderCmd(), siteCmd(), serveCmd()}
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
		if err := glossBook(book); err != nil {
			return err
		}
		if err := renderBook(cmd, book); err != nil {
			return err
		}
	}
	return buildSite(cmd)
}

func importCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "import BOOK",
		Short: "Split the source text of a book into tokens",
		Args:  cobra.MatchAll(cobra.ExactArgs(1), supportedBook),
		Run: func(cmd *cobra.Command, args []string) {
			cobra.CheckErr(SetupSources(cmd))
			cobra.CheckErr(importBook(bookCode(args[0])))
		},
	}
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
	dictionary, err := readDictionary(cmd)
	if err != nil {
		return err
	}
	file, err := os.Open(maculaPath)
	if err != nil {
		return err
	}
	defer file.Close()
	old, err := macula.Parse(file, macula.Books...)
	if err != nil {
		return err
	}
	greek, err := readGreek()
	if err != nil {
		return err
	}
	byLanguage := map[string][]pipeline.Token{}
	for _, t := range append(old, greek...) {
		byLanguage[t.Language()] = append(byLanguage[t.Language()], t)
	}
	for _, language := range pipeline.Languages {
		define := dictionary.Define
		// the dictionary is only of Hebrew and Aramaic
		if language == pipeline.Greek {
			define = func(string, string) string { return "" }
		}
		if err := pipeline.UpdateGlossary(glossaryPath(language), byLanguage[language], define); err != nil {
			return err
		}
		cmd.Println(glossaryPath(language))
	}
	return nil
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

func glossCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "gloss BOOK",
		Short: "Apply the glossary to an imported book",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			cobra.CheckErr(glossBook(bookCode(args[0])))
		},
	}
}

func renderCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "render [BOOK]",
		Short: "Generate the text files of a glossed book, or of every book in tables/booknames.tsv",
		Args:  cobra.MaximumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			cobra.CheckErr(render(cmd, args))
		},
	}
}

func render(cmd *cobra.Command, args []string) error {
	if len(args) == 1 {
		return renderBook(cmd, bookCode(args[0]))
	}
	books, err := pipeline.ReadBookNames(booknamesPath)
	if err != nil {
		return err
	}
	for _, b := range books {
		if err := renderBook(cmd, bookCode(b.Code)); err != nil {
			return err
		}
	}
	return nil
}

func supportedBook(_ *cobra.Command, args []string) error {
	if book := bookCode(args[0]); !slices.Contains(macula.Books, book) {
		return fmt.Errorf("unsupported book: %s", book)
	}
	return nil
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

func readDictionary(cmd *cobra.Command) (strong.Dictionary, error) {
	if err := SetupSources(cmd); err != nil {
		return nil, err
	}
	file, err := os.Open(lexiconPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return strong.Parse(file)
}

func glossBook(book bible.BookCode) error {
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
	exceptions, err := pipeline.ReadVerbExceptions(exceptionsPath)
	if err != nil {
		return err
	}
	conjugator, err := portuguese.Conjugator(exceptions...)
	if err != nil {
		return fmt.Errorf("%s: %w", exceptionsPath, err)
	}
	return pipeline.WriteGlossed(glossedPath(book), pipeline.Gloss(tokens, glossaries, conjugator))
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
