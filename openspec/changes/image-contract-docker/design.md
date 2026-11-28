# Design

## Context

`platform/` y app-seed ya cumplen la spec `image-contract`, y sus tests cubren 33 de los 35 escenarios. No hay `Dockerfile`. La fuente es `fde-platform` en `e05c563`. Ver proposal.md. Las decisiones de esta change las aprobó Pol el 28-11-2026: alcance reducido, contrato dentro de `task check` (opción a), test en app-seed y distroless en la excepción de versiones.

**Origen de cada fichero:**

| Fichero | Origen |
|---|---|
| `Dockerfile` | Copia adaptada (D1) |
| `.dockerignore` | Copia; la lista de lo que entra cambia `internal/` por `platform/` (D1) |
| `apps/app-seed/contract_test.go` | Nuevo. Toma de `internal/devtools/contract/target_test.go` las ideas de `launch` y la espera a `/healthz`, reducidas a lo que usa; la salida va a un `bytes.Buffer`, que solo se lee cuando `docker run` ha terminado (D2, D3, D4) |
| `internal/devtools/policy/rules_test.go`, `policy_test.go` | Se añaden `froms` y `checkDockerGo`, copiadas, con su test (D5) |
| `Taskfile.yml`, `.golangci.yml`, `.github/dependabot.yml` | Bloques nuevos (D2, D6) |

## Goals / Non-Goals

**Goals:**
- `task check` construye la imagen y la prueba igual en macOS (Colima) y en Linux (CI).
- Cada comprobación del test responde a un fallo que solo se ve en el contenedor.

**Non-Goals:**
- Volver a probar contra la imagen los escenarios que ya cubren `platform/` y app-seed.
- Publicar la imagen en un registro: el despliegue es de cada proyecto.

## Decisions

### D1. Dockerfile copiado con tres cambios

- **Sin `-tags timetzdata`**: la hora va en UTC (D3 de app-seed).
- **`-X github.com/polbarberoart/go-root/platform/applog.version=${VERSION}`.**
- **El comentario de cabecera** deja de decir "solo en la CI". Se construye en local con `task contract`.

Se mantienen `ARG MAIN_PKG` (obligatorio), `CGO_ENABLED=0`, `GOTOOLCHAIN=local`, `-trimpath`, distroless `nonroot` con `USER 65532:65532`, `ENTRYPOINT ["/app"]` y `CMD ["serve"]`.

**Imágenes base** (verificadas el 28-11-2026):

| Imagen | Digest | Fuente |
|---|---|---|
| `golang:1.27.4-trixie` | `sha256:430985542100…`, publicada el 24-11-2026 | API de Docker Hub. Es un parche de Go, que no espera el mes |
| `gcr.io/distroless/static-debian13:nonroot` | `sha256:8ce6dd87e982…`, publicada el 22-11-2026 | Registro de gcr.io (`tags/list`). Excepción aprobada por Pol: solo trae parches de seguridad de Debian |

### D2. Un test, etiqueta `contract`, dentro de `check`

- **`apps/app-seed/contract_test.go`** con `//go:build contract`, en el paquete `appseed_test`. Solo hay test en esa carpeta.
- **`task contract`:**
  - Ejecuta `docker build --build-arg MAIN_PKG=./apps/app-seed/cmd/server -t app-seed:contract .`.
  - Después ejecuta `go test -tags=contract -count=1 ./apps/app-seed/` con `CONTRACT_IMAGE=app-seed:contract`.
  - `check` la llama al final.
- **Si falta `CONTRACT_IMAGE`, el test falla con un mensaje.** Nunca se salta en silencio.
- **`.golangci.yml`** añade `contract` a `build-tags`.

**Descartado:**
- **Que el test construya la imagen él mismo.** El `docker build` en el Taskfile se ve y se repite a mano.
- **Meterlo en `test:integration`.** Obligaría a construir la imagen para cualquier test de BD.

### D3. Red: el contenedor se une a la red del compose

El contenedor llega a Postgres por la red del compose, como `db:5432`. El test busca esa red a partir del contenedor de `docker compose ps -q db`, para no depender del nombre de la carpeta del repo. La BD la crea `pgtest` desde fuera; el test cambia el host de su URL (`127.0.0.1:5432` → `db:5432`).

El puerto se publica con `-p 127.0.0.1::18080` y `PORT=18080`, y el test lee el puerto del host con `docker port`. Si la app escuchara solo en el `127.0.0.1` del contenedor, no respondería: esto prueba "Puerto asignado".

**Descartado:** `--network host`, porque solo funciona en Linux y no prueba el puerto desde fuera. También `host.docker.internal`, porque Postgres solo escucha en el `127.0.0.1` del host.

### D4. Qué comprueba el test

Un `TestImageContract` con subtests en orden:

1. **Usuario**: `docker image inspect` no da root ni 0.
2. **`migrate`**: en el contenedor, sale con código 0.
3. **`serve`**: con `SHUTDOWN_DELAY=200ms`, espera a `/healthz`. Después:
   - `/readyz` es 200.
   - `/` es 200 y contiene "Hola, Ada Seed".
   - La ruta de htmx que lleva la página es 200.
4. **SIGTERM**: con `docker kill --signal SIGTERM`, `docker run` termina con código 0.
5. **Segunda señal**: otro `serve` con `SHUTDOWN_DELAY=10s`. Con dos SIGTERM, termina en menos de 2 s y con código distinto de 0.

Cada fallo nombra el requisito entre corchetes, como en `fde-platform`. Los contenedores se lanzan con `--rm` y un nombre propio, y el `Cleanup` ejecuta `docker rm -f`.

### D5. Política: Go del Dockerfile

Se copian `froms` y `checkDockerGo` de `fde-platform` como funciones puras, con su test de tabla. `TestRepoDockerGoMatchesToolchain` las aplica al `Dockerfile` del repo.

**Descartado:** `unpinnedFroms`, el "FROM sin digest". Lo vigilan Dependabot y la revisión.

### D6. Dependabot de docker

Una entrada `docker` en `/`, mensual, con un cooldown de 30 días y agrupada, como las demás. Con la excepción de distroless, las subidas de digest a mano antes del mes están permitidas.

### D7. decisiones.md

- La pieza 4 queda hecha.
- La fila "Versiones" añade distroless a la excepción.
- La sección 3 tacha "Dockerfile por digest", que pasa a descartado (D5).
- **Pendiente nuevo:** al crear el primer proyecto, decidir si el test de contrato sube a `platform/` (librería) o se queda como receta.

## Risks / Trade-offs

- **[`task check` más lento, sobre todo la primera vez]** → La caché de capas: `go.mod` y `go.sum` van primero. Si molesta en el pre-push, se vuelve a hablar de la opción (b) con el tiempo medido.
- **[Colima publica los puertos de otra forma que Docker en Linux]** → `-p 127.0.0.1::18080` funciona en los dos. Se comprueba en local y en la CI antes de cerrar.
- **[Arquitectura: arm64 en el Mac, amd64 en la CI]** → Los digests son de índices multiplataforma.
- **[La red del compose no existe si no se ha ejecutado `db:up`]** → El test falla pidiendo `task db:up`, como `pgtest`.
