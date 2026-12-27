package macula

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
)

// The repository is too large to be a submodule, so only the word table of a fixed version is downloaded.
const (
	tableURL = "https://media.githubusercontent.com/media/Clear-Bible/macula-hebrew/" +
		"47db250bd55d0d8577f2a94fba114ef16c35b23c/WLC/tsv/macula-hebrew.tsv"
	tableSHA256 = "965cb0599beed2fe31283b615bcc369178141c0e718a66d97518d94309cfc124"
)

// Download fetches the table unless it is already there.
func Download(path string, progress io.Writer) error {
	return download(path, tableURL, tableSHA256, progress)
}

func download(path, url, checksum string, progress io.Writer) error {
	if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	fmt.Fprintf(progress, "downloading %s\n", url)
	response, err := http.Get(url)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", url, response.Status)
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	temporary := path + ".tmp"
	file, err := os.Create(temporary)
	if err != nil {
		return err
	}
	defer os.Remove(temporary)
	defer file.Close()

	hash := sha256.New()
	if _, err := io.Copy(io.MultiWriter(file, hash), response.Body); err != nil {
		return err
	}
	if got := hex.EncodeToString(hash.Sum(nil)); got != checksum {
		return fmt.Errorf("%s: unexpected checksum %s", url, got)
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(temporary, path)
}
