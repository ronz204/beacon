---
description: Write Beacon records and summaries clearly, from promises and goals to decisions, questions, guides, handoffs and PR text.
---

# Hermes

Write for a reader who was not in the session and cannot ask you what you meant.

## When

- You write or reword a goal, capability, promise, decision, question, guide, work or task.
- You write a summary, a handoff, documentation or a pull request description.
- A record reads vague, or a check cannot tell if it passed.

## Rules for every text

- One fact lives in one record. Others refer to it by id; they never copy it.
- State a result, not an intention: say what happens, to whom, with which numbers.
- Use plain words and define a term once. Cut "etc.", "properly", "fast", "secure", "robust", "user-friendly": replace each with a number or an observable state.
- Every number has its unit. Every name is the one the code uses.
- Write in the language the project's records already use.

## Recipes

| Record | Write it like this |
|---|---|
| goal | `statement`: the outcome for a user, in one sentence. `success`: a number or an observable state. `nongoals`: what this will not do. |
| capability | `name`: a noun phrase. `intent`: one sentence on what it is for. `paths`: coarse globs, no negation or brackets. `nongoals` for what a reader might assume it does. |
| promise | One observable result with concrete inputs and outputs. See below. |
| decision | `what` in one sentence. `why` names the force: a limit, a cost, a risk. `where` the globs it applies to. `rejected`: each alternative with the reason it lost. |
| question | One thing, answerable by one person, with what it `blocks`. Never two questions. |
| guide | `title`, `kind`, `applies` globs. One topic, short, no copied facts. The story of a feature lives in a guide linked with `refers`, and the capability keeps one line of intent. |
| work | `request` is the person's words, verbatim. `log` lines start with a date. |
| task | `title` is a result you can check, not an activity ("refactor", "clean up"). |

## Writing a promise

- Bad: "Login is secure." Good: "After 5 failed sign-ins the account locks for 15 minutes."
- Bad: "Totals are right." Good: "A basket of 20000 cents is charged 18000 cents."
- One thing per promise. If the text needs "and", split it.
- Edge cases, permissions and errors are promises of their own when they matter.
- Optional form: WHEN a condition THE SYSTEM SHALL a behavior.
- What the capability does not do goes in `nongoals`, never as a negative promise.
- Automatic `check`: `{runner, ...}` with parameters. The test cites the promise id.
- Manual `check`: `{manual: steps}` that say what to open, what to do and what to see.

## Writing a summary or a pull request

1. Say what changed in one sentence, then why, then how.
2. Give one example: a real input and its result.
3. Tie each claim to a record id or to `file:line`, and drop the claims you cannot tie.
4. Name what is still open and which promises are not holding yet.
5. Cut the history of attempts and anything that restates the diff.

## Steps

1. Read what exists: `beacon get <id>` and `beacon find <words>`, so the text agrees with the records.
2. Draft the text with the recipe for its type.
3. Check it against the gate below.
4. Save it with `beacon record` and run `beacon fmt`.

## Gate

- A reader can tell, with no other context, whether the promise holds.
- Every id you cite resolves with `beacon get <id>` and every `file:line` exists.
- No sentence would stay true if the change were different.

## Alarms

- A promise you cannot imagine failing: it states an intention, rewrite it.
- A promise that needs a human to judge "good": make it manual and say what to look at.
- The same fact in two records: keep one and refer to it.
- A word the reader may not know: define it once or use a plainer one.
- "Done" or "works" with no check you ran: run it or write "unverified".

## Close

- List the records written or changed, and what the reader should do next.
