# Beacon

Beacon is a single Go binary that stores what a project promises (`.beacon/`, YAML in git) and checks the promises with code, so a coding agent cannot quietly change what was agreed. Module `github.com/ronz204/beacon`. The README says what it is; `MANUAL.md` says how to use it.

## Where things live

- `cmd/beacon/` entry point. `source/router` is the CLI (cobra, `--json` envelope, exit codes). `source/spider` holds records, the graph and signals. `source/weaver` holds checks, change levels and risk. `source/anchor` installs Beacon into the agent: the method guide, hooks, guard, rules, skills and the permission policy. `source/snares` holds the git hooks and CI. `source/kernel` and `source/system` are shared bases.
- Dependencies point one way: `router → snares → weaver → spider`, and `router → anchor`. Each piece is exposed only through its root package; the rest lives in its `internal/` (`domain`, `action`, `driver`). A `domain` package imports only `source/kernel` and the pure standard library.
- What `beacon install` writes comes from `source/anchor/internal/assets/`: `method.md` (the guide), `common/` (rules and skills), and `claude/settings.json` (the permission policy).
- `testing/integration/` runs the real binary, `testing/benchmark/` is the harness that measures Beacon with real agent sessions.
- The design knowledge base is `.claude/delta/`, written in Spanish; start at `portal.md`. It is the source of truth for design decisions. `DRAFTING.md` holds ideas that are not decisions yet. Everything else in the repo is in English.

## Commands

```sh
go build ./cmd/beacon
go test ./...                       # about 2 minutes: the integration suite builds the binary and creates git repos
go test ./source/anchor/...         # run the package you touched first
golangci-lint run ./...             # must report 0 issues
goreleaser release --snapshot --clean --skip=before   # local dry run, writes dist/ (ignored)
```

`BEACON_PILOT=1 go test -run TestPilot ./testing/benchmark` runs real agent sessions and spends tokens: never run it without being asked. It is tuned with `BEACON_PILOT_MODEL`, `_REPS`, `_CONDITIONS`, `_TASKS` and `_OUT`.

## How to work here

- Conventions are in `.claude/rules/` and load on their own: English-only code, Go style (80 columns, no comments in source or tests), the domain-layer rules, the lean-change ladder, and the commit and branch policy. Do not repeat them here.
- A behavior change comes with a test. New logic goes in the layer it belongs to; a rule that needs the file system or git lives in a `driver`, never in a `domain`.
- Skills and rules in `assets/common` have size caps and naming rules that tests check (names of six letters, 90 lines for a skill, 40 for a rule, descriptions up to 140 characters). Adding one needs no code, only a file.
- The guide in `method.md` is read by agents on every session, so every line costs tokens: change it only with a reason, and keep it under the cap its test sets.
- Commit by concern and by path, never `git add -A`. Pushing and pulling stay with the person: they push `main` and the `v*` tags that trigger the release workflow.

## Gotchas

- The working copy on Windows is CRLF while git stores LF, so `gofmt -l` lists every file. Trust `golangci-lint` and CI, not that listing.
- In Git Bash, an argument that starts with `/` (a slash command such as `/beacon-clotho`) is rewritten into a path: set `MSYS_NO_PATHCONV=1`.
- `claude -p` in a directory Claude Code does not trust yet ignores the `allow` entries of `.claude/settings.json`; `deny` still applies.
- In PowerShell, send records with `beacon record --file`, not through a pipe: the permission rule does not cover pipes.
- Beacon does not manage its own repository yet: there is no `.beacon/` here, and the managed block between `BEGIN BEACON` and `END BEACON` is for other projects. Do not run `beacon install` in this repo.
