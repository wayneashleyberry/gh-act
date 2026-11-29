package cmd

import (
	"context"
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

	t.Cleanup(func() { runActionsLock = orig })

	require.NoError(t, PinActions(context.Background(), false, CollectOptions{}))
	require.Equal(t, [][]string{nil}, got)

	got = nil

	require.NoError(t, PinActions(context.Background(), true, CollectOptions{}))
	require.Empty(t, got) // dry-run only prints
}

func TestHasLockfile(t *testing.T) {
	t.Chdir(t.TempDir())
	require.False(t, hasLockfile())

	require.NoError(t, os.MkdirAll(filepath.Dir(lockfilePath), 0o750))
	require.NoError(t, os.WriteFile(lockfilePath, nil, 0o600))
	require.True(t, hasLockfile())
}
