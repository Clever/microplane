package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Clever/microplane/lib"
	"github.com/stretchr/testify/require"
)

func TestPrintStatusKeepsPullRequestDetailsOnMergeError(t *testing.T) {
	originalWorkDir, originalStdout := workDir, os.Stdout
	workDir = t.TempDir()
	t.Cleanup(func() {
		workDir, os.Stdout = originalWorkDir, originalStdout
	})

	const repoName = "example-project"
	const pullRequestURL = "https://example.invalid/project/-/merge_requests/123"
	fixture := map[string]string{
		"clone": `{"Success":true}`,
		"plan":  `{"Success":true}`,
		"push":  `{"Success":true,"PullRequestAssignee":"reviewer","PullRequestURL":"` + pullRequestURL + `"}`,
		"merge": `{"Error":"status was not successful"}`,
	}
	for step, data := range fixture {
		path := outputPath(repoName, step)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(data), 0o644))
	}

	output, err := os.CreateTemp(t.TempDir(), "status")
	require.NoError(t, err)
	os.Stdout = output
	printStatus([]lib.Repo{{Name: repoName}})
	os.Stdout = originalStdout
	require.NoError(t, output.Close())

	data, err := os.ReadFile(output.Name())
	require.NoError(t, err)
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	require.Len(t, lines, 3, "%s", data)
	require.Contains(t, lines[1], "pushed")
	require.Contains(t, lines[1], "assignee:reviewer")
	require.Contains(t, lines[1], pullRequestURL)
	require.Contains(t, lines[2], "(merge error) status was not successful")
}
