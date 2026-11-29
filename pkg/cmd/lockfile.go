package cmd

import (
	"context"
	"fmt"
	"os"
	"strings"

	gh "github.com/cli/go-gh/v2"
)

// lockfilePath is the workflow dependency lockfile written by
// `gh actions-lock`. When it exists, the lockfile (not SHA pins) is what keeps
// actions immutable, so gh-act writes plain tags and delegates locking.
const lockfilePath = ".github/workflows/actions.lock"

// runActionsLock runs `gh actions-lock <args>`. It is a variable so tests can
// replace it.
var runActionsLock = func(ctx context.Context, args ...string) error {
	return gh.ExecInteractive(ctx, append([]string{"actions-lock"}, args...)...)
}

func hasLockfile() bool {
	_, err := os.Stat(lockfilePath)

	return err == nil
}

// runLock runs `gh actions-lock`, or only prints the command when dryRun is set.
func runLock(ctx context.Context, dryRun bool, args ...string) error {
	command := strings.TrimSpace("gh actions-lock " + strings.Join(args, " "))

	if dryRun {
		fmt.Printf("would run: %s\n", command)

		return nil
	}

	if err := runActionsLock(ctx, args...); err != nil {
		return fmt.Errorf("%s: %w (install it with: gh extension install github/gh-actions-lock)", command, err)
	}

	return nil
}
