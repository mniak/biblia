package translate

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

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
		if _, err := os.Stat(filepath.Join(path, ".git")); err == nil {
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
