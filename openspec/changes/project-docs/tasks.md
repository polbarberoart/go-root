# Tasks

## 1. El registro de go-root, a `docs/base/`

- [x] 1.1 `git mv docs/proyecto/decisiones.md docs/base/decisiones.md` y actualizar los enlaces de D1. Verificar: `git grep -n 'docs/proyecto/decisiones' -- ':!openspec/changes/archive'` solo da resultados en esta change, y `task check` en verde.
- [x] 1.2 Reducirlo a registro según D4, con la fila de la auditoría externa (D6) y el replanteamiento de "Docs del proyecto". Verificar: las filas de la sección 2 antes del cambio (`git show main:docs/proyecto/decisiones.md`) siguen todas, con la de "Docs del proyecto" cambiada y la nueva de "Auditoría externa"; y `task check` en verde.

## 2. Plantillas y skill

- [x] 2.1 Escribir las cinco plantillas de `docs/proyecto/` (D2) y sus filas en el índice de `AGENTS.md`, con la frase de "Proporcionalidad" (D5). Verificar: `task check` en verde (índice completo), `wc -l AGENTS.md` < 200, y `git grep -n 'POR-RELLENAR' -- docs .agents` sin resultados. *Hecho*: `task check` en verde y `AGENTS.md` con 143 líneas. Las únicas menciones a `POR-RELLENAR` están en `docs/base/decisiones.md` y dicen que el test se descarta; no hay marcadores.
- [x] 2.2 Escribir `.agents/skills/iniciar-proyecto/SKILL.md` (D3). Verificar: el frontmatter tiene `name: iniciar-proyecto` y `description`, y la skill aparece en Claude Code a través de `.claude/skills`. *Hecho*: aparece en esta sesión entre las skills disponibles.

## 3. Cierre

- [ ] 3.1 Revisión de código del diff completo contra `main` (`/code-review`), corrigiendo lo real o anotando aquí la decisión. Verificar: los hallazgos quedan corregidos o anotados con su motivo.
- [ ] 3.2 `task ci` en verde en local, y PR con la CI en verde. Verificar: checks de la PR.

## Workflow follow-up

- Archivar la change tras el merge.
