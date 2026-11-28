# app-home Specification

## Purpose

Página de inicio de app-seed, la app plantilla de go-root: demuestra de punta a punta que la app lee de Postgres, renderiza HTML en el servidor y usa htmx con una CSP estricta.

## Requirements

### Requirement: Saludo al usuario de la BD

`GET /` MUST responder 200 con una página HTML que saluda por su nombre al usuario guardado en la BD. Si no hay ningún usuario, MUST responder 200 con un saludo genérico, sin error. El nombre MUST ir escapado como texto, nunca como HTML.

#### Scenario: Con usuario
- **WHEN** la BD tiene el usuario "Ada Seed" y se pide `GET /`
- **THEN** la respuesta es 200, de tipo `text/html`, y contiene "Hola, Ada Seed"

#### Scenario: Sin usuarios
- **WHEN** la tabla de usuarios está vacía y se pide `GET /`
- **THEN** la respuesta es 200 y contiene un saludo genérico

#### Scenario: Nombre con HTML
- **WHEN** el usuario se llama `<script>alert(1)</script>` y se pide `GET /`
- **THEN** la página muestra el nombre como texto y no contiene la etiqueta `<script>alert(1)</script>` sin escapar

#### Scenario: BD caída
- **WHEN** la BD no responde y se pide `GET /`
- **THEN** la respuesta es 500 con un cuerpo genérico, sin la causa, y la causa queda en el log

### Requirement: Usuario sintético en la migración

Las migraciones de app-seed MUST dejar, sobre una BD vacía, un único usuario sintético llamado "Ada Seed". El nombre de un usuario MUST tener entre 1 y 100 caracteres, y la BD MUST rechazar cualquier otro.

#### Scenario: BD recién migrada
- **WHEN** se aplican las migraciones sobre una BD vacía
- **THEN** la tabla de usuarios tiene una sola fila, "Ada Seed"

#### Scenario: Nombre fuera de rango
- **WHEN** se inserta un usuario con el nombre vacío o de 101 caracteres
- **THEN** la BD lo rechaza con una violación de la restricción; con 1 o con 100 caracteres, lo acepta

### Requirement: Fragmento con htmx

La página MUST tener un botón que, con htmx, pide `GET /greeting` y muestra la respuesta en la página sin recargarla. `GET /greeting` MUST responder 200 con un fragmento HTML, sin `<html>` ni `<head>`, que dice la hora del servidor en UTC.

#### Scenario: Fragmento
- **WHEN** se pide `GET /greeting`
- **THEN** la respuesta es 200, de tipo `text/html`, es un fragmento sin `<html>` y lleva la hora del servidor en UTC

#### Scenario: Botón conectado
- **WHEN** se pide `GET /`
- **THEN** la página carga htmx desde la propia app y tiene un elemento que pide `/greeting` con htmx

### Requirement: htmx servido por la app con su versión fijada

La app MUST servir htmx desde su propio origen, sin CDN, con caché inmutable, y el fichero servido MUST ser el fijado en el repo. Bajo `/static/` MUST NOT servir nada más.

#### Scenario: Fichero servido
- **WHEN** se pide la ruta de htmx que carga la página
- **THEN** la respuesta es 200, de tipo JavaScript, con caché inmutable, y su contenido es el del fichero fijado

#### Scenario: Nada más bajo static
- **WHEN** se pide `/static/`, el manifiesto de htmx o cualquier otro fichero bajo `/static/`
- **THEN** la respuesta es 404

### Requirement: CSP estricta

Las respuestas HTML de app-seed MUST llevar una cabecera `Content-Security-Policy` que solo permite scripts, estilos y peticiones al propio origen, sin `unsafe-inline` ni `unsafe-eval`, y que prohíbe que otra web la meta en un marco.

#### Scenario: Cabecera en la página
- **WHEN** se pide `GET /`
- **THEN** la respuesta lleva `Content-Security-Policy` con `script-src 'self'` y `frame-ancestors 'none'`, y sin `unsafe-inline` ni `unsafe-eval`

#### Scenario: Cabecera en el fragmento
- **WHEN** se pide `GET /greeting`
- **THEN** la respuesta lleva la misma `Content-Security-Policy`

### Requirement: Cabeceras básicas

Toda respuesta de las rutas de app-seed MUST llevar `X-Content-Type-Options: nosniff` y `Referrer-Policy: no-referrer`, también las de error.

#### Scenario: Cualquier respuesta de la app
- **WHEN** se pide una ruta de app-seed, exista o no
- **THEN** la respuesta lleva `X-Content-Type-Options: nosniff` y `Referrer-Policy: no-referrer`
