---
paths:
  - "**/*.py"
---

# Python Error Conventions

This governs how Python code creates, wraps and handles failures. It decides the shape of an error, not which layer reports it to a person.

---

## Creating

- A failure the caller must tell apart is an exception subclass with a stable `code`. A failure it only reports is a built-in such as `ValueError`.
- A message is fixed text. Variable data travels in an attribute of the exception, never in a string built from user input.
- `assert` is for invariants of the code, never for checking input, because `-O` removes it.

## Wrapping

- An exception that crosses a layer is raised with `raise Failure("read config") from error`, one clause of context, so the cause stays reachable.
- Callers branch on the exception type or its `code`, never on message text.
- Wrap once per layer: a message that repeats what its cause already says is noise.

## Handling

- An exception is handled or re-raised, never both. Logging and then re-raising reports it twice.
- `except:` and `except Exception: pass` never appear. A handler names the narrowest type it can recover from.
- A `try` block holds only the call that can fail.
- Independent failures are combined with `ExceptionGroup`.
