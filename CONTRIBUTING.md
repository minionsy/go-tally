# Contributing to go-tally

## Patch Discipline

To avoid stale-anchor failures and mechanical authoring errors:

1. **Read HEAD before authoring.** Before making any change to an existing file, read the current version of that file from the default branch. Do not work from an outdated local copy.

2. **Prefer new files over patched hunks.** When implementing a new feature or fix, create a new file instead of patching an existing one. This reduces the surface area for merge conflicts and stale-anchor errors. For example, when adding a new helper function, create `helper_name.go` rather than appending to `tally.go`.

3. **Run tests locally before opening a PR.** Execute `go vet ./...` and `go test ./...` in your local clone before pushing a branch or opening a pull request. This catches syntax errors, vet violations, and test failures before they reach CI.

## PR Deadline

Pull requests must be opened no later than the sprint midpoint to allow time for review, CI, and merge before sprint close.

## Code Review

All pull requests require peer review before merge. The merge gate enforces CI checks; only after peer approval and green tests does the operator review.
