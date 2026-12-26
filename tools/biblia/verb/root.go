// Package verb implements the commands that create and check verb tables.
package verb

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/mniak/biblia/tools/biblia/hebrew"
	"github.com/mniak/biblia/tools/biblia/hebrewlexicon"
	"github.com/mniak/biblia/tools/biblia/morphhb"
	"github.com/mniak/biblia/tools/biblia/portuguese"
	"github.com/mniak/biblia/tools/biblia/translate"
	"github.com/mniak/biblia/tools/biblia/verbtable"
	"github.com/spf13/cobra"
)

const (
	hebrewDir   = "tables/hebrew"
	sourceDir   = "assets/morphhb/wlc"
	lexiconPath = "assets/hebrew-lexicon/HebrewStrong.xml"
)

func Command() *cobra.Command {
	cmd := &cobra.Command{Use: "verb", Short: "Manage the verb tables"}
	newCmd := &cobra.Command{Use: "new", Short: "Create a verb table"}
	newCmd.AddCommand(newHebrewCmd())
	cmd.AddCommand(newCmd, checkCmd())
	return cmd
}

type options struct {
	bases    []string
	template string
	blank    bool
}

func newHebrewCmd() *cobra.Command {
	var opts options
	cmd := &cobra.Command{
		Use:   "hebrew LEMMA",
		Short: "Create the table of a Hebrew verb",
		Example: `  biblia verb new hebrew 559 --base dizer
  biblia verb new hebrew 398 --base comer --template 559
  biblia verb new hebrew 1350a --blank
  biblia verb new hebrew 6213a --base fazer --base niphal=acontecer`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if opts.blank && opts.template != "" {
				return errors.New("--blank and --template cannot be used together")
			}
			if err := translate.SetupSubmodules(cmd); err != nil {
				return err
			}
			return createHebrew(cmd, normalizeLemma(args[0]), opts)
		},
	}
	cmd.Flags().StringArrayVar(&opts.bases, "base", nil, "Infinitive in the target language, as VERB for the first stem or STEM=VERB")
	cmd.Flags().StringVar(&opts.template, "template", "", "Lemma of an existing table to copy, replacing its verb stem")
	cmd.Flags().BoolVar(&opts.blank, "blank", false, "Create every slot empty")
	return cmd
}

func checkCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "check",
		Short: "Validate the keys and their order in every verb table",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			paths, err := filepath.Glob(filepath.Join(hebrewDir, "*.yaml"))
			if err != nil {
				return err
			}
			var failures []error
			for _, path := range paths {
				if _, err := readTable(path); err != nil {
					failures = append(failures, err)
				}
			}
			cmd.Printf("%d verb tables checked, %d invalid\n", len(paths), len(failures))
			return errors.Join(failures...)
		},
	}
}

func createHebrew(cmd *cobra.Command, lemma string, opts options) error {
	if existing, err := findTable(lemma); err != nil {
		return err
	} else if existing != "" {
		return fmt.Errorf("table already exists: %s", existing)
	}

	stems, err := morphhb.HebrewStems(sourceDir, lemma)
	if err != nil {
		return err
	}
	if len(stems) == 0 {
		return fmt.Errorf("lemma %q never occurs as a Hebrew verb", lemma)
	}
	bases, err := parseBases(opts.bases, stems)
	if err != nil {
		return err
	}
	if len(bases) == 0 && !opts.blank {
		return fmt.Errorf("--base is required unless --blank is used")
	}

	headword, err := readHeadword(lemma)
	if err != nil {
		return err
	}
	table := verbtable.Table{Lemma: lemma, Headword: headword}
	for _, name := range stems {
		stem := verbtable.Hebrew.NewStem(name)
		stem.Base = bases[name]
		table.Stems = append(table.Stems, stem)
	}

	switch {
	case opts.blank:
	case opts.template != "":
		if err := applyTemplate(cmd, &table, normalizeLemma(opts.template)); err != nil {
			return err
		}
	default:
		for i := range table.Stems {
			if base := table.Stems[i].Base; base != "" {
				if err := portuguese.FillHebrew(&table.Stems[i], base); err != nil {
					return err
				}
			}
		}
	}

	data, err := verbtable.Hebrew.Marshal(table)
	if err != nil {
		return err
	}
	name := hebrew.SimpleTransliterator().TransliterateWord(headword)
	path := filepath.Join(hebrewDir, fmt.Sprintf("%s-%s.yaml", name, strings.ReplaceAll(lemma, " ", "")))
	if err := writeNew(path, data); err != nil {
		return err
	}

	cmd.Printf("created %s (stems: %s)\n", path, strings.Join(stems, ", "))
	for _, stem := range table.Stems {
		if stem.Base == "" && !opts.blank {
			cmd.Printf("warning: %s left blank, use --base %s=VERB\n", stem.Name, stem.Name)
		}
	}
	return nil
}

func applyTemplate(cmd *cobra.Command, table *verbtable.Table, lemma string) error {
	path, err := findTable(lemma)
	if err != nil {
		return err
	}
	if path == "" {
		return fmt.Errorf("no table for the template lemma %q", lemma)
	}
	template, err := readTable(path)
	if err != nil {
		return err
	}

	for i, stem := range table.Stems {
		if stem.Base == "" {
			continue
		}
		source, ok := template.Stem(stem.Name)
		if !ok || source.Base == "" {
			cmd.Printf("warning: the template has no %s, it was left blank\n", stem.Name)
			continue
		}
		retargeter, err := portuguese.NewRetargeter(source.Base, stem.Base)
		if err != nil {
			return err
		}
		var kept []string
		for form, values := range source.Values {
			for slot, value := range values {
				retargeted, ok := retargeter.Retarget(value)
				if !ok && value != "" {
					kept = append(kept, value)
				}
				table.Stems[i].Values[form][slot] = retargeted
			}
		}
		slices.Sort(kept)
		if kept = slices.Compact(kept); len(kept) > 0 {
			cmd.Printf("warning: %s: copied unchanged, please review: %s\n", stem.Name, strings.Join(kept, ", "))
		}
	}
	return nil
}

// normalizeLemma accepts "1350a" as a way of writing the glossary key "1350 a".
func normalizeLemma(lemma string) string {
	lemma = strings.ReplaceAll(strings.TrimSpace(lemma), " ", "")
	if n := len(lemma); n > 1 && lemma[n-1] >= 'a' && lemma[n-1] <= 'z' {
		return lemma[:n-1] + " " + lemma[n-1:]
	}
	return lemma
}

func parseBases(flags, stems []string) (map[string]string, error) {
	bases := map[string]string{}
	for _, flag := range flags {
		stem, base, found := strings.Cut(flag, "=")
		if !found {
			stem, base = stems[0], flag
		}
		if !slices.Contains(stems, stem) {
			return nil, fmt.Errorf("the verb does not occur in the stem %q (available: %s)", stem, strings.Join(stems, ", "))
		}
		bases[stem] = base
	}
	return bases, nil
}

func readHeadword(lemma string) (string, error) {
	file, err := os.Open(lexiconPath)
	if err != nil {
		return "", err
	}
	defer file.Close()
	number, _, _ := strings.Cut(lemma, " ")
	return hebrewlexicon.Headword(file, number)
}

func findTable(lemma string) (string, error) {
	paths, err := filepath.Glob(filepath.Join(hebrewDir, "*-"+strings.ReplaceAll(lemma, " ", "")+".yaml"))
	if err != nil || len(paths) == 0 {
		return "", err
	}
	return paths[0], nil
}

func readTable(path string) (verbtable.Table, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return verbtable.Table{}, err
	}
	table, err := verbtable.Hebrew.Unmarshal(data)
	if err != nil {
		return table, fmt.Errorf("%s: %w", path, err)
	}
	return table, nil
}

// writeNew never overwrites, because verb tables are edited by hand.
func writeNew(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("table already exists: %s", path)
	}
	if err != nil {
		return err
	}
	defer file.Close()
	_, err = file.Write(data)
	return err
}
