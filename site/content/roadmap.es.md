---
title: "Hoja de ruta"
description: "En qué trabaja Delistd a continuación, qué se está considerando y qué ya se ha publicado. Temas sin fechas."
---

Esta es una lista de intenciones sin fechas, y nada de ello es una promesa. Abarca lo que el proyecto piensa hacer, y lo que no, durante aproximadamente el próximo año. Lo que ya se ha publicado está en el [registro de cambios](/changelog/). Las ideas y los votos son bienvenidos en [Discussions](https://github.com/drumandbytes/delistd/discussions).

## Lo siguiente: versión 4.0

Una versión mayor, porque los dos puntos siguientes pasan a formar parte del [contrato de estabilidad](https://github.com/drumandbytes/delistd/blob/main/docs/stability.md).

**La lista de corredores como publicación de datos.** Hoy la lista es un archivo YAML que se descarga de la rama principal. El plan:

- La lista de corredores, la lista de eliminación de cuentas y la lista de autoridades de protección de datos se publican como versiones fechadas, numeradas y firmadas. El YAML sigue siendo la fuente que editan los colaboradores; la CI lo compila en un paquete compacto.
- Actualizar pasa a ser «descargar la nueva versión», con una nota de lo que ha cambiado, y ya no requiere una nueva versión de la aplicación.
- Un aviso opcional de que hay una lista nueva. Está desactivado por defecto y pregunta una sola vez. Activarlo significa que la aplicación descarga un archivo pequeño como mucho una vez al día, y la [página de privacidad](/es/privacy/) lo dirá. Sin él, no se contacta con nada a menos que pulse el botón de actualizar.

**El servidor MCP deja de ser experimental.** `delistd mcp` será estable cuando los nombres y argumentos de sus herramientas lleven varias versiones menores sin cambios. Hasta entonces queda fuera del contrato.

## No previsto

- **Una versión alojada.** No hay cuenta, sincronización ni telemetría, y el proyecto nunca recibe sus datos. Un servicio que guardara sus datos lo rompería, así que Delistd sigue siendo algo que usted mismo ejecuta.
- **Cualquier cosa que contacte con el proyecto por su cuenta.** La única comprobación saliente opcional de la hoja de ruta es el aviso de la lista de corredores de arriba, y viene desactivado por defecto.

## En consideración

- **Un sistema de diseño.** Un conjunto documentado de componentes y tokens, una página de guía de estilo que muestre cada uno en todos sus estados y una comprobación de accesibilidad en la CI. La interfaz ya tiene las piezas; esto las dejaría por escrito y coherentes.
- **Preferencias de la interfaz.** Más opciones sobre cómo se ve y se comporta la interfaz. Cuáles está por decidir; cuéntenoslo en Discussions.
- **Mac App Store, iPhone e iPad.** En exploración. Una app de Mac en entorno aislado alrededor de la interfaz web podría limitar la automatización del navegador y las ejecuciones programadas. iPhone e iPad son más difíciles: iOS no deja que una app se ejecute en segundo plano como Delistd vigila su bandeja, así que sería otra app, no un port. Por ahora es investigación.

## Publicado recientemente

- Las respuestas que piden un identificador publicitario móvil se marcan, y puede responder sin enviarlo a nadie más (3.5).
- La lista de eliminación de cuentas, con un enlace a la página de borrado de cada servicio.
- Una [demo interactiva](/try/es/) con datos ficticios, en 35 idiomas.
