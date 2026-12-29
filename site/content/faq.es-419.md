---
title: "Preguntas y respuestas"
description: "Respuestas claras sobre Delistd: qué hace, qué necesita de usted, adónde van sus datos, qué esperar de los corredores y qué preparar para una sesión de configuración de pago."
---

## Lo básico

### ¿Qué hace Delistd?

Envía solicitudes de supresión de datos a los corredores de su lista, desde su propia cuenta de correo, redactadas según el lugar donde vive (artículo 17 del RGPD para la UE, el Reino Unido y el EEE; CCPA para California). Lee las respuestas, las clasifica y le indica cuáles requieren algo de usted. Guarda un registro de lo que se envió y cuándo.

### ¿Es realmente gratuito?

Sí. La herramienta, la lista de corredores y la documentación tienen licencia MIT. Existe [ayuda de pago para la configuración](/es-419/support/) para quienes prefieren no hacerlo solos, y nada de la herramienta se reserva a los clientes.

### ¿Adónde van mis datos?

Sus datos permanecen en su computadora hasta que los envíe a un corredor. Las solicitudes van de su cuenta de correo a los corredores. Nada llega al proyecto Delistd: ni cuenta, ni sincronización, ni telemetría. La [página de privacidad](/es-419/privacy/) da los detalles.

### ¿Necesito conocimientos técnicos?

No. La [guía paso a paso](/docs/) está escrita para personas que nunca han usado una línea de comandos y lleva unos 15 minutos. Si prefiere tener a alguien a su lado, consulte la [configuración de pago](/es-419/support/).

## Qué necesita

### ¿Qué necesito?

Una computadora con macOS, Windows o Linux (no es una aplicación para el celular), una dirección de correo desde la que enviar y su nombre y, a ser posible, su dirección postal, porque los corredores usan esos datos para localizar sus registros.

### ¿Por qué una contraseña de aplicación y no mi contraseña habitual?

Una contraseña de aplicación es una contraseña independiente, de 16 caracteres, que su proveedor genera para una sola aplicación. Solo puede enviar y leer correo, y puede eliminarla en cualquier momento. Su contraseña real nunca se entrega a Delistd. Gmail, iCloud y Fastmail funcionan así; Outlook.com, Hotmail y Live usan un inicio de sesión de Microsoft; Proton Mail requiere su aplicación Bridge.

### ¿Debo usar mi dirección de correo principal?

Puede hacerlo, pero una dirección exclusiva para las solicitudes de supresión mantiene las respuestas y el posible spam nuevo fuera de su bandeja de entrada principal. Recomendamos una, y la creamos con usted en una sesión de configuración si lo desea.

### No quiero dar a ninguna herramienta acceso a mi correo.

Entonces use la opción «envíelas usted mismo». Delistd prepara cada correo y usted lo envía desde su propia aplicación de correo y luego lo marca como enviado. Es más lento, por eso muchas personas envían a mano unos pocos y dejan que Delistd envíe el resto.

## Qué esperar

### ¿Eliminarán todo los corredores?

No todos, y nadie puede prometer que lo harán. Algunos actúan con rapidez, otros piden un formulario o un documento de identidad, y otros nunca responden. Delistd registra lo que contestó cada uno y reenvía según un calendario, porque los corredores vuelven a incluir a las personas. Si un corredor ignora el plazo, el informe de exportación es su prueba para una reclamación ante su autoridad de protección de datos. Véase [cuando un corredor lo ignora](/es-419/guides/when-a-broker-ignores-you/).

### ¿Cuánto tarda?

Según el RGPD, un corredor debe responder en un mes, plazo que puede ampliarse en casos complejos. La ley de California permite 45 días. Las respuestas llegan a lo largo de semanas, así que cuente con tener que reenviar.

### ¿Delistd encuentra dónde están mis datos?

No. Envía solicitudes a los corredores de su lista que coinciden con su país y sus ajustes. No busca sus datos en la web ni sabe qué corredores los tienen, así que muchos responderán que no tienen nada, y cada uno de ellos habrá visto los datos de su carta. Antes de su primer envío muestra cuántas empresas son y le permite reducirlas. No puede comprobar que un corredor haya eliminado realmente algo, solo registrar lo que respondió.

## La lista y las cartas

### ¿Cuántos corredores hay en la lista?

Más de 1.400. Con toda la lista seleccionada, Delistd envía correo a más de 800 de ellos y enlaza los formularios de exclusión de más de 200 más, que usted completa por su cuenta. La mayoría de los restantes solo tratan datos de otros países o solo conocen a las personas por una cookie o un identificador de dispositivo, así que una solicitud con el nombre no encuentra nada. Hay una lista más pequeña, comprobada a mano, de más de 300 corredores, disponible con `send --list verified`. El [directorio de corredores](/es-419/brokers/) los muestra todos.

### ¿Qué carta se envía?

La de su país: la carta del RGPD para la UE, el EEE y el Reino Unido, y la plantilla que usted haya elegido en los demás casos. California y Colorado tienen las suyas (la CCPA y la Colorado Privacy Act), y cada uno de los 20 países con una ley local de protección de datos, desde Brasil, México y Argentina hasta Japón, Turquía, Arabia Saudita y Singapur, recibe una carta conforme a su propia ley. Véase [cartas y autoridades](/templates/).

### ¿Qué idiomas admite?

La interfaz está disponible en 35 idiomas. Las cartas del RGPD se envían en el idioma del corredor cuando existe traducción (24 idiomas, incluido el inglés), y las cartas de reclamación se redactan en 24. Véase [idiomas](/languages/).

### ¿Ante quién reclamo si un corredor me ignora?

Ante su autoridad de protección de datos. Delistd recoge 61 en todo el mundo, y `delistd export` y `delistd complaint` usan la de su país. Véase [cuando un corredor lo ignora](/es-419/guides/when-a-broker-ignores-you/).

### ¿Puedo fiarme de una respuesta que dice que mis datos se han eliminado?

Solo en la medida en que se pueda comprobar el remitente. Una respuesta que afirma que la solicitud se ha atendido o que «no se conservan datos» solo cambia su estado si el servidor de correo receptor avaló al remitente o si la respuesta cita su mensaje. En caso contrario, Delistd la guarda, la marca para que usted la lea y deja el estado como estaba. Tampoco puede confirmar que un corredor haya eliminado realmente algo.

### ¿Hay un límite de correos enviados?

Sí. 450 por cada periodo móvil de 24 horas de forma predeterminada, contados para todo el buzón, de modo que dos perfiles que envían desde una misma cuenta lo comparten. Los corredores que siguen dentro de su periodo de espera se omiten (31 días si no han respondido, 180 si confirmaron la eliminación o no conservan datos), y al volver a ejecutar `delistd send` se continúa donde se quedó.

### ¿Por qué se rechazó una actualización de la lista?

Se rechaza una actualización de la lista de corredores en la que más del 20 % de las entradas hayan cambiado de dirección de correo, de enlace de exclusión o de sitio web, o se hayan añadido o eliminado, porque la lista decide adónde se envían por correo sus datos personales. Si es lo esperado (una actualización legítima de gran tamaño también cuenta), ejecute `delistd update --force`; el botón de la interfaz web nunca fuerza la actualización.

## Cuentas que elimina usted mismo

### ¿Delistd elimina mi cuenta de Facebook, Amazon o Spotify?

No. Esos servicios no aceptan solicitudes de supresión por correo. La [lista de eliminación de cuentas](/accounts/) recoge 1.589 servicios con la página en la que se elimina la cuenta o se pide la supresión de sus datos, por categoría y país. Usted abre cada enlace por su cuenta.

### ¿Puede escribir a un servicio por mí?

Para diez servicios cuya propia página indica que se envíe la solicitud por correo, sí, pero solo si lo activa (Ajustes, Lista de cuentas), solo para las cuentas que haya marcado como suyas y solo después de que usted lea y envíe el borrador. La dirección es fija y procede de la lista, un servicio recibe como máximo un correo cada 25 días y la automatización nunca los envía. Las respuestas se asocian a la cuenta y se muestran allí.

### ¿Qué ocurre con esas respuestas en mi bandeja de entrada?

Usted elige: archivarlas en la carpeta Delistd (la opción predeterminada), marcarlas como leídas, etiquetarlas en Gmail y dejarlas en la bandeja de entrada, o dejarlas como están.

## Seguridad

### ¿Es seguro dejar la interfaz web en ejecución?

Solo escucha en localhost y no tiene inicio de sesión, así que manténgala así. Las contraseñas de correo se cifran con una clave ligada a su equipo y pueden protegerse además con una frase de contraseña. La [página de seguridad](/es-419/security/) explica qué se guarda y qué hace cada comprobación.

## Sesiones de configuración de pago

### ¿Qué debo tener preparado para una sesión?

- Una computadora en la que pueda instalar software (macOS, Linux o Windows).
- Una cuenta de correo que le parezca bien dedicar a las solicitudes de supresión, o la creamos juntos.
- Su teléfono, si su proveedor de correo envía un código al iniciar sesión.
- Su nombre y la dirección postal que quiere que usen los corredores.

No necesita ningún documento de identidad ni conocimientos técnicos.

### ¿Qué ven y qué conservan?

Durante la sesión podemos ver su pantalla. No se graba nada. Usted escribe la contraseña de su buzón en su propia computadora, y nunca la recibimos ni conservamos ningún acceso después.

### ¿Cómo se reserva, se paga y se cambia una reserva?

Recibe un presupuesto con el precio final, acordamos un horario por correo y paga con tarjeta. Los horarios se ofrecen con al menos 24 horas de antelación. Cualquier cosa anterior solo es posible de común acuerdo, con un suplemento de 10 €. Puede cambiar una sesión sin coste con 24 horas de aviso. El texto completo está en las [condiciones](/support/terms/).

### ¿Ofrecen una versión alojada?

No. Una copia alojada supondría custodiar las credenciales de su buzón y sus datos personales, por eso se ejecuta en su propia computadora.

¿Falta algo en esta página, o quiere contarnos brevemente cómo le ha funcionado Delistd? Use el [formulario de comentarios en GitHub](https://github.com/drumandbytes/delistd/issues/new?template=feedback.yml), o simplemente escriba a [{{< param supportEmail >}}](mailto:{{< param supportEmail >}}) si no usa GitHub.
