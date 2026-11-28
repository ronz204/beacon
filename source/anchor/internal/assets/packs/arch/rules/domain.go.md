---
paths:
  - "**/internal/domain/**"
  - "**/kernel/**"
---

# Domain Layer Conventions (Go)

This governs the domain layer: how bounded contexts are laid out and what they may import, the files inside a context, how each building block is written in Go, and how contexts work together without knowing each other. The layout of `action` and `driver` is out of scope.

---

## Bounded contexts

- A context is one Go package at `internal/domain/<context>/`, because a Go folder is a package and a concept split across folders would need hand-written re-exports.
- Its name is one lowercase word, six letters when a natural word exists. No underscores, hyphens or glued words, and no name repeated from the standard library.
- A context imports only the shared `kernel` and the pure standard library, never another context, `action`, `driver`, runtime config or a third-party library.
- Pure means `context`, `errors`, `maps`, `regexp`, `slices`, `strings`, `time` and `unicode`. Forbidden: `os`, `io/fs`, `net`, `os/exec`, `log`, `math/rand`, `crypto/rand` and calling `time.Now`.
- Domain types carry no `yaml` or `json` tags, because a tag is a storage format.
- The `kernel` holds only what every context needs. Two contexts wanting the same thing is not enough: each keeps its own until a third needs it.
- The package is the public surface and capitalization is the visibility gate. There are no barrels. Exported names are unique across the context and carry their full noun (`OrderID`, no bare `ID`).

## Sub-slices

- A sub-slice is one aggregate root plus what exists only to serve it. It is a file prefix inside the context, never a folder. Split on two concepts, never on size.
- Files are `<subslice>_<kind>.go`, and only the kinds needed exist. A kind is never `test` or a Go OS or architecture name, because Go reads those suffixes as build constraints.
- Tests sit beside the code as `<subslice>_<kind>_test.go`, in the external package `<context>_test` unless they must reach an unexported rule.

| Kind | Holds |
|---|---|
| `entity` | The root entity and the state its restore function accepts |
| `parts` | Entities owned by the root |
| `vos` | Value objects, typed ids, closed literal sets |
| `policies` | Pure functions over several values: inputs in, verdict out |
| `events` | Domain events the root emits |
| `errors` | The sub-slice's error alias, codes and fixed messages |
| `repository` | The entity's data-source interface |
| `<role>` | One interface the domain needs from outside, one file each |

## Contracts

- A contract is a small interface in the sub-slice it serves, so every dependency points inward. No `I` prefix. It uses domain language, never a technology's.
- A method that may do I/O takes `context.Context` first and returns `error` last.
- Its implementation lives in `driver`, named for what it reaches. The in-memory one doubles as the test double.
- The implementation turns every technology failure into the sub-slice's domain error, keeping the cause with `Unwrap`.
- The domain has no query side. A shape built for one command or report is assembled in `action` from entities.
- Data entering from outside is decoded in `driver`, parsed with the domain's parsers and rebuilt through the restore function, so drifted data fails on read.

## Building blocks

| Piece | Go shape |
|---|---|
| Value object | `type Email struct{ value string }`, with `ParseEmail(string) (Email, error)` and `String()` |
| Identifier | A value object per id kind. Ids come from an injected generator |
| Literal set | `type Status string`, typed constants, `Statuses()` and `ParseStatus` |
| Error | `type OrderError = kernel.Error[OrderCode]`, with closed `snake_case` codes |
| Entity | A struct with one unexported `state` field, a `Restore<Entity>` function, intention-named factories and `SameAs` |
| Event | A struct with `Type`, `EntityID`, `OccurredAt` and `Payload` of plain values |

- A value object wraps its value in an unexported field, because `type Name string` can be built by any conversion and would bypass the parser. A parser is its only constructor: it trims, validates and fails with the domain error. The zero value is invalid.
- A literal set is the one exception, because constants need a primitive type. Values from outside always pass through its parser.
- An error has a stable `snake_case` code and a fixed English message. Variable data travels in structured details and callers use `errors.As`.
- Factories take `(input <Name>Input, now time.Time)`. The domain never generates ids or reads the clock.
- Entity state is unexported and read through accessors named for the field (`Name()`, never `GetName()`), which return copies of slices and maps. Identity is `SameAs`, never `==`.
- Entities use value receivers. A change returns a new value through a private `with` that clones slices and maps.
- An event is named `<entity>.<past_tense_verb>`. An operation that raises events returns `(next, events, error)` and never dispatches.

## Collaboration between contexts

- A context refers to another's data by id only, as its own identifier type, and never imports its types.
- A change that must cause work elsewhere travels as an event of plain values: `action` dispatches it once the entity is stored.
- To read what another context owns, the consumer declares its own role interface, returning only what its rule decides on.
- A flow that needs several contexts is an `action` workflow, never logic inside one of them.
