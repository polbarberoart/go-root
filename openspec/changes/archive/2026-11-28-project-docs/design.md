# Design

## Context

`docs/proyecto/` solo tiene `decisiones.md`, que es el registro de go-root: el traspaso desde `fde-platform`, las decisiones cerradas, el rescate y lo pendiente. go-root es una plantilla de GitHub, así que un proyecto nuevo copia el repo entero. Ver proposal.md.

**Origen de cada fichero:**

| Fichero | Origen |
|---|---|
| `docs/base/decisiones.md` | `docs/proyecto/decisiones.md`, movido con `git mv` y reducido (D1, D4) |
| `docs/proyecto/*.md` | Nuevos. Las secciones salen de la fila "Docs del proyecto" y de la fila "Proporcionalidad" de `decisiones.md` (D2) |
| `.agents/skills/iniciar-proyecto/SKILL.md` | Nuevo (D3) |
| `AGENTS.md` y los enlaces | Filas nuevas en el índice, y las rutas actualizadas (D5) |

## Goals / Non-Goals

**Goals:**
- Un proyecto creado desde go-root tiene en `docs/proyecto/` plantillas limpias, sin nada de go-root dentro.
- El agente sabe cuándo leer cada documento del proyecto y contra cuál justificar un añadido.

**Non-Goals:**
- Que una máquina compruebe que el contexto está escrito, o que es bueno.

## Decisions

### D1. El registro de go-root, a `docs/base/decisiones.md`

`docs/base/` es lo que go-root aporta a todo proyecto: normas y su porqué. `docs/proyecto/` es lo de cada proyecto. El registro de go-root explica por qué la base es como es, así que va con la base. Un proyecto lo hereda como referencia de la base, no como su propio registro.

- **Se mueve con `git mv`**, para que git siga su historial.
- **Se actualizan los enlaces**: el índice y la línea 3 de `AGENTS.md`, la skill `revisar-codigo`, el comentario de `platform/applog/request.go` y las menciones en `docs/base/*`. Las menciones sueltas a "`decisiones.md`" dentro de `docs/base/` siguen valiendo, porque el fichero queda en la misma carpeta. Las de `AGENTS.md`, la skill y el código llevan la ruta completa.
- **Las changes archivadas no se tocan**: son historia, y en su momento la ruta era la que citan.

**Descartado:**
- **Dejarlo en `docs/proyecto/` y que la skill lo vacíe en cada proyecto nuevo**: es un paso destructivo que se puede olvidar, y mientras tanto el proyecto lee como suyo el contexto de otro.

### D2. Las plantillas

Son cinco ficheros cortos. Cada uno empieza con una línea en cursiva: qué contiene, cuándo se actualiza, y que se rellena con la skill `iniciar-proyecto`. Debajo van las secciones con preguntas guía, en cursiva, que se sustituyen por las respuestas.

| Plantilla | Secciones |
|---|---|
| `objetivo.md` | Qué problema resuelve y para quién · Usuarios (quiénes, cuántos, internos o externos) · Datos (cuáles, criticidad, datos personales) · Presupuesto y plazos · Quién lo mantiene · Qué se mide (KPIs), si aplica · Fuera de alcance. **Contra este documento se justifica cada añadido** (proporcionalidad) |
| `arquitectura.md` | Apps y para qué sirve cada una · Integraciones con otros sistemas · Identidad (proveedor, roles) · Decisiones de arquitectura propias del proyecto que se apartan de `AGENTS.md`, con su motivo |
| `infraestructura.md` | Nube y región, con el equivalente de Azure si es otra · Entornos · Cómo se despliega y cómo se vuelve atrás · Secretos · Monitorización y avisos · Copias y restauración |
| `decisiones.md` | Una tabla: fecha · decisión · por qué · alternativas descartadas |
| `aprendizajes.md` | Una tabla: fecha · qué pasó · qué se aprendió · **¿sube a go-root?** (sí, no o pendiente; si sí, como norma, skill o código) |

`infraestructura.md` no presupone ninguna nube: la base es desplegable, no desplegada.

**Descartado:**
- **Marcadores `POR-RELLENAR`**: sin test no aportan nada, y las preguntas guía ya dicen qué falta.

### D3. Skill `iniciar-proyecto`

Frontmatter con `name` y `description`; la descripción dice que sirve para empezar un proyecto y para actualizar su contexto. De unas 40 líneas. Los pasos:

1. **Saber si es un inicio o una actualización.**
   - Si las plantillas siguen con sus preguntas guía, es un inicio.
   - Si no, se pregunta qué ha cambiado y solo se tocan las secciones afectadas.
2. **Preguntar por bloques**, en el orden `objetivo` → `arquitectura` → `infraestructura`, con pocas preguntas cada vez.
   - Con `objetivo.md` primero, porque condiciona los demás.
   - Al proponer algo, se aplican las preguntas de "Proporcionalidad".
3. **Escribir solo lo que Pol responde.** Lo que no sabe todavía queda como "Pendiente: …", con quién lo decide. **Nunca se inventa ni se rellena por defecto.**
4. **Al terminar**, una decisión que haya salido se anota en `docs/proyecto/decisiones.md`. Si algo del contexto contradice una norma de `AGENTS.md` o de `docs/base/` (por ejemplo, otro proveedor de identidad), se le señala a Pol: se resuelve en el proyecto como excepción justificada o, si es general, sube a go-root (`aprendizajes.md`).

Vive en `.agents/skills/` y Claude Code la ve por el enlace de `.claude/skills`.

### D4. Reducir `docs/base/decisiones.md` a registro

- **La cabecera** deja de ser "traspaso, léelo entero antes de proponer" y pasa a decir qué es: el registro de decisiones de la base, con el porqué de cada una.
- **Sección 2** (decisiones cerradas): se mantiene. Cambia la fila "Docs del proyecto" (D2 y la proposal) y se añade la de "Auditoría externa" (D6).
- **Sección 3** (la capa 1): se mantiene, porque explica el porqué del gate. En "Llegan con su pieza", el test de `POR-RELLENAR` pasa a "Descartado", con su motivo.
- **Sección 4** (rescate): las piezas hechas se quedan en la tabla como historia, en una línea cada una. Cada fila apunta a su change archivada, donde está el detalle, y se quita el párrafo "Siguiente" que repite la tabla.
- **Sección 5** (pendiente de verificar): se quitan los puntos resueltos, que ya están en sus changes. Quedan el 4 (no crear `GEMINI.md`), el 5 (qué lee cada agente) y el 6 (el contrato de la imagen con el primer proyecto).
- **Sección 6**: se quita el puntero; `AGENTS.md` ya se lee en cada sesión.

**Cómo se comprueba** (es un recorte, no una reescritura): ninguna decisión cerrada desaparece. Se compara la lista de filas de la sección 2 antes y después.

### D5. Índice de `AGENTS.md`

- **Cinco filas nuevas**, una por plantilla de `docs/proyecto/`, cada una con su "léelo cuando…". Por ejemplo, `objetivo.md`: "antes de proponer cualquier añadido; contra él se justifica".
- **La fila del registro** pasa a `docs/base/decisiones.md`.
- **En "Proporcionalidad"**, una frase: el contexto del proyecto está en `docs/proyecto/objetivo.md` y, en go-root, en `docs/base/decisiones.md`, sección 1.

`AGENTS.md` sigue por debajo de 200 líneas.

### D6. Auditoría externa

Va como fila nueva en la sección 2 de `docs/base/decisiones.md`. Cuando la base esté lista y antes del cierre (pieza 7), un agente distinto con otro modelo (Antigravity con Gemini, propuesto por Pol el 28-11-2026) audita el repo entero, en solo lectura. Le da dos cosas:

- **un segundo punto de vista**: otro modelo tiene otros sesgos y ve lo que el que escribió el código tiende a pasar por alto (`docs/base/verificacion.md`);
- **una prueba de la capa multiagente**: comprueba que las normas se entienden sin Claude, solo con `AGENTS.md`, `docs/base/` y la skill `revisar-codigo`.

Los hallazgos se corrigen por el flujo normal.

## Risks / Trade-offs

- **[Plantillas que nadie rellena]** → Es una decisión de Pol: ningún test lo vigila. El índice de `AGENTS.md` hace que el agente las lea antes de proponer, y unas plantillas vacías se notan solas.
- **[Enlaces rotos al mover el registro]** → El test del índice detecta los de `AGENTS.md`. Para los demás, un `git grep 'docs/proyecto/decisiones'` fuera de las changes archivadas.
- **[Perder una decisión al reducir el registro]** → D4: se compara la sección 2 antes y después.
