# Proposal

## Why

go-root termina en el **contrato de la imagen probado en local** (`docs/proyecto/decisiones.md`, sección 1), y hoy no hay imagen. Los tests de `platform/` y app-seed ya cubren casi toda la spec `image-contract`, pero no lo que solo ocurre dentro del contenedor:

- Que la imagen compila y lleva todo lo que necesita.
- Que la app escucha en un puerto alcanzable desde fuera del contenedor.
- Que, siendo el PID 1, una segunda señal la termina en el acto.
- Que no corre como root.

Es la pieza 4 del rescate, con el alcance reducido que aprobó Pol el 28-11-2026.

## What Changes

- **`Dockerfile`** y **`.dockerignore`**, copiados de `fde-platform` (`e05c563`) y adaptados a go-root:
  - El `.dockerignore` deja entrar `platform/`; el original, copiado tal cual, no compilaría.
  - Sin `-tags timetzdata`, porque la hora ya va en UTC.
- **Un test de contrato mínimo contra la imagen** en `apps/app-seed/`, con unas 210 líneas de código (más comentarios) en lugar de las ~880 de `fde-platform`. Construye la imagen con `migrate` y `serve` y comprueba:
  - Que el puerto asignado es alcanzable desde fuera.
  - `/healthz`, `/readyz`, `/` y htmx.
  - La salida limpia con un SIGTERM y la salida en el acto con el segundo.
  - Que el usuario de la imagen no es root.
- **Gate:**
  - `task check` construye la imagen y ejecuta el test de contrato.
  - Un test de política exige que la imagen `golang` del `Dockerfile` sea la versión de `toolchain` de `go.mod`.
  - Dependabot vigila las imágenes del `Dockerfile`.
- **`decisiones.md`:**
  - La pieza 4 queda hecha.
  - Distroless entra en la excepción de versiones (aprobado por Pol).
  - Se anota que, al crear el primer proyecto, se decide si el test de contrato sube a `platform/`.

**Lo mínimo que cumple los escenarios:** un `Dockerfile` copiado y un único test de humo contra el contenedor.

**Descartado por excesivo:**
- **Portar el test de contrato de `fde-platform` entero.** Repite desde fuera lo que ya cubren los tests de `platform/`.
- **El modo binario y `contractapp`.** Los tests apuntan a app-seed.
- **El escenario "Sin shell".** Ya lo garantiza la imagen distroless.
- **El test de "FROM sin digest".** Dependabot y la revisión bastan.
- **Un job de CI aparte.**
- **`--network host`.** Solo funciona en Linux y no prueba el puerto desde fuera.
- **Subir el test a `platform/`.** Se decide cuando lo necesite la segunda app (regla de los dos).

## Capabilities

### New Capabilities
<!-- ninguna -->

### Modified Capabilities
- `image-contract`: nuevo requisito "Imagen sin root". Los escenarios "Puerto asignado" y "Segunda señal" pasan a probarse contra la imagen.
- `quality-gate`: nuevos requisitos "Contrato de la imagen en el gate" y "Go del Dockerfile fijado".

## Impact

- **Nuevos:**
  - `Dockerfile`.
  - `.dockerignore`.
  - `apps/app-seed/contract_test.go`, con la etiqueta de build `contract`.
  - Una regla en `internal/devtools/policy`.
- **Cambian:**
  - `Taskfile.yml`, con la tarea `contract` dentro de `check`.
  - `.golangci.yml`, con la etiqueta `contract` añadida a `build-tags`.
  - `.github/dependabot.yml`.
  - `docs/proyecto/decisiones.md`.
- **Sin dependencias de Go nuevas.** Las imágenes base son `golang:1.27.4-trixie` y `gcr.io/distroless/static-debian13:nonroot`, fijadas por digest.
- **`task check` necesita Docker.** Ya lo necesitaba para `db:up`. La primera construcción de la imagen tarda; las siguientes usan la caché de capas.
