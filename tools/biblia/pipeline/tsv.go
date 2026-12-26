package pipeline

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func writeTSV(path string, header []string, rows [][]string) error {
	var b strings.Builder
	for _, row := range append([][]string{header}, rows...) {
		for _, field := range row {
			if strings.ContainsAny(field, "\t\r\n") {
				return fmt.Errorf("%s: field contains tab or line break: %q", path, field)
			}
		}
		b.WriteString(strings.Join(row, "\t"))
		b.WriteByte('\n')
	}
	return writeFile(path, b.String())
}

func readTSV(path string, header []string) ([][]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	if lines[0] != strings.Join(header, "\t") {
		return nil, fmt.Errorf("%s: unexpected header %q", path, lines[0])
	}

	var rows [][]string
	for i, line := range lines[1:] {
		if line == "" {
			continue
		}
		fields := strings.Split(line, "\t")
		if len(fields) > len(header) {
			return nil, fmt.Errorf("%s:%d: too many fields", path, i+2)
		}
		// editors often trim the trailing tab of an empty last column
		for len(fields) < len(header) {
			fields = append(fields, "")
		}
		rows = append(rows, fields)
	}
	return rows, nil
}

func writeFile(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	// renaming is atomic, so an interrupted run cannot truncate a table edited by hand
	temporary := path + ".tmp"
	if err := os.WriteFile(temporary, []byte(content), 0o644); err != nil {
		return err
	}
	return os.Rename(temporary, path)
}
