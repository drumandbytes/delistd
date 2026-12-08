<!-- description: Cómo gestionar las respuestas de los corredores de datos a sus solicitudes de supresión: confirmaciones, comprobaciones de identidad, denegaciones y lo que Delistd clasifica automáticamente. -->

# Gestión de las respuestas de los corredores

Qué hacer cuando un corredor de datos responde a una solicitud de supresión. La mayoría de las respuestas no requieren
ningún cambio en el repositorio; las que sí, son hechos sobre el propio corredor, que se registran en `data/brokers.yaml`.

## Cómo le llegan las respuestas

Las respuestas llegan al buzón desde el que envió. `delistd monitor` descarga por IMAP el correo
de dominios de corredores, clasifica cada uno (`internal/inbox/classify.go`) y escribe las filas
del historial y del proceso; `delistd pipeline` muestra lo que todavía necesita a una persona.
Leer la bandeja de entrada a mano es el mismo trabajo sin escribir en la base de datos.

**Remitentes no verificados.** La cabecera `From` puede falsificarse, así que una respuesta que se lee como éxito o «no conservamos datos» solo se considera fiable cuando el servidor receptor avaló al remitente (`dmarc=pass`, o `dkim=pass` para el dominio del remitente) o la respuesta cita el `Message-ID` de un correo que Delistd envió a ese corredor. Si no, se guarda, se marca como «needs review» con su confianza limitada a 0,5 y no hace avanzar la fase del proceso; la página Pipeline la muestra para que usted la lea. El correo sin cabecera `Authentication-Results` cuenta como no verificado, no como falsificado. Los avisos de rebote reciben la misma comprobación: uno de una dirección real de corredor sin resultado correcto de DMARC o DKIM se notifica como no verificado y nunca se elimina automáticamente.

**Qué perfil recibe una respuesta.** Cuando varios perfiles comparten un buzón, una respuesta se archiva bajo el perfil cuyo correo llevaba el `Message-ID` que cita (`In-Reply-To` o `References`). Una respuesta que no cita ninguno va al perfil que escribió más recientemente a ese corredor.

**Límites de conexión.** `monitor` da a cada bandeja de entrada 30 segundos para conectarse, 60 segundos por comando IMAP y 5 minutos en total, de modo que un servidor colgado no pueda bloquear una revisión.

El estado de cada solicitud (enviada, acusada, confirmada, vencida) vive en su buzón y en el
historial SQLite; no en este repositorio. Solo los hechos sobre el *propio corredor* van en
`data/brokers.yaml`. Véase [EU-NOTES.md](../EU-NOTES.md) para saber por qué aquí no hay un
archivo de estado de revisión.

Cuando haya actuado sobre una respuesta, sáquela de la bandeja de entrada (la papelera sirve: es
reversible, y nada aquí vacía la papelera).

## Respuesta → acción

Las clasificaciones coinciden con `ResponseType` en `internal/inbox/response.go`.

| Reply says | Type | Action |
|---|---|---|
| Supresión realizada / suprimido / «ya no conservamos sus datos» | `success` | ninguna: archive el correo |
| «Sin registro / sin coincidencia con usted» de un corredor genuino | `no_data_held` (No data held) | ninguna: siguen siendo un corredor real, una futura extracción puede volver a incluirle |
| «No somos un corredor de datos» / «solo B2B, fuera de alcance» | `rejected` | elimine la entrada de `data/brokers.yaml` y después compruebe el mínimo de recuento (más abajo) |
| «No procesaremos esto por correo: use nuestro formulario web / portal» | `form_required` | establezca `email: ""`, establezca/actualice `opt_out_url` con el formulario que indican, añada una línea `notes:` con fecha |
| «Solo conservamos datos del país X; dejen de enviarnos solicitudes de otros lugares» | - | establezca `countries: [XX]` (código ISO) y añada una línea `notes:` con fecha; elimine la entrada en su lugar si piden la eliminación |
| No actuará sin un documento de identidad oficial | - | establezca `category: requires-id`, añada una línea `notes:` con fecha (los usuarios excluyen esta categoría en bloque) |
| Enlace de confirmación / identidad para presionar | `confirmation_required` | presiónelo (o ejecute `delistd confirm`): sin cambios en los datos. `confirm` solo abre enlaces `https` del propio dominio del corredor |
| Rebote / dirección inactiva | `bounced` | `delistd mark-bounced <id>`, o establezca `email: ""` + nota con fecha a mano. Nunca elimine un corredor real por un rebote: `MarkEmailUnreachable` en `internal/broker/broker.go` existe para que el registro sobreviva hasta que haya una dirección que funcione |
| Deniega por una exención legal real (FCRA / GLBA / DPPA), callejón sin salida genuino | `rejected` | establezca `email: ""`, añada una línea `notes:` con fecha que cite el fundamento; conserve la fila (véase la entrada `goodhire`) |

Una respuesta `no_data_held` no requiere acción, pero compruébela primero: la solicitud pasa a «No data held» solo cuando la respuesta es fiable (al menos 0,7) y no está marcada para revisión. Los asuntos como «not found» o «no record» no cuentan por sí solos como denegaciones; decide el cuerpo. Use la acción de reclasificar (`monitor --reclassify`) en una respuesta más antigua que todavía figure como `rejected` y se lea como sin registro. Las respuestas condicionales y las peticiones de verificación de identidad siguen necesitando revisión.

Reclasificar trabaja a partir del texto almacenado, sin descargar correo. Resuelve la solicitud actual y el trabajo pendiente sustituido solo cuando la última respuesta es fiable, y conserva las solicitudes y tareas más recientes, el trabajo completado u omitido, el progreso manual del proceso, los mensajes originales y las notas de las tareas.

«Eliminar la entrada» frente a «dejar el correo en blanco» es una cuestión de criterio: elimine cuando la
empresa genuinamente no es un corredor y no hay nada a lo que volver; deje en blanco + nota cuando
sea un corredor al que simplemente no se puede llegar por correo, o un callejón sin salida que merece
recordarse.

## Edición de `data/brokers.yaml`

- **Notas con fecha**: `notes: '<summary> (YYYY-MM-DD): <detail, quoting the reply where useful>'`. Añada a una nota existente en lugar de reemplazar su historial.
- **Commits**: en lo posible, el cambio de una sola entrada por commit, con ámbito `fix(brokers):` o `chore(brokers):`. Conventional Commits; release-please los lee.
- **Archivos generados**: `site/data/brokers.json` y `site/data/guides.json` los produce `delistd guides` y están excluidos de git; Hugo construye las páginas de guías a partir de ellos (`site/content/brokers/_content.gotmpl`). No los regenere por una edición de datos.
- **Mínimo de recuento**: tras cualquier alta o baja, ejecute `grep -c '^    - id:' data/brokers.yaml`. `README.md`, `docs/architecture.md`, `EU-NOTES.md`, el sitio web y la página de configuración web afirman «1,300+»: mantenga el recuento real en 1.300 o más, o corríjalos todos ([auditing.md](auditing.md#the-public-count-claim)). El CI de `internal/broker` también falla por debajo de `MinSaneBrokerCount` (200).
