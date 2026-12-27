package translate

import (
	"os"
	"os/exec"
	"strings"

	"github.com/mniak/biblia/tools/biblia/macula"
	"github.com/spf13/cobra"
)

// SetupSources downloads the third-party data that is missing.
func SetupSources(cmd *cobra.Command) error {
	if err := SetupSubmodules(cmd); err != nil {
		return err
	}
	if err := macula.Download(maculaPath, cmd.ErrOrStderr()); err != nil {
		return err
	}
	return macula.DownloadGreek(maculaGreek, cmd.ErrOrStderr())
}

// SetupSubmodules only downloads what is missing, so it never moves a submodule that is already checked out.
func SetupSubmodules(cmd *cobra.Command) error {
	config, err := os.ReadFile(".gitmodules")
	if err != nil {
		return err
	}
	for _, line := range strings.Split(string(config), "\n") {
		key, path, _ := strings.Cut(strings.TrimSpace(line), " = ")
		if key != "path" {
			continue
		}
		// some build servers check out submodules without any git metadata
		if files, err := os.ReadDir(path); err == nil && len(files) > 0 {
			continue
		}
		git := exec.Command("git", "submodule", "update", "--init", "--depth", "1", path)
		git.Stdout, git.Stderr = cmd.OutOrStdout(), cmd.ErrOrStderr()
		if err := git.Run(); err != nil {
			return err
		}
	}
	return nil
}
