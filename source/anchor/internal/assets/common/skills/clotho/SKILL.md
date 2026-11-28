---
description: Adjust the Beacon catalog to this project by proposing a change to the catalog section of config.yaml, which the person approves.
disable-model-invocation: true
---

# Clotho

Fit the installed rules to the project without writing rules by hand. Every rule file is rendered from the `catalog:` section, so that section is the only thing to change.

## When

- The person asks to adapt the rules, the language or where the rules apply.
- A rule loads on the wrong files, or loads always and costs context.
- `beacon doctor` reports a piece that is missing, outdated or retired.

## The catalog section

```yaml
catalog:
  skip: [medusa]            # pieces left out, by name
  language:
    code: en                # identifiers and errors
    ui: es                  # optional: the text a user reads on screen
  paths:                    # optional: where the rules apply
    code: ["src/**"]        # frugal, locale, secure
    tests: ["tests/**"]     # pledge
    manifests: [package.json]  # vendor
```

- Without `paths`, those rules load in every session. With them, a rule loads only after the agent touches a matching file.
- Globs start at the repository root, use `/`, and take `*`, `**`, `?` and `{a,b}`. No `!` and no `[...]`.
- Which language, stack or tools the project uses is the person's to say: the catalog does not detect it.

## Steps

1. Run `beacon doctor` and read `.beacon/config.yaml`, the `catalog:` section above all.
2. Read the project to find what differs from the defaults: the language of identifiers and errors, the language of the interface, and the folders that hold the code, the tests and the manifests.
3. Say each change you propose in one line, with its reason, and ask the person which to keep.
4. Write the whole config, with the chosen changes, to a file and send it with `beacon record --file <path>`. The record is `{"type":"config","record":{...}}` and replaces the current one, so copy every key you do not change.
5. The command exits with code 2 and names what needs a yes. Show it to the person and wait.
6. After they say yes, send the same file again with `--approve`, then run `beacon install` so the rules are rendered again.
7. Run `beacon doctor`.

## Gate

- The change went through `beacon record`, and the person gave the yes.
- `beacon doctor` reports no problems.

## Alarms

- Editing a rule file under `.claude/rules/`: never, the next install replaces it. Change `catalog:` instead.
- Dropping a key from the config because it was not copied: compare with the file before sending.
- A `paths` list the project does not need: leave it out and let the rule load always.
- A piece name that does not exist: `beacon install` fails with `piece_unknown`.

## Close

- List what changed in `catalog:` and which rules were rendered again.
