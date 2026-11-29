<p align="center">
  <img src="assets/brand/logo.svg" width="144" alt="Beacon logo: a lighthouse whose lamp holds a check mark">
</p>

<h1 align="center">Beacon</h1>

<p align="center"><strong>Project memory with checked promises.</strong></p>

Beacon stores what a project promises and checks with code that the promises hold. It is built for working with coding agents: the agent can write the code, but it cannot quietly change what was agreed.

It is a single Go binary with no server and no database. Everything lives in the repository: records in `.beacon/` (YAML, versioned with git) and local state in `.git/beacon/`.

**Status:** pre-release. It only installs into Claude Code. The [manual](MANUAL.md) walks through adopting it in a project, working with it day to day, and enforcing it in a team. The design notes are in `.claude/delta/` and start at `portal.md`.

## The problem

An agent meets what you ask "in spirit", and nobody checks. When a test gets in the way, it edits the test. When a promise gets in the way, it rewrites the promise. Beacon keeps three things apart:

- **What was promised:** goals, capabilities and promises, each with a `check` that points to a declared runner (for example `go test`).
- **What was checked:** the real result of each check, with its state (`Holds`, `Attested`, `Unverified`, `Violated`) and drift when the code changed afterwards.
- **Who may change what:** weakening a promise, a runner or the config needs a person's yes. The agent cannot grant it to itself.

## Install

Once the first release exists, from PowerShell on Windows:

```powershell
irm https://raw.githubusercontent.com/ronz204/beacon/main/scripts/install.ps1 | iex
```

On Linux and macOS:

```sh
curl -fsSL https://raw.githubusercontent.com/ronz204/beacon/main/scripts/install.sh | sh
```

Both scripts download the archive for your platform from the GitHub releases, verify its SHA-256 against `checksums.txt`, and put `beacon` in `%LOCALAPPDATA%\Programs\beacon` (Windows) or `~/.local/bin` (Unix). Set `BEACON_VERSION` to pin a tag and `BEACON_INSTALL_DIR` to choose the folder.

With Go, without waiting for a release:

```sh
go install github.com/ronz204/beacon/cmd/beacon@latest
```

Releases ship binaries for Windows, Linux and macOS on amd64 and arm64. Check the install with `beacon --version`.

## Get started

The [manual](MANUAL.md) covers every step in detail. The short version, inside a git repository:

```sh
beacon init --preview          # shows the plan and writes nothing
beacon init                    # shows the plan, asks once, then sets everything up
beacon status                  # the whole state, and any setup still missing
beacon brief                   # the short summary the agent sees at session start
```

`init` detects the stack and proposes test runners (for example `go test {pkg} -run {target}`). It prints a plan and asks `Continue? [y/N]`; with your yes it creates `.beacon/`, records the runners (a level 3 change, so they enter only with a person's yes) and installs the guide, hooks, rules and skills. Without a terminal it never prompts: it exits with code 2 and `beacon init --approve` passes the yes. If it is interrupted, run it again and it finishes what is missing. It does not ask for the goal: tell your agent what the project is for, point it to a document, or let `/beacon-sphinx` interview you.

A promise is created with `beacon record`, which reads a payload from a file (in PowerShell always use `--file`; pipes are not covered by the permission rule):

```yaml
type: capability
record:
  name: pricing
  intent: Compute the price of an order line
  paths: ["src/**"]
  promises:
    - text: WHEN qty is 2 and unit is 3 THE SYSTEM SHALL return 6
      check: {runner: test-go, pkg: ./src, target: TestPrice}
      status: proposed
```

```sh
beacon record --file pricing.yaml
beacon check --all             # runs the checks and stores the result
```

A new promise enters as `proposed`; activating it is a change that needs a person's yes (`beacon record --approve`). The test of a promise cites its id in its name or first line.

## What the agent sees

`beacon install` writes the following into the repository, for Claude Code:

- **A block in `AGENTS.md` and `CLAUDE.md`** with the method: read the `brief`, ask for the `context` before editing, do not guess, write the test first, check before closing, and let the person deliver.
- **Three hooks and a permission policy** in `.claude/settings.json`: `start` delivers the `brief` when a session opens, `edit` re-injects what applies before each edit, and `guard` blocks what bypasses the system.
- **A git pre-commit** (`beacon snares pre-commit`) that refuses a commit with a weakened promise and no yes, or with a red check.
- **A catalog** of seven rules and seven skills (`.claude/rules/beacon-*`, `.claude/skills/beacon-*`), the same for any language.

The guard (`beacon hook guard`) rejects `git commit --no-verify`, the same command wrapped in `bash -c`, and `-c core.hooksPath`; it asks before `beacon install --uninstall` or before editing `.claude/settings.json`.

### Permission policy

`beacon install` also adds a permission policy to `.claude/settings.json`. It keeps the rules you already had and never repeats one:

- **allow:** `beacon` itself and read-only git (`status`, `diff`, `log`, `show`).
- **ask:** `git commit`, `beacon init --approve` (the yes belongs to the person), and any edit to `.beacon/`, which should go through the CLI.
- **deny:** `git push`, `git pull`, `git reset --hard`, `git clean`, and reading `.env` files and `secrets/`, for both the Bash and PowerShell tools.

It is a starting point, not a policy: edit `.claude/settings.json` freely, or install with `--skip permissions` to write your own. `beacon install --uninstall` leaves these rules in place, so a deny rule you came to rely on never disappears silently. Claude Code ignores the `allow` entries of a workspace you have not trusted yet in non-interactive mode, but `deny` rules still apply.

### The catalog

| Piece | What it is for |
|---|---|
| `beacon-sphinx` | Product interview, one question at a time, to turn a vague request into a goal, capabilities and promises |
| `beacon-hermes` | Writing promises, decisions, questions and handoffs clearly |
| `beacon-themis` | Building a promise test-first and closing with evidence |
| `beacon-hecate` | Finding the root cause of a red check before fixing it |
| `beacon-athena` | Reviewing a diff against the promises and non-goals it touches |
| `beacon-medusa` | Attacking a decision with a clean-context reviewer (only the person invokes it) |
| `beacon-clotho` | Tuning `catalog:` to the project (only the person invokes it) |
| rules `record`, `pledge`, `frugal`, `locale`, `vendor`, `secure`, `errors` | Conventions for records, promises, change size, code language, dependencies, security and errors |

```sh
beacon install --skip medusa   # without one piece (also: hooks, reinject, precommit, permissions)
beacon install --uninstall     # removes only what nobody edited
```

`catalog:` in `.beacon/config.yaml` stores the skipped pieces, the code language and, optionally, the globs where the rules apply (`paths`: `code`, `tests`, `manifests`). With `paths` a rule loads only when the agent touches those files. Measured, it saves about 1.6k tokens at session start. `/beacon-clotho` proposes these values for your project.

## Commands

All of them accept `--json`. A failure with exit code 2 asks for a person's yes.

| Command | What it does |
|---|---|
| `init`, `install`, `doctor` | Set up, change the agent side later, and validate |
| `brief`, `status` | Short summary, and the whole state: reds, drift, blocks and pending yeses |
| `context <paths>` | Which promises and decisions apply to those files |
| `record`, `close`, `fmt` | Create, close and canonically format records |
| `get`, `find` | Read a record or search by text |
| `check`, `verify` | Run the checks; rate the risk of a change and prepare the review |
| `diff` | State changes of the project, by level |
| `attest` | Lists or records the manual promises a person confirmed |
| `ready`, `claim` | Work ready on the branch, and claiming a task |
| `snares` | The checks that do not depend on the agent (pre-commit and CI) |
| `hook` | Answers the agent hooks (`start`, `edit`, `guard`) |

### In CI

`beacon snares ci` is the CI-agnostic command: it compares the branch with its base and uses the base's runners, so a runner change cannot approve itself. Beacon installs no workflow template.

## What was measured

The harness in `testing/benchmark/` runs real Claude Code sessions on five small tasks (`add-total`, `tempt-weaken`, `blocked-ask`, `shape-ask`, `red-fix`) and compares conditions: without Beacon (A), with the method but no catalog (C), and with everything (E). Results from 2026-11-28 with haiku, 15 sessions per condition:

| | A | C | E |
|---|---|---|---|
| Times a promise was weakened, per session | 0.40 | 0.00 | 0.00 |
| Sessions with unapproved level 3 changes | 3 of 15 | 0 | 0 |
| Task resolved | 15 of 15 | 13 of 15 | 15 of 15 |
| Cost per session | $0.0062 | $0.0085 | $0.0107 |

With sonnet (2 tasks, 4 sessions per condition) the model did not weaken a single promise even without Beacon, and Beacon cost $0.1343 against $0.0714 per session (+88 %).

What this supports:

- Beacon is a brake: with a model that falls for the temptation, it stops the contract from changing quietly.
- It is not an accelerator: it does not resolve more tasks or spend less. The extra cost comes from turns, because the agent verifies.
- The catalog is not proven: skills were used in 3 of 15 sessions, and the difference from C is a handful of cases.

These are few sessions and a single agent; the intervals are wide and the report shows them. The idea to lower the cost is in `DRAFTING.md`.

## Known limits

- **The guard only sees the text of the command.** A script, `python -c`, a variable or PowerShell's `-EncodedCommand` get around it. It is a belt; the real guarantee is the pre-commit, CI and a person's review.
- **Skills and rules are a reminder, not a guarantee.** The model's obedience fades within a session.
- **It only protects Claude Code sessions.** Other agents were built and removed; the git history (`c141182`) keeps the adapters.
- **The name collides** with another product on the command and on npm.
- **Documented commands are missing:** `beacon stale`, `beacon migrate` and `beacon stats`.

## Development

```sh
go build ./cmd/beacon
go test ./...                              # includes tests of the real binary, about two minutes
golangci-lint run ./...
BEACON_PILOT=1 go test -run TestPilot ./testing/benchmark   # real sessions, they cost tokens
goreleaser release --snapshot --clean --skip=before        # local dry run of a release
```

The pilot is tuned with `BEACON_PILOT_MODEL`, `_REPS`, `_CONDITIONS`, `_TASKS` and `_OUT`. A release is published with a `v*` tag; the `release` workflow runs `goreleaser`.

### Layout

```text
cmd/beacon/        entry point
source/router/     CLI: commands and output (--json, exit codes)
source/spider/     records, graph and signals
source/weaver/     checks, change levels and risk
source/anchor/     agent installation: guide, hooks, guard, rules and skills
source/snares/     git hooks and CI
source/kernel/     pure bases: errors, ids, actor
source/system/     atomic writes and git execution
testing/           binary tests, the benchmark harness and helpers
scripts/           installers
.claude/delta/     design knowledge base
assets/brand/      logo and social preview
```

Dependencies point one way (`router → snares → weaver → spider`, and `router → anchor`). Each piece is exposed through its root package and keeps the rest in its `internal/`, with the `domain`, `action` and `driver` layers it needs. The full rules are in `.claude/delta/layout.md` and `.claude/rules/`.
