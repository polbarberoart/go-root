# go-root

Base agnóstica para desarrollar apps con Go, templ, htmx y PostgreSQL trabajando con agentes. Qué es y por qué existe: [decisiones](docs/proyecto/decisiones.md), sección 1.

**En español**: textos, documentación y comentarios. Identificadores en inglés.

## Índice de documentos

Todo `.md` de `docs/` está aquí; lo comprueba `TestRepoDocsIndexComplete`.

| Documento | Para qué | Léelo cuando… |
|---|---|---|
| [docs/proyecto/decisiones.md](docs/proyecto/decisiones.md) | Registro de decisiones del proyecto y cómo trabajar con Pol | empieces una sesión, antes de proponer nada |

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
