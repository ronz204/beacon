---
paths:
  - "**/*.go"
---

# Go Error Conventions

This governs how Go code creates, wraps and handles failures. It decides the shape of an error, not which layer reports it to a person.

---

## Creating

- A message is lowercase with no trailing punctuation, because callers join messages with `: `.
- A failure the caller must tell apart is a sentinel (`errors.New` at package level) or a typed error. A failure it only reports is a plain `fmt.Errorf`.
- A message is fixed text. Variable data travels in the wrapped value or in a field of a typed error, never in a string built from user input.

## Wrapping

- An error that crosses a layer is wrapped with `%w` and one clause of context, such as `read config: %w`. `%v` drops the cause.
- Callers use `errors.Is` and `errors.As`, never message comparison or `==` on a wrapped value.
- Wrap once per layer: a message that repeats what its cause already says is noise.

## Handling

- An error is handled or returned, never both. Logging and then returning it reports it twice.
- An error is never discarded with `_` unless the call cannot fail and the name says why. The `Close` of a file being written is checked.
- `panic` is for a broken invariant at startup, never for input, I/O or a caller's mistake.
- Independent failures are combined with `errors.Join`.
