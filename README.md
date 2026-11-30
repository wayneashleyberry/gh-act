> [!TIP]
> [GitHub Actions workflow lockfiles are generally available](https://github.blog/changelog/2026-10-28-github-actions-workflow-lockfiles-are-generally-available/) - you should probably be using that instead of this.

## gh-act

> ✨ A GitHub (gh) CLI extension to manage, update and pin your GitHub Actions.

[![Go Reference](https://pkg.go.dev/badge/github.com/wayneashleyberry/gh-act.svg)](https://pkg.go.dev/github.com/wayneashleyberry/gh-act)
[![Lint](https://github.com/wayneashleyberry/gh-act/actions/workflows/lint.yaml/badge.svg)](https://github.com/wayneashleyberry/gh-act/actions/workflows/lint.yaml)
[![Release](https://github.com/wayneashleyberry/gh-act/actions/workflows/release.yaml/badge.svg)](https://github.com/wayneashleyberry/gh-act/actions/workflows/release.yaml)

### Why?

> _“Pinning an action to a full length commit SHA is currently the only way to use an action as an immutable release. Pinning to a particular SHA helps mitigate the risk of a bad actor adding a backdoor to the action's repository, as they would need to generate a SHA-1 collision for a valid Git object payload. When selecting a SHA, you should verify it is from the action's repository and not a repository fork.” — [Security hardening for GitHub Actions](https://docs.github.com/en/actions/security-guides/security-hardening-for-github-actions#using-third-party-actions)_

You should keep your GitHub Actions up to date, and pinned, but this makes them difficult to maintain unless you rely on [Dependabot](https://github.com/dependabot). This is where `act` comes in, it is a simple extension for the GitHub CLI which helps you keep third-party dependencies up to date.

### Branch Reference Support

`gh-act` now supports branch references (like `@main`, `@master`, etc.) when using the `--pin` flag. This is particularly useful for actions that don't follow semantic versioning or when you want to pin the latest stable version from the default branch.

**Features:**

- Automatically detects branch references in your workflow files
- Validates that the branch is the repository's default branch (for security)
- Resolves the branch to the latest tagged version when pinning
- Works with all standard commands (`update --pin`, `outdated`, `pin`)

**Example:**

```diff
- uses: actions/checkout@main
+ uses: actions/checkout@08c6903cd8c0fde910a37f88322edcfb5dd907a8 # v5.0.0
```

### What gets scanned

`gh-act` looks for action references in:

- Every YAML file under `.github/` (recursively) — workflows (including nested
  ones), composite actions, and other configuration — covering both step
  `uses:` and job-level reusable workflow `uses:`.
- Composite action definitions (`action.yml` / `action.yaml`) found anywhere
  else in the repository, for example at the root or in a monorepo subtree,
  using their `runs.steps[].uses:` entries. The directories `.git`,
  `node_modules` and `vendor` are skipped during this repository-wide search.

`gh act ls` lists every reference it finds, including local (`./…`) and Docker
(`docker://…`) actions. The `pin`, `update`, `outdated`, `audit` and `drift`
commands skip local and Docker references, since they cannot be pinned to a
release.

### Workflow lockfiles (`actions.lock`)

If `.github/workflows/actions.lock` exists (see [`gh actions-lock`](https://github.com/github/gh-actions-lock)), the lockfile pins the commits, so `gh-act` changes behaviour:

- `gh act update` writes the exact latest tag (`actions/checkout@v5.1.0`), never a SHA or floating ref like `@v5`, and `--pin` is ignored. Existing SHA pins become tags. It then runs `gh actions-lock --no-onboard` to refresh the lockfile, including transitive dependencies, without onboarding new workflows.
- `gh act pin` simply runs `gh actions-lock`, and rejects `--only`/`--exclude` since the extension can't be scoped that way.
- `--dry-run` prints the `gh actions-lock` command instead of running it.

Without a lockfile, `pin` and `update --pin` print a one-line tip (to stderr, and not when `CI` is set) recommending `gh actions-lock`.

Never edit the lockfile by hand; `gh-act` edits the `uses:` lines and lets `gh actions-lock` regenerate it. This requires the extension: `gh extension install github/gh-actions-lock`.

### Excluding an action (`# nopin`)

Add `nopin` to an action's trailing comment to opt that single reference out of
`pin`, `update`, `outdated`, `audit` and `drift` entirely — useful for a branch reference you
deliberately want to keep tracking live (it will never be resolved or
rewritten), or for a pin you want to freeze even if a newer matching tag shows
up later. It can stand alone or ride alongside the version comment gh-act
itself writes, in either order, and matching is case-insensitive:

```yaml
# Deliberately left on a branch ref — never pinned or reported as outdated.
uses: some-org/some-action@main # nopin

# Deliberately frozen at this exact SHA — never bumped by `update --pin`.
uses: some-org/some-action@1234567890abcdef1234567890abcdef12345678 # v1.2.3 nopin
```

`gh act ls` still lists these references (with their comment), so `nopin`
exclusions stay auditable — it just skips them everywhere else.

### Installation

Installation is a single command if you already have the [GitHub CLI](https://cli.github.com) installed:

```
gh extension install wayneashleyberry/gh-act
```

The [GitHub CLI](https://cli.github.com) also manages updates:

```
gh extension upgrade --all
```

### Usage

#### List actions

```sh
gh act ls
```

#### Pin actions

```sh
gh act pin
```

#### Update actions

```sh
gh act update --pin
```

#### Preview changes without writing (dry run)

`update` and `pin` both support `--dry-run`, which prints the changes that would
be made without modifying any files:

```sh
gh act pin --dry-run
gh act update --pin --dry-run
```

#### Only update/pin specific actions

`ls`, `outdated`, `update`, `pin`, `audit` and `drift` all support `--only`, a repeatable flag
that restricts the actions acted on to those matching a glob pattern of
`owner/repo`. An `owner/repo` pattern (no extra slashes) also matches
subpath references such as reusable workflow calls
(`owner/repo/.github/workflows/x.yml`); add more slashes to the pattern to
target a subpath specifically. Matching is case-insensitive and happens
before any GitHub API calls, which also helps on large repositories with
many actions:

```sh
gh act update --pin --only actions/setup-go --only golangci/golangci-lint-action
gh act pin --only "actions/*"
```

The same commands also support `--exclude`, a repeatable flag with the same
matching rules that drops actions instead of keeping them. It's useful for
skipping internal actions that aren't pinned, for example:

```sh
gh act update --pin --exclude "mycorp-*/*"
```

Note the trailing `/*`: since `*` never matches across a `/`, a pattern
needs one slash to target every repo under owners sharing a prefix (here,
every `mycorp-*` owner). A bare `mycorp-*` only matches an owner on its own
with no repo, which never occurs.

`--only` and `--exclude` can be combined; `--only` narrows the set first, then
`--exclude` removes any matches from what's left:

```sh
gh act update --pin --only "actions/*" --exclude "actions/old-*"
```

#### Find inconsistent actions

`gh act drift` finds actions referenced with more than one distinct version or
pin style across the repository — for example one workflow pinning
`actions/checkout` to a commit SHA while another uses a tag like `@v4`, or two
workflows sitting on different tags of the same action entirely. It performs
no network calls, comparing refs exactly as written, so a SHA and a tag that
happen to point at the same commit are still reported as drift. `# nopin`
references are excluded, same as `pin`, `update` and `outdated`:

```sh
gh act drift
```

```
actions/checkout is used inconsistently:
  .github/workflows/ci.yml:10:9: actions/checkout@v4 (semver-major)
  .github/workflows/release.yml:5:9: actions/checkout@08c6903cd8c0fde910a37f88322edcfb5dd907a8 (pinned)
```

Pass `--exit-code` to fail when drift is found, so it can be used as a CI gate
like `outdated`.

#### Audit actions for security advisories

`gh act audit` reports known security advisories affecting the actions you
use, sourced from the [GitHub Advisory Database](https://github.com/advisories)
(GHSA) for the GitHub Actions ecosystem — including any CVE identifiers,
severity, a summary, and the version the advisory was fixed in:

```sh
gh act audit
```

```
.github/workflows/ci.yml:6:15: tj-actions/changed-files@v44.5.2
  HIGH  CVE-2025-30066: tj-actions changed-files through 45.0.7 allows remote attackers to discover secrets by reading actions logs.
  fixed in 46.0.1 — https://github.com/advisories/GHSA-mrrh-fwg8-r2c3
```

Use `--min-severity` to only report advisories at or above a given severity
(`low`, `moderate`, `high` or `critical`; defaults to `low`, i.e. everything):

```sh
gh act audit --min-severity high
```

Pass `--exit-code` to fail when an advisory is found, so it can be used as a
CI gate like `outdated` and `drift`.

#### Use in CI

`outdated` exits `0` by default. Pass `--exit-code` to make it fail when any
action is out of date, so it can be used as a CI gate:

```sh
gh act outdated --exit-code
```

#### Update actions with branch references

When you have actions using branch references (like `@main`), use the `--pin` flag to convert them to pinned versions:

```sh
# This will convert actions like:
# - uses: actions/checkout@main
# To pinned versions like:
# - uses: actions/checkout@08c6903cd8c0fde910a37f88322edcfb5dd907a8 # v5.0.0
gh act update --pin
```

#### Help

```sh
gh act help
```

```
NAME:
   act - Update, manage and pin your GitHub Actions

USAGE:
   act [global options] [command [command options]]

COMMANDS:
   ls        List used actions
   outdated  Check for outdated actions
   update    Update actions (supports branch references like @main when using --pin)
   pin       Pin used actions
   audit     Report known security advisories affecting used actions
   drift     Find actions used with inconsistent versions or pin styles
   help, h   Shows a list of commands or help for one command

GLOBAL OPTIONS:
   --debug     Print debug logs
   --help, -h  show help
```
