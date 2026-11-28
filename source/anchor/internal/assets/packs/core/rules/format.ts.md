---
paths:
  - "**/*.ts"
  - "**/*.tsx"
  - "**/*.js"
---

# TypeScript Style Conventions

This governs the visual shape of TypeScript and JavaScript source and tests: how far a line may run, how conditions and calls are laid out, and what test data may contain. `prettier` and `eslint` are assumed and own whitespace and lint, so these rules cover what they leave open.

---

## Vertical over horizontal

- A line is at most 80 columns, counting a tab as 4, because code is read top to bottom and side-by-side diffs cut long lines. `printWidth` is 80.
- A function body never sits on its signature line. The only exception is a callback that is a single expression.
- A condition joins at most two operands. More becomes separate guards, a `switch` or a named predicate, because the name says what the condition means.
- A signature, call, array or object literal that does not fit puts one item per line with a trailing comma.
- An object literal with three or more properties puts one property per line.
- A nested call that hurts reading is split with a named intermediate value. Ternaries are never nested.
- A blank line separates early returns from the path that follows them.

## Comments

- Source and tests carry no comments. Names and small functions explain the code.
- The only exception is a directive a tool reads, such as `// @ts-expect-error` or `// eslint-disable-next-line`.

## Tests

- Test data is clearly fictional (`jane`, `sample-agent`). It never holds the real name, handle, email or machine details of anyone working on the project.
- A table of inputs (`test.each`) puts one case per line.
