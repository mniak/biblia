package macula

import (
	"io"

	"github.com/mniak/biblia/tools/biblia/download"
)

// The repository is too large to be a submodule, so only the word table of a fixed version is downloaded.
const (
	tableURL = "https://media.githubusercontent.com/media/Clear-Bible/macula-hebrew/" +
		"47db250bd55d0d8577f2a94fba114ef16c35b23c/WLC/tsv/macula-hebrew.tsv"
	tableSHA256 = "965cb0599beed2fe31283b615bcc369178141c0e718a66d97518d94309cfc124"
)

// Download fetches the table unless it is already there.
func Download(path string, progress io.Writer) error {
	return download.File(path, tableURL, tableSHA256, progress)
}
