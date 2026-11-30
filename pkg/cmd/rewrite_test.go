package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Masterminds/semver/v3"
	"github.com/stretchr/testify/require"
	"github.com/wayneashleyberry/gh-act/pkg/api"
	"gopkg.in/yaml.v3"
)

func tag(name, sha string) *api.Tag {
	return &api.Tag{
		Name:   name,
		Commit: api.Commit{Sha: sha},
	}
}

// actionAt builds an actions/checkout ParsedAction (written as a major-only
// reference like @v4) whose Node points at a specific line, matching how the
// YAML parser records positions.
func actionAt(line int) ParsedAction {
	return ParsedAction{
		Owner:        "actions",
		Repo:         "checkout",
		VersionStyle: SemanticVersionMajorComponentOnly,
		Node:         yaml.Node{Line: line},
	}
}

func TestRewriteFilePreservesTrailingNewline(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "wf.yml")

	content := "jobs:\n  build:\n    steps:\n      - uses: actions/checkout@v2\n"
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))

	action := actionAt(4)
	action.LatestVersionTag = tag("v4.0.0", "deadbeef")

	require.NoError(t, rewriteFile(path, []ParsedAction{action}, modeUpdate, false, false))

	got, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t,
		"jobs:\n  build:\n    steps:\n      - uses: actions/checkout@v4 # v4.0.0\n",
		string(got),
	)
}

func TestRewriteFilePreservesCRLF(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "wf.yml")

	content := "jobs:\r\n  build:\r\n    steps:\r\n      - uses: actions/checkout@v2\r\n"
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))

	action := actionAt(4)
	action.LatestVersionTag = tag("v4.0.0", "deadbeef")

	require.NoError(t, rewriteFile(path, []ParsedAction{action}, modeUpdate, false, false))

	got, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t,
		"jobs:\r\n  build:\r\n    steps:\r\n      - uses: actions/checkout@v4 # v4.0.0\r\n",
		string(got),
	)
}

func TestRewriteFilePinMode(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "wf.yml")

	content := "steps:\n  - uses: actions/checkout@v4\n"
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))

	action := actionAt(2)
	action.PinVersionTag = tag("v4.2.0", "abc123sha")

	require.NoError(t, rewriteFile(path, []ParsedAction{action}, modePin, false, false))

	got, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "steps:\n  - uses: actions/checkout@abc123sha # v4.2.0\n", string(got))
}

// TestRewriteFileSkipsNilTag verifies the previously panicking / corrupting
// path: when no latest tag is resolved, the action is skipped rather than
// written as an empty "@" reference.
func TestRewriteFileSkipsNilTag(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "wf.yml")

	content := "steps:\n  - uses: actions/checkout@v4\n"
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))

	action := actionAt(2)
	// LatestVersionTag deliberately left nil.

	require.NotPanics(t, func() {
		require.NoError(t, rewriteFile(path, []ParsedAction{action}, modeUpdatePin, false, false))
	})

	got, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, content, string(got)) // unchanged, not corrupted
}

func TestRewriteFileDryRunDoesNotWrite(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "wf.yml")

	content := "steps:\n  - uses: actions/checkout@v2\n"
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))

	action := actionAt(2)
	action.LatestVersionTag = tag("v4.0.0", "deadbeef")

	require.NoError(t, rewriteFile(path, []ParsedAction{action}, modeUpdate, false, true))

	got, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, content, string(got)) // dry-run leaves the file untouched
}

func TestAtomicWriteFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "data.txt")

	require.NoError(t, os.WriteFile(path, []byte("old"), 0o600))
	require.NoError(t, atomicWriteFile(path, []byte("new content")))

	got, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "new content", string(got))

	// No temp files should be left behind.
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	require.Len(t, entries, 1)
}

func TestRewriteFileUpdateLockedWritesExactTags(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "wf.yml")

	content := "steps:\n  - uses: actions/checkout@abc123 # v3.0.0\n  - uses: actions/setup-go@v4\n"
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))

	pinned := actionAt(2)
	pinned.VersionStyle = PinnedVersion
	pinned.LatestVersionTag = tag("v4.0.0", "deadbeef")

	major := actionAt(3)
	major.Repo = "setup-go"
	major.LatestVersionTag = tag("v5.1.0", "feedface")

	require.NoError(t, rewriteFile(path, []ParsedAction{pinned, major}, modeUpdate, true, false))

	got, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "steps:\n  - uses: actions/checkout@v4.0.0\n  - uses: actions/setup-go@v5.1.0\n", string(got))
}

func TestRewriteFileUpdateLockedSkipsFloatingTag(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "wf.yml")

	content := "steps:\n  - uses: actions/checkout@v4\n"
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))

	action := actionAt(2)
	action.LatestVersionTag = tag("v5", "deadbeef")

	require.NoError(t, rewriteFile(path, []ParsedAction{action}, modeUpdate, true, false))

	got, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, content, string(got))
}

func TestSelectLatestPrefersFullTag(t *testing.T) {
	for _, order := range [][]string{{"v5", "v5.0.0"}, {"v5.0.0", "v5"}} {
		tags := make([]api.Tag, 0, len(order))
		for _, name := range order {
			tags = append(tags, *tag(name, "sha-"+name))
		}

		parsed := ParsedAction{VersionStyle: SemanticVersionMajorComponentOnly, CurrentVersionTag: &tags[0]}

		latest, _, err := selectLatestAndPin(parsed, semverMust(t, "v5"), tags)
		require.NoError(t, err)
		require.Equal(t, "v5.0.0", latest.GetName(), order)
	}
}

func semverMust(t *testing.T, v string) *semver.Version {
	t.Helper()

	version, err := semver.NewVersion(v)
	require.NoError(t, err)

	return version
}

func TestRewriteFileLockedKeepsReusableWorkflowPinned(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "wf.yml")

	content := "jobs:\n  call:\n    uses: octo/shared/.github/workflows/ci.yml@abc123 # v1.0.0\n"
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))

	action := ParsedAction{
		Owner:            "octo",
		Repo:             "shared",
		Subpath:          ".github/workflows/ci.yml",
		VersionStyle:     PinnedVersion,
		Node:             yaml.Node{Line: 3},
		LatestVersionTag: tag("v2.0.0", "def456"),
	}

	require.NoError(t, rewriteFile(path, []ParsedAction{action}, modeUpdate, true, false))

	got, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "jobs:\n  call:\n    uses: octo/shared/.github/workflows/ci.yml@def456 # v2.0.0\n", string(got))
}
