<!-- description: Qué promete el versionado semántico de Delistd: la configuración, la CLI, los datos y los formatos que no se romperán dentro de una versión mayor. -->

# Estabilidad y versionado

Delistd sigue el [versionado semántico](https://semver.org/). Un cambio que pueda romper una instalación que funciona requiere una nueva versión mayor; las nuevas funciones llegan en versiones menores, y las correcciones y actualizaciones de la lista de corredores en versiones de parche.

Esta página define qué cuenta como «una instalación que funciona».

## Estable: no se romperá dentro de una versión mayor

- **`config.yaml`**: cada clave del esquema de [configuration.md](configuration.md#every-key) y [commands.md](commands.md#configuración), incluidas `social.*`, `inbox.account_replies` y `options.no_local_law`. Una configuración que funciona en 3.0 sigue cargándose y comportándose igual en todas las 3.x. Las claves nuevas son opcionales y por defecto mantienen el comportamiento anterior; `inbox.auth_server_id` es una de esas claves aditivas. Los formatos antiguos se siguen cargando y se reescriben en la forma actual al guardar de nuevo:
  - los formatos 1.x se migran en la primera carga (el original se conserva como `config.yaml.1x.bak`): el bloque `profile:` de nivel superior anterior a 0.11 pasa a ser `profiles: [{id: default}]`, y un `country` en texto libre pasa a ser un código ISO
  - `email.provider` ya no se lee; desaparece al guardar de nuevo
  - `smtp.use_tls` puede establecerse de forma explícita
  - las claves eliminadas, como `pipeline.auto_confirm`, se ignoran
- **Comandos y opciones de la CLI** mostrados por `delistd --help` y `delistd <command> --help`:
  - Los nombres, los argumentos y el significado se mantienen.
  - Códigos de salida: 0 significa éxito y distinto de cero significa fallo. Dos opciones los usan deliberadamente: `delistd update --check` sale con 1 cuando hay una actualización disponible, y `audit-brokers --fail-on-dead` sale con un valor distinto de cero cuando un corredor está inactivo. `fill` y `confirm` salen con un valor distinto de cero cuando fallaron todos los elementos de una ejecución, y `delistd update` sale con un valor distinto de cero cuando rechaza una lista en la que más del 20 % de las entradas cambiaron de correo, de `opt_out_url`, de dominio del sitio web o de id (`--force` la aplica).
  - Una opción retirada sigue funcionando, con una advertencia de obsolescencia, hasta la siguiente versión mayor. (`monitor --once` se retiró en 1.x y se eliminó en 2.0; `auto --once` es otra opción, vigente.)
- **`history.db`**: las actualizaciones migran automáticamente en la primera ejecución sin ningún paso manual. Solo se añaden columnas; `broker_responses.reviewed`, `broker_responses.unverified` y `removal_requests.minimal` (0 en las filas anteriores a su existencia) son adiciones de este tipo. No se admite volver a una versión anterior tras una actualización.
- **Formato de `brokers.yaml`** (`id`, `name`, `email`, `website`, `opt_out_url`, `region`, `category`, `notes` y los opcionales `countries`, `language` y `search_url`): `delistd update` en cualquier versión 3.x descarga la lista actual de `main`, así que el formato solo puede ganar campos opcionales. Un `id` cumple `[A-Za-z0-9][A-Za-z0-9._-]*` (los incluidos están en minúsculas); el nombre de archivo del borrador y de la captura de pantalla de un id con mayúsculas es el id en minúsculas más un hash corto. Sus propias listas de `options.broker_file` siguen siendo válidas.
- **Nombres de campo de `delistd export --format json`**: pueden añadirse campos, nunca renombrarse ni eliminarse. Las herramientas que procesan el informe de pruebas pueden confiar en ellos. 1.3 añadió `pipeline_set_by` y la respuesta y el valor de proceso `no_data_held`; cada solicitud lleva `minimal` (si la carta se envió con `minimal_details`; false en las filas antiguas); los consumidores deben ignorar los valores que no conozcan.

## No cubierto: puede cambiar en cualquier versión

- La interfaz web: sus páginas, rutas, endpoints HTMX y diseño. Es una interfaz local, no una API.
- La salida de la CLI legible por personas: tablas, emojis y redacción. Use `export --format json` para cualquier cosa que lea una máquina.
- La redacción de las cartas de solicitud de supresión y de reclamación y sus traducciones, y el texto traducido de la interfaz web. Se mejora a medida que las respuestas de los corredores nos enseñan qué funciona.
- `delistd mcp` (el servidor MCP, los nombres y argumentos de sus herramientas y sus subcomandos `approve`/`pending`). Es experimental y queda fuera del contrato de estabilidad hasta que se promueva aquí.
- El contenido de las listas de corredores, de `data/social.yaml` (la lista de comprobación para eliminar cuentas), de `data/authorities.yaml` y de los ajustes preestablecidos de proveedores de correo en la configuración. Los ajustes preestablecidos solo rellenan campos, así que uno modificado nunca altera una configuración guardada.
- Los comandos ocultos, como `guides`, el generador de páginas del sitio web del proyecto.
- Los paquetes de Go bajo `internal/`. Delistd es un programa, no una biblioteca.

## Lo que desaparece en Delistd 4.0

Esto sigue funcionando en 3.x. Delistd muestra un aviso sobre cada punto, y solo cuando afecta a su configuración (la página de Ajustes muestra también el primero y el tercero). Una configuración que ya está al día no ve nada.

- **`global` junto con otras regiones** en `options.regions` o `--region`, como `[eu, global]`. Hoy `global` hace que la lista coincida con todos los corredores. En 4.0 deja de hacerlo, así que `[eu, global]` se comporta como `[eu]`. `[global]` por sí solo selecciona únicamente los corredores globales. Quite `global` si solo quería la UE; los corredores globales ya están incluidos para cualquier conjunto de regiones, y una lista vacía sigue significando todos.
- **Archivos de configuración 1.x y el antiguo nombre Eraser.** 4.0 deja de convertir un `config.yaml` de 1.x (cualquier carga en 3.x ya lo hace y conserva `config.yaml.1x.bak`), deja de leer una contraseña de correo cifrada con la antigua clave `eraser/config-secret/v1` y deja de detectar una programación del sistema instalada con el nombre Eraser. Una carga en 3.x vuelve a guardar esa contraseña con la clave actual por sí sola; si no puede (configuración de solo lectura o protegida con frase de contraseña), vuelva a introducir la contraseña en Ajustes o con `delistd init`. Sustituya una programación antigua con `delistd schedule install`.
- **El directorio de datos `~/.eraser`.** 4.0 solo busca en `~/.delistd`. Si el aviso dice que sus datos están en `~/.eraser`, ejecute `mv ~/.eraser ~/.delistd`.
- **Los nombres antiguos de los comandos.** `update-brokers` → `update`, `list-brokers` → `brokers list`, `add-broker` → `brokers add`, `mark-bounced` → `bounces mark`, `cleanup-bounces` → `bounces clear`, `status` → `pipeline` / `pipeline requests`. Los nombres antiguos hacen lo mismo hasta que 4.0 los elimine; cámbielos en sus scripts. `audit-brokers` y `validate-brokers` no desaparecen: solo dejan de mostrarse en `--help`.

## El cambio de nombre Eraser → Delistd

El proyecto cambió su nombre de Eraser a Delistd en 2.3. Todos los nombres antiguos siguieron funcionando durante 2.x. 3.0 eliminó el comando `eraser`, las variables de entorno `ERASER_*` y la etiqueta de imagen `ghcr.io/drumandbytes/eraser`; [upgrading-to-3.0.md](upgrading-to-3.0.md) enumera lo que hay que cambiar. Quedan dos redirecciones: `eraser.drumandbytes.dev` a `delistd.dev` (conservando la ruta) y el cask de Homebrew `eraser`, que el tap renombra a `delistd`.

La antigua ruta de módulo de Go `github.com/drumandbytes/eraser/cmd/eraser@latest` nunca funcionó para 2.x (Go ignora las etiquetas v2+ sin un sufijo de módulo `/v2`) y con la ruta antigua instalaba silenciosamente la v1.8.0. Use `@main`, Homebrew, Docker o una descarga de release. No hay redirección para las rutas de módulo de Go.

Qué cambió de nombre y cómo se trasladan las configuraciones existentes está en [upgrading-to-3.0.md](upgrading-to-3.0.md#renamed-data-and-schedule-names).
