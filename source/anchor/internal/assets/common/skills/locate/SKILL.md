---
description: Find the root cause of a failing check or a bug before fixing it, and leave the regression as a promise.
---

# Locate

Understand why it fails before changing anything. A fix without a known cause moves the failure somewhere else.

## When

- A check is red, a test fails or the behavior is wrong.
- A fix you just made did not work.

## First, sort the red

| It looks like | Check |
|---|---|
| the code is wrong | the failure reproduces and the test matches the promise |
| the test is wrong | the test asserts something the promise does not say |
| the environment | a missing tool, a runner that cannot start, `not-run-here` |
| flaky | it passes and fails with no change: run it five times |
| the promise is wrong | the person's intent changed: stop, this is theirs to decide |

## Steps

1. Run `beacon check <capability>` and read which promise is red and why. Note the exact message.
2. Run `beacon context <paths>` on the failing files to read the promises and decisions that apply.
3. Reproduce with the smallest input that fails, and write down how to trigger it.
4. Read what changed: `git log -p -- <paths>` and `git diff`. If it used to pass, `git bisect` finds the commit.
5. Trace backwards from the symptom to the first place the data or the state goes wrong. Compare a case that works with one that fails and name the difference.
6. State one hypothesis, predict what you will see if it is true, and test the prediction with a print, a smaller test or a debugger.
7. Fix at that first wrong place, not where the symptom shows. Change one thing at a time and run the check after each change.
8. Add the regression as a promise with its test, citing the id, with `beacon record`.

## Gate

- You can state the cause in one sentence, and a test you ran proved it.
- `beacon check` moves from red to green from a run after the fix.
- The regression has a promise and a test that cites it.

## Alarms

- A fix before the cause is known: go back to step 3.
- Several changes at once: undo all but one, you cannot tell which worked.
- Three fixes failed: record a `question` with what you learned and ask the person to rethink the approach.
- The check is red because the promise or the test looks wrong: do not change either, ask the person.
- A fix that silences the symptom (a retry, a wider tolerance, a skipped test): that is not the cause.

## Close

- State the cause, the fix, the promise that now guards it, and what you did not verify.
