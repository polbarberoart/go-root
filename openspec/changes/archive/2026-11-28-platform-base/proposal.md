# Proposal

## Why

Cada app de go-root necesita la misma base para cumplir el contrato de la imagen: configuración por entorno, logs JSON, servidor con salud y apagado ordenado, conexión a Postgres y migraciones. En `fde-platform` ya existe, probada, en `internal/platform` (rama `demo-walking-skeleton`, `e05c563`). Esta change la trae como `platform/` para que las apps la importen. Es la pieza 2 del rescate (`docs/proyecto/decisiones.md`, sección 4), con lo acordado con Pol el 28-11-2026.

## What Changes

- **`platform/{config,applog,server,db,migrate,pgtest}`**, copiados de `internal/platform` cambiando solo la ruta de los imports.
- **Se quita** la correlación con la traza (`traceparent` y `trace_id`): sobra en una app monolítica y no hubo ningún fallo que la pidiera (proporcionalidad).
- **Se mantiene** el rol de la app con permisos mínimos tras `migrate` (`DATABASE_APP_ROLE`), opcional.
- **Dos arreglos pendientes de `fde-platform`:**
  - El pool de `/readyz` ignora `pool_min_conns` y `pool_min_idle_conns` de `DATABASE_URL`.
  - Un corte de respuesta (`http.ErrAbortHandler`) se registra con `aborted: true`.
- **Postgres para los tests de integración:**
  - `docker-compose.yml`, con las tareas `db:up`, `db:down` y `test:integration`; esta última entra en `task check`.
  - En la CI, un paso que arranca Postgres.
  - Build tag `integration` en el lint, regla de depguard para que `pgtest` solo se use en tests, y Dependabot para docker-compose.
- **Dependencias nuevas** en el módulo principal: pgx v5.11.0 y goose v3.29.0.
- **`decisiones.md`:** el compose pasa a la pieza 2, se invierten las piezas 3 y 4 (el contrato necesita app-seed) y se marca la pieza 2 como hecha.

## Capabilities

### New Capabilities
- `image-contract`: lo que cumple toda app de go-root sea cual sea la nube (configuración, logs, salud, apagado, migraciones, comprobación del esquema). Esta change aporta los requisitos que implementa `platform/`. Los de la imagen y el test de contrato llegan con su pieza.

### Modified Capabilities

## Impact

- Código nuevo: `platform/` (~1.100 líneas de código y ~2.000 de tests), `docker-compose.yml`.
- Cambian: `go.mod` y `go.sum`, `Taskfile.yml`, `.golangci.yml`, `.github/workflows/ci.yml`, `.github/dependabot.yml` y `docs/proyecto/decisiones.md`.
- En el portátil hace falta Docker con Colima para `task check`, porque `test:integration` necesita Postgres (`task db:up`). Los tests que tocan la BD fallan pidiendo `task db:up`; nunca se saltan en silencio.
