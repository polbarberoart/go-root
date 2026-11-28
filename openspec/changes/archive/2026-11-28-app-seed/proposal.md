# Proposal

## Why

go-root necesita una app plantilla. Es lo que copiará cada proyecto nuevo, es el primer consumidor real de `platform/` y le da a la pieza 4 (contrato de la imagen) una app contra la que probar. En `fde-platform` ya existe y está probada: `apps/demo`, fases 1 y 2 de `demo-walking-skeleton` (rama `demo-walking-skeleton`, `e05c563`). Es la pieza 3 del rescate (`docs/proyecto/decisiones.md`, sección 4), con lo acordado con Pol el 28-11-2026.

## What Changes

- **`apps/app-seed/`**, copiada de `apps/demo` cambiando el nombre y los imports:
  - `serve` y `migrate` sobre `platform/`.
  - `GET /` saluda al usuario sintético de Postgres y `GET /greeting` devuelve un fragmento que trae htmx.
  - CSP estricta y htmx servido por la propia app.
- **Textos revisados:** el usuario sintético pasa a "Ada Seed", y el título y los comentarios dejan de hablar de la demo, de GCP y de IAP.
- **La hora del fragmento, en UTC**, no en `Europe/Madrid`. Una base agnóstica no fija una zona, y así se quitan la carga de la zona horaria, su error y la necesidad de `-tags timetzdata` en la imagen.
- **`apps/app-seed/AGENTS.md`** con los datos de la app, más un `CLAUDE.md` que solo lo importa (Claude Code no lee un `AGENTS.md` dentro de una subcarpeta).
- **Gate:**
  - `check:gen` falla si el código de sqlc o de templ no está al día.
  - `task gen`, `task db:migrate` y `task run`.
  - Un test de política comprueba el SHA-256 del JS de terceros.
  - depguard impide que `platform/` importe `apps/`.
- **Dependencias nuevas** (aprobadas por Pol):
  - templ v0.3.1100, como librería y como herramienta, en el `go.mod` raíz.
  - sqlc v1.31.1, como herramienta en `tools/go.mod`.
  - htmx 4.0.0, guardado en el repo con su manifiesto.
  - `golang.org/x/net` v0.62.0, fijada por las vulnerabilidades que trae la versión que arrastra templ.
- **Esquema** (aprobado por Pol): la tabla `users` con un usuario sintético en la migración `00001`.
- **`decisiones.md`:** se marca la pieza 3 como hecha y el E2E con chromedp pasa a su propia change, justo después.

**Lo mínimo que cumple los escenarios:** la app de `fde-platform`, sin nada nuevo.

**Descartado por excesivo:**
- **E2E con chromedp en esta change.** No hay nada que copiar, es una dependencia más y la change dejaría de ser pequeña. Va en la siguiente.
- **Subcomando `seed`.** Añadiría un subcomando al contrato para una sola fila.
- **Subir la CSP a `platform/`.** Llega con el registrador de rutas y el endurecimiento HTTP.

## Capabilities

### New Capabilities
- `app-home`: la página de inicio de app-seed (saludo desde Postgres, fragmento con htmx, htmx servido por la app y CSP estricta). Viene de la spec `demo-home`.

### Modified Capabilities
- `quality-gate`:
  - `task check` también falla si el código generado (sqlc, templ) no está al día.
  - Nuevos requisitos para el JS de terceros con checksum y para la frontera "`platform/` nunca importa `apps/`".

## Impact

- **Código nuevo:** `apps/app-seed/` (~250 líneas de código, ~350 de tests y el código generado), `internal/devtools/policy/vendored_test.go` y las reglas en `rules_test.go`.
- **Cambian:** `go.mod` y `go.sum`, `tools/go.mod` y `tools/go.sum`, `Taskfile.yml`, `.golangci.yml` y `docs/proyecto/decisiones.md`.
- **Sin cambios** en `platform/` ni en la CI: el paso de Postgres y `task ci` ya cubren los tests nuevos.
