# Spec Delta

## ADDED Requirements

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
