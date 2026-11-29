# Plan: a simpler bootstrap

Branch: `feat/simplify-bootstrap-flow`. Status: decisions approved; phases 1 and 2 built (phases 3 and 4 pending).

## Why

A first run today takes about ten steps and three hand-written files:

`init` → `init --json` → save `runners.json` → `record --approve` → `install --approve` → `doctor` → write `goal.yaml` → `record` → `record` again with ids and `status: active` → `check` → `brief`

What went wrong in a real first run (the sandbox repo):

- `init` printed a runner proposal that only exists in that one run. If the person did not save it, `init` answers `project_exists` and the proposal cannot be got back (`source/spider/init.go:53`). The sandbox ended with a `config.yaml` that has only `schema: 1`, and `doctor` still said "no problems".
- The person must copy JSON from one command's output into a file for the next command (`MANUAL.md:34`).
- `init --preview` shows the scan and the question texts, but not what matters: the config, the runner, or what `install` will write (`source/router/internal/handle/init.go:72`).
- Errors print `details: null` in text mode and a `hint:` that does not always say what to type (`source/router/internal/output/output.go:116`).
- `brief` without a base branch adds a hint about pending yeses that has nothing to do with a new project (`source/router/internal/handle/summary.go:13`).

## Principles

1. **`init` shows a plan and does it. It asks no questions about the product.** The goal, the nongoals and the promises are the agent's job, not the binary's.
2. **Nothing the person types has to survive between steps.** Every step is derived from the disk, so an interrupted run is finished by running the same command again.
3. **One yes, one place.** A person in a terminal gives the single level 3 yes by confirming the plan. An agent has no terminal and still needs the person's yes passed with `--approve`.
4. **Every command earns its place and says what comes next.**

## The new flow

```text
beacon init          # plan, one confirm, writes everything
<agent session>      # the agent shapes the goal with the person (sphinx)
beacon status        # where am I and what is next
```

### 1. `beacon init`

Scans, prints the plan, asks one question, writes.

```text
Beacon will set up this repository

  stack      bun
  runner     test-bun: bun test --cwd {pkg} {target}      (runs in CI: needs your yes)
  create     .beacon/config.yaml, 1 goal question, 2 capabilities (proposed)
  install    AGENTS.md and CLAUDE.md block, .claude/settings.json (3 hooks, permissions),
             .git/hooks/pre-commit, 7 rules and skills

Continue? [y/N]
```

- The plan is the same text as `--preview`, so preview and confirm never disagree. `--preview` prints it and exits 0 without asking.
- Robust by design:
  - It prompts only when stdin and stdout are both terminals. Otherwise it prints the plan and exits with code 2 and the hint `beacon init --approve`. A script or an agent never hangs on a prompt.
  - Default is No. EOF or Ctrl-C writes nothing.
  - It stages the writes and removes `.beacon/` on failure (it already does this in `create`).
- Resumable: on a repository that already has `.beacon/`, `init` does not fail. It computes what is missing (runner, install, goal question) and offers only that. `project_exists` stays only when nothing is missing, and then the hint is `beacon status`.
- It never asks for the goal.
- `--skip` flags of `install` carry over (`--skip hooks`, `--skip permissions`).

### 2. The goal belongs to the agent

`init` leaves the open goal question that it already creates. `brief` already surfaces it as `no_goal`, and the `sphinx` skill already interviews the person one question at a time. What is missing is more than one way in:

| How the person prefers it | What the agent does |
|---|---|
| "Here is my idea in `idea.md`" | Reads the file, drafts `statement`, `success` and `nongoals`, shows the draft, records after the yes |
| "Interview me" | Runs `sphinx` as it works today |
| "Later" | Nothing; the question stays open and `status` keeps showing it |

Changes:

- Extend `sphinx` with an entry step: if the person points to a document, read it first and only ask about the gaps. The skill stays under the 90-line cap that a test checks.
- One line in the method guide (`method.md`): when `brief` shows `no_goal`, offer these three ways and do not invent a goal. The guide has a size cap, so the line has to replace words, not add many.
- The binary never parses the markdown. It receives the final record through `record`, as today, so a goal still needs the person's yes.

### 3. Output contract for every command

Text mode, in this order, and nothing else:

```text
<what happened, one line>
<what changed or what is wrong, a few lines>
next: <the exact command, or nothing>
```

- Remove `details: null` and print `details` only when there is something to show.
- Errors say what failed, why, and the command that fixes it. A hint only names a command if running it resolves the block (`weaver.md`, Mensajes P7).
- The `--json` envelope does not change.

### 4. Fewer commands to know

- `beacon status` already exists. Make it the answer to "what is next" for a person: setup gaps first (no runner for a detected stack, not installed, no goal), then the usual signals. `doctor` keeps validating the state and gains the missing-runner finding as a warning.
- Drop the base-branch hint from `brief` when the repository has no `.beacon` records that need it.
- `beacon goal "<text>"` and `beacon promise` as flag shortcuts for simple records: **not** in this plan; revisit after the first two phases.

## Phases

Each phase is one commit group, checked before the next.

| Phase | Scope | Tests |
|---|---|---|
| 1 | `init` plan, one confirm, runner and install in one go, resumable on an existing `.beacon/`, preview equals the plan | Unit for the plan and for "what is missing"; integration: no terminal exits 2 with the hint, rerun after an interrupt completes, `--approve` writes everything |
| 2 | Output contract: `next:` line, no `details: null`, hint cleanup, `brief` base-branch hint | Regression per touched command; the output tests in `source/router/internal/output` |
| 3 | `sphinx` entry from a document, one line in `method.md`, `status` shows setup gaps, `doctor` warns on a missing runner | Skill size and name tests; `status` and `doctor` tests |
| 4 | Knowledge base and docs: `weaver.md`, `method.md` (bootstrap section), `anchor.md`, `MANUAL.md`, `README.md` | none; the docs follow the code |

The knowledge base is the source of truth, so Phase 1 starts by editing `weaver.md` and the bootstrap section of `method.md`, and the code follows that text.

## Decisions I need from you

1. **Does `init` also install into the agent?** Recommended: yes, in the same confirm, listed in the plan, with `--skip` to opt out. The alternative keeps `install` as a second command, which is the step we are trying to remove.
2. **Terminal as the human yes.** Recommended: confirm in a terminal counts as the person's yes, which matches how `install` and `record` already decide the actor (`weaver.md`, Actor). Open point: an agent that runs `beacon init --approve` by itself. The permission policy in `claude/settings.json` should list `init --approve` as something the agent must ask for.
3. **Which agents.** Only Claude Code is supported today, so the plan names it and does not add a picker.

## Risks

- The plan screen has to stay short or it becomes the "too much" we are removing. Cap: about ten lines, with counts and not file lists, and the full list under `--preview --verbose` if it turns out to be needed.
- Merging `init` and `install` touches the permission policy and hooks, which are level 3 material. Phase 1 needs a careful test of what an agent can and cannot approve.
- The `sphinx` entry from a document depends on the agent reading files well. It is guidance, not code, so it cannot be tested by the integration suite; the pilot benchmark could measure it (never run it without your say-so, it spends tokens).

## Out of scope

- Other agents than Claude Code.
- A goal parser in the binary.
- Flag shortcuts for goals and promises (see item 4).
- A persistent proposal cache. The scan is cheap and always derived from the disk.
