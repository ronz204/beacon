---
paths:
  - "**/*.py"
---

# Python Style Conventions

This governs the visual shape of Python source and tests: how far a line may run, how conditions and calls are laid out, and what test data may contain. `ruff` is assumed and owns whitespace and lint, so these rules cover what it leaves open.

---

## Vertical over horizontal

- A line is at most 80 columns, because code is read top to bottom and side-by-side diffs cut long lines. `line-length` is 80.
- A function body never sits on its signature line, even when it is one statement.
- A condition joins at most two operands. More becomes separate guards, a named predicate or `match`, because the name says what the condition means.
- A signature, call or literal that does not fit puts one item per line with a trailing comma.
- A dict or dataclass call with three or more fields puts one field per line.
- A nested call or comprehension that hurts reading is split with a named intermediate value. Comprehensions are never nested.
- A blank line separates guards from the path that follows them.

## Comments

- Source and tests carry no comments. Names and small functions explain the code.
- The exceptions are a directive a tool reads, such as `# noqa` or `# type: ignore`, and one docstring at the top of a public module.

## Tests

- Test data is clearly fictional (`jane`, `sample-agent`). It never holds the real name, handle, email or machine details of anyone working on the project.
- A `parametrize` table puts one case per line.
