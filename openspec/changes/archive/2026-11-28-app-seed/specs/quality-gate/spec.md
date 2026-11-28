# Spec Delta

## MODIFIED Requirements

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

## ADDED Requirements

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
