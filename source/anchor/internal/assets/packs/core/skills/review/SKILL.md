---
description: Review a diff against the promises and non-goals it touches, and check review feedback before applying it.
---

# Review

Judge a change by what the project promised, not by taste.

## When

- You are asked to review a diff, a branch or a pull request.
- You receive review comments on your own change.
- Before handing work to the person.

## What to read first

- `beacon diff`: the changes to project state, by level. Level 3 changes need the person's yes.
- `beacon verify`: the related checks and the risk. The risk is high with a level 3 change, or with a touched zone that has red or drifting promises.
- `beacon context <paths>` on the changed files: the promises, decisions and non-goals that apply.

## Review order

1. **The contract.** A promise weakened, loosened, skipped or deleted. A runner or a base capture changed. A test edited to pass.
2. **The scope.** A feature that a non-goal rules out. Work no promise or request asked for. A change that pulls away from the goal.
3. **The proof.** New behavior with no test, a test that does not cite its promise, a test that mirrors the code, a check that was not run.
4. **The edges.** Input validation at the boundary, permissions, error handling that loses data, secrets in code or logs.
5. **The shape.** Duplication, a new abstraction nobody needs, a dependency added for a few lines, code that crosses a layer.

## Steps

1. Read the context above, then read the diff against it, in the order above.
2. Report each finding with the file and line, why it matters and the record it breaks, in this form: severity, place, problem, evidence.
3. Mark severity: **blocker** (breaks a promise or a non-goal, or loses data), **fix** (a bug or a missing test), **nit** (taste with nothing behind it; drop it if you cannot name the record or the bug).
4. When you receive feedback, work through it in this order: read all of it, restate each point in your own words, check it against the code and the records, then decide.
5. Apply what is right. Answer what is wrong with the evidence. Ask the person when you cannot tell. Apply one point at a time and run the checks after each.

## Gate

- `beacon verify` ran in this session and its result is quoted.
- Every finding names a file and line, or a record id.
- No feedback was applied before it was checked.

## Alarms

- Agreeing to a comment you have not checked: verify it first.
- "Great catch" or any praise where a finding should be: cut it.
- A finding of taste with no promise or bug behind it: mark it a nit or drop it.
- A review that found nothing in a large diff: say what you did not read.
- A reviewer asks for a change that weakens a promise: that needs the person's yes, not yours.

## Close

- End with the findings by severity, what you could not check, and the call: ready, ready with changes, or not ready.
