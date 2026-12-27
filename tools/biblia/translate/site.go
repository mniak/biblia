package translate

import (
	"github.com/mniak/biblia/tools/biblia/gitinfo"
	"github.com/mniak/biblia/tools/biblia/pipeline"
	"github.com/mniak/biblia/tools/biblia/site"
	"github.com/spf13/cobra"
)

const siteDir = "gen/output/site"

func buildSite(cmd *cobra.Command) error {
	constants, err := pipeline.ReadConstants(constantsPath, "language", "site_title", "chapter", "contents", "previous", "next")
	if err != nil {
		return err
	}
	names, err := pipeline.ReadBookNames(booknamesPath)
	if err != nil {
		return err
	}
	var books []pipeline.Book
	for _, name := range names {
		book, _, err := assembleBook(bookCode(name.Code))
		if err != nil {
			return err
		}
		books = append(books, book)
	}
	if err := site.Generate(siteDir, books, constants, gitinfo.Read(".")); err != nil {
		return err
	}
	cmd.Printf("%s: %d books\n", siteDir, len(books))
	return nil
}
