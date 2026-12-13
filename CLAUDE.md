# go-games-site

## Before opening a PR

Run `make coverage-check` to confirm coverage has not dropped below the committed baseline in `.coverage-baseline`. This is enforced by CI and will block the PR if it fails.

To update the baseline after intentionally improving coverage, run `make coverage-check`, then update `.coverage-baseline` with the new total and commit it in the same PR.
