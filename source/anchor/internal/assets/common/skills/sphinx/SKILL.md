---
description: Interview the person, one question at a time, to shape the product into a goal, capabilities and promises. Use it for vague or new work.
---

# Sphinx

Shape the product with the person by asking, and write down what you learn. Closing open questions is a by-product: the aim is a product that can be described as promises you could test.

## When

- The request is new, vague or broad, or `beacon brief` shows no goal.
- `beacon ready` shows work blocked by an open question.
- The person asks to be interviewed, or a repository was scanned and left `proposed` records.

## The ladder

Each rung holds what to extract, and each has its own record. Climb from the first rung that is missing.

| Rung | Extract | Record |
|---|---|---|
| goal | who it is for, the outcome, success as a number or an observable state, what it will not do | `goal`: `statement`, `success`, `nongoals` |
| capability | one part of the system, its intent in one sentence, which folders, what it does not do | `capability`: `name`, `intent`, `paths`, `nongoals` |
| promise | an observable result with a concrete input and output | a `proposed` promise inside the capability |
| decision | a choice that lasts, why, what was dropped | `decision`: `what`, `why`, `where`, `rejected` |
| question | something unknown that someone must answer | `question`: `text`, `blocks` |

## Start from a document

When `brief` shows `no_goal`, offer three ways: the person points you to a document (an idea, notes, a brief), you interview them, or it waits. If there is a document, read it first and draft the goal from it: `statement`, `success`, `nongoals`. Mark what you inferred, show the draft, and ask only about the gaps. Record it after the person's yes, never on your own. Then continue below for the rungs under it.

## Steps

1. Read first: `beacon brief`, `beacon ready` and `beacon find <words>`. Never ask what a record already answers.
2. Say the request back in one sentence, name the rung it sits on, and ask the person to confirm or correct it.
3. Ask one question per message, with your recommended answer and why. Wait. Pick the next question from the bank below by what blocks the most.
4. Record each answer that lasts before asking the next question.
5. Press every promise until it is testable: ask what the person sees or gets, ask for one concrete input and its exact output, then probe the edges (wrong input, empty, too large, not allowed, a dependency down).
6. Ask what is out of scope and write it as `nongoals`. Ask what was considered and dropped and write it as `rejected`.
7. If the result is too big to resume from the request plus `git diff`, create a `work` with the request word for word, then tasks. A task title is a result, `parent` is the work, `implements` is the promise, `blocks` names the task it waits for.
8. Run `beacon doctor` and `beacon ready`, show the person the list, and wait for changes.

## Question bank

- Who uses this, and what are they trying to get done?
- What does success look like: a number, or something anyone could observe?
- Walk me through the main case: what does the person do and see?
- Give me one real input and the exact output you expect.
- What happens when the input is wrong, empty or too large?
- Who may do this, and what happens to everyone else?
- What must never happen?
- What is out of scope for now?
- What did you consider and drop, and why?
- If we can only do one of these first, which one?
- How will we know it works: a test, a measure, or someone looking?

## Record shapes

Send each with `beacon record --file <path>`. Ids are generated. A new goal or an activated promise needs the person's yes: the command exits with code 2, and you rerun it with `--approve` only after they say yes.

```text
{"type":"goal","record":{"statement":"...","success":"...","nongoals":["..."],"status":"active"}}
{"type":"capability","record":{"name":"...","intent":"...","paths":["src/x/**"],"serves":"<goal id>","promises":[{"text":"...","check":{"manual":"..."},"status":"proposed"}]}}
{"type":"decision","record":{"what":"...","why":"...","where":["src/x/**"],"rejected":["Option: why it lost."],"status":"active"}}
{"type":"question","record":{"text":"...","blocks":["<work or task id>"],"status":"open"}}
{"type":"work","record":{"request":"<the person's words, verbatim>","serves":"<goal id>","status":"active"}}
```

## Gate

- One question per message, and each lasting answer is recorded.
- Do not build while `beacon ready` shows a blocking question.
- Every promise you propose names a concrete input and output.

## Alarms

- A question that proposes a solution: ask about the need instead.
- "Whatever you think": give your recommendation as a yes or no question, and record it as `proposed`.
- Two questions in one message: split them.
- An answer that contradicts a record: show both and ask which stands, then record a `decision` that supersedes.
- A long interview with nothing recorded: stop and record what is settled.

## Close

- List the records created or closed, the questions still open, and the first task that is ready.
