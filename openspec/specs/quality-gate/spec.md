# quality-gate Specification

## Purpose

Decide, sin depender del agente, si un cambio puede entrar en el repo: la misma comprobación en el portátil, antes de cada push y en la CI de cada PR.

## Requirements

### Requirement: Gate local

`task check` MUST ejecutar, y fallar si falla cualquiera: comprobación de formato, linters, tests, búsqueda de vulnerabilidades conocidas en el código alcanzable, búsqueda de secretos en todo el historial de git, comprobación de que cada `go.mod` está ordenado y comprobación de que el código generado está al día.

#### Scenario: Repo limpio
- **WHEN** se ejecuta `task check` en un repo que cumple todas las comprobaciones
- **THEN** termina con código de salida 0

#### Scenario: Formato incorrecto
- **WHEN** un fichero Go no tiene el formato de gofmt o goimports
- **THEN** `task check` falla y muestra la diferencia

#### Scenario: Secreto en el historial
- **WHEN** un commit del historial contiene un secreto que detecta gitleaks
- **THEN** `task check` falla, nombra el fichero y el commit, y no muestra el valor del secreto

#### Scenario: Módulo sin ordenar
- **WHEN** un `go.mod` del repo no coincide con lo que produciría `go mod tidy`
- **THEN** `task check` falla y muestra la diferencia

#### Scenario: Código generado desfasado
- **WHEN** una consulta SQL o una plantilla cambia y no se regenera su código, o el código generado se edita a mano
- **THEN** `task check` falla y muestra la diferencia

### Requirement: Supresiones justificadas

Toda supresión de un linter en el código MUST nombrar el linter concreto y explicar el motivo; si no, el lint falla.

#### Scenario: Supresión sin motivo
- **WHEN** el código tiene un `//nolint` sin linter concreto o sin explicación
- **THEN** `task check` falla y nombra la línea

### Requirement: Gate de la CI

`task ci` MUST ejecutar lo mismo que `task check` y, además, los tests con el detector de carreras. La CI MUST ejecutar `task ci` en cada PR contra `main`, sin permisos de escritura ni secretos.

#### Scenario: PR con el gate en rojo
- **WHEN** una PR contra `main` tiene un cambio que hace fallar `task ci`
- **THEN** el check de la CI de esa PR queda en rojo

#### Scenario: Carrera de datos
- **WHEN** un test provoca una carrera de datos
- **THEN** `task ci` falla aunque `task check` pase

### Requirement: Gate antes de empujar

Tras `task setup`, cada `git push` MUST ejecutar `task check` y cancelarse si falla.

#### Scenario: Push con el gate en rojo
- **WHEN** se empuja con `task check` en rojo
- **THEN** el push no se realiza y se ve la salida del gate

#### Scenario: Push con el gate en verde
- **WHEN** se empuja con `task check` en verde
- **THEN** el push se realiza

### Requirement: Go fijado

`task check` MUST fallar si la versión de Go con la que se ejecuta no es exactamente la de la directiva `toolchain` de `go.mod`, o si `go.mod` no tiene esa directiva.

#### Scenario: Otro parche de Go
- **WHEN** `task check` se ejecuta con un Go cuya versión difiere de `toolchain`, aunque cumpla la directiva `go`
- **THEN** falla y nombra la versión en uso y la fijada

#### Scenario: Sin directiva toolchain
- **WHEN** `go.mod` no tiene directiva `toolchain`
- **THEN** `task check` falla y lo dice

### Requirement: Índice de docs completo

`task check` MUST fallar si un fichero `.md` bajo `docs/` no aparece enlazado en el índice de `AGENTS.md`, o si el índice enlaza a un fichero que no existe.

#### Scenario: Documento sin indexar
- **WHEN** existe `docs/x.md` y el índice de `AGENTS.md` no lo enlaza
- **THEN** `task check` falla y nombra `docs/x.md`

#### Scenario: Enlace roto
- **WHEN** el índice de `AGENTS.md` enlaza a un fichero que no existe
- **THEN** `task check` falla y nombra el enlace

### Requirement: Herramientas fijadas

Las herramientas del gate MUST ejecutarse en una versión fijada en el repo y verificada por checksum, igual en el portátil y en la CI, sin instalarlas en ningún directorio global. El único requisito previo en la máquina MUST ser Go en la versión de `toolchain`.

#### Scenario: Máquina nueva
- **WHEN** en una máquina con solo Go y git se clona el repo y se ejecuta `task check` (con `go -C tools tool task --dir .. check`)
- **THEN** el gate se ejecuta sin instalar nada más a mano

### Requirement: JS de terceros con checksum

Cada fichero bajo `apps/*/static/` que no sea código Go MUST tener al lado un manifiesto con su versión, dos orígenes de descarga y su SHA-256, y MUST coincidir con ese SHA-256. Si no, `task check` falla.

#### Scenario: Fichero alterado
- **WHEN** un fichero de terceros del repo no coincide con el SHA-256 de su manifiesto
- **THEN** `task check` falla y nombra el fichero

#### Scenario: Fichero sin manifiesto
- **WHEN** un fichero bajo `apps/*/static/` no tiene manifiesto
- **THEN** `task check` falla y nombra el fichero

#### Scenario: Manifiesto incompleto
- **WHEN** un manifiesto no tiene versión, tiene un solo origen, un SHA-256 mal formado o apunta fuera de su carpeta
- **THEN** `task check` falla y nombra el manifiesto

### Requirement: platform no depende de las apps

El código de `platform/` MUST NOT importar ningún paquete de `apps/`. Si lo hace, el lint falla.

#### Scenario: Import de una app
- **WHEN** un paquete de `platform/` importa un paquete de `apps/`
- **THEN** `task check` falla y nombra el import

### Requirement: Contrato de la imagen en el gate

`task check` MUST construir la imagen de app-seed con el `Dockerfile` del repo y pasarle un test de contrato contra el contenedor. Si la imagen no se construye o el contenedor incumple el contrato, `task check` MUST fallar y nombrar lo incumplido.

#### Scenario: Imagen que no compila
- **WHEN** el `Dockerfile` o el `.dockerignore` dejan fuera código que la app necesita
- **THEN** `task check` falla en la construcción de la imagen

#### Scenario: Contenedor que incumple el contrato
- **WHEN** el contenedor no responde en el puerto asignado, no sirve `/healthz`, `/readyz`, `/` o htmx, no sale con código 0 tras SIGTERM o corre como root
- **THEN** `task check` falla y nombra el requisito incumplido

### Requirement: Go del Dockerfile fijado

La imagen `golang` del `Dockerfile` MUST ser exactamente la versión de la directiva `toolchain` de `go.mod`.

#### Scenario: Go desfasado en el Dockerfile
- **WHEN** `go.mod` fija `toolchain go1.27.5` y el `Dockerfile` usa `golang:1.27.4-…`
- **THEN** `task check` falla, nombra la línea del `FROM` y la versión esperada
