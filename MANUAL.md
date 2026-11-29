# Beacon manual

How to bring Beacon into a project, work with it day to day, and enforce it in a team. The [README](README.md) says what Beacon is; this manual says how to use it.

## Contents

1. [The model in five minutes](#1-the-model-in-five-minutes)
2. [Install](#2-install)
3. [Adopt it in a project](#3-adopt-it-in-a-project)
4. [Day to day with an agent](#4-day-to-day-with-an-agent)
5. [Records reference](#5-records-reference)
6. [Checks and runners](#6-checks-and-runners)
7. [Changes that need a yes](#7-changes-that-need-a-yes)
8. [The catalog: rules and skills](#8-the-catalog-rules-and-skills)
9. [Permissions](#9-permissions)
10. [Teams and CI](#10-teams-and-ci)
11. [Troubleshooting](#11-troubleshooting)
12. [Uninstall](#12-uninstall)

## 1. The model in five minutes

Beacon keeps a small set of **records** in `.beacon/records/`, one YAML file each, versioned with git:

| Record | What it holds |
|---|---|
| goal | What the project is for, what success looks like, what it will not do |
| capability | A part of the system, with the `paths` it covers and its promises |
| promise | One observable result a capability guarantees, and the `check` that proves it |
| decision | What was decided, why, and which alternatives were rejected |
| question | Something nobody has answered yet; it can block work |
| guide | Knowledge the agent should read when it touches a part of the code |
| work, task | The request being worked on, and its subtasks |

Three ideas explain the rest:

- **A promise is only as good as its check.** The check points to a *runner* declared in `.beacon/config.yaml` (for example `go test`). `beacon check` runs it and stores the result. A promise is `Holds` only when a check passed, `Violated` when one failed, `Attested` when a person confirmed it by hand, and `Unverified` otherwise. If the code changed after the result, it is also marked as **drift**.
- **Weakening what was verified needs a person.** Editing the text of an active promise, deleting it, changing its check, or changing the runners are *level 3* changes. Beacon refuses them (exit code 2) until a person says yes. Adding a promise or answering a question does not need one.
- **Code decides, not the model.** The state, the levels and the checks are computed by the binary. The agent is told what to do through a guide, hooks, rules and skills, but the blocks that matter (the pre-commit, CI) do not depend on the agent cooperating.

## 2. Install

From a release (see the README for the one-line scripts), or with Go:

```sh
go install github.com/ronz204/beacon/cmd/beacon@latest
beacon --version
```

Requirements:

- **git.** Beacon assumes a git repository; it reads history to detect drift and to classify changes.
- **`beacon` on the `PATH`.** The hooks and the pre-commit call it by name. If it is missing, the pre-commit does nothing and the commit goes through.
- **Claude Code** for the agent integration. Nothing else is supported yet.

## 3. Adopt it in a project

Everything here is done once per project, from the repository root.

### 3.1 Start

```sh
beacon init
```

`init` creates `.beacon/`, detects the stack (for example `go`) and proposes the test runners it found, and opens one question: *what is the goal of this project, who is it for and what will it not do?* It does not write the runners yet; it prints a proposal.

### 3.2 Approve the runners

A runner is code that runs in CI, so it needs a yes. Show the proposal to whoever owns the project and, if they agree, save the JSON that `init` printed in `data.proposal` to a file (`beacon init --json` shows it) and run:

```sh
beacon record --approve --file runners.json
```

You can also write runners by hand in `.beacon/config.yaml` and approve them the same way:

```yaml
schema: 1
runners:
  test-go:
    run: [go, test, "{pkg}", -run, "{target}"]
```

### 3.3 Install into the agent

```sh
beacon install --preview     # what it would write
beacon install --approve     # write it
beacon doctor                # must say: no problems found
```

`install` is idempotent: a second run says `nothing to change`. `--approve` is needed the first time because the `catalog:` section of the config is a level 3 change. A person running `install` in their own terminal gives that yes themselves; an agent has to ask.

What it writes: a managed block in `AGENTS.md` and an `@AGENTS.md` import in `CLAUDE.md`, three hooks and an allow rule in `.claude/settings.json`, a git pre-commit hook, and the catalog (`.claude/rules/beacon-*`, `.claude/skills/beacon-*`). Commit these files; they are part of the project. Everything Beacon owns is marked, and `install` backs up any file before it changes it (kept 30 days in `.git/beacon/backups/`).

### 3.4 Give the project a goal

Open Claude Code and answer the open question. With the catalog installed, `beacon brief` says `skill: beacon-sphinx covers a product that is not shaped yet`, and `/beacon-sphinx` interviews you one question at a time and turns the answers into a goal, capabilities and promises.

If you prefer to do it by hand, write a goal:

```yaml
type: goal
record:
  statement: Customers pay the right price for what they buy
  success: Every order total matches the pricing rules in the spec
  status: active
  nongoals:
    - Taxes and currency conversion
```

```sh
beacon record --approve --file goal.yaml
beacon close <question-id> --reason "Answered by the goal"
```

Adding or changing the goal is a level 3 change, so it needs your yes (`--approve`). Close the open question about the goal afterwards. `init` also opens a question for each code area it finds without promises (for example *what should the code in `src/pricing` promise?*); close those as you answer them.

### 3.5 Write the first promise

A capability groups promises and says which files they cover:

```yaml
type: capability
record:
  name: pricing
  intent: Compute the price of an order line
  paths: ["src/pricing/**"]
  promises:
    - text: WHEN qty is 2 and unit is 3 THE SYSTEM SHALL return 6
      check: {runner: test-go, pkg: ./src/pricing, target: TestPrice}
      status: proposed
```

```sh
beacon record --file pricing.yaml
```

Write the promise so a test can fail it:

- **One observable result, with concrete inputs and outputs.** "After 5 failed sign-ins the account locks for 15 minutes", not "sign-in is secure".
- **One thing per promise.** If the text needs "and", split it.
- **Edge cases and permissions are promises of their own** when they matter. Agents build the main flow well and forget limits and errors if nobody asks.
- The optional `WHEN ... THE SYSTEM SHALL ...` form helps keep it testable.

The test that proves a promise cites its id (`bc-e839`) in its name or first line. `/beacon-hermes` helps write them.

### 3.6 Activate it

A new promise enters as `proposed`. Making it `active` is the person's decision:

Resend the same record with the ids Beacon gave it (`beacon get <id>` shows the current one) and `status: active`:

```yaml
type: capability
record:
  id: bc-ced3
  name: pricing
  intent: Compute the price of an order line
  paths: ["src/pricing/**"]
  promises:
    - id: bc-3d06
      text: WHEN qty is 2 and unit is 3 THE SYSTEM SHALL return 6
      check: {runner: test-go, pkg: ./src/pricing, target: TestPrice}
      status: active
```

```sh
beacon record --file pricing-active.yaml             # exit code 2: promise_activated needs a yes
beacon record --approve --file pricing-active.yaml   # after the person says yes
beacon check --all                                   # passed bc-3d06
```

To change any record, resend it whole. A promise without an `id` is a new one.

After this the project has a goal, a covered capability and a promise that holds. Commit `.beacon/`.

## 4. Day to day with an agent

You talk to the agent as usual. What changes is what happens around the conversation:

1. **A session starts.** The `start` hook runs `beacon brief` and gives the agent the active goal, blockers, red or drifting promises, open questions, work in progress and, when a situation matches, the skill to open.
2. **The agent edits.** Before each edit the `edit` hook runs `beacon context` for that file and injects the promises and decisions that apply, once per session.
3. **It writes the test first.** The guide tells it to cite the promise id, see the test fail for the right reason, and only then write code.
4. **It checks.** `beacon check <capability>` runs the related checks. It reports each promise as it really is.
5. **It hands over.** It does not commit or push. For manual promises whose code changed it asks you, one at a time, and records your answer with `beacon attest`.
6. **You commit.** The pre-commit hook runs the related checks and refuses the commit if a promise was weakened without a yes or a check is red.

When the agent needs to record something that lasts (a decision, a question, a new promise) it uses `beacon record --file`. Small changes need no record.

### What it looks like when Beacon blocks

```text
blocked: level 3 changes have no recorded yes
  .beacon/records/capabilities/bc-5b39-pricing.yaml promise bc-e839 promise_text_changed
hint: ask the person to approve the level 3 changes; if they say yes, send the record again with beacon record --approve
```

The agent is told to stop here, show you exactly what is pending, and resend with `--approve` only after you say yes.

### Commands you will use

| Command | When |
|---|---|
| `beacon brief` | The short state; also what the agent sees at the start |
| `beacon status` | The whole state: reds, drift, blocks and pending yeses |
| `beacon context <paths>` | Which promises and decisions apply to those files |
| `beacon check [capability] [--all]` | Run checks and store the results |
| `beacon verify` | Run the related checks, rate the risk of the change and prepare the review |
| `beacon diff` | Changes to the project state, by level |
| `beacon attest [promise...]` | List the manual promises to confirm, or confirm them with `--evidence <path or link>` |
| `beacon get <id>`, `beacon find <text>` | Read a record, or search them |
| `beacon close <id> --reason <text>` | Close a record and archive it |
| `beacon ready`, `beacon claim <task>` | See the work ready on this branch, and take a task |
| `beacon fmt`, `beacon doctor` | Rewrite records in canonical form; validate the state |

Every command accepts `--json`.

## 5. Records reference

Required fields are in bold. Unknown fields are kept when Beacon rewrites a file.

| Type | Fields |
|---|---|
| goal | **`statement`**, **`success`**, **`status`** (`active`, `achieved`, `dropped`), `nongoals` |
| capability | **`name`**, **`intent`**, **`promises`**, `paths`, `serves`, `nongoals` |
| promise (inside a capability) | **`text`**, **`check`**, **`status`** (`proposed`, `active`), `id` (given by Beacon), `refers` |
| decision | **`what`**, **`why`**, **`status`** (`active`, `superseded`), `where`, `supersedes`, `rejected`, `review`, `reviewed` |
| question | **`text`**, **`status`** (`open`, `answered`), `blocks`, `answer` |
| work | **`request`** (verbatim), **`status`** (`active`, `done`, `dropped`), `implements`, `serves`, `log` |
| task | **`title`**, **`parent`**, **`status`** (`open`, `claimed`, `done`), `blocks`, `implements`, `owner`, `branch` |
| guide | **`title`**, **`kind`**, `applies`, `always`, `review`, `reviewed`, `tags`, `audience`, `status` |

The payload of `beacon record` is always `{type, record}`, in YAML or JSON. Pass it with `--file`; in PowerShell never through a pipe, because the permission rule does not cover pipes.

- `paths` are a scope hint, not ownership: nobody has to know which capability a line belongs to.
- `nongoals` and `rejected` are lists of texts. They exist so the agent does not build or propose again what was already ruled out.
- A decision older than its review window (`review` in `config.yaml`, for example `decision: 6mo`) shows up as stale.

## 6. Checks and runners

A `check` is data pointing to a runner; it is never a command line.

```yaml
# .beacon/config.yaml (few, reviewed)
runners:
  test-node:
    run: [pnpm, --filter, "{pkg}", test, --, "{target}"]
```

```yaml
# a promise (many, cheap)
check: {runner: test-node, pkg: api, target: auth/lockout}
```

- Parameters are passed as separate arguments, **without a shell**, and cannot start with `-`, so nobody injects an option. The program (first item of `run`) never carries a parameter.
- A monorepo uses the same runner with a different `pkg`. If packages use different toolchains, declare one runner per ecosystem (`test-node`, `test-go`).
- **Manual promises** use `check: {manual: <steps>}`. They cannot be run, so a person confirms them: `beacon attest <id> --evidence <path or link>`. Only committed code can be attested, and the attestation falls to *drift* when the covered code changes.
- **Visual promises** use a runner with a `baseline` (globs of the approved screenshots). Changing a baseline is a level 3 change.
- A check has a fixed ceiling of 10 minutes; a timeout counts as `Violated`.
- Changing a runner is the one dangerous change: it is level 3, and in CI the runners of the base branch are used.

| Statement | Check it with |
|---|---|
| a button opens something, a form shows an error | an end-to-end runner: `Holds` |
| roles and accessible names | assertions on the accessibility tree: `Holds` |
| "did not change visually" | a visual runner against a base capture: `Holds` |
| "looks right" | `{manual: steps}` and the person's yes: `Attested` |

## 7. Changes that need a yes

| Level | What it is | What happens |
|---|---|---|
| 1 | Maintenance: answer a question, add detail to a guide, change `review` or `limits`, add `nongoals` or `rejected` | The agent does it |
| 2 | Adding: a new promise (`proposed`), a new decision | The agent does it; it shows in the session summary |
| 3 | Weakening or changing what is verified: edit the text or the check of an active promise, delete it, change the goal, the `runners`, the `schema`, the `catalog`, or a visual baseline | Beacon refuses with exit code 2 until a person says yes |

Details that matter:

- Activating a promise (`proposed` to `active`) also needs a yes.
- The rule is conservative: it may ask for a typo, but it never lets a weakening through. If the *normalized* text (no case or punctuation) is identical, it is level 1.
- Giving the yes is `beacon record --approve` with the same payload. Beacon stores `approved: {by, at, via}` on the record: `by` is the person (`human:<git user.name>`), `via` the agent that relayed it.
- A hand edit is already on disk, so there is nothing to refuse. `beacon diff` and `beacon status` show it as pending a yes, and the agent resolves it by resending the record with `--approve`.
- The `approved` field is a *mark*, not proof: the agent runs as the same system user and could write one. In a team the guarantee is the pull request review (see section 10).

## 8. The catalog: rules and skills

`beacon install` puts seven rules and seven skills in the repository. They are the same for any language and stack.

| Skill | When to use it |
|---|---|
| `beacon-sphinx` | A vague or new request. Interviews you one question at a time and ends in a goal, capabilities and promises |
| `beacon-hermes` | Writing promises, decisions, questions, guides, handoffs and PR text clearly |
| `beacon-themis` | Building a promise test-first and closing with each promise's real state |
| `beacon-hecate` | A red check or a bug: find the root cause before fixing, and leave the regression as a promise |
| `beacon-athena` | Reviewing a diff against the promises and non-goals it touches |
| `beacon-medusa` | Attacking a non-trivial decision with a reviewer of clean context. Only you invoke it |
| `beacon-clotho` | Adjusting `catalog:` to the project. Only you invoke it |

Rules: `record`, `pledge`, `frugal`, `locale`, `vendor`, `secure`, `errors`.

`medusa` and `clotho` do not appear in the model's list of skills; you call them as `/beacon-medusa` and `/beacon-clotho`.

### Tune it

```yaml
# .beacon/config.yaml
catalog:
  skip: [medusa]              # pieces that are not installed
  language:
    code: en                  # language of identifiers and error messages
    ui: fr                    # optional: the text the user sees on screen
  paths:                      # optional: where the rules apply
    code: ["src/**"]          # frugal, locale, secure
    tests: ["tests/**"]       # pledge
    manifests: [package.json] # vendor
```

- Without `paths` the rules load in every session. With `paths` they load only when the agent touches those files, which saves about 1.6k tokens at the start of a session.
- Changing `catalog:` is level 3, so it needs your yes. `/beacon-clotho` reads the project and proposes the values for you to approve.
- `beacon install --skip <piece>` leaves out one piece. `--skip hooks`, `--skip reinject` and `--skip precommit` leave out the corresponding part.
- Everything Beacon installs is prefixed `beacon-`. A rule or skill you write without that prefix is never touched.
- Beacon does not impose a code style, an architecture or a git policy. Those are yours: write them as your own rules.

## 9. Permissions

`beacon install` only allows its own commands (`Bash(beacon *)` and `PowerShell(beacon *)`). What else the agent may run is up to you. `templates/claude/settings.json` is a starting point:

```sh
cp templates/claude/settings.json .claude/settings.json   # before beacon install
```

The template is in the repository and in every release archive.

- **allow:** read-only git.
- **ask:** `git commit`, and edits to `.beacon/`.
- **deny:** `git push`, `git pull`, `git reset --hard`, `git clean`, and reading `.env` files and `secrets/`, for Bash and PowerShell.

`beacon install` keeps your rules and adds its own; `--uninstall` gives the file back byte for byte.

### The guard

The `guard` hook adds a second layer. It rejects `git commit --no-verify` (also inside `bash -c`, and with `-c core.hooksPath`), and it asks before `beacon install --uninstall` or before editing `.claude/settings.json`. It only reads the text of the command, so a script, `python -c`, a variable or PowerShell's `-EncodedCommand` get around it. Treat it as a belt. The guarantees are the pre-commit, CI and review.

In non-interactive mode (`claude -p`), Claude Code ignores the `allow` rules of a workspace it does not trust yet; `deny` rules still apply. Run Claude Code interactively once in the directory and accept the trust dialog.

## 10. Teams and CI

Local hooks can be skipped, and the agent can be told to skip them. The real guarantee is CI plus a person's review.

### CI command

`beacon snares ci` is CI-agnostic and exits with code 2 when something blocks. In one call it:

1. Recalculates the checks from scratch.
2. Uses the `runners` of the **base branch**, so a pull request cannot run runners it introduces itself.
3. Requires a human `approved.by` on every level 3 change.
4. Writes the pull request comment (`--comment <file>`) with `beacon diff` classified by level.
5. Fails on a red promise or an unapproved level 3 change.

Flags: `--base <branch or commit>`, `--scope all|touched`, `--comment <file>`.

**CI needs the full history**: `beacon diff` compares against the base branch, so a shallow clone is not enough. In GitHub Actions, use `fetch-depth: 0`. Beacon installs no workflow template; this is one possible setup:

```yaml
name: beacon
on:
  pull_request:
jobs:
  beacon:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
        with:
          fetch-depth: 0
      - uses: actions/setup-go@v7
        with:
          go-version-file: go.mod
      - run: go install github.com/ronz204/beacon/cmd/beacon@latest
      - run: beacon snares ci --base origin/${{ github.base_ref }} --comment comment.md
```

This example has not been run against a real pipeline; adapt it to yours. If you use a merge queue, run the same command on the merged commit before it reaches the main branch; the fields of GitHub's `merge_group` payload have not been verified, and `beacon snares ci` falls back to `git merge-base` when the base arrives empty.

### Who can approve

The `approved` field is a mark. What makes it real is that a person reviews the pull request, where the diff is already classified by level. Require that review on `.beacon/records/capabilities/**` (CODEOWNERS or a required review on your hosting) and on the baseline files of visual runners.

`.gitattributes` marks `.beacon/**` as generated so GitHub collapses those diffs.

## 11. Troubleshooting

| Symptom | What it means and what to do |
|---|---|
| `beacon doctor` reports problems | Read the findings: each has a file and a code. After an unavoidable hand edit run `beacon fmt` and then `beacon doctor` |
| `approval_required` / exit code 2 | A level 3 change with no yes. Show the person what is pending; resend with `--approve` only after they say yes |
| `payload_invalid` | The payload is not `{type, record}` or lacks a field. The error prints the fields in `details`; add `--json` for the full list |
| `promise_unknown: omit the id of a new promise` | A new promise has no `id`. To edit an existing one, use the id Beacon gave it |
| `runner_missing` | The check names a runner that is not in `config.yaml`. Add it (with a yes) or fix the check |
| `attest_uncommitted` | Only committed code can be attested. Commit the capability's code first |
| The brief says `Red (result older than the code, run beacon check)` | The stored result is from older code. Run `beacon check` to refresh it |
| A hook does nothing | `beacon` is not on the `PATH` of the agent's shell, or the directory has no `.beacon/`. The hooks stay silent by design in a repo without Beacon |
| The pre-commit does not run | `beacon` is not on the `PATH` of the shell that commits; with no binary the hook does nothing |
| Agent output says a command was blocked | The guard, the permission rules or an unapproved level 3 change. The message names which |
| `beacon: command not found` on Windows after install | Open a new terminal: the installer updated your user `PATH` |

Local state (results, claims, counters, backups) lives in `.git/beacon/`. It can be deleted without consequences, except the backups.

## 12. Uninstall

```sh
beacon install --uninstall
```

It removes only what Beacon installed and nobody edited: the managed blocks, the hooks, the allow rule, the pre-commit and the catalog pieces. A file you edited is kept and reported. Your `.beacon/` records stay, because they are the project's memory; delete the folder yourself if you want them gone. After an uninstall `beacon doctor` reports the catalog pieces as missing, because the `catalog:` section of the config is kept on purpose.
