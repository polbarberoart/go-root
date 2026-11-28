---
name: revisar-codigo
description: Revisión del diff completo de la rama contra main antes de abrir una PR, buscando errores de lógica, fallos de seguridad y código que sobra. Úsala en pi o Antigravity antes de cada PR; en Claude Code se usa /code-review.
---

# Revisar el código antes de la PR

Es el paso fijo antes de abrir cada PR (`AGENTS.md`, "Proceso"). **Solo revisa y entrega hallazgos: no corrige nada.** Las correcciones las hace después el ciclo normal, con el test en rojo primero.

En Claude Code no se usa esta skill: se usa `/code-review`.

## Pasos

1. **El diff y la lista de ficheros**, desde la raíz del repo:

   ```sh
   git fetch origin main
   git diff --stat origin/main...HEAD
   git diff origin/main...HEAD
   ```

2. **Lee entero cada fichero cambiado**, no solo las líneas del diff: muchos fallos están en lo que el cambio no tocó y debería haber tocado. Lee también los de `docs/base/` que el índice de `AGENTS.md` indique para lo que toca el diff.

3. **Para cada cambio, hazte estas preguntas:**
   - **Lógica**: ¿hay un error, un caso sin tratar, un error que se ignora o un límite que falta?
   - **Seguridad**: ¿viola alguna norma de `docs/base/seguridad.md`? Mira sobre todo la autorización sobre el objeto, los secretos en logs y errores, lo que llega al navegador y las dependencias nuevas.
   - **Tests**: ¿fallaría algún test si se quitara la línea que cumple esta regla? Si no, el test no la defiende.
   - **Lo que sobra**: ¿qué código se puede borrar sin que falle ningún escenario? ¿Hay alguna abstracción con un solo uso?
   - **Normas**: ¿contradice `AGENTS.md`, `docs/base/` (incluido su registro de decisiones) o los documentos del proyecto en `docs/proyecto/`? ¿Algún comentario o documento cita algo que no existe?

4. **Comprueba cada hallazgo antes de darlo por bueno**: reprodúcelo con un test o un comando, o señala en el código el camino exacto que falla. Si depende de `net/http`, compruébalo con un servidor o un proceso real, no con `httptest.ResponseRecorder`. Lo que no puedas comprobar, márcalo como "sin comprobar".

   **Si tu entorno bloquea algo** (conexiones a `127.0.0.1`, Docker o el Postgres del compose, como en un sandbox), los tests que lo necesitan fallan o se saltan por el entorno, no por el repo. Dilo así en la entrega: qué no pudiste ejecutar y por qué, como "no verificado por el entorno". Nunca lo cuentes como un fallo del repo ni como algo que pasa. Y desconfía de un test que pasa en ese entorno: si no comprueba que llegó a ejecutar lo que prueba, puede pasar sin probar nada (auditoría externa del 28-11-2026, hallazgo 7).

5. **Entrega los hallazgos ordenados por gravedad.** Cada uno con:
   - fichero y línea;
   - qué falla, en una frase;
   - un escenario concreto: con qué entrada o estado pasa, y qué ocurre;
   - si está comprobado o no.

   Si no encuentras nada, dilo. No rellenes la lista.

Después se le enseñan a Pol, y cada hallazgo se corrige o se anota en `tasks.md` con su decisión.
