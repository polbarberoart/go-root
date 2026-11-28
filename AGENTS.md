# go-root

Base agnóstica para desarrollar apps con Go, templ, htmx y PostgreSQL trabajando con agentes. Qué es y por qué existe: [decisiones](docs/proyecto/decisiones.md), sección 1.

**En español**: textos, documentación y comentarios. Identificadores en inglés.

## Índice de documentos

Todo `.md` de `docs/` está aquí; lo comprueba `TestRepoDocsIndexComplete`.

| Documento | Para qué | Léelo cuando… |
|---|---|---|
| [docs/proyecto/decisiones.md](docs/proyecto/decisiones.md) | Registro de decisiones del proyecto y cómo trabajar con Pol | empieces una sesión, antes de proponer nada |
| [docs/base/bd.md](docs/base/bd.md) | Datos, esquema, migraciones, roles de BD y sus trampas | toques migraciones, queries, `platform/db`, `platform/migrate` o el esquema de una app |
| [docs/base/seguridad.md](docs/base/seguridad.md) | Modelo de amenaza y cómo se cumple cada parte | diseñes o revises algo que toque rutas, autorización, datos personales, secretos, dependencias o lo que llega al navegador |
| [docs/base/herramientas.md](docs/base/herramientas.md) | Dónde vive cada herramienta, criterio de versiones, cuándo se suben, revisión mensual y trampas | añadas, subas o fijes una herramienta, una dependencia o una imagen |
| [docs/base/verificacion.md](docs/base/verificacion.md) | Lo que los tests y el gate no ven, y cómo se compensa | escribas tests, cierres una change o dudes de si algo está cubierto |

## Gate

`task check` (o, sin `task` instalado, `go -C tools tool task --dir .. check`) decide si un cambio entra. `task setup` activa el hook de pre-push, que lo ejecuta antes de cada push. La CI ejecuta `task ci` en cada PR. Nunca se empuja a `main` ni se fusionan PRs: las fusiona Pol.

## Proporcionalidad

La sobreingeniería no es solo de código: también de arquitectura, infraestructura y seguridad. Cada solución parte de lo mínimo que cumple el contexto real del proyecto (usuarios, criticidad de los datos, presupuesto, quién lo mantiene) y cada añadido se justifica. Antes de proponer, responde por escrito:

- ¿Qué escenario falla si no añado esto?
- ¿Hay dos usos reales de esta abstracción?
- ¿Qué fallo ocurrido evita esta herramienta o este proceso?
- ¿Qué riesgo del contexto del proyecto justifica esta pieza de arquitectura, infraestructura o seguridad?

## Shell o Go

Shell para pegamento corto: unas pocas líneas que encadenan comandos (`#!/bin/sh`, POSIX). Go cuando hay lógica que merece tests o que debe comportarse igual en macOS y Linux.
