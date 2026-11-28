---
paths:
  - "**/domain/**/*.ts"
  - "**/kernel/**/*.ts"
---

# Domain Layer Conventions (TypeScript)

This governs the domain layer: how bounded contexts are laid out and what they may import, the files inside a context, how each building block is written in TypeScript, and how contexts work together without knowing each other. The layout of `action` and `driver` is out of scope.

---

## Bounded contexts

- A context is one folder, `domain/<context>/`, and its `index.ts` is the only public surface. Nothing outside imports a deeper path.
- Its name is one lowercase word, six letters when a natural word exists. No hyphens or glued words.
- A context imports only the shared `kernel` and the pure language, never another context, `action`, `driver`, runtime config or a third-party library.
- Forbidden inside a context: `node:*` and `bun:*` modules, `fetch`, `process`, `console`, `Date.now()`, `new Date()` without an argument, `Math.random` and `crypto`.
- Domain types carry no decorators or serialization schemas, because a schema is a storage format.
- The `kernel` holds only what every context needs. Two contexts wanting the same thing is not enough: each keeps its own until a third needs it.
- Exported names are unique across the context and carry their full noun (`OrderId`, no bare `Id`).

## Sub-slices

- A sub-slice is one aggregate root plus what exists only to serve it. It is a file prefix inside the context, never a folder. Split on two concepts, never on size.
- Files are `<subslice>.<kind>.ts` with the kinds `entity`, `parts`, `vos`, `policies`, `events`, `errors`, `repository`, and `<role>` for one interface the domain needs from outside. Only the kinds needed exist.
- Tests sit beside the code as `<subslice>.<kind>.test.ts` and import from the context's `index.ts`.

## Contracts

- A contract is a small `interface` in the sub-slice it serves, so every dependency points inward. No `I` prefix. It uses domain language, never a technology's.
- A method that may do I/O returns a `Promise` and takes everything it needs as arguments.
- Its implementation lives in `driver`, named for what it reaches. The in-memory one doubles as the test double.
- The implementation turns every technology failure into the sub-slice's domain error, keeping the cause in `cause`.
- The domain has no query side. A shape built for one command or report is assembled in `action` from entities.
- Data entering from outside is decoded in `driver`, parsed with the domain's parsers and rebuilt through `restore`, so drifted data fails on read.

## Building blocks

| Piece | TypeScript shape |
|---|---|
| Value object | A class with a `#value` field, a private constructor, `static parse(raw)` and `equals`; frozen |
| Identifier | A value object per id kind. Ids come from an injected generator |
| Literal set | `const STATUSES = [...] as const`, a union type and `parseStatus` |
| Error | `class OrderError extends Error` with a closed `snake_case` `code` and a fixed message |
| Entity | A class with a `#state` field, `static restore(state)`, intention-named static factories and `sameAs` |
| Event | A `readonly` object with `type`, `entityId`, `occurredAt` and `payload` |

- A value object hides its value, because an exported `type Name = string` is built by any assignment and would bypass the parser. `parse` is its only constructor: it trims, validates and throws the domain error. Values from outside always pass through it.
- An error has a stable `snake_case` code and a fixed English message. Variable data travels in a field and callers branch on `code`.
- Factories take `(input, now: Date)`. The domain never generates ids or reads the clock.
- Entity state is private and read through getters named for the field (`name`, never `getName`), which return copies of arrays and maps. Identity is `sameAs`, never `===`.
- A change returns a new entity through a private `with` that copies arrays and maps. Nothing mutates in place.
- An event is named `<entity>.<past_tense_verb>`. An operation that raises events returns `{ next, events }` and never dispatches.

## Collaboration between contexts

- A context refers to another's data by id only, as its own identifier type, and never imports its types.
- A change that must cause work elsewhere travels as an event of plain values: `action` dispatches it once the entity is stored.
- To read what another context owns, the consumer declares its own role interface, returning only what its rule decides on.
- A flow that needs several contexts is an `action` workflow, never logic inside one of them.
