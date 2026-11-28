# Decisiones de go-root

Traspaso desde `fde-platform`, escrito el 28-11-2026 al cerrar la conversación en la que nació `go-root`. Es la entrada de la primera sesión en este repo: **léelo entero antes de proponer nada**. Cuando exista `AGENTS.md`, este documento queda como el registro de decisiones del proyecto (`docs/proyecto/decisiones.md`), y lo ya aplicado se resume o se quita.

## 1. Qué es go-root y por qué existe

**Base agnóstica** para desarrollar apps con el stack elegido (Go, templ, htmx, PostgreSQL) trabajando con agentes: código común, app plantilla, gates, flujo de trabajo y harness agéntico. Es la herramienta de trabajo de Pol (FDE independiente) a largo plazo: una "navaja suiza" sobre la que construir sus desarrollos.

**Origen.** `fde-platform` (github.com/polbarberoart/fde-platform) era la misma idea, pero su hoja de ruta decía que la base estaba "terminada cuando la demo se despliega en `dev` y `pro`" en un laboratorio de Google Cloud. Esa frase ató la base a una infraestructura concreta: OpenTofu, IAP, Cloud SQL, federación de GitHub. El 28-11-2026, con el primer `apply` a medias, Pol decidió:

- **La base es "desplegable", no "desplegada".** Termina en el **contrato de la imagen probado en local**. La infraestructura y el despliegue son de cada proyecto.
- **Lo aprendido al desplegar sube a la base como conocimiento** (una skill por nube), no como infraestructura.
- No fue cansancio: el objetivo es una base sin sesgos de una infra concreta.

**No es una "software factory".** Comparte el principio *"la máquina produce, el estándar decide"*: los gates deciden, no el agente. Pero el flujo es de **pareja**, con diálogo y revisión continua en cada fase, y por eso la PR llega casi revisada. Pol lo valora y se mantiene.

## 2. Decisiones cerradas

| Tema | Decisión |
|---|---|
| Repo | **Público, licencia MIT.** Nada de clientes aquí, nunca; lo que sube de un proyecto se **anonimiza**. Ventajas: protección de `main` gratis (en `fde-platform` no había, por no tener GitHub Pro), módulo Go sin `GOPRIVATE`, CI y CodeQL gratis, escaparate. |
| Proyectos | Cada proyecto en **su propio repo**, creado desde go-root (plantilla de GitHub; más adelante, la CLI). Los proyectos nutren go-root por **PR de extracción**. |
| Código común | En **`platform/`** (no `internal/`), para que los proyectos lo importen con versión. **v0.x**: sin promesa de compatibilidad hasta que lo use un segundo proyecto. depguard: `platform/` nunca importa `apps/`. |
| App plantilla | **`apps/app-seed`**, desde la demo de `fde-platform` (fases 1 y 2). Sustituye a `contractapp`, que no se trae: los tests del contrato apuntan a app-seed. |
| Alcance de la base | Gate de calidad · contrato de la imagen · app-seed · registrador de rutas con regla de acceso obligatoria + endurecimiento HTTP · **auth OIDC genérica** · **auditoría base** (ampliable por proyecto) · **E2E con chromedp** · harness. |
| Fuera de la base | Infraestructura y despliegue (→ skills por nube) · ficheros, IA y colas (→ piezas, cuando una app real los necesite) · módulos de negocio. |
| E2E | **chromedp**: *"No Node, Selenium or WebDriver"*, solo la librería estándar y `cdproto`; solo Chrome. Descartado playwright-go: su componente incluye *"a Node.js runtime … (around 50MB)"*, y la norma es sin Node. Versión: se fija al implementarlo. **Aplazado** (28-11-2026, con Pol): en app-seed no detectaría ningún fallo ocurrido ni que no se cubra más barato (una página con un botón y sin lógica de JavaScript; las rutas de `main.go` las cubre el contrato de la pieza 4), y costaría Chrome en cada pre-push y en la CI, fragilidad y el ruido de Dependabot (cdproto sacó unas 30 versiones en octubre y noviembre de 2026). Llega con el primer flujo de navegador real: la auth OIDC (login, redirecciones, cookie de sesión) o la primera app con formularios htmx. Mientras tanto, la CSP con htmx se comprueba a mano: `task run`, pulsar el botón y mirar la consola. |
| Piezas (el "Lego") | Tres niveles: **librería** (se importa: auth, auditoría) · **receta** (skill con diseño, specs, código de referencia y tests como checklist; se reconstruye adaptada en la otra app) · **conocimiento** (skill de trampas, como `deploy-gcp`). **Regla de los dos**: algo nace en la app que lo necesita y sube cuando lo necesita una segunda; la segunda app decide si es librería o receta. Las piezas de negocio, con más cautela. |
| Multiagente | Pol trabaja con Claude Code, pi y Antigravity. Tres capas: **1** determinista (vale para todos) · **2** estándar (`AGENTS.md`, `.agents/skills/`, `docs/`, `openspec/`) · **3** adaptadores finos por herramienta. Una norma se escribe **una vez**, en la capa 2; la capa 3 solo apunta. |
| Reglas por ruta de Claude | **No.** Lo más simple e igual para todos los agentes: el índice de `AGENTS.md`. |
| OpenSpec | Se usa (es el flujo de pareja). **Solo se configura `openspec/config.yaml`**, que es su punto de extensión oficial. **Nunca se editan los ficheros que genera** (comandos y skills de `/opsx:*`): en `fde-platform` se hizo y fue un error. OpenSpec 2.1.1 instala las skills **en el usuario** (`~/.claude/skills/` y `~/.agents/skills/`), no en el repo: en el repo solo quedan `openspec/config.yaml`, `specs/` y `changes/` (comprobado tras `openspec init`, 28-11-2026). Por eso sobra el check de "ficheros generados intactos". |
| Proporcionalidad | **La sobreingeniería no es solo de código**: también de arquitectura, infraestructura y seguridad. Sin renunciar a la disciplina ni a las buenas prácticas, cada solución se dimensiona según el contexto real del proyecto (usuarios, criticidad de los datos, presupuesto, quién lo mantiene). Ejemplo: una app interna de una pyme de 10 personas sin datos críticos quizá no necesita Entra ID con SSO y MFA. Menos es más, como el stack. Ese contexto se escribe en `docs/proyecto/objetivo.md` y es contra lo que se justifica cada añadido. |
| Shell | **Se admite shell como pegamento corto** (unas pocas líneas que encadenan comandos); **Go cuando hay lógica** que merece tests o que debe comportarse igual en macOS y Linux. Sustituye a la prohibición de `.sh` de `fde-platform`, que entró como norma de estilo sin un fallo detrás (CLAUDE.md, 21-11-2026), obligó a rodeos (instalador de ~1.000 líneas, hook compilado en Go) y no protegía nada: solo miraba la extensión, y los comandos del `Taskfile` ya son shell. |
| Versiones | Cada dependencia y herramienta en la última versión estable **con al menos un mes publicada** (la misma espera que Dependabot), verificada en su fuente oficial con la fecha anotada. **Excepción**: los parches de Go (1.27.x), las versiones menores de PostgreSQL (18.x) y los digests de distroless (no tiene versiones: Google la reconstruye cada pocos días con los parches de seguridad de Debian; decidido con Pol el 28-11-2026) no esperan, porque solo traen correcciones de errores y de seguridad. |
| Falsos positivos de gitleaks | En `.gitleaksignore`, cada uno con su motivo y **sin commit** (`fichero:regla:línea`), para que valgan aunque la PR se fusione con squash. Nunca un comentario en el código (`--ignore-gitleaks-allow`). |
| Revisión de código | **Paso fijo antes de abrir cada PR**: revisar el diff completo de la change (errores de lógica, seguridad, código que sobra) y corregir lo real, con test en rojo primero. Faltaba en el flujo: la primera revisión (`/code-review` sobre `d39279a..main`, 28-11-2026) encontró 8 hallazgos en código traído de `fde-platform`; 1, 2, 3 y 5 se corrigieron en la change `platform-review-fixes`. **Montada en la change `base-norms`** (pieza 5a): la norma en `AGENTS.md`, la skill `revisar-codigo` en `.agents/skills/` para pi y Antigravity (Antigravity no trae revisión de código propia, solo un panel para revisar a mano; consultado el 28-11-2026 en antigravity.google/docs) y la tarea de cierre en `openspec/config.yaml`. En Claude Code, `/code-review`. Una sola revisión, del diff completo, antes de la PR. |
| Hallazgos en espera | De la revisión del 28-11-2026, a la espera de un fallo real (proporcionalidad): **4**, el apagado no cancela las peticiones largas (SSE, *long polling*), y cada despliegue acabaría en "drenaje incompleto" (`BaseContext` en `server`); **6**, un pánico antes de escribir envía el 500 con las cabeceras que el handler ya había puesto (`Content-Encoding`, `Set-Cookie`); **7**, `TestRepoGoMatchesToolchain` falla con `GOEXPERIMENT` por el sufijo de `runtime.Version()`. El **8** (comentarios que citaban documentos de `fde-platform`) se corrigió en `base-norms`. |
| Normas | `AGENTS.md` solo lleva lo que no se encuentra leyendo el repo, en menos de 200 líneas (*"Only write down what Claude can't find by reading the repo"*, code.claude.com/docs/en/best-practices, consultada el 28-11-2026; verificado con Pol). Las normas de un tema van en `docs/base/`, y el índice dice cuándo leer cada una. Sin guías generales de Go, htmx o templ: el modelo ya los conoce. Una sección de trampas solo cuando haya que corregir lo mismo dos veces (vigilancia de htmx 4 en `docs/base/herramientas.md`). |
| Métricas y KPIs | **No son norma de la base** (Pol, 28-11-2026): cada proyecto decide según su `objetivo.md`. Seguramente los traerán todos; el patrón se extrae cuando se diseñen para el primero. |
| Docs del proyecto | `docs/proyecto/` con plantillas: `objetivo.md`, `arquitectura.md`, `infraestructura.md`, `decisiones.md` y `aprendizajes.md` (con columna "¿sube a go-root?"). En go-root se rellenan **para go-root mismo**. Skill **`iniciar-proyecto`**: cuestionario que las rellena al empezar. Un **test falla mientras quede `POR-RELLENAR`** en `docs/proyecto/`. |
| Índice | `AGENTS.md` lleva una tabla *documento · para qué · léelo cuando…*. Un **test** falla si un `.md` de `docs/` no está en el índice o si el índice apunta a un fichero que no existe. |
| Empaquetado | **Después.** No un agente propio: el bucle del agente lo mejoran otros cada semana. Sí, con el tiempo, una **CLI propia en Go** (`go-root new · sync · doctor · flow`) que lleve el flujo y el estándar al código y valga para todos los agentes. El binario nace con el dolor del segundo proyecto; los checks se diseñan desde ya como un paquete reutilizable. Plugin de Claude o paquete de pi: como mucho, envoltorios de las mismas skills. |

### Decisiones abiertas

Vienen de `docs/soluciones.md` de `fde-platform` (`e05c563`); solo las que afectan a la base. Las de negocio de `fde-platform` (entrega con plataforma privada, niveles de servicio, comprobador externo, capa de borde del laboratorio) ya no aplican: el repo es público y el despliegue es de cada proyecto.

| Decisión | Propuesta | Se decide en |
|---|---|---|
| Auth sin cuentas corporativas | Para quien no tiene Microsoft 365 ni Google Workspace, o para usuarios externos. La app **no guarda contraseñas** y solo habla OIDC. Opciones: **A.** cuentas personales de Google o Microsoft con OIDC; **B.** código o enlace de un solo uso por email; **C.** un proveedor de identidad gestionado con contraseña y segundo factor (Entra External ID, Google Identity Platform, Zitadel…), que la app ve como un OIDC más; **D.** passkeys; **E.** contraseñas propias, solo como excepción justificada. Recomendación: A y C por configuración, B si hace falta, E casi nunca. **Quién entra**: por **invitación** (un solo uso, con caducidad), no por lista blanca de emails. En el primer login, si el email verificado coincide con la invitación, el usuario queda ligado a (proveedor, `sub`). Con cuentas corporativas, además, se filtra por organización (`tid` de Entra, `hd` de Google). Planteado por Pol el 25-11-2026 | La auth OIDC |
| Sesiones | Guardadas en el servidor, en Postgres | La auth OIDC |
| Enlaces con token para externos, y el envío de emails | Con las reglas del punto 2 de `docs/base/seguridad.md` | La primera app que los necesite |
| Procesos programados y colas | El planificador del destino más un job, o una cola en Postgres con `SKIP LOCKED` | El primero |
| Importes | `shopspring/decimal` con `jackc/pgx-shopspring-decimal`; alternativa, `cockroachdb/apd` | El primer importe |
| Gráficos | uPlot (MIT) o ECharts 6.1.0 o posterior (la 6.1.0 corrige un XSS en los tooltips), con la regla de JS de terceros | El primer gráfico |
| Proveedor de IA | Detrás de una interfaz mínima, en región UE y sin entrenar con los datos. SDK oficiales de Go: `anthropic-sdk-go`, `google.golang.org/genai` y el `go-sdk` de MCP | El primer uso de IA |
| Servidor de autorización de MCP | *Resource server* OAuth 2.1 con RFC 9728 y validación de la audiencia del token (spec de MCP 2026-07-28) | El primer servidor MCP |
| Servicios externos de test con IA | No por ahora (TestSprite procesaba en EE. UU., pedía escritura y hacía commit a `main`; 23-11-2026). Solo con proceso en la UE, solo lectura y datos sintéticos | Si las pruebas exploratorias propias no bastan |
| Convenciones de Python | — | El primer servicio en Python |

## 3. La capa 1 (diseñada el 28-11-2026, primera sesión aquí)

**Principio: cada comprobación llega con la pieza que le da algo que comprobar.** Una regla sin nada que vigilar pasa siempre y no demuestra nada.

| Pieza | Diseño |
|---|---|
| `task check` | formato · lint (golangci-lint, con govet) · tests · govulncheck · gitleaks · `go mod tidy -diff` de cada módulo. `task ci` = lo mismo con `-race` |
| Herramientas | `tools/go.mod` con `task`, `gitleaks` y `govulncheck` (`go tool`). **golangci-lint también con `go tool`, en un módulo propio** (ver abajo) |
| `task setup` | `git config core.hooksPath .githooks` |
| Hook pre-push | `.githooks/pre-push`: unas líneas de shell que ejecutan `task check`. No vigila `main`: eso lo hace GitHub |
| Tests de política | Go igual a `toolchain` (fallo real en `fde-platform`: `setup-go` instalaba la directiva `go` e ignoraba `toolchain`) · índice de docs completo |
| CI | checkout → setup-go → `task ci`, solo lectura y sin secretos. Dependabot de gomod y actions |
| GitHub (lo activa Pol, tras la primera CI en verde) | Protección de `main` (PR obligatoria, CI en verde, sin force push ni borrado) · *Require actions to be pinned to a full-length commit SHA* (sustituye al test de política: el repo lo admite, `sha_pinning_required` en la API, 28-11-2026) · CodeQL *default setup* |

**Llegan con su pieza**: integración, `db:up` y `docker-compose.yml` (pieza 2, hecha) · sqlc y templ en `check:gen`, JS de terceros con checksum y depguard `platform/` nunca importa `apps/` (pieza 3, app-seed, hecha) · E2E con chromedp (aplazado hasta el primer flujo de navegador real; fila E2E de la sección 2) · Go del Dockerfile, contrato y Dependabot de docker (pieza 4, hecha) · test de `POR-RELLENAR`, con las plantillas de `docs/proyecto/` (pieza 5b; hoy no tendría nada que vigilar) · `.gitleaksignore`, con el primer falso positivo.

**Descartado**: prohibición de `.sh` y su test · instalador `setup` y `tools/binaries.json` · `prepush` en Go · test de actions por SHA (lo hace GitHub) · check de ficheros generados de OpenSpec · `tofu` e `infra:*` · test de "FROM sin digest" (lo vigilan Dependabot y la revisión) · **medidor de tamaño por PR**: no detecta la sobreingeniería de arquitectura, infraestructura o seguridad, que es la que importa; la defensa es la proporcionalidad contra `objetivo.md`.

**golangci-lint con `go tool`** (decidido con Pol). Su documentación recomienda el binario y desaconseja `go tool`: *"We don't recommend using `go tool`"*, porque se compila con el Go local y son combinaciones que no prueban. Si se usa, pide *"a dedicated module"* (golangci-lint.run/docs/welcome/install/local, actualizada el 24-11-2026, consultada el 28-11-2026). Se elige igualmente: cero código propio frente al instalador de ~1.000 líneas, `go.sum` como checksum, Dependabot lo actualiza y se compila con nuestro Go (en `fde-platform`, el binario 2.15.0 traía Go 1.27.0 y 14 vulnerabilidades de la librería estándar). Si falla, se vuelve al binario con un fallo concreto que lo justifique.

**Las reglas de política se copian** con la plantilla: no son librería hasta que exista el segundo proyecto (regla de los dos). Su consumidor real será la CLI. Se escriben como funciones puras (fichero de entrada, hallazgos de salida) para que moverlas sea mecánico.

**Contra la sobreingeniería** (Pol la sufre con agentes; en `fde-platform` hubo `contractapp`, el proceso copiado en 4 sitios, un test que vigilaba texto de markdown y el laboratorio entero). El principio de minimalismo ya estaba escrito y no bastó:

- **Directrices comprobables** en `AGENTS.md`, que el agente responde por escrito: "¿qué escenario falla si no añado esto?", "¿hay dos usos reales de esta abstracción?", "¿qué fallo ocurrido evita esta herramienta?", "¿qué riesgo del contexto de `objetivo.md` justifica esta pieza de arquitectura, infraestructura o seguridad?".
- **En la ficha y la propuesta**: "lo mínimo que cumple los escenarios" y "lo descartado por excesivo".
- **En cada revisión de fase**: "¿qué código se puede borrar sin que falle ningún escenario?". Todo código debe estar defendido por un escenario.
- **Idea a valorar**: E2E de aceptación sacados de los escenarios que aprueba Pol, que el agente que implementa no puede modificar (el *holdout* de StrongDM).

## 4. Rescate desde fde-platform

**Fuente**: la rama `demo-walking-skeleton` de `fde-platform` (commit `e05c563`), **no** `main`: las fases 1 y 2 de la demo solo están ahí. El código Go no tiene ninguna referencia a GCP.

**Método** (decidido con Pol): **pieza a pieza, cada una en su change pequeña**, con `task check` en verde y revisión. **Lo que sirve se copia tal cual** de `e05c563` (más del 70 % es aprovechable): solo se quita lo descartado y se escribe de cero lo que no existía. Cada design lleva una tabla con el origen de cada fichero. Más lento, pero nada se cuela roto ni atado a GCP. **Historial limpio**: no se trae el git de `fde-platform`, que se archivará en GitHub en solo lectura.

| Orden | Pieza | Desde `fde-platform` | Notas |
|---|---|---|---|
| 1 | Capa 1 | `Taskfile.yml`, `tools/go.mod`, `internal/devtools/policy` (solo el test de toolchain), `.github/`, `.golangci.yml`, `.editorconfig`, `.gitattributes`, `.gitignore` | **Hecha** en la change `quality-gate` (PR #2, 28-11-2026): `task check` y `task ci` en verde en macOS y en la CI (Linux), cada paso del gate forzado a fallar, hook probado. No se traen `setup`, `prepush` ni `binaries.json`. Nuevos: hook en shell, módulo de golangci-lint, test del índice, `AGENTS.md` y `CLAUDE.md` |
| 2 | `platform/` | `internal/platform/{config,applog,server,db,pgtest,migrate}`, `docker-compose.yml` | **Hecha** en la change `platform-base` (28-11-2026): copia con los imports cambiados; sin `traceparent`/`trace_id` (proporcionalidad: una app monolítica no tiene servicios que correlacionar); se mantiene `DATABASE_APP_ROLE` (opcional); arreglados `MinConns` del pool de `/readyz` y `aborted: true` en una respuesta cortada. El compose llega aquí porque lo necesitan los tests de integración. 33 de 35 escenarios de `image-contract` con test; los otros dos ("Segunda señal" y "Puerto asignado") los cubre el test de contrato (pieza 4) |
| 3 | app-seed | `apps/demo` (fases 1 y 2) y la spec `demo-home` | **Hecha** en la change `app-seed` (28-11-2026): copia con el nombre y los imports cambiados; usuario sintético "Ada Seed"; la hora del fragmento en UTC, no en `Europe/Madrid` (una base agnóstica no fija zona y la imagen no necesita `-tags timetzdata`); `AGENTS.md` de la app con un `CLAUDE.md` que lo importa. templ v0.3.1100, sqlc v1.31.1 y htmx 4.0.0. El **E2E con chromedp** se aplazó (fila E2E de la sección 2) |
| 4 | Contrato de la imagen | `Dockerfile`, `.dockerignore`, `internal/devtools/contract`, resto de la spec `platform-image-contract` | **Hecha** en la change `image-contract-docker` (28-11-2026), con el alcance reducido: un solo test de contrato (`apps/app-seed/contract_test.go`, ~210 líneas de código más comentarios) en vez de las ~880 de `fde-platform`, que repetían desde fuera lo que ya cubren los tests de `platform/`. Solo prueba lo que se ve en el contenedor: que la imagen arranca y sirve, el puerto desde fuera ("Puerto asignado"), las señales con la app como PID 1 ("Segunda señal") y el usuario no root. Corre en `task check` (`task contract`), en local y en la CI; el contenedor llega a Postgres por la red del compose, sin `--network host`. Sin `contractapp`, modo binario ni "Sin shell" (lo garantiza distroless) |
| 5a | Normas | `CLAUDE.md`, `.claude/rules/*`, `docs/soluciones.md`, `docs/runbooks/github.md`, `openspec/config.yaml` | **Hecha** en la change `base-norms` (28-11-2026), con todo lo de abajo. **`AGENTS.md`** con lo que no se deduce del repo (134 líneas). **`docs/base/`**: `bd`, `seguridad`, `herramientas` y `verificacion`. **Revisión de código** antes de cada PR, con la skill `revisar-codigo` y el enlace `.claude/skills`. **`openspec/config.yaml`** adaptado. **Hallazgo 8** corregido. **No se traen**: `go-modern` (lo cubre el linter `modernize`), `.claude/settings.json` (`main` la protege GitHub y no hay nube), el runbook (ya aplicado), la spec `platform-quality-gate` (ya es `quality-gate`), Monitorización y las premisas de despliegue (pieza 6). La primera revisión mensual encontró vulnerabilidades con corrección en dependencias de `tools/go.mod`, que van en una rama `fix/` aparte (`docs/base/herramientas.md`) |
| 5b | Docs del proyecto | — | Plantillas de `docs/proyecto/` (`objetivo`, `arquitectura`, `infraestructura`, `aprendizajes`), skill `iniciar-proyecto`, test de `POR-RELLENAR`, rellenarlas para go-root y reducir este documento a registro |
| 6 | Skill `deploy-gcp` | `docs/despliegue/gcp-lab.md`, `deploy/lab/`, spec `platform-lab-deployment` | Conocimiento, no infraestructura. Las trampas del arranque del 27-11 están verificadas; el primer `apply` llegó a crear 25 de 39 recursos |
| 7 | Cierre | — | Archivar `fde-platform` en GitHub |

**Siguiente (28-11-2026): la pieza 5b (docs del proyecto).** El E2E con chromedp se aplazó (fila E2E de la sección 2). Las piezas 1 a 4 están hechas y archivadas (specs `quality-gate`, `image-contract` y `app-home`), y la 5a, hecha en `base-norms`. Para trabajar en local hace falta el Postgres del compose (`task db:up`). Si sigue en marcha el de `fde-platform` (`fde-platform-db-1`), hay que pararlo antes, porque usan el mismo puerto.

## 5. Pendiente de verificar

1. ~~Que Claude Code sigue el enlace `.claude/skills → ../.agents/skills`.~~ Resuelto el 28-11-2026 (change `base-norms`): la skill `revisar-codigo` carga desde `.claude/skills/revisar-codigo`.
2. ~~Que `CLAUDE.md` con `@AGENTS.md` carga bien.~~ Resuelto el 28-11-2026: `/memory` muestra `AGENTS.md` cargado a través de `CLAUDE.md`.
3. ~~Para qué herramientas genera comandos `openspec init`.~~ Resuelto el 28-11-2026: OpenSpec 2.1.1 instala las skills en `~/.claude/skills/` y `~/.agents/skills/` (usuario, no repo).
4. No crear `GEMINI.md`, por la precedencia dudosa en Antigravity.
5. Lo que leen pi y Antigravity (consultado el 28-11-2026): pi lee `AGENTS.md` (o `CLAUDE.md`) y las skills de `.agents/skills/`. Antigravity lee `AGENTS.md` o `GEMINI.md`, `.agents/rules/` y `.agents/skills/<nombre>/SKILL.md`.
6. **Al crear el primer proyecto** (inminente): decidir si el test de contrato (`apps/app-seed/contract_test.go`) sube a `platform/` como librería o se queda como receta que cada proyecto copia (regla de los dos).

## 6. Cómo trabajar con Pol

En `AGENTS.md` ("Cómo trabajar con Pol", "Agentes" y "Gate") desde la change `base-norms` (28-11-2026).
