package cmd

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPinActionsDelegatesToActionsLock(t *testing.T) {
	t.Chdir(t.TempDir())
	require.NoError(t, os.MkdirAll(filepath.Dir(lockfilePath), 0o750))
	require.NoError(t, os.WriteFile(lockfilePath, []byte("version: 'v0.0.3'\n"), 0o600))

	var got [][]string

	orig := runActionsLock
	runActionsLock = func(_ context.Context, args ...string) error {
		got = append(got, args)

		return nil
	}

	origInstalled := actionsLockInstalled
	actionsLockInstalled = func(context.Context) error { return nil }

	t.Cleanup(func() {
		runActionsLock = orig
		actionsLockInstalled = origInstalled
	})

	require.NoError(t, PinActions(context.Background(), false, CollectOptions{}))
	require.Equal(t, [][]string{nil}, got)

	require.Error(t, PinActions(context.Background(), false, CollectOptions{Filters: []string{"actions/*"}}))
	require.Error(t, PinActions(context.Background(), false, CollectOptions{ExcludeFilters: []string{"actions/*"}}))

	got = nil

	require.NoError(t, PinActions(context.Background(), true, CollectOptions{}))
	require.Empty(t, got) // dry-run only prints
}

func TestLockedWorkflows(t *testing.T) {
	t.Chdir(t.TempDir())

	got, err := lockedWorkflows()
	require.NoError(t, err)
	require.Nil(t, got, "no lockfile")

	require.NoError(t, os.MkdirAll(filepath.Dir(lockfilePath), 0o750))
	require.NoError(t, os.WriteFile(lockfilePath, []byte("version: 'v0.0.3'\n"), 0o600))

	got, err = lockedWorkflows()
	require.NoError(t, err)
	require.NotNil(t, got, "lockfile with no workflows still counts as present")
	require.Empty(t, got)

	lock := "version: 'v0.0.3'\nworkflows:\n    '.github/workflows/ci.yml':\n        - 'actions/checkout@v4.1.0'\n"
	require.NoError(t, os.WriteFile(lockfilePath, []byte(lock), 0o600))

	got, err = lockedWorkflows()
	require.NoError(t, err)
	require.Equal(t, map[string]bool{filepath.Clean(".github/workflows/ci.yml"): true}, got)

	require.NoError(t, os.WriteFile(lockfilePath, []byte("workflows: [\n"), 0o600))

	_, err = lockedWorkflows()
	require.Error(t, err)
}

func TestApplyRewriteFailsFastWithoutExtension(t *testing.T) {
	t.Chdir(t.TempDir())
	require.NoError(t, os.MkdirAll(filepath.Dir(lockfilePath), 0o750))
	require.NoError(t, os.WriteFile(lockfilePath, []byte("version: 'v0.0.3'\n"), 0o600))

	orig := actionsLockInstalled
	actionsLockInstalled = func(context.Context) error { return errors.New("missing") }

	t.Cleanup(func() { actionsLockInstalled = orig })

	require.EqualError(t, UpdateActions(context.Background(), false, false, CollectOptions{}), "missing")
	require.EqualError(t, PinActions(context.Background(), false, CollectOptions{}), "missing")
}

func TestSuggestLockfile(t *testing.T) {
	capture := func(t *testing.T) string {
		t.Helper()

		r, w, err := os.Pipe()
		require.NoError(t, err)

		orig := os.Stderr
		os.Stderr = w

		suggestLockfile()

		os.Stderr = orig

		require.NoError(t, w.Close())

		out, err := io.ReadAll(r)
		require.NoError(t, err)

		return string(out)
	}

	t.Chdir(t.TempDir())
	t.Setenv("CI", "")
	require.Empty(t, capture(t), "no workflows directory")

	require.NoError(t, os.MkdirAll(filepath.Dir(lockfilePath), 0o750))
	require.Contains(t, capture(t), "gh actions-lock")

	t.Setenv("CI", "true")
	require.Empty(t, capture(t), "quiet in CI")
}
