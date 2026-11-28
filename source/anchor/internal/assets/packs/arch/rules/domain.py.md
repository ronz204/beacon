---
paths:
  - "**/domain/**/*.py"
  - "**/kernel/**/*.py"
---

# Domain Layer Conventions (Python)

This governs the domain layer: how bounded contexts are laid out and what they may import, the files inside a context, how each building block is written in Python, and how contexts work together without knowing each other. The layout of `action` and `driver` is out of scope.

---

## Bounded contexts

- A context is one package, `domain/<context>/`, and its `__init__.py` is the only public surface. Nothing outside imports a deeper module.
- Its name is one lowercase word, six letters when a natural word exists. No underscores or glued words.
- A context imports only the shared `kernel` and the pure standard library, never another context, `action`, `driver`, runtime config or a third-party library.
- Pure means `dataclasses`, `enum`, `typing`, `collections`, `re`, `datetime` types, `functools` and `itertools`. Forbidden: `os`, `pathlib`, `socket`, `subprocess`, `logging`, `random`, `uuid`, and calling `datetime.now()` or `time.time()`.
- Domain types carry no ORM, `pydantic` or serialization decorators, because a schema is a storage format.
- The `kernel` holds only what every context needs. Two contexts wanting the same thing is not enough: each keeps its own until a third needs it.
- Public names are unique across the context and carry their full noun (`OrderId`, no bare `Id`). Private ones start with `_`.

## Sub-slices

- A sub-slice is one aggregate root plus what exists only to serve it. It is a file prefix inside the context, never a folder. Split on two concepts, never on size.
- Files are `<subslice>_<kind>.py` with the kinds `entity`, `parts`, `vos`, `policies`, `events`, `errors`, `repository`, and `<role>` for one interface the domain needs from outside. Only the kinds needed exist.
- Tests sit beside the code as `test_<subslice>_<kind>.py` and import from the package's `__init__.py`.

## Contracts

- A contract is a small `Protocol` in the sub-slice it serves, so every dependency points inward. No `I` prefix. It uses domain language, never a technology's.
- A method that may do I/O is `async` or takes what it needs as arguments, and never reaches a global.
- Its implementation lives in `driver`, named for what it reaches. The in-memory one doubles as the test double.
- The implementation turns every technology failure into the sub-slice's domain error with `raise ... from`.
- The domain has no query side. A shape built for one command or report is assembled in `action` from entities.
- Data entering from outside is decoded in `driver`, parsed with the domain's parsers and rebuilt through `restore`, so drifted data fails on read.

## Building blocks

| Piece | Python shape |
|---|---|
| Value object | `@dataclass(frozen=True, slots=True)` with a `_value` field, `parse(raw)` as its only constructor and `__str__` |
| Identifier | A value object per id kind. Ids come from an injected generator |
| Literal set | `class Status(StrEnum)` and `parse_status` |
| Error | `class OrderError(Exception)` with a closed `snake_case` `code` and a fixed message |
| Entity | A class with a frozen `_state`, `restore(state)`, intention-named classmethods and `same_as` |
| Event | A frozen dataclass with `type`, `entity_id`, `occurred_at` and `payload` |

- A value object is never built by calling the class directly outside its parser, because that would bypass validation. `parse` trims, validates and raises the domain error. Values from outside always pass through it.
- An error has a stable `snake_case` code and a fixed English message. Variable data travels in an attribute and callers branch on `code`.
- Factories take `(input, now)`. The domain never generates ids or reads the clock.
- Entity state is private and read through properties named for the field (`name`, never `get_name`), which return copies of lists and dicts. Identity is `same_as`, never `==`.
- A change returns a new entity through a private `_with` built on `dataclasses.replace`. Nothing mutates in place.
- An event is named `<entity>.<past_tense_verb>`. An operation that raises events returns `(next, events)` and never dispatches.

## Collaboration between contexts

- A context refers to another's data by id only, as its own identifier type, and never imports its types.
- A change that must cause work elsewhere travels as an event of plain values: `action` dispatches it once the entity is stored.
- To read what another context owns, the consumer declares its own `Protocol`, returning only what its rule decides on.
- A flow that needs several contexts is an `action` workflow, never logic inside one of them.
