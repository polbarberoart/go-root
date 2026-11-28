# Proposal

## Why

La proporcionalidad (`AGENTS.md`) obliga a justificar cada añadido contra "el contexto real del proyecto": usuarios, criticidad de los datos, presupuesto y quién lo mantiene. Pero ningún proyecto tiene dónde escribirlo. Un proyecto creado desde go-root empieza sin contexto, y el agente no tiene contra qué medir.

Es la pieza 5b del rescate (`decisiones.md`, sección 4). Pol la replanteó el 28-11-2026:
- **Sin test de `POR-RELLENAR`**: el contexto cambia con el cliente y con el proyecto, y que esté "relleno" no dice si es bueno. Vigilarlo sería la sobreingeniería que queremos evitar.
- **Las plantillas viven en `docs/proyecto/`**, indexadas en `AGENTS.md`, y go-root no las rellena para sí mismo.
- **La skill las rellena al empezar** y se vuelve a usar cuando el proyecto cambia: son documentos vivos.

## What Changes

- **`docs/proyecto/`** pasa a ser solo plantillas, sin rellenar: `objetivo.md`, `arquitectura.md`, `infraestructura.md`, `decisiones.md` y `aprendizajes.md` (con la columna "¿sube a go-root?"). Cada una lleva una línea al principio que dice qué contiene y cuándo se actualiza, y sus secciones con preguntas guía.
- **El registro de go-root se mueve a `docs/base/decisiones.md`**. Es de la base, como el resto de `docs/base/`, y un proyecto nuevo no debe heredarlo como suyo. Se actualizan sus enlaces.
- **Reducir `docs/base/decisiones.md` a registro**: la cabecera de "traspaso" pasa a describir el documento como lo que es, y lo ya aplicado se resume (sus propias instrucciones lo piden "cuando exista `AGENTS.md`").
- **La skill `iniciar-proyecto`** (`.agents/skills/`):
  - al empezar un proyecto, hace las preguntas de cada plantilla y escribe las respuestas;
  - **también sirve para actualizar**: cuando algo del contexto cambia, se revisa la sección afectada.
  - Nunca inventa respuestas: lo que Pol no sabe todavía queda como pregunta abierta.
- **`AGENTS.md`**: cinco filas nuevas en el índice, que dicen cuándo leer cada documento del proyecto. "Proporcionalidad" apunta a `objetivo.md`.
- **`docs/base/decisiones.md`**:
  - la fila "Docs del proyecto" recoge el replanteamiento;
  - el test de `POR-RELLENAR` pasa a descartado, con su motivo;
  - se anota la **auditoría externa** propuesta por Pol: antes del cierre (pieza 7), otro agente con otro modelo (Antigravity con Gemini) audita el repo entero, en solo lectura, como segundo punto de vista.

**Lo mínimo que cumple el objetivo:** cinco plantillas cortas con preguntas guía, y una skill que las rellena y las actualiza.

**Descartado por excesivo:**
- **El test de `POR-RELLENAR`**: ver "Why".
- **Rellenar las plantillas para go-root**: su contexto ya está en `docs/base/decisiones.md` (sección 1) y `AGENTS.md`. Rellenarlas sería repetirlo.
- **Plantillas en una carpeta aparte, copiadas por la skill**: un paso más que se puede olvidar, para nada.
- **Un formato fijo y validado** (frontmatter, campos obligatorios): el contexto es texto vivo, no datos.

## Fuera de alcance

- La auditoría externa en sí: se hace cuando la base esté lista (anotada en `decisiones.md`).
- La CLI (`go-root new`), que llega con el segundo proyecto.

## Capabilities

### New Capabilities
<!-- ninguna -->

### Modified Capabilities
<!-- ninguna -->

Sin deltas de spec (`skip_specs: true`): documentación y una skill. No cambia ningún comportamiento de go-root ni de sus apps. Los documentos nuevos y el movido ya los vigila "Índice de docs completo" de `quality-gate`.

## Impact

- **Nuevos**:
  - `docs/proyecto/{objetivo,arquitectura,infraestructura,aprendizajes}.md` y la plantilla de `docs/proyecto/decisiones.md`;
  - `.agents/skills/iniciar-proyecto/SKILL.md`.
- **Se mueve**: `docs/proyecto/decisiones.md` → `docs/base/decisiones.md`, reducido.
- **Cambian los enlaces a ese documento**:
  - `AGENTS.md`;
  - `docs/base/*`;
  - `.agents/skills/revisar-codigo/SKILL.md`;
  - un comentario de `platform/applog/request.go`.
- **No toca** código de producción, dependencias, rutas, autorización, datos al navegador, esquema de BD ni infraestructura.
