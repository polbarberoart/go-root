# Proposal

## Why

La primera revisión de código de go-root (`/code-review` sobre `d39279a..main`, 28-11-2026) encontró, en el código traído de `fde-platform`, tres fallos que van contra lo que la base promete en seguridad y datos, y un log que engaña. Pol decidió corregir los hallazgos 1, 2, 3 y 5 antes de seguir con app-seed. El 4, el 6 y el 7 esperan a un fallo real (proporcionalidad). El 8 va con la pieza 5.

## What Changes

- **1. `config.Secret` con cualquier formato.** Hoy `fmt.Sprintf("%d", s)` imprime el valor real (`{%!d(string=hunter2)}`, comprobado). `Secret` pasa a controlar todos los verbos de `fmt`.
- **2. `checkAppRole` sin huecos.** Además de lo que ya comprueba, rechaza un rol que pueda convertirse en el propietario de una tabla o en el usuario de migrate (pertenencia a esos roles), que pueda crear objetos en el esquema `public`, o que pueda crear esquemas en la BD.
- **3. `pgtest` siempre usa la BD de test.** Quita `dbname` y `database` de la query de `TEST_DATABASE_URL`, que pgx antepone a la ruta.
- **5. Estado real de una respuesta cortada antes de enviarse.** Si el corte (`http.ErrAbortHandler`) llega sin haber escrito nada, la línea de log lleva estado 0 en vez de 200, junto con `aborted: true`.

## Capabilities

### New Capabilities

### Modified Capabilities
- `image-contract`: "Errores sin valores de configuración" (escenario de formatos), "Log de cada petición" (estado de un corte sin respuesta) y "Permisos del rol de la app tras migrate" (roles con DDL indirecto).

## Impact

- Código: `platform/config/secret.go`, `platform/migrate/migrate.go`, `platform/pgtest/pgtest.go` y `platform/applog/request.go`, con sus tests.
- Sin dependencias nuevas.
- Si alguien usa hoy un rol de la app con DDL indirecto, `migrate` pasará a fallar. Es justo lo que se busca. No hay ninguna instalación de go-root en uso.
