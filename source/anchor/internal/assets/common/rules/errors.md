---
---

# Error Conventions

This governs how code creates, wraps and handles failures, in any language. It decides the shape of an error, not which layer reports it to a person.

---

## Creating

- A failure the caller must tell apart has its own type or a stable code. A failure it only reports is a plain error of the language.
- A message is fixed text. Variable data travels in a field or in the wrapped cause, never in a string built from user input.
- Only the error type of the language is thrown or returned, never a bare string, because only an error carries its origin.

## Wrapping

- An error that crosses a layer is wrapped with one clause of context, and the original stays reachable as its cause.
- Callers branch on the type or the code, never on message text.
- Wrap once per layer: a message that repeats what its cause already says is noise.

## Handling

- An error is handled or passed up, never both. Logging and then passing it reports it twice.
- An error is never swallowed. An empty handler is a defect unless a name says why the failure cannot matter.
- An unrecoverable stop is for a broken invariant at startup, never for input, I/O or a caller's mistake.
- Independent failures are combined into one, not reported one by one.
