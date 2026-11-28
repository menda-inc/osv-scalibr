# menda-inc/osv-scalibr

Emendo's fork of [google/osv-scalibr](https://github.com/google/osv-scalibr). Emendo builds against it with a
`replace` directive, so every import keeps the upstream path:

```
// go.mod
require github.com/google/osv-scalibr v0.5.4
replace github.com/google/osv-scalibr => github.com/menda-inc/osv-scalibr v0.5.4-emendo.1
```

Why a fork and what it carries: SPEC-001 §4.3 in [menda-inc/emendo](https://github.com/menda-inc/emendo).

This branch, `tooling`, is the repository's default branch. It holds only this README and the fork's automation;
GitHub runs scheduled workflows from the default branch only, and `main` has to stay an exact mirror of upstream.
There is no Go code here.

## Branches and tags

| Ref | What it is | Who writes it |
|---|---|---|
| `main` | exact mirror of upstream `main`, fast-forward only | the sync bot |
| `vX.Y.Z` | upstream release tags, mirrored | the sync bot |
| `emendo/vX.Y.Z` | upstream tag `vX.Y.Z` plus Emendo's patch series | pull requests only |
| `vX.Y.Z-emendo.N` | signed release of `emendo/vX.Y.Z`; what Emendo's `go.mod` points at | maintainers |
| `rebase/vX.Y.Z` | the bot's proposed patch series for a new upstream release | the sync bot, then maintainers |
| `tooling` | this branch | pull requests only |

## Rules

- **Every patch is upstreamable**: one concern per commit, upstream's style and tests, and an `Upstream-PR:` line
  in the commit message with the upstream PR link. Fork-only commits start with `carry:` and say why.
- **Every commit on `emendo/*`, and every release tag, is signed.** Enforced by repository rulesets.
- **Rebase on every upstream release** within 7 days, and within 48 hours for an upstream security fix. Patches
  merged upstream are dropped.
- **CI** runs upstream's own workflows on `emendo/**` branches, pull requests into them, and `v*-emendo.*` tags (the
  `carry:` CI commit in the patch series).

## Rebasing onto a new upstream release

`.github/workflows/sync-upstream.yml` runs every hour:

1. Fast-forwards `main` to upstream `main`, and mirrors upstream release tags. A non-fast-forward is rejected by
   the `main` ruleset, so the job fails loudly if `main` ever diverges.
2. When the newest upstream release `vX.Y.Z` has no `emendo/vX.Y.Z` branch yet:
   - creates `emendo/vX.Y.Z` at the upstream tag;
   - cherry-picks the patch series of the newest existing `emendo/*` branch onto it, as `rebase/vX.Y.Z`, dropping
     patches that became empty because upstream merged them;
   - opens a pull request `rebase/vX.Y.Z` → `emendo/vX.Y.Z`, as a draft if a patch did not apply.

The bot's commits are not signed, so a maintainer finishes the pull request:

```
git fetch origin && git switch rebase/vX.Y.Z
# resolve any remaining patches, then sign the series:
git rebase --force-rebase -S vX.Y.Z
git push --force-with-lease origin rebase/vX.Y.Z
```

Once CI passes and it is approved, merge it (merge commit), then tag the release from the merged branch:

```
git switch emendo/vX.Y.Z && git pull
git tag -s vX.Y.Z-emendo.1 -m "vX.Y.Z-emendo.1: upstream vX.Y.Z plus the Emendo patch series"
git push origin vX.Y.Z-emendo.1
```

and bump the `require` and `replace` lines in Emendo's `go.mod`.

## Bot setup

The workflow authenticates as a GitHub App, because mirroring upstream commits that touch `.github/workflows/`
needs the `workflows` permission, which the built-in `GITHUB_TOKEN` cannot have.

- App permissions, on this repository only: **Contents** read & write, **Pull requests** read & write,
  **Workflows** read & write.
- Repository variable `FORK_BOT_CLIENT_ID` (the App's client ID) and secret `FORK_BOT_PRIVATE_KEY`.
- The App is a bypass actor on the `emendo branches` ruleset, so it can create `emendo/vX.Y.Z` at an upstream tag.
  It never pushes to an existing `emendo/*` branch. Treat its private key as part of Emendo's supply chain.
