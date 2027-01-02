---
title: "Privacidad"
description: "Qué recoge este sitio web (recuentos agregados de visitas, sin cookies), qué no recoge la herramienta Delistd en su equipo (nada sobre su uso nos llega) y qué conserva Drumandbytes OÜ cuando solicita ayuda de configuración de pago."
---

Esta es una traducción por comodidad; la versión en inglés es la que prevalece.

Bajo este nombre conviven tres cosas distintas, con respuestas muy diferentes: la herramienta y este sitio web, que casi no recogen nada, y el servicio opcional de configuración de pago, que sí conserva algunos de sus datos.

## La herramienta

Delistd se ejecuta en su propio equipo. Su perfil, los corredores a los que ha escrito y
todas las respuestas que ha recibido permanecen en una base de datos local en ese equipo. Las solicitudes
de supresión van directamente de su cuenta de correo al corredor.

No se nos envía nada. No hay cuenta, ni sincronización, ni telemetría, ni ningún
servidor nuestro en el camino. No podríamos decirle cuántas personas usan Delistd ni
a qué corredores han escrito, porque nunca recibimos nada de eso.

Esto se deriva de cómo está construida la herramienta, y puede comprobarlo en el código fuente.

### Qué sale de su equipo

Estas son las únicas conexiones que realiza Delistd. Cada una se puede verificar en el código fuente.

| A | Qué recibe | Cuándo |
| --- | --- | --- |
| Su proveedor de correo | Los correos de supresión que envía (SMTP) y un inicio de sesión para leer las respuestas (IMAP). Si activa las copias (desactivadas de forma predeterminada), cada correo también se envía a su propia dirección | Cuando envía o busca respuestas |
| Los corredores de datos | La solicitud en sí: su nombre y los datos que ingresó, por correo desde su propio buzón. Los formularios de baja y los enlaces de confirmación se abren en el sitio del corredor | Cuando envía, llena un formulario o confirma un enlace |
| GitHub (`github.com`, `release-assets.githubusercontent.com`) | Una descarga de la lista pública de corredores. Ninguno de sus datos; la solicitud solo indica `delistd-update-brokers` | Solo cuando ejecuta `delistd update` o presiona el botón en Configuración. Si activa el aviso de listas nuevas (desactivado de forma predeterminada), Delistd también consulta una vez al día. Un asistente de IA conectado a Delistd también puede hacer esta consulta. |
| Microsoft | El inicio de sesión, para cuentas de Outlook.com, Hotmail y Live | Al iniciar sesión y cuando se renueva el token |
| Su asistente de IA | Lo que devuelven las herramientas, si ejecuta `delistd mcp` y aprueba un lote | Solo mientras `delistd mcp` está en ejecución |

No se contacta nada más. Delistd no verifica si hay versiones nuevas, no carga fuentes ni scripts de otros sitios y no envía informes de fallas. El [modelo de seguridad y privacidad](https://github.com/drumandbytes/delistd/blob/main/docs/security.md) indica dónde se aplica cada uno de estos puntos en el código.

### Inicio de sesión en Outlook.com

Microsoft solo acepta OAuth para las cuentas de Outlook.com, Hotmail y Live. Si usa ese inicio de sesión, usted autoriza a Delistd en la propia página de Microsoft y su computadora se comunica directamente con Microsoft. El inicio de sesión (un token de actualización) se guarda en su computadora, cifrado como una contraseña, y se usa únicamente para enviar sus solicitudes y leer las respuestas. Drumandbytes registró la aplicación «Delistd» en Microsoft, pero no recibe tokens, ni correo, ni una lista de quién ha iniciado sesión. Microsoft, como proveedor de su cuenta, trata el inicio de sesión conforme a sus propias condiciones de privacidad. Microsoft muestra la aplicación en su página de autorización como de un editor verificado (Drumandbytes OÜ). Puede revocar Delistd en cualquier momento en los permisos de aplicaciones de su cuenta de Microsoft.

## Este sitio web

El sitio son páginas estáticas servidas por Cloudflare Pages. Cloudflare está
delante y conserva dos tipos de recuentos agregados:

- Visitas a páginas (Cloudflare Web Analytics): qué páginas se visitan,
  aproximadamente cuántas veces, y los sitios de origen.
- Referencias: qué sitio o enlace envió una visita: el nombre del sitio de origen (o
  una etiqueta breve que añadimos a nuestros propios enlaces) y la ruta de la página, sin la cadena
  de consulta. Se conservan durante tres meses.

Ninguno instala cookies, usa un identificador entre sitios ni almacena su dirección
IP. No hay forma de que podamos singularizarle en ellos, y por eso tampoco
hay un aviso de cookies que aceptar.

Interviene un encargado del tratamiento para servirle esta página:

| Quién | Qué ve | Por qué |
| --- | --- | --- |
| Cloudflare | Su dirección IP y las cabeceras de la petición, como cualquier servidor web | Servir el sitio, recuentos agregados de visitantes |

## Configuración y soporte de pago

La herramienta y este sitio web nunca ven sus credenciales ni las respuestas de los corredores. Si pide un presupuesto a [Drumandbytes OÜ](/es-419/support/) o paga por ayuda de configuración, es una relación aparte, y Drumandbytes OÜ (Estonia, datos más abajo) es el responsable del tratamiento de lo que ello implica.

Lo que recogemos de usted: su nombre y dirección de correo, lo que nos cuente sobre su configuración (sistema operativo, país, proveedor de correo), la hora elegida y los datos de facturación de una factura. Necesita facilitárnoslos para que podamos presupuestar y hacer el trabajo.

| Qué | Por qué | Durante cuánto tiempo |
| --- | --- | --- |
| Nombre, dirección de correo y lo que nos escribió | Para responderle, dar un presupuesto y hacer el trabajo | Mientras la consulta o el trabajo estén abiertos; si no se convierte en cliente, se eliminan |
| Correspondencia con clientes | Para atenderle y gestionar cualquier reclamación | Hasta tres años después del trabajo, y después se eliminan |
| Datos de facturación de una factura | Para facturarle y cumplir nuestras obligaciones contables | Siete años, como exige la Ley de Contabilidad de Estonia |

Las sesiones de configuración en directo no se graban. Durante una sesión podemos ver su pantalla, que puede mostrar su perfil o las respuestas de los corredores, pero no conservamos nada de ello. Usted escribe la contraseña de su buzón en su propia computadora; nunca la recibimos, la anotamos ni conservamos ningún acceso a su equipo después.

Quién más lo gestiona: Usamos algunos proveedores para llevar esto, y actúan siguiendo nuestras instrucciones:

| Quién | Qué gestionan | Por qué |
| --- | --- | --- |
| Stripe | Sus datos de pago y la factura | Cobrar, recibos e impuestos, en su caso |
| Nuestro proveedor de correo | Sus mensajes hacia y desde nosotros | Responderle |

Algunos de estos proveedores pueden tratar datos fuera del EEE. Cuando lo hacen, se apoyan en garantías que la ley reconoce, como una decisión de adecuación o cláusulas contractuales tipo. No vendemos sus datos ni los usamos para marketing, y no tomamos decisiones automatizadas sobre usted.

Las [condiciones de la configuración de pago](/support/terms/) cubren el resto.

## Base jurídica

Analítica agregada y sin cookies en un sitio público: interés legítimo,
artículo 6, apartado 1, letra f, del RGPD. Saber aproximadamente cuántas personas encuentran el proyecto es
proporcionado, y no puede identificar a nadie.

Configuración y soporte de pago: la aplicación de medidas precontractuales a petición suya y
la ejecución del contrato (artículo 6, apartado 1, letra b), y la conservación de facturas porque la ley lo
exige (artículo 6, apartado 1, letra c).

## Sus derechos

No conservamos ningún dato personal suyo procedente de este sitio web; no se almacena nada más allá de
los recuentos agregados y lo que los encargados mencionados conserven en sus propios registros.
Así que no hay nada suyo que podamos exportar o eliminar.

Si nos ha escrito o ha sido cliente, puede preguntarnos qué conservamos, pedir que se
rectifique o se suprima, pedir que limitemos su uso, recibirlo en un formato
utilizable u oponerse a que lo usemos. La supresión no alcanza a las facturas que debemos conservar
por ley. Cuando nos basemos en su consentimiento, puede retirarlo en cualquier momento. Escriba a
<privacy@drumandbytes.com> y responderemos en un plazo de un mes.

Si usa la herramienta, los datos están en su computadora, bajo su control. Borre
la base de datos y desaparecen.

## Quién es el responsable

Delistd la gestiona Drumandbytes OÜ (código de registro 17599202), Uus-Sadama tn 21-207,
10120 Tallin, Estonia. Escriba a <privacy@drumandbytes.com> sobre cualquier cosa de
esta página, incluidos los derechos anteriores.

También puede plantear cualquier asunto públicamente en una
[incidencia de GitHub](https://github.com/drumandbytes/delistd/issues/new).

Si cree que nos hemos equivocado, puede reclamar ante la Inspección de Protección de Datos de Estonia
(Andmekaitse Inspektsioon, <https://www.aki.ee>) o, si
está en otro lugar de la UE o del EEE, ante su autoridad nacional de protección de datos; véase [Autoridades de privacidad](/es-419/authorities/).
