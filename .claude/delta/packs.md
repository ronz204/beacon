# Packs

Las rules y skills propias de Beacon, que Anchor instala en cada agente. Aprobado el 2026-11-27 y **construido** (Fase 4b, cerrada el 2026-11-28; `status`): la mecánica de instalación, `packs:` en `config.yaml`, las once rules (`record`, `pledge`, `frugal`, `locale`, `vendor`, `commit`, `branch`, `format`, `errors`, `secure` y `domain`, las tres últimas por lenguaje), las siete skills (`elicit`, `scribe`, `ensure`, `locate`, `review`, `refute` y `tailor`), las señales con `doctor`, las comprobaciones de Snares y el soporte de otros agentes. **Lo que falta es medir:** el piloto completo del benchmark no se ha corrido. Lo no confirmado dice **Propuesta**.

## Qué son

Un **pack** es un grupo con nombre de rules y skills. Moldean el comportamiento del agente más allá del bloque de guía (`anchor`), con una diferencia de fondo respecto de otras colecciones: **están atadas al estado y a los comandos de Beacon**.

- Cada skill termina en un registro (`decision`, `question`, promesa `proposed`) y tiene una **compuerta**: un comando que decide el binario, no el agente (P2).
- Cada rule sale de una plantilla que el binario rellena con los valores del stack, así que sirve en cualquier lenguaje.
- Las señales de Beacon apuntan a la skill que resuelve el problema, con una línea (`weaver`).

| Pack | Contenido | Por defecto |
|---|---|---|
| `core` | Rules `record`, `pledge`, `frugal`, `locale` y `vendor`; las tres ligadas al stack (`format`, `errors`, `secure`) cuando hay binding; las siete skills | Sí |
| `git` | Rules `commit` y `branch`, y los `deny` de `git push` y `git pull` en los permisos | Solo con `--pack git` |
| `arch` | Rule `domain`: dominio puro que solo mira hacia adentro | Solo con `--pack arch` |

`git` y `arch` quedan aparte porque son opiniones fuertes y `git` cambia permisos. Todo lo demás se instala junto.

## Qué carga y cuánto pesa

| Pieza | Carga | Tope |
|---|---|---|
| Rule con `paths:` | Solo al tocar archivos que coinciden | 40 líneas |
| Skill | Bajo demanda; solo su descripción ocupa contexto | 90 líneas; descripción de hasta 140 caracteres |

`domain` es la única excepción de tamaño documentada (87 líneas hoy), porque carga solo al tocar el dominio.

## Nombres y anatomía

- **Nombres:** toda rule y toda skill tiene un nombre de **seis letras** en minúsculas, como los del proyecto (spider, weaver, ledger, pledge). Los packs tienen nombres cortos porque se escriben en `--pack`.
- **Prefijo:** todo lo instalado lleva `beacon-` (`.claude/rules/beacon-*.md`, `.claude/skills/beacon-*/SKILL.md`); lo que la persona escriba sin ese prefijo nunca se toca.
- **Sin choques:** una skill no puede llamarse como un comando de Beacon, porque se invoca como `/beacon-<nombre>`. Una rule sí puede.
- **Skill:** cuándo se usa, pasos, compuerta, alarmas (3 a 5 líneas) y cierre. **Rule:** título, qué gobierna, viñetas con su porqué y no-objetivos.
- Una prueba comprueba el largo del nombre, el choque con comandos y los topes.
- Se escriben en inglés, como la guía del método; la persona recibe respuestas en su idioma.

## Cómo se adaptan al stack

El miedo es que cada lenguaje exija reescribir cada rule. Se separa **la intención** (agnóstica) del **binding** (los valores que cambian).

1. **Universal:** archivo fijo (`record`, `frugal`).
2. **Paramétrica:** plantilla con huecos `{{clave}}` que el **binario** rellena con `text/template` (biblioteca estándar) a partir de `packs:` en `config.yaml` y del escaneo de `init`: idioma, tipos de commit, archivos de test o manifiestos del stack (que entran en el `paths:` de la rule). Sin agente: el resultado es determinista, así que instalar, actualizar y desinstalar son idempotentes.
3. **Ligada al lenguaje:** `format`, `errors` y `domain` se escriben por lenguaje y su archivo se llama `<nombre>.<lenguaje>.md` (`format.go.md`, `format.ts.md`, `format.py.md`). Los stacks se ligan a un lenguaje (`go`→`go`, `bun` y `node`→`ts`, `python`→`py`) y la variante se instala si algún stack de `stacks` es de ese lenguaje. Con un solo lenguaje el archivo instalado es `beacon-format.md`; con más de uno, cada variante lleva su sufijo (`beacon-format-go.md`, `beacon-format-py.md`) y el sufijo se pone o se quita al volver a instalar, sin dejar el archivo viejo. `--skip format` quita todas las variantes. Sin el lenguaje no se instala, y `install` la retira si el stack se quita (`Everything` las conserva para eso). `secure` es paramétrica: toma los `paths:` del código del stack y añade una línea con los riesgos propios de TS y de Python cuando están en uso. El agente **no escribe la rule**: `tailor` propone el binding y la persona lo aprueba.

**Por qué no que el agente reescriba la rule:** cada proyecto acabaría con una rule irreproducible, no habría forma de actualizarla sin pisar lo editado, y se rompería la separación entre lo que decide el modelo y lo que decide el código.

**`packs:` en `config.yaml` es de nivel 3** (`deltas`, `ledger`): decide qué reglas y skills recibe el agente y cambia pocas veces, solo al configurar el proyecto. Su forma, fijada el 2026-11-27:

```yaml
packs:
  enabled: [core, git]
  skip: [refute]
  stacks: [go]
  language:
    code: en
    ui: es
  commit:
    min: 40
    max: 50
```

- `enabled`: todos los packs activos. La primera vez, `install` lo escribe explícito.
- `skip`: piezas que no se instalan (opcional). Lo escribe `--skip <pieza>`.
- `stacks`: lista con los nombres que ya detecta `init` (`go`, `bun`, `node`, `python`). Cada stack aporta su binding y los `paths:` de sus rules. Los cuatro stacks traen rutas de código, de pruebas y de manifiestos (una tabla del catálogo); los tres lenguajes (Go, TS y Python) traen `format`, `errors` y `domain` (esta en `arch`). Sin un stack conocido, las rules cargan siempre.
- `language`: `code` (`en` por defecto) y `ui` (opcional; lo añade `tailor` o la persona).
- `commit`: opcional; por defecto `min: 40` y `max: 50`, y solo importa con `git` activo.
- **Validación:** Al cargar se valida la forma: nombres en minúsculas, números positivos y `min` sin pasar de `max`. Un pack o una pieza que no existen fallan al instalar (`pack_unknown`, `piece_unknown`) y `doctor` los cruza; un stack desconocido no falla, solo no trae binding.
- **Orden canónico:** `enabled`, `skip`, `stacks`, `language`, `commit`; las listas van en línea.
- Lo que no está aquí (el largo de línea de `format`, la forma del dominio) viene en el binding que trae Beacon para cada stack y no se configura todavía.

## Las rules (11)

| Rule | Nivel | Qué hace | Carga |
|---|---|---|---|
| `record` | Universal | Nunca editar los registros a mano; usar `beacon record` | Al tocar `.beacon/**` |
| `pledge` | Paramétrica | El test cita el id de su promesa; nunca debilitar ni borrar una promesa para que algo pase | Archivos de test del stack |
| `frugal` | Universal | La escalera de lo más barato primero y el cierre de lo omitido; los atajos con límite se anotan con `beacon record` | Código del stack; sin binding, siempre |
| `locale` | Paramétrica | Un idioma para identificadores y errores, otro para la UI | Código del stack; sin binding, siempre |
| `vendor` | Paramétrica | Una dependencia nueva se justifica con la escalera y queda como `decision` con sus alternativas descartadas | Solo manifiestos (`go.mod`, `package.json`, `pyproject.toml`...) |
| `format` | Ligada al lenguaje | Vertical sobre horizontal, sin comentarios (salvo directivas y el docstring de módulo en Python), datos de prueba ficticios | Código del lenguaje |
| `errors` | Ligada al lenguaje | Mensajes fijos, causa conservada (`%w`, `cause`, `from`), no tragar errores, manejar o relanzar pero no ambos | Código del lenguaje |
| `secure` | Paramétrica | Validar en los bordes de confianza, consultas y rutas sin concatenar, secretos fuera del código | Código del stack; sin binding, siempre |
| `commit` | Paramétrica | Conventional Commits, atómicos, por fase | Siempre |
| `branch` | Paramétrica | `<tipo>/<slug>` corto | Siempre |
| `domain` | Ligada al lenguaje (pack `arch`) | Dominio puro, contratos hacia adentro; 61 a 73 líneas, las únicas que pasan de 40 | `domain/` y `kernel/` del lenguaje (en Go, `internal/domain/`) |

Una rule sin `paths:` carga al empezar la sesión, y una con `paths:` carga cuando el agente lee o edita un archivo que coincide (documentación de Claude Code). `commit` y `branch` no llevan `paths:`; las demás usan los de su binding. Si el YAML del encabezado no se puede leer, la rule queda sin `paths:` y carga siempre, así que una prueba renderiza cada rule y comprueba el encabezado.

## Las skills (7)

Cada skill sigue el esqueleto de D8 (cuándo, pasos, compuerta, alarmas, cierre) y lleva el conocimiento del proyecto dentro: los registros y sus campos, la guía de redacción de promesas (`pledge`), los cuatro estados de verificación y el orden de revisión. Hasta 90 líneas y descripción de hasta 140 caracteres.

| Skill | Qué hace | Compuerta |
|---|---|---|
| `elicit` | **Entrevista de producto**, de una pregunta a la vez, que sube por la escalera meta, capability, promesa, decisión y pregunta. Insiste hasta que cada promesa tenga una entrada y una salida concretas, pregunta qué queda fuera (`nongoals`) y qué se descartó (`rejected`), y parte un trabajo grande en `work` y tareas con `blocks` | No se construye mientras `beacon ready` muestre un bloqueo; cada respuesta que dura se registra antes de la siguiente pregunta |
| `scribe` | **Escritor técnico de todos los registros** de Spider: meta, capability, promesa, decisión, pregunta, guide, work y tarea, y también resúmenes, relevos y PR. Reglas por tipo, antes y después de promesas, un hecho en un solo registro | Un lector sin contexto puede decir si la promesa se cumple; cada id citado resuelve con `beacon get` |
| `ensure` | Test primero y, al cerrar, la prueba: `verify`, `check`, estados reales (Holds, Attested, Unverified, Violated), promesas manuales de una en una y casos de UI | El test cita el id y falló antes de pasar; ningún "listo" sin un check de esta sesión |
| `locate` | Causa raíz antes de arreglar: clasifica el rojo (código, test, entorno, intermitente, promesa), reproduce, mira qué cambió (`git bisect`), traza hacia atrás y prueba una hipótesis; tras 3 arreglos fallidos se registra una `question` | `beacon check` pasa de rojo a verde y la regresión queda como promesa |
| `review` | Revisa el diff en orden (contrato, alcance, prueba, bordes, forma) con severidad, y verifica el feedback antes de aplicarlo | `beacon diff` y `beacon verify` corridos en la sesión |
| `refute` | Un revisor con contexto limpio ataca una decisión no trivial (hasta 3 ciclos); el resultado es una `decision` con sus `rejected` | `beacon record`; el tope de ciclos es prosa |
| `tailor` | Ajusta los packs: propone el cambio a `packs:` de `config.yaml` y no escribe rules | `beacon record` con el sí de la persona y `beacon doctor` |

**Cambios del 2026-11-28:** de nueve a siete. `finish` pasó a `ensure` (la guía ya pedía comprobar antes de terminar), `divide` a `elicit` (partir el trabajo sigue a aclarar lo que falta) y `digest` creció hasta ser `scribe`, que cubre todos los registros. `install` retira las tres antiguas si nadie las editó (`catalog.Superseded`). Las nuevas no se han medido, solo se probó que `elicit` y `locate` se invocan.

**Invocación:** el modelo puede invocar `elicit`, `scribe`, `ensure`, `locate` y `review`. `tailor` y `refute` llevan `disable-model-invocation: true` y solo las invoca la persona: `tailor` cambia la configuración y `refute` lanza un revisor aparte que gasta tokens. Medido (una corrida por caso): `tailor` y `refute`, con `disable-model-invocation`, **no aparecen** en el listado del modelo, así que no gastan contexto, y la persona sí las invoca con `/beacon-tailor` y `/beacon-refute`; las otras siete sí aparecen. El costo de las siete descripciones es bajo: el listado admite hasta 1.536 caracteres por entrada y usa el 1% de la ventana de contexto, y el tope de estas es de unos 120.

## Señales que apuntan a skills

**Hecho (parcial):** `blocked` apunta a `elicit`, `red` a `locate` y `stale` a `refute` (dirigido a la persona). Salen como líneas `skill: ...` en la salida de texto de los comandos con señales, como `skills` en JSON y en el texto del hook de inicio, y solo si la skill está instalada (`anchor.InstalledSkills`). Las demás filas de la tabla no tienen una señal de Beacon que las dispare todavía.

El texto de la skill no se inyecta: solo una línea con su nombre, para no saturar. **Condición de P7:** un mensaje solo nombra una skill si está instalada, y `doctor` lo comprueba. **Sin confirmar:** la documentación no dice que un hook pueda hacer que el modelo invoque una skill por su nombre; el spike de K4 (una corrida por caso) mostró que el texto hizo que el modelo abriera el `SKILL.md`, sin invocar la herramienta `Skill`; K9 lo mide. Los mensajes se redactan como hechos y no como órdenes, y los de `tailor` y `refute` van dirigidos a la persona.

| Señal | Mensaje |
|---|---|
| Pregunta abierta que bloquea trabajo | `/beacon-elicit` |
| Promesa con ejecutor aún sin test | `/beacon-ensure` |
| Promesa `Violated` | `/beacon-locate` |
| Promesas manuales pendientes tras cambiar código | `/beacon-ensure` |
| Cambio de nivel 3 o diff grande | `/beacon-review` |
| `work` grande sin tareas | `/beacon-elicit` |
| Decisión desactualizada (`stale`) | `/beacon-refute` |
| Packs sin binding para el stack | `/beacon-tailor` (lo dice `doctor`) |

## Instalación y experiencia de uso

Se aplica P4: cero comandos que aprender, valor en la primera sesión, ninguna ceremonia.

- **Cero preguntas por defecto:** `beacon install` instala `core`, detecta el stack y sigue. Lo opcional se pide con `--pack git` o `--pack arch`.
- **Quién da el sí:** `packs:` es nivel 3. Una persona que ejecuta `install` en una terminal ya lo da, y se sella a su nombre (`ledger`, Actor); un agente sin terminal recibe el código 2 y pide el sí con `--approve`.
- **Reproducible:** la primera vez, `install` escribe `packs:` explícito (`enabled`, `stacks`, `language`), así que quien clone el repo y ejecute `install` obtiene las mismas rules, aunque el escaneo cambie.
- **Huella:** cada archivo instalado lleva en su encabezado una línea `beacon: <huella>`, los primeros 16 caracteres del SHA-256 del contenido sin esa línea y con saltos LF. Si coincide, nadie lo editó y `install` puede actualizarlo o `--uninstall` borrarlo; si no coincide, o si el archivo no la tiene (por ejemplo, uno propio con el mismo nombre), se conserva y se informa.
- **Se ve antes de hacerse:** `--preview` muestra qué archivos crearía y cómo quedarían; la instalación termina con un resumen de lo instalado y de cómo quitarlo.
- **Se quita por piezas o entero:** `--skip <pieza>`, que se guarda en `packs.skip` (hoy `--skip` solo acepta `hooks` y `reinject`, que valen para esa ejecución), y `--uninstall`, que borra solo lo que nadie editó.
- **Actualizar es volver a instalar:** es idempotente. Lo que la persona editó se conserva y `doctor` avisa de que quedó atrás.
- **Todo visible en `doctor`:** piezas que faltan, desactualizadas, retiradas o editadas (`piece_missing`, `piece_outdated`, `piece_retired`, `piece_edited`) y packs o piezas que no existen (`pack_unknown`, `piece_unknown`). Una señal nombra una skill solo si está instalada.
- **Lo propio no se toca:** lo que no lleva el prefijo `beacon-` queda intacto.
- **Windows:** la huella ignora los saltos de línea, así que CRLF no cuenta como edición. Pero Claude Code podría no leer un encabezado con CRLF (sin confirmar), y la rule cargaría siempre. Por eso `install` agrega a `.gitattributes` las líneas `text eol=lf` de los archivos de los packs, como ya hace con `.beacon/**` (`anchor`).
- **Sin sorpresas:** los hooks nunca fallan la sesión y toda instalación deja una copia de seguridad en `.git/beacon/backups/` (`anchor`, `layout`). Cada bloqueo dice qué hacer (P7).

## Medición

El benchmark de fricción (`survey` 7.6) suma la condición E: C más `core`. La ablación de una pieza se hace con `--skip`. Una rule o skill que no mejore ninguna métrica de proceso, integridad o fricción se borra. **El piloto completo del benchmark aún no se ha corrido** (el piloto parcial corrió 40 sesiones con `haiku`: la línea `skill:` de una promesa en rojo hizo que 2 de 3 sesiones invocaran `beacon-locate` (0 de 3 sin packs), sin diferencias legibles en resultado ni coste; el detalle y los límites están en `PLANNING.md`), así que hasta entonces los packs son una hipótesis (`status`).

## Compilar rules en comprobaciones

Lo que el binario o el CI pueden comprobar no debería quedarse en prosa: el formato de commit (hook `commit-msg` de Snares), el nombre de rama (pre-commit), el largo de línea (ejecutor con un linter) y los imports del dominio (ejecutor). Cada una se vuelve una promesa con ejecutor, y la rule se reduce al juicio. `secure` va con reglas `deny` y hooks. Lo que sigue siendo juicio (el idioma de los mensajes, el diseño) queda como prosa. **Hecho:** las cuatro comprobaciones (commit, rama, largo de línea y dominio de Go) están en Snares y se describen en `snares`; el CI y `secure` quedan pendientes. Las rules en prosa no se acortaron.

## Límites

- Skills y rules son recordatorio, no garantía: la obediencia decae durante la sesión (`survey`, E7 y E8). Las garantías siguen en las capas 1 y 2 de `design`.
- Las compuertas de `refute` (tope de ciclos) y de `locate` (tope de intentos) son prosa y no se pueden comprobar.
- `paths:` en rules es de Claude Code; Cursor tiene su equivalente (sección "Cursor").
- Las rules en prosa siguen ahí aunque Snares compruebe parte de ellas, y el CI aún no corre esas comprobaciones.
- Sin piloto completo no hay prueba de que los packs mejoren resultados; las 40 sesiones del piloto parcial con `haiku` no mostraron ni mejora ni daño legibles.

## Cursor

Además de Claude Code, solo Cursor recibe packs (decidido el 2026-11-28). Las rules de Claude Code son el formato de origen. Cursor recibe cada rule como `.cursor/rules/beacon-<nombre>.mdc` con `description` (el título), `globs` (los `paths:`, separados por comas) y `alwaysApply` (verdadero si la rule no tiene `paths:`). Las skills no se instalan: Cursor las lee de `.claude/skills`. Solo se instala si ya existe `.cursor`, y `--uninstall` lo alcanza aunque la carpeta haya desaparecido. Sin hooks todavía (Fase 6).

**Límites:** el formato `.mdc` sale de resultados de búsqueda y fuentes de terceros, porque las páginas oficiales de Cursor no se pudieron leer (2026-11-28); no se probó en una sesión real de Cursor; `.gitattributes` solo fija LF para `.claude/`; a Cursor no se le puede ocultar `tailor` ni `refute` al modelo.

## Lo aprendido de otras colecciones

Se leyeron 6 de las 20 skills de Superpowers, 3 de las 26 de Osmani y 4 de las de Pocock (el detalle vive en `survey`, sección 8). **Adoptado:** la tabla afirmación a evidencia de `verification-before-completion` (en Beacon la decide el binario: Holds, Attested, Unverified y Violated); el "hard gate" de `brainstorming` (equivale a `blocks`); "tras 3 arreglos fallidos, replantea" de `systematic-debugging` (termina en una `question`); los ciclos acotados de `doubt-driven-development` (con el resultado como `decision` y sus `rejected`); la anatomía común de Osmani con la compuerta como paso central; y verificar el feedback antes de aplicarlo (`review`). **Descartado:** las tablas de racionalizaciones (prosa, débiles solas), el tamaño (las de Superpowers pasan de 1.400 palabras; aquí el tope es 60 líneas) y las skills que Beacon ya cubre con estado (`handoff`, `triage`, `to-spec`, `wayfinder`, `setup`, `finishing-a-development-branch`). Sobre saturar: las descripciones de todas las skills se cargan siempre; hay guías y un paper sin revisar que recomiendan pocas y recortar, pero con 9 descripciones cortas se está lejos del problema y se mide con la condición E.

**Confirmado en la documentación de Claude Code (2026-11-27):** el listado de skills incluye siempre el nombre de todas, cada entrada admite hasta 1.536 caracteres entre `description` y `when_to_use`, y el listado entero usa el 1 % de la ventana (el tope de 140 caracteres de los packs es propio); `SKILL.md` puede referir otros archivos y la guía oficial sugiere menos de 500 líneas; una skill de proyecto se invoca como `/<nombre>` y el prefijo `beacon-` no da problemas; el `paths:` de una rule admite llaves. **No confirmado:** los caracteres que admite el nombre de una skill.

## Fuera de alcance

Un registro o instalador de skills de terceros, un lenguaje de plantillas propio y skills que dupliquen comandos de Beacon.

## Fuentes

- Pocock: <https://www.aihero.dev/skills> y <https://github.com/mattpocock/skills>
- Superpowers: <https://github.com/obra/superpowers>
- Osmani: <https://github.com/addyosmani/agent-skills>
- Anthropic: <https://github.com/anthropics/skills>
- Claude Code: <https://code.claude.com/docs/en/skills.md>, <https://code.claude.com/docs/en/memory.md> y <https://code.claude.com/docs/en/hooks.md>
- Cursor: <https://cursor.com/docs/rules>
- Saturación de skills: <https://developer.microsoft.com/blog/stop-skillmaxxing-save-your-tokens/> y <https://arxiv.org/html/2603.29919>
