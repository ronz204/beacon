---
description: Adjust the Beacon packs to this project by proposing a change to the packs section of config.yaml, which the person approves.
disable-model-invocation: true
---

# Tailor

Fit the installed rules to the project without writing rules by hand. A rule file is rendered from the `packs:` section, so the section is the only thing to change.

## When

- The person asks to adapt the packs, the language or the commit length.
- A rule loads on the wrong files, or a stack has no rules scoped to it.
- `beacon doctor` reports a piece that is missing, outdated or retired.

## The packs section

```yaml
packs:
  enabled: [core, git]    # core is the default; git adds commit and branch rules; arch adds domain
  skip: [refute]          # pieces left out
  stacks: [go]            # go, bun, node or python; each brings its own paths and language rules
  language:
    code: en              # identifiers and errors
    ui: es                # optional: the text a user reads on screen
  commit:
    min: 40               # optional, with max
    max: 50
```

## Steps

1. Run `beacon doctor` and read `.beacon/config.yaml`, the `packs:` section above all.
2. Read the project to find what differs from the defaults: the language of identifiers and errors, the language of the interface, the stacks in use, the commit subject length.
3. Say each change you propose in one line, with its reason, and ask the person which to keep.
4. Write the whole config, with the chosen changes, to a file and send it with `beacon record --file <path>`. The record is `{"type":"config","record":{...}}` and replaces the current one, so copy every key you do not change.
5. The command exits with code 2 and names what needs a yes. Show it to the person and wait.
6. After they say yes, send the same file again with `--approve`, then run `beacon install` so the rules are rendered again.
7. Run `beacon doctor`.

## Gate

- The change went through `beacon record`, and the person gave the yes.
- `beacon doctor` reports no problems.

## Alarms

- Editing a rule file under `.claude/rules/`: never, the next install replaces it. Change `packs:` instead.
- Dropping a key from the config because it was not copied: compare with the file before sending.
- A binding the project does not need: leave the default.
- A pack or piece name that does not exist: `beacon install` fails with `pack_unknown` or `piece_unknown`.

## Close

- List what changed in `packs:` and which rules were rendered again.
