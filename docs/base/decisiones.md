# Decisiones de go-root

Registro de decisiones de la base: qué se decidió, por qué y qué sigue abierto. Las normas que salen de ellas están en `AGENTS.md` y en `docs/base/`; aquí está el porqué. Empezó como el traspaso desde `fde-platform` (28-11-2026). Una decisión nueva se añade a la sección 2, con fecha y motivo, y el detalle queda en su change.

## 1. Qué es go-root y por qué existe

**Base agnóstica** para desarrollar apps con el stack elegido (Go, templ, htmx, PostgreSQL) trabajando con agentes: código común, app plantilla, gates, flujo de trabajo y harness agéntico. Es la herramienta de trabajo de Pol (FDE independiente) a largo plazo: una "navaja suiza" sobre la que construir sus desarrollos.

**Origen.** `fde-platform` (github.com/polbarberoart/fde-platform) era la misma idea, pero su hoja de ruta decía que la base estaba "terminada cuando la demo se despliega en `dev` y `pro`" en un laboratorio de Google Cloud. Esa frase ató la base a una infraestructura concreta: OpenTofu, IAP, Cloud SQL, federación de GitHub. El 28-11-2026, con el primer `apply` a medias, Pol decidió:

- **La base es "desplegable", no "desplegada".** Termina en el **contrato de la imagen probado en local**. La infraestructura y el despliegue son de cada proyecto.
- **Lo aprendido al desplegar sube a la base como conocimiento** (una skill por nube), no como infraestructura. Revisado el 28-11-2026: la de Google Cloud se descartó (fila "Despliegue" de la sección 2).
- No fue cansancio: el objetivo es una base sin sesgos de una infra concreta.

**No es una "software factory".** Comparte el principio *"la máquina produce, el estándar decide"*: los gates deciden, no el agente. Pero el flujo es de **pareja**, con diálogo y revisión continua en cada fase, y por eso la PR llega casi revisada. Pol lo valora y se mantiene.

## 2. Decisiones cerradas

| Tema | Decisión |
|---|---|
| Repo | **Público, licencia MIT.** Nada de clientes aquí, nunca; lo que sube de un proyecto se **anonimiza**. Ventajas: protección de `main` gratis (en `fde-platform` no había, por no tener GitHub Pro), módulo Go sin `GOPRIVATE`, CI y CodeQL gratis, escaparate. |
| Proyectos | Cada proyecto en **su propio repo privado**, creado desde go-root (plantilla de GitHub; más adelante, la CLI). **Descartado el monorepo** (Pol, 29-11-2026): si algún cliente pide acceso o propiedad de su repo no se puede arriesgar, y cada repo aísla también lo que ve el agente. Los proyectos nutren go-root por **PR de extracción**. |
| Código común | En **`platform/`** (no `internal/`), para que los proyectos lo importen con versión. **v0.x**: sin promesa de compatibilidad hasta que lo use un segundo proyecto. depguard: `platform/` nunca importa `apps/`. **No es un framework** (Pol, 29-11-2026): solo tipos estándar en las firmas (`http.Handler`, `*slog.Logger`, `*pgxpool.Pool`, `context.Context`), `main.go` explícito y únicamente invariantes operativos o de seguridad repetidos en 2+ proyectos; piezas de negocio o con SDKs pesados (p. ej. pasarelas de pago) van como receta o módulo aparte. |
| Actualización de proyectos | **Pospuesto al Proyecto 2** (Pol, 29-11-2026, por proporcionalidad / regla de los dos): en el Proyecto 1 `platform/` se lleva copiado para iterar rápido mientras nacen el registrador de rutas, OIDC y auditoría, y las skills genéricas pueden vivir en `~/.agents/skills/` (estándar *Agent Skills*, `agentskills.io`, consultada el 29-11-2026). Al arrancar el **Proyecto 2**: **(1) `platform/` sube a su propio repo público Go** (p. ej. `go-root-platform`, en `v0.x`, siguiendo *"one module per repository"*, `go.dev/doc/modules/managing-source`, consultada el 29-11-2026), dejando `go-root` como plantilla pura. Descartado el módulo raíz (su `go.mod` lleva `templ` 0.x y `tool templ`, que entran en el grafo MVS del consumidor; comprobado con Go 1.27.4 y `go.dev/ref/mod`, 29-11-2026), descartado un submódulo `platform/go.mod` dentro de `go-root` (duplica el gate y rompe `Dockerfile` y `task contract` al usar la plantilla) y descartados `git submodule`, `git subtree` y `go.work` como distribución (`go.work` es solo para desarrollo local; `go.dev/ref/mod#workspaces`, 29-11-2026). Dependabot solo dispara *security updates* inmediatas ante avisos revisados por GitHub (`docs.github.com`, 29-11-2026), así que sirve de red de seguridad (excluyendo el módulo propio del `cooldown`), pero los arreglos urgentes de seguridad se propagan ese mismo día con `go get`. **(2) Harness y ficheros no Go** (`AGENTS.md`, `docs/base/`, `.agents/skills/`, `.githooks/pre-push`, `.editorconfig`): un mini `go tool` (`goroot sync`, ~60–80 líneas con `//go:embed`, fijado en `tools/go.mod`; `go doc embed`, 29-11-2026) que sobrescribe de forma determinista solo lo que es 100 % de la base, sin merges de tres vías sobre ficheros propios del proyecto (`Taskfile.yml`, `Dockerfile`, `.golangci.yml`, `docs/proyecto/`). En `AGENTS.md`, o los proyectos no lo editan (todo lo propio va en `docs/proyecto/` y `apps/<app>/AGENTS.md`), o usa un bloque delimitado. |
| App plantilla | **`apps/app-seed`**, desde la demo de `fde-platform` (fases 1 y 2). Sustituye a `contractapp`, que no se trae: los tests del contrato apuntan a app-seed. |
| Alcance de la base | Gate de calidad · contrato de la imagen · app-seed · registrador de rutas con regla de acceso obligatoria + endurecimiento HTTP · **auth OIDC genérica** · **auditoría base** (ampliable por proyecto) · **E2E con chromedp** · harness. **Aplazados al primer proyecto que los necesite** (Pol, 28-11-2026, a raíz del hallazgo 12 de la auditoría externa): el registrador con el endurecimiento HTTP, la auth OIDC y la auditoría base, como ya el E2E. Diseñados sin una app con rutas privadas ni un proveedor de identidad real, se harían a ciegas; nacen en el primer proyecto y suben a `platform/` por la regla de los dos. Sus normas siguen en `seguridad.md`. Mientras tanto, app-seed pone sus cabeceras básicas (`nosniff`, `no-referrer`) en un middleware propio. |
| Fuera de la base | Infraestructura y despliegue (→ cada proyecto; fila "Despliegue") · ficheros, IA y colas (→ piezas, cuando una app real los necesite) · módulos de negocio. |
| E2E | **chromedp**: *"No Node, Selenium or WebDriver"*, solo la librería estándar y `cdproto`; solo Chrome. Descartado playwright-go: su componente incluye *"a Node.js runtime … (around 50MB)"*, y la norma es sin Node. Versión: se fija al implementarlo. **Aplazado** (28-11-2026, con Pol): en app-seed no detectaría ningún fallo ocurrido ni que no se cubra más barato (una página con un botón y sin lógica de JavaScript; las rutas de `main.go` las cubre el contrato de la pieza 4), y costaría Chrome en cada pre-push y en la CI, fragilidad y el ruido de Dependabot (cdproto sacó unas 30 versiones en octubre y noviembre de 2026). Llega con el primer flujo de navegador real: la auth OIDC (login, redirecciones, cookie de sesión) o la primera app con formularios htmx. Mientras tanto, la CSP con htmx se comprueba a mano: `task run`, pulsar el botón y mirar la consola. |
| Piezas (el "Lego") | Tres niveles: **librería** (se importa: auth, auditoría) · **receta** (skill con diseño, specs, código de referencia y tests como checklist; se reconstruye adaptada en la otra app) · **conocimiento** (skill de trampas). **Regla de los dos**: algo nace en la app que lo necesita y sube cuando lo necesita una segunda; la segunda app decide si es librería o receta. Las piezas de negocio, con más cautela. |
| Multiagente | Pol trabaja con Claude Code, pi y Antigravity. Tres capas: **1** determinista (vale para todos) · **2** estándar (`AGENTS.md`, `.agents/skills/`, `docs/`, `openspec/`) · **3** adaptadores finos por herramienta. Una norma se escribe **una vez**, en la capa 2; la capa 3 solo apunta. |
| Reglas por ruta de Claude | **No.** Lo más simple e igual para todos los agentes: el índice de `AGENTS.md`. |
| OpenSpec | Se usa (es el flujo de pareja). **Solo se configura `openspec/config.yaml`**, que es su punto de extensión oficial. **Nunca se editan los ficheros que genera** (comandos y skills de `/opsx:*`): en `fde-platform` se hizo y fue un error. OpenSpec 2.1.1 instala las skills **en el usuario** (`~/.claude/skills/` y `~/.agents/skills/`), no en el repo: en el repo solo quedan `openspec/config.yaml`, `specs/` y `changes/` (comprobado tras `openspec init`, 28-11-2026). Por eso sobra el check de "ficheros generados intactos". |
| Proporcionalidad | **La sobreingeniería no es solo de código**: también de arquitectura, infraestructura y seguridad. Sin renunciar a la disciplina ni a las buenas prácticas, cada solución se dimensiona según el contexto real del proyecto (usuarios, criticidad de los datos, presupuesto, quién lo mantiene). Ejemplo: una app interna de una pyme de 10 personas sin datos críticos quizá no necesita Entra ID con SSO y MFA. Menos es más, como el stack. Ese contexto se escribe en `docs/proyecto/objetivo.md` y es contra lo que se justifica cada añadido. |
| Shell | **Se admite shell como pegamento corto** (unas pocas líneas que encadenan comandos); **Go cuando hay lógica** que merece tests o que debe comportarse igual en macOS y Linux. Sustituye a la prohibición de `.sh` de `fde-platform`, que entró como norma de estilo sin un fallo detrás (CLAUDE.md, 21-11-2026), obligó a rodeos (instalador de ~1.000 líneas, hook compilado en Go) y no protegía nada: solo miraba la extensión, y los comandos del `Taskfile` ya son shell. |
| Versiones | Cada dependencia y herramienta en la última versión estable **con al menos un mes publicada** (la misma espera que Dependabot), verificada en su fuente oficial con la fecha anotada. **Excepción**: los parches de Go (1.27.x), las versiones menores de PostgreSQL (18.x) y los digests de distroless (no tiene versiones: Google la reconstruye cada pocos días con los parches de seguridad de Debian; decidido con Pol el 28-11-2026) no esperan, porque solo traen correcciones de errores y de seguridad. **En Dependabot (actualizado con Pol el 29-11-2026, PR #24)**: la imagen de Postgres del compose espera 1 día para las menores `18.x` e ignora `version-update:semver-major` (`docs.github.com`, "Dependabot options reference", consultada el 29-11-2026) para mantener paridad con las nubes de despliegue (PostgreSQL 19.0 salió el 19-11-2026 y sigue en *preview* en Azure; `postgresql.org` y `learn.microsoft.com`, 29-11-2026). |
| Falsos positivos de gitleaks | En `.gitleaksignore`, cada uno con su motivo y **sin commit** (`fichero:regla:línea`), para que valgan aunque la PR se fusione con squash. Nunca un comentario en el código (`--ignore-gitleaks-allow`). |
| Revisión de código | **Paso fijo antes de abrir cada PR**: revisar el diff completo de la change (errores de lógica, seguridad, código que sobra) y corregir lo real, con test en rojo primero. Faltaba en el flujo: la primera revisión (`/code-review` sobre `d39279a..main`, 28-11-2026) encontró 8 hallazgos en código traído de `fde-platform`; 1, 2, 3 y 5 se corrigieron en la change `platform-review-fixes`. **Montada en la change `base-norms`** (pieza 5a): la norma en `AGENTS.md`, la skill `revisar-codigo` en `.agents/skills/` para pi y Antigravity (Antigravity no trae revisión de código propia, solo un panel para revisar a mano; consultado el 28-11-2026 en antigravity.google/docs) y la tarea de cierre en `openspec/config.yaml`. En Claude Code, `/code-review`. Una sola revisión, del diff completo, antes de la PR. |
| Auditoría externa | Cuando la base esté lista y antes del cierre (pieza 7), **otro agente con otro modelo** (Antigravity con Gemini; propuesto por Pol el 28-11-2026) audita el repo entero, en solo lectura. Da un segundo punto de vista (otro modelo tiene otros sesgos; `docs/base/verificacion.md`) y prueba la capa multiagente: que las normas se entienden sin Claude, solo con `AGENTS.md`, `docs/base/` y la skill `revisar-codigo`. Los hallazgos se corrigen por el flujo normal. **Hecha el 28-11-2026**: 21 hallazgos, en la sección 4 ("Auditoría externa (28-11-2026)"). Las normas se entendieron sin Claude; confundieron el alcance de la base, el vocabulario de Claude Code y un sandbox sin loopback. |
| Hallazgos en espera | De la revisión del 28-11-2026, a la espera de un fallo real (proporcionalidad): **4**, el apagado no cancela las peticiones largas (SSE, *long polling*), y cada despliegue acabaría en "drenaje incompleto" (`BaseContext` en `server`); **6**, un pánico antes de escribir envía el 500 con las cabeceras que el handler ya había puesto (`Content-Encoding`, `Set-Cookie`); **7**, `TestRepoGoMatchesToolchain` falla con `GOEXPERIMENT` por el sufijo de `runtime.Version()`. El **8** (comentarios que citaban documentos de `fde-platform`) se corrigió en `base-norms`. |
| Normas | `AGENTS.md` solo lleva lo que no se encuentra leyendo el repo, en menos de 200 líneas (*"Only write down what Claude can't find by reading the repo"*, code.claude.com/docs/en/best-practices, consultada el 28-11-2026; verificado con Pol). Las normas de un tema van en `docs/base/`, y el índice dice cuándo leer cada una. Sin guías generales de Go, htmx o templ: el modelo ya los conoce. Una sección de trampas solo cuando haya que corregir lo mismo dos veces (vigilancia de htmx 4 en `docs/base/herramientas.md`). |
| Métricas y KPIs | **No son norma de la base** (Pol, 28-11-2026): cada proyecto decide según su `objetivo.md`. Seguramente los traerán todos; el patrón se extrae cuando se diseñen para el primero. |
| Docs del proyecto | `docs/proyecto/` contiene **plantillas sin rellenar**: `objetivo.md`, `arquitectura.md`, `infraestructura.md`, `decisiones.md` y `aprendizajes.md` (con la columna "¿sube a go-root?"), indexadas en `AGENTS.md`. go-root no las rellena para sí: su contexto está en este documento y en `AGENTS.md`. Un proyecto las hereda y las rellena con la skill **`iniciar-proyecto`**, que también sirve para actualizarlas: son documentos vivos, que cambian con el cliente y el proyecto. **Sin test de `POR-RELLENAR`** (Pol, 28-11-2026): que estén "rellenas" no dice si el contexto es bueno, y vigilarlo sería sobreingeniería. Este registro vive en `docs/base/` para que un proyecto no lo herede como suyo (change `project-docs`). |
| Índice | `AGENTS.md` lleva una tabla *documento · para qué · léelo cuando…*. Un **test** falla si un `.md` de `docs/` no está en el índice o si el índice apunta a un fichero que no existe. |
| Despliegue | **Ni skill por nube ni premisas de despliegue en la base** (Pol, 28-11-2026). La skill `deploy-gcp` (pieza 6) aportaba menos de lo que costaba: el despliegue en Google Cloud llevó media tarde, y si un proyecto lo necesita se vuelve a aprender con la documentación vigente, que una skill escrita hoy no tendría. Las premisas de `fde-platform` (dos entornos, comprobador externo, WAF…) decidían por adelantado lo que cada proyecto decide según su contexto: lo pide la plantilla `docs/proyecto/infraestructura.md`, y la capa de borde ya está en `docs/base/seguridad.md`. El runbook y el OpenTofu del laboratorio siguen en `fde-platform` (`e05c563`), que se archivará en solo lectura (pieza 7). El laboratorio de Google Cloud está borrado. |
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

**Llegan con su pieza**: integración, `db:up` y `docker-compose.yml` (pieza 2, hecha) · sqlc y templ en `check:gen`, JS de terceros con checksum y depguard `platform/` nunca importa `apps/` (pieza 3, app-seed, hecha) · E2E con chromedp (aplazado hasta el primer flujo de navegador real; fila E2E de la sección 2) · Go del Dockerfile, contrato y Dependabot de docker (pieza 4, hecha) · `.gitleaksignore`, con el primer falso positivo.

**Descartado**: test de `POR-RELLENAR` (fila "Docs del proyecto" de la sección 2) · prohibición de `.sh` y su test · instalador `setup` y `tools/binaries.json` · `prepush` en Go · test de actions por SHA (lo hace GitHub) · check de ficheros generados de OpenSpec · `tofu` e `infra:*` · test de "FROM sin digest" (lo vigilan Dependabot y la revisión) · **medidor de tamaño por PR**: no detecta la sobreingeniería de arquitectura, infraestructura o seguridad, que es la que importa; la defensa es la proporcionalidad contra `objetivo.md`.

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
| 1 | Capa 1 | `Taskfile.yml`, `tools/go.mod`, `internal/devtools/policy`, `.github/`, `.golangci.yml` y ficheros de editor y git | **Hecha** (change `quality-gate`, PR #2). Nuevos: hook en shell, módulo de golangci-lint y test del índice |
| 2 | `platform/` | `internal/platform/{config,applog,server,db,pgtest,migrate}`, `docker-compose.yml` | **Hecha** (change `platform-base`). Sin `traceparent`/`trace_id`: una app monolítica no tiene servicios que correlacionar |
| 3 | app-seed | `apps/demo` (fases 1 y 2) y la spec `demo-home` | **Hecha** (change `app-seed`). Hora en UTC: una base agnóstica no fija zona |
| 4 | Contrato de la imagen | `Dockerfile`, `.dockerignore`, `internal/devtools/contract` | **Hecha** (change `image-contract-docker`), con el alcance reducido: un solo test contra el contenedor (~210 líneas en vez de ~880), solo lo que no cubren los tests de `platform/` |
| 5a | Normas | `CLAUDE.md`, `.claude/rules/*`, `docs/soluciones.md`, `docs/runbooks/github.md`, `openspec/config.yaml` | **Hecha** (change `base-norms`): `AGENTS.md`, `docs/base/`, revisión de código antes de cada PR, `openspec/config.yaml` y hallazgo 8. No se traen `go-modern` (lo cubre `modernize`), `.claude/settings.json` ni el runbook. Las vulnerabilidades de `tools/go.mod` que encontró la primera revisión mensual, en `fix/tools-vulns` |
| 5b | Docs del proyecto | — | **Hecha** (change `project-docs`): plantillas de `docs/proyecto/`, skill `iniciar-proyecto` y este registro movido a `docs/base/`. Sin test de `POR-RELLENAR` |
| 6 | Skill `deploy-gcp` | `docs/despliegue/gcp-lab.md`, `deploy/lab/`, spec `platform-lab-deployment` | **Descartada** (Pol, 28-11-2026), con las premisas de despliegue y la monitorización de `fde-platform`: fila "Despliegue" de la sección 2 |
| 7 | Cierre | — | **Hecha**: auditoría externa (abajo; PRs #18 a #20 y #22) y `fde-platform` archivado en GitHub, en solo lectura (28-11-2026) |

**La base está cerrada.** Lo siguiente es el primer proyecto, que trae lo aplazado de la fila "Alcance de la base" cuando lo necesite. El detalle de cada pieza hecha está en su change (en `openspec/changes/archive/` una vez archivada).

### Auditoría externa (28-11-2026)

Antigravity con Gemini, sobre `main` en `c7bdc0b`, en solo lectura. Los comentarios del código que citan "auditoría externa del 28-11-2026, hallazgo N" apuntan a esta lista. Se corrigió en cuatro ramas: `fix/secret-and-app-role` (#18), `fix/runtime` (#19), `fix/gate` (#20) y `fix/audit-closure` (#22).

1. `config.Secret` se imprimía en claro como campo no exportado de un struct. Corregido (#18): el valor va dentro de una función.
2. `checkAppRole` aceptaba un miembro de un superusuario, de `pg_write_all_data` o, sin herencia, de un rol con `CREATE`. Corregido (#18): se mira cada rol del que es miembro, también `CREATEDB` y `CREATEROLE`.
3. Los `GRANT` de `migrate` corrían sin cerrojo y chocaban (`XX000`). Corregido (#18): bajo el cerrojo de goose.
4. Al fallar `migrate`, la última línea era `exit` y no la de fin de proceso. Corregido (#19).
5. `migrate` no atendía SIGTERM. Corregido (#19): `signal.NotifyContext` en `migrate.Up`.
6. `Flush` del log de peticiones se tragaba el error. Corregido (#19): `FlushError`.
7. Un test pasaba sin que la petición llegara al handler. Corregido (#19).
8. Los tiempos máximos y `ErrorLog` del servidor no tenían test. Corregido (#19).
9. `CheckSchema` no se probaba con el rol de la app. Corregido (#18).
10. La versión de Go solo se comprobaba en un `go.mod`, y `FROM golang` sin etiqueta pasaba. Corregido (#20).
11. `check:gen` no veía un `*_templ.go` sin versionar. Corregido (#20).
12. El alcance de la base no cuadraba con el cierre, y app-seed iba sin cabeceras básicas. Aplazamiento decidido (fila "Alcance de la base") y cabeceras en app-seed (#22).
13. El rol de la app conservaba `USAGE` sobre la secuencia de la tabla de versiones. Corregido (#18).
14. `POST /healthz` llegaba a la app. Corregido (#19): 405, también con rutas no canónicas.
15. `DATABASE_URL` ilegible no se nombraba junto a las demás variables. Corregido (#19), sin el valor.
16. `task ci` corría el contrato sin `-race`. Corregido (#20).
17. Dependabot juntaba golang y distroless y esperaba 30 días con imágenes exentas. Corregido (#20).
18. Tests de apagado con `time.Sleep` a ciegas. Corregido (#19).
19. Etiquetas de escenario y citas desfasadas. Corregido (#18 y #19).
20. Vocabulario solo de Claude Code en `AGENTS.md`. Corregido (#22).
21. Código sin llamador (`RequestID`, `GoString`, `Version`, `Env.Required`). Borrado (#18 y #19).

Además, de la nota final del auditor: la skill `revisar-codigo` dice qué hacer en un sandbox que bloquea loopback o Docker (#22).

## 5. Pendiente de verificar

1. No crear `GEMINI.md`, por la precedencia dudosa en Antigravity.
2. Lo que leen pi y Antigravity (consultado el 28-11-2026): pi lee `AGENTS.md` (o `CLAUDE.md`) y las skills de `.agents/skills/`. Antigravity lee `AGENTS.md` o `GEMINI.md`, `.agents/rules/` y `.agents/skills/<nombre>/SKILL.md`.
3. **Al crear el primer proyecto** (inminente): decidir si el test de contrato (`apps/app-seed/contract_test.go`) sube a `platform/` como librería o se queda como receta que cada proyecto copia (regla de los dos).
4. **Al arrancar el segundo proyecto** (extracción de `platform/` a repo propio y mini `go tool goroot sync`, decidido el 29-11-2026):
   - Cambiar `/goroot` por `/postgres` (o parametrizarlo) en `platform/pgtest/pgtest.go`, que hoy falla si el proyecto cambia `POSTGRES_DB` en `docker-compose.yml` porque `contract_test.go` prohíbe `TEST_DATABASE_URL`.
   - En `.github/dependabot.yml` de los proyectos, añadir `cooldown.exclude` y grupo propio para el módulo de `platform` (recordando que Dependabot no permite dos bloques con el mismo `package-ecosystem` y `directory`; `docs.github.com`, 29-11-2026), y activar *tag ruleset* sobre `v*` en el repo de la librería.
   - Mantener la directiva `go` del módulo librería en la minor más baja activa entre proyectos (`go.dev/doc/toolchain`, 29-11-2026) y comprobar el campo `version` de los logs en `contract_test.go` (porque `-ldflags -X` no avisa si cambia el import path; `go doc cmd/link`, 29-11-2026).
   - Revisar en los repos privados de cliente que GitHub Free incluye Dependabot, pero no protección de `main` ni CodeQL (`docs.github.com`, 29-11-2026).
