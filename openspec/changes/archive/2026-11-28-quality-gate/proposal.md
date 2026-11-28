# Proposal

## Why

go-root no tiene todavía nada que decida si un cambio entra: ni gate local, ni hook, ni CI. Es la pieza central de la base ("la máquina produce, el estándar decide") y va antes que cualquier rescate desde `fde-platform`, porque cada pieza rescatada tiene que entrar con el gate en verde. El diseño está cerrado en `docs/proyecto/decisiones.md`, sección 3 (28-11-2026).

## What Changes

- **`task check`**: formato, lint (golangci-lint), tests, govulncheck, gitleaks sobre todo el historial y `go mod tidy -diff` de cada módulo. **`task ci`**: lo mismo con `-race`.
- **Módulos de herramientas** con `go tool`: `tools/go.mod` (task, gitleaks, govulncheck) y un módulo propio para golangci-lint, aislado como pide su documentación.
- **Hook de pre-push** en shell (`.githooks/pre-push`) que ejecuta `task check`; **`task setup`** lo activa con `git config core.hooksPath .githooks`.
- **Tests de política** en Go, como funciones puras con su test de fixtures y su test contra el repo: Go en uso igual a `toolchain` e índice de docs de `AGENTS.md` completo.
- **CI** en cada PR contra `main`: checkout → setup-go → `task ci`, solo lectura. **Dependabot** de gomod y actions.
- **`AGENTS.md` mínimo** (índice de docs y los criterios de proporcionalidad y de shell frente a Go) y **`CLAUDE.md`** que solo lo importa (`@AGENTS.md`).
- Configuración: `.golangci.yml`, `.editorconfig`, `.gitattributes`, `.gitignore`.
- **Fuera de esta change** (decisiones.md, sección 3): todo lo que llega con su pieza (integración, Dockerfile, contrato, sqlc/templ, JS de terceros, E2E, `POR-RELLENAR` con las plantillas de `docs/proyecto/`) y lo descartado (prohibición de `.sh`, instalador `setup`, `prepush` en Go, test de actions por SHA, medidor de tamaño).
- **Lo activa Pol en GitHub** tras la primera CI en verde, no esta change: protección de `main`, actions fijadas por SHA y CodeQL.

## Capabilities

### New Capabilities
- `quality-gate`: el gate que decide si un cambio entra (`task check` local, hook de pre-push y CI) y las políticas del repo que comprueba.

### Modified Capabilities

## Impact

- Ficheros nuevos en la raíz: `go.mod`, `Taskfile.yml`, `.golangci.yml`, `.editorconfig`, `.gitattributes`, `.gitignore`, `AGENTS.md`, `CLAUDE.md`, `.githooks/pre-push`, `.github/workflows/ci.yml`, `.github/dependabot.yml`.
- Código nuevo: `tools/go.mod`, el módulo de golangci-lint e `internal/devtools/policy`.
- Dependencias nuevas (solo herramientas de desarrollo, en módulos aparte del principal): task, gitleaks, govulncheck y golangci-lint. El módulo principal no tiene dependencias.
- Requisito en el portátil: Go en la versión de `toolchain`. Nada más; el resto se ejecuta con `go tool`.
