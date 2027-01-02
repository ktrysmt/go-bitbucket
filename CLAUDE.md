# go-bitbucket conventions

## Testing policy

Before declaring a task complete, run all three suites:

1. `make test/unit` (or `make test/unit-short` if no network) — package-level
   unit tests in the repo root.
2. `make test/mock` — gomock-based interface tests under `mock_tests/`.
3. `make test/swagger` — contract tests under `tests/` against a Prism mock
   server bound to `:4010`.

Never substitute `make test/ci` (which only runs build + unit-short + mock)
for the full set. Swagger contract coverage is mandatory.

### Running the swagger suite

The Prism mock server is launched via Docker (per `tests/README.md`):

```sh
make test/swagger/server
```

Then in a separate shell:

```sh
make test/swagger
```

All tests must pass. Do not point Prism at the original
`https://bitbucket.org/api/swagger.json`: it answers 500 for schemas with
circular references, which `tests/mockspec` removes.

If the server does not come up (connection refused, daemon errors), verify
that the Docker daemon (this repo's primary maintainer runs Rancher Desktop)
is up before retrying:

```sh
docker info >/dev/null 2>&1 || open -a "Rancher Desktop"
```

Re-run `make test/swagger/server` once `docker info` reports a healthy daemon.
The same step works for Docker Desktop or OrbStack — substitute the app name
in the `open -a` invocation.

## Release policy

Before merging any PR and before cutting a release with
`gh release create ... --generate-notes`, the full test set above
(unit + mock + swagger) must pass locally on the head commit. Do not
rely on a green CI alone — `make test/ci` skips swagger contract
coverage. Concretely:

1. Check out the branch (or `master` for a release tag) at the exact
   commit being merged or tagged.
2. Run unit, mock, and swagger as documented above. Start the Prism
   container first; do not skip swagger because Prism is not running.
3. Only after all three are green: `gh pr merge --squash` (per PR) or
   `gh release create vX.Y.Z --generate-notes`.

If a swagger run surfaces a regression that is in scope of the PR or
release, fix it before merging or tagging. Swagger failures unrelated to
the change (for example, after Bitbucket updates its Swagger document)
should be called out in the PR description, not silently shipped.

## Output language

Follow `~/.claude/CLAUDE.md`: chat replies in Japanese, code/identifiers in
English, LLM-facing artifacts (this file included) in English.

Exception: write all text on github.com in short, plain English. This covers PR
titles and descriptions, issues, comments (review comments included), commit
messages and release notes. This rule overrides the instruction in
`~/.claude/CLAUDE.md` to write GitHub posts in Japanese, because most users of
this library read English.
