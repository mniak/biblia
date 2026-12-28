package pipeline

import (
	"fmt"
	"strings"
)

func USFM(book Book) string {
	var b strings.Builder
	fmt.Fprintf(&b, "\\id %s\n\\usfm 3.0\n\\h %s\n\\mt1 %s\n", book.Code, book.Name, book.Name)
	for _, chapter := range book.Chapters {
		fmt.Fprintf(&b, "\\c %d\n\\p\n", chapter.Number)
		for _, verse := range chapter.Verses {
			fmt.Fprintf(&b, "\\v %d %s\n", verse.Number, verse.Text)
		}
	}
	return b.String()
}

func PlainText(book Book, chapterLabel string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n", book.Name)
	for _, chapter := range book.Chapters {
		fmt.Fprintf(&b, "\n%s %d\n\n", chapterLabel, chapter.Number)
		for _, verse := range chapter.Verses {
			fmt.Fprintf(&b, "%d. %s\n", verse.Number, verse.Text)
		}
	}
	return b.String()
}

func DebugMarkdown(book Book, chapterLabel string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n", book.Name)
	for _, chapter := range book.Chapters {
		fmt.Fprintf(&b, "\n## %s %d\n\n", chapterLabel, chapter.Number)
		for _, verse := range chapter.Verses {
			fmt.Fprintf(&b, "%d. %s\n", verse.Number, verse.Debug)
		}
	}
	return b.String()
}
