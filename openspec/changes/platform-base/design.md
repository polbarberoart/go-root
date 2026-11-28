# Design

## Context

`main` tiene la capa 1 (`quality-gate`) y ningún código de app. La fuente es `internal/platform` de `fde-platform` en `e05c563`: 6 paquetes, unas 1.100 líneas de código y 2.000 de tests, sin ninguna referencia a GCP. Las decisiones de alcance (quitar la traza, mantener el rol de la app, incluir los dos arreglos) se tomaron con Pol el 28-11-2026. Ver proposal.md.

**Origen de cada fichero:**

| Fichero | Origen |
|---|---|
| `platform/config/*` | Copia tal cual |
| `platform/applog/*` | Copia, sin `traceparent.go` ni `traceparent_test.go`, y sin `trace_id` en `request.go` ni en `request_test.go`. Cambia `request.go` para `aborted` (D3) |
| `platform/server/*`, `platform/pgtest/*`, `platform/migrate/*` | Copia tal cual |
| `platform/db/*` | Copia. Cambia `OpenProbe` (D4) |
| `docker-compose.yml` | Copia, con la BD llamada `goroot` en vez de `fde` |
| `Taskfile.yml`, `.golangci.yml`, `ci.yml`, `dependabot.yml` | Se añaden los bloques de `fde-platform` que dependen de Postgres (D5, D6) |

## Goals / Non-Goals

**Goals:**
- `platform/` importable por las apps, con todos sus tests en verde, también los de integración contra Postgres.
- Ni una línea reescrita que no lo exija una decisión de esta change.

**Non-Goals:**
- El test de contrato contra la imagen y el `Dockerfile`, que llegan con su pieza (D7).
- La regla de depguard "`platform/` nunca importa `apps/`": todavía no hay `apps/`, llega con app-seed.
- Promesa de compatibilidad: `platform/` es v0.x hasta que lo use un segundo proyecto (decisiones.md, sección 2).

## Decisions

### D1. Copiar y cambiar solo la ruta

Los imports pasan de `github.com/polbarberoart/fde-platform/internal/platform/…` a `github.com/polbarberoart/go-root/platform/…`. También cambia la ruta del `-ldflags -X …/applog.version=` documentada en `applog.go`. Los comentarios `// Escenario: platform-image-contract › …` de los tests pasan a `image-contract`.

Los comentarios que remiten a documentos de `fde-platform` que no existen aquí se dejan tal cual: `.claude/rules/bd.md`, `docs/soluciones.md` y los design D5, D6 y D10. Los documentos llegan con la pieza 5 y entonces se corrigen las referencias. Reescribirlos ahora sería tocar código sin necesidad.

**Alternativa descartada:** módulo propio para `platform/` (`platform/go.mod`). Hoy no hay consumidores fuera del repo. Se decide cuando exista el segundo proyecto.

### D2. Sin correlación con la traza

Se borran `applog/traceparent.go`, `applog/traceparent_test.go` y las líneas de `trace_id` de `request.go` y `request_test.go`. El requisito "Correlación con la traza" no entra en la spec.

Si un proyecto con varios servicios lo necesita, se recupera de `e05c563`.

### D3. `aborted: true` en un corte de respuesta

En la rama de `http.ErrAbortHandler` del middleware, la línea de log de la petición añade `aborted: true`. En el resto de líneas el campo no aparece. `logRequest` recibe el indicador como parámetro.

Es lo que decidió Pol en `fde-platform` (`docs/soluciones.md`, línea 35). El test de pánico existente (`panic_test.go`) se amplía con el escenario "Respuesta cortada".

### D4. El pool de `/readyz` sin mínimos

`OpenProbe` fija `cfg.MinConns = 0` y `cfg.MinIdleConns = 0` además de `MaxConns = 1`. Sin esto, `pool_min_conns` o `pool_min_idle_conns` en `DATABASE_URL` llegan al pool de la sonda: pgx rechaza un mínimo mayor que el máximo, o mantiene conexiones abiertas en reposo que no hacen falta.

Al implementar se verifica en `go doc` de pgx v5.11.0 el nombre exacto de los campos y qué ocurre hoy con esos parámetros. El test se escribe primero, en rojo.

### D5. Postgres para los tests

**`docker-compose.yml`** se copia: `postgres:18.7-trixie` por etiqueta y digest, credenciales de desarrollo públicas, y escucha solo en `127.0.0.1`. El digest y la versión se verifican al implementar con la misma regla de un mes. `pgtest` cambia la BD por defecto a `goroot`.

**Verificado el 28-11-2026:**
- **PostgreSQL 18.7**, publicada el 12-11-2026 (postgresql.org/docs/release/18.7). Lleva menos de un mes, pero se aplica la misma excepción que a los parches de Go (quality-gate, D7): las versiones menores de PostgreSQL solo traen correcciones de errores y de seguridad.
- **El digest** es el de `fde-platform`. Docker Hub lo sigue sirviendo como índice multiplataforma con linux/amd64 y linux/arm64, consultado en registry-1.docker.io. La etiqueta `18.7-trixie` apunta hoy a una reconstrucción posterior (`64c8b0d3…`, 26-11-2026); Dependabot propondrá el refresco cuando lleve un mes.

**Taskfile:**
- `db:up` y `db:down`, copiadas.
- `test:integration`: `go test -tags=integration -count=1 ./...`. Entra en `check` justo después de `test`.

**CI:** un paso `task db:up` antes del gate, copiado. La imagen `ubuntu-24.04` trae Docker y Compose.

**Lint:** `build-tags: [integration]` y la regla de depguard `pgtest-only-in-tests`, copiadas.

**Dependabot:** `docker-compose`.

### D6. Dependencias

Las de `fde-platform`, comprobadas el 28-11-2026 en proxy.golang.org:

| Dependencia | Versión | Publicada | Nota |
|---|---|---|---|
| `github.com/jackc/pgx/v5` | v5.11.0 | 07-09-2026 | La v5.12.0 (31-10-2026) aún no lleva un mes |
| `github.com/pressly/goose/v3` | v3.29.0 | 11-10-2026 | |

Ninguna lleva código de nube. `govulncheck` las revisa en cada `task check`.

### D7. Escenarios que hoy no tienen test

Los tests de los paquetes cubren todos los escenarios de la spec menos dos, que en `fde-platform` solo comprobaba el test de contrato:
- **Apagado ordenado › Segunda señal.** Necesita un proceso real que reciba dos señales.
- **Escucha en PORT › Puerto asignado.** Necesita el binario dentro del contenedor.

Quedan pendientes, con nombre, hasta que llegue el test de contrato. No se escribe un test provisional.

**Orden de las piezas:** el contrato necesita una app, y ya no existe `contractapp`. Así que app-seed (hoy pieza 4) va antes que el contrato de la imagen (hoy pieza 3). Se corrige en `decisiones.md`, junto con que el compose llega en esta pieza.

### D8. `.gitleaksignore` con el primer falso positivo

Las contraseñas inventadas de `TestInvalidURLDoesNotLeak` (db) y `TestUpInvalidURLDoesNotLeak` (migrate) las detecta gitleaks (`generic-api-key`). Son justo los tests que comprueban que una contraseña nunca sale en un error.

Llega `.gitleaksignore`, como estaba previsto (decisiones.md, sección 3), pero con entradas **sin commit** (`fichero:regla:línea`). En `fde-platform` llevaban el SHA del commit, y una fusión con *squash* lo cambia. gitleaks 8.30.1 admite esta forma (`detect/detect.go:712-721`): comprobado el 28-11-2026 con y sin el fichero.

Contrapartida: la entrada vale para esa línea en cualquier commit. Si la línea se mueve, el gate vuelve a fallar, que es el lado seguro.

## Risks / Trade-offs

- **[`task check` necesita Postgres en marcha]** → El test falla pidiendo `task db:up`; nunca se salta. Requiere Colima en el portátil, como en `fde-platform`.
- **[Dos escenarios sin test hasta el contrato]** → Quedan listados en D7 y en `decisiones.md`. El código que los cumple es el de `fde-platform`, que ya pasaba esos tests.
- **[Referencias en comentarios a documentos de `fde-platform`]** → Se resuelven con la pieza 5 (D1).
- **[`platform/` sin consumidor hasta app-seed]** → Sus tests lo ejercitan entero. app-seed es la siguiente pieza.

## Migration Plan

No aplica: no hay código previo.

## Open Questions

- El nombre final de los campos de pgx para D4 se confirma en `go doc` al implementar. No cambia el enfoque.
