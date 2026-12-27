// Package gitinfo identifies the version of the repository being built.
package gitinfo

import (
	"cmp"
	"os"
	"os/exec"
	"strings"
)

// Info has empty fields for whatever cannot be determined.
type Info struct {
	Branch, Commit, Tag string
}

// Read describes the repository in dir. Build servers may check out a detached HEAD or no git metadata
// at all, so the variables set by Vercel take precedence.
func Read(dir string) Info {
	git := func(args ...string) string {
		output, err := exec.Command("git", append([]string{"-C", dir}, args...)...).Output()
		if err != nil {
			return ""
		}
		return strings.TrimSpace(string(output))
	}
	commit := cmp.Or(os.Getenv("VERCEL_GIT_COMMIT_SHA"), git("rev-parse", "HEAD"))
	return Info{
		Branch: cmp.Or(os.Getenv("VERCEL_GIT_COMMIT_REF"), git("branch", "--show-current")),
		Commit: commit[:min(len(commit), 7)],
		// the nearest tag, followed by the distance to it when HEAD is not tagged
		Tag: git("describe", "--tags"),
	}
}
