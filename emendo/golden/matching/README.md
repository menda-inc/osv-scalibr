# Emendo golden matching fixtures

Fork-only (a `carry:` commit). Emendo's Scanner calls this fork's
`osvlocal.VulnerabilitiesAffectingPackage`, and these fixtures pin the behaviour
it relies on (SPEC-001 §4.3 and §7.3 in
[menda-inc/emendo](https://github.com/menda-inc/emendo)). They run with
upstream's own `make test`, so a rebase that breaks them fails CI.

```
go test ./emendo/golden/matching/
```

Every case must pass, the three diagnostic ones included. Against plain upstream
those three fail, and they are the defects this fork fixes:

| Case | Upstream | This fork |
|---|---|---|
| `git-range-before-ecosystem` | stops at the first non-`ECOSYSTEM`/`SEMVER` range: not affected | skips it and evaluates the rest |
| `pypi-advisory-name-not-normalised` | normalises only the package's name | normalises the advisory's name too |
| `unsupported-ecosystem` | panics in `semantic.MustParse` | no match, no panic |

For a pair that `semantic.Parse` rejects (`undecided: true`), the Scanner's
adapter reports it undecided and never calls the matcher. The test calls the
matcher anyway, to check that this fork neither panics on nor matches it.

## Source of truth

`testdata/` is a copy of `spike/osv-matching/testdata` in menda-inc/emendo, and
`adapt` mirrors that spike's package adapter. The only difference is a final
newline on each advisory JSON, which upstream's linelint check requires. Change
the fixtures there first, then copy them here.
