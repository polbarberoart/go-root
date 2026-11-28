-- name: GetFirstUserName :one
-- Nombre del usuario que saluda la página de inicio: el primero creado.
SELECT name FROM users ORDER BY id LIMIT 1;
