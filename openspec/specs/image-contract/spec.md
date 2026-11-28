# image-contract Specification

## Purpose

Contrato que cumple toda app de go-root, sea cual sea la nube: configuración, logs, salud, apagado, migraciones y comprobación del esquema. Lo implementa `platform/` y lo comprueba un test de contrato de caja negra contra la imagen.

## Requirements

### Requirement: Configuración por variables de entorno

La app MUST leer su configuración solo de variables de entorno y validarla entera antes de abrir el puerto o conectar con la BD. Si falta una variable obligatoria o una tiene un valor no válido, MUST terminar con código distinto de cero y un error que nombra cada variable afectada.

#### Scenario: Falta una variable obligatoria
- **WHEN** `serve` arranca sin `DATABASE_URL`
- **THEN** termina con código distinto de cero, sin abrir el puerto, y el error nombra `DATABASE_URL`

#### Scenario: Varias variables mal
- **WHEN** `serve` arranca sin `DATABASE_URL` y con `PORT=abc`
- **THEN** el error nombra las dos variables en la misma ejecución

### Requirement: Errores sin valores de configuración

Ningún error, log ni salida de la app MUST contener el valor de una variable de entorno de configuración. Solo su nombre.

#### Scenario: Valor no válido con un secreto
- **WHEN** `DATABASE_URL` tiene un valor no válido que incluye una contraseña
- **THEN** el error nombra `DATABASE_URL` y ni la contraseña ni ninguna parte del valor aparecen en la salida

#### Scenario: Secreto con cualquier formato
- **WHEN** un valor secreto de la configuración se formatea con cualquier verbo de `fmt` (`%v`, `%+v`, `%#v`, `%s`, `%q`, `%d`, `%x`, `%t`…), se registra con `slog` o se serializa a JSON
- **THEN** la salida es `[REDACTED]` (o su codificación en ese verbo) y nunca contiene el valor

### Requirement: Subcomandos explícitos

La imagen MUST arrancar solo con un subcomando conocido (`serve` o `migrate`), sin argumentos adicionales. Con cualquier otro argumento, MUST terminar con código distinto de cero y mostrar los subcomandos admitidos, sin leer la configuración.

#### Scenario: Subcomando desconocido
- **WHEN** la imagen arranca sin subcomando, con uno desconocido o con argumentos de más
- **THEN** termina con código distinto de cero y la salida nombra `serve` y `migrate`

### Requirement: Escucha en PORT

`serve` MUST escuchar HTTP en todas las interfaces en el puerto de la variable `PORT`.

#### Scenario: Puerto asignado
- **WHEN** `serve` arranca con `PORT=18080` y la configuración válida
- **THEN** responde a peticiones HTTP en el puerto 18080 desde fuera del contenedor

### Requirement: Salud del proceso

`GET /healthz` MUST responder 200 mientras el proceso esté vivo, sin depender de la BD ni de ningún servicio externo, y sin datos internos en el cuerpo. No exige login.

#### Scenario: BD caída
- **WHEN** la BD no responde y se pide `/healthz`
- **THEN** responde 200

#### Scenario: Otro método
- **WHEN** se pide `/healthz` o `/readyz` con un método distinto de `GET` o `HEAD`
- **THEN** responde 405 y la petición no llega a la app

### Requirement: Disponibilidad para recibir tráfico

`GET /readyz` MUST responder 200 solo si la app no está apagándose y la BD responde dentro de un tiempo máximo corto. En otro caso, 503. El cuerpo no lleva detalles internos ni la causa. No exige login.

#### Scenario: Lista
- **WHEN** la app ha arrancado, la BD responde y se pide `/readyz`
- **THEN** responde 200

#### Scenario: BD caída
- **WHEN** la BD deja de responder y se pide `/readyz`
- **THEN** responde 503 dentro de su tiempo máximo, y el cuerpo no nombra la BD ni el error

#### Scenario: Pool de la app lleno
- **WHEN** todas las conexiones a la BD de la app están ocupadas, la BD responde y se pide `/readyz`
- **THEN** responde 200 dentro de su tiempo máximo

#### Scenario: Mínimo de conexiones en DATABASE_URL
- **WHEN** `DATABASE_URL` lleva `pool_min_conns` o `pool_min_idle_conns` mayores que cero y se piden varios `/readyz` a la vez
- **THEN** la comprobación de `/readyz` no mantiene conexiones abiertas en reposo ni hereda esos mínimos, y cada respuesta llega dentro de su tiempo máximo

### Requirement: Apagado ordenado

Al recibir SIGTERM, la app MUST pasar `/readyz` a 503, terminar las peticiones en curso dentro de un plazo de drenaje configurable y salir con código 0. Si el plazo vence, MUST cortar las peticiones restantes y salir con código distinto de cero.

#### Scenario: Petición en curso
- **WHEN** llega SIGTERM mientras una petición está en curso y termina dentro del plazo
- **THEN** la petición recibe su respuesta completa y el proceso sale con código 0

#### Scenario: Readyz durante el drenaje
- **WHEN** llega SIGTERM y, durante el drenaje, se pide `/readyz`
- **THEN** responde 503

#### Scenario: Plazo vencido
- **WHEN** una petición en curso no termina dentro del plazo de drenaje
- **THEN** el proceso sale con código distinto de cero y registra un log de error

#### Scenario: Segunda señal
- **WHEN** durante el apagado llega una segunda señal SIGTERM o SIGINT
- **THEN** el proceso termina en el acto, sin esperar el drenaje, con código distinto de cero

### Requirement: Tiempos máximos de conexión

El servidor MUST cerrar las conexiones que no envían las cabeceras completas dentro de un tiempo máximo, y aplicar tiempos máximos de lectura, escritura e inactividad.

#### Scenario: Cliente lento
- **WHEN** un cliente abre una conexión y no termina de enviar las cabeceras dentro del tiempo máximo
- **THEN** el servidor cierra la conexión

### Requirement: Logs JSON con campos fijos

Toda línea que la app escribe en stdout MUST ser un objeto JSON con la hora, el nivel, el mensaje, la app, la versión y el entorno. La app MUST NOT escribir texto sin estructura en stdout ni en stderr, salvo cuando falla antes de configurar los logs.

#### Scenario: Arranque
- **WHEN** `serve` arranca con la configuración válida
- **THEN** cada línea de stdout es JSON válido con esos seis campos y una de ellas indica el puerto en el que escucha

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

### Requirement: La URL no llega a los logs

Los logs MUST NOT contener la URL pedida, su query ni el cuerpo de la petición: la ruta se registra como el patrón con el que se registró, de modo que un token dentro de la URL nunca llega a un log.

#### Scenario: Token en la URL
- **WHEN** se pide `/healthz?token=SECRETO123` y `/no-existe/SECRETO456`
- **THEN** ni `SECRETO123` ni `SECRETO456` aparecen en ninguna línea de log

### Requirement: El arranque no escribe en la BD

`serve` MUST NOT aplicar migraciones, crear tablas ni escribir datos en la BD. Solo lee el estado del esquema.

#### Scenario: BD vacía
- **WHEN** `serve` arranca contra una BD sin ninguna tabla
- **THEN** no arranca, el error indica que hay que ejecutar `migrate`, y la BD sigue sin ninguna tabla

### Requirement: Comprobación del esquema al arrancar

`serve` MUST NOT arrancar si a la BD le falta alguna migración que lleva el binario. MUST arrancar si la BD tiene las mismas migraciones o más, para que desplegar la imagen anterior funcione (vuelta atrás con expand/contract).

#### Scenario: BD por detrás
- **WHEN** el binario lleva migraciones que la BD no tiene aplicadas
- **THEN** `serve` termina con código distinto de cero, sin abrir el puerto, y el error indica que hay que ejecutar `migrate`

#### Scenario: BD al día
- **WHEN** la BD tiene aplicadas exactamente las migraciones del binario
- **THEN** `serve` arranca

#### Scenario: BD por delante (vuelta atrás)
- **WHEN** la BD tiene aplicadas todas las migraciones del binario y otras más nuevas
- **THEN** `serve` arranca y registra un aviso con la versión del esquema y la del binario

### Requirement: Subcomando migrate

`migrate` MUST aplicar las migraciones pendientes que lleva el binario, sin leer ficheros de fuera de él, y salir con código 0. Ejecutarlo de nuevo sin pendientes MUST NOT cambiar nada. Si una migración falla, MUST salir con código distinto de cero y nombrar la migración.

#### Scenario: Pendientes
- **WHEN** se ejecuta `migrate` contra una BD vacía
- **THEN** aplica todas las migraciones y sale con código 0, y después `serve` arranca

#### Scenario: Sin pendientes
- **WHEN** se ejecuta `migrate` contra una BD al día
- **THEN** sale con código 0 sin cambiar la BD

#### Scenario: Migración rota
- **WHEN** una migración falla al aplicarse
- **THEN** `migrate` sale con código distinto de cero y el error nombra la migración

### Requirement: Un solo migrate a la vez

Dos ejecuciones de `migrate` simultáneas contra la misma BD MUST NOT aplicar la misma migración dos veces: la segunda espera a la primera.

#### Scenario: Concurrencia
- **WHEN** se lanzan dos `migrate` a la vez contra una BD vacía
- **THEN** los dos terminan con código 0 y cada migración figura aplicada una sola vez

### Requirement: Fin de un proceso

Un subcomando que termina, como `migrate`, MUST escribir al acabar una línea de log con su nombre, su resultado (correcto o error) y su duración. Así la monitorización detecta tanto los fallos como los procesos que no corren.

#### Scenario: Migrate termina
- **WHEN** `migrate` termina, bien o con error
- **THEN** su última línea de log lleva el nombre del proceso, el resultado y la duración

#### Scenario: Migrate interrumpido
- **WHEN** `migrate` recibe una señal de apagado mientras espera el cerrojo o aplica una migración
- **THEN** deja de esperar o deshace la migración en curso si va en una transacción, termina con código distinto de cero y escribe la línea de fin de proceso con el error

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

#### Scenario: Concesión concurrente
- **WHEN** varios `migrate` con rol de la app se ejecutan a la vez sobre una BD al día
- **THEN** todos terminan con código cero

#### Scenario: Rol con DDL indirecto
- **WHEN** el rol de la app pertenece al rol de migrate o al propietario de una tabla de la app, o él o cualquier rol del que es miembro (aunque no herede sus permisos) es superusuario, tiene `CREATEDB` o `CREATEROLE`, es un rol interno de Postgres (`pg_*`) o tiene `CREATE` en el esquema `public` o en la BD
- **THEN** `migrate` sale con código distinto de cero sin conceder nada, y el error nombra la variable de configuración, nunca el rol

### Requirement: Imagen sin root

La imagen MUST ejecutar la app como un usuario que no es root.

#### Scenario: Usuario
- **WHEN** se inspecciona la imagen construida
- **THEN** su usuario no es root, ni por nombre ni por id 0
