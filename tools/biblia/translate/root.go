package translate

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/mniak/biblia/tools/biblia/bible"
	"github.com/mniak/biblia/tools/biblia/morphhb"
	"github.com/mniak/biblia/tools/biblia/pipeline"
	"github.com/mniak/biblia/tools/biblia/portuguese"
	"github.com/spf13/cobra"
)

const (
	sourceDir      = "assets/morphhb/wlc"
	tokensDir      = "gen/intermediate/1-tokens"
	glossaryPath   = "tables/glossary.tsv"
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
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := SetupSubmodules(cmd); err != nil {
				return err
			}
			return build(cmd)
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
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return importBook(bookCode(args[0]))
		},
	}
}

func glossaryCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "glossary",
		Short: "Add the new lemmas of the imported books to the glossary",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			paths, err := filepath.Glob(filepath.Join(tokensDir, "*.tsv"))
			if err != nil {
				return err
			}
			if len(paths) == 0 {
				return fmt.Errorf("no books imported in %s", tokensDir)
			}
			var all []pipeline.Token
			for _, path := range paths {
				tokens, err := pipeline.ReadTokens(path)
				if err != nil {
					return err
				}
				all = append(all, tokens...)
			}
			return pipeline.UpdateGlossary(glossaryPath, all, portuguese.PhoneticTransliterator())
		},
	}
}

func glossCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "gloss BOOK",
		Short: "Apply the glossary to an imported book",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return glossBook(bookCode(args[0]))
		},
	}
}

func renderCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "render BOOK",
		Short: "Generate the text files of a glossed book",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return renderBook(cmd, bookCode(args[0]))
		},
	}
}

func importBook(book bible.BookCode) error {
	filename, ok := morphhb.FileNames[book]
	if !ok {
		return fmt.Errorf("unsupported book: %s", book)
	}
	file, err := os.Open(filepath.Join(sourceDir, filename))
	if err != nil {
		return err
	}
	defer file.Close()

	tokens, err := morphhb.Parse(file, book)
	if err != nil {
		return err
	}
	return pipeline.WriteTokens(tokensPath(book), tokens)
}

func glossBook(book bible.BookCode) error {
	tokens, err := pipeline.ReadTokens(tokensPath(book))
	if err != nil {
		return err
	}
	glossary, err := pipeline.ReadGlossary(glossaryPath)
	if err != nil {
		return err
	}
	exceptions, err := pipeline.ReadVerbExceptions(exceptionsPath)
	if err != nil {
		return err
	}
	conjugator, err := portuguese.Conjugator(exceptions...)
	if err != nil {
		return fmt.Errorf("%s: %w", exceptionsPath, err)
	}
	return pipeline.WriteGlossed(glossedPath(book), pipeline.Gloss(tokens, glossary, conjugator))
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
