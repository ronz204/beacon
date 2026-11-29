---
description: Build a promise test-first, then run the checks and report each promise's real state before saying the work is done.
---

# Themis

Make a promise true with a test that fails first, and claim nothing without fresh evidence from this session.

## When

- A behavior is about to be built or a bug fixed, and a promise has no test behind it.
- You are about to say the work is done, fixed or ready, or the person asks if it is finished.
- Manual promises are pending after code changed.

## The four states

| State | What backs it | When it falls |
|---|---|---|
| Holds | a runner passed | the check fails |
| Attested | a person verified it at a commit | the code under its `paths` changes (drift) |
| Unverified | nothing, or a check not yet run on this machine (`not-run-here`) | it is the default |
| Violated | a check failed | the code is fixed |

An agent's own evidence (a screenshot, a navigation, its own test log) is `observed`: it helps the person look, and it never counts as Holds.

## Build

1. Run `beacon context <paths>` for the files you will touch and read the promises that apply.
2. If the behavior has no promise, propose one with `beacon record`: an observable result with a concrete input and output.
3. Write the test first. It cites the promise id in its name or first line, and it checks the result, not the steps.
4. Run it and see it fail for the right reason. A test that passes before the code exists proves nothing.
5. Write the least code that makes it pass, then run the whole suite.

## Prove

6. Run `beacon verify` for the related checks and the risk of the change, then `beacon check <capability>` for each capability you touched.
7. Report each promise as it is. Say Holds only when a check passed in this session.
8. Run `beacon attest` to list the manual promises whose code changed. Ask the person about one at a time and say what to look at. Record the answer with `beacon attest <id> --evidence <path or link>` only after they say yes.
9. Run `beacon diff` and report what changed in the project state, by level.
10. Never commit, push or open a pull request: the person delivers.

## UI promises

| Promise | Check it with |
|---|---|
| a button opens something, a form shows an error | an end-to-end runner: Holds |
| roles and accessible names | assertions on the accessibility tree: Holds |
| "did not change visually" | a visual runner against a base capture: Holds, meaning equal to the approved base |
| "looks right" | `{manual: steps}` and the person's yes: Attested |

Updating a base capture needs the person's yes.

## Gate

- The test cited the promise id and failed before it passed.
- `beacon check` and `beacon verify` ran after the last change.
- No manual promise was attested without the person's answer.

## Alarms

- The test passed on the first run: it checks nothing yet, fix the test.
- A promise, runner or baseline would have to change for the test to pass: stop and ask the person.
- "Should work", "probably", "looks right": run the command instead.
- A red check you did not cause: report it, do not hide it and do not edit the promise.
- A check you skipped: say so in the closing lines.

## Close

- End with the promises touched and the real state of each, the changes to project state, and what is pending.
