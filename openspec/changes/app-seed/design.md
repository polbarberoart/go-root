# Design

## Context

`main` ya tiene la capa 1 (`quality-gate`) y `platform/` (`image-contract`), pero ninguna app. La fuente es `apps/demo` de `fde-platform` en `e05c563`: las fases 1 y 2 de `demo-walking-skeleton` y su design (D1 a D5). Las decisiones de esta change las aprobó Pol el 28-11-2026. Ver proposal.md.

**Origen de cada fichero:**

| Fichero | Origen |
|---|---|
| `apps/app-seed/cmd/server/main.go`, `main_test.go` | Copia. Cambian `appName`, los imports y el comentario del paquete (D1) |
| `apps/app-seed/db/migrations/00001_users.sql` | Copia, con "Ada Seed" (D2) |
| `apps/app-seed/db/migrations/embed.go`, `migrations_test.go` | Copia, con "Ada Seed" y el escenario "Usuario sintético en la migración" |
| `apps/app-seed/db/queries/users.sql`, `sqlc.yaml` | Copia tal cual |
| `apps/app-seed/internal/queries/*` | Generado por sqlc (no se copia) |
| `apps/app-seed/internal/home/home.go` | Copia. Cambia la hora (D3) y los comentarios |
| `apps/app-seed/internal/home/home.templ` | Copia. Cambia el título y el texto (D2) |
| `apps/app-seed/internal/home/home_templ.go` | Generado por templ (no se copia) |
| `apps/app-seed/internal/home/home_test.go` | Copia, con "Ada Seed" y la hora en UTC (D3) |
| `apps/app-seed/static/*` | Copia tal cual: `embed.go`, `static_test.go`, `htmx-4.0.0.min.js` y `htmx.json` |
| `apps/app-seed/AGENTS.md`, `CLAUDE.md` | Se reescriben a partir de `apps/demo/CLAUDE.md` (D4) |
| `internal/devtools/policy/vendored_test.go` | Copia tal cual |
| `internal/devtools/policy/rules_test.go` | Se añaden `sha256Hex`, `staticFiles`, `vendoredManifests`, `readVendoredManifest`, `checkVendored` y `unmanifestedVendored`, copiadas |
| `Taskfile.yml`, `.golangci.yml`, `go.mod`, `tools/go.mod` | Se añaden los bloques de `fde-platform` (D5, D6, D7) |

## Goals / Non-Goals

**Goals:**
- Una app que arranca en local (`task db:up`, `task db:migrate`, `task run`) y cumple `app-home` y el contrato de `platform/`.
- Cada línea de código y cada test defendidos por un escenario de `app-home`, `quality-gate` o `image-contract`.

**Non-Goals:**
- E2E con chromedp: tiene su propia change, justo después.
- `Dockerfile` y test de contrato: pieza 4.
- Corregir las referencias a documentos de `fde-platform` en los comentarios de `platform/`: pieza 5 (hallazgo 8). En el código nuevo de la app no se copian: se quitan o se apunta a esta change.

## Decisions

### D1. Copiar y cambiar solo nombre, imports y textos

- **Imports**: `github.com/polbarberoart/fde-platform/apps/demo/…` pasa a `github.com/polbarberoart/go-root/apps/app-seed/…`, e `…/internal/platform/…` pasa a `…/go-root/platform/…`.
- **`appName = "app-seed"`**: es el campo `app` de los logs y el texto de uso (`uso: app-seed <subcomando>`).
- **Comentarios de escenario**: `// Escenario: demo-home › …` pasa a `app-home`, y `platform-image-contract` pasa a `image-contract`.
- **Sin estructura nueva**. Se mantiene la de D1 de `demo-walking-skeleton`:
  - `internal/queries` para sqlc, porque es el esquema de toda la app.
  - `ServeMux` con patrones con método.
  - Ni registrador ni `task db:new`.

**Descartado**: llamar a la carpeta `apps/seed`. El nombre `app-seed` es el que fija `decisiones.md`, y el guion es válido en una ruta de import.

### D2. Textos

- **Usuario sintético**: "Ada Seed".
- **Título de la página**: "app-seed".
- **Párrafo**: el mismo ("Esta página la ha generado el servidor con un dato de Postgres.").
- **El comentario de la migración** deja de citar la demo: el dato va en la migración como excepción de la app plantilla, y en una app de cliente las migraciones solo llevan esquema y datos de referencia.

### D3. Hora del fragmento en UTC

Se quitan `loc`, `time.LoadLocation` y su error. `New` deja de devolver `error` y el fragmento usa `h.now().UTC().Format("15:04:05")` con el texto "… a las 15:04:05 UTC".

`/greeting` no tenía test de la hora. El escenario "Fragmento" pide ahora la hora en UTC, así que el test fija `now` y comprueba el texto. Como `now` es un campo sin exportar y los tests de `home` son de caja negra (`home_test`), se añade un `export_test.go` con un setter para los tests.

**Descartado**:
- **La hora local del proceso.** Depende de `TZ` y de la imagen: en una imagen `scratch`, sin base de zonas, siempre es UTC, así que diría una cosa en el portátil y otra en el despliegue.
- **Mantener `Europe/Madrid`.** Fija una zona en una base agnóstica y obliga a compilar la imagen con `-tags timetzdata`.

### D4. `AGENTS.md` de la app y `CLAUDE.md` que lo importa

- **`apps/app-seed/AGENTS.md`** lleva los datos de la app, no normas: qué es, dominio (ninguno), datos (solo sintéticos), roles (ninguno), rutas, cómo arrancarla en local y qué código es generado.
- **Sin despliegue, GCP ni IAP.**
- **`apps/app-seed/CLAUDE.md`** solo contiene `@AGENTS.md`, el mismo patrón que la raíz.
- pi y Antigravity leen `AGENTS.md` (decisiones.md, sección 5).

**El índice de documentos no cambia**: `TestRepoDocsIndexComplete` solo mira `docs/`.

### D5. Dependencias

Comprobadas el 28-11-2026: las releases de GitHub para templ, sqlc y htmx, y proxy.golang.org para x/net.

| Dependencia | Versión | Publicada | Dónde | Notas |
|---|---|---|---|---|
| templ | v0.3.1100 | 26-10-2026 | `go.mod` raíz, como `require` y como `tool` | v0.3.1118 (12-11) no cumple el mes. Librería y generador en la misma versión, porque el código generado la importa |
| sqlc | v1.31.1 | 22-04-2026 | `tools/go.mod`, como `tool` | La última |
| htmx | 4.0.0 | 28-08-2026 | `apps/app-seed/static/` | 4.0.1 (01-11) y 4.0.2 (18-11) no cumplen el mes. Se copia el fichero de `fde-platform` y se comprueba su SHA-256 contra los dos orígenes del manifiesto |
| `golang.org/x/net` | v0.62.0 | 27-10-2026 | `go.mod` raíz (indirecta) | Con la v0.61.0 que trae templ, govulncheck daba GO-2026-6866 y GO-2026-6860 sobre la CLI de templ (D2 de `demo-walking-skeleton`). v0.63.0 (17-11) no cumple el mes |

Antes de fijar templ se comprueba que su `go.mod` no exige un Go mayor que 1.27.4. govulncheck tiene que seguir sin hallazgos.

Dependabot ya cubre `/` y `/tools`. htmx se sube a mano.

### D6. Gate

**`Taskfile.yml`:**
- **`check:gen`** añade `sqlc diff` de `apps/app-seed/sqlc.yaml` y, para templ, que no tiene modo diff, `templ generate -path apps` seguido de `git diff --exit-code -- 'apps/**/*_templ.go'`.
- **`gen`** ejecuta los dos generadores.
- **`db:migrate` y `run`** arrancan app-seed contra el compose con `APP_ENV=local` y `DATABASE_URL=postgres://dev:dev@127.0.0.1:5432/goroot?sslmode=disable`. Son las credenciales de desarrollo públicas, que ya están en `pgtest`.

**`.golangci.yml`:**
- La regla `platform-no-apps` de depguard (`files: "**/platform/**"`, `deny: github.com/polbarberoart/go-root/apps/`).
- Se quita la línea "Llegan con su pieza: depguard (…)".

**Política del JS de terceros:**
- Se copia de `fde-platform` (D3 de `demo-walking-skeleton`): funciones puras sobre `fs.FS` en `rules_test.go`, más los tests de tabla y el test contra el repo real.
- El paquete solo tiene tests, así que entra en `task test`.

**Sin cambios en la CI**: `task ci` ya incluye `check:gen`, y el paso de Postgres ya existe.

### D7. Código generado, versionado

`internal/queries/*.go` y `*_templ.go` se versionan, para que la imagen (pieza 4) se construya sin sqlc ni templ. Se generan con `task gen` y nunca se editan a mano. Lo vigila `check:gen`.

golangci-lint ya excluye el código generado por defecto (`generated: lax`). Se comprueba al implementar con `task lint`.

## Risks / Trade-offs

- **[El indicador de htmx 4 y `style-src 'self'`]** No se ha verificado en un navegador. → Lo comprobará el E2E con chromedp en la siguiente change. Si hay un error de CSP, se desactiva el indicador en la config de htmx en vez de relajar la CSP (D4 de `demo-walking-skeleton`).
- **[`templ generate` reescribe todos los `*_templ.go`]** El paso de `check:gen` modifica el árbol de trabajo si algo cambia. → Es lo que se busca: falla y enseña la diferencia. El mismo diseño funcionó en `fde-platform`.
- **[x/net fijada a mano]** Puede quedarse atrás. → La sube Dependabot (gomod en `/`). govulncheck avisa si aparece una vulnerabilidad.
- **[El usuario sintético en la migración]** Una app de cliente lo copiaría al partir de app-seed. → El comentario de la migración y el `AGENTS.md` de la app lo marcan como excepción de la plantilla, que se borra al empezar un proyecto.

## Revisión de código (28-11-2026)

`/code-review` sobre `main...feat/app-seed` dio 5 hallazgos.

**Corregido:**
- **1. Ficheros ocultos en `apps/*/static/`.** Un `.DS_Store` de Finder hacía fallar `task check` y el pre-push en el portátil, mientras la CI pasaba. `staticFiles` ignora ahora los ficheros ocultos. Test en rojo primero, en `TestUnmanifestedVendored`.

**En espera, sin un fallo ocurrido (proporcionalidad):**
- **2. El glob `**/platform/**` de depguard se compara con la ruta absoluta.** Solo fallaría si el repo se clona bajo una carpeta llamada `platform`. Hoy no pasa en el portátil ni en la CI.
- **3. `check:gen` no ve un `*_templ.go` sin versionar ni uno huérfano.** Si falta uno nuevo, la compilación falla en la CI, así que eso ya está cubierto. Uno huérfano es código muerto que compila.
- **4. Nada ata la `version` del manifiesto al nombre del fichero.** Una subida de htmx que no renombre el fichero serviría la versión nueva con caché inmutable. Se sube a mano, como mucho una vez al mes, y la versión va en el nombre por norma (D5).
- **5. El nombre de htmx se escribe en `HTMX`, en `//go:embed` y en `htmx.json`.** Si se desincronizan, fallan la compilación, `TestServesHTMX` o el test del checksum.
