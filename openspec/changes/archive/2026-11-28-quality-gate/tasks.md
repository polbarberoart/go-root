# Tasks

## 1. Versiones y módulos

- [x] 1.1 Verificar en la fuente oficial la versión de Go y la de cada herramienta (task, gitleaks, govulncheck, golangci-lint) según D7, y anotar fuente y fecha en el design. Verificar: tabla de versiones con fuente y fecha.
- [x] 1.2 Crear `go.mod` principal (`github.com/polbarberoart/go-root`, directivas `go` y `toolchain`), `.editorconfig`, `.gitattributes` y `.gitignore` (el de `fde-platform` sin lo de OpenTofu). Verificar: `go mod tidy -diff` sin salida.
- [x] 1.3 Crear `tools/go.mod` con task, gitleaks y govulncheck como `tool`, y `tools/golangci-lint/go.mod` solo con golangci-lint. Verificar: `go -C tools tool task --version` y `go -C tools/golangci-lint tool golangci-lint version` imprimen las versiones fijadas, y `go -C <dir> mod verify` pasa en ambos.

## 2. Gate local

- [x] 2.1 Crear `.golangci.yml` según D5. Verificar: `golangci-lint config verify` pasa.
- [x] 2.2 Crear `Taskfile.yml` con `check`, `ci`, `test`, `fmt:check`, `lint`, `vuln`, `secrets`, `check:gen` y `setup` según D2 y D3. Verificar: `go -C tools tool task --dir .. check` en verde.
- [x] 2.3 Comprobar que cada paso del gate falla de verdad (escenarios de "Gate local" y "Supresiones justificadas"): un fichero mal formateado, un `//nolint` sin motivo, un `go.mod` desordenado y un secreto inventado en un commit de una rama de prueba que se borra después. Verificar: cada uno pone el gate en rojo con el mensaje esperado, y el gate vuelve a verde al quitarlo.

## 3. Tests de política

- [x] 3.1 Rescatar `checkToolchain` y su test de fixtures, y añadir el test contra el repo, en `internal/devtools/policy`. Verificar: el test pasa con el Go fijado y falla con `GOTOOLCHAIN=go<otro parche>` (escenario "Otro parche de Go").
- [x] 3.2 Añadir la regla del índice de docs (D4) con fixtures para: índice completo, documento sin indexar, enlace roto y enlace fuera de `docs/`. Verificar: `go test ./internal/devtools/policy` pasa y cada fixture da el hallazgo esperado.
- [x] 3.3 Escribir `AGENTS.md` mínimo (D8), con el índice que enlaza `docs/proyecto/decisiones.md`, y `CLAUDE.md` con `@AGENTS.md`. Verificar: el test del índice contra el repo pasa, y `/memory` en Claude Code muestra `AGENTS.md` cargado (pendiente 2 de `decisiones.md`; anotar el resultado).

## 4. Hook de pre-push

- [x] 4.1 Crear `.githooks/pre-push` (D3) con permiso de ejecución versionado y la tarea `setup`. Verificar: tras `task setup`, `git config core.hooksPath` devuelve `.githooks`; un push con el gate en rojo se cancela y uno en verde sale (escenarios de "Gate antes de empujar", probados contra una rama de prueba).

## 5. CI

- [x] 5.1 Crear `.github/workflows/ci.yml` (D6) con las actions fijadas por SHA de 40 caracteres y su versión comentada, verificadas en el repo oficial de cada una. Verificar: la PR de esta change muestra el check en verde.
- [x] 5.2 Crear `.github/dependabot.yml` (gomod en los tres directorios y github-actions). Verificar: GitHub no muestra errores de configuración en *Insights → Dependency graph → Dependabot*. Dependabot solo lee la configuración de la rama por defecto: se comprueba tras el merge.
- [x] 5.3 Comprobar los escenarios de "Gate de la CI": un commit de prueba en la rama de la PR con un fallo provoca el check en rojo, y se revierte. Verificar: el check pasa a rojo y luego a verde.

## 6. Cierre

- [x] 6.1 Actualizar `docs/proyecto/decisiones.md`: lo aplicado en esta change (sección 4, pieza 1) y el resultado de los pendientes verificados. Verificar: `task check` en verde (el índice sigue completo).

## Workflow follow-up

- Pol activa en GitHub la protección de `main` (con el check de la CI como obligatorio), *Require actions to be pinned to a full-length commit SHA* y CodeQL *default setup*.
- Archivar la change tras la revisión y el merge, que hace Pol.
