<!-- description: Envíe y registre solicitudes de supresión para más de una persona desde una única instalación de Delistd, con un historial totalmente separado por perfil. -->

# Varios perfiles

Una instalación puede enviar y registrar solicitudes de supresión para más de una identidad (una pareja, un familiar) con la misma configuración, lista de corredores y bandeja de entrada, manteniendo separados el historial, el estado del proceso y los trabajos de envío de cada perfil. A la mayoría de las instalaciones les basta con el perfil que crea `delistd init`; todo lo que sigue importa cuando ejecuta `delistd profile add`.

Una instalación de un solo perfil no necesita cambios. `config.Load` traslada un bloque `profile:` de nivel superior heredado (anterior a 0.11) a `profiles:` como `id: default` y conserva el original como `config.yaml.1x.bak`. En el historial se añadió una columna `profile_id TEXT NOT NULL DEFAULT 'default'` a `removal_requests`, `broker_responses` y `pending_tasks`, que rellena todas las filas antiguas; `TestMigrationBackfillsExistingRowsToDefaultProfile` lo comprueba.

## Configuración

```yaml
profiles:
  - id: default        # created by `delistd init` or web setup
    first_name: ...
  - id: spouse
    first_name: ...
```

- `GetProfiles()` es la lista resuelta (un `default` vacío antes de la configuración); `PrimaryProfile()` es la entrada `default`, o si no la primera, y es la que edita `init`.
- `GetProfile(id)` resuelve uno: un `id` vacío con un solo perfil es ese perfil, un `id` vacío con varios es un error que enumera los ID (por eso `--profile` es «obligatorio si hay ambigüedad»), y un `id` no vacío coincide sin distinguir mayúsculas o da error.
- `Validate()` comprueba todos los perfiles (ID únicos sin distinguir mayúsculas, nombre y correo obligatorios).

El código está en `internal/config/profiles.go` y `mail.go`.

### Cuentas de correo por perfil

Por defecto, todos los perfiles comparten los bloques de nivel superior `email:` (SMTP) e `inbox:` (IMAP). Un perfil puede definir en su lugar su propio bloque `mail:`, de modo que las solicitudes de cada persona no se acumulen en una sola dirección, lo que reduce los límites de envío por corredor y facilita atribuir las respuestas ([#75](https://github.com/drumandbytes/delistd/issues/75)):

```yaml
profiles:
  - id: spouse
    first_name: ...
    mail:
      email:               # replaces the shared email: block for this profile's sends
        from: spouse@example.org
        smtp: { host: smtp.fastmail.com, port: 465, username: spouse@example.org, password: app-password }
      inbox:               # replaces the shared inbox: block for this profile's replies
        enabled: true
        provider: fastmail # a preset id fills server and port, or set them directly
        email: spouse@example.org
        password: app-password
```

Cualquiera de los dos campos es opcional: un perfil puede enviar desde su propia cuenta y seguir compartiendo la bandeja de entrada por defecto, o al revés. Los proveedores solo de envío (Amazon SES) reciben únicamente `email`, de modo que sus respuestas recurren a la bandeja de entrada compartida.

`EmailForProfile(p)` e `InboxForProfile(p)` devuelven la cuenta efectiva (la anulación, o si no el bloque compartido); todas las rutas de envío pasan por `EmailForProfile`. `ConfiguredInboxes()` enumera todas las bandejas de entrada activas distintas entre los perfiles, sin duplicados por dirección: `delistd monitor` revisa cada una (de forma concurrente solo con `--watch`; cada bandeja tiene un límite de 5 minutos por revisión), mientras que la revisión, la nueva revisión y la reclasificación de la interfaz web solo cubren la bandeja del perfil activo, así que ejecute `monitor` para todas. `delistd profile add|edit` y los formularios de perfil web (`partials/mail-account.html`, `mailform.go`) definen la anulación con los mismos ajustes preestablecidos que la configuración.

## Ámbito del historial

Casi todos los métodos de `history.Store` reciben un `profileID` y filtran por él. Uno es global a propósito, `GetAllBrokerResponses`, porque actúa sobre la única bandeja de entrada compartida.

**Bandeja de entrada compartida.** Un buzón compartido por varios perfiles recibe todas sus respuestas juntas, así que una respuesta se atribuye al perfil que realmente escribió a ese corredor, no al que esté activo en la sesión que hace la revisión. `Store.ResolveProfileForReply(brokerID, refs)` busca primero la fila de `removal_requests` cuyo `Message-ID` cita la respuesta (`In-Reply-To`, después `References`, sin distinguir mayúsculas y sin los corchetes angulares). Solo si ninguna coincide recurre a `ResolveProfileForBroker`, la solicitud más reciente a ese corredor entre todos los perfiles (después `default`). `inbox.RecordReply` la invoca por cada correo antes de guardar la respuesta clasificada. Por tanto, dos perfiles que escribieron al mismo corredor reciben cada uno su propia respuesta cuando esta cita su mensaje.

**Límite diario compartido.** El límite de envío del proveedor pertenece a la cuenta, así que `options.daily_send_limit` se cuenta por buzón: `Config.MailboxProfileIDs` enumera todos los perfiles que envían por el mismo host SMTP y nombre de usuario (sin distinguir mayúsculas), y `send` cuenta las últimas 24 horas de envíos de todos ellos. Un perfil con su propia cuenta `mail.email` cuenta solo consigo mismo. Los correos de eliminación de cuenta cuentan para el mismo total. Los perfiles que comparten una cuenta comparten, por tanto, un único límite, no uno cada uno.

## CLI

La opción global `--profile <id>` pasa por `resolveProfile(cfg)` y se aplica a `send`, `status`, `monitor`, `pipeline`, `fill`, `confirm`, `mark-bounced`, `export`, `draft` y `mark-sent`. `profile list|add|edit|remove` gestionan las entradas. Volver a ejecutar `init` sobre una configuración existente conserva los perfiles añadidos con `profile add` y mantiene sincronizada una entrada `default` con los campos que acaba de volver a introducir.

## Interfaz web

- El perfil activo es una cookie simple, `delistd_profile`, no el `SessionStore`, que existe solo para el asistente de configuración. `Server.activeProfile(r)` la valida contra los perfiles configurados y recurre al primero.
- `POST /api/profile` (`handleAPISwitchProfile`) valida `profile_id`, establece la cookie y redirige a un valor `redirect` del mismo origen.
- Los datos de plantilla de cada página incluyen `Profiles`, `ActiveProfile` y `CurrentPath`, de modo que la navegación puede mostrar el selector (un `<select>` de envío automático, visible solo con más de un perfil) sin que cada controlador tenga que cablearlo.
- Los trabajos de envío llevan `ProfileID`, y `JobManager.GetActive(profileID)` y `CreateIfNoActive(total, profileID)` están acotados por perfil, de modo que dos perfiles pueden enviar a la vez sin un conflicto de «trabajo ya activo».

## Añadir una ruta de datos por perfil

Un nuevo método de `history.Store`, o una ruta web o de CLI que toque datos específicos del usuario, recibe un `profileID` y filtra por él, como los existentes. Si los datos proceden de la bandeja de entrada compartida, determine el propietario con `ResolveProfileForBroker` en lugar de usar el perfil activo.
