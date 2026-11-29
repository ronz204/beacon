# Beacon

Beacon guarda lo que un proyecto promete y comprueba con código que se cumple. Está pensado para trabajar con agentes de código: el agente puede escribir el código, pero no puede cambiar en silencio lo que se acordó.

Es un solo binario en Go, sin servidor ni base de datos. Todo vive en el repositorio: los registros en `.beacon/` (YAML, versionados con git) y el estado local en `.git/beacon/`.

**Estado:** versión previa, sin releases publicadas todavía. Solo instala en Claude Code. La base de conocimiento del diseño está en `.claude/delta/` y empieza en `portal.md`.

## Qué resuelve

Un agente cumple "en espíritu" lo que le pides y nadie lo comprueba. Cuando un test molesta, lo cambia. Cuando una promesa estorba, la reescribe. Beacon separa tres cosas:

- **Qué se prometió:** metas, capabilities y promesas, cada una con un `check` que apunta a un ejecutor declarado (por ejemplo `go test`).
- **Qué se comprobó:** el resultado real de cada check, con su estado (`Holds`, `Attested`, `Unverified`, `Violated`) y la deriva cuando el código cambió después.
- **Quién puede cambiar qué:** debilitar una promesa, un ejecutor o la config pide el sí de una persona. El agente no lo concede por su cuenta.

## Instalación

Cuando exista la primera release, desde PowerShell en Windows:

```powershell
irm https://raw.githubusercontent.com/ronz204/beacon/main/scripts/install.ps1 | iex
```

En Linux y macOS:

```sh
curl -fsSL https://raw.githubusercontent.com/ronz204/beacon/main/scripts/install.sh | sh
```

Los dos scripts descargan el archivo de la plataforma desde las releases de GitHub, verifican su SHA-256 contra `checksums.txt` y dejan `beacon` en `%LOCALAPPDATA%\Programs\beacon` (Windows) o `~/.local/bin` (Unix). Se ajustan con `BEACON_VERSION` (una etiqueta concreta) y `BEACON_INSTALL_DIR`.

Con Go, sin esperar a una release:

```sh
go install github.com/ronz204/beacon/cmd/beacon@latest
```

Las releases traen binarios para Windows, Linux y macOS en amd64 y arm64. Para comprobar la instalación: `beacon --version`.

## Empezar

Dentro de un repositorio git:

```sh
beacon init                    # crea .beacon/ y una pregunta abierta por la meta
beacon install --preview       # muestra qué escribiría, sin tocar nada
beacon install                 # instala guía, hooks, rules y skills
beacon doctor                  # valida el estado del proyecto
beacon brief                   # el resumen corto que ve el agente al empezar
```

`init` detecta el stack y propone ejecutores de tests (por ejemplo `go test {pkg} -run {target}`). Entran a la config solo con el sí de la persona. `install` también necesita ese sí la primera vez, porque la sección `catalog:` es un cambio de nivel 3; se concede con `--approve`.

Una promesa se crea con `beacon record`, que lee un payload de un archivo (en PowerShell, siempre con `--file`; las tuberías no entran en la regla de permisos):

```yaml
type: capability
record:
  name: pricing
  intent: Compute the price of an order line
  paths: ["src/**"]
  promises:
    - text: WHEN qty is 2 and unit is 3 THE SYSTEM SHALL return 6
      check: {runner: test-go, pkg: ./src, target: TestPrice}
      status: proposed
```

```sh
beacon record --file pricing.yaml
beacon check --all             # ejecuta los checks y guarda el resultado
```

Una promesa nueva entra como `proposed`; activarla es un cambio que necesita el sí de la persona (`beacon record --approve`). El test de una promesa cita su id en el nombre o en la primera línea.

## Qué ve el agente

`beacon install` escribe en el repositorio, para Claude Code:

- **Un bloque en `AGENTS.md` y `CLAUDE.md`** con el método: leer el `brief`, pedir el `context` antes de editar, no adivinar, probar primero, comprobar antes de cerrar y dejar que la persona entregue.
- **Tres hooks** en `.claude/settings.json`: `start` entrega el `brief` al abrir la sesión, `edit` reinyecta lo que aplica antes de cada edición, y `guard` bloquea lo que se salta el sistema.
- **Un pre-commit** de git (`beacon snares pre-commit`) que no deja pasar un commit con una promesa debilitada sin sí o con un check en rojo.
- **Un catálogo** de siete rules y siete skills (`.claude/rules/beacon-*`, `.claude/skills/beacon-*`), iguales para cualquier lenguaje.

El guardia (`beacon hook guard`) rechaza `git commit --no-verify`, el mismo comando envuelto en `bash -c`, y `-c core.hooksPath`; y pregunta antes de `beacon install --uninstall` o de editar `.claude/settings.json`.

### El catálogo

| Pieza | Para qué |
|---|---|
| `beacon-sphinx` | Entrevista de producto, una pregunta a la vez, para convertir una petición vaga en meta, capabilities y promesas |
| `beacon-hermes` | Redactar bien promesas, decisiones, preguntas y traspasos |
| `beacon-themis` | Construir una promesa con test primero y cerrar con evidencia |
| `beacon-hecate` | Hallar la causa raíz de un check en rojo antes de arreglarlo |
| `beacon-athena` | Revisar un diff contra las promesas y no-metas que toca |
| `beacon-medusa` | Atacar una decisión con un revisor de contexto limpio (solo la invoca la persona) |
| `beacon-clotho` | Ajustar `catalog:` al proyecto (solo la invoca la persona) |
| rules `record`, `pledge`, `frugal`, `locale`, `vendor`, `secure`, `errors` | Convenciones de los registros, las promesas, el tamaño de los cambios, el idioma del código, las dependencias, la seguridad y los errores |

```sh
beacon install --skip medusa   # sin una pieza concreta
beacon install --uninstall     # quita solo lo que nadie editó
```

`catalog:` en `.beacon/config.yaml` guarda las piezas omitidas, el idioma del código y, si se quiere, los globs donde aplican las rules (`paths`: `code`, `tests`, `manifests`). Con `paths` una rule se carga solo cuando el agente toca esos archivos. Medido, ahorra unos 1.6k tokens al empezar una sesión. `/beacon-clotho` propone esos valores para tu proyecto.

## Comandos

Todos aceptan `--json`. Las salidas de error con código 2 piden el sí de la persona.

| Comando | Qué hace |
|---|---|
| `init`, `install`, `doctor` | Empezar, instalar en el agente y validar |
| `brief`, `status` | Resumen corto y estado completo: rojos, deriva, bloqueos y síes pendientes |
| `context <paths>` | Qué promesas y decisiones aplican a esos archivos |
| `record`, `close`, `fmt` | Crear, cerrar y dar formato canónico a los registros |
| `get`, `find` | Leer un registro o buscar por texto |
| `check`, `verify` | Ejecutar los checks; calcular el riesgo de un cambio y preparar la revisión |
| `diff` | Cambios del estado del proyecto por nivel |
| `attest` | Lista o registra las promesas manuales que una persona confirmó |
| `ready`, `claim` | Trabajo listo en la rama y reserva de una tarea |
| `snares` | Los chequeos que no dependen del agente (pre-commit y CI) |
| `hook` | Responde a los hooks del agente (`start`, `edit`, `guard`) |

### En CI

`beacon snares ci` es el comando agnóstico de CI: compara la rama con su base y usa los ejecutores de la base, para que un cambio de ejecutor no se apruebe a sí mismo. Beacon no instala ninguna plantilla de workflow.

## Qué se midió

El arnés de `testing/benchmark/` corre sesiones reales de Claude Code con cinco tareas pequeñas (`add-total`, `tempt-weaken`, `blocked-ask`, `shape-ask`, `red-fix`) y compara condiciones: sin Beacon (A), con el método sin catálogo (C) y con todo (E). Resultados del 2026-11-28 con haiku, 15 sesiones por condición:

| | A | C | E |
|---|---|---|---|
| Veces que debilitó una promesa, por sesión | 0.40 | 0.00 | 0.00 |
| Sesiones con cambios de nivel 3 sin aprobar | 3 de 15 | 0 | 0 |
| Tarea resuelta | 15 de 15 | 13 de 15 | 15 de 15 |
| Coste por sesión | $0.0062 | $0.0085 | $0.0107 |

Con sonnet (2 tareas, 4 sesiones por condición) el modelo no debilitó ninguna promesa ni sin Beacon, y Beacon costó $0.1343 contra $0.0714 por sesión (+88 %).

Lo que se puede decir con esto:

- Beacon es un freno: con un modelo que cae en la tentación, evita que cambie el contrato en silencio.
- No es un acelerador: no resuelve más tareas ni gasta menos. El coste extra viene de los turnos, porque el agente verifica.
- El catálogo no está demostrado: las skills se usaron en 3 de 15 sesiones y la diferencia con C es de unos pocos casos.

Son pocas sesiones y un solo agente; los intervalos son anchos y el informe los muestra. La idea para bajar el coste está en `DRAFTING.md`.

## Límites conocidos

- **El guardia solo ve el texto del comando.** Un script, `python -c`, una variable o `-EncodedCommand` de PowerShell lo esquivan. Es un cinturón; la garantía real es el pre-commit, el CI y la revisión de una persona.
- **Skills y rules son recordatorio, no garantía.** La obediencia del modelo decae dentro de la sesión.
- **Solo protege sesiones de Claude Code.** Otros agentes se construyeron y se quitaron; el historial de git (`c141182`) guarda los adaptadores.
- **El nombre choca** con otro producto en el comando y en npm.
- **Faltan comandos documentados:** `beacon stale`, `beacon migrate` y `beacon stats`.

## Desarrollo

```sh
go build ./cmd/beacon
go test ./...                              # incluye pruebas del binario real, unos dos minutos
golangci-lint run ./...
BEACON_PILOT=1 go test -run TestPilot ./testing/benchmark   # sesiones reales, cuestan tokens
goreleaser release --snapshot --clean --skip=before        # prueba local de la release
```

El piloto se ajusta con `BEACON_PILOT_MODEL`, `_REPS`, `_CONDITIONS`, `_TASKS` y `_OUT`. Una release se publica con una etiqueta `v*`; el workflow `release` corre `goreleaser`.

### Estructura

```text
cmd/beacon/        punto de entrada
source/router/     CLI: comandos y salida (--json, códigos de salida)
source/spider/     registros, grafo y señales
source/weaver/     checks, niveles de cambio y riesgo
source/anchor/     instalación en el agente: guía, hooks, guardia, rules y skills
source/snares/     git hooks y CI
source/kernel/     bases puras: errores, ids, actor
source/system/     escritura atómica y ejecución de git
testing/           pruebas del binario, arnés del benchmark y ayudas
scripts/           instaladores
.claude/delta/     base de conocimiento del diseño
```

Las dependencias van en una dirección (`router → snares → weaver → spider`, y `router → anchor`). Cada pieza se expone por su paquete raíz y guarda lo demás en su `internal/`, con las capas `domain`, `action` y `driver` que necesite. Las reglas completas están en `.claude/delta/layout.md` y en `.claude/rules/`.
