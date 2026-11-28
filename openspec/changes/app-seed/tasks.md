# Tasks

## 1. Política del JS de terceros y frontera de platform

- [x] 1.1 Copiar a `internal/devtools/policy` las funciones del JS de terceros en `rules_test.go` y `vendored_test.go` (D6). Verificar: `go test ./internal/devtools/policy` en verde. Los tests de tabla cubren los escenarios "Fichero alterado", "Fichero sin manifiesto" y "Manifiesto incompleto", y `TestRepoVendoredFilesMatchChecksum` pasa (todavía no hay `apps/`).
- [x] 1.2 Añadir la regla de depguard `platform-no-apps` y quitar la línea "Llegan con su pieza: depguard" de `.golangci.yml` (D6). Verificar: con un import temporal de `apps/` en `platform/`, `task lint` falla nombrándolo. Sin él, pasa.

## 2. Dependencias y herramientas

- [x] 2.1 Comprobar que el `go.mod` de templ v0.3.1100 no exige un Go mayor que 1.27.4. Añadir templ (`require` y `tool`) y x/net v0.62.0 al `go.mod` raíz, y sqlc v1.31.1 como `tool` en `tools/go.mod` (D5). Verificar: `go tool templ version` y `go -C tools tool sqlc version` dan las versiones fijadas, y `task check:gen` no da salida.

## 3. App: migraciones y consultas

- [x] 3.1 Copiar `db/migrations` (con "Ada Seed" y el comentario de D2), `db/queries` y `sqlc.yaml` en `apps/app-seed/`, y generar `internal/queries` con sqlc. Verificar: `TestMigrationsCreateSyntheticUser` y `TestUsersNameLength` en verde con `task test:integration` (escenarios "BD recién migrada" y "Nombre fuera de rango").

## 4. App: estáticos

- [x] 4.1 Copiar `apps/app-seed/static/` tal cual y comprobar el SHA-256 de `htmx-4.0.0.min.js` contra los dos orígenes de `htmx.json` (D5). Verificar: los dos orígenes dan el SHA del manifiesto, `go test ./apps/app-seed/static` en verde ("Fichero servido" y "Nada más bajo static") y `TestRepoVendoredFilesMatchChecksum` comprueba ya el manifiesto real.

## 5. App: página de inicio

- [x] 5.1 Copiar `internal/home` (`home.go`, `home.templ` y `home_test.go`) con los textos de D2, y generar `home_templ.go`. Verificar: los tests de "Saludo al usuario de la BD", "Botón conectado" y "CSP estricta" en verde con `task test:integration`.
- [x] 5.2 Hora en UTC (D3): primero el test del escenario "Fragmento" con `now` fijado y la hora en UTC (con `export_test.go`), en rojo, y después el cambio en `home.go`. Verificar: el test falla antes, nombrando la hora o la zona, y pasa después. `git grep -n "Europe/Madrid\|timetzdata" apps/` no da resultados.

## 6. App: binario y tareas

- [x] 6.1 Copiar `cmd/server/main.go` y `main_test.go` con `appName = "app-seed"` (D1), y añadir `gen`, `db:migrate`, `run`, y sqlc y templ en `check:gen` al `Taskfile.yml` (D6). Verificar: `go test ./apps/app-seed/cmd/server` en verde. Con `task db:up`, `task db:migrate` y `task run`, `curl -s localhost:8080/` contiene "Hola, Ada Seed", `/greeting` lleva la hora en UTC y `/readyz` da 200.
- [x] 6.2 Comprobar `check:gen`: editar a mano `users.sql.go` y luego `home_templ.go`. Verificar: `task check:gen` falla en cada caso enseñando la diferencia (escenario "Código generado desfasado"). Al deshacerlo, pasa.

## 7. Datos de la app

- [ ] 7.1 Escribir `apps/app-seed/AGENTS.md` y `apps/app-seed/CLAUDE.md` con `@AGENTS.md` (D4). Verificar: las rutas y los comandos que nombra el `AGENTS.md` coinciden con los del código y del `Taskfile.yml`, y no aparecen ni GCP ni IAP.

## 8. Cierre

- [ ] 8.1 Comprobar que cada escenario de `app-home` tiene su comentario `// Escenario: app-home › …` en algún test, y que no queda ninguna referencia a `demo` ni a `fde-platform` en `apps/`. Verificar: `git grep` por escenario y `git grep -n -i "demo\|fde-platform" apps/` sin resultados.
- [ ] 8.2 Actualizar `docs/proyecto/decisiones.md`: pieza 3 hecha, el E2E con chromedp en su propia change justo después, y la hora en UTC. Verificar: `task check` en verde.
- [ ] 8.3 Revisión de código del diff completo de la change (`/code-review`), corrigiendo lo real con el test en rojo primero. Verificar: los hallazgos quedan corregidos o anotados con su motivo.
- [ ] 8.4 `task ci` en verde en local, y PR con la CI en verde. Verificar: checks de la PR.

## Workflow follow-up

- Archivar la change tras la revisión y el merge, que hace Pol.
