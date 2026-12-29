package macula

import (
	"io"

	"github.com/mniak/biblia/tools/biblia/download"
)

// The repositories are too large to be submodules, so only the word tables of fixed versions are downloaded.
const (
	HebrewRevision = "47db250bd55d0d8577f2a94fba114ef16c35b23c"
	tableURL       = "https://media.githubusercontent.com/media/Clear-Bible/macula-hebrew/" +
		HebrewRevision + "/WLC/tsv/macula-hebrew.tsv"
	tableSHA256   = "965cb0599beed2fe31283b615bcc369178141c0e718a66d97518d94309cfc124"
	greekTableURL = "https://raw.githubusercontent.com/Clear-Bible/macula-greek/" +
		"8423afe47b9e8f24b7772e808af45c7159a6fe7e/Nestle1904/tsv/macula-greek-Nestle1904.tsv"
	greekTableSHA256 = "c7cf33b8273c0f549e3582d1610603c86210c18e1f245bb80a69281622385fa5"
)

// Download fetches the Hebrew table unless it is already there.
func Download(path string, progress io.Writer) error {
	return download.File(path, tableURL, tableSHA256, progress)
}

// DownloadGreek fetches the Greek table unless it is already there.
func DownloadGreek(path string, progress io.Writer) error {
	return download.File(path, greekTableURL, greekTableSHA256, progress)
}
