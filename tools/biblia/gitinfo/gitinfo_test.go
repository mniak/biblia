package gitinfo

import (
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRead(t *testing.T) {
	t.Setenv("VERCEL_GIT_COMMIT_SHA", "")
	t.Setenv("VERCEL_GIT_COMMIT_REF", "")
	dir := t.TempDir()
	git := func(args ...string) {
		args = append([]string{"-C", dir, "-c", "user.name=test", "-c", "user.email=test@example.com",
			"-c", "commit.gpgsign=false", "-c", "tag.gpgsign=false"}, args...)
		output, err := exec.Command("git", args...).CombinedOutput()
		require.NoError(t, err, string(output))
	}

	assert.Equal(t, Info{}, Read(dir))

	git("init", "--initial-branch=main")
	git("commit", "--allow-empty", "-m", "first")
	info := Read(dir)
	assert.Equal(t, "main", info.Branch)
	assert.Len(t, info.Commit, 7)
	assert.Empty(t, info.Tag)

	git("tag", "-a", "v1.0.0", "-m", "v1.0.0")
	assert.Equal(t, "v1.0.0", Read(dir).Tag)

	t.Setenv("VERCEL_GIT_COMMIT_SHA", "0123456789abcdef")
	t.Setenv("VERCEL_GIT_COMMIT_REF", "preview")
	info = Read(dir)
	assert.Equal(t, "preview", info.Branch)
	assert.Equal(t, "0123456", info.Commit)
}
