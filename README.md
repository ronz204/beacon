# Beacon

Beacon es un método de trabajo para agentes de código que comprueba con código lo que el proyecto promete. Es un solo binario en Go. La base de conocimiento vive en `.claude/delta/` y empieza en `portal.md`.

## Estructura

```text
beacon/
├─ .claude/
│  ├─ delta/                    # base de conocimiento
│  └─ rules/                    # convenciones del proyecto
├─ .github/workflows/           # CI
├─ cmd/beacon/main.go           # punto de entrada del binario
├─ testing/
│  ├─ integration/              # pruebas del binario real, un archivo por comando
│  ├─ benchmark/                # arnés del benchmark de fricción y sus datos
│  └─ utilities/                # ayudas compartidas y el ejecutor de prueba
├─ source/
│  ├─ kernel/                   # bases puras: errores, ids, actor
│  ├─ system/                   # escritura atómica y ejecución de git
│  ├─ router/                   # CLI
│  │  ├─ router.go
│  │  └─ internal/
│  │     ├─ handle/             # comandos
│  │     └─ output/             # sobre --json y códigos de salida
│  ├─ spider/                   # registros, grafo y señales
│  │  ├─ project.go             # Project y Locate; un archivo por operación
│  │  ├─ views.go
│  │  └─ internal/
│  │     ├─ domain/
│  │     │  ├─ ledger/          # goal, capability
│  │     │  ├─ memory/          # decision, question, guide
│  │     │  ├─ agenda/          # work, task, claim
│  │     │  └─ thread/          # grafo, relaciones y señales
│  │     ├─ action/             # load, validate, fmt, doctor, brief, context
│  │     └─ driver/
│  │        ├─ record/          # YAML en .beacon/
│  │        ├─ commit/          # consultas a git
│  │        ├─ random/          # generación de ids
│  │        ├─ match/           # globs
│  │        ├─ double/          # contratos en memoria para tests
│  │        └─ states/          # estado local en .git/beacon/
│  ├─ weaver/                   # checks, niveles de cambio y riesgo
│  │  ├─ weaver.go              # Weaver y New; un archivo por operación
│  │  ├─ views.go
│  │  └─ internal/
│  │     ├─ domain/
│  │     │  ├─ deltas/
│  │     │  └─ checks/
│  │     ├─ action/
│  │     └─ driver/
│  ├─ anchor/                   # instalación en cada agente
│  │  ├─ anchor.go              # Anchor y New; install.go y hook.go
│  │  ├─ views.go
│  │  └─ internal/
│  │     ├─ domain/blocks/      # bloques gestionados y entradas JSON
│  │     ├─ action/             # plan, apply, hook
│  │     ├─ agents/             # contrato Agent; claude, cursor, copilot, skillset
│  │     ├─ assets/             # guía del método y packs (rules y skills)
│  │     └─ driver/             # files (con copias) y double
│  └─ snares/                   # git hooks y CI
│     ├─ snares.go
│     └─ internal/
│        ├─ action/
│        └─ assets/
├─ go.mod
├─ AGENTS.md
└─ README.md
```

Las carpetas se crean cuando su fase las necesita (`.claude/delta/status.md`).

## Packs de rules y skills

`beacon install` deja en el repo, además de la guía y los hooks, rules y skills propias (`.claude/rules/beacon-*`, `.claude/skills/beacon-*`). `core` es el pack por defecto; `git` y `arch` se piden con `--pack`:

```text
beacon install --preview                 # qué haría, sin escribir
beacon install --pack core --pack git    # además, commit, rama y los permisos de git
beacon install --skip refute             # sin una pieza concreta
beacon install --uninstall               # quita solo lo que nadie editó
```

Las piezas se renderizan con el stack que detecta `init` (Go, TS o Python) y se guardan en `packs:` de `.beacon/config.yaml`, que necesita el sí de la persona. Cursor, Copilot, Codex y Gemini CLI reciben lo que admiten si su carpeta ya está en el repo. El diseño y sus límites están en `.claude/delta/packs.md`.

## Ejecutores de ejemplo para UI

`beacon init` propone solo los ejecutores de tests de cada stack. Los de UI no, porque no sabe si el proyecto tiene interfaz ni dónde guarda sus capturas. Con Bun como ejemplo, se escriben en `.beacon/config.yaml` y entran con el sí de la persona (`beacon record --approve`):

```yaml
runners:
  test-e2e:
    run: [bun, x, playwright, test, --grep, "{target}"]
  visual:
    run: [bun, x, playwright, test, --grep, "{target}"]
    baseline: [tests/**/*-snapshots/**]
```

`visual` compara contra la captura base guardada en git, y actualizar esa captura es un cambio de nivel 3 (`.claude/delta/deltas.md`).

## Reglas de la estructura

- **Dependencias en una sola dirección:** `router → snares → weaver → spider`, y `router → anchor`. Todas pueden usar `kernel` y `system`, salvo `domain`, que solo usa `kernel`.
- **Cada pieza se expone por su paquete raíz**: su archivo de entrada (`project.go`, `weaver.go`, `anchor.go`), con una operación por archivo, y, si hace falta, los tipos públicos planos que devuelve (`views.go`). Ningún tipo de su `internal/` cruza esa frontera. Lo demás va en su `internal/`, y el compilador impide importarlo desde fuera.
- **`source/` no es privado para Go:** al no llamarse `internal`, otro módulo podría importar `kernel`, `system`, `router` y las fachadas de cada pieza. No se promete que esas APIs sean estables; lo que de verdad es privado vive en el `internal/` de cada pieza.
- **Cada pieza tiene solo las capas que necesita:** `domain` (reglas), `action` (casos de uso) y `driver` (YAML, git y otros sistemas).
- **Una pieza nueva** se agrega como `source/<pieza>/` con su archivo de entrada y se conecta en `router`.
- **Nombres de carpeta:** una sola palabra en minúsculas, de seis letras cuando exista una natural.
- **Dominio:** cada contexto es un paquete Go y sus archivos son `<subslice>_<kind>.go` (`.claude/rules/code-domain-layer.md`).
- **Las pruebas unitarias** van junto al código como `*_test.go`. `testing/` guarda solo las que cruzan todo el binario y sus ayudas.
