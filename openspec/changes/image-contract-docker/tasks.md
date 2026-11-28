# Tasks

## 1. Política: Go del Dockerfile

- [x] 1.1 Copiar `froms` y `checkDockerGo` a `internal/devtools/policy/rules_test.go` con su test de tabla, y añadir `TestRepoDockerGoMatchesToolchain` (D5). Verificar: el test de tabla cubre "Go desfasado en el Dockerfile" (falla y nombra la línea), y el del repo falla mientras no haya `Dockerfile`, pidiéndolo.

## 2. Imagen

- [x] 2.1 Escribir `Dockerfile` y `.dockerignore` desde `e05c563` con los cambios de D1 y los digests verificados. Verificar: `docker build --build-arg MAIN_PKG=./apps/app-seed/cmd/server -t app-seed:contract .` termina bien, y `TestRepoDockerGoMatchesToolchain` pasa. Con el `.dockerignore` sin `platform/`, la construcción falla (escenario "Imagen que no compila").

## 3. Test de contrato

- [x] 3.1 Escribir `apps/app-seed/contract_test.go` (D2, D3, D4) y añadir `contract` a `build-tags` en `.golangci.yml`. Verificar: `CONTRACT_IMAGE=app-seed:contract go test -tags=contract -count=1 ./apps/app-seed/` en verde. Sin `CONTRACT_IMAGE`, falla con un mensaje.
- [x] 3.2 Forzar cada fallo del escenario "Contenedor que incumple el contrato" y comprobar que el test lo nombra; después deshacerlo. Los fallos son:
  - `USER 0` en el `Dockerfile`.
  - `serve` escuchando en `127.0.0.1`.
  - No registrar `static`.
  - Quitar el `stop()` que deja pasar la segunda señal en `platform/server/run.go`.

## 4. Gate

- [x] 4.1 Añadir `task contract` y llamarla desde `check`, y la entrada `docker` a `.github/dependabot.yml` (D2, D6). Verificar: `task check` en verde en local, con `task db:up` en marcha.

## 5. Cierre

- [x] 5.1 Actualizar `docs/proyecto/decisiones.md` (D7). Verificar: `task check` en verde.
- [x] 5.2 Comprobar que "Puerto asignado", "Segunda señal" y "Usuario" tienen su comentario `// Escenario: image-contract › …`. Verificar: `git grep`.
- [x] 5.3 Revisión de código del diff completo de la change (`/code-review`), corrigiendo lo real con el test en rojo primero. Verificar: los hallazgos quedan corregidos o anotados con su motivo.
- [ ] 5.4 `task ci` en verde en local y PR con la CI en verde, incluida la construcción de la imagen en Linux. Verificar: checks de la PR.
