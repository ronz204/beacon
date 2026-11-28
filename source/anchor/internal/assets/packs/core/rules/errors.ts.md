---
paths:
  - "**/*.ts"
  - "**/*.tsx"
  - "**/*.js"
---

# TypeScript Error Conventions

This governs how TypeScript code creates, wraps and handles failures. It decides the shape of an error, not which layer reports it to a person.

---

## Creating

- Only `Error` and its subclasses are thrown, never a string or a plain object, because only an `Error` carries a stack.
- A failure the caller must tell apart is a subclass with a stable `code`. A failure it only reports is a plain `Error`.
- A message is fixed text. Variable data travels in a field of the error, never in a string built from user input.

## Wrapping

- An error that crosses a layer is wrapped with `new Error("read config", { cause })`, one clause of context, so the original stays reachable.
- Callers branch on `instanceof` or `code`, never on message text.
- Wrap once per layer: a message that repeats what its cause already says is noise.

## Handling

- An error is handled or rethrown, never both. Logging and then rethrowing reports it twice.
- A `catch` is never empty. Its variable is `unknown` and is narrowed before use.
- A promise is awaited or has its rejection handled. A floating promise hides failures.
- Independent failures are combined with `AggregateError`.
