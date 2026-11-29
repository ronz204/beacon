<!-- BEGIN BEACON (managed block: do not edit inside) -->
## Beacon: project memory with checked promises

Beacon keeps this project's goal, promises, decisions and open questions in `.beacon/` and checks the promises with code. Use the `beacon` CLI (add `--json` when you parse the output); never edit `.beacon/` by hand.

### Every task
1. **Start.** Run `beacon brief`: goal, blockers, red or drifting promises, open questions, work in progress. A `skill:` line names a skill that fits the situation: open it. If it shows `no_goal`, never invent one: offer the person three ways, a document of theirs that you read and turn into a goal draft, an interview (`/beacon-sphinx`), or later.
2. **Orient.** Before editing code run `beacon context <paths>` for the files you will touch, and respect what it returns. If the request pulls away from the goal, say so in one line.
3. **Don't guess.** If you cannot decide something without inventing it, ask the person (one question at a time) or record it as a question.
4. **Test first.** For behavior a promise covers, write the test that cites the promise id, see it fail for the right reason, then write the least code that passes. A test that passes before the code exists proves nothing.
5. **Check.** Run `beacon check <capability>` for each capability you touched.
6. **Hand over.** Never commit, push or open a PR: the person delivers. Ask about each manual promise whose code changed, one at a time, with `beacon attest`.

### Records
Send a record with `beacon record --file <path>` (in PowerShell never through a pipe). The payload is `{type, record}`; `type` is `goal`, `capability`, `decision`, `question`, `guide` or `work`:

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

- A new promise states one observable result with concrete inputs and outputs, omits its `id` and enters as `proposed`. To change a record, resend all of it with the ids it already has.
- A decision has `what`, `why` and `status: active`; a question has `text` and `status: open`. Record them as they happen. Small changes need no record. If the work is too big to resume from the request plus `git diff`, create a `work` with the request verbatim.

### Never
- Edit, weaken or delete an active promise, a runner or a visual baseline to make something pass.
- Pass `--approve` yourself or answer a yes for the person.
- Skip the pre-commit (`--no-verify`, another hooks path) or edit `.claude/settings.json`.
- Call a promise Holds unless a check passed in this session.

### When Beacon blocks
Exit code 2 means the change needs the person's yes. Stop, tell them exactly what is pending, and rerun the same command with `--approve` only after they say yes. Any other failure prints a `next:` line (`hint` in JSON): follow it.

### Closing report
States: Holds (a check passed), Attested (a person confirmed it), Unverified (nothing backs it), Violated (a check failed), drift (the code changed since the result). End with the promises touched and the real state of each, the changes to project state (`beacon diff`) and what is pending. Say which check you skipped.
<!-- END BEACON -->
