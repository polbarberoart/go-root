---
name: iniciar-proyecto
description: Rellena o actualiza el contexto de un proyecto en docs/proyecto/ (objetivo, arquitectura, infraestructura) preguntando a Pol. Úsala al empezar un proyecto creado desde go-root y cada vez que cambie algo del contexto (usuarios, datos, nube, integraciones).
---

# Iniciar o actualizar el contexto del proyecto

Los documentos de `docs/proyecto/` son el contexto contra el que se justifica cada añadido (`AGENTS.md`, "Proporcionalidad"). Son documentos vivos: cambian con el cliente y con el proyecto. Esta skill los rellena preguntando a Pol, no los inventa.

En go-root no se usa: allí son plantillas, y su contexto está en `docs/base/decisiones.md`.

## Pasos

1. **Qué falta y qué ha cambiado**, documento a documento y sección a sección:
   - **Toda sección que conserve su pregunta en cursiva** está por rellenar: se pregunta, aunque otros documentos ya estén completos (una sesión anterior pudo quedarse a medias).
   - **En las secciones ya rellenas**, pregunta a Pol qué ha cambiado y toca solo lo afectado. Lee antes el documento entero, para no contradecir lo que ya dice.

2. **Pregunta por bloques**, con pocas preguntas cada vez, en este orden:
   1. `objetivo.md`, que condiciona todo lo demás;
   2. `arquitectura.md`;
   3. `infraestructura.md`.

   Usa las preguntas en cursiva de cada sección. Si una respuesta abre otra pregunta, hazla. Al hablar de una nube que no es Azure, da el equivalente de Azure.

3. **Escribe solo lo que Pol responde**, en frases cortas y concretas, sustituyendo la pregunta en cursiva.
   - Lo que todavía no se sabe queda como **"Pendiente: <qué falta> (decide: <quién>)"**.
   - **Nunca inventes ni rellenes por defecto.** Una respuesta supuesta es peor que un pendiente, porque luego se justifica algo contra ella.
   - Las secciones que nombran tecnología (proveedor de identidad, nube, región) recogen **lo que Pol ya ha decidido o lo que impone el cliente**. Si aún no está decidido, queda como pendiente. Si Pol pide opciones, se proponen aplicando las preguntas de "Proporcionalidad" de `AGENTS.md`, y la elegida se anota como decisión.

4. **Al terminar:**
   - Cada decisión que haya salido va a `docs/proyecto/decisiones.md`, con las cuatro columnas: fecha, decisión, por qué y alternativas descartadas.
   - Si algo del contexto choca con una norma de `AGENTS.md` o de `docs/base/` (otro proveedor de identidad, otra base de datos, un requisito de seguridad mayor), **señálaselo a Pol**:
     - si afecta a todo el proyecto, se anota como excepción en `arquitectura.md`, con su motivo (las de una sola app van en el design de su change);
     - si puede servir a otros, se anota en `aprendizajes.md` con "¿Sube a go-root?: pendiente".
   - Resume a Pol qué ha quedado escrito y qué queda pendiente.
