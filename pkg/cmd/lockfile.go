package cmd

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	gh "github.com/cli/go-gh/v2"
	"gopkg.in/yaml.v3"
)

// lockfilePath is the workflow dependency lockfile written by
// `gh actions-lock`. For workflows it covers, the lockfile (not SHA pins) is
// what keeps actions immutable, so gh-act writes plain tags and delegates
// locking.
const lockfilePath = ".github/workflows/actions.lock"

// runActionsLock runs `gh actions-lock <args>`. It is a variable so tests can
// replace it.
var runActionsLock = func(ctx context.Context, args ...string) error {
	return gh.ExecInteractive(ctx, append([]string{"actions-lock"}, args...)...)
}

// actionsLockInstalled reports an error when the gh-actions-lock extension is
// missing. It is a variable so tests can replace it.
var actionsLockInstalled = func(ctx context.Context) error {
	if _, _, err := gh.ExecContext(ctx, "actions-lock", "--version"); err != nil {
		return errors.New("a workflow lockfile was found but gh actions-lock is not installed; install it with: gh extension install github/gh-actions-lock")
	}

	return nil
}

// lockedWorkflows returns the workflow paths onboarded to the lockfile, or nil
// when the repository has no lockfile.
func lockedWorkflows() (map[string]bool, error) {
	data, err := os.ReadFile(lockfilePath)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil //nolint:nilnil // nil map means "no lockfile", distinct from an empty one
	}

	if err != nil {
		return nil, fmt.Errorf("read %s: %w", lockfilePath, err)
	}

	var lock struct {
		Workflows map[string]yaml.Node `yaml:"workflows"`
	}

	if err := yaml.Unmarshal(data, &lock); err != nil {
		return nil, fmt.Errorf("parse %s: %w", lockfilePath, err)
	}

	paths := make(map[string]bool, len(lock.Workflows))
	for path := range lock.Workflows {
		paths[filepath.Clean(path)] = true
	}

	return paths, nil
}

// isReusableWorkflow reports whether an action is a reusable workflow call,
// which the lockfile does not cover, so it must keep its SHA pin.
func isReusableWorkflow(action ParsedAction) bool {
	return strings.HasPrefix(action.Subpath, ".github/workflows/")
}

// suggestLockfile prints a one-line tip to stderr for repositories with
// workflows but no lockfile. It stays quiet in CI.
func suggestLockfile() {
	if os.Getenv("CI") != "" {
		return
	}

	if info, err := os.Stat(filepath.Dir(lockfilePath)); err != nil || !info.IsDir() {
		return
	}

	fmt.Fprintln(os.Stderr, "tip: lock workflow dependencies with gh actions-lock instead of SHA pins: https://gh.io/actions-lockfile")
}

// runLock runs `gh actions-lock`, or only prints the command when dryRun is set.
func runLock(ctx context.Context, dryRun bool, args ...string) error {
	command := strings.TrimSpace("gh actions-lock " + strings.Join(args, " "))

	if dryRun {
		fmt.Printf("would run: %s\n", command)

		return nil
	}

	if err := runActionsLock(ctx, args...); err != nil {
		return fmt.Errorf("%s: %w", command, err)
	}

	return nil
}
