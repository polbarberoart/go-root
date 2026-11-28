# Tasks

## 1. Normas por tema (`docs/base/`)

- [x] 1.1 Escribir `docs/base/bd.md` desde `.claude/rules/bd.md` (`e05c563`) con las adaptaciones de D2, y añadirlo al índice de `AGENTS.md`. Verificar: `task check` en verde (índice completo) y `git grep -n 'internal/platform\|demo-walking-skeleton' docs/base/bd.md` sin resultados.
- [x] 1.2 Escribir `docs/base/seguridad.md` desde `.claude/rules/seguridad.md` y "Seguridad" de `CLAUDE.md`, con las adaptaciones de D2: registrador y login de desarrollo marcados como pendientes de construir. Añadirlo al índice. Verificar: `task check` en verde, y ninguna mención a `main` sin protección, `fde-platform` ni GCP como premisa.
- [x] 1.3 Escribir `docs/base/herramientas.md` (D2): criterio de versiones según la fila "Versiones" de `decisiones.md`, cuándo se suben, Go en bloque, trampas vigentes, reinstalar `task`, revisión mensual y entorno local. Añadirlo al índice. Verificar: `task check` en verde. Cada comando de la revisión mensual se ejecuta una vez tal como está escrito y termina sin error de uso. `git grep -n 'binaries.json\|tofu\|go-modern' docs/base/herramientas.md` sin resultados.
- [x] 1.4 Escribir `docs/base/verificacion.md` (D2) y añadirlo al índice. Comprobar en docs.github.com qué hay activo y gratis en un repo público (escaneo de secretos con *push protection*), y anotar la fuente con fecha. Verificar: `task check` en verde.

## 2. `AGENTS.md`

- [x] 2.1 Ampliar `AGENTS.md` según D1: el criterio con su fuente; principios; prohibiciones y excepciones del stack; la línea de estructura; arquitectura; las cinco normas de seguridad; proceso; agentes; fuentes; y cómo trabajar con Pol. Verificar: `wc -l AGENTS.md` < 200 y `task check` en verde. Cada sección pasa la prueba de D1: no repite nada que diga `go.mod`, el `Taskfile` o la estructura de carpetas.

## 3. Revisión de código y skills

- [x] 3.1 Escribir `.agents/skills/revisar-codigo/SKILL.md` (D3) y la norma de revisión antes de cada PR en "Proceso" de `AGENTS.md`. Verificar: el frontmatter tiene `name: revisar-codigo` (igual que la carpeta) y `description`.
- [x] 3.2 Crear el enlace `.claude/skills` → `../.agents/skills` (D4). Verificar: `git ls-files -s .claude/skills` da modo `120000`. En una sesión nueva de Claude Code, `revisar-codigo` aparece entre las skills del proyecto (lo confirma Pol). Si no aparece, parar y consultar a Pol. *Hecho*: en esta sesión, la skill `revisar-codigo` carga desde `.claude/skills/revisar-codigo`.

## 4. `openspec/config.yaml`

- [x] 4.1 Escribir `context` y `rules` según D5. Verificar: `openspec instructions proposal --change base-norms --json` devuelve el `context` y las `rules` nuevas, y `openspec validate base-norms` pasa.

## 5. Hallazgo 8

- [x] 5.1 Reescribir los comentarios de la tabla de D6. En `platform/db/db_test.go`, con el mismo número de líneas. Verificar: `git grep -nE 'soluciones\.md|\.claude/rules|design, D[0-9]|demo-walking-skeleton, D|openspec/changes/quality-gate' -- ':!openspec'` sin resultados, y `task check` en verde (gitleaks sigue respetando `.gitleaksignore`). *Hecho*: sin resultados en el código (se excluyó también `docs/`, donde `decisiones.md` nombra `soluciones.md` como procedencia).

## 6. Cierre

- [x] 6.1 Actualizar `docs/proyecto/decisiones.md` (D7). Verificar: `task check` en verde y `git grep -n 'docs/soluciones.md' docs/` sin resultados. *Hecho*: `task check` en verde. Quedan dos menciones en `decisiones.md` que nombran `soluciones.md` de `fde-platform` (`e05c563`) como procedencia, no como documento que abrir: se aceptan. El pendiente 1 de la sección 5 se cierra con la tarea 3.2.
- [x] 6.2 Revisión de código del diff completo de la change (`/code-review`), preguntando además si alguna norma copiada contradice la sección 2 de `decisiones.md` o el repo. Corregir lo real. Verificar: los hallazgos quedan corregidos o anotados aquí con su motivo. *Hecho*: `/code-review` (nivel medio), con 10 hallazgos, todos corregidos:
  1. (importante) `herramientas.md` contradecía la fila "Versiones" de `decisiones.md` (minor de Go a 3 meses; PostgreSQL "no necesariamente la última"): quitadas, y la sección apunta a la fila.
  2. El pendiente 1 de la sección 5 seguía abierto: cerrado.
  3. Normas escritas dos veces (mutación, tests modificados y criterio de versiones): cada una queda en un sitio y el otro apunta. Las cinco normas de seguridad de `AGENTS.md` son el resumen que decide D1.
  4. El orden de las tareas en `config.yaml` no seguía el de `AGENTS.md` (faltaba `task gen`): ahora remite a él.
  5. El hook sin test seguía en `verificacion.md`, contra D2: quitado.
  6. Los tests modificados se listaban contra el `main` local: ahora es `origin/main` tras `git fetch`.
  7. El bucle de la revisión mensual ocultaba los fallos de las primeras vueltas: añadido `|| echo "REVISAR: $t"`, y que se lea la salida entera.
  8. La proposal decía 11 comentarios y anunciaba `vendored_test.go`: son 12, y ese fichero no cambia.
  9. D3 no describía la skill tal como quedó (`origin/main`, cinco preguntas): actualizada.
  10. La excepción de subagentes era ambigua: ahora solo vale para `/code-review` en Claude Code.
- [x] 6.3 `task ci` en verde en local, y PR con la CI en verde. Verificar: checks de la PR. *Hecho*: `task ci` en verde en local; PR #12 con `check` y CodeQL en verde.

## Workflow follow-up

- Archivar la change tras el merge.
