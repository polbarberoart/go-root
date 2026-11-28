# Tasks

## 1. Secret con cualquier formato

- [ ] 1.1 Ampliar `TestSecretNeverPrinted` con los verbos de D1 y la búsqueda en hexadecimal, y verlo fallar. Implementar `Secret.Format`. Verificar: el test falla antes (nombrando `%d`) y pasa después.

## 2. Rol de la app sin DDL indirecto

- [ ] 2.1 Escribir los tests del escenario "Rol con DDL indirecto" en `approle_test.go`: miembro del rol de migrate, miembro del propietario de una tabla, con `CREATE` en `public` y con `CREATE` en la BD. Verlos fallar. Verificar: cada caso falla antes con "migrate pasó" y la BD de test no queda con permisos concedidos.
- [ ] 2.2 Cambiar la consulta de `checkAppRole` (D2). Verificar: los cuatro casos nuevos y todos los de "Permisos del rol de la app tras migrate" pasan con `task test:integration`.

## 3. pgtest con dbname en la URL

- [ ] 3.1 Test con `TEST_DATABASE_URL` que lleva `?dbname=goroot`, que debe fallar; después, el arreglo de D3. Verificar: falla antes (`current_database()` es `goroot`) y pasa después.

## 4. Estado de un corte sin respuesta

- [ ] 4.1 Test del escenario "Corte antes de enviar nada", que debe fallar (estado 200); después, el arreglo de D4. Verificar: falla antes y pasa después, y `TestAbortHandlerIsNotAnError` sigue esperando 200.

## 5. Cierre

- [ ] 5.1 `task ci` en verde en local, y PR con la CI en verde. Verificar: checks de la PR.
- [ ] 5.2 Anotar en `docs/proyecto/decisiones.md` la revisión de código como paso fijo antes de cada PR (pieza 5: norma en `AGENTS.md`, skill en `.agents/skills/` y tarea de cierre en `openspec/config.yaml`; en Claude Code, `/code-review`), y los hallazgos 4, 6 y 7 en espera, con su motivo. Verificar: `task check` en verde.

## Workflow follow-up

- Archivar la change tras el merge.
