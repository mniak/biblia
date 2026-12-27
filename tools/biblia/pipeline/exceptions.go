package pipeline

import (
	"errors"
	"io/fs"

	"github.com/mniak/biblia/tools/biblia/bible"
)

var verbExceptionHeader = []string{"verb", "tense", "person", "translated"}

// ReadVerbExceptions reads the verb forms that replace the regular ones. The table is optional.
func ReadVerbExceptions(path string) ([]bible.VerbException, error) {
	rows, err := readTSV(path, verbExceptionHeader)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	exceptions := make([]bible.VerbException, len(rows))
	for i, r := range rows {
		exceptions[i] = bible.VerbException{Verb: r[0], Tense: r[1], Person: r[2], Translated: r[3]}
	}
	return exceptions, nil
}
