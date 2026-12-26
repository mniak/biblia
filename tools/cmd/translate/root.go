package translate

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/mniak/biblia/tools/pkg/bible"
	"github.com/mniak/biblia/tools/pkg/morphhb"
	"github.com/mniak/biblia/tools/pkg/pipeline"
	"github.com/spf13/cobra"
)

const (
	sourceDir = "assets/morphhb/wlc"
	tokensDir = "intermediate/1-tokens"
)

func Commands() []*cobra.Command {
	return []*cobra.Command{importCmd(), glossaryCmd(), glossCmd(), renderCmd()}
}

func importCmd() *cobra.Command {
	return &cobra.Command{
		Use:  "import BOOK",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			book := bookCode(args[0])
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
			book := bookCode(args[0])
			tokens, err := pipeline.ReadTokens(tokensPath(book))
			if err != nil {
				return err
			}
			glossary, err := pipeline.ReadGlossary(glossaryPath(translation))
			if err != nil {
				return err
			}
			return pipeline.WriteGlossed(glossedPath(translation, book), pipeline.Gloss(tokens, glossary))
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
			book := bookCode(args[0])
			glossed, err := pipeline.ReadGlossed(glossedPath(translation, book))
			if err != nil {
				return err
			}
			text, coverage, err := pipeline.Render(glossed)
			if err != nil {
				return err
			}
			path := filepath.Join("output", translation, string(book)+".txt")
			if err := pipeline.WriteText(path, text); err != nil {
				return err
			}
			cmd.Printf("%s: %d/%d segments translated (%.1f%%)\n", path, coverage.Translated, coverage.Total, coverage.Percent())
			return nil
		},
	}
	translationFlag(cmd, &translation)
	return cmd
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
	return filepath.Join("intermediate/2-glossed", translation, string(book)+".tsv")
}
