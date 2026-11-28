# Snares

Git hooks y CI. Es la capa más fuerte: no depende de que el agente coopere (`design`).

## Pre-commit

- Valida el formato y el esquema de los registros (`layout`).
- Compara contra la versión de git y detecta cambios de nivel 3, incluidas las ediciones manuales y las capturas base (`deltas`).
- Corre los checks relacionados con lo que cambió (`pledge`).

**El hook no depende de que Beacon esté instalado:** si `beacon` no está en el `PATH` de quien commitea, el hook no hace nada y el commit sigue. La garantía real es el CI.

## Comprobaciones de las rules de los packs

Con el pack activo y la pieza sin saltar (`packs.enabled`, `packs.skip`), Snares comprueba lo que una rule dice en prosa. Todas miran solo las **líneas añadidas** del cambio (`git diff --cached -U0`), para que el código viejo no bloquee.

| Pack y pieza | Dónde | Qué bloquea |
|---|---|---|
| `git`, `commit` | Hook `commit-msg` (`beacon snares commit-msg <archivo>`) | Un asunto que no sea `tipo(ámbito): texto` con un tipo del vocabulario, fuera de `packs.commit` (40 a 50 por defecto), con mayúscula tras los dos puntos o con punto final. `Merge`, `Revert`, `fixup!`, `squash!` y las líneas `#` no cuentan |
| `git`, `branch` | Pre-commit | Una rama que no sea `<tipo>/<slug>` de dos a cinco palabras y menos de 50 caracteres; `main`, `master`, `develop`, `trunk`, la cabeza suelta y la rama por defecto de `origin/HEAD` pasan |
| `core`, `format` | Pre-commit | Líneas añadidas de más de 80 columnas (tabulador de 4) en los archivos del lenguaje de `stacks` |
| `arch`, `domain` (Go) | Pre-commit | Importar `os`, `io/fs`, `net`, `os/exec`, `log`, `math/rand` o `crypto/rand`, algo que no sea el `kernel` fuera de la biblioteca estándar, etiquetas `json` o `yaml` y `time.Now(` en `internal/domain/` (sin los `_test.go`) |

El hook `commit-msg` lo instala `install` solo con el pack `git` (ejecutable y junto al `pre-commit`, también con `core.hooksPath` o en un worktree), y `--uninstall` lo quita. Si los registros no son válidos, `commit-msg` bloquea igual que el pre-commit. Si solo se configura `commit.min` (o `max`), la otra cota se deduce con una ventana de 10 sobre el mínimo, para que el rango nunca sea imposible. Se leen con `--no-renames` y prefijos fijos, así que un archivo renombrado y editado también se comprueba. `--no-verify` salta todas. **Límites:** quitar `git` de `packs` no retira el hook `commit-msg` ni los `deny` de `git push` y `git pull` (no hacen daño: el hook lee la config, pero los `deny` siguen); el CI no las corre todavía, el límite de columnas es fijo, `domain` es solo de Go y `branch` no admite `phase-<n>`.

## CI

Snares no se ata a una plataforma: el binario trae **un comando genérico, `beacon snares ci`**, que cualquier CI puede correr, y se entrega con **una plantilla de GitHub Actions** (la primera plataforma). Otras plataformas, como GitLab, son otra plantilla y no tocan el binario.

`beacon snares ci` hace, en una sola llamada:

1. **Recalcula los checks desde cero**: es la fuente compartida de verdad (`pledge`).
2. **Usa los `runners` de `config.yaml` de la rama base** hasta que un cambio a los ejecutores esté aprobado. Un PR no puede ejecutar ejecutores que él mismo introduce.
3. **Verifica aprobaciones:** todo cambio de nivel 3 debe traer un `approved.by` humano (`deltas`).
4. **Comenta en el PR** con `beacon diff` clasificado por nivel, que es lo que debe leer el revisor.
5. Falla si hay una promesa en rojo o un nivel 3 sin aprobar.

**El CI necesita el historial.** `beacon diff` compara contra la rama base y `stale` usa fechas, así que no sirve un clon superficial. En GitHub Actions hay que usar `fetch-depth: 0`, porque el checkout por defecto trae solo el último commit; la plantilla ya lo incluye.

### También sobre la fusión

Hay cambios que fusionan limpio en git pero dejan el proyecto roto: una persona renombra una función y otra escribe código nuevo que la llama por el nombre viejo. Un CI que solo comprueba la rama del PR no lo ve; solo lo ve uno que corre sobre **el resultado de la fusión** (`layout`).

- La plantilla de GitHub Actions escucha `pull_request` y también `merge_group`, el evento de la **cola de merge**, para que `beacon snares ci` corra sobre el commit ya fusionado antes de que llegue a la rama principal.
- En ese evento la base de la comparación es la que trae el propio evento, no la punta de la rama del PR.
- La cola de merge es opcional en GitHub: sin ella, el evento no se dispara y la plantilla sigue funcionando para PRs.
- **Verificado el 2026-11-27 en la documentación de GitHub:** el evento se llama `merge_group`, su único tipo es `checks_requested`, `GITHUB_SHA` es el SHA del grupo, y el workflow debe incluir `merge_group` para que los checks requeridos reporten. **Sin confirmar:** los campos del payload (`base_sha`, `base_ref`, `head_sha`) y el formato de `GITHUB_REF` no aparecen en las páginas leídas; `snares ci` cae a `git merge-base` si la base llega vacía.

## Equipos

- **La garantía real es la revisión del PR por una persona.** Quién puede aprobar lo define el hosting: CODEOWNERS o review obligatoria sobre `.beacon/records/capabilities/**` y sobre las capturas base de los ejecutores visuales. El campo `approved` de los registros es un marcado (`deltas`).
- `.gitattributes` marca `.beacon/**` como `linguist-generated` para que GitHub colapse los diffs (`layout`).

## Seguridad

El CI ejecuta código del repo, por eso los ejecutores son pocos, sin shell, con parámetros que no pueden empezar con `-`, y su cambio es de nivel 3 (`pledge`, `deltas`).
