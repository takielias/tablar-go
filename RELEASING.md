# Releasing

A published version can't be changed, because the public Go proxy keeps it. A mistake is fixed with a new version, and `retract` in `go.mod` marks the bad one.

## Before the tag

1. CI on `main` is green, and so is the weekly run with the newest Laravel Go.
2. `cd assets && npm ci --ignore-scripts && npm run build` changes nothing in `dist/` and `THIRD_PARTY_NOTICES.md`.
3. `CHANGELOG.md` has the version and its date in place of "Unreleased". It lists every view whose file changed, because apps may have copied it.
4. [parity/differences.md](parity/differences.md) still says what is different from PHP, and why.
5. `scripts/demo.sh` works, also on a real iPhone and in Safari on a Mac.
6. The README and `docs/` match the code. `version=.` in `scripts/check-docs.sh` checks the guides with the code of this folder.

## The tag

```shell
git tag -a v0.1.0 -m v0.1.0
git push origin v0.1.0
```

Copy the part of `CHANGELOG.md` into a GitHub release.

## After the tag

1. Set `version=v0.1.0` in `scripts/check-docs.sh` and run it. It follows the guides in a new app, with the published version.
2. In `takielias/os-docs`, set `commit` and `release` in `scripts/tablar-go.mjs`, run it, and open a pull request with the new text.
3. Look at the page on [pkg.go.dev](https://pkg.go.dev/github.com/takielias/tablar-go).
