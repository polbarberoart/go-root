-- Usuarios de app-seed. El único es sintético y lo saluda la página de
-- inicio (spec app-home). El dato va en la migración como excepción de la
-- app plantilla: en una app de cliente, las migraciones solo llevan esquema
-- y datos de referencia, y este INSERT se borra al empezar el proyecto.

-- +goose Up
CREATE TABLE users (
  id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  name       text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 100),
  created_at timestamptz NOT NULL DEFAULT now()
);

INSERT INTO users (name) VALUES ('Ada Seed');

-- +goose Down
DROP TABLE users;
