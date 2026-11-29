---
description: Have a reviewer with clean context attack a non-trivial decision, then record the outcome with the alternatives it dropped.
disable-model-invocation: true
---

# Medusa

Test a decision against someone who has not seen your reasoning. Agreeing with your own plan costs nothing; an outside attack does.

## When

- The person asks to challenge a design, a dependency or a plan before it is built.
- A decision is costly to undo and affects other capabilities.
- `beacon brief` shows a decision as stale, past its review date.

## Steps

1. State the decision in two sentences: what and why. Run `beacon find <words>` for earlier decisions on the same thing.
2. Start a subagent with a clean context. Give it only the decision, the records that apply (`beacon context <paths>`) and the files it touches. Do not give it your reasoning. Ask it for:
   - the strongest reasons the decision is wrong, ranked;
   - the cheapest alternative that would do the same job;
   - what would have to be true for the decision to hold.
3. Read the attack. For each point say whether it holds, with the evidence, and change the decision where it does.
4. Repeat from step 2 with the revised decision, up to three rounds. Stop earlier when a round finds nothing new.
5. Record the result with `beacon record` as a `decision`: `what`, `why`, `where`, and in `rejected` each alternative the attack raised and why it lost. If it replaces an active decision, set `supersedes`.
6. Tell the person what survived, what changed and what stays uncertain. For a decision that is still stale and still true, ask them to confirm it and update `reviewed`.

## Gate

- The decision is a record in `.beacon/` with its `rejected` list.
- No round used your own justification as the reviewer's input.
- Every objection is answered with evidence or kept as an open `question`.

## Alarms

- A fourth round: stop, the disagreement is the person's to settle.
- An attack you dismissed without evidence: answer it or record it as a `question`.
- A decision that replaces an active one: it needs the person's yes.
- A reviewer that agrees with everything: its input was too close to your reasoning, restart with less.

## Close

- Name the decision id, the rounds used and the objections that remain.
