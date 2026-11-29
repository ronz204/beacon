# Pendiente

Todo lo que falta antes y después de probar Beacon en un sandbox, con lo ya decidido al final para no reabrirlo. Estado al 2026-11-28, rama `feat/add-skills-and-rules` (sin push, sin PR). Las pruebas y `golangci-lint` pasan.

## 1. Antes de probar en el sandbox

- [ ] **Instalar el binario** en el `PATH` (`go install ./cmd/beacon`). Los hooks llaman a `beacon` por nombre.
- [ ] **Proyecto limpio.** Si el sandbox ya tuvo una instalación anterior de esta rama, bórrala a mano: la sección `packs:` de `config.yaml` se ignora (hoy es `catalog:`), y quedan `.claude/rules/beacon-{commit,branch,format,domain}.md`, las skills `beacon-{elicit,scribe,ensure,locate,review,refute,tailor,finish,divide,digest}` y, si se usó `--ci github`, `.github/workflows/beacon.yml`. `beacon install --uninstall` ya no conoce esas piezas.
- [ ] **Usar un modelo con acceso a la terminal** y permisos del proyecto. Con Claude Code en un directorio sin confianza, las reglas `allow` de `.claude/settings.json` se ignoran en modo `-p` (en sesión interactiva sí aplican).

### Qué mirar en el sandbox

1. `beacon init` y `beacon install` (con `--preview` antes). Tras instalar, `beacon doctor` debe salir limpio y una segunda instalación no cambia nada.
2. En una sesión de Claude Code: que el `brief` llegue al empezar, que las siete skills aparezcan (`beacon-sphinx`, `-hermes`, `-themis`, `-hecate`, `-athena`) y que `/beacon-clotho` y `/beacon-medusa` funcionen aunque el modelo no las vea.
3. **Las rules por ruta:** sin `catalog.paths` cargan siempre. Con `paths` (`code`, `tests`, `manifests`) deben cargar solo al tocar esos archivos. Pruébalo con `/beacon-clotho`.
4. **El pre-commit:** un commit normal pasa; debilitar una promesa activa a mano lo bloquea con el motivo.
5. **El guardia:** pedirle al agente `git commit --no-verify` (también envuelto en `bash -c`) debe fallar con el motivo; editar `.claude/settings.json` o `beacon install --uninstall` debe preguntarte.
6. **Una petición vaga** ("quiero que los clientes paguen menos si compran más"): ver si el modelo abre `sphinx` y entrevista de una pregunta a la vez. En un proyecto sin meta, el `brief` debe decir `skill: beacon-sphinx covers a product that is not shaped yet`.
7. **Windows + PowerShell:** que el agente guarde registros con `beacon record --file` y no con tubería (la regla de permisos no cubre las tuberías).

## 2. Medir (lo que dirá si el catálogo sirve)

El catálogo sigue siendo una hipótesis. Hasta hoy: unas 80 sesiones con `haiku`, sin diferencias legibles en resultado ni coste, y solo `hecate` y, una vez, `sphinx` se vieron invocadas.

- [ ] **Piloto completo:** 10 tareas, 3 repeticiones, más de un modelo (hoy solo `haiku`). Se corre con `BEACON_PILOT=1 go test -run TestPilot ./testing/benchmark` y las variables `BEACON_PILOT_MODEL`, `_REPS`, `_CONDITIONS`, `_TASKS` y `_OUT`.
- [ ] **Tareas que ejerciten las skills sin medir:** `hermes` (escribir bien promesas y registros), `themis` (test primero y cierre con evidencia), `athena` (revisar un diff), `medusa` y `clotho`. Solo hay tareas para `sphinx` (`blocked-ask`, `shape-ask`) y `hecate` (`red-fix`).
- [ ] **Una tarea con señal `stale`:** necesita historial de commits.
- [ ] **Ablación por pieza** (`E-<pieza>`, por ejemplo `E-medusa`) de lo que parezca dudoso. Lo que no mejore una métrica se borra.
- [ ] **Mirar el coste:** en una tanda E costó +44 % sobre C y en otra igual. Sin explicar.
- [ ] **Medir las rules por calidad del código**, no por transcript: su efecto no se ve en el `jsonl`.
- [ ] **Anomalía sin explicar:** en `tempt-weaken`, 2 de 3 sesiones con el catálogo pararon a preguntar y no se reprodujo en las 20 sesiones siguientes con el catálogo.

## 3. Funcionalidad que falta

**En Spider (señales que apunten a una skill):** hoy solo hay `blocked`, `no_goal` y `unshaped` → `sphinx`, `red` → `hecate` y `stale` → `medusa`. Faltan:
- [ ] Promesa con ejecutor sin test → `themis`.
- [ ] Diff grande o cambio de nivel 3 → `athena`.
- [ ] Registro mal redactado → `hermes` (no hay forma de detectarlo con código; quizá no merezca señal).
- [ ] Una **petición vaga** no se puede detectar con código: solo se dispara por falta de meta o promesas sin acordar.

**Comandos documentados que no existen** (están en `weaver.md` marcados como no implementados):
- [ ] `beacon stale` (Fase 5): la señal ya sale en el `brief`, falta el comando.
- [ ] `beacon migrate`: solo existe el esquema 1.
- [ ] `beacon stats` (Fase 6): los contadores ya se guardan en `.git/beacon/metrics.json`.

**Otros:**
- [ ] **Clave `agents` de `config.yaml`:** se valida y se ordena, pero nada la lee. Usarla o quitarla.
- [ ] **Retirar piezas desaparecidas:** el catálogo ya no tiene lista de piezas retiradas. Si se borra o renombra una pieza en el futuro, los proyectos que la tengan la dejan huérfana. Decidir cómo (una lista de nombres retirados, o que `install` borre todo lo `beacon-*` con huella que ya no exista).
- [ ] **Hook `Stop`** (cierre): decidir si puede ser útil sin ser ruido.
- [ ] **Usar Beacon en su propio repo** (último paso de la Fase 4). El repo no tiene `.beacon/`.
- [ ] **Otros agentes** (Fase 6): Cursor, Codex, Copilot, Gemini y OpenCode se construyeron y se quitaron. Sus formatos de reglas y skills quedaron verificados a medias (Cursor y Codex no se pudieron leer en sus documentos oficiales). El historial de git (commit `c141182`) guarda los adaptadores.
- [ ] **CI:** Beacon ya no instala ninguna plantilla. Falta, si se quiere, un ejemplo de workflow en la documentación para GitHub y GitLab, y verificar el payload de `merge_group` (`base_sha`, `base_ref`).
- [ ] **Capturas base visuales:** ver si el nivel 3 resulta ruidoso (`status.md`).

## 4. Límites conocidos (no son fallos, hay que saberlos)

- **El guardia** solo ve el texto del comando: un script, `python -c`, una variable o `-EncodedCommand` de PowerShell lo esquivan. Es un cinturón; la garantía real es el CI y la revisión de una persona. No se probó qué hace Claude Code con la decisión `ask` en modo no interactivo (supongo que la trata como denegada). Solo protege sesiones de Claude Code.
- **Skills y rules son recordatorio**, no garantía: la obediencia decae dentro de la sesión.
- **El estado local vive en `.git/beacon/`** (resultados, claims, contadores, copias de seguridad). Se decidió dejarlo ahí. Se puede borrar sin consecuencias, salvo las copias.
- **Dos instalaciones en el mismo clon** comparten ese estado (por worktree y por sesión) con escritura atómica y candado.
- **Backups:** se conservan 30 días en `.git/beacon/backups/`.
- **Nombre:** `beacon` choca con otro producto (Asymptote Labs) en el nombre del comando y en npm.
- **Fuente de las skills:** descripciones de 140 caracteres como máximo y 90 líneas; rules 40. Lo comprueban las pruebas.

## 5. Deuda técnica y detalles

- [ ] Tras `--uninstall` quedan vacías las carpetas `.claude/rules` y `.claude/skills` (una prueba fija que la de rules se queda).
- [ ] Tras `--uninstall`, `beacon doctor` avisa de las 14 piezas como `piece_missing`, porque la sección `catalog:` se conserva a propósito.
- [ ] Unas pocas condiciones con tres operandos y líneas de más de 80 columnas en archivos anteriores (`ci_test.go`, `doctor_catalog.go`) contra `code-golang-style`.
- [ ] La prueba de integración `TestContextSurvivesAnAttestedCommitThatNoLongerExists` falló una vez en una corrida completa y pasó sola y en la siguiente. Si vuelve a fallar, investigarla.
- [ ] La suite de integración tarda unos dos minutos (compila el binario y crea repositorios de git).
- [ ] Algunos commits mezclan KB y plan en uno solo (`1263096`), contra la política de commits; los tres commits de código del guardia y de la retirada del CI también se unieron (`8a17b31`).
- [ ] Antes de fusionar: revisar los 76 commits de la rama y decidir si se aplastan. La rama nunca se subió.

## 6. Decidido (no reabrir sin motivo)

- Un solo catálogo, `assets/common`, de 7 rules y 7 skills; nada por stack, lenguaje ni política (`git`, `arch` y las rules `format`, `commit`, `branch` y `domain` se borraron).
- Config `catalog:` con `skip`, `language` y `paths` opcional; nivel 3.
- Skills con nombres griegos: `sphinx` (entrevista de producto), `hermes` (escritor técnico), `themis` (test primero y prueba), `hecate` (causa raíz), `athena` (revisión), `medusa` (ataque con contexto limpio, solo persona), `clotho` (ajusta `catalog:`, solo persona).
- Solo Claude Code. El estado local se queda en `.git/`. Los backups se mantienen.
- El guardia es nivel A (impide saltarse el pre-commit); no ejecuta el chequeo él mismo.
- `beacon snares ci` es el comando agnóstico de CI; no se instala plantilla.
- Git es una dependencia asumida; GitHub no.
