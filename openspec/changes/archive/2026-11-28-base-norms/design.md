# Design

## Context

El `AGENTS.md` de go-root tiene el índice, el gate, la proporcionalidad y la regla de shell o Go. El resto de las normas vive en `fde-platform` (`e05c563`): `CLAUDE.md`, `.claude/rules/{bd,seguridad,herramientas,despliegue}.md`, `docs/soluciones.md` y `docs/runbooks/github.md`. Lo ya decidido en go-root manda sobre la fuente: la sección 2 de `decisiones.md` y las changes archivadas.

Los cambios respecto a `fde-platform` son:
- `platform/` en vez de `internal/platform/`;
- shell admitido;
- golangci-lint con `go tool`;
- sin OpenTofu ni `binaries.json`;
- E2E aplazado y sin playwright;
- repo público con `main` protegida;
- la base es desplegable, pero no está desplegada.

Ver proposal.md.

**Origen de cada fichero:**

| Fichero | Origen |
|---|---|
| `AGENTS.md` | Lo actual, más las secciones de `CLAUDE.md` y la sección 6 de `decisiones.md` que pasan el criterio de D1 |
| `docs/base/bd.md` | `.claude/rules/bd.md`, adaptado (D2) |
| `docs/base/seguridad.md` | `.claude/rules/seguridad.md` y "Seguridad" de `CLAUDE.md`, adaptados (D2) |
| `docs/base/herramientas.md` | `.claude/rules/herramientas.md`, la fila "Versiones" de `decisiones.md`, "Revisión mensual" y "Entorno local" de `soluciones.md`, y el punto 6 del runbook (D2) |
| `docs/base/verificacion.md` | "Verificación más allá de los tests del agente" y "Lo que el gate no cubre" de `soluciones.md`, adaptados (D2) |
| `.agents/skills/revisar-codigo/SKILL.md` | Nuevo. Toma la pregunta de la revisión de `CLAUDE.md` (pasos 4 y 5 del ciclo) y la sección 3 de `decisiones.md` (D3) |
| `.claude/skills` | Nuevo. Enlace simbólico (D4) |
| `openspec/config.yaml` | El de `fde-platform`, adaptado (D5) |
| Comentarios del hallazgo 8 | Reescritos (D6) |
| `docs/proyecto/decisiones.md` | Bloques nuevos y un puntero (D7) |

## Goals / Non-Goals

**Goals:**
- Un agente que empiece en go-root, sea Claude Code, pi o Antigravity, encuentra en `AGENTS.md` todo lo que necesita en cada sesión, y en el índice, cuándo leer cada documento de `docs/base/`.
- Ninguna norma escrita dos veces: cada una vive en un solo sitio y los demás apuntan a ella.
- Ningún comentario del código cita un documento que no existe en go-root.

**Non-Goals:**
- Reescribir las normas. Se copian tal cual cuando siguen siendo verdad; solo se quita lo descartado y se adapta lo que cambió.
- Vigilar con tests el texto de las normas.

## Decisions

### D1. `AGENTS.md`: solo lo que no está en el repo, menos de 200 líneas

**Criterio** (code.claude.com/docs/en/best-practices y /memory, consultadas el 28-11-2026):

- Se escribe solo lo que el agente no encuentra leyendo el repo, o lo que tendría que redescubrir en cada sesión. La prueba de la página: *"Could it find this by reading the code? Would it actually go and look? If both are yes, leave it out."*
- El objetivo es menos de 200 líneas: *"Longer files consume more context and reduce adherence."*
- Lo de un solo tema va a un documento aparte, que se lee cuando hace falta. Los `@imports` no ahorran contexto (*"imported files load together with the CLAUDE.md that imports them"*).

El criterio se escribe al principio de `AGENTS.md` en una frase, con su fuente, para quien lo amplíe.

**Qué queda y qué sale del `CLAUDE.md` de `fde-platform`:**

| Sección de origen | Destino |
|---|---|
| Principios: la seguridad es una restricción; nivel sénior; lo que se puede imponer, se impone; agnóstico respecto a la nube; escalar por diseño (sin estado en memoria ni en disco) | `AGENTS.md`, "Principios". "Minimalismo" se funde con "Proporcionalidad", que ya existe |
| Principio "Medible desde el diseño" | Sale. Lo decide cada proyecto según su `objetivo.md` (Pol, 28-11-2026) |
| Principio "Versiones fijadas" | `docs/base/herramientas.md` |
| Stack (Go, templ, htmx, Postgres, sqlc, pgx, goose) | Sale: está en `go.mod` y en el código. Quedan las prohibiciones, que no se ven en el código: sin Node, npm, SPA, Alpine ni ORM. Y las excepciones del stack (JS de terceros, SQL dinámico, móvil como PWA, Python en `services/`), solo con un caso concreto justificado en su change |
| Tests con `httptest.NewServer` o el proceso real cuando dependen de `net/http` | `docs/base/verificacion.md` |
| Estructura (árbol de carpetas) | Sale, porque se ve en el repo. Queda una línea: cada app agrupa su `cmd/` y su `internal/` en `apps/<app>/` para que el compilador impida importar otra app, y **no se normaliza a un `cmd/` raíz** |
| Arquitectura: organización por funcionalidad, nombres de paquete, fronteras, dependencias externas detrás de una interfaz mínima | `AGENTS.md`, "Arquitectura" |
| Arquitectura: `internal/platform/` y `go mod vendor` | Sale. Lo sustituye la fila "Código común" de `decisiones.md` (`platform/`, v0.x) |
| Arquitectura: rebanadas verticales, demo en `dev` y `pro`, `task new-app` | Queda solo la rebanada vertical (cada change deja algo funcionando de punta a punta). Lo de desplegar sale: la base es desplegable, no desplegada |
| Arquitectura: el arranque nunca migra | Una línea en `AGENTS.md`, que apunta a la spec `image-contract` |
| Arquitectura: despliegue | Sale (pieza 6) |
| Seguridad: el modelo de amenaza y cómo se cumple | `docs/base/seguridad.md`. En `AGENTS.md` quedan solo las cinco normas firmes, en una línea cada una |
| Proceso | `AGENTS.md`, "Proceso", adaptado (ver abajo) |
| Agentes | `AGENTS.md`, "Agentes". La frase de que `main` no tiene protección se sustituye: GitHub la protege |
| Documentación (fuente oficial con fecha, código de la librería estándar, decisiones en el documento al que afectan) | `AGENTS.md`, "Fuentes" |
| `decisiones.md`, sección 6 ("Cómo trabajar con Pol") | `AGENTS.md`, "Cómo trabajar con Pol". En `decisiones.md` queda un puntero |

**Proceso adaptado:**
- **El ciclo se mantiene**: explorar, proponer, que apruebe Pol, aplicar tarea a tarea con el test en rojo primero, y archivar. Con dos cambios:
  - la revisión de código es una sola, del diff completo, antes de abrir la PR (D3);
  - la tabla escenario → test se sustituye por la comprobación de que cada escenario tocado tiene su `// Escenario:`, que es como se ha trabajado en las changes 1 a 4.
- **Se mantienen tal cual**:
  - la mutación a mano en lo crítico;
  - la lista de los tests existentes que se han modificado en la PR;
  - el estado en `tasks.md` y en git;
  - la ficha por fase;
  - el "ok" de Pol cuando se toca seguridad, esquema o dependencias.
- **Tamaño**: se quita la señal "un paquete nuevo en `internal/platform/`" y queda "en `platform/`". Se quita "qué se verá en `dev`".

**Descartado:**
- **Mover las normas a `.claude/rules/` con `paths:`**: solo lo lee Claude (`decisiones.md`, sección 2).
- **Importar `docs/base/*` desde `AGENTS.md` con `@`**: cargaría todo en cada sesión y solo funciona en Claude.

### D2. `docs/base/`: cuatro documentos por tema

Cada documento empieza con una línea que dice cuándo leerlo, la misma que va en el índice de `AGENTS.md`. Dentro de cada uno se aplica el criterio de D1: **sale lo que dice el propio fichero de configuración** (por ejemplo, "la versión de X es Y" o "golangci-lint está en `tools/golangci-lint`"). Queda el porqué y las trampas.

| Documento | Léelo cuando… | Qué se quita o adapta respecto a la fuente |
|---|---|---|
| `bd.md` | toques migraciones, queries, `platform/db`, `platform/migrate` o un esquema | `internal/platform` pasa a `platform/`. La referencia "design de `demo-walking-skeleton`, D6" se sustituye por la explicación en el propio texto. "Lo configura cada guía de despliegue" pasa a "lo configura el despliegue de cada proyecto". Los importes remiten a la decisión abierta de `decisiones.md` |
| `seguridad.md` | diseñes o revises algo que toque rutas, autorización, datos personales, secretos o dependencias | La frase del modelo de amenaza se adapta: "cada cliente" pasa a "cada proyecto", y se añade "el repo es público: nada de clientes". El punto 3 (capa de borde) remite al despliegue de cada proyecto. En el punto 11, `main` la protege GitHub. El registrador de rutas y el login de desarrollo se marcan como **pendientes de construir** (alcance de la base, `decisiones.md`, sección 2): son la norma con la que se construirán, no algo que ya exista |
| `herramientas.md` | añadas, subas o fijes una herramienta, dependencia o imagen | Sale lo de `binaries.json`, OpenTofu, golangci-lint como binario, `internal/devtools/setup`, `-modfile`, `go-modern-guidelines` y las listas de versiones y digests, que están en los ficheros. Se mantienen: el criterio de versión (la fila "Versiones" de `decisiones.md` manda sobre el de `fde-platform`), cuándo se sube, "Go se sube en bloque" (`toolchain`, `go-version` de `ci.yml` y `golang:` del `Dockerfile`), las trampas que siguen aplicando, reinstalar `task`, la revisión mensual (sin binarios sueltos ni OpenTofu; golangci-lint se analiza con `-mode=binary` sobre `go -C tools/golangci-lint tool -n golangci-lint`) y el entorno local |
| `verificacion.md` | escribas tests, cierres una change o dudes de si algo está cubierto | Sale "E2E con playwright-go". "Pruebas exploratorias contra `dev`" pasa a "con la primera app desplegada de un proyecto". De "Lo que el gate no cubre" sale lo que ya no aplica: CodeQL, que ya está activo; `binaries.json`; y el hook sin test, que ahora es shell y se probó a mano en la pieza 1. Se añade que el hook se activa con `task setup` |

**Descartado:**
- **Un `docs/base/despliegue.md`**: las premisas son de cada proyecto y su conocimiento llega con la pieza 6.
- **Un `docs/base/soluciones.md`**: era una mezcla de hoja de ruta, decisiones abiertas y normas. Las normas van a su tema y las decisiones abiertas a `decisiones.md` (D7).

### D3. Revisión de código: una vez, antes de la PR

- **Norma, en `AGENTS.md` ("Proceso")**: antes de abrir cada PR se revisa el diff completo contra `main`:
  - errores de lógica;
  - seguridad, contra `docs/base/seguridad.md`;
  - código que sobra.

  Cada hallazgo se comprueba en el código, con un servidor o un proceso real si depende de `net/http`. Se enseña a Pol y se corrige con el test en rojo primero, o se anota en `tasks.md` con su decisión.
- **Por herramienta**:
  - en Claude Code, `/code-review`;
  - en pi y Antigravity, la skill `revisar-codigo`, que no traen una revisión propia (consultado el 28-11-2026, `decisiones.md`, fila "Revisión de código").
- **La skill**, de unas 40 líneas, con el frontmatter `name` y `description`:
  1. Obtener el diff y la lista de ficheros con `git fetch origin main` y `git diff origin/main...HEAD`: el `main` local no se actualiza, porque las PR se fusionan en GitHub.
  2. Leer cada fichero cambiado entero, no solo el diff.
  3. Para cada cambio, hacerse cinco preguntas:
     - **Lógica**: ¿hay un error o un caso sin tratar?
     - **Seguridad**: ¿viola alguna norma de `docs/base/seguridad.md`?
     - **Tests**: ¿fallaría un test si se quita la línea que cumple esta regla?
     - **Lo que sobra**: ¿qué código se puede borrar sin que falle ningún escenario?
     - **Normas**: ¿contradice `AGENTS.md`, `docs/base/` o `decisiones.md`, o cita algo que no existe?
  4. Comprobar cada hallazgo antes de darlo por bueno, reproduciéndolo o leyendo el código.
  5. Entregar los hallazgos ordenados por gravedad, cada uno con fichero, línea y un escenario de fallo concreto.

  No corrige nada por su cuenta: eso lo hace el ciclo de la change.
- **Por qué una sola revisión y no una por fase** (como en `fde-platform`): es lo que decidió Pol (`decisiones.md`, fila "Revisión de código"), y las changes de go-root son pequeñas. Ya funcionó en las piezas 2 a 4.

**Descartado:**
- **Que la skill sustituya a `/code-review` en Claude Code**: `/code-review` es más completa y ya está probada aquí.
- **Escribir la revisión solo en `openspec/config.yaml`**: no cubre el trabajo fuera de una change, como una rama `fix/`.

### D4. `.claude/skills` → `../.agents/skills`

Es un enlace simbólico relativo, versionado en git. Las skills se escriben una vez, en `.agents/skills/`, la capa 2 de `decisiones.md` (pi y Antigravity la leen directamente), y Claude Code las ve a través del enlace, que es la capa 3.

**Cómo se comprueba**: en una sesión nueva de Claude Code, `revisar-codigo` aparece entre las skills del proyecto.

**Si Claude Code no sigue el enlace**: se para la tarea y se le consulta a Pol. La alternativa prevista en `decisiones.md` (una tarea de `task` que copie) añade un paso que se puede olvidar, así que no se elige sin su ok.

**Descartado:**
- **Copiar la skill a `.claude/skills/`**: la norma se escribiría dos veces.

### D5. `openspec/config.yaml`

Se copia el de `fde-platform` con estos cambios:

- **`context`**:
  - go-root como base agnóstica;
  - el stack en una línea;
  - "lee `AGENTS.md` y los documentos de `docs/base/` que indique su índice; si algo choca con `AGENTS.md`, manda `AGENTS.md`";
  - el idioma (los artefactos en español y los encabezados de OpenSpec en inglés);
  - los nombres en kebab-case y en inglés, sin el prefijo `platform-` (las capacidades actuales son `quality-gate`, `image-contract` y `app-home`).
- **`rules.proposal`**:
  - las señales de tamaño apuntan a `AGENTS.md` y hablan de `platform/`;
  - se añaden "Lo mínimo que cumple los escenarios" y "Descartado por excesivo", que ya se usan (`decisiones.md`, sección 3).
- **`rules.design`**:
  - la sección Seguridad se revisa contra `docs/base/seguridad.md`;
  - sale la regla de "Métricas y KPIs";
  - se añade la tabla de origen de cada fichero cuando se copia código;
  - "Preguntas abiertas" se deja como lo pide el esquema de OpenSpec (solo cuando las haya), en vez de obligatoria.
- **`rules.tasks`**:
  - se mantienen las tareas pequeñas y verificables, el orden migración → queries → test que falla → código y los tests de autorización con mutación;
  - las tareas de cierre de cada fase se sustituyen por un último grupo `Cierre` con tres tareas: la comprobación de `// Escenario:`; la revisión de código del diff completo (D3); y `task ci` con la PR y la CI en verde.

**Fuente**: el esquema de `openspec/config.yaml` está en los comentarios del propio fichero que generó `openspec init` (OpenSpec 2.1.1): `context`, `rules.<artefacto>` y `operations`. `operations` no se usa.

### D6. Hallazgo 8: a qué pasa a apuntar cada comentario

| Fichero:línea | Hoy cita | Pasa a citar |
|---|---|---|
| `platform/applog/applog.go:4` | `docs/soluciones.md`, "Monitorización" | La spec `image-contract`, "Logs JSON con campos fijos". La monitorización es de cada despliegue |
| `platform/applog/process.go:12` | Ídem | La spec `image-contract`, "Fin de un proceso" |
| `platform/applog/request.go:38` | "paso 6 de la hoja de ruta, `docs/soluciones.md`" | La auth OIDC del alcance de la base (`decisiones.md`, sección 2) |
| `platform/db/db_test.go:85` | "pendiente de `fde-platform`, `docs/soluciones.md`, línea 36" | `platform-base`, D4. **Mismo número de líneas**: `.gitleaksignore` cita la línea 118 de este fichero |
| `platform/db/schema.go:35` | `.claude/rules/bd.md`, Trampas | `docs/base/bd.md`, Trampas |
| `platform/migrate/migrate.go:3` | `.claude/rules/bd.md` | `docs/base/bd.md`, Migraciones |
| `platform/migrate/migrate.go:86` y `approle_test.go:24` | "design de `demo-walking-skeleton`, D6" (y la spec `platform-image-contract`) | `docs/base/bd.md`, "Roles de BD", y la spec `image-contract` |
| `platform/server/options.go:24` | "design, D5" | La spec `image-contract`, "Tiempos máximos de conexión" |
| `platform/server/options.go:39` y `run.go:19` | "design, D6" | La spec `image-contract`, "Apagado ordenado" |
| `.golangci.yml:2` | `openspec/changes/quality-gate/design.md`, que ya no existe en esa ruta | `openspec/changes/archive/2026-11-28-quality-gate/design.md` |

**Se quedan como están** las notas de procedencia ("consultada … en `fde-platform`", "viene de D3 de `demo-walking-skeleton` en `fde-platform`", "comprobado en `fde-platform`"). No remiten a un documento que haya que abrir: dicen de dónde salió un dato y cuándo se comprobó. Los "D3 de quality-gate" y similares nombran una change archivada que existe.

**Cómo se comprueba**: `git grep -nE 'soluciones\.md|\.claude/rules|design, D[0-9]|demo-walking-skeleton, D|openspec/changes/quality-gate'` sin resultados fuera de `openspec/`. Y `task check` en verde, que incluye gitleaks con `.gitleaksignore`.

### D7. `decisiones.md`

- **Sección 2**: una fila "Decisiones abiertas" (o una subsección corta) con las de `soluciones.md` que afectan a la base: auth sin cuentas corporativas (con el resumen de las opciones A a E y la invitación), sesiones, enlaces con token y envío de emails, procesos programados y colas, importes, gráficos y proveedor de IA. Cada una con su "se decide en". Las que eran de `fde-platform` como negocio (entrega con plataforma privada, niveles de servicio, comprobador externo, capa de borde del laboratorio) salen. Ya no aplican: el repo es público y el despliegue es de cada proyecto.
- **Sección 4**: la pieza 5 se parte en 5a (esta change, hecha) y 5b (plantillas de `docs/proyecto/`, `iniciar-proyecto` y el test de `POR-RELLENAR`). `go-modern` sale, descartada por el linter `modernize`.
- **Sección 5**: el pendiente 1 queda resuelto, con el resultado de D4.
- **Sección 6**: se sustituye por un puntero a `AGENTS.md`.
- **Hallazgos en espera**: el 8 queda hecho.

## Risks / Trade-offs

- **[`AGENTS.md` pasa de 200 líneas]** → Se cuenta con `wc -l` en la tarea. Si pasa, lo menos usado en cada sesión baja a `docs/base/`.
- **[Una norma copiada que ya no es verdad en go-root]** → Cada documento se contrasta con la sección 2 de `decisiones.md` y con el repo al copiarlo. La revisión de cierre lo pregunta expresamente.
- **[Normas en `docs/base/` que el agente no lee]** → El índice dice cuándo leer cada una, y `openspec/config.yaml` lo recuerda al redactar artefactos. Si un fallo repetido muestra que no basta, se sube la norma a `AGENTS.md`.
- **[Claude Code no sigue el enlace simbólico]** → D4: se para y se consulta.
- **[Mover líneas en `db_test.go` rompe `.gitleaksignore`]** → D6: mismo número de líneas, y gitleaks en `task check` lo detectaría.
