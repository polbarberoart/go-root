# Herramientas y versiones

Léelo cuando añadas, subas o fijes una herramienta, una dependencia o una imagen. **La fuente de verdad de cada versión son los ficheros**, no este documento: `go.mod`, `tools/go.mod`, `tools/golangci-lint/go.mod`, `docker-compose.yml`, el `Dockerfile`, `.github/workflows/ci.yml` y los manifiestos de `apps/*/static/`. Aquí está el porqué, el criterio y las trampas.

## Dónde vive cada herramienta y por qué

- **`tools/go.mod`, un módulo propio**, separado del código para que sus dependencias no se mezclen con las de las apps. Las herramientas se ejecutan con `go -C tools tool <nombre>` y, como corren desde `tools/`, reciben rutas absolutas del repo (en el `Taskfile`, `{{.ROOT_DIR}}`). Sin `-modfile`: con él, la raíz del módulo seguía siendo la del repo y su `tidy` resolvía también los imports del código (`fde-platform`, 27-11-2026).
- **golangci-lint, con `go tool`, en otro módulo propio** (`tools/golangci-lint/`). Su documentación lo desaconseja, pero se eligió igualmente; el porqué está en `decisiones.md`, sección 3. Si falla, se vuelve al binario oficial, con el fallo concreto que lo justifique.
- **templ, en el `go.mod` principal**, como librería y como `tool` (`go tool templ`): el código generado importa la librería y el generador tiene que ser **exactamente** la misma versión. Está en 0.x: versión exacta, y su changelog se lee en cada subida.
- **goose, solo como librería**: la usa el subcomando `migrate`. Sin su CLI, que arrastraba unos 50 módulos (drivers de otras BD). Las migraciones se escriben a mano.
- **`task` en el portátil**: se instala una vez, a mano, con la versión de `tools/go.mod`: `go install github.com/go-task/task/v3/cmd/task@<versión>`. **Cuando una PR cambie esa versión, se reinstala.** Se comprueba con `task --version`: el número X.Y.Z tiene que coincidir. La CI no lo instala: usa `go -C tools tool task --dir .. ci`.
- **JS de terceros** (htmx):
  - El fichero va en `apps/<app>/static/`, con la versión en el nombre, y a su lado un manifiesto JSON (`file`, `version`, `sources` y `sha256`).
  - **Se descarga a mano desde dos orígenes** (por ejemplo, la release de GitHub y jsDelivr), y los dos tienen que dar el mismo SHA-256.
  - Lo vigila `TestRepoVendoredFilesMatchChecksum`.
  - No hay programa de descarga: para uno o dos ficheros que se suben como mucho una vez al mes, no evitaba ningún fallo.
- **Imágenes del `Dockerfile` y del compose**: fijadas por etiqueta y **digest del índice multiplataforma**, que sirve para amd64 en la CI y arm64 en el Mac. El digest se obtiene del registro en solo lectura (cabecera `Docker-Content-Digest` del índice).
  - **distroless**: su firma se verifica con cosign al fijar el digest. Se ejecuta una vez y fuera del repo, con el comando del README de distroless: `go run github.com/sigstore/cosign/v3/cmd/cosign@<versión> verify <imagen@digest> --certificate-oidc-issuer https://accounts.google.com --certificate-identity keyless@distroless.iam.gserviceaccount.com`.
  - **`golang:`**: solo compila y no va en la imagen final. Docker no firma así sus imágenes oficiales, así que basta el digest.
- **Docker CLI y Compose de Homebrew**: no se pueden fijar por versión. Se aceptan porque son herramientas locales y nunca entran en una imagen.

## Criterio para elegir versión

Conservador: un conjunto compatible y estable, no lo último de cada cosa. El criterio está en `decisiones.md`, sección 2, fila "Versiones":
- la última estable con al menos un mes publicada, verificada en su fuente oficial y con la fecha anotada;
- **excepción**: los parches de Go, las versiones menores de PostgreSQL y los digests de distroless no esperan, porque solo traen correcciones.

Además:

- **Go**: la última minor si lleva al menos 3 meses publicada (si no, la penúltima), con su último parche. Go da soporte a cada minor hasta que salen dos más nuevas (go.dev/doc/devel/release), y sale una en febrero y otra en agosto.
- **En las 0.x**, la versión exacta.
- **Antes del mes, solo** si la versión nueva corrige una vulnerabilidad o trae algo que necesitamos. Se anota el motivo.
- **Compatibilidad comprobada, no supuesta**: ninguna dependencia ni herramienta exige un Go mayor que el fijado (directiva `go` de su `go.mod`).
- **PostgreSQL**: la mayor que ofrecen como servicio gestionado los principales proveedores, no necesariamente la última. En el compose, la última minor de esa mayor.

## Cuándo se suben

Fijado no es congelado, pero una versión solo cambia por uno de estos motivos, nunca "porque ha salido otra":

1. **govulncheck falla**: se sube al parche que corrige la vulnerabilidad en cuanto aparece, sin esperar el mes.
2. **Dependabot abre una PR** (módulos Go de los tres `go.mod`, actions, la imagen del compose y las del `Dockerfile`), con 30 días de espera.
3. **La revisión mensual** (abajo), para lo que Dependabot no cubre.
4. **Go va a perder el soporte**: se sube de minor antes de que la fijada deje de estar entre las dos soportadas, con `go fix ./...`.

Cada subida va **en su propio commit**, con `task check` en verde.

**Go se sube en bloque**, en el mismo commit:
- la directiva `toolchain` de los tres `go.mod`;
- `go-version` en `.github/workflows/ci.yml`;
- la etiqueta y el digest de `golang:` en el `Dockerfile`.

`GOTOOLCHAIN=local` (en la CI y en la imagen de build) solo impide que Go descargue otro toolchain. **Lo que detecta un desajuste son `TestRepoGoMatchesToolchain` y `TestRepoDockerGoMatchesToolchain`**, dentro de `task check`.

## Revisión mensual de versiones

Se hace la **primera semana de cada mes**. Lo que cubre Dependabot llega como PR; el resto se revisa a mano:

- **Parches de Go.** Dependabot no sube la directiva `toolchain`.
- **JS de terceros**, con dos orígenes y el SHA-256, como arriba.
- **El digest de distroless**, aunque la etiqueta no cambie: Google la reconstruye con los parches de Debian. Se verifica su firma con cosign.
- **Vulnerabilidades de las herramientas**, que `task vuln` no ve porque solo analiza el código del repo. Desde la raíz del repo:

  ```sh
  for t in task gitleaks sqlc govulncheck; do go -C tools tool govulncheck -mode=binary "$(go -C tools tool -n $t)"; done
  go -C tools tool govulncheck -mode=binary "$(go tool -n templ)"
  go -C tools tool govulncheck -mode=binary "$(go -C tools/golangci-lint tool -n golangci-lint)"
  ```

  Lo que tenga corrección en una release se sube en su propio commit. Lo que no la tenga se anota aquí, con la fecha, hasta la revisión siguiente.

  **Pendiente desde el 28-11-2026** (primera ejecución en go-root, durante `base-norms`). templ, govulncheck y golangci-lint salen limpios. Las demás, todas dependencias indirectas de `tools/go.mod`; solo corren en el portátil y en la CI, nunca en la imagen:

  | Herramienta | Vulnerabilidades (dependencia afectada) |
  |---|---|
  | task | GO-2026-6975 y GO-2026-6974 (otel); GO-2026-6866 y GO-2026-6860 (`x/net`); GO-2026-6865 (`klauspost/compress`); GO-2026-5932 (`x/crypto`) |
  | gitleaks | GO-2026-6888 (`brotli`); GO-2026-6865; GO-2026-5932; GO-2025-4020 (`rardecode/v2`) |
  | sqlc | GO-2026-6866 y GO-2026-6860 (`x/net`); GO-2026-6094 (`cel-go`) |

  Sin versión corregida: GO-2026-6974 en `otel` (sí la hay en `otel/sdk` y `otel/trace`) y GO-2026-5932, que solo tiene una pseudo-versión. El resto se sube en una rama `fix/` propia, con el ok de Pol.

## Trampas

- **La primera ejecución de una herramienta de `tools/` la compila** y puede tardar minutos. Cambiar una dependencia del módulo la vuelve a compilar. Con límites de tiempo cortos, parece que se cuelga. (21-11-2026)
- **`go -C tools get -tool` sube dependencias indirectas**: al añadir `task` subieron 16, aunque ninguna herramienta cambió de versión. Y **subir una indirecta puede romper otra herramienta**: `rardecode/v2` v2.2.0 cambió su API, y gitleaks dejó de compilar hasta subir también `mholt/archives`.
  - Las herramientas de `tools/go.mod` comparten un solo grafo de dependencias.
  - Después de añadir o subir una, se compilan todas pidiéndoles la versión (para gitleaks, ver abajo) y se ejecuta `go -C tools mod verify`. (21 y 22-11-2026)
- **`gitleaks version` compilado con `go tool` imprime "version is set by build process"**: la versión la ponen los `ldflags` de su release. Se comprueba en los metadatos del binario: `go version -m "$(go -C tools tool -n gitleaks)"`. (22-11-2026)
- **`GOTOOLCHAIN=local` no hace cumplir `toolchain`**: Go trata la directiva como una preferencia y acepta cualquier versión que cumpla `go`. Lo imponen los tests de política. (22-11-2026)
- **`actions/setup-go` v7.0.0 con `go-version-file: go.mod` instala la versión de la directiva `go`** (1.27.0) e ignora `toolchain`, aunque su README diga lo contrario. Por eso la CI fija `go-version` explícito. (22-11-2026)
- **`go mod init` con Go 1.27.4 escribe `go 1.27.4`**: se corrige con `go mod edit -go=1.27.0 -toolchain=go1.27.4`, para que la directiva `go` sea la minor y el parche lo fije `toolchain`. (21-11-2026)
- **Al añadir una dependencia, `task vuln` antes del commit**: govulncheck mira también lo que arrastra. pgx v5.11.0 pedía un `golang.org/x/text` con dos vulnerabilidades alcanzables, y hubo que fijar una versión corregida a mano. **Al subir pgx, se comprueba que `x/text` no baja.** (23-11-2026)
- **La caché de `go test` no ve lo que se compila en un subproceso**: el test de contrato construye la imagen aparte y podría dar un `ok (cached)` con el código cambiado. Por eso el `Taskfile` pasa `-count=1` a los tests de integración y de contrato, y **una mutación a mano de esos tests también se ejecuta con `-count=1`**. (25-11-2026)
- **En `pull_request`, `github.sha` no es el último commit de la rama**: es el commit de merge de prueba con `main`. Para identificar una versión, el commit fusionado sale del push a `main`. (25-11-2026)
- **htmx 4 es reciente** y el modelo conoce mucho mejor htmx 2. Vigilancia: si un agente escribe htmx 2 por costumbre y hay que corregirlo dos veces, se añade aquí una sección de trampas de htmx 4, contrastada con su documentación. (28-11-2026)
- **PostgreSQL 18 en Azure** es la versión con la que se crean los servidores nuevos y no le falta ninguna extensión que tenga la 17. Su única limitación es `io_method = io_uring` (Microsoft Learn, ms.date 2026-11-19).

## Entorno local

- **Hardware**: MacBook Air M1 (arm64, 8 GB).
- **Docker**: Colima, con 2 CPU y 3 GiB para la VM. Docker Desktop exige macOS 14 o superior desde la 4.49 y es pesado para 8 GB; OrbStack es de pago para trabajo freelance. `~/.docker/config.json` lleva `cliPluginsExtraDirs` para el plugin de Compose de Homebrew.
- **Go**: el oficial, en `/usr/local/go`.
