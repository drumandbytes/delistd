---
title: "Modelo de seguridad y privacidad"
description: "Qué guarda Delistd, qué sale de su computadora, cómo se protegen las contraseñas de correo y las verificaciones que se aplican a las respuestas de los corredores, los enlaces y las actualizaciones de la lista."
---

Esta es una traducción por comodidad; la versión en inglés es la que prevalece.

Delistd se ejecuta en su propia computadora. Esta página explica qué conserva, qué envía y cómo trata los datos en los que no puede confiar. Las verificaciones descritas están en el código.

## Qué sale de su computadora

- Los correos de solicitud de eliminación salen de su cuenta de correo hacia los corredores. Delistd lee las respuestas con un inicio de sesión en su propio buzón. Si activa las copias (desactivadas de forma predeterminada), cada correo también se envía a su propia dirección.
- Los formularios de baja y los enlaces de confirmación se abren en el sitio web del propio corredor.
- GitHub recibe una solicitud de la lista pública de corredores cuando usted pide una actualización. No se envía ningún dato suyo. Si activa el aviso de listas nuevas (desactivado de forma predeterminada), Delistd también consulta una vez al día. Un asistente de IA conectado a Delistd también puede hacer esta consulta.
- Las cuentas de Outlook.com inician sesión directamente con Microsoft.
- No se envía nada al proyecto Delistd. No hay cuenta, sincronización ni telemetría.

## Qué se guarda

Su perfil, configuración e historial son archivos en `~/.delistd`. El archivo de configuración solo lo puede leer usted. Las contraseñas de correo se cifran con una clave vinculada a su equipo y a su usuario, por lo que un archivo copiado no funciona en otro lugar. Puede agregar una frase de contraseña; a partir de entonces las contraseñas no se pueden descifrar sin ella y no hay recuperación si la olvida. Sus marcas en la lista de eliminación de cuentas se guardan en la base de datos del historial y nunca en el archivo de configuración.

## La interfaz web

Solo escucha en localhost y no tiene inicio de sesión. Rechaza las solicitudes dirigidas a otros nombres de host y las iniciadas por otros sitios web. Si la ejecuta en un contenedor, publique el puerto solo en `127.0.0.1`.

## Las respuestas no son confiables

- Una respuesta que dice «listo» o «no tenemos datos suyos» solo cambia el estado de una solicitud cuando el servidor de correo receptor avaló al remitente (un resultado DMARC o DKIM aprobado) o la respuesta cita el mensaje que usted envió. De lo contrario, se guarda para que la lea y se marca para revisión.
- Un aviso de rebote sin esa prueba nunca se usa para eliminar automáticamente la dirección de un corredor.
- Con varios perfiles en un mismo buzón, una respuesta se archiva en el perfil cuyo mensaje cita.
- Los enlaces de confirmación solo se abren si usan `https`, apuntan al dominio del propio corredor remitente y permanecen en él en cada redirección. Los formularios solo se llenan en las páginas `https` del propio corredor.

## La lista de corredores

Las actualizaciones están firmadas. Delistd rechaza las listas que no están firmadas con su clave, y esta comprobación no se puede desactivar. La lista decide a dónde se envían sus datos por correo. Una actualización se valida antes de reemplazar algo, y Delistd rechaza una actualización en la que más del 20 % de los corredores existentes hayan cambiado su dirección de correo, enlace de baja o sitio web (o se hayan agregado o eliminado), salvo que use `--force`. Después de actualizar Delistd, la lista incluida en la nueva versión prevalece sobre una descarga anterior hasta que vuelva a actualizar.

## Límites de envío

El límite diario (450 por defecto) se cuenta para todo el buzón: los perfiles que envían desde la misma cuenta lo comparten, y también los correos de eliminación de cuentas. Delistd se detiene después de tres fallas de autenticación seguidas.

Encontrará todos los detalles en la [documentación de seguridad](https://github.com/drumandbytes/delistd/blob/main/docs/security.md). Para informar un problema, abra un [issue en GitHub](https://github.com/drumandbytes/delistd/issues) o escriba a {{< param supportEmail >}}.

## Informar una vulnerabilidad

No abra un issue público para una vulnerabilidad de seguridad. Use el [reporte privado de vulnerabilidades](https://github.com/drumandbytes/delistd/security/advisories/new) de GitHub o escriba a contact@drumandbytes.com. Recibirá un acuse de recibo en 5 días hábiles y una primera evaluación en 10. Las correcciones se mencionan en las notas de la versión. La política completa está en la [política de seguridad de Drumandbytes](https://github.com/drumandbytes/.github/blob/main/SECURITY.md). Nunca incluya una contraseña ni un token.
