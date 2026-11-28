# app-seed

Datos de la app, no normas (las normas están en el `AGENTS.md` raíz).

- **Qué es**: la app plantilla de go-root. Una página que saluda al usuario sintético leído de Postgres y un botón que trae un fragmento con htmx (spec `app-home`). Sus patrones son los que copia cada proyecto nuevo.
- **Dominio**: ninguno.
- **Datos**: solo sintéticos. La tabla `users` tiene un único usuario, "Ada Seed", insertado por la migración `00001`. Es una excepción de la plantilla: en un proyecto real, ese `INSERT` se borra y las migraciones solo llevan esquema y datos de referencia.
- **Roles**: ninguno.
- **Rutas**: `GET /`, `GET /greeting` y `GET /static/htmx-4.0.0.min.js`, más `/healthz` y `/readyz` de `platform/`.
- **En local**: `task db:up`, `task db:migrate` y `task run`, y se abre `http://localhost:8080`.
- **Código generado**: `internal/queries` (sqlc) e `internal/home/*_templ.go` (templ). Se regenera con `task gen`, nunca a mano. `task check` falla si no está al día.
