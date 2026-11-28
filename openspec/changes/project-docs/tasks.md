# Tasks

## 1. El registro de go-root, a `docs/base/`

- [x] 1.1 `git mv docs/proyecto/decisiones.md docs/base/decisiones.md` y actualizar los enlaces de D1. Verificar: `git grep -n 'docs/proyecto/decisiones' -- ':!openspec/changes/archive'` solo da resultados en esta change, y `task check` en verde. *Nota de la revisión*: quedan también tres en `openspec/changes/base-norms/` (proposal y tasks), que es historia y desaparece de esta búsqueda al fusionarse la PR #13, que la archiva. Se aceptan.
- [x] 1.2 Reducirlo a registro según D4, con la fila de la auditoría externa (D6) y el replanteamiento de "Docs del proyecto". Verificar: las filas de la sección 2 antes del cambio (`git show main:docs/proyecto/decisiones.md`) siguen todas, con la de "Docs del proyecto" cambiada y la nueva de "Auditoría externa"; y `task check` en verde.

## 2. Plantillas y skill

- [x] 2.1 Escribir las cinco plantillas de `docs/proyecto/` (D2) y sus filas en el índice de `AGENTS.md`, con la frase de "Proporcionalidad" (D5). Verificar: `task check` en verde (índice completo), `wc -l AGENTS.md` < 200, y `git grep -n 'POR-RELLENAR' -- docs .agents` sin resultados. *Hecho*: `task check` en verde y `AGENTS.md` con 143 líneas. Las únicas menciones a `POR-RELLENAR` están en `docs/base/decisiones.md` y dicen que el test se descarta; no hay marcadores.
- [x] 2.2 Escribir `.agents/skills/iniciar-proyecto/SKILL.md` (D3). Verificar: el frontmatter tiene `name: iniciar-proyecto` y `description`, y la skill aparece en Claude Code a través de `.claude/skills`. *Hecho*: aparece en esta sesión entre las skills disponibles.

## 3. Cierre

- [x] 3.1 Revisión de código del diff completo contra `main` (`/code-review`), corrigiendo lo real o anotando aquí la decisión. Verificar: los hallazgos quedan corregidos o anotados con su motivo. *Hecho*: `/code-review` (nivel medio), con 8 hallazgos, todos corregidos:
  1. (importante) `AGENTS.md` citaba la regla de los dos con un `decisiones.md` sin ruta, que ahora es ambiguo: pasa a `docs/base/decisiones.md`, fila "Piezas".
  2. (importante) La skill decidía entre "inicio" y "actualización" solo mirando `objetivo.md`, y podía dejar sin preguntar las otras plantillas: ahora pregunta toda sección que conserve su pregunta en cursiva.
  3. `AGENTS.md` mandaba rellenar las plantillas también en go-root: limitado a los proyectos.
  4. La fila del registro de la base ya no decía que se lea al decidir algo de sus decisiones abiertas: añadido.
  5. Dos sitios para las excepciones a la base: las de una app van en el design de su change, y `arquitectura.md` solo recoge las de todo el proyecto.
  6. El puntero de la sección 4 a las changes archivadas no valía para las que aún no lo están, y la pieza 6 había perdido la nota de monitorización y premisas de despliegue: corregido.
  7. La skill prohibía proponer tecnología, pero sus plantillas la preguntan, y omitía la columna de alternativas: aclarado.
  8. La comprobación de la 1.1 daba resultados en `base-norms`: anotado como aceptado (ver 1.1).
- [x] 3.2 `task ci` en verde en local, y PR con la CI en verde. Verificar: checks de la PR. *Hecho*: `task ci` en verde en local; PR #15 con `check` y CodeQL en verde.

## Workflow follow-up

- Archivar la change tras el merge.
