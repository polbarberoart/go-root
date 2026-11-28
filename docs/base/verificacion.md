# Verificación

Léelo cuando escribas tests, cierres una change o dudes de si algo está cubierto. Lo que comprueba el gate se ve en `Taskfile.yml` (`task check`). Aquí está lo que el gate no ve y cómo se compensa.

## Tests que dependen de `net/http`

Pánicos, conexiones, buffers, keep-alive y señales se prueban con `httptest.NewServer` o con el proceso real. `httptest.ResponseRecorder` no reproduce cómo se comporta el servidor, y un test con él puede pasar con el código roto. Si un arreglo se apoya en un detalle de la librería estándar (un valor centinela, un código de salida, un buffer), se lee su código en `$(go env GOROOT)/src` y se cita fichero y línea: `go doc` describe la API, no el comportamiento.

## Más allá de los tests del agente

El riesgo: si el mismo agente escribe el código y sus tests, comparte con ellos sus malentendidos, y los tests pueden pasar probando lo que el agente cree y no lo que se pidió. Lo mitigan los escenarios de la spec que aprueba Pol, el test que falla primero y la revisión de Pol, más estas piezas:

1. **Mutaciones a mano en lo crítico**: autorización, fugas de datos, contrato de la imagen e invariantes de datos.
   - Se rompe la línea que cumple la regla, se comprueba que **el mutante compila** y que algún test falla, y se restaura.
   - Se anota en el commit qué se rompió y qué test lo detectó.
   - Si un test pasa a la primera porque el código ya existía, se dice y se compensa con una mutación.
   - En `fde-platform` destaparon cuatro tests débiles.
   - **Una herramienta de mutación se reconsidera con la primera lógica de negocio con cálculos o límites**, donde probar cada condición a mano es tedioso. Evaluadas el 23-11-2026, ninguna se adoptó:
     - **gremlins** v0.6.0: solo muta operadores y condiciones, no quita sentencias. Es la candidata.
     - **mutago**: también quita sentencias, pero la mantiene una sola persona. Se vuelve a mirar hacia mayo de 2027.
     - **ooze**: sin versiones desde 2023.
2. **Revisión de código del diff completo antes de la PR** (`AGENTS.md`, "Proceso"), mejor sobre diffs pequeños: una sola revisión sobre unas 5.000 líneas dejó pasar fallos en `fde-platform`.
3. **Fuzzing nativo de Go** (`go test -fuzz`) para parsers, redondeos y validaciones, con el corpus que falla guardado en `testdata/`. Llega con la primera función de ese tipo.
4. **Pruebas exploratorias de un agente**, en el navegador, desde la spec y con datos sintéticos. Llegan con la primera app desplegada de un proyecto.
5. **Tests existentes modificados, a la vista**, contra el *reward hacking*: los agentes debilitan o editan los tests hasta que pasan (arxiv.org/html/2511.21654v1 y aclanthology.org/2026.findings-emnlp.2477, consultados el 23-11-2026).
   - La descripción de la PR lista los `*_test.go` que ya existían y han cambiado (`git diff --diff-filter=M main... -- '*_test.go'`), cada uno con su motivo.
   - Si no hay ninguno, se dice.
6. **Trazabilidad escenario → test**: cada test cita su escenario con `// Escenario: <capacidad> › <requisito> › <escenario>`, y el cierre de cada change comprueba con `git grep` que cada escenario tocado tiene su test.
   - **Sin comprobación automática, a propósito**: una herramienta que solo verificaba que un comentario citara el escenario no demostraba que el test lo cubriera, y se borró.
   - La cobertura la dan las mutaciones y la pregunta de la revisión: "¿fallaría un test si se quita esta línea?".
   - Se reconsidera si una change llega a `main` con un escenario sin test que la revisión no vio.
7. **E2E en el navegador**: aplazado hasta el primer flujo de navegador real (`decisiones.md`, fila "E2E"). Mientras tanto, la CSP con htmx se comprueba a mano: `task run`, pulsar el botón y mirar la consola.

## Lo que el gate no cubre

- **El hook de pre-push solo existe si se ejecuta `task setup`** (`core.hooksPath`). Sin él, no hay hook. La CI repite el gate y GitHub protege `main`.
- **El hook comprueba el árbol de trabajo**, no exactamente los commits que se empujan: con cambios sin commitear, el resultado puede no coincidir con lo empujado. La CI comprueba el commit exacto de la PR.
- **El hook no tiene test** ("Push con el gate en rojo" y "en verde" de `quality-gate`). Son unas líneas de shell, probadas a mano en la pieza 1.
- **Vulnerabilidades de las herramientas**: `task vuln` solo analiza el código del repo. Los binarios de las herramientas se revisan cada mes (`docs/base/herramientas.md`).
- **Dependabot no sube la directiva `toolchain`**: la subida de Go va en la revisión mensual.
- **Que cada escenario tenga test** no lo comprueba ninguna máquina (punto 6).
- **Lo que GitHub sí cubre** en un repo público (docs.github.com, "About secret scanning" y "About push protection", consultadas el 28-11-2026):
  - **CodeQL** (*default setup*), activado por Pol.
  - **El escaneo de secretos**, que *"runs automatically for free"* sobre todo el historial.
  - **La *push protection* por usuario**, activa por defecto en la cuenta de GitHub: impide empujar secretos a repos públicos.

  **La *push protection* del repositorio** está desactivada por defecto y requiere *GitHub Secret Protection*. Esas páginas no dicen si es gratis en un repo público de una cuenta personal: no está comprobado. gitleaks en el gate cubre ese hueco.
