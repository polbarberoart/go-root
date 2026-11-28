# Tasks

## 1. Postgres para los tests

- [ ] 1.1 Verificar la versión y el digest de `postgres:18.x-trixie` (regla de un mes, D5) y copiar `docker-compose.yml` con la BD `goroot`. Verificar: `task db:up` deja el contenedor *healthy* y `pg_isready` responde.
- [x] 1.2 Añadir al `Taskfile` `db:up`, `db:down` y `test:integration` (en `check`, después de `test`), y al `.golangci.yml` el build tag `integration`. Verificar: `task check` en verde (aún sin tests de integración).

## 2. platform/ sin BD

- [x] 2.1 Copiar `platform/config` (D1). Verificar: `go test ./platform/config` en verde y `task lint` sin hallazgos.
- [x] 2.2 Copiar `platform/applog` sin la traza (D2). Verificar: `go test ./platform/applog` en verde y `git grep -i traceparent` sin resultados.
- [x] 2.3 Añadir `aborted: true` (D3) con el escenario "Respuesta cortada" en el test de pánico, escrito primero en rojo. Verificar: el test falla antes del cambio y pasa después.
- [x] 2.4 Copiar `platform/server` (D1). Verificar: `go test -race ./platform/server` en verde.

## 3. platform/ con BD

- [ ] 3.1 Añadir pgx v5.11.0 y goose v3.29.0 al `go.mod` (D6) y copiar `platform/pgtest` con la BD `goroot`, más la regla de depguard `pgtest-only-in-tests`. Verificar: `task test:integration` pasa los tests de `pgtest`, y `go mod tidy -diff` no da salida.
- [ ] 3.2 Copiar `platform/db` (D1). Verificar: los tests de `db` pasan en `test:integration`.
- [ ] 3.3 Arreglar `OpenProbe` (D4): confirmar los campos con `go doc` de pgx v5.11.0, escribir primero en rojo el test del escenario "Mínimo de conexiones en DATABASE_URL" y luego el cambio. Verificar: el test falla antes y pasa después.
- [ ] 3.4 Copiar `platform/migrate`, incluido `approle_test.go` (D1). Verificar: `task test:integration` en verde con los escenarios de "Subcomando migrate", "Un solo migrate a la vez", "Fin de un proceso" y "Permisos del rol de la app tras migrate".

## 4. CI y Dependabot

- [ ] 4.1 Añadir el paso `task db:up` a la CI y `docker-compose` a Dependabot (D5). Verificar: la PR muestra `check` en verde con los tests de integración en el log.

## 5. Cierre

- [ ] 5.1 Comprobar que cada escenario de la spec tiene su comentario `// Escenario: image-contract › …` en algún test, salvo los dos de D7. Verificar: `git grep` por escenario, con la lista de D7 como única diferencia.
- [ ] 5.2 Actualizar `docs/proyecto/decisiones.md`: pieza 2 hecha, compose en la pieza 2, piezas 3 y 4 invertidas, y los dos escenarios pendientes del contrato. Verificar: `task check` en verde.

## Workflow follow-up

- Archivar la change tras la revisión y el merge, que hace Pol.
