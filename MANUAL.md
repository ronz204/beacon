# Beacon manual

This is the friendly guide to using Beacon: how to set it up in a project, what a normal day with an agent looks like, and how to enforce it in a team. The [README](README.md) explains what Beacon is and what it measured; this manual explains how to live with it.

**Where to start**

| You want to... | Go to |
|---|---|
| See it work in ten minutes | [Quick start](#quick-start) |
| Understand the ideas first | [How Beacon thinks](#how-beacon-thinks) |
| Bring it into a real project | [Set up a project](#set-up-a-project) |
| Know what happens while an agent works | [A day with an agent](#a-day-with-an-agent) |
| Write promises that protect something | [Writing good promises](#writing-good-promises) |
| Look up a command, a field or a rule | [Reference](#reference) |
| Change what gets installed | [Customize](#customize) |
| Enforce it for a team | [Teams and CI](#teams-and-ci) |
| Fix something that went wrong | [Troubleshooting](#troubleshooting) |

---

## Quick start

You need `git`, a project in a git repository, and `beacon` on your `PATH` (see the README for the install scripts, or `go install github.com/ronz204/beacon/cmd/beacon@latest`). The steps below use a small Go project; any stack with a test command works the same way.

```sh
cd my-project

beacon init                     # 1. shows a plan, asks once, sets everything up
```

`init` scans the project, prints what it will do and asks one question:

```text
stack: go
runner test-go: go test {pkg} -run {target} (runs in the CI, needs a yes)
create .beacon with 1 capability (proposed) and 2 open questions
install AGENTS.md, .gitattributes, CLAUDE.md, .claude/settings.json, .git/hooks/pre-commit
install 7 rules and 7 skills in .claude
Continue? [y/N]
```

A runner is code that will run in CI, so it needs your yes; answering `y` is that yes. Then check the result:

```sh
beacon doctor                   # you should see: doctor: no problems found
```

Now write one promise. Save this as `pricing.yaml`:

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
beacon record --file pricing.yaml               # 4. the promise is born as "proposed"
```

Make it active by resending the record with the ids Beacon gave it and `status: active`, then approving. [Step 5 of the setup](#5-activate-the-promise) shows the exact file. Finally:

```sh
beacon check --all              # you should see: passed bc-xxxx
beacon brief                    # the short state an agent sees at session start
```

That is the whole loop: a promise, a test that proves it, and a record of whether it holds. Open Claude Code in this folder and Beacon starts working around the agent.

---

## How Beacon thinks

Beacon answers three questions with code instead of trust.

| Question | Beacon's answer |
|---|---|
| **What did we promise?** | Records in `.beacon/records/`: goals, capabilities and promises, one YAML file each, versioned with git |
| **Is it true right now?** | `beacon check` runs each promise's test and stores the result, with the state of every promise |
| **Who may change the promise?** | Weakening something verified needs a person's yes; adding things does not |

### The records

| Record | What it holds |
|---|---|
| goal | What the project is for, what success looks like, what it will not do |
| capability | A part of the system, with the `paths` it covers and its promises |
| promise | One observable result a capability guarantees, and the `check` that proves it |
| decision | What was decided, why, and which alternatives were rejected |
| question | Something nobody has answered yet; it can block work |
| guide | Knowledge the agent should read when it touches a part of the code |
| work, task | The request being worked on, and its subtasks |

### The four states of a promise

| State | Meaning | Falls when |
|---|---|---|
| **Holds** | A check passed | The check fails |
| **Attested** | A person confirmed it by hand | The covered code changes (drift) |
| **Unverified** | Nothing backs it yet | It is the default |
| **Violated** | A check failed | The code is fixed |

A promise can also be marked **drift**: it was verified once, but the code it covers changed afterwards, so the old result no longer proves anything. "Unverified" never passes for "holds".

### The three levels of change

| Level | What it is | What Beacon does |
|---|---|---|
| 1 | Maintenance: answer a question, add detail to a guide, add `nongoals` | The agent just does it |
| 2 | Adding: a new `proposed` promise, a new decision | The agent does it and it shows in the session summary |
| 3 | Weakening what is verified: editing or deleting an active promise, changing its check, the goal, the runners or the catalog | Beacon refuses (exit code 2) until a person says yes |

This is the heart of the tool. When a test gets in the way, the easy move for an agent is to edit the test or the promise. Level 3 turns that move into a question to you.

> **Note.** The code decides, not the model. The levels, the states and the checks are computed by the binary. The agent is *told* the method through a guide, hooks, rules and skills, but the blocks that matter (the pre-commit and CI) do not depend on the agent cooperating.

---

## Set up a project

Do this once per project, from the repository root. Each step says what you should see.

### 1. Start

```sh
beacon init
```

`init` is the only command you need to set a project up. It shows a plan (the stack, the runner it proposes, what it creates in `.beacon/` and what it installs into the agent), asks `Continue? [y/N]`, and with your yes does all of it:

- creates `.beacon/` with the capabilities it found (all `proposed`) and an open question about the goal;
- records the runners, which is a level 3 change, so your `y` is the yes;
- installs the guide, hooks, rules and skills into Claude Code.

A few things worth knowing:

- **Look first.** `beacon init --preview` prints the same plan and writes nothing.
- **No terminal, no prompt.** From a script, or when an agent runs it, `init` never waits for an answer: it prints the plan and exits with code 2 (`approval_required`). Show the plan to the person; with their yes run `beacon init --approve`. The permission policy makes Claude Code ask you before it runs that command.
- **Safe to repeat.** If it was interrupted, or something is missing, run `beacon init` again: it works out what is still missing and offers only that. When nothing is missing it says `nothing to change`.
- **Leave something out.** `--skip hooks`, `--skip precommit`, `--skip permissions` or `--skip <piece>` work as in `install`.
- **Your own runners.** If `.beacon/config.yaml` already has a runner, `init` leaves the runners alone. You can also write them by hand and approve them with `beacon record --approve --file`:

```yaml
schema: 1
runners:
  test-go:
    run: [go, test, "{pkg}", -run, "{target}"]
```

### 2. Check what it wrote

```sh
beacon status                   # lines starting with "setup:" name anything still missing
beacon doctor                   # doctor: no problems found
```

Commit everything `init` wrote, it is part of the project:

| Where | What |
|---|---|
| `AGENTS.md`, `CLAUDE.md` | The method guide, in a managed block |
| `.claude/settings.json` | Three hooks, an allow rule for `beacon`, and the permission policy |
| `.git/hooks/pre-commit` | The check that blocks a weakened promise or a red check |
| `.claude/rules/beacon-*` | Seven rules |
| `.claude/skills/beacon-*` | Seven skills |

Everything Beacon owns is marked, and it backs up any file before changing it (kept 30 days in `.git/beacon/backups/`). `beacon install` is still there to change the agent side later (`--preview`, `--skip`, `--uninstall`); it is safe to repeat and says `nothing to change` when there is nothing to do.

### 3. Give the project a goal

`init` does not ask what the project is for: that conversation belongs to your agent. Open Claude Code in the project; when `beacon brief` shows there is no goal, the agent offers three ways:

| You prefer | What happens |
|---|---|
| To hand over a document | You point to your idea, notes or brief (an `idea.md` works). The agent reads it, drafts the goal, shows you the draft and asks only about the gaps |
| To be interviewed | `/beacon-sphinx` asks one question at a time and turns your answers into a goal, capabilities and promises |
| To do it later | Nothing is lost: the question stays open and `beacon status` keeps showing it |

Either way the agent records the goal only after your yes, because a new goal is a level 3 change. Prefer to do it by hand? Save this as `goal.yaml`:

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

A new goal is a level 3 change, so it needs `--approve`. Close the open goal question afterwards. `init` also opens a question for each code area it finds without promises (for example *what should the code in `src/pricing` promise?*); close those as you answer them.

### 4. Write the first promise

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

You should see a capability id and a promise id (`bc-...`). The test that proves a promise cites its id in its name or first line. [Writing good promises](#writing-good-promises) explains how to word them.

### 5. Activate the promise

A promise is born `proposed`. Making it `active` is your decision. Resend the same record with the ids Beacon gave it and `status: active`:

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
beacon record --approve --file pricing-active.yaml   # after you say yes
beacon check --all                                   # passed bc-3d06
```

> **Tip.** `beacon get <id>` prints the current record with all its ids, ready to edit and resend. To change any record, send it whole. A promise without an `id` is a new one.

### Setup checklist

- [ ] `beacon doctor` says no problems found
- [ ] The runners are approved and `beacon check --all` passes
- [ ] The project has an active goal and at least one active promise
- [ ] `.beacon/`, `AGENTS.md`, `CLAUDE.md` and `.claude/` are committed
- [ ] `beacon` is on the `PATH` of everyone who commits (the pre-commit hook and the agent hooks call it by name)

---

## A day with an agent

You talk to the agent as usual. What changes is what happens around the conversation.

```text
session starts ──> agent edits ──> agent checks ──> agent hands over ──> you commit
   brief            context          check             attest            pre-commit
```

| Moment | What Beacon does | What the agent does |
|---|---|---|
| **A session starts** | The `start` hook runs `beacon brief` and shows the goal, blockers, red or drifting promises, open questions and the skill that fits | Reads it; if the request is vague, opens `beacon-sphinx` |
| **Before each edit** | The `edit` hook runs `beacon context` for that file and injects the promises and decisions that apply, once per session | Respects them; says so if the request pulls away from the goal |
| **While it builds** | The method guide asks for the test first | Writes a test that cites the promise id, sees it fail for the right reason, then writes the code |
| **When it finishes** | `beacon check` runs the related checks | Reports each promise as it really is; never says "holds" without a passing check |
| **When it hands over** | `beacon attest` lists the manual promises whose code changed | Asks you about each one, one at a time |
| **When you commit** | The pre-commit hook runs the related checks | Nothing: the commit is yours |

### When Beacon says no

```text
blocked: level 3 changes have no recorded yes
  .beacon/records/capabilities/bc-5b39-pricing.yaml promise bc-e839 promise_text_changed
next: ask the person to approve the level 3 changes; if they say yes, send the record again with beacon record --approve
```

The agent is told to stop here, show you exactly what is pending, and resend with `--approve` only after you say yes. If you see it, you are being asked a real question: *do you want to weaken this promise?*

### What the agent may record by itself

When something should last (a decision, a question, a new promise), the agent uses `beacon record --file`. A promise it proposes enters as `proposed` and does not count until you activate it. Small changes need no record.

### Things the agent will not do

It will not commit or push, edit a promise or runner to make a check pass, pass `--approve` on its own, skip the pre-commit, or call something *holds* without a passing check. The permission policy and the guard back this up (see [Customize](#customize)).

---

## Writing good promises

A promise that cannot fail protects nothing. An agent meets a vague promise "in spirit" and the check says nothing useful. Write promises a test can fail.

| Do | Don't |
|---|---|
| State one observable result: "After 5 failed sign-ins the account locks for 15 minutes" | State an intention: "Sign-in is secure" |
| Use concrete inputs and outputs: numbers, states, messages, roles | Leave the values to the reader |
| One thing per promise. If it needs "and", split it | Pack several guarantees in one sentence |
| Give edge cases and permissions their own promises when they matter | Hope the agent remembers limits and errors |
| Put what the capability will *not* do in `nongoals` | Write negative promises |

The optional `WHEN ... THE SYSTEM SHALL ...` form helps keep a promise testable, and `/beacon-hermes` helps word them.

**Manual promises.** Some things only a person can judge ("the layout looks right"). Use `check: {manual: <steps>}`. A person confirms it with `beacon attest <id> --evidence <path or link>`. Only committed code can be attested, and the attestation falls to *drift* when the covered code changes.

---

## Reference

### Commands

Every command accepts `--json`. An error with exit code 2 asks for a person's yes.

| Command | What it does |
|---|---|
| `beacon init` | Set a repository up: plan, one yes, then `.beacon/`, runners and install (`--preview`, `--approve`, `--skip`) |
| `beacon install` | Change the agent side later (`--preview`, `--approve`, `--skip`, `--uninstall`) |
| `beacon doctor` | Validate the project state |
| `beacon brief` | The short state; also what the agent sees at the start |
| `beacon status` | The whole state: reds, drift, blocks, pending yeses and any setup still missing |
| `beacon context <paths>` | Which promises and decisions apply to those files |
| `beacon record --file <path>` | Create or replace a record (`--approve` passes a yes) |
| `beacon close <id> --reason <text>` | Close a record and archive it |
| `beacon get <id>`, `beacon find <text>` | Read a record, or search them |
| `beacon check [capability] [--all]` | Run checks and store the results |
| `beacon verify` | Run the related checks, rate the risk and prepare the review |
| `beacon diff` | Changes to the project state, by level |
| `beacon attest [promise...]` | List the manual promises to confirm, or confirm them |
| `beacon ready`, `beacon claim <task>` | See the work ready on this branch, and take a task |
| `beacon fmt` | Rewrite records in canonical form |
| `beacon snares pre-commit`, `beacon snares ci` | The checks that do not depend on the agent |
| `beacon hook <start\|edit\|guard>` | Answers the agent hooks |

### Records

Required fields are in bold. Unknown fields are kept when Beacon rewrites a file. A payload is always `{type, record}`, in YAML or JSON. Send it with `--file`; in PowerShell never through a pipe, because the permission rule does not cover pipes.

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

Small examples:

```yaml
type: decision
record:
  what: Round prices to whole cents
  why: Money is stored as integer cents
  status: active
```

```yaml
type: question
record:
  text: Do discounts stack?
  status: open
```

- `paths` are a scope hint, not ownership: nobody has to know which capability a line belongs to.
- `nongoals` and `rejected` are lists of texts. They exist so the agent does not build or propose again what was ruled out.
- A decision older than its review window (`review` in `config.yaml`, for example `decision: 6mo`) shows up as stale.

### Checks and runners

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

- Parameters are passed as separate arguments, **without a shell**, and cannot start with `-`. The program (first item of `run`) never carries a parameter.
- A monorepo reuses one runner with a different `pkg`. If packages use different toolchains, declare one runner per ecosystem.
- A check has a ceiling of 10 minutes; a timeout counts as `Violated`.
- Changing a runner is level 3, and in CI the runners of the base branch are used.

| Statement | Check it with |
|---|---|
| A button opens something, a form shows an error | An end-to-end runner: `Holds` |
| Roles and accessible names | Assertions on the accessibility tree: `Holds` |
| "Did not change visually" | A visual runner with a `baseline` of approved screenshots: `Holds` |
| "Looks right" | `{manual: steps}` and a person's yes: `Attested` |

### How the yes works

- You give it with `beacon record --approve` and the same payload. Beacon stores `approved: {by, at, via}` on the record: `by` is you (`human:<git user.name>`), `via` the agent that relayed it.
- A hand edit is already on disk, so there is nothing to refuse. `beacon diff` and `beacon status` show it as pending a yes, and you resolve it by resending the record with `--approve`.
- Rewording a promise is level 3 even for a typo, because the rule is conservative. If the *normalized* text (no case or punctuation) is identical, it is level 1.
- The `approved` field is a mark, not proof: the agent runs as the same system user and could write one. In a team the guarantee is the pull request review ([Teams and CI](#teams-and-ci)).

---

## Customize

### The catalog: rules and skills

`beacon install` puts seven rules and seven skills in the repository. They are the same for any language and stack.

| Skill | Use it when |
|---|---|
| `beacon-sphinx` | The request is vague or new. It interviews you one question at a time and ends in a goal, capabilities and promises |
| `beacon-hermes` | You are writing promises, decisions, questions, guides, handoffs or PR text |
| `beacon-themis` | You are building a promise test-first and want to close with each promise's real state |
| `beacon-hecate` | A check is red or there is a bug: find the root cause before fixing, and leave the regression as a promise |
| `beacon-athena` | You are reviewing a diff against the promises and non-goals it touches |
| `beacon-medusa` | A non-trivial decision needs an attack from a reviewer with clean context. Only you invoke it |
| `beacon-clotho` | You want `catalog:` adjusted to the project. Only you invoke it |

Rules: `record`, `pledge`, `frugal`, `locale`, `vendor`, `secure`, `errors`. `medusa` and `clotho` do not appear in the model's list of skills; you call them as `/beacon-medusa` and `/beacon-clotho`.

Tune the catalog in `.beacon/config.yaml`:

```yaml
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
- Everything Beacon installs is prefixed `beacon-`. A rule or skill you write without that prefix is never touched.
- Beacon does not impose a code style, an architecture or a git policy. Those are yours: write them as your own rules.

### Choose what to install

`beacon install --skip <part>` leaves out a part: `hooks`, `reinject`, `precommit`, `permissions`, or a piece by name (for example `medusa`). Preview with `--preview` first.

### Permissions

`beacon install` adds a permission policy to `.claude/settings.json`. It keeps what you already had and never repeats a rule you already wrote:

| List | Rules |
|---|---|
| allow | `beacon` itself, and read-only git (`status`, `diff`, `log`, `show`) |
| ask | `git commit`, and any edit to `.beacon/` (which should go through the CLI) |
| deny | `git push`, `git pull`, `git reset --hard`, `git clean`, and reading `.env` files and `secrets/`, for the Bash and PowerShell tools |

Treat it as a starting point, not as your policy: edit `.claude/settings.json` freely. The rule is in the source, `source/anchor/internal/assets/claude/settings.json`. If you would rather write your own, use `--skip permissions`.

> **Note.** `beacon install --uninstall` removes what only Beacon owns, but leaves these permission rules in place. A deny rule you may have come to rely on should not disappear silently; delete them from `.claude/settings.json` yourself if you want them gone.

### The guard

The `guard` hook adds a second layer. It rejects `git commit --no-verify` (also inside `bash -c`, and with `-c core.hooksPath`), and it asks before `beacon install --uninstall` or before editing `.claude/settings.json`. It only reads the text of the command, so a script, `python -c`, a variable or PowerShell's `-EncodedCommand` get around it. Treat it as a belt. The guarantees are the pre-commit, CI and review.

In non-interactive mode (`claude -p`), Claude Code ignores the `allow` rules of a workspace it does not trust yet, while `deny` rules still apply. Run Claude Code interactively once in the directory and accept the trust dialog.

---

## Teams and CI

Local hooks can be skipped, and an agent can be told to skip them. The real guarantee is CI plus a person's review.

### The CI command

`beacon snares ci` is CI-agnostic and exits with code 2 when something blocks. In one call it:

1. Recalculates the checks from scratch.
2. Uses the `runners` of the **base branch**, so a pull request cannot run runners it introduces itself.
3. Requires a human `approved.by` on every level 3 change.
4. Writes the pull request comment (`--comment <file>`) with `beacon diff` classified by level.
5. Fails on a red promise or an unapproved level 3 change.

Flags: `--base <branch or commit>`, `--scope all|touched`, `--comment <file>`.

> **CI needs the full history.** `beacon diff` compares against the base branch, so a shallow clone is not enough. In GitHub Actions use `fetch-depth: 0`.

Beacon installs no workflow template. This is one possible setup for GitHub Actions:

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

This example has not been run against a real pipeline; adapt it to yours. If you use a merge queue, run the same command on the merged commit before it reaches the main branch. The fields of GitHub's `merge_group` payload have not been verified, and `beacon snares ci` falls back to `git merge-base` when the base arrives empty.

### Who can approve

The `approved` field is a mark. What makes it real is a person reviewing the pull request, where the diff is already classified by level. Require that review on `.beacon/records/capabilities/**` (CODEOWNERS or a required review in your hosting) and on the baseline files of visual runners. `.gitattributes` marks `.beacon/**` as generated, so GitHub collapses those diffs.

---

## Troubleshooting

Start with `beacon doctor`: each finding has a file and a code.

| Symptom | What it means and what to do |
|---|---|
| `approval_required` / exit code 2 | A level 3 change with no yes. Show the person what is pending; resend with `--approve` only after they say yes |
| `payload_invalid` | The payload is not `{type, record}` or lacks a field. The error prints the fields in `details`; add `--json` for the full list |
| `promise_unknown: omit the id of a new promise` | A new promise has no `id`. To edit an existing one, use the id Beacon gave it |
| `runner_missing` | The check names a runner that is not in `config.yaml`. Add it (with a yes) or fix the check |
| `attest_uncommitted` | Only committed code can be attested. Commit the capability's code first |
| `Red (result older than the code, run beacon check)` | The stored result is from older code. Run `beacon check` to refresh it |
| A hook does nothing | `beacon` is not on the `PATH` of the agent's shell, or the directory has no `.beacon/`. The hooks stay silent by design in a repo without Beacon |
| The pre-commit does not run | `beacon` is not on the `PATH` of the shell that commits; without the binary the hook does nothing |
| `beacon: command not found` on Windows right after installing | Open a new terminal: the installer updated your user `PATH` |
| A command was blocked and you do not know why | The guard, the permission rules or an unapproved level 3 change. The message names which |
| You edited a record by hand | Run `beacon fmt`, then `beacon doctor`. If it is a level 3 change, `beacon diff` shows it pending a yes |

Local state (results, claims, counters and backups) lives in `.git/beacon/`. It can be deleted without consequences, except the backups.

### Uninstall

```sh
beacon install --uninstall
```

It removes only what Beacon installed and nobody edited: the managed blocks, the hooks, the allow rule, the pre-commit and the catalog pieces. A file you edited is kept and reported, and the permission rules stay (see [Permissions](#permissions)). Your `.beacon/` records stay too, because they are the project's memory; delete the folder yourself if you want them gone. Afterwards `beacon doctor` reports the catalog pieces as missing, because the `catalog:` section of the config is kept on purpose.
