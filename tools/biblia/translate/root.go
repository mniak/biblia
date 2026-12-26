package translate

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/mniak/biblia/tools/biblia/bible"
	"github.com/mniak/biblia/tools/biblia/morphhb"
	"github.com/mniak/biblia/tools/biblia/pipeline"
	"github.com/spf13/cobra"
)

const (
	sourceDir    = "assets/morphhb/wlc"
	tokensDir    = "gen/intermediate/1-tokens"
	glossaryPath = "tables/glossary.tsv"
)

func Commands() []*cobra.Command {
	return []*cobra.Command{buildCmd(), importCmd(), glossaryCmd(), glossCmd(), renderCmd()}
}

func buildCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "build [BOOK]",
		Short: "Run import, gloss and render",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			book := bible.Ruth
			if len(args) > 0 {
				book = bookCode(args[0])
			}
			if err := SetupSubmodules(cmd); err != nil {
				return err
			}
			if err := importBook(book); err != nil {
				return err
			}
			if err := glossBook(book); err != nil {
				return err
			}
			return renderBook(cmd, book)
		},
	}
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
			return pipeline.UpdateGlossary(glossaryPath, all)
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
		Short: "Generate the USFM of a glossed book",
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
	return pipeline.WriteGlossed(glossedPath(book), pipeline.Gloss(tokens, glossary))
}

func renderBook(cmd *cobra.Command, book bible.BookCode) error {
	glossed, err := pipeline.ReadGlossed(glossedPath(book))
	if err != nil {
		return err
	}
	text, coverage, err := pipeline.Render(glossed)
	if err != nil {
		return err
	}
	path := filepath.Join("gen/output/usfm", string(book)+".usfm")
	if err := pipeline.WriteText(path, text); err != nil {
		return err
	}
	cmd.Printf("%s: %d/%d segments translated (%.1f%%)\n", path, coverage.Translated, coverage.Total, coverage.Percent())
	return nil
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
