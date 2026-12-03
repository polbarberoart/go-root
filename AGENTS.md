# go-root

Base agnóstica para desarrollar apps con Go, templ, htmx y PostgreSQL trabajando con agentes. Qué es y por qué existe: [decisiones](docs/base/decisiones.md), sección 1.

**En español**: textos, documentación y comentarios. Identificadores en inglés.

**Qué va en este fichero**: solo lo que no se encuentra leyendo el repo, o lo que habría que redescubrir en cada sesión, en menos de 200 líneas. Lo de un solo tema va en `docs/base/`, y lo que dice el código (stack, carpetas, versiones, comandos) no se repite aquí. El criterio viene de *"Only write down what Claude can't find by reading the repo"* (code.claude.com/docs/en/best-practices, consultada el 28-11-2026).

## Índice de documentos

Todo `.md` de `docs/` está aquí; lo comprueba `TestRepoDocsIndexComplete`.

| Documento | Para qué | Léelo cuando… |
|---|---|---|
| [docs/base/decisiones.md](docs/base/decisiones.md) | Registro de decisiones de la base go-root: qué se decidió, por qué y qué está abierto | propongas un cambio a la base, dudes del porqué de una norma o vayas a decidir algo de sus decisiones abiertas (importes, sesiones, auth, gráficos, IA…) |
| [docs/proyecto/objetivo.md](docs/proyecto/objetivo.md) | Contexto del proyecto: problema, usuarios, datos, presupuesto, quién lo mantiene | empieces una sesión y antes de proponer cualquier añadido: contra él se justifica |
| [docs/proyecto/arquitectura.md](docs/proyecto/arquitectura.md) | Apps del proyecto, integraciones, identidad y excepciones a la base | diseñes una app, una integración o algo que toque identidad o roles |
| [docs/proyecto/infraestructura.md](docs/proyecto/infraestructura.md) | Nube, entornos, despliegue, secretos, avisos y copias del proyecto | toques el despliegue, los secretos o algo que dependa de dónde corre la app |
| [docs/proyecto/decisiones.md](docs/proyecto/decisiones.md) | Registro de decisiones propias del proyecto | propongas algo, para no contradecir lo ya decidido, y al tomar una decisión |
| [docs/proyecto/aprendizajes.md](docs/proyecto/aprendizajes.md) | Trampas y lecciones del proyecto, y si suben a go-root | algo falle o sorprenda, y al cerrar una change |
| [docs/base/bd.md](docs/base/bd.md) | Datos, esquema, migraciones, roles de BD y sus trampas | toques migraciones, queries, `platform/db`, `platform/migrate` o el esquema de una app |
| [docs/base/seguridad.md](docs/base/seguridad.md) | Modelo de amenaza y cómo se cumple cada parte | diseñes o revises algo que toque rutas, autorización, datos personales, secretos, dependencias o lo que llega al navegador |
| [docs/base/herramientas.md](docs/base/herramientas.md) | Dónde vive cada herramienta, criterio de versiones, cuándo se suben, revisión mensual y trampas | añadas, subas o fijes una herramienta, una dependencia o una imagen |
| [docs/base/verificacion.md](docs/base/verificacion.md) | Lo que los tests y el gate no ven, y cómo se compensa | escribas tests, cierres una change o dudes de si algo está cubierto |

En go-root, `docs/proyecto/` son plantillas sin rellenar: cada proyecto las rellena con la skill `iniciar-proyecto`.

Cada app tiene su `apps/<app>/AGENTS.md` con sus datos (dominio, roles, rutas, cómo arrancarla), **nunca normas**: las normas están aquí y en `docs/base/`.

## Gate

`task check` (o, sin `task` instalado, `go -C tools tool task --dir .. check`) decide si un cambio entra. Necesita el Postgres del compose (`task db:up`) y Docker. `task setup` activa el hook de pre-push, que lo ejecuta antes de cada push. La CI ejecuta `task ci` en cada PR.

Un cambio no está terminado hasta que el gate pasa y se ha leído su código de salida: nunca `task check | tail && git commit` sin `set -o pipefail`.

## Principios

- **La seguridad es una restricción, no una prioridad que se negocia.** Entre las opciones seguras, por este orden: robustez, estabilidad, minimalismo y facilidad de despliegue y mantenimiento.
- **Nivel sénior, sin atajos.** Entender el porqué, valorar de verdad las alternativas y elegir la solución más simple que sea segura y que se pueda mantener durante años.
  - Lo que se construye, se construye entero: test, error tratado y límite.
  - Lo que queda sin cobertura automática se dice y se anota.
  - **Avisar a Pol** cuando una petición choca con estos principios o cuando hay una opción mejor.
- **Lo que se puede imponer, se impone** con el compilador, el linter o un test. Una regla que solo vive en un documento acaba saltándose.
- **Agnóstico respecto a la nube.** La app no sabe dónde corre. La base es desplegable, no desplegada: la infraestructura es de cada proyecto.
- **Escalar por diseño, no por adelantado.** Las apps no guardan estado en memoria ni en disco local, así que escalan en horizontal. Colas, cachés o réplicas, solo con un caso real.

## Proporcionalidad

La sobreingeniería no es solo de código: también de arquitectura, infraestructura y seguridad. Cada solución parte de lo mínimo que cumple el contexto real del proyecto (usuarios, criticidad de los datos, presupuesto, quién lo mantiene) y cada añadido se justifica. **No se construye nada que nadie necesite todavía**: ni API sin su primer llamador real, ni abstracciones de un solo uso, ni proceso o herramientas sin un fallo concreto, ocurrido, que habrían evitado. Ante un problema, primero lo más barato. Antes de proponer, responde por escrito:

- ¿Qué escenario falla si no añado esto?
- ¿Hay dos usos reales de esta abstracción?
- ¿Qué fallo ocurrido evita esta herramienta o este proceso?
- ¿Qué riesgo del contexto del proyecto justifica esta pieza de arquitectura, infraestructura o seguridad?
- ¿Está demostrado o solo razonado? Quita la pieza y ejecuta los tests o reproduce el caso: que pasen los tests solo prueba que sobra si hay un test que ejercite ese fallo; si el riesgo es real y falta el test, se añade el test, no se borra la pieza.

El método para aplicar estas preguntas al diseñar (lista "Más adelante", señales de alarma), al implementar y al revisar (tabla de hallazgos) es la skill **`minimalista`** ([polbarberoart/skill-minimalista](https://github.com/polbarberoart/skill-minimalista)), instalada en el usuario como las de OpenSpec. Sin ella, estas preguntas bastan; en diseño no se responden dos cuestionarios distintos.

El contexto del proyecto está en `docs/proyecto/objetivo.md`; en go-root, que no es un proyecto, en `docs/base/decisiones.md`, sección 1. En un proyecto, si `objetivo.md` sigue siendo una plantilla sin rellenar, se rellena antes con la skill `iniciar-proyecto`; en go-root no se rellenan.

En cada revisión: ¿qué código se puede borrar sin que falle ningún escenario? Todo código debe estar defendido por un escenario.

## Stack: lo que no se ve en el código

- **Sin** Node, npm, SPA, Alpine.js ni ORM en las apps ni en las imágenes. Sin framework web: `net/http` estándar. Para lo que es solo del navegador, HTML nativo o JS mínimo en scripts con nonce.
- **Excepciones**: solo si un caso concreto lo exige, y justificadas en su change.
  - **JS de terceros** (gráficos, escáner de códigos): guardado en el repo con su checksum, servido desde el propio dominio y compatible con la CSP sin `unsafe-eval`.
  - **SQL dinámico** que sqlc no puede expresar: pgx dentro del paquete de la funcionalidad, siempre con parámetros, columnas de ordenación desde una lista blanca y con su test contra Postgres.
  - **Móvil**: una PWA servida por la misma app. **Escritorio**: la web.
  - **Python**, para datos o ETL donde sea claramente mejor: como servicio aislado en `services/<nombre>/`, nunca dentro de una app. Llamar a un LLM no es motivo: se hace en Go.
- **Shell o Go**: shell para pegamento corto, unas pocas líneas que encadenan comandos (`#!/bin/sh`, POSIX). Go cuando hay lógica que merece tests o que debe comportarse igual en macOS y Linux.

## Arquitectura

- **Cada app agrupa su `cmd/` y su `internal/` en `apps/<app>/`**, para que el compilador impida que una app importe otra. Es una variación deliberada de go.dev/doc/modules/layout: **no se normaliza a un `cmd/` raíz.**
- **`platform/` nunca importa `apps/`** (depguard) ni contiene nada propio de una app. Una pieza nace en la app que la necesita y sube a `platform/` cuando la necesita una segunda (regla de los dos, `docs/base/decisiones.md`, fila "Piezas"). Cada app tiene su BD.
- **Organización por funcionalidad, no por capas.**
  - Los handlers llaman directamente a las queries de sqlc.
  - La lógica de negocio no trivial va en funciones puras dentro del paquete de la funcionalidad, que se prueban sin HTTP ni BD.
  - Los estados de un documento se definen en **una tabla de transiciones**.
  - Si la misma regla se aplica desde varios handlers, o una operación encadena queries con invariantes, se escribe una función de servicio **dentro de su propio paquete**. Nunca una capa global ni interfaces de repositorio.
- **Nombres de paquete** cortos y concretos: sin `util`, `common` ni `models`, sin repetir el nombre del paquete (`invoice.Handler`) y sin chocar con los de `platform/`.
- **Dependencias externas** (IA, ficheros, colas): detrás de una interfaz mínima, con un proveedor por configuración. La app nunca importa el SDK de una nube.
- **Rebanadas verticales**: cada change deja algo nuevo funcionando de punta a punta, por fino que sea, en vez de completar capas que nada usa todavía.
- **El arranque nunca migra ni escribe datos** (spec `image-contract`): las migraciones solo las aplica el subcomando `migrate`.

## Seguridad

El modelo de amenaza y cómo se cumple están en `docs/base/seguridad.md`. Lo firme:

- **Denegación por defecto, impuesta por la herramienta**: cada ruta declara su regla de acceso, y una ruta pública es explícita. El registrador que lo impone llega con el primer proyecto que tenga rutas privadas (`docs/base/decisiones.md`, "Alcance de la base").
- **Autorización sobre el objeto**: la query filtra por el ámbito del usuario. "No existe" y "no es tuyo" dan el mismo 404. Ocultar un botón no es control de acceso.
- **Aislamiento**: cada proyecto tiene su repo, su despliegue, su BD y sus credenciales. go-root es público: nada de clientes aquí, nunca; lo que sube de un proyecto se anonimiza.
- **Ningún secreto** en la salida de un comando, en un commit, en un documento, en los logs ni en variables de entorno en claro dentro del repo (excepción: las credenciales de desarrollo del compose).
- **Sin código de demostración en las apps**; los dobles de prueba, solo en los tests. El login de desarrollo, solo con el build tag `dev`.

## Proceso

- **SDD con OpenSpec.**
  - **Change**: para funcionalidad nueva o un cambio de esquema o de seguridad.
  - **Rama `fix/<qué>`**: para un bug, un texto o un refactor sin cambio de comportamiento, con este orden: test que falla → arreglo → `task check` → revisión (y `minimalista` al final sobre diff y hallazgos) → PR.
  - **Documentación**: en la rama de la change a la que va ligada, o en una rama `docs/`.
- **Ciclo de una change:**
  1. `/opsx:explore` (sin código, hasta cerrar las preguntas) → `/opsx:propose` → `openspec validate` → **aprueba Pol**. El primer commit de la rama son solo los artefactos aprobados.
  2. `/opsx:apply`, tarea a tarea: test que falla → código → test del paquete → `[x]` en `tasks.md` → commit. Con esquema, antes: migración → queries → `task gen`. Si durante una tarea aparece un caso no previsto que exige maquinaria propia, una abstracción nueva o multiplica el tamaño esperado, se aplica `minimalista` (modo implementar) y se para a preguntar a Pol.
  3. **Mutación a mano en lo crítico** (autorización, fugas de datos, contrato de la imagen e invariantes de datos): romper la línea que cumple la regla, comprobar que el mutante compila y que algún test falla, restaurar, y anotar en el commit qué se rompió y qué test lo detectó. Más en `docs/base/verificacion.md`.
  4. **Cierre**: cada escenario tocado tiene su `// Escenario: <capacidad> › <requisito> › <escenario>`, revisión de código (abajo) y `task ci`. Después, `/opsx:archive`, en su propia rama `docs/` una vez fusionada la PR.
  5. **PR** → revisión de Pol (**toda migración se revisa a mano**) → la fusiona Pol.

  Las tareas de cierre llegan a cada `tasks.md` por las reglas de `openspec/config.yaml`. Los procedimientos de `/opsx:*` no se editan: OpenSpec los regenera.

  **En pi y Antigravity**, los `/opsx:*` son skills: `/opsx:explore` → `openspec-explore`, `/opsx:propose` → `openspec-propose`, `/opsx:apply` → `openspec-apply-change`, `/opsx:archive` → `openspec-archive-change`. No están en el repo: `openspec init` las instala en el usuario (`~/.agents/skills/`; `docs/base/decisiones.md`, fila "OpenSpec").
- **Revisión de código, paso fijo antes de abrir cada PR** (sea de una change o de una rama `fix/`), en este orden:
  1. **Revisión** del diff completo contra `main`: errores de lógica, seguridad contra `docs/base/seguridad.md` y código que sobra. Cada hallazgo se comprueba en el código, con un servidor o un proceso real si depende de `net/http`. **En Claude Code, `/code-review`; en pi y Antigravity, la skill `revisar-codigo`** (`.agents/skills/`).
  2. **`minimalista` sobre el diff y los hallazgos**: se recorta lo que sobra y se filtran los hallazgos y sus arreglos. No se descarta un hallazgo que nombre un fallo concreto sin haberlo comprobado antes en el paso 1; solo se descartan los que no nombran una consecuencia real o cuyo arreglo es desproporcionado, con su motivo.
  3. **Se enseña todo a Pol** (incluidos los descartados y su motivo), y lo que queda se corrige con el test en rojo primero o se anota en `tasks.md` con su decisión. La tabla de `minimalista` va en la descripción de la PR solo si hubo recortes o descartes; si no, basta una línea indicándolo.
- **Tamaño**: una change es una fase con valor propio. Se parte antes de que Pol la apruebe si pasa de 10 deltas de spec, de unas 400 líneas de código de producción o de un paquete nuevo en `platform/`. Son señales: si se superan, se justifica en la proposal.
- **Tests existentes modificados, a la vista**: la descripción de la PR lista los `*_test.go` que ya existían y han cambiado, cada uno con su motivo; si no hay ninguno, se dice. El comando y el porqué, en `docs/base/verificacion.md`.
- **El estado vive en `tasks.md` y en git**, nunca en la conversación.
  - **Al empezar una sesión**: `openspec list`, `git status`, el `tasks.md` de la change en curso y `task setup` si falta el hook.
  - **Al terminar**: `tasks.md` al día y todo commiteado.

## Cómo trabajar con Pol

- **Al empezar una sesión o una fase**, antes de crear o ejecutar nada, se le cuenta en lenguaje llano en qué punto está, qué se hizo antes y qué se va a hacer. Puede venir de días sin abrir el proyecto.
- **Ficha al empezar cada fase** (un grupo `## N.` de `tasks.md`, o un trabajo de varios pasos fuera de `/opsx:apply`), antes de cambiar ningún fichero, en viñetas breves:
  - qué se va a hacer y para qué;
  - qué ficheros se crean o cambian;
  - los términos o técnicas nuevas, explicados;
  - las decisiones que se toman sin preguntarle.
- **Si la fase toca seguridad, esquema de BD o dependencias nuevas**, la ficha va en un mensaje sin escrituras y se espera su "ok" explícito. Una decisión de esos temas que aparezca dentro de la fase y no estaba en la ficha se le consulta al surgir, antes de escribirla.
- **Pol viene de Azure**: al explicar algo de una nube, se da el equivalente de Azure.

## Agentes

- **Nube en solo lectura.** Nunca se crean, cambian o borran recursos, ni se asignan permisos o se aprueban despliegues, salvo con permiso explícito de Pol para esa operación.
- **Git**: se empuja siempre de forma explícita a una rama (`git push -u origin <rama>`). Nunca a `main`, y nunca se fusionan PRs: las fusiona Pol. GitHub protege `main` (PR obligatoria y CI en verde).
- **Ajustes de GitHub**: nada se cambia sin el permiso explícito de Pol.
- **Antes de una acción con efectos fuera del repo**, se explica qué se va a hacer y qué se espera.
- **Sin subagentes** salvo que Pol los pida. Excepción: `/code-review` en Claude Code, que puede lanzarlos para la revisión antes de la PR.

## Fuentes

- **Toda decisión de arquitectura o diseño se contrasta antes con la fuente oficial** de la versión fijada (APIs de Go: `go doc`; seguridad: go.dev/doc/security y OWASP). Si la página tiene más de un año, se confirma en otra fuente oficial o se marca como no confirmada.
- **La fuente y la fecha de consulta se anotan** donde se escribe la decisión. La memoria del modelo propone, nunca decide.
- **Las decisiones se escriben en el documento al que afectan**: `docs/base/` para las normas y las decisiones de la base (`docs/base/decisiones.md`), `docs/proyecto/` para las de cada proyecto y el design para la change. La memoria propia de cada agente, si la tiene, solo apunta a ellos.
- **Al descubrir una trampa nueva**, se añade a la sección "Trampas" de su documento de `docs/base/`, con la fecha.
