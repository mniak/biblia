package utils

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
)

func ReadStrictTable(path string, header []string) ([][]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return ParseStrictTable(f, path, header)
}

func ParseStrictTable(input io.Reader, name string, header []string) ([][]string, error) {
	r := csv.NewReader(input)
	r.Comma = '\t'
	r.FieldsPerRecord = len(header)
	first, err := r.Read()
	if err != nil || !slices.Equal(first, header) {
		return nil, fmt.Errorf("%s: invalid header (expected %q)", name, strings.Join(header, "\t"))
	}
	var rows [][]string
	for {
		row, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		line, _ := r.FieldPos(0)
		for _, value := range row {
			if value == "" || strings.TrimSpace(value) != value || strings.ContainsAny(value, "\r\n\t") {
				return nil, fmt.Errorf("%s:%d: empty or untrimmed field", name, line)
			}
		}
		rows = append(rows, row)
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("%s: no data rows", name)
	}
	return rows, nil
}
