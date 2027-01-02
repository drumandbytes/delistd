<!-- description: Cómo gestionar las respuestas de los corredores de datos a sus solicitudes de supresión: confirmaciones, comprobaciones de identidad, denegaciones y lo que Delistd clasifica automáticamente. -->

# Gestión de las respuestas de los corredores

Qué hacer cuando un corredor de datos responde a una solicitud de supresión. La mayoría de las respuestas no requieren
ningún cambio en el repositorio; las que sí, son hechos sobre el propio corredor, que se registran en `data/brokers.yaml`.

## Cómo le llegan las respuestas

Las respuestas llegan al buzón desde el que envió. `delistd monitor` descarga por IMAP el correo
de dominios de corredores, clasifica cada uno (`internal/inbox/classify.go`) y escribe las filas
del historial y del proceso; `delistd pipeline` muestra lo que todavía necesita a una persona.
Leer la bandeja de entrada a mano es el mismo trabajo sin escribir en la base de datos.

El estado de cada solicitud (enviada, acusada, confirmada, vencida) vive en su buzón y en el
historial SQLite; no en este repositorio. Solo los hechos sobre el *propio corredor* van en
`data/brokers.yaml`. Véase [EU-NOTES.md](../EU-NOTES.md) para saber por qué aquí no hay un
archivo de estado de revisión.

**Remitentes no verificados.** La cabecera `From` puede falsificarse, así que una respuesta que se lee como éxito o «no conservamos datos» solo se considera fiable cuando el servidor receptor avaló al remitente (`dmarc=pass`, o `dkim=pass` para el dominio del remitente) o la respuesta cita el `Message-ID` de un correo que Delistd envió a ese corredor. Si no, queda retenida: se guarda con «Requiere revisión» y con su confianza limitada a 0,5, sin ningún cambio en el estado de la solicitud; la página «Flujo» la muestra para que usted la lea. La cabecera `Authentication-Results` solo se da por buena cuando su authserv-id coincide con el dominio del host de la bandeja de entrada, con un proveedor conocido o con `inbox.auth_server_id`, y DKIM debe estar firmado por el dominio del remitente (`header.d`; `header.i` solo como alternativa; alineación relajada). El correo sin ninguna cabecera de confianza cuenta como no verificado, no como falsificado. «Marcar como revisado» quita la marca y, en una respuesta de éxito o de ausencia de datos, aplica el estado; una respuesta revisada no vuelve a marcarse con una nueva revisión ni con `monitor --reclassify`. Los avisos de rebote reciben la misma comprobación, y un rebote que cita un `Message-ID` enviado por Delistd también cuenta como verificado; cualquier otro de una dirección real de corredor se notifica como no verificado y solo se borra con `bounces clear --include-unverified`. La página de la respuesta y `delistd pipeline replies` indican por qué no se verificó a su remitente.

**Fijar usted mismo el tipo de una respuesta.** Cuando el clasificador no sabe qué significa una respuesta («We do not hold any personal data about you», «The data related to the details you provided has been deleted»), ábrala desde «Requiere revisión» y use «Indique el tipo usted mismo» en la página de revisión: completed, no data held, form required, confirmation required o rejected. El tipo se guarda con confianza plena, las marcas se quitan, una nueva revisión o `delistd monitor --reclassify` no lo tocan, y la solicitud más reciente al corredor pasa a la fase correspondiente, igual que si la respuesta hubiera llegado clasificada así (una respuesta anterior al último envío no cambia la fase). La CLI hace lo mismo con `delistd pipeline replies --needs-review` para enumerarlas y `delistd pipeline review <id> [--type t]` para resolver una.

**Cartas de seguimiento.** Con `options.followup` activado, un corredor que no ha dado ninguna respuesta una vez vencido el plazo recibe una carta de seguimiento (`gdpr-followup`, `ukgdpr-followup`, `kvkk-followup`, `privacyau-followup`) en el siguiente envío; aparece en el historial y en el informe de pruebas con ese nombre de plantilla. Cualquier respuesta, incluido un rebote o una sin clasificar, hace que el siguiente envío vuelva a ser una solicitud normal, así que clasifique las respuestas antes del siguiente ciclo. A un corredor que sigue en silencio tras su carta de seguimiento no se le vuelve a escribir hasta `resend_after_days`; redacte en su lugar una reclamación con `delistd complaint`.

**Cartas mínimas.** Con `options.minimal_details` activado, las cartas solo incluyen nombre, correo electrónico y país, así que espere más respuestas del tipo «necesitamos más información para localizarle». Respóndalas a mano con el dato adicional que pida el corredor; es la contrapartida prevista, no un fallo del corredor.

**Respuestas desde otro dominio.** Una respuesta se asocia a un corredor primero por el dominio de su remitente y después por un subdominio de este (`mg.mailer.intelius.com` para `intelius.com`). Gana el dominio padre indexado más cercano, y las plataformas compartidas como `hubspot.com` no son dueñas de ningún subdominio.

Una plataforma de privacidad o un servicio de asistencia (OneTrust, Zendesk, Jira) que responde desde su propio dominio se asocia mediante el `Message-ID` que cita en `In-Reply-To` o `References`: el corredor es aquel cuya solicitud llevaba ese id. El id citado es la forma en que se encontró la respuesta, así que un éxito o un «no conservamos datos» de un remitente así sigue necesitando un resultado `dmarc` o `dkim` correcto; de lo contrario, queda retenido para revisión.

Cuando nada de eso coincide, `delistd monitor --unmatched` enumera el correo reciente que parece una respuesta (el dominio de una plataforma de privacidad o un asunto relacionado con la privacidad), y `delistd monitor --attach <message-id> --broker <id>` archiva uno bajo el corredor que usted indique. Usted lo ha leído, así que cuenta como avalado, y se conserva su propio `Message-ID` para que la siguiente respuesta de la plataforma en ese hilo se asocie por sí sola. No se guarda nada hasta que usted lo adjunta.

Siguen sin asociarse: una respuesta desde otro dominio que no cita nada nuestro (muchos sistemas de tiques envían su primer acuse de recibo como un hilo nuevo) y una para una solicitud sin `Message-ID` guardado, como una marcada como enviada a mano.

**Qué perfil recibe una respuesta.** Cuando varios perfiles comparten un buzón, una respuesta se archiva bajo el perfil cuyo correo llevaba el `Message-ID` que cita (`In-Reply-To` o `References`). Una respuesta que no cita ninguno va al perfil que escribió más recientemente a ese corredor.

**Límites de conexión.** `monitor` da a cada bandeja de entrada 30 segundos para conectarse, 60 segundos por comando IMAP y 5 minutos en total, de modo que un servidor colgado no pueda bloquear una revisión.

Cuando haya actuado sobre una respuesta, sáquela de la bandeja de entrada (la papelera sirve: es
reversible, y nada aquí vacía la papelera).

## Respuesta → acción

Las clasificaciones coinciden con `ResponseType` en `internal/inbox/response.go`.

| Reply says | Type | Action |
|---|---|---|
| Supresión realizada / suprimido / «ya no conservamos sus datos» | `success` | ninguna: archive el correo |
| «Sin registro / sin coincidencia con usted» de un corredor genuino | `no_data_held` («Sin datos conservados») | ninguna: siguen siendo un corredor real, una futura extracción puede volver a incluirle |
| «No somos un corredor de datos» / «solo B2B, fuera de alcance» | `rejected` | compruebe su política de privacidad. Si no tiene datos de personas aparte de sus propios clientes: elimine la entrada de `data/brokers.yaml` y después compruebe el mínimo de recuento (más abajo). Si solo tiene personas en su función profesional: ponga `b2b: true` y añada una nota con fecha. Si una empresa B2B pide salir de la lista: elimínela y anótela en [broker-leads.md](broker-leads.md#removed-at-the-companys-request) |
| «No procesaremos esto por correo: use nuestro formulario web / portal» | `form_required` | establezca `email: ""`, establezca/actualice `opt_out_url` con el formulario que indican, agregue una línea `notes:` con fecha |
| «Solo conservamos datos del país X; dejen de enviarnos solicitudes de otros lugares» | - | establezca `countries: [XX]` (código ISO) y agregue una línea `notes:` con fecha; elimine la entrada en su lugar si piden la eliminación |
| No actuará sin un documento de identidad oficial | - | primero rechácelo con `delistd pipeline refuse-id <id> --send` (solicitudes según el RGPD y el UK GDPR). Si insisten: establezca `category: requires-id`, agregue una línea `notes:` con fecha (los usuarios excluyen esta categoría en bloque) |
| Enlace de confirmación / identidad para presionar | `confirmation_required` | presiónelo (o ejecute `delistd confirm`): sin cambios en los datos. `confirm` solo abre enlaces `https` del propio dominio del corredor |
| «Solo conservamos ID de publicidad móviles; envíe su MAID / IDFA / AAID» | cualquiera (una marca, no un tipo) | Marcada como «Pide un ID de publicidad». Responda con `delistd pipeline reply-adid <id> [--label phone] --send` o con el cuadro «Responder con el ID de publicidad» de la página de revisión. El ID procede de `advertising_ids` del perfil y se envía una sola vez, a la dirección del propio corredor. Nunca lo ponga en una plantilla de solicitud ni en `notes:`. Las respuestas guardadas anteriormente reciben la marca tras `delistd monitor --reclassify` |
| Rebote / dirección inactiva | `bounced` | `delistd bounces mark <id>`, o establezca `email: ""` + nota con fecha a mano. Nunca elimine un corredor real por un rebote: `MarkEmailUnreachable` en `internal/broker/broker.go` existe para que el registro sobreviva hasta que haya una dirección que funcione |
| Deniega por una exención legal real (FCRA / GLBA / DPPA), callejón sin salida genuino | `rejected` | establezca `email: ""`, agregue una línea `notes:` con fecha que cite el fundamento; conserve la fila (véase la entrada `goodhire`) |

Una respuesta `no_data_held` no requiere acción, pero compruébela primero: la solicitud pasa a «Sin datos conservados» solo cuando la respuesta es fiable (al menos 0,7) y no está marcada para revisión. Los asuntos como «not found» o «no record» no cuentan por sí solos como denegaciones; decide el cuerpo. Use la acción de reclasificar (`monitor --reclassify`) en una respuesta más antigua que todavía figure como `rejected` y se lea como sin registro. Las respuestas condicionales y las peticiones de verificación de identidad siguen necesitando revisión.

Reclasificar trabaja a partir del texto almacenado, sin descargar correo. Resuelve la solicitud actual y el trabajo pendiente sustituido solo cuando la última respuesta es fiable, y conserva las solicitudes y tareas más recientes, el trabajo completado u omitido, el progreso manual del proceso, los mensajes originales y las notas de las tareas.

«Eliminar la entrada» frente a «dejar el correo en blanco» es una cuestión de criterio: elimine cuando la
empresa genuinamente no es un corredor y no hay nada a lo que volver; deje en blanco + nota cuando
sea un corredor al que simplemente no se puede llegar por correo, o un callejón sin salida que merece
recordarse.

## Edición de `data/brokers.yaml`

- **Notas con fecha**: `notes: '<summary> (YYYY-MM-DD): <detail, quoting the reply where useful>'`. Agregue a una nota existente en lugar de reemplazar su historial.
- **Commits**: en lo posible, el cambio de una sola entrada por commit, con ámbito `fix(brokers):` o `chore(brokers):`. Conventional Commits; release-please los lee.
- **Archivos generados**: `site/data/brokers.json` y `site/data/guides.json` los produce `delistd guides` y están excluidos de git; Hugo construye las páginas de guías a partir de ellos (`site/content/brokers/_content.gotmpl`). No los regenere por una edición de datos.
- **Mínimo de recuento**: tras cualquier alta o baja, ejecute `grep -c '^    - id:' data/brokers.yaml`. `README.md`, `docs/architecture.md`, `EU-NOTES.md`, el sitio web y la página de configuración web afirman «1,400+»: mantenga el recuento real en 1.400 o más, o corríjalos todos ([auditing.md](auditing.md#the-public-count-claim)). El CI de `internal/broker` también falla por debajo de `MinSaneBrokerCount` (200).
