# Spec Delta

## MODIFIED Requirements

### Requirement: Errores sin valores de configuración

Ningún error, log ni salida de la app MUST contener el valor de una variable de entorno de configuración. Solo su nombre.

#### Scenario: Valor no válido con un secreto
- **WHEN** `DATABASE_URL` tiene un valor no válido que incluye una contraseña
- **THEN** el error nombra `DATABASE_URL` y ni la contraseña ni ninguna parte del valor aparecen en la salida

#### Scenario: Secreto con cualquier formato
- **WHEN** un valor secreto de la configuración se formatea con cualquier verbo de `fmt` (`%v`, `%+v`, `%#v`, `%s`, `%q`, `%d`, `%x`, `%t`…), se registra con `slog` o se serializa a JSON
- **THEN** la salida es `[REDACTED]` (o su codificación en ese verbo) y nunca contiene el valor

### Requirement: Log de cada petición

Cada petición HTTP MUST producir una línea de log con un id de petición propio, el método, el patrón de la ruta, el código de estado y la duración en milisegundos, y con el campo de usuario presente.

#### Scenario: Petición atendida
- **WHEN** se pide `GET /readyz`
- **THEN** aparece una línea con un id de petición no vacío, método `GET`, ruta `GET /readyz`, estado 200 y una duración numérica

#### Scenario: Ruta inexistente
- **WHEN** se pide una ruta que no existe
- **THEN** la línea de log lleva estado 404 y una ruta fija que no reproduce la URL pedida

#### Scenario: App envuelta en un middleware
- **WHEN** la app pasa sus peticiones por un middleware que copia la petición antes de su enrutador
- **THEN** la ruta registrada es el patrón si la ruta lo declara, o la ruta fija de las inexistentes si no; nunca el punto de montaje de la app

#### Scenario: Respuesta cortada
- **WHEN** un handler corta la respuesta a propósito (`http.ErrAbortHandler`)
- **THEN** la línea de log de la petición lleva `aborted: true`; en una petición que no se corta, el campo no aparece

#### Scenario: Corte antes de enviar nada
- **WHEN** un handler corta la respuesta (`http.ErrAbortHandler`) sin haber escrito cabeceras ni cuerpo
- **THEN** la línea de log lleva estado 0, porque el cliente no recibió ninguna respuesta, y `aborted: true`

### Requirement: Permisos del rol de la app tras migrate

Si la configuración nombra el rol de la app, `migrate` MUST, tras aplicar las migraciones, dejar a ese rol leer y escribir filas en todas las tablas de la app, y solo leer la tabla de versiones del esquema, sin concederle DDL. Repetirlo MUST NOT cambiar nada. Si el rol no existe, MUST fallar nombrando la variable, nunca su valor. Sin rol configurado, no concede nada.

#### Scenario: Rol configurado
- **WHEN** se ejecuta `migrate` con el rol de la app configurado
- **THEN** ese rol puede leer, insertar, actualizar y borrar filas en las tablas creadas por las migraciones, incluidas las columnas con secuencia

#### Scenario: Tabla de versiones
- **WHEN** el rol de la app intenta modificar la tabla de versiones del esquema
- **THEN** la BD lo rechaza, y `serve` con ese rol sí puede leerla para comprobar el esquema

#### Scenario: Sin DDL
- **WHEN** el rol de la app, creado sin más atributos que `LOGIN`, intenta crear o borrar una tabla tras `migrate`
- **THEN** la BD lo rechaza por falta de permisos

#### Scenario: Tabla nueva en otra versión
- **WHEN** una migración posterior crea otra tabla y se ejecuta `migrate`
- **THEN** el rol de la app puede leer y escribir también en la tabla nueva

#### Scenario: Rol inexistente
- **WHEN** se ejecuta `migrate` con un rol de la app que no existe
- **THEN** sale con código distinto de cero y el error nombra la variable de configuración

#### Scenario: Sin rol configurado
- **WHEN** se ejecuta `migrate` sin rol de la app configurado
- **THEN** aplica las migraciones y no concede permisos a nadie

#### Scenario: Rol con DDL indirecto
- **WHEN** el rol de la app pertenece al rol de migrate o al propietario de una tabla de la app, tiene `CREATE` en el esquema `public` o tiene `CREATE` en la BD
- **THEN** `migrate` sale con código distinto de cero sin conceder nada, y el error nombra la variable de configuración, nunca el rol
