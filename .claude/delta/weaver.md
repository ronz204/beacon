# Weaver

El binario `beacon`: un CLI sobre Spider. Toda decisión determinista vive aquí (`design`).

## Interfaces

- **CLI: la única interfaz.** Los agentes, los hooks y Snares lo llaman directamente.
- **Sin servidor MCP.** Las garantías viven en el binario y en CI, así que un servidor no añadiría ninguna. Las condiciones para reconsiderarlo están en `status`.
- **Los hooks** ejecutan el CLI e inyectan el resultado en la sesión donde el agente lo permita: `beacon brief` al empezar y tras compactar el contexto, y `beacon context --hook` antes de editar un archivo (`anchor`). Así el agente recibe el estado sin tener que acordarse de pedirlo, que es lo que más ataca el riesgo central (`design`).
- **Payloads largos:** `beacon record --json -` lee el registro por stdin, para evitar problemas de quoting en la shell.
- **Permisos:** el agente suele pedir aprobación para cada comando nuevo, así que Anchor instala la regla que permite `beacon` (`anchor`).
- **Actor:** cada comando lo decide por si hay una persona en una terminal y, si no, por el agente cuyo hook corrió por último en el worktree; `BEACON_ACTOR` lo fuerza (`ledger`).

## Salida

Sin `--json`, la salida es texto breve para personas, siempre en este orden: qué pasó (en un fallo, `código: mensaje`), el detalle (líneas de lo que cambió o falló; `details` solo si hay algo que mostrar) y, al final, `next: <paso>` con lo que hay que hacer, o ninguna línea si no hay nada. Es el campo `hint` del sobre. Un repo sin commits no tiene rama base que comparar, así que `brief` y `status` no avisan de ella. Con `--json`, **todos los comandos devuelven el mismo sobre**:

```json
{"ok": true, "data": {}, "signals": [], "hint": null}
```

- `data`: el resultado del comando.
- `signals`: las señales de Spider que aplican (`spider`), incluida "Pendiente de sí", cuyo nivel asigna Weaver.
- `skills` (opcional): líneas que nombran la skill instalada del catálogo que atiende una señal (`blocked`, `red`, `stale`); en texto salen como `skill: ...` (`catalog`).
- `hint`: el siguiente paso exacto cuando algo bloquea, o `null` (P7).
- Si `ok` es `false`, `data` es `null` y aparece `error: {code, message, details}`. `details` es opcional y lleva lo que explica el fallo, por ejemplo los hallazgos de `doctor` con archivo y línea.

**Bloqueo por un sí:** `record` y `close` responden `ok: false`, `error.code: approval_required`, los cambios que piden sí en `error.details.changes` (cada uno con su motivo y el texto antes y después, para que el agente se lo muestre a la persona) y el `hint` con el comando exacto, con código 2.

**Códigos de salida:** `0` ok, `1` error de uso (argumentos o registro inválido), `2` bloqueado, a la espera de un sí o de una respuesta de la persona, con un recurso ocupado (por ejemplo una tarea ya reclamada) o con una promesa en rojo tras `beacon check`.

**Idioma:** los mensajes, los `hint` y los errores van **en inglés**, igual que las claves y la guía del método (`design`).

## CLI

| Comando | Qué hace |
|---|---|
| `beacon init [--preview] [--approve] [--skip ...]` | Prepara un repo en un solo paso: escanea el stack, muestra el plan (ejecutores, `.beacon/` con capabilities `proposed` y la pregunta de la meta, y lo que `install` escribiría) y pide **un solo sí**. En una terminal es un `[y/N]` (por defecto no; EOF o Ctrl-C no escriben nada); sin terminal, o con `BEACON_ACTOR` de agente, sale con código 2 y `approval_required` con el plan en `error.details`, y `--approve` pasa el sí de la persona. Con el sí crea `.beacon/`, registra los ejecutores (nivel 3) e instala en el agente con las mismas flags `--skip` de `install`. Es **reanudable**: en un repo que ya tiene `.beacon/` calcula solo lo que falta (ejecutores, solo si la config no tiene ninguno; instalación) y, si no falta nada, dice `nothing to change`. Fuera de un repo git sale con código 1, `repository_missing` y el hint `run git init, then run beacon init`. No pregunta por la meta: queda como `question` abierta para el agente (`method`). `--preview` imprime el plan y no escribe |
| `beacon brief` | Meta activa, bloqueos y rojos, trabajo en curso, índice de guides, con tope de líneas (`spider`) |
| `beacon context <paths>` | Todo lo que aplica a esos archivos, con señales. Con `--hook`: lo mismo pero solo lo que esta sesión todavía no recibió, con tope de `limits.hook` líneas, y sin salida si no hay nada nuevo (`anchor`) |
| `beacon record -` | Crea o reemplaza un registro con validación y niveles (`deltas`). Lee de stdin el registro **completo**, con la misma forma que devuelve `get --json`; no hay parches. Si un cambio pide un sí, sale con código 2 sin guardar, y el agente transmite el sí reenviando el mismo payload con `--approve`. Al proponer una promesa, responde con la guía de redacción (`pledge`) |
| `beacon close <id> --reason <texto>` | Cierra un registro con motivo y lo archiva (`layout`). Cerrar una promesa `active` o un goal pide un sí, como `record`; `--approve` lo transmite |
| `beacon get <id>` | Detalle de un registro |
| `beacon find <texto>` | Búsqueda de registros |
| `beacon check [capability]` | Ejecuta los checks (`pledge`). **Sin argumentos, solo los de las capabilities relacionadas con lo que cambió** contra la rama base o sin commitear (por sus `paths`); con un id, esa capability; con `--all`, todo. Cada invocación de un ejecutor tiene un tope fijo de 10 minutos; al agotarse, la promesa queda `Violated` con razón `timeout`. Con alguna promesa en rojo sale con código 2 |
| `beacon status` | Estado general sin tope de líneas: lo mismo que el `brief` completo (bloqueos, rojos, trabajo en curso, pendientes de sí, deriva, promesas sin comprobar, guides), con una línea de conteos. Antepone líneas `setup:` por lo que falta del arranque (ningún ejecutor configurado aunque el escaneo propone uno, guía sin instalar en el agente) y sugiere `beacon init`. Sale siempre con código 0: informa, no bloquea |
| `beacon ready` | Trabajo y tareas sin bloqueos, por rama |
| `beacon claim <task>` | Reclama una tarea (consultivo): escribe el claim local en `.git/beacon/` y `owner` y `branch` en el registro. Si otro worktree o rama ya la reclamó, sale con código 2 y dice cuál (`method`, `layout`) |
| `beacon diff` | Cambios de estado desde la rama base (o desde `--since <rev>`), incluidas las capturas base: Spider los detecta y Weaver los clasifica por nivel (`spider`, `deltas`). Sale agrupado por nivel, con cuáles piden sí y cuáles ya lo tienen, y una señal `pending_yes` por pendiente |
| `beacon verify [--risk high] [--base <ref>]` | Corre los checks relacionados, calcula el riesgo (alto con un cambio de nivel 3 o con una zona tocada que tenga promesas en rojo o con deriva) y, si es alto, imprime el **paquete de revisión**: las promesas tocadas, el diff clasificado y las reglas para un revisor con contexto limpio, que nunca hace commit ni push. El agente puede subir el riesgo con `--risk high`, nunca bajarlo. Sale con código 2 si algún check queda en rojo (`deltas`) |
| `beacon attest [promesa...] [--evidence <ref>] [--base <ref>]` | Sin ids lista las promesas **manuales** de las capabilities tocadas desde la base que no están atestiguadas o tienen deriva, con sus pasos; el agente le pregunta a la persona de una en una. Con ids las atestigua con el commit `HEAD`, quién dijo sí (`by`) y quién lo transmitió (`via`); `--evidence` guarda la referencia a lo revisado. Falla con `attest_uncommitted` si el código de la promesa tiene cambios sin commitear, y con `attest_not_manual` si la promesa es automática (`pledge`) |
| `beacon stale` | Guides y decisiones desactualizadas. **No implementado todavía (Fase 5):** hoy la señal `stale` sale en el `brief` |
| `beacon fmt` | Formato canónico de los registros |
| `beacon doctor` | Valida el estado, avisa (advertencia `runner_unconfigured`, sin fallar) cuando la config no tiene ningún ejecutor y el escaneo propone uno, ayuda con conflictos, avisa de guides largas y limpia claims de ramas que ya no existen. Con `catalog:` en la config avisa (advertencias, no fallan) de las piezas del catálogo: `piece_missing` (no instalada), `piece_outdated` (distinta de lo que renderiza el catálogo), `piece_retired` (instalada pero ya no elegida) y `piece_edited` (editada a mano; `install` la deja), y falla con `piece_unknown` si la config nombra una pieza que no existe. Se calcula con la vista previa de `install` (`catalog`). Un conflicto de git sin resolver sale como `record_conflict` (archivo y línea del primer marcador); un registro con saltos de línea CRLF, como `record_line_endings`, con el `hint` de agregar `.beacon/** text eol=lf` a `.gitattributes` y correr `beacon fmt` |
| `beacon migrate` | Migra el esquema. **No implementado todavía:** solo existe el esquema 1 |
| `beacon stats` | Métricas locales de fricción. **No implementado todavía (Fase 6):** los hooks ya guardan los contadores en `.git/beacon/metrics.json` |
| `beacon snares ci` | Todo lo que corre el CI en una llamada (`snares`) |
| `beacon install [--preview] [--uninstall] [--skip hooks\|reinject\|precommit\|<pieza>] [--approve]` | Instala en Claude Code el bloque de guía, `CLAUDE.md`, los permisos y los hooks, con copia de seguridad; `--preview` muestra qué cambiaría y `--uninstall` quita solo lo que coincide byte a byte (`anchor`). `install` instala las rules y skills del catálogo y `--skip` acepta también el nombre de una pieza. En un proyecto Beacon, `install` lee `catalog:` de `config.yaml`, le suma las flags (`--skip <pieza>` queda en `catalog.skip`), valida los nombres, lo guarda y concilia: retira las piezas que ya no elige. Guardar es un cambio de nivel 3: una persona en una terminal da el sí al ejecutar el comando, y un agente sin terminal sale con código 2 hasta recibir `--approve`. Sin proyecto, mandan las flags y no se guarda nada (`catalog`) |
| `beacon hook <evento> --agent <nombre>` | Lo llaman los hooks del agente, no la persona. Lee por stdin el JSON del agente y responde en su formato: `start` entrega el `brief` y `edit` el contexto del archivo que se va a editar; `guard` decide si un comando o una edición se salta el pre-commit (`deny`) o toca la configuración de Beacon (`ask`) (`anchor`). **Sale siempre con código 0**: un fallo va a stderr y no inyecta nada (`anchor`) |

**Rama base:** `check` y `diff` comparan contra `git merge-base HEAD <base>`, donde `<base>` es `origin/HEAD` si existe y, si no, `main` o `master`. `--base <ref>` la fuerza. Es el punto de origen de la rama, así que también sirve para ramas largas (`method`).

## Mensajes (P7)

Cada bloqueo dice exactamente qué hacer, y lo que dice funciona. Un mensaje solo nombra un comando si ejecutarlo resuelve el bloqueo (`tenets`). Ese texto va en `hint`. Un `hint` también puede nombrar una skill del catálogo (`/beacon-<nombre>`), y solo si está instalada (`catalog`).

## Fricción

El binario registra **localmente** en `.git/beacon/` (`layout`) cuándo un bloqueo se resolvió *en banda* (siguiendo el mensaje), *fuera de banda* (por otra vía) o terminó en *callejón sin salida*. También cuenta los síes pedidos por sesión y cuánto texto inyectan los hooks. `beacon stats` lo muestra. **Cero telemetría:** nada sale de la máquina.
