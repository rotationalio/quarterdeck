# Project Overview & Stack

Quarterdeck is Rotational’s authentication and authorization service. Today it issues 
JWTs for applications that share cookies. We are building a full OIDC provider and, 
later, a replicated secrets store; see the Design and Plan sections of README.md.

- Language: Go 1.26+ (see `go.mod` for exact toolchain)
- Architecture: Go HTTP service with binary built in `cmd/` and common code in `pkg/`

## Repository Layout

- `pkg/server` holds the gin handlers and routes (`routes.go`). Many handlers reply
  with JSON or with HTML/HTMX partials depending on the request (`htmx.IsWebRequest`,
  `c.Negotiate`); check which a handler serves before changing its reply.
- `pkg/api/v1` is imported as package `api` and holds the request and reply types.
- `pkg/store/v1` defines the `store.Store` interface. The SQLite implementation is in
  `pkg/store/v1/sqlite`, and server tests use the mock in `pkg/store/v1/mock`.
- SQLite migrations are in `pkg/store/v1/sqlite/migrations`, named `NNNN_name.sql`.
  Add a new migration for every schema change; never edit one that has already been
  applied. Test fixtures are in `pkg/store/v1/sqlite/testdata`.
- Store writes generate IDs, timestamps, and random values in Go, never in SQL, so that
  writes can later be replicated with Raft.
- Configuration comes from environment variables prefixed with `QD_`; run
  `go run ./cmd/quarterdeck config` to list them with their defaults.

## Commands

- Test all: `go test -race ./...`
- Lint: `staticcheck ./...` (CI uses `honnef.co/go/tools/cmd/staticcheck@2026.2.1`) and
  `go vet ./...`
- Format: `gofmt -s -l .` lists unformatted files; fix only the files you changed with
  `gofmt -s -w <files>`.
- Spellcheck: `cspell`, or `npx cspell <files>` to check only the files you changed
  (a full run reports words that are already in the repository).
- Before committing, run `staticcheck ./...` and `go test -race ./...`.

## Go Conventions

- Always pass `context.Context` as the first parameter in I/O or network functions.
- Use `any` instead of `interface{}`.
- Check errors by assigning in the `if` statement rather than with `:=` on the line
  before it. Declare the variables first (with `var`, or as named results), then
  assign them in the condition:

  ```go
  var idx *metadata.Index
  if idx, err = c.Index(identifier); err != nil {
  	return err
  }
  ```

### Errors

- Import `go.rtnl.ai/quarterdeck/pkg/errors` as `errors`; it re-exports `New`, `Fmt`, 
  `Is`, `As`, and `Join`, so do not import the standard library `errors` alongside it.
- Do not use `errors.New` inside of functions. Define errors as variables instead:
  errors that reach API clients are `errors.Status(code, message)` variables in
  `pkg/errors/errors.go`, and errors internal to a package go in that package's
  `errors.go` file. Wrapping a defined error with `errors.Fmt("%w: ...", ErrX)` inside
  a function is fine; the status is found with `errors.As` through any wrapping.
- Types that the API accepts implement `Validate() error`, which returns
  `errors.ValidationErrors` built with `errors.ValidationError` from field errors such
  as `errors.MissingField` and `errors.InvalidField`, so that every invalid field is
  reported in one 400 reply.
- HTTP handlers return errors rather than writing them; the server renders status
  errors and logs any other error as a generic 500, so internal details never reach
  the client.

## Testing Rules

- Find the CI plan in the .github/workflows folder.
- Co-locate unit tests (`*_test.go`) next to implementation files.
- Tests in `pkg/server` and its subpackages are white-box: they use the package under
  test (no `_test` packages and no `_internal_test.go` files).
- Prefer table-driven tests using `t.Run` subtests.
- Add a regression test for every bug fix when practical.
- Use "github.com/stretchr/testify/require" for assertion statements in tests
- Every new or changed require assertion must have a message explaining why the
  assertion is needed or what the assertion is testing for. Don't add messages to
  existing assertions in code you aren't otherwise changing.

## Documentation

- Use `cspell` to ensure spelling is correct; maintain the `cspell.json` file for
  correct spellings of words or variable names that `cspell` does not recognize.
- Lists in `cspell.json` are ordered alphabetically, ignoring case.
- Write documentation for a human reader: lead with what the reader needs, use plain
  words, and mark what is planned versus implemented. If the `readable-prose` skill
  is available, use it.

# PR Instructions

- We use Shortcut for project management; Shortcut stories are referred to as SC-XXXX
  where XXXX is the story number.
- If working on a Shortcut story make sure the branch is sc-XXXX/feature where XXXX is
  the story number and feature is a slugified short description of the feature.
- If working on a Shortcut story add "FIXES SC-XXXX" to the body of the git commit
  message.
- When working on a story, make sure it is added to the current sprint, assigned an
  owner if not already assigned, and moved to the "Working on it" state.
- Ensure all stories being worked on have an effort estimate of 1, 2, 3, 5, or 8 points.
- Start commit subjects and PR titles with a bracket prefix for the type of change:
  [FEAT] for features, [FIX] for bug fixes, or [CHORE], [DOCS], [STYLE],
  [REFACTOR], [PERF], or [TEST] where appropriate. This is not the `feat:` style of
  conventional commits.
- Fill PR descriptions from `.github/pull_request_template.md`.

### Git and attribution

- Don't stage or commit anything unless I explicitly ask you to. Saying "next step",
  or running a skill whose purpose is to commit, counts as asking.
- Never add attribution to commits, pull requests, or drafted text. That means no
  "Generated with ..." footers and no Co-Authored-By trailers.
- Never commit secrets such as `.env` files or local `*.db` databases.
- All git commits must be signed; prompt the user to unlock the gpg agent if needed.

# Improve these instructions

Suggest improvements only when a task reveals a concrete, reusable gap or conflict.
Explain the proposed change and ask before editing unless already requested. Otherwise
stay silent: do not announce "no improvements," invent suggestions, or repeat guidance
already captured here. Keep this general so that any local or remote agent can use it
as a reference, no matter the provider.
