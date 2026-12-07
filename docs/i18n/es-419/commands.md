<!-- description: Todos los comandos, opciones y claves de config.yaml de Delistd: enviar solicitudes de supresión, vigilar su bandeja de entrada y ejecutar la interfaz web local. -->

# Comandos y configuración

```bash
go build -o delistd ./cmd/delistd   # build
go test ./...                       # test
```

## Comandos

Todos los comandos salvo `profile`, `add-broker` y `list-brokers` aceptan una opción global `--profile <id>`; omítala si tiene un solo perfil, y es obligatoria cuando hay varios ([multi-profile.md](multi-profile.md)). `--config <path>` y `--brokers <path>` también son globales.

| Command | What it does |
|---|---|
| `delistd` / `delistd serve [-p 3000] [--listen 0.0.0.0] [--allowed-hosts lan,local]` | La interfaz web (lo que ejecuta hacer doble clic en el binario). `--listen` y `--allowed-hosts` son para contenedores y redes locales ([docker.md](docker.md)) |
| `init` | Configuración interactiva |
| `send [--dry-run] [--resend] [--ignore-daily-limit] [--manual] [--list full\|verified] [--broker id] [--region eu] [--category c] [--exclude id] [--status eligible\|never\|failed\|all]` | Envía solicitudes de supresión; `--manual` recorre la lista para que usted envíe cada una |
| `draft [<broker-id>...] [--region] [--category] [-o dir]` | Genera los correos, en la salida estándar o un `.eml` por corredor |
| `mark-sent <broker-id>... [--region] [--category] [--dry-run]` | Registra una solicitud enviada a mano |
| `monitor [--days 7] [--watch] [--reclassify]` | Revisa la bandeja de entrada en busca de respuestas; `--reclassify` vuelve a ejecutar el clasificador sobre todas las respuestas guardadas |
| `status [--limit 50]` / `pipeline` | Historial y estadísticas; qué corredores necesitan seguimiento |
| `confirm` / `fill` | Presione los enlaces de confirmación de los correos de los corredores; rellena formularios de exclusión con un navegador. `DELISTD_CHROME_URL=http://host:9222` se conecta a un Chrome existente ([docker.md](docker.md)) |
| `export [-o file] [--format html\|json] [--since 2026-01-01]` | Informe de pruebas para una reclamación ante una APD o noyb |
| `complaint [broker-id...] [-o dir] [--lang xx]` | Redacta una reclamación del art. 77 del RGPD por cada responsable fuera de plazo (o los indicados), en el idioma de la autoridad (24 idiomas; `--lang en` fuerza el inglés). Archivos de texto, modo 0600; solo autoridades del RGPD/RGPD del Reino Unido |
| `list-brokers [--region] [--category] [--search text] [--missing-email] [--all-countries]` | La lista de corredores, sin los que solo atienden a países distintos del de su perfil |
| `add-broker` | Añade un corredor propio |
| `mark-bounced <broker-id>...` / `cleanup-bounces` | Corrige el registro cuando un correo rebotó; encuentra y elimina direcciones que rebotan |
| `audit-brokers [--region] [--category] [--timeout 10] [--fail-on-dead] [--fix]` | Comprobación de MX y de actividad del sitio web; `--fix` elimina los dominios de correo inactivos |
| `validate-brokers [file]` | Comprobación estructural (ids, nombres, regiones, correos, URL; salida distinta de cero si hay un problema); sin argumento comprueba ambas listas integradas |
| `update-brokers [--check]` | Descarga la última lista (condicional; escribe `~/.delistd/brokers.yaml`) |
| `auto [--once] [--every 6h]` | Ciclo desatendido: envía lo que corresponde para cada perfil y después revisa las bandejas de entrada |
| `schedule install\|remove\|status` | Hace que launchd o systemd ejecuten `auto --once` cada 6 horas |
| `passphrase set\|clear` | Barrera adicional para las contraseñas de correo almacenadas ([README](../README.md#security)) |
| `profile list\|add\|edit\|remove` | Perfiles con nombre |
| `oauth login [--client-id ID] [--email ADDRESS]` | Inicia sesión en Outlook.com con un código de dispositivo y la guarda como cuenta de envío y de bandeja de entrada ([outlook.md](outlook.md)); requiere una configuración existente. Usa la aplicación compartida de Microsoft de Delistd salvo que `--client-id`, un `client_id` de la configuración o `DELISTD_OAUTH_CLIENT_ID` indiquen otra cosa |
| `mcp [--demo] [--headless] [--chrome-path p]`, `mcp approve <id>`, `mcp pending` | Servidor MCP local por stdio (experimental); aprueba o enumera los lotes del agente ([mcp.md](mcp.md)) |
| `guides [-o site/data]` | Mantenedores: escribe los datos con los que el sitio web construye sus páginas de guías |

**Lista de corredores.** Está integrada en el binario. Para `send`, `draft`, `mark-sent`, `fill`, `confirm`, `monitor`, `export`, `complaint` y `serve` el orden es: `--brokers <path>`, después `options.broker_file`, después `options.broker_list: verified` (la lista más pequeña procedente de registros, `data/brokers-verified.yaml`), después `~/.delistd/brokers.yaml` (de `update-brokers`), y por último la lista completa integrada. `send --list full|verified` anula `options.broker_list` en una ejecución. Los demás comandos (`audit-brokers`, `guides`, `list-brokers`) siempre usan la lista completa. `add-broker` y `cleanup-bounces` editan `./data/brokers.yaml` en una copia del código fuente (o el archivo de `--brokers`); una copia instalada escribe sus propias entradas en `~/.delistd/brokers.local.yaml`, combinadas sobre la lista en uso (mismo id: prevalece la suya) y que `update-brokers` nunca toca. Un `cleanup-bounces --remove` instalado (y el botón Clear de la interfaz web) registra solo la dirección que rebota, en `~/.delistd/dead-emails.yaml`: cualquier corredor cuyo correo actual figure en él se carga con el correo vacío y una nota con fecha, y el resto de la entrada sigue las actualizaciones de la lista; si una lista posterior da a ese corredor una dirección nueva, se usa la nueva. Las versiones anteriores copiaban la entrada vaciada completa en `brokers.local.yaml`; al cargar la lista, esas copias sin modificar se convierten en entradas de `dead-emails.yaml` y se deja intacto lo que usted haya editado.

**Opciones de selección.** `--region` y `--category` se repiten o admiten comas en `send`, `draft`, `mark-sent`, `list-brokers` y `audit-brokers` (los valores se combinan con OR dentro de una opción y con AND entre opciones); `send` también admite `--broker` y `--exclude`. `--status eligible` (el valor por defecto) significa nunca enviado, fallido, o último éxito hace al menos 25 días.

**Automatización.** `auto --once` ejecuta un ciclo; sin ella, `auto` se repite cada `--every` (mínimo 1h) en primer plano y se niega a arrancar mientras esté instalada la tarea del sistema operativo. `schedule install` escribe un agente de launchd (`~/Library/LaunchAgents/com.drumandbytes.delistd.auto.plist`, salida en `auto.log` junto a la configuración) o un temporizador de usuario de systemd (`delistd-auto.timer`, salida en el journal) que ejecuta `auto --once --config <abs path>` a las 00:07, 06:07, 12:07 y 18:07; las franjas perdidas se ejecutan al reactivarse el equipo. Es cada 6 horas, no a diario, porque `daily_send_limit` es una ventana móvil de 24 h: una ejecución exactamente 24 h después encontraría el límite aún agotado. Todos los modos comparten `auto.lock` en el directorio de configuración, de modo que los ciclos nunca se solapan, y escriben el último resultado en `auto-state.json` (que muestra `schedule status`).

La tarjeta Settings → Automation de la interfaz web hace lo mismo sin terminal: instala o elimina la tarea del sistema operativo, activa el planificador integrado (`schedule.enabled`: mientras `serve` está abierto, ejecuta `auto --once` como proceso hijo cada 6 horas) o ejecuta un ciclo ahora. Abarca todos los perfiles. «Send all» se niega mientras un ciclo tenga el bloqueo, y un trabajo pausado por el límite diario y reanudado al arrancar omite los corredores a los que se envió desde que se pausó.

**Equivalentes en la interfaz web.** `export` es History → Export evidence; `complaint` es History → Complaint letters (un .zip, mismas reglas de idioma); `mark-bounced` es el enlace «bounced?» junto a un estado Sent en Brokers; `update-brokers` es Settings → Broker List (también recarga la lista del servidor en ejecución); `add-broker` es Brokers → + Add broker. El mantenimiento de la lista compartida (`audit-brokers`, `validate-brokers`, `cleanup-bounces`, `guides`) y la automatización del navegador (`fill`, `confirm`) siguen siendo solo de CLI. La correspondencia completa: [ui-cli-parity.md](ui-cli-parity.md).

## Configuración

`delistd mcp` comparte la configuración, la lista de corredores, los perfiles y el historial de la interfaz web; los lotes solo empiezan después de que usted los apruebe ([mcp.md](mcp.md)). Es experimental y queda fuera del contrato de estabilidad ([stability.md](stability.md)).

La configuración del usuario se guarda en `~/.delistd/config.yaml` (véase `config.example.yaml` para el esquema completo). Secciones principales:

- `profiles`: una entrada por persona: `id` (estable, guardado en el historial, `default` para el que crea `delistd init`) + nombre/dirección/correo + `additional_emails`/`name_variants`/`previous_addresses`/`additional_phones` para detectar registros indexados con identidades antiguas (editables en `delistd init` / `delistd profile edit` y en el formulario de perfil web, uno por línea). Cada entrada puede definir su propio `mail.email`/`mail.inbox` para enviar/vigilar a través de una cuenta dedicada en lugar de los bloques compartidos de más abajo; véase [multi-profile.md](multi-profile.md). `passphrase_protected` (nivel superior) lo establece `delistd passphrase set` y marca las contraseñas de correo como protegidas por frase de contraseña. `country` es un código ISO 3166-1 alfa-2 (`init` y el formulario web aceptan un nombre y guardan el código). Una configuración 1.x (bloque `profile:` de nivel superior, país en texto libre, `email.provider`) se migra en la primera carga y el original se guarda con las contraseñas en blanco
- `email`: `from` + `smtp` (`host`, `port`, `username`, `password`). TLS está activado por defecto: puerto 465 = TLS implícito, cualquier otro puerto = STARTTLS obligatorio; `use_tls: false` solo se acepta sin nombre de usuario (un relé local). Los hosts de loopback (Proton Mail Bridge) omiten la verificación del certificado. `provider:` es opcional (solo se acepta `smtp`). Los ajustes preestablecidos de configuración están en `internal/config/providers.go`
- `options`: `template` (`gdpr`/`ccpa`/`generic`, o `custom` para usar su propio texto `custom_template`: plantilla de Go con los campos integrados, primera línea opcional `Subject: ...`), `rate_limit_ms`, `daily_send_limit`, `broker_list` (`full`/`verified`), `broker_file` (ruta a su propia lista), `regions`, `excluded_brokers`, `excluded_categories` (omite todos los corredores de una categoría, p. ej. `requires-id`), `send_mode` (`manual` = Delistd nunca envía; genere con `draft` / `send --manual`, registre con `mark-sent`; no hace falta bloque `email:`)
- `email.smtp` / `inbox` también admiten `auth: oauth2` y `client_id` para Outlook.com, escritos por `delistd oauth login` (el token de actualización se guarda, cifrado, en `password`). Véase [outlook.md](outlook.md)
- `inbox`: ajustes de IMAP (`provider` = un id preestablecido que rellena `server`/`port`, o defínalos directamente; 993 = TLS, otros puertos = STARTTLS), para `monitor`/`pipeline`/la revisión de la bandeja de entrada de la interfaz web. Compartida por defecto entre todos los perfiles que no definan su propia anulación `mail.inbox` (véase [multi-profile.md](multi-profile.md#shared-inbox)); `monitor` revisa todas las bandejas de entrada distintas en una ejecución, y la revisión/nueva revisión de la interfaz web solo la bandeja del perfil activo
- `pipeline`: ajustes de automatización del navegador para `fill`
- `schedule`: `enabled: true` hace que un `delistd serve` en ejecución lance un ciclo automatizado cada 6 horas (la alternativa integrada cuando no está configurada la tarea del sistema operativo de `schedule install`; se ignora mientras lo está). También se define desde la tarjeta Settings → Automation de la interfaz web
