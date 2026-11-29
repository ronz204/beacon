# Catálogo

Las rules y skills propias de Beacon, que Anchor instala en el repo. Aprobado el 2026-11-27 y **construido** (Fase 4b); el 2026-11-28 se simplificó a **una sola carpeta**, `assets/common`, sin nada por stack, por lenguaje ni por política. **Lo que falta es medir:** el piloto completo del benchmark no se ha corrido. Lo no confirmado dice **Propuesta**.

## Qué es

Un conjunto de **7 rules y 7 skills** que moldean el comportamiento del agente más allá del bloque de guía (`anchor`). Su diferencia con otras colecciones es que están **atadas al estado y a los comandos de Beacon**:

- Cada skill termina en un registro (`decision`, `question`, promesa `proposed`) y tiene una **compuerta**: un comando que decide el binario, no el agente (P2).
- Las señales de Beacon apuntan a la skill que resuelve el problema, con una línea (`weaver`).
- Nada depende del lenguaje ni del stack: lo concreto (formato, arquitectura, convenciones de git, el linter) es de la persona, que lo escribe como sus propias rules. Beacon no lo detecta ni lo impone. Las versiones que existieron (rules por lenguaje, la política de `git` con sus hooks y comprobaciones, la rule de dominio) quedan en el historial de git.

## Estructura y cómo extenderla

```text
source/anchor/internal/assets/common/
├─ rules/    <nombre>.md  o  <nombre>.md.tmpl
└─ skills/   <nombre>/SKILL.md
```

| Quiero | Hago |
|---|---|
| Una rule nueva | Un archivo en `common/rules/` (`.md.tmpl` si usa el idioma o los `paths`) |
| Una skill nueva | Una carpeta en `common/skills/` con su `SKILL.md` |
| Quitar una pieza vieja de los repos que la tienen | Su nombre en la lista de retiradas del catálogo (`Superseded`); `install` la borra si nadie la editó |

Las pruebas recorren la carpeta: nombres de seis letras, topes de líneas, encabezado legible, descripción de las skills y cuáles son solo de la persona. Una pieza nueva queda cubierta sin tocar código.

## Qué carga y cuánto pesa

| Pieza | Carga | Tope |
|---|---|---|
| Rule | Siempre, o solo al tocar los archivos de `catalog.paths` si la persona los dio | 40 líneas |
| Skill | Bajo demanda; solo su descripción ocupa contexto | 90 líneas; descripción de hasta 140 caracteres |

## Nombres y anatomía

- **Nombres:** toda rule y toda skill tiene un nombre de **seis letras** en minúsculas, como los del proyecto (spider, weaver, ledger, pledge).
- **Prefijo:** todo lo instalado lleva `beacon-` (`.claude/rules/beacon-*.md`, `.claude/skills/beacon-*/SKILL.md`); lo que la persona escriba sin ese prefijo nunca se toca.
- **Sin choques:** una skill no puede llamarse como un comando de Beacon, porque se invoca como `/beacon-<nombre>`.
- **Skill:** cuándo se usa, el conocimiento que necesita, pasos, compuerta, alarmas y cierre. **Rule:** título, qué gobierna, viñetas con su porqué y no-objetivos.
- Se escriben en inglés, como la guía del método; la persona recibe respuestas en su idioma.

## La configuración

```yaml
catalog:
  skip: [medusa]              # piezas que no se instalan
  language:
    code: en                  # idioma de los identificadores y los errores
    ui: es                    # opcional: el texto que ve el usuario
  paths:                      # opcional: dónde aplican las rules
    code: ["src/**"]          # frugal, locale, secure
    tests: ["tests/**"]       # pledge
    manifests: [package.json] # vendor
```

- **Nivel 3** (`deltas`): decide qué reglas y skills recibe el agente. Una persona que ejecuta `install` (o `init`, que instala en el mismo paso) en una terminal ya da el sí y se sella a su nombre (`ledger`, Actor); un agente sin terminal recibe el código 2 y pide el sí con `--approve`.
- **Orden canónico:** `skip`, `language`, `paths`; las listas van en línea.
- **Validación:** nombres de pieza de seis letras en minúsculas, idiomas de dos o tres letras y globs válidos (sin `!` ni corchetes, `ledger`). Una pieza que no existe falla al instalar (`piece_unknown`).
- Sin `paths`, las rules cargan siempre. Con ellos, cargan al tocar un archivo que coincida. `/beacon-clotho` ayuda a escribir la sección con la persona.

## Las rules (7)

| Rule | Qué hace | Carga |
|---|---|---|
| `record` | Nunca editar los registros a mano; usar `beacon record` | Al tocar `.beacon/**` |
| `pledge` | El test cita el id de su promesa; nunca debilitar ni borrar una promesa para que algo pase | `paths.tests` |
| `frugal` | La escalera de lo más barato primero y el cierre de lo omitido; los atajos con límite se anotan con `beacon record` | `paths.code` |
| `locale` | Un idioma para identificadores y errores, otro para la UI | `paths.code` |
| `vendor` | Una dependencia nueva se justifica con la escalera y queda como `decision` con sus alternativas descartadas | `paths.manifests` |
| `secure` | Validar en los bordes de confianza, consultas y rutas sin concatenar, secretos fuera del código | `paths.code` |
| `errors` | Mensajes fijos, causa conservada, no tragar errores, manejar o pasar pero no ambos; vale en cualquier lenguaje | Siempre |

## Las skills (7)

Cada skill lleva el nombre de una figura de la mitología griega, de seis letras como todas las piezas. La descripción de cada una dice qué hace en lenguaje llano, porque el nombre solo no lo dice:

| Skill | Era | Por qué el nombre |
|---|---|---|
| `sphinx` | `elicit` | La Esfinge hacía las preguntas, y aquí las hace la skill |
| `hermes` | `scribe` | El dios de los mensajes y de la escritura |
| `themis` | `ensure` | La diosa del orden y de los juramentos: una promesa vale cuando se prueba |
| `hecate` | `locate` | La de las antorchas en las encrucijadas: alumbra el camino hasta la causa |
| `athena` | `review` | La sabiduría y el consejo estratégico |
| `medusa` | `refute` | Se la mira por un espejo (un revisor con contexto limpio) para atacar sin ser vencido por el propio razonamiento |
| `clotho` | `tailor` | La que hila: ajusta la hebra a la medida del proyecto |


Cada skill sigue el esqueleto de D8 y lleva el conocimiento del proyecto dentro: los registros y sus campos, la guía de redacción de promesas (`pledge`), los cuatro estados de verificación y el orden de revisión.

| Skill | Qué hace | Compuerta |
|---|---|---|
| `sphinx` | **Entrevista de producto**, de una pregunta a la vez, que sube por la escalera meta, capability, promesa, decisión y pregunta. Insiste hasta que cada promesa tenga una entrada y una salida concretas, pregunta qué queda fuera (`nongoals`) y qué se descartó (`rejected`), y parte un trabajo grande en `work` y tareas con `blocks` | No se construye mientras `beacon ready` muestre un bloqueo; cada respuesta que dura se registra antes de la siguiente pregunta |
| `hermes` | **Escritor técnico de todos los registros** de Spider: meta, capability, promesa, decisión, pregunta, guide, work y tarea, y también resúmenes, relevos y PR. Reglas por tipo, antes y después de promesas, un hecho en un solo registro | Un lector sin contexto puede decir si la promesa se cumple; cada id citado resuelve con `beacon get` |
| `themis` | Test primero y, al cerrar, la prueba: `verify`, `check`, estados reales (Holds, Attested, Unverified, Violated), promesas manuales de una en una y casos de UI | El test cita el id y falló antes de pasar; ningún "listo" sin un check de esta sesión |
| `hecate` | Causa raíz antes de arreglar: clasifica el rojo (código, test, entorno, intermitente, promesa), reproduce, mira qué cambió (`git bisect`), traza hacia atrás y prueba una hipótesis; tras 3 arreglos fallidos se registra una `question` | `beacon check` pasa de rojo a verde y la regresión queda como promesa |
| `athena` | Revisa el diff en orden (contrato, alcance, prueba, bordes, forma) con severidad, y verifica el feedback antes de aplicarlo | `beacon diff` y `beacon verify` corridos en la sesión |
| `medusa` | Un revisor con contexto limpio ataca una decisión no trivial (hasta 3 ciclos); el resultado es una `decision` con sus `rejected` | `beacon record`; el tope de ciclos es prosa |
| `clotho` | Ajusta la sección `catalog:` y no escribe rules | `beacon record` con el sí de la persona y `beacon doctor` |

**Invocación:** el modelo puede invocar `sphinx`, `hermes`, `themis`, `hecate` y `athena`. `clotho` y `medusa` llevan `disable-model-invocation: true` y solo las invoca la persona: `clotho` cambia la configuración y `medusa` lanza un revisor aparte que gasta tokens. Medido (una corrida por caso): con ese campo, la skill **no aparece** en el listado del modelo y la persona sí puede invocarla.

**Cambios del 2026-11-28:** de nueve skills a siete (`finish` pasó a `themis`, `divide` a `sphinx` y `digest` creció hasta `hermes`). `install` retira las tres antiguas si nadie las editó.

## Señales que apuntan a skills

Hoy `blocked`, `no_goal` y `unshaped` apuntan a `sphinx`, `red` a `hecate` y `stale` a `medusa` (dirigido a la persona). Salen como líneas `skill: ...` en la salida de texto de los comandos con señales, como `skills` en JSON y en el texto del hook de inicio, y solo si la skill está instalada (`anchor.InstalledSkills`). El texto de la skill no se inyecta: solo una línea con su nombre. Un mensaje solo nombra una skill si está instalada (P7), y los mensajes se redactan como hechos y no como órdenes.

Una petición vaga no se puede detectar con código, así que `sphinx` se dispara por lo que sí es comprobable: un proyecto sin meta activa o una capability con todas sus promesas en `proposed` (solo en el `brief` y en el hook de inicio). Faltan señales que apunten a `themis` (promesa sin test), a `athena` (diff grande) y a `hermes`: son trabajo de `spider`.

## Instalación y experiencia de uso

- **Cero preguntas por defecto:** `beacon install` instala las 14 piezas y sigue. Se ve antes con `--preview`.
- **Reproducible:** la primera vez, `install` (que `init` ejecuta en el arranque) escribe `catalog:` con el idioma, así que quien clone el repo y ejecute `install` obtiene las mismas rules.
- **Huella:** cada archivo instalado lleva en su encabezado una línea `beacon: <huella>`, los primeros 16 caracteres del SHA-256 del contenido sin esa línea y con saltos LF. Si coincide, nadie lo editó y `install` puede actualizarlo o `--uninstall` borrarlo; si no, o si no la tiene, se conserva y se informa.
- **Se quita por piezas o entero:** `--skip <pieza>` (se guarda en `catalog.skip`; `hooks`, `reinject` y `precommit` valen solo para esa ejecución) y `--uninstall`.
- **Actualizar es volver a instalar:** es idempotente. Lo que la persona editó se conserva y `doctor` avisa de que quedó atrás.
- **Todo visible en `doctor`:** piezas que faltan, desactualizadas, retiradas o editadas (`piece_missing`, `piece_outdated`, `piece_retired`, `piece_edited`) y piezas que no existen (`piece_unknown`).
- **Windows:** la huella ignora los saltos de línea, así que CRLF no cuenta como edición.
- **Sin sorpresas:** los hooks nunca fallan la sesión y toda instalación deja una copia de seguridad en `.git/beacon/backups/` (`anchor`, `layout`).

## Medición

El benchmark de fricción (`survey` 7.6) suma la condición E: C más el catálogo, y `E-<pieza>` es E sin esa pieza. Las condiciones A a D no instalan ninguna pieza. Una rule o skill que no mejore ninguna métrica de proceso, integridad o fricción se borra. **El piloto completo no se ha corrido.** El piloto parcial (`haiku`, unas 60 sesiones) mostró que la línea `skill:` de una promesa en rojo hizo que 2 de 3 sesiones invocaran `beacon-hecate` (0 de 3 sin las piezas), sin diferencias legibles en resultado ni coste; `sphinx` y `hermes` no se invocaron en ninguna sesión. El plan, ya retirado, queda en el historial de git (`PLANNING.md`). Tras el cambio a los nombres griegos corrieron 12 sesiones más (2026-11-28): ninguna falló, `sphinx` se abrió en una de las dos sesiones con una petición vaga y `hecate` en ninguna de las dos con una promesa en rojo; con tan pocas sesiones solo prueba que las señales y los nombres nuevos funcionan de punta a punta. Hasta el piloto completo, el catálogo es una hipótesis (`status`).

## Límites

- Skills y rules son recordatorio, no garantía: la obediencia decae durante la sesión (`survey`, E7 y E8). Las garantías siguen en las capas 1 y 2 de `design`.
- Las compuertas de `medusa` (tope de ciclos) y de `hecate` (tope de intentos) son prosa y no se pueden comprobar.
- Beacon ya no comprueba nada de las rules con código (formato de commit, nombre de rama, largo de línea, dominio): lo que la persona quiera imponer lo pone en sus propios hooks y en el CI.
- `paths:` en rules es de Claude Code.
- Sin piloto completo no hay prueba de que las piezas mejoren resultados.

## Lo aprendido de otras colecciones

Se leyeron 6 de las 20 skills de Superpowers, 3 de las 26 de Osmani y 4 de las de Pocock (el detalle vive en `survey`, sección 8). **Adoptado:** la tabla afirmación a evidencia de `verification-before-completion` (en Beacon la decide el binario: Holds, Attested, Unverified y Violated); el "hard gate" de `brainstorming` (equivale a `blocks`); "tras 3 arreglos fallidos, replantea" de `systematic-debugging` (termina en una `question`); los ciclos acotados de `doubt-driven-development` (con el resultado como `decision` y sus `rejected`); la anatomía común de Osmani con la compuerta como paso central; y verificar el feedback antes de aplicarlo (`athena`). **Descartado:** las tablas de racionalizaciones (prosa, débiles solas), el tamaño (las de Superpowers pasan de 1.400 palabras; aquí el tope es 60 líneas) y las skills que Beacon ya cubre con estado (`handoff`, `triage`, `to-spec`, `wayfinder`, `setup`, `finishing-a-development-branch`). Sobre saturar: las descripciones de todas las skills se cargan siempre; hay guías y un paper sin revisar que recomiendan pocas y recortar, pero con 9 descripciones cortas se está lejos del problema y se mide con la condición E.

**Confirmado en la documentación de Claude Code (2026-11-27):** el listado de skills incluye siempre el nombre de todas, cada entrada admite hasta 1.536 caracteres entre `description` y `when_to_use`, y el listado entero usa el 1 % de la ventana (el tope de 140 caracteres de los packs es propio); `SKILL.md` puede referir otros archivos y la guía oficial sugiere menos de 500 líneas; una skill de proyecto se invoca como `/<nombre>` y el prefijo `beacon-` no da problemas; el `paths:` de una rule admite llaves. **No confirmado:** los caracteres que admite el nombre de una skill.

## Fuera de alcance

Un registro o instalador de skills de terceros, un lenguaje de plantillas propio, skills que dupliquen comandos de Beacon, y todo lo que dependa de un lenguaje, un stack o una convención de git.

## Fuentes

- Pocock: <https://www.aihero.dev/skills> y <https://github.com/mattpocock/skills>
- Superpowers: <https://github.com/obra/superpowers>
- Osmani: <https://github.com/addyosmani/agent-skills>
- Anthropic: <https://github.com/anthropics/skills>
- Claude Code: <https://code.claude.com/docs/en/skills.md>, <https://code.claude.com/docs/en/memory.md> y <https://code.claude.com/docs/en/hooks.md>
- Saturación de skills: <https://developer.microsoft.com/blog/stop-skillmaxxing-save-your-tokens/> y <https://arxiv.org/html/2603.29919>
