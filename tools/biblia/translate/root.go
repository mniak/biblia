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
	sourceDir = "assets/morphhb/wlc"
	tokensDir = "gen/intermediate/1-tokens"
)

func Commands() []*cobra.Command {
	return []*cobra.Command{buildCmd(), importCmd(), glossaryCmd(), glossCmd(), renderCmd()}
}

func buildCmd() *cobra.Command {
	var translation string
	cmd := &cobra.Command{
		Use:   "build [BOOK]",
		Short: "Run import, gloss and render",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			book := bible.Ruth
			if len(args) > 0 {
				book = bookCode(args[0])
			}
			if err := setupSubmodules(cmd); err != nil {
				return err
			}
			if err := importBook(book); err != nil {
				return err
			}
			if err := glossBook(translation, book); err != nil {
				return err
			}
			return renderBook(cmd, translation, book)
		},
	}
	cmd.Flags().StringVarP(&translation, "translation", "t", "pt-literal", "Translation name (directory in translations/)")
	return cmd
}

func importCmd() *cobra.Command {
	return &cobra.Command{
		Use:  "import BOOK",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return importBook(bookCode(args[0]))
		},
	}
}

func glossaryCmd() *cobra.Command {
	var translation string
	cmd := &cobra.Command{
		Use:  "glossary",
		Args: cobra.NoArgs,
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
			return pipeline.UpdateGlossary(glossaryPath(translation), all)
		},
	}
	translationFlag(cmd, &translation)
	return cmd
}

func glossCmd() *cobra.Command {
	var translation string
	cmd := &cobra.Command{
		Use:  "gloss BOOK",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return glossBook(translation, bookCode(args[0]))
		},
	}
	translationFlag(cmd, &translation)
	return cmd
}

func renderCmd() *cobra.Command {
	var translation string
	cmd := &cobra.Command{
		Use:  "render BOOK",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return renderBook(cmd, translation, bookCode(args[0]))
		},
	}
	translationFlag(cmd, &translation)
	return cmd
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

func glossBook(translation string, book bible.BookCode) error {
	tokens, err := pipeline.ReadTokens(tokensPath(book))
	if err != nil {
		return err
	}
	glossary, err := pipeline.ReadGlossary(glossaryPath(translation))
	if err != nil {
		return err
	}
	return pipeline.WriteGlossed(glossedPath(translation, book), pipeline.Gloss(tokens, glossary))
}

func renderBook(cmd *cobra.Command, translation string, book bible.BookCode) error {
	glossed, err := pipeline.ReadGlossed(glossedPath(translation, book))
	if err != nil {
		return err
	}
	text, coverage, err := pipeline.Render(translation, glossed)
	if err != nil {
		return err
	}
	path := filepath.Join("gen/output", translation, "usfm", string(book)+".usfm")
	if err := pipeline.WriteText(path, text); err != nil {
		return err
	}
	cmd.Printf("%s: %d/%d segments translated (%.1f%%)\n", path, coverage.Translated, coverage.Total, coverage.Percent())
	return nil
}

func translationFlag(cmd *cobra.Command, value *string) {
	cmd.Flags().StringVarP(value, "translation", "t", "", "Translation name (directory in translations/)")
	cobra.CheckErr(cmd.MarkFlagRequired("translation"))
}

func bookCode(arg string) bible.BookCode {
	return bible.BookCode(strings.ToUpper(arg))
}

func tokensPath(book bible.BookCode) string {
	return filepath.Join(tokensDir, string(book)+".tsv")
}

func glossaryPath(translation string) string {
	return filepath.Join("translations", translation, "glossary.tsv")
}

func glossedPath(translation string, book bible.BookCode) string {
	return filepath.Join("gen/intermediate/2-glossed", translation, string(book)+".tsv")
}
