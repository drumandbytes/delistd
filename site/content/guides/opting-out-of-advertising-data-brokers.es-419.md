---
title: "Cómo excluirse de los corredores de datos publicitarios"
description: "La larga cola de corredores de adtech y de enriquecimiento de datos que compran y venden sus identificadores de dispositivo y datos de contacto, y por qué un único correo bien redactado cubre a la mayoría."
---

La mayoría de las empresas del [directorio de corredores](/es-419/brokers/) no son
sitios de búsqueda de personas, sino **corredores de publicidad y de
enriquecimiento de datos**: compran, enriquecen y revenden perfiles de marketing
(intereses, intención de compra, ubicación aproximada, atributos del hogar) a
anunciantes y a otras empresas de datos.

Rara vez tienen una página vistosa de «elimíneme». Pero se les aplican las mismas
leyes y el mismo correo funciona para casi todos.

## El método

Envíe a cada uno una solicitud de supresión conforme al RGPD (UE/EEE) o una
solicitud de eliminación conforme a la CCPA (California). Delistd lo hace en
bloque: para eso sirve `delistd send`, o puede enviarlas a mano con
`delistd draft` / `delistd send --manual`.

Si Delistd no tiene un correo válido de un corredor, busque en el sitio web de la
empresa una página de privacidad o de «sus opciones de privacidad»; las empresas
de adtech sujetas a las leyes estatales de EE. UU. cada vez la tienen más a menudo.

## Qué esperar

- Muchos no responderán, pero siguen obligados a actuar.
- Algunos dirán que «no le reconocen» porque trabajan con cookies o
  identificadores de dispositivo, no con su nombre. Si no lleva sus
  identificadores de seguimiento (por ejemplo, porque bloquea las cookies de
  terceros), puede que de verdad no haya nada vinculado a su nombre, pero la
  solicitud les obliga igualmente a comprobarlo.
- Unos pocos le pedirán que use un formulario concreto. Hágalo.

## Identificadores de dispositivo y de publicidad {#device-ids}

Algunas empresas de publicidad conocen su teléfono, televisor o navegador principalmente por un número identificador. No indican que guarden su nombre ni su dirección de correo, así que Delistd no les envía correos. Debe actuar desde el propio dispositivo, en este orden.

1. Para que se eliminen datos, abra primero el enlace de la empresa que aparece abajo en el dispositivo o navegador en cuestión. Su formulario lee allí el identificador o le pide que ingrese su ID de publicidad.
2. Luego detenga el rastreo posterior. iPhone: Configuración → Privacidad y seguridad → Rastreo, desactive "Permitir que las apps soliciten rastrearte". Android: Configuración → Privacidad → Anuncios, borre el ID de publicidad.
3. En un televisor inteligente, desactive la personalización de anuncios y los datos de visualización. En el navegador, bloquee las cookies de terceros y borre las existentes.

Si borra antes el ID o las cookies, es posible que la empresa ya no encuentre los datos anteriores. Algunas empresas solo permiten darse de baja, no eliminar los datos.

### Empresas

{{< device-id-vendors >}}
