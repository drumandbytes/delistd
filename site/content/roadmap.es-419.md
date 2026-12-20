---
title: "Hoja de ruta"
description: "En qué trabaja Delistd a continuación, qué se está considerando y qué ya se publicó. Temas sin fechas."
---

Esta es una lista de intenciones sin fechas, y nada de ello es una promesa. Abarca lo que el proyecto piensa hacer, y lo que no, durante aproximadamente el próximo año. Lo que ya se publicó está en el [registro de cambios](/changelog/). Las ideas y los votos son bienvenidos en [Discussions](https://github.com/drumandbytes/delistd/discussions).

## Lo siguiente: versión 4.0

Una versión mayor, porque los dos puntos siguientes pasan a formar parte del [contrato de estabilidad](https://github.com/drumandbytes/delistd/blob/main/docs/stability.md).

**La lista de corredores como publicación de datos.** Hoy la lista es un archivo YAML que se descarga de la rama principal. El plan:

- La lista de corredores, la lista de eliminación de cuentas y la lista de autoridades de protección de datos se publican como versiones fechadas, numeradas y firmadas. El YAML sigue siendo la fuente que editan los colaboradores; la CI lo compila en un paquete compacto.
- Actualizar pasa a ser «descargar la nueva versión», con una nota de lo que cambió, y ya no requiere una nueva versión de la aplicación.
- Un aviso opcional de que hay una lista nueva. Viene desactivado y pregunta una sola vez. Activarlo significa que la aplicación descarga un archivo pequeño como máximo una vez al día, y la [página de privacidad](/es-419/privacy/) lo va a indicar. Sin él, no se contacta nada a menos que presiones el botón de actualizar.

**El servidor MCP deja de ser experimental.** `delistd mcp` será estable cuando esté bloqueado por una prueba y haya resistido una versión: una prueba de superficie y una prueba de portabilidad de esquemas fijan los nombres de las herramientas, los argumentos y los esquemas, y un trabajo de CI lo comprueba con un segundo cliente. Hasta entonces queda fuera del contrato.

## No previsto

- **Una versión alojada.** No hay cuenta, sincronización ni telemetría, y el proyecto nunca recibe tus datos. Un servicio que guardara tus datos lo rompería, así que Delistd sigue siendo algo que ejecutas tú mismo.
- **Cualquier cosa que contacte al proyecto por su cuenta.** La única verificación saliente opcional del plan es el aviso de la lista de corredores de arriba, y viene desactivado por defecto.

## En consideración

- **Un sistema de diseño.** Un conjunto documentado de componentes y tokens, una página de guía de estilo que muestre cada uno en todos sus estados y una verificación de accesibilidad en la CI. La interfaz ya tiene las piezas; esto las dejaría por escrito y coherentes.
- **Preferencias de la interfaz.** Más opciones sobre cómo se ve y se comporta la interfaz. Cuáles está por definirse; cuéntanos en Discussions.
- **Mac App Store, iPhone y iPad.** En exploración. Una app de Mac en entorno aislado alrededor de la interfaz web podría limitar la automatización del navegador y las ejecuciones programadas. iPhone y iPad son más difíciles: iOS no deja que una app corra en segundo plano como Delistd vigila tu bandeja, así que sería otra app, no un port. Por ahora es investigación. Primero van las descargas firmadas y notarizadas fuera de la tienda; la tienda en sí sigue siendo investigación.

## Publicado recientemente

- Cartas para el Reino Unido y Hong Kong, de modo que cada uno de los 19 países con una ley local de protección de datos recibe una carta para su propia ley (3.7).
- Una carta de seguimiento cuando un corredor no respondió dentro del plazo, incluida una versión turca para la KVKK, y una opción para enviar solo tu nombre, correo electrónico y país.
- Las respuestas de otro dominio, o de un subdominio del propio corredor, se asocian a la solicitud correcta. Las respuestas que no coinciden con nada se muestran en una lista, para que puedas archivar una bajo un corredor a mano, en la app y mediante MCP.
- Más corredores del Reino Unido, tres autoridades más (Indonesia, Taiwán, Hong Kong) y avisos de reclamo, como las reglas de presentación de Turquía y Japón, en tu idioma.
- Una verificación de diseño en la CI que carga el sitio y la app en los 35 idiomas y falla si un texto queda cortado o se desborda.
- Las respuestas que piden un identificador publicitario móvil se marcan, y puedes responder sin enviarlo a nadie más (3.5).
- La lista de eliminación de cuentas, con un enlace a la página de eliminación de cada servicio.
- Una [demo interactiva](/try/es-419/) con datos ficticios, en 35 idiomas.
