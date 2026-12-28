package translate

import (
	"io"
	"os"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/mniak/biblia/tools/biblia/download"
	"github.com/mniak/biblia/tools/biblia/pipeline"
	"github.com/mniak/biblia/tools/biblia/portuguese"
	"github.com/mniak/biblia/tools/biblia/wordnet"
	"github.com/spf13/cobra"
)

const (
	englishWordNetPath = "assets/wordnet/english.tar.xz"
	englishWordNetURL  = "https://github.com/omwn/omw-data/releases/download/v2.0/omw-en-2.0.tar.xz"
	englishWordNetSum  = "0e09dfb7f096bc3f10b9de68ffecf13839fa22ae46fd9b227cec890d204ca1dc"
	targetWordNetPath  = "assets/wordnet/portuguese.tar.xz"
)

var partsOfSpeech = map[string]string{pipeline.ClassNoun: "n", pipeline.ClassVerb: "v", pipeline.ClassAdjective: "a"}

func fillCmd() *cobra.Command {
	var dryRun, names bool
	cmd := &cobra.Command{
		Use:   "fill",
		Short: "Fill the blank translations of the glossary with words of a dictionary",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, args []string) {
			cobra.CheckErr(fill(cmd, dryRun, names))
		},
	}
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "show the words without writing them")
	cmd.Flags().BoolVar(&names, "names", false, "fill only the proper names, which are otherwise left blank")
	return cmd
}

func fill(cmd *cobra.Command, dryRun, names bool) error {
	english, err := readWordNet(englishWordNetPath, englishWordNetURL, englishWordNetSum, cmd.ErrOrStderr())
	if err != nil {
		return err
	}
	target, err := readWordNet(targetWordNetPath, portuguese.WordNetURL, portuguese.WordNetSHA256, cmd.ErrOrStderr())
	if err != nil {
		return err
	}
	sources, err := readSources(cmd)
	if err != nil {
		return err
	}

	total := 0
	for _, language := range pipeline.Languages {
		glosses := pipeline.EnglishGlosses(sources[language])
		filled, err := fillGlossary(glossaryPath(language), dryRun, suggester(english, target, glosses, names))
		if err != nil {
			return err
		}
		for _, e := range filled {
			cmd.Printf("%s\t%s\t%s\t%s\t%s\n", language, e.Class, e.Stem, strings.Join(glosses(e), "; "), e.Translation)
		}
		total += len(filled)
	}
	cmd.Printf("%d translations filled\n", total)
	return nil
}

func fillGlossary(path string, dryRun bool, suggest func(pipeline.GlossaryEntry) string) ([]pipeline.GlossaryEntry, error) {
	if dryRun {
		var err error
		if path, err = temporaryCopy(path); err != nil {
			return nil, err
		}
		defer os.Remove(path)
	}
	return pipeline.FillGlossary(path, suggest)
}

// suggester fills either the proper names or the other words, never both.
func suggester(
	english, target wordnet.Lexicon, glosses func(pipeline.GlossaryEntry) []string, names bool,
) func(pipeline.GlossaryEntry) string {
	return func(e pipeline.GlossaryEntry) string {
		pos, ok := partsOfSpeech[e.Class]
		accept := portuguese.DictionaryForm
		if names {
			// wordnets list names among the nouns; the capital tells "Ruth" from "ruth", the compassion
			pos, ok = "n", e.Class == pipeline.ClassName
			accept = func(word, pos string) bool {
				first, _ := utf8.DecodeRuneInString(word)
				// compound entries are usually somebody else, such as "Babe Ruth"
				return unicode.IsUpper(first) && !strings.Contains(word, " ") && portuguese.DictionaryForm(word, pos)
			}
		}
		if !ok || pipeline.Passive(e.Stem) {
			return ""
		}
		return wordnet.Suggest(english, target, glosses(e), pos, accept)
	}
}

func readWordNet(path, url, checksum string, progress io.Writer) (wordnet.Lexicon, error) {
	if err := download.File(path, url, checksum, progress); err != nil {
		return wordnet.Lexicon{}, err
	}
	file, err := os.Open(path)
	if err != nil {
		return wordnet.Lexicon{}, err
	}
	defer file.Close()
	return wordnet.ReadArchive(file)
}

func temporaryCopy(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	file, err := os.CreateTemp("", "glossary-*.tsv")
	if err != nil {
		return "", err
	}
	defer file.Close()
	_, err = file.Write(data)
	return file.Name(), err
}
