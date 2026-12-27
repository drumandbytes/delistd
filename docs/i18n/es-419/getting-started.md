<!-- description: Configuración paso a paso para quien empieza: descargue Delistd, cree una contraseña de aplicación de Gmail, ejecute el asistente de configuración y envíe sus primeras solicitudes de supresión. -->

# Primeros pasos, paso a paso

Esta guía es para personas que nunca han usado una línea de comandos ni una herramienta autoalojada. Lleva unos 15 minutos. Si se atasca, vaya a [Solución de problemas](#solución-de-problemas).

Delistd se ejecuta en su propia computadora y no tiene ningún servidor nuestro. Adónde van sus datos:

- **Su proveedor de correo** (Gmail, etc.): recibe los correos que envía Delistd y le permite leer las respuestas, mediante su contraseña de aplicación.
- **Los corredores de datos**: reciben sus solicitudes de supresión, que contienen su nombre y los datos que haya ingresado. Los formularios de exclusión y los enlaces de confirmación también abren sitios web de los corredores. Cada corredor al que escribe los recibe, incluidos los que resultan no tener nada sobre usted.
- **GitHub**: solo si presiona «Actualizar la lista de corredores» (o ejecuta `delistd update-brokers`), y entonces Delistd descarga un archivo público. No se envía ninguno de sus datos.
- **Su agente de IA**: solo si activa la función experimental [MCP](mcp.md).

Nada llega al proyecto Delistd, y no hay seguimiento ni telemetría.

## Antes de empezar

Necesita:

- Una computadora con macOS, Windows o Linux. Delistd no es una aplicación para el celular.
- Una dirección de correo desde la que le parezca bien enviar (Gmail, iCloud, Fastmail y otros sirven). Delistd envía cada solicitud de supresión desde ella, de modo que las respuestas de los corredores llegan a su bandeja de entrada.
- Su nombre y, si quiere que los corredores le encuentren con fiabilidad, su dirección postal.

No necesita saber programar.

## Paso 1: Decida cómo se envían los correos

Delistd puede enviar los correos por usted o dárselos para que los envíe usted mismo. Elija ahora, porque de ello depende lo que ingrese después.

| | Delistd los envía | Usted los envía |
|---|---|---|
| Configuración | Un paso adicional: crear una contraseña de aplicación (más abajo) | Nada que configurar |
| Contraseña entregada a Delistd | Una contraseña de aplicación, no la real | Ninguna |
| Esfuerzo por corredor | Ninguno para enviar; algunas respuestas requieren su intervención | Abrir, revisar y enviar cada correo a mano |
| Adecuado para | La mayoría de las personas | Quienes no darán a ninguna herramienta acceso al correo |

Si elige «enviarlos usted mismo», salte al [Paso 5](#paso-5-ejecute-el-asistente-de-configuración) y elija la opción **Omitir** en la página del correo. Consulte [Envío manual](#envío-manual) para ver cómo funciona.

## Paso 2: Obtenga una contraseña de aplicación (Gmail)

Delistd no le pide su contraseña de Google. Pide una **contraseña de aplicación**, una contraseña independiente de 16 caracteres que Google genera para una sola aplicación. Solo puede enviar y leer correo, puede eliminarla en cualquier momento y su contraseña real de Google sigue siendo privada.

Delistd no usa «Iniciar sesión con Google» (OAuth). Google exige para ello una revisión de la aplicación que una herramienta de código abierto y autoalojada no puede razonablemente superar. Una contraseña de aplicación es la alternativa admitida.

1. Vaya a [myaccount.google.com/security](https://myaccount.google.com/security) e inicie sesión.
2. Busque **Verificación en dos pasos**. Si dice **Desactivada**, actívela y siga las indicaciones (sirve un número de teléfono o una aplicación de autenticación). Sin ella no hay contraseñas de aplicación.
3. Abra [myaccount.google.com/apppasswords](https://myaccount.google.com/apppasswords). Si la página dice que la opción «no está disponible para su cuenta», consulte [Solución de problemas](#solución-de-problemas).
4. Escriba un nombre como `Delistd` y presione **Crear**.
5. Google muestra una contraseña de 16 caracteres en un recuadro amarillo, como `abcd efgh ijkl mnop`. Cópiela ahora. Google no volverá a mostrarla. Los espacios no importan al pegarla en Delistd.

Mantenga esa ventana abierta o pegue la contraseña en algún sitio temporal hasta el Paso 5.

¿Usa otro proveedor? La [tabla de proveedores](email-providers.md) indica lo que necesita cada uno (iCloud y Fastmail también usan contraseñas de aplicación; Proton Mail necesita su aplicación Bridge).

## Paso 3: Descargue Delistd

Elija la línea que corresponda a su computadora.

**macOS o Linux con Homebrew** (abra la aplicación Terminal y pegue estas dos líneas):

```bash
brew tap drumandbytes/tap
brew install --cask drumandbytes/tap/delistd
```

**Windows, o macOS/Linux sin Homebrew:**

1. Abra la [página de Releases](https://github.com/drumandbytes/delistd/releases/latest).
2. En **Assets**, descargue el archivo para su sistema:
   - Windows: el archivo que termina en `_windows_amd64.exe` (por ejemplo `delistd_<version>_windows_amd64.exe`)
   - Mac con chip Apple (M1 o posterior): `_darwin_arm64.tar.gz`
   - Mac con chip Intel: `_darwin_amd64.tar.gz`
   - Linux: `_linux_amd64.tar.gz` (o `_arm64` en ARM)
3. Póngalo en un lugar fácil de encontrar, como su carpeta Descargas. En Mac o Linux, haga doble clic en el `.tar.gz` para descomprimirlo.

¿No sabe qué Mac tiene? Menú Apple > **Acerca de este Mac**: «Chip: Apple M…» significa chip Apple, «Procesador: Intel» significa Intel.

Es posible que Windows muestre una pantalla azul de «Windows protegió su PC» la primera vez porque el archivo no está firmado. Presione **Más información** y después **Ejecutar de todas formas**. En un Mac, si dice que no se puede abrir la aplicación, consulte [Solución de problemas](#solución-de-problemas).

## Paso 4: Inicie Delistd

**Windows:** haga doble clic en el `.exe` que descargó. Se abre una ventana negra y su navegador abre Delistd. Deje abierta la ventana negra: cerrarla detiene Delistd.

**macOS (archivo descargado):** haga doble clic en el archivo `delistd` descomprimido. Se abre Terminal y su navegador abre Delistd. Si macOS lo rechaza, consulte [Solución de problemas](#solución-de-problemas).

**macOS o Linux con Homebrew:** abra la aplicación **Terminal** (presione Cmd+Espacio, escriba `Terminal`, presione Intro), escriba `delistd` y presione Intro.

**Linux (archivo descargado):** abra un terminal en la carpeta del archivo y ejecute `./delistd`.

Si su navegador no se abre solo, abra **<http://localhost:8080>**. Esta dirección solo funciona en su propia computadora. Para usar otro puerto, ejecute `delistd serve -p 3000`.

## Paso 5: Ejecute el asistente de configuración

La página le guía por tres pantallas.

**1. Bienvenido.** Presione **Empezar**. Si prefiere otro idioma, el selector del pie de página cambia toda la interfaz (35 idiomas, véase [languages.md](languages.md)); la elección se recuerda en su navegador.


<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-es-419-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-es-419-light.webp" alt="Pantalla «Su información»" width="420">
</picture>

**2. Su información.** Ingrese su nombre, dirección de correo y, a ser posible, su dirección y país. Los corredores usan estos datos para localizar sus registros, así que cuanto más exactos sean, más registros se encontrarán. Esto permanece en su computadora. Los campos opcionales (teléfono, fecha de nacimiento, nombres anteriores) ayudan, pero no son obligatorios. Cada empresa a la que escribe recibe los campos que usted completa, así que los opcionales son una decisión con contrapartida.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-es-419-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-es-419-light.webp" alt="Pantalla «Conecte su correo» con Gmail seleccionado" width="420">
</picture>

**3. Conecte su correo.**

- **Proveedor de correo:** elija **Gmail** (o el suyo). La configuración del servidor se rellena sola. Ignore el desplegable **Ajustes del servidor**.
- **Dirección de correo electrónico:** su dirección de Gmail.
- **Contraseña de aplicación:** pegue el código de 16 caracteres del Paso 2.
- Presione **Continuar**.

Para enviar a mano en su lugar, presione **Omitir: enviaré los correos por mi cuenta** bajo el botón **Continuar** y deje los campos vacíos.

Delistd le ofrece entonces enviarse un **correo de prueba**. Presiónelo, revise su bandeja de entrada (y la carpeta de spam) y continúe. Si la prueba falla, consulte [Solución de problemas](#solución-de-problemas).

## Paso 6: Envíe sus primeras solicitudes

1. Abra **Corredores** en el menú superior. Lea **Antes de su primer envío**: muestra cuántas empresas recibirían un correo y cuáles de sus datos lleva cada carta. Delistd no sabe cuáles de ellas tienen sus datos: muchas responderán que no tienen nada, y un correo enviado no se puede recuperar.
2. Elija quién recibe sus solicitudes, marque si quiere «Enviar solo los datos necesarios para encontrar mis registros» y presione **Guardar y permitir el envío**. Para revisar antes, abra **Filtros de envío avanzados** y presione **Vista previa de Enviar a todos**.
3. Presione **Enviar a todos**. Primero se le pide que confirme cuántas empresas recibirán un correo ahora. Delistd envía hasta 450 correos al día (justo por debajo del límite de Gmail) y continúa en la siguiente ejecución hasta que se haya contactado con todos los corredores.
4. Déjelo así unos días. El **Panel** muestra quién ha respondido y qué requiere su atención.

**Enviar a todos** envía correo a los corredores que aceptan solicitudes por correo electrónico (más de 1.000 de los más de 1.400 de la lista). El resto solo acepta un formulario de exclusión en su propio sitio; la página **Corredores** los marca y enlaza el formulario, y usted lo completa a mano.

Algunos corredores responden con un enlace en el que presionar o un formulario que rellenar. Delistd los enumera en la página **Flujo**, para que vea qué requiere su atención. [Respuestas de los corredores](broker-replies.md) explica qué significa cada tipo de respuesta.

Su país decide la carta. Los perfiles de la UE y el EEE envían la carta del RGPD, y en el idioma del corredor cuando existe traducción. Los 20 países con una carta de ley local, desde el Reino Unido, Brasil y México hasta Turquía, Arabia Saudita y Singapur, reciben una carta redactada para su propia ley (la carta del UK GDPR está en inglés), y los residentes de Colorado pueden elegir la carta de la Colorado Privacy Act en **Ajustes**. [templates.md](templates.md) tiene la lista.

Los corredores vuelven a incluir a las personas con el tiempo, así que repita cada pocas semanas. Para que Delistd lo haga automáticamente, abra **Ajustes → Automatización** e instale la programación.

## Envío manual

Con la opción **Omitir** elegida, Delistd nunca envía nada. En la página **Corredores**, cada corredor tiene un enlace **Correo electrónico** que muestra el mensaje listo para enviar con un botón **Abrir en la aplicación de correo**. Envíelo desde su aplicación de correo habitual y después presione **Marcar como enviado** para que Delistd lo registre. Es más lento con más de 1.400 corredores, por lo que mucha gente lo usa para unos pocos importantes y deja que Delistd envíe el resto.

## Solución de problemas

**La página de «contraseñas de aplicación» dice que no está disponible.** Google la oculta cuando la verificación en dos pasos está desactivada, en las cuentas con Protección avanzada y en muchas cuentas de trabajo o de centros educativos (Google Workspace) donde el administrador la desactivó. Solución: active la verificación en dos pasos, o use una dirección personal de Gmail, o use la opción **Omitir** y envíe a mano.

**El correo de prueba falla con «authentication failed» o «username and password not accepted».** La contraseña de aplicación se escribió mal o se revocó. Cree una nueva en el Paso 2 y péguela de nuevo en **Ajustes**. Use la contraseña de aplicación, no su contraseña de Google.

**El envío se detiene con «says the sending limit was reached».** Su proveedor de correo le ha limitado por ahora (un límite diario, o demasiados intentos de inicio de sesión seguidos). La configuración es correcta: no vuelva a crear la contraseña de aplicación. Los límites suelen restablecerse en 24 horas, y Delistd continúa donde lo dejó la próxima vez que se ejecuta. Si sigue ocurriendo, reduzca `daily_send_limit` por debajo del límite de su proveedor.

**El correo de prueba nunca llega.** Revise el spam. Después revise la carpeta **Enviados** de Gmail: si está ahí, el envío funcionó.

**macOS: «no se puede abrir porque Apple no puede comprobar si contiene software malicioso».** El archivo no está firmado. Haga clic derecho sobre él, elija **Abrir** y después **Abrir** de nuevo, o ejecute esto una vez en Terminal desde la carpeta que contiene el archivo:

```bash
xattr -dr com.apple.quarantine ./delistd
```

**`localhost:8080` no carga.** Compruebe que la ventana negra o la de Terminal del Paso 4 sigue abierta. Si otro programa usa el puerto 8080, ejecute `delistd serve -p 3000` y visite `http://localhost:3000`.

**Cerré la ventana y Delistd se detuvo.** Vuelva a iniciarlo como en el Paso 4. Su configuración y su historial están guardados y vuelven.

**Prefiero no dejar una ventana abierta.** Use **Ajustes → Automatización** para que su computadora ejecute Delistd en segundo plano según una programación.

¿Sigue atascado? [Abra una incidencia](https://github.com/drumandbytes/delistd/issues/new) e indique qué paso falló y qué mostraba la pantalla. Nunca pegue su contraseña de aplicación en una incidencia.

## Qué sigue

- La pestaña **Cuentas** enumera dónde eliminar su cuenta en redes sociales, tiendas, citas y otros servicios que no aceptan correos de supresión: [account-checklist.md](account-checklist.md)
- [security.md](security.md): dónde se guardan sus datos y contraseñas, y qué hará y qué no hará Delistd con ellos
- [broker-replies.md](broker-replies.md): qué hacer con cada tipo de respuesta
- [multi-profile.md](multi-profile.md): enviar también para una pareja o un familiar
- [commands.md](commands.md): la referencia completa de comandos y ajustes para cuando quiera más control
