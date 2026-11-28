# Design

## Context

El repo solo tiene `LICENSE`, `docs/proyecto/decisiones.md` y `openspec/`. No hay código Go. El diseño de fondo está cerrado en `decisiones.md`, sección 3: qué entra, qué llega con cada pieza y qué se descarta. Este documento solo recoge el cómo. La referencia es la capa 1 de `fde-platform` (rama `demo-walking-skeleton`, commit `e05c563`), adelgazada según esas decisiones.

Entorno: macOS arm64 en el portátil y `ubuntu-24.04` (linux/amd64) en la CI.

**Origen de cada fichero.** Lo que sirve se copia de `e05c563` tal cual y solo se quita lo que decisiones.md descarta. Solo se escribe de cero lo que no existía.

| Fichero | Origen |
|---|---|
| `.editorconfig`, `.gitattributes` | Copia tal cual |
| `.gitignore` | Copia, sin el bloque de OpenTofu |
| `.golangci.yml` | Copia, sin depguard ni build tags (vuelven con su pieza) |
| `Taskfile.yml` | Copia de `check`, `ci`, `test`, `vuln`, `secrets`, `fmt:check`, `lint` y `check:gen`. Cambian `lint` y `fmt:check` (D2) y `setup` (D3). Fuera: `infra:*`, `contract:image`, `db:*`, `run`, `gen` y sqlc/templ de `check:gen` (vuelven con su pieza) |
| `.github/workflows/ci.yml` | Copia del job `check`, sin el paso de Postgres (vuelve con la pieza 2). El job `contract` vuelve con la pieza 3 |
| `.github/dependabot.yml` | Copia de gomod (con el directorio nuevo) y github-actions. docker y compose vuelven con la pieza 3 |
| `tools/go.mod` | Mismas herramientas y versiones, sin sqlc (vuelve con la pieza 4) ni go-modern-guidelines (pieza 5) |
| `internal/devtools/policy` | Copia de `checkToolchain`, `repoRoot`, `trackedFiles` y sus tests. Las reglas de Dockerfile y JS de terceros vuelven con su pieza |
| `tools/golangci-lint/go.mod` | Nuevo (D1) |
| `.githooks/pre-push` | Nuevo, unas líneas de shell (D3) |
| Regla del índice de docs, `AGENTS.md`, `CLAUDE.md` | Nuevos (D4, D8) |

**No se traen:** `setup` (~1.000 líneas), `prepush`, `binaries.json` y el test de `.sh`.

## Goals / Non-Goals

**Goals:**
- Un único punto de verdad: el `Taskfile`. El hook y la CI solo llaman a `task`.
- Cero código propio donde una herramienta o un ajuste de GitHub ya lo resuelve.
- Que lo único que haya que instalar sea Go.

**Non-Goals:**
- Ninguna comprobación sin algo que vigilar hoy: integración, Dockerfile, contrato, sqlc/templ, JS de terceros, E2E y `POR-RELLENAR` llegan con su pieza.
- Proteger `main`, exigir actions por SHA y CodeQL: son ajustes de GitHub que activa Pol.
- `platform/` y su regla de depguard (`platform/` nunca importa `apps/`), que llegan con la pieza 2.

## Decisions

### D1. Tres módulos Go: el principal, `tools/` y `tools/golangci-lint/`

- **El principal** (`github.com/polbarberoart/go-root`) no tiene dependencias en esta change.
- **`tools/go.mod`** fija `task`, `gitleaks` y `govulncheck` con directivas `tool`.
- **`tools/golangci-lint/go.mod`** fija golangci-lint solo. Su documentación pide, si se usa `go tool`, *"a dedicated module"*, para que sus dependencias no cambien las de otra herramienta (decisiones.md, sección 3).

Así `go.sum` hace de checksum y Dependabot (gomod) actualiza los tres directorios.

**Alternativas descartadas:**
- Un solo `tools/go.mod` para todo: va contra la recomendación de aislar golangci-lint.
- `-modfile`: Dependabot solo lee `go.mod`.

### D2. Cómo se ejecutan las herramientas desde la raíz

Cada herramienta necesita su forma:
- **task:** `go -C tools tool task --dir .. <tarea>`.
- **govulncheck:** `-C {{.ROOT_DIR}}`.
- **gitleaks:** recibe la ruta del repo.
- **golangci-lint** no puede analizar otro módulo desde `tools/golangci-lint/`, así que el `Taskfile` pide la ruta del binario compilado y en caché, y lo ejecuta en la raíz: `"$(go -C tools/golangci-lint tool -n golangci-lint)" run`. Es shell de una línea, conforme al criterio.

`task` está en `tools/`, así que la forma larga sirve en cualquier máquina. Quien quiera la corta (`task check`) instala `task` aparte en la misma versión. No es un requisito.

**Alternativas descartadas:**
- Un `go.work` que una la raíz y el módulo de golangci-lint (el método 2 de su documentación): mezcla las dependencias del espacio de trabajo y deshace el aislamiento.
- Compilar el binario en `./bin/`: es un paso más que mantener, y la caché de Go ya lo guarda.

### D3. Hook de pre-push en shell, versionado

- **`.githooks/pre-push`** son unas líneas de shell que ejecutan `go -C tools tool task --dir .. check` y propagan su código de salida.
- **`task setup`** ejecuta `git config core.hooksPath .githooks`.
- **No vigila `main`:** la protección es del servidor, que además cubre `--no-verify`.
- El fichero se versiona con permiso de ejecución (`git update-index --chmod=+x`).

**Alternativa descartada:** el `prepush` compilado en Go de `fde-platform`, con lectura de las refs. Existía por la prohibición de `.sh` y porque no había protección de `main`; ahora sí la hay.

### D4. Tests de política como funciones puras más un test contra el repo

`internal/devtools/policy` sigue el patrón de `fde-platform`. Cada regla es una función que recibe bytes y devuelve hallazgos, y tiene dos tests:
- uno con fixtures que comprueba el caso que pasa y el que falla;
- otro que aplica la regla al repo real.

Al ser solo tests, entra en `task test` sin tarea propia. Se rescata `checkToolchain`. Lo nuevo es el índice de docs.

**El índice** son los enlaces Markdown relativos de `AGENTS.md`. La regla compara el conjunto de destinos con los `.md` versionados bajo `docs/` (`git ls-files`) en ambas direcciones. No mira el texto, solo los enlaces: en `fde-platform` hubo un test que vigilaba texto de markdown y fue un error.

**Alternativa descartada:** convertir las reglas en librería importable. Se descarta hasta el segundo proyecto (decisiones.md, sección 3).

### D5. Linters

Se rescata `.golangci.yml`: `default: standard` más gosec, nolintlint (con explicación y linter concreto obligatorios), bodyclose, noctx, errorlint, modernize y exhaustive. Sin límite de hallazgos.

Se quitan las reglas de depguard (vuelven con `platform/`) y los build tags `integration` y `contract` (vuelven con sus tests).

### D6. CI

- **Un job:** checkout con `fetch-depth: 0` (gitleaks recorre todo el historial) y `persist-credentials: false`, y después `setup-go` con `go-version` explícita, igual que `toolchain`. En `fde-platform`, `go-version-file` instalaba la versión de la directiva `go` e ignoraba `toolchain`.
- **Variables y permisos:** `GOTOOLCHAIN: local`, `permissions: contents: read`, sin `pull_request_target`, y concurrencia por PR que cancela la ejecución anterior.
- **Paso final:** `go -C tools tool task --dir .. ci`.
- **Actions:** fijadas por SHA, con la versión en un comentario. Las versiones se verifican al implementar.
- **Dependabot:** gomod (`/`, `/tools`, `/tools/golangci-lint`) y github-actions, cada mes, agrupadas y con 30 días de espera.

### D7. Versiones

Go y cada herramienta en la última versión estable que lleve al menos un mes publicada, con la misma espera que Dependabot. Cada versión se verifica en su fuente oficial al implementar y se anota con la fuente y la fecha.

Referencia de `fde-platform`: Go 1.27.4, golangci-lint 2.15.0, task 3.54.0, gitleaks 8.30.1 y govulncheck 1.9.0.

**Excepción: el parche de Go no espera.** Los parches de Go (1.27.x) son correcciones de seguridad y de errores críticos, así que se usa el último. La espera de un mes sí aplica a cada versión menor nueva (1.28).

Versiones verificadas el 28-11-2026:

| Herramienta | Versión | Publicada | Fuente |
|---|---|---|---|
| Go | 1.27.4 | 10-11-2026 | go.dev/doc/devel/release |
| golangci-lint | v2.15.0 | 16-10-2026 | proxy.golang.org (`@v/v2.15.0.info`) |
| task | v3.54.0 | 01-10-2026 | proxy.golang.org |
| gitleaks | v8.30.1 | 21-02-2026 | proxy.golang.org |
| govulncheck (`golang.org/x/vuln`) | v1.9.0 | 11-10-2026 | proxy.golang.org. La v1.10.0 (17-11-2026) aún no lleva un mes publicada |

Coinciden con las de `fde-platform`.

### D8. AGENTS.md y CLAUDE.md mínimos

**`AGENTS.md`** lleva:
- la tabla del índice (*documento · para qué · léelo cuando…*), hoy con una fila: `docs/proyecto/decisiones.md`;
- el criterio de proporcionalidad y las preguntas contra la sobreingeniería;
- el criterio de shell frente a Go;
- cómo ejecutar el gate.

Nada más. El resto llega con la pieza 5.

**`CLAUDE.md`** solo contiene `@AGENTS.md`. Con eso se verifica el pendiente 2 de `decisiones.md` mediante `/memory`.

## Risks / Trade-offs

- **[golangci-lint con `go tool` es una combinación que su equipo no prueba]** → Módulo propio. Si el lint da resultados raros o no compila, se vuelve al binario con ese fallo como motivo (decisiones.md).
- **[`go tool -n` en el `Taskfile` depende de una sustitución de shell]** → `-n` es una opción documentada de `go tool` (*"print the command that would be executed but not execute it"*, `go help tool`, Go 1.27.4). `fde-platform` ya la usaba para govulncheck en modo binario (`docs/soluciones.md`). Probado el 28-11-2026 en macOS en un módulo de prueba: golangci-lint 2.15.0 compilado con go1.27.4 desde `tools/golangci-lint/` analiza el módulo de la raíz, detecta un hallazgo de errorlint y sale con 1, tanto en shell directo como dentro de Task 3.54.0. Falta Linux: se comprueba en la CI de la primera PR.
- **[La primera ejecución compila las herramientas y tarda]** → Las siguientes usan la caché de Go. En la CI, `setup-go` cachea con `cache-dependency-path` de los tres `go.sum`.
- **[El hook depende de que cada clon ejecute `task setup`]** → El hook es una ayuda; la garantía la dan la CI y la protección de `main`.
- **[gitleaks sobre todo el historial crece con el repo]** → Aceptable mientras sea rápido. Se revisa si deja de serlo.

## Migration Plan

No aplica: no hay nada previo en go-root.

Después del merge, Pol activa en GitHub:
1. La protección de `main`, con el check de la CI como obligatorio.
2. *Require actions to be pinned to a full-length commit SHA*.
3. CodeQL *default setup*.
