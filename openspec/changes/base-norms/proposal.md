# Proposal

## Why

Las normas de go-root siguen en `fde-platform`: el `CLAUDE.md` (112 líneas), las cuatro reglas de `.claude/rules/` (~190) y `docs/soluciones.md` (241). Aquí el `AGENTS.md` solo tiene el gate y la proporcionalidad. Así, un agente que empiece una sesión en go-root no sabe cómo se trabaja: el ciclo de una change, la ficha por fase o la seguridad. Tampoco sabe nada de BD ni de versiones. Además:

- La revisión de código, que es paso fijo antes de cada PR desde el 28-11-2026, no está escrita en ningún sitio que lea el agente.
- Hay 11 comentarios que citan documentos que aquí no existen (hallazgo 8).

Es la pieza 5a del rescate (`docs/proyecto/decisiones.md`, sección 4), con lo acordado con Pol el 28-11-2026. La pieza 5 se parte en dos: 5a, las normas; y 5b, las plantillas de `docs/proyecto/`. `go-modern` no se trae.

## What Changes

- **`AGENTS.md` ampliado**, de menos de 200 líneas. Solo lleva lo que no se deduce leyendo el repo: principios, decisiones de arquitectura, seguridad, proceso y cómo trabajar con Pol. Sigue el criterio oficial de Claude Code: *"Only write down what Claude can't find by reading the repo, or what it would otherwise spend time rediscovering every session."* (code.claude.com/docs/en/best-practices, consultada el 28-11-2026). Ese criterio queda escrito en el propio `AGENTS.md`, para quien lo amplíe.
- **`docs/base/`**, con las normas de un solo tema, que se leen cuando el índice lo indica:
  - `bd.md`: datos, esquema, migraciones, roles y trampas.
  - `seguridad.md`: el modelo de amenaza y cómo se cumple.
  - `herramientas.md`: criterio de versiones, cuándo se suben y trampas.
  - `verificacion.md`: lo que vigila el gate, lo que no vigila y la revisión mensual.

  Se copian de `.claude/rules/*` y de lo vigente de `docs/soluciones.md` (`e05c563`), quitando lo que ya no aplica.
- **Revisión de código, paso fijo antes de cada PR:**
  - la norma, en `AGENTS.md`;
  - la tarea de cierre de cada `tasks.md`, en `openspec/config.yaml`;
  - la skill `revisar-codigo`, en `.agents/skills/`, para pi y Antigravity;
  - en Claude Code se usa `/code-review`.

  Una sola revisión del diff completo antes de la PR. En `fde-platform` era por fase y al cierre.
- **`.claude/skills` → `../.agents/skills`**: un enlace simbólico para que Claude Code vea las skills del repo sin copiarlas. Cierra el pendiente nº 1 de la sección 5 de `decisiones.md`.
- **`openspec/config.yaml`**, con el `context` y las `rules` de `fde-platform` adaptados:
  - sin el prefijo `platform-`;
  - sin la regla obligatoria de "Métricas y KPIs", que la decide cada proyecto según su `objetivo.md`;
  - con la revisión de cierre.
- **Hallazgo 8**: los comentarios que citan `docs/soluciones.md`, `.claude/rules/bd.md`, designs de `fde-platform` o la ruta sin archivar de `quality-gate` pasan a citar `docs/base/`, la spec `image-contract` o la change archivada.
- **`decisiones.md`**:
  - las decisiones abiertas de `soluciones.md` que afectan a la base, resumidas;
  - "Cómo trabajar con Pol" pasa a `AGENTS.md` y deja un puntero;
  - la pieza 5 queda partida, con la 5a hecha.

**Lo mínimo que cumple el objetivo:** copiar lo vigente, repartido entre `AGENTS.md` (lo de cada sesión) y `docs/base/` (lo de un tema). Una skill para la revisión, porque pi y Antigravity no traen una propia.

**Descartado por excesivo:**
- **`go-modern`**, con `go-modern-guidelines` y el hook `SessionStart`: el linter `modernize` del gate ya impone parte de esas pautas, y no hay un fallo ocurrido que justifique más.
- **`.claude/settings.json`**: GitHub ya protege `main` y aquí no hay nube que bloquear.
- **Reglas por ruta de Claude** (`.claude/rules/` con `paths:`): solo las ve Claude. El índice de `AGENTS.md` vale para todos (`decisiones.md`, sección 2).
- **Un test que compruebe el enlace de `.claude/skills` o las normas escritas**: ningún fallo ocurrido lo justifica, y en `fde-platform` un test que vigilaba texto de markdown fue sobreingeniería.
- **El runbook de GitHub**: los ajustes ya están hechos en go-root. Solo se rescata "reinstalar `task`" en `herramientas.md`.
- **Monitorización y las premisas de despliegue**: pasan a la pieza 6 (`deploy-gcp`), como conocimiento de despliegue.

## Fuera de alcance

- Las plantillas de `docs/proyecto/`, la skill `iniciar-proyecto` y el test de `POR-RELLENAR`: van en la change 5b.
- Reducir el resto de `decisiones.md` a registro, una vez aplicado: se hace con la 5b, cuando existan las plantillas.
- Los hallazgos 4, 6 y 7, que siguen en espera de un fallo real.

## Capabilities

### New Capabilities
<!-- ninguna -->

### Modified Capabilities
<!-- ninguna -->

Sin deltas de spec (`skip_specs: true`): la change es documentación, configuración de OpenSpec y comentarios. No cambia ningún comportamiento observable de go-root ni de sus apps. Los documentos nuevos de `docs/base/` ya los vigila el requisito "Índice de docs completo" de `quality-gate`.

## Impact

- **Nuevos**:
  - `docs/base/{bd,seguridad,herramientas,verificacion}.md`;
  - `.agents/skills/revisar-codigo/SKILL.md`;
  - el enlace `.claude/skills`.
- **Cambian**:
  - `AGENTS.md`, con el índice y las normas;
  - `openspec/config.yaml`;
  - `docs/proyecto/decisiones.md`;
  - los comentarios de `platform/{applog,db,migrate,server}`, `.golangci.yml` e `internal/devtools/policy/vendored_test.go`.
- **Sin código de producción, dependencias ni rutas nuevas.** No toca autorización, datos que llegan al navegador, esquema de BD ni infraestructura.
- **Cuidado con `.gitleaksignore`**: cita `platform/db/db_test.go` por línea (118). El comentario que se corrige en ese fichero (línea 85) mantiene el número de líneas, o se actualiza la entrada.
