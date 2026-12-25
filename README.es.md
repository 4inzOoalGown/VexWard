<div align="center">

<sub>[English](README.md) · [Deutsch](README.de.md) · **Español** · [Français](README.fr.md)</sub>

# VexWard

VexWard es un detector de infostealers gratuito y de código abierto para Windows, macOS y Linux. Coloca contraseñas, monederos de criptomonedas, tokens de Discord e inicios de sesión de navegador falsos justo donde buscan los ladrones de datos, y congela cualquier programa que abra uno. Úsalo junto a Windows Defender.

</div>

> **De dónde viene:** VexWard se basa en [A Better Antivirus](https://github.com/vulnix0x4/a-better-antivirus) de vulnix0x4 (licencia MIT). 4inzOoalGown lo tomó y lo amplió para su propio uso: ventanas emergentes, alertas en el móvil e informes en alemán y otros idiomas, un análisis completo mensual, un análisis de Defender justo después de una captura, una autoprueba semanal y más (consulta [CHANGELOG.md](CHANGELOG.md)). Cualquiera puede usarlo, con la misma licencia MIT.

<div align="center">

[![Versión](https://img.shields.io/github/v/release/4inzOoalGown/VexWard?style=flat-square&color=30d158&label=versi%C3%B3n)](https://github.com/4inzOoalGown/VexWard/releases/latest)
[![Pruebas](https://img.shields.io/github/actions/workflow/status/4inzOoalGown/VexWard/ci.yml?branch=main&style=flat-square&label=pruebas)](https://github.com/4inzOoalGown/VexWard/actions/workflows/ci.yml)
[![Descargas](https://img.shields.io/github/downloads/4inzOoalGown/VexWard/total?style=flat-square&color=blue&label=descargas)](https://github.com/4inzOoalGown/VexWard/releases)
[![Windows | macOS | Linux](https://img.shields.io/badge/Windows%20%7C%20macOS%20%7C%20Linux-0078D6?style=flat-square)](#instalación)
[![Licencia: MIT](https://img.shields.io/badge/licencia-MIT-lightgrey?style=flat-square)](LICENSE)

<a href="docs/demo.mp4"><img src="docs/demo.gif" alt="Un ladrón de tokens de Discord real con Windows Defender desactivado: VexWard lo congela en cuanto abre un cebo" width="800"></a>

<sub>Un ladrón de tokens de Discord real, con Windows Defender desactivado. Fue a por un token de Discord falso y quedó congelado 158 ms después.<br><a href="docs/demo.mp4">Ver el vídeo completo con sonido (46 s, en inglés)</a></sub>

</div>

A pesar del nombre del original, **mantén Windows Defender activado.** Un antivirus intenta impedir que el malware se ejecute; VexWard es el cable trampa para cuando algo se le escapa, y esa es justo la parte en la que los antivirus fallan. ([Cómo se compara VexWard](docs/comparison.md), en inglés)

<p align="center"><img src="docs/app-frozen.webp" alt="La aplicación VexWard tras una captura: un gran titular “Frozen.” y el programa que abrió un inicio de sesión de Discord falso representado como un virus rojo dentro de un bloque de hielo, con Finalizarlo, Descongelar una vez y Es mío" width="800"></p>

VexWard incluye una aplicación de escritorio para Windows, macOS y Linux. Muestra tus cebos en un mapa 3D, cada captura en el momento en que ocurre, y te permite finalizar el programa, dejarlo seguir una vez o confiar en él. Todo lo que hace el comando `vexward` está también en la aplicación. El proyecto original te deja [probar la aplicación en el navegador](https://abetterantivirus.com/#demo) con datos inventados. En Windows, un pequeño icono de VexWard junto al reloj muestra de un vistazo si estás protegido y abre la aplicación; se puede ocultar, y la aplicación puede abrirse cada vez que inicias sesión ([detalles](docs/tray.md)).

<p align="center"><img src="docs/app-home.webp" alt="La pantalla de inicio de la aplicación: Protegido, 14 cebos armados, mostrados como gemas brillantes sobre una red verde" width="395">&nbsp;<img src="docs/app-report.webp" alt="El informe completo de la aplicación sobre una captura: una línea de tiempo de los dos segundos decisivos, qué hacer ahora y adónde enviaba el programa" width="395"></p>

## Instalación

¿Usas Mac o Linux? Consulta [Linux y macOS](#linux-y-macos-recién-llegados).

### Instalador (Windows 10/11, 64 bits)

Descarga **[VexWard-Setup.exe](https://github.com/4inzOoalGown/VexWard/releases/latest/download/VexWard-Setup.exe)** y haz doble clic en él. Incluye las versiones x64 y Arm64 de `vexward.exe`, no hace preguntas y protege el PC al momento con los cebos recomendados, la protección Equilibrado y las actualizaciones automáticas. Después se abre la aplicación VexWard: su breve recorrido de bienvenida te ofrece las alertas en el móvil, las trampas para [clippers](#cebo-del-portapapeles-windows) y [mineros](#trampa-para-mineros-windows) y [NetShield](#netshield-windows-linux-macos) (desactivados hasta que los actives; los recomendados ya están preparados, así que es un clic cada uno) y termina con la **prueba segura**. Si te la saltas, Inicio muestra “Termina la configuración” hasta que la hagas. Volver a ejecutar el instalador sobre una instalación existente actualiza o repara VexWard sin cambiar tus ajustes.

> Las versiones no están firmadas con un certificado de código, así que Windows SmartScreen avisa de que el editor es desconocido. Comprueba antes el SHA-256 del archivo con `SHA256SUMS.txt` en [Releases](https://github.com/4inzOoalGown/VexWard/releases/latest):
> ```powershell
> (Get-FileHash .\VexWard-Setup.exe -Algorithm SHA256).Hash
> ```
> Si coincide, haz clic en **Más información → Ejecutar de todas formas**.

### PowerShell

¿Prefieres la terminal (o quieres elegir tú cada cebo y cada respuesta)? En PowerShell:

```powershell
irm https://raw.githubusercontent.com/4inzOoalGown/VexWard/main/install.ps1 | iex
```

Descarga la última versión para tu PC, comprueba que su lista de sumas de verificación lleva una firma válida de la clave de publicación de VexWard, verifica la descarga con ella e instala igual que VexWard-Setup.exe ([lee antes el script](install.ps1) si quieres): sin preguntas, más o menos un minuto, y luego se abre la aplicación VexWard con su recorrido de bienvenida y la **prueba segura** (un ladrón de datos falso e inofensivo lee un cebo y tú ves cómo VexWard lo congela). Después, `vexward` funciona en la misma ventana de PowerShell. Para elegir cada cebo y cada respuesta en la terminal, define antes `$env:VEXWARD_ARGS = 'install'` (o ejecuta más tarde `vexward configure`).

<p align="center"><img src="docs/setup.png" alt="El final de la configuración: cada paso marcado y luego una tarjeta de resumen que dice que estás protegido" width="720"></p>

<details>
<summary><b>Otras formas de instalar (parámetros silenciosos, máquinas virtuales de prueba, a mano)</b></summary>

**Instalador silencioso** (lo mismo que hacer doble clic: cebos recomendados, respuesta Equilibrado, actualizaciones automáticas activadas y los extras desactivados salvo que los pidas; un parámetro que indiques tampoco se vuelve a preguntar en el recorrido de bienvenida de la aplicación):

```powershell
.\VexWard-Setup.exe /VERYSILENT /SUPPRESSMSGBOXES /NORESTART
```

Parámetros opcionales (solo en la primera instalación; una instalación existente conserva sus ajustes):

| Parámetro | Significado |
|---|---|
| `/NTFYTOPIC=my-topic` | Enviar las alertas en el móvil a este tema de [ntfy](https://ntfy.sh) (letras, dígitos, `-`, `_`) |
| `/AUTOUPDATE=0` | No actualizar automáticamente (`1`, el valor por defecto, sí lo hace) |
| `/CLIPPERS=1` | Detectar clippers con el cebo del portapapeles (`0` o sin indicar: desactivado) |
| `/MINERS=1` | Detectar mineros de criptomonedas ocultos con la trampa para mineros (`0` o sin indicar: desactivado) |
| `/UNDO=1` | Deshacer ransomware: guardar instantáneas del disco para restaurar archivos tras una captura (`0` o sin indicar: desactivado) |
| `/NETSHIELD=malware,ads` | Bloquear sitios con NetShield: listas separadas por comas (`malware`, `ads`, `telemetry`, `adult`, `gambling`, `social`, `piracy`, `bypass`), o `default`, `all`, `off` (sin indicar: desactivado) |
| `/PRESET=alert\|balanced\|strict` | Nivel de protección (por defecto `balanced`) |
| `/LEARNING=3` | Días en modo aprendizaje; solo cambia algo con `strict` (por defecto `0`) |
| `/CANARYEMAIL=me@example.com` | Crear canary tokens que envíen un correo a esta dirección |
| `/BAITS=id,id` | Colocar cebos concretos en lugar del conjunto recomendado (`vexward bait catalog` los lista) |
| `/LOG=setup.log` | Escribir el registro de Inno Setup, con la salida de VexWard incluida (mantenlo en privado: recoge tu línea de comandos y tu carpeta de usuario) |

**Máquina virtual de prueba, sin preguntas** (modo estricto, sin periodo de aprendizaje):

```powershell
$env:VEXWARD_ARGS = 'install --yes --preset strict --learning 0'; irm https://raw.githubusercontent.com/4inzOoalGown/VexWard/main/install.ps1 | iex
```

**A mano:** descarga `vexward_<version>_windows_amd64.exe` (o `arm64`) de [Releases](https://github.com/4inzOoalGown/VexWard/releases/latest), comprueba su SHA-256 con `SHA256SUMS.txt` y ejecútalo con `install`.

> Pega comandos `irm … | iex` solo de fuentes en las que confíes: así es también como se instalan muchos infostealers (“pega esto para arreglar tu PC”). Este script es abierto y se niega a ejecutar una descarga que no esté en una lista de sumas firmada con la clave de publicación de VexWard.

</details>

## Por qué funciona

Los infostealers (Lumma, RedLine, Vidar, StealC…) son el malware más común en los PC personales. Rebuscan en tus navegadores, monederos, sesiones de Discord y Telegram y documentos, lo comprimen todo y lo suben, normalmente en cuestión de segundos. La mayoría **recopila primero y sube al final**, y recopilar significa abrir archivos en lugares conocidos. VexWard pone cables trampa justo en esos lugares.

- **Archivos falsos** donde buscan los recolectores de archivos: una lista de contraseñas en el Escritorio, en Documentos y en tu carpeta personal, una frase de recuperación de un monedero, códigos de respaldo de 2FA y una base de datos de KeePass. Cada instalación les da nombres distintos (según lo que buscan los recolectores), así que no se pueden saltar por el nombre.
- **Datos falsos de aplicaciones que no usas:** perfiles de los navegadores Opera, Vivaldi, Yandex y Brave (bases de datos SQLite reales con inicios de sesión y cookies guardados), monederos MetaMask, Exodus, Electrum y Atomic, sesiones de Telegram, tokens de Discord, servidores de FileZilla y claves de AWS. Nada legítimo lee esto si la aplicación no está instalada, así que la señal es limpia. VexWard comprueba lo que tienes realmente instalado y nunca falsifica datos de esas aplicaciones. Si más adelante instalas una, VexWard lo nota, retira ese señuelo y te lo dice; tiene que ser la aplicación auténtica, firmada por su editor y en su carpeta de instalación: un archivo que solo se parece a la aplicación real se notifica en su lugar.
- **Un perfil falso dentro de los navegadores que sí usas:** una carpeta `Profile 23` (o similar) junto a tus perfiles reales en Chrome, Edge y Brave, con inicios de sesión y cookies guardados. Los ladrones de datos se llevan todas las carpetas de perfil; el navegador solo abre las que conoce, así que nunca toca esta. Comprobar si el navegador está instalado no ayuda a un ladrón a esquivarlo. Tampoco ejecutar su código dentro del navegador auténtico para saltarse el cifrado de cookies del propio navegador: en Windows, un navegador que abre el perfil falso y se inició suspendido, oculto, sin ventana en tu pantalla o desde un programa en el que VexWard no confiaría es una copia desechable de un ladrón, y se congela entero junto con lo que lo inició. Si es la ventana del navegador que estás usando de verdad, VexWard no la congela (perderías tu trabajo): le corta internet a todas las ventanas de ese navegador y te lo dice, y un clic se lo devuelve. El programa que metió su código (mantiene una vía de acceso a la memoria del navegador) se congela y se desconecta, si VexWard lo detendría también por leer un cebo él mismo.
- **Canary tokens** (opcional): las claves de AWS falsas y un enlace en `passwords.txt` son tokens reales de [canarytokens.org](https://canarytokens.org). Si un infostealer se lleva tus datos y alguien los *usa* más tarde, recibes un correo, aunque tu PC nunca llegara a estar en línea para avisarte.

VexWard atrapa a los infostealers por **lo que hacen**, no por reconocer el archivo, así que funciona con los recién salidos para los que ningún antivirus tiene aún firma.

Guías más largas en la web del proyecto original (en inglés): [What is an infostealer?](https://abetterantivirus.com/what-is-an-infostealer/) · [How to check your PC for an infostealer](https://abetterantivirus.com/check-for-infostealers/) · [Canary files against infostealers](https://abetterantivirus.com/canary-files/) · [VexWard vs antivirus](https://abetterantivirus.com/vexward-vs-antivirus/)

Así se ve `vexward test` en la terminal (la terminal habla inglés):

```
> vexward test

 A harmless copy of VexWard in your Temp folder is about to read passwords.txt on the Desktop,
 exactly the way a stealer would. Nothing leaves your PC and your network isn't touched.

 ✓ Caught      critical: unsigned program running from a user-writable folder: typical of stealers
 ✓ Frozen      72 ms after it opened the bait, before it could read a byte
 ✓ Alerted     popup on your desktop, and your phone (ntfy)
 ✓ Cleaned up  the fake stealer was killed and deleted
```

## Cómo funciona

```
 un ladrón de datos abre un cebo
        │
        ├──► congelación instantánea: el oplock se rompe al momento (~0,1 s hasta congelar) ───┐
        │                                                                                      ▼
        └──► respaldo: regla de auditoría NTFS ──► evento de seguridad 4663 ─────────────────► servicio VexWard (SYSTEM)
             (Windows los entrega en unos ms a ~1 s)                                           │
               1. veredicto inmediato por ruta/nombre ─────────────────────────────────────────┤ ¿sin firmar + Temp/AppData/Descargas? ¿host de scripts?
               2. congelar el árbol de procesos ───────────────────────────────────────────────┤ (ya congelado en la vía instantánea)
               3. verificar la firma de código ────────────────────────────────────────────────┤ ¿app legítima firmada? → descongelar, solo anotar
               4. reunir pruebas mientras está congelado ──────────────────────────────────────┤ línea de comandos, padres, hash, conexiones
               5. bloquear / finalizar / aislar ───────────────────────────────────────────────┤ según la configuración
               6. avisar ──────────────────────────────────────────────────────────────────────┤ ventana en el escritorio + notificación + móvil
               7. autopsia, aún congelado ─────────────────────────────────────────────────────┘ ¿se llevó ya tus datos reales?
```

- **Congelación instantánea** (activada por defecto, `vexward instant on|off`): VexWard mantiene un *bloqueo oportunista* (oplock) exclusivo en cada cebo para que Windows le avise en el momento en que se abre uno. Si quien lo abre es sospechoso, VexWard lo congela al instante, normalmente unos 0,1 s después de la apertura (72–151 ms en la CI), en lugar de esperar al registro de eventos. Por seguridad, solo actúa sobre programas normales sin derechos de administrador que se ejecutan como tú (nunca procesos del sistema ni el propio VexWard), y si no puede identificar con certeza a quien lo abrió, no adivina.
- **El respaldo por el registro de eventos** usa la auditoría de archivos del propio Windows (una regla de auditoría NTFS en cada cebo, leída a través del registro de seguridad). Sin controlador de kernel, sin análisis en segundo plano y casi sin uso de CPU en reposo. El malware que se ejecuta como tú no puede ver ni quitar las reglas de auditoría, ni leer los archivos de VexWard para averiguar dónde están los cebos.

<details>
<summary><b>Por dentro: oplocks, aperturas sin bloqueo, proyecciones solo de ejecución y enlaces duros</b></summary>

- **Encontrar a quien abre gracias al oplock:** cuando un programa abre un cebo vigilado, Windows lo pausa dentro de su llamada de apertura y avisa a VexWard, sin decirle el PID. VexWard toma nota de los hilos que entraron en una espera del kernel justo en ese momento y que siguen bloqueados unos milisegundos después, y entonces libera el oplock. Quien abrió el archivo se despierta en ese preciso instante; un hilo inocente que espera otra cosa (como una tubería) sigue bloqueado. Identificado con precisión, nunca adivinado. Si se despierta más de un programa a la vez (por ejemplo, OneDrive reaccionando al archivo que el programa escribe a continuación), VexWard comprueba cuál se ejecutó primero tras soltarlo: el que abrió, porque soltarlo es lo que lo despierta. Si eso no está claro, se lo deja al registro de eventos. (Si entre los hilos pausados hay un programa que ya se sabe que está rebuscando, VexWard decide mientras su apertura sigue retenida.) Un programa firmado que solo merece un aviso también se congela al instante, pero solo se notifica cuando el registro de Windows lo nombra; si el registro funciona y no lo hace en unos segundos, el programa solo se despertó en mal momento y se vuelve a soltar.
- **Aperturas sin bloqueo (“fantasma”):** un programa puede pedir a Windows que *no* lo pause (`FILE_COMPLETE_IF_OPLOCKED`), así que ningún hilo se queda bloqueado. Aun así, esa apertura deja un identificador, que VexWard consulta (`NtQueryInformationFile`) para saber quién tiene ahora el cebo antes de que pueda leer a través de él. Negarse a ser pausado se marca en sí mismo como evasión (**crítico**).
- **Proyecciones solo de ejecución:** un programa puede abrir un cebo solo con acceso de ejecución (`FILE_EXECUTE`) y proyectarlo en memoria para leer sus bytes sin pedir nunca acceso de lectura. Tanto la vigilancia por oplock de VexWard como su regla de auditoría NTFS tratan el acceso de ejecución a un cebo como una lectura, así que se atrapa por ambas vías (y, combinado con una apertura sin bloqueo, también se marca como evasión).
- **Enlaces duros:** cualquier cosa que se ejecute como tú puede crear un enlace duro a un cebo y abrirlo con una ruta que VexWard nunca ha visto. El oplock y la regla de auditoría pertenecen al archivo subyacente, así que VexWard asocia las aperturas auditadas por el ID de archivo NTFS; y si el enlace se borró antes de que llegara el evento, lo relaciona con la apertura por oplock que acaba de ver. Leer un cebo a través de un enlace duro se marca como evasión (**crítico**).

</details>

- **La gravedad** es automática. El malware sin derechos de administrador no puede escribir en `Program Files` ni en `Windows`, y los infostealers son casi siempre ejecutables sin firmar en carpetas de usuario escribibles o abusan de hosts de scripts como PowerShell o mshta:

  | Quién lee | Gravedad |
  |---|---|
  | Cualquier cosa que repase **los datos de varias aplicaciones** en 2 minutos (un barrido), sola o repartida entre varios programas | **crítico** |
  | Cualquier cosa que use un **truco para leer sin ser vista**: abrir un cebo de forma que Windows no lo pause, un enlace duro, una copia de VexWard como disfraz | **crítico** |
  | Un programa de Windows que ejecuta **código inyectado** (código que no procede de ningún archivo del disco) | **crítico** |
  | Programa sin firmar en Temp, AppData, Descargas, Escritorio… o dentro de la carpeta de Windows | **crítico** |
  | Programa firmado en una carpeta de usuario que ejecuta una **DLL sin firmar de su propia carpeta** (sideloading) | **crítico** |
  | PowerShell, cmd, mshta, rundll32, wscript, herramientas de Windows que copian o suben un archivo por ti (certutil, extrac32, certreq, scp…) y herramientas en las que se esconden los ladrones de datos (RegAsm, AppLaunch, vbc, MSBuild, more.com…) | **crítico** |
  | Java, Python, Node… ejecutando un script o un `.jar` desde tu Escritorio, Descargas o Temp (un “juego” al que hiciste doble clic) | **crítico** |
  | Java, Python, Node… iniciados por un **programa sin firmar en tus carpetas** (un juego falso, una aplicación de películas o una herramienta en AppData que trae su propio Java), directamente o a través de cmd/PowerShell. Ese programa y sus otras copias también se congelan | **crítico** |
  | El navegador auténtico abriendo el **perfil falso que lleva dentro** (Windows): dentro de él se ejecuta código. Iniciado suspendido, oculto, sin ventana o por un programa no fiable: congelado entero, con lo que lo inició. El navegador que estás usando: sigue funcionando, se le corta internet y se congela el programa no fiable que mantiene una vía de acceso a su memoria | **crítico** |
  | Aplicación firmada en una carpeta de usuario, entornos de scripts (Python, Node, Java) que inicias tú (una terminal, un editor, el Explorador, un lanzador firmado, los lanzadores de herramientas de pip y uv), otros programas de Windows en tu sesión, lecturas de recursos compartidos de red | **aviso** |
  | Codex, Claude Code o Gemini CLI **instalados con npm**, iniciados desde una terminal en la que escribiste ([detalles](docs/coding-agents.md#agents-installed-with-npm)) | **aviso**, nunca se congelan |
  | Un **agente de programación** que VexWard reconoce por la firma de su editor (Claude Code, la aplicación de Claude, Codex, Cursor, VS Code, Windsurf, Antigravity, T3 Code, Zed), y los shells y herramientas del sistema que ejecuta ([detalles](docs/coding-agents.md)) | **info**, nunca se congelan en ningún nivel |
  | Software firmado e instalado (Program Files), servicios de Windows, el panel de vista previa | **info**: se anota en silencio, sin ventana emergente |
  | Defender, Windows Search, tus reglas de confianza | ignorados |

- **El comportamiento gana a la identidad.** Los infostealers a menudo se esconden dentro de un programa legítimo (inyección / vaciado de procesos), así que *quién* abrió un cebo puede mentir. *Qué* abrió, no: una aplicación real solo toca sus propios datos, mientras que un ladrón de datos se lleva en segundos todo lo que conoce. Un proceso que lee cebos de varias aplicaciones distintas (tus archivos de contraseñas cuentan como una; navegadores, Discord, monederos… cuentan cada uno por separado) se detiene como ladrón de datos diga lo que diga ser: firmado, de tu confianza o parte de Windows. Solo están exentos Defender, Windows Search, los programas a los que permites expresamente leerlo todo (como una herramienta de copias de seguridad) y los [agentes de programación](docs/coding-agents.md) que VexWard conoce. Cuando un programa de Windows lee un cebo, VexWard también busca dentro de él un programa completo que se ejecute desde la memoria sin estar respaldado por ningún archivo: la huella del código inyectado.

- **Destruir un cebo cuenta como leerlo.** Un programa que abre un cebo solo para escribir en él, o que lo borra, no necesita lo que contiene: eso es lo que hacen el ransomware y los wipers con un archivo. Así que un programa que se detendría por leer un cebo (un programa sin firmar en una carpeta de usuario escribible, un host de scripts) se detiene igual cuando va a sobrescribirlo o borrarlo, dentro de la apertura, donde el sistema puede retenerlo. Y un programa que se pone a sobrescribir tus *documentos* en dos carpetas distintas en dos minutos se detiene como ransomware sea lo que sea y lo firme quien lo firme, excepto la propia sincronización del sistema (OneDrive e iCloud devuelven tu Escritorio y tus Documentos archivo por archivo). Un programa de aspecto legítimo que borra un cebo (tú en el Explorador, un limpiador) solo se notifica, y el cebo se vuelve a colocar; lo mismo pasa con un host de scripts que borra uno (tú en una consola, o un script tuyo), pero un script que borra tus documentos en dos carpetas se detiene como wiper.
- **Respuestas** según la gravedad:

  | Nivel | Crítico | Aviso |
  |---|---|---|
  | Solo avisar | notificar | notificar |
  | **Equilibrado** (por defecto) | congelar + cortar internet a ese programa | notificar |
  | Estricto | congelar + cortar + desconectar el PC | congelar |

  El aislamiento usa la Windows Filtering Platform (el mismo motor que el “aislar dispositivo” de las empresas). Sobrevive a los reinicios, para que el malware no pueda esperar a que pase, y aun así deja salir las alertas en el móvil de VexWard. `vexward release` lo deshace todo.

- **Congelado es congelado.** Un ladrón de datos rara vez es un solo proceso, y cualquier cosa que se ejecute como tú puede reanudar un proceso suspendido. VexWard congela el conjunto —quien lee y lo que inició, el cargador sin firmar o el host de scripts que *lo* inició y otras copias en ejecución del mismo archivo— y los mantiene en un objeto de trabajo congelado al que solo llega el servicio de VexWard, para que ningún cómplice pueda descongelarlos (`vexward resume` y `vexward release` se lo piden al servicio). Los procesos propios de Windows nunca se congelan, comprobado con el archivo real del disco: un ladrón de datos que se hace llamar `svchost.exe`, sí.

## Uso diario

```
vexward              panel en directo
vexward test         simular un ladrón de datos sin riesgo y ver cómo lo atrapa
vexward alerts       qué ha tocado tus cebos (vexward alerts show <id> para verlo todo)
vexward doctor       comprobar que todo está armado (--fix para reparar)
vexward learn        confiar en varias aplicaciones tuyas a la vez
```

Cuando algo salta:

```
vexward trust <id>       es tuyo: deshacerlo todo y dejar de avisar sobre ello
vexward kill <id>        es malware: finalizar lo que la alerta congeló (sigue aislado; las pruebas se conservan)
vexward resume <id>      no estás seguro: dejar que siga, sin confiar en él
vexward release          deshacer todas las respuestas: red de vuelta, todo descongelado/desbloqueado
vexward report <id>      ¿se llevó tus datos reales? el informe completo, como página en tu navegador
vexward reports          todos los informes, del más reciente al más antiguo (Windows: menú Inicio > VexWard reports)
vexward autopsy <id>     el mismo informe en la terminal
vexward export-ioc <id>  escribir un archivo con lo que es seguro compartir (no se sube nada)
```

Configuración:

```
vexward configure    cambiar cebos, respuesta, modo aprendizaje, alertas en el móvil, actualizaciones, canary tokens
vexward update       buscar una versión nueva e instalarla (--check para solo mirar)
vexward bait list | show <id> | add <ruta o id del catálogo> | remove <id> | rename | catalog
vexward ignore list | add <patrón> [--signer X] | remove <n>
vexward instant [on|off]
vexward recorder [on|off]
vexward tray [on|off]              Windows: icono de VexWard junto al reloj (activado)
vexward open-at-startup [on|off]   Windows: abrir la aplicación al iniciar sesión (desactivado)
vexward phone test
vexward uninstall [--purge]
```

La mayoría de los comandos piden derechos de administrador (una solicitud de Windows): qué tocó qué cebo, y dónde están los cebos, es exactamente lo que un infostealer querría leer, así que los archivos de VexWard están cerrados para todo lo que no se ejecute como administrador. Un `vexward` a secas funciona sin ellos: muestra si estás protegido y si hay algo pendiente para ti.

**No abras tus archivos cebo**: eso es una lectura. Usa en su lugar `vexward bait show <id>`, que muestra el contenido sin tocar el archivo. Si abres uno, Windows lo añade a *Archivos recientes*, y aplicaciones como Copilot lo leen después (así lo descubrimos). VexWard elimina esos accesos directos automáticamente.

## Cuando es una de tus aplicaciones

Cada alerta pregunta si ese programa debería estar leyendo ese cebo. Un clic en *Es mío* deshace todo lo que hizo VexWard (lo descongela, le devuelve internet) y deja de avisar sobre él. Una lectura de un programa que ya parece legítimo (software firmado e instalado, como Edge abriendo la lista de contraseñas de tu Escritorio después de iniciarse) no pregunta nada: se anota en silencio en `vexward alerts`, sin ventana emergente, y desde ahí puedes confiar en él con `vexward trust <id>` si te gusta tener el historial limpio. Si ese mismo programa pasa después a cambiar o borrar un cebo, te enteras. La confianza se mantiene lo más estrecha posible para que el malware no pueda reutilizarla:

- cubre **solo el cebo (o los cebos) que se vio leer al programa**: el código inyectado en una aplicación de confianza que va a por cualquier otra cosa se sigue atrapando;
- un programa firmado queda ligado a su carpeta **y** a su editor de firma de código;
- un programa sin firmar queda ligado a **ese archivo exacto** (su SHA-256), no a su ruta, porque en la misma ruta se puede dejar cualquier cosa más tarde;
- un host de scripts o un entorno de ejecución (`python.exe`, `powershell.exe`, `java.exe`…) queda ligado a **esa línea de comandos exacta**: confiar en tu script nunca significa confiar en todos los scripts;
- en un programa de Windows (o un host de scripts) que repasó los datos de varias aplicaciones nunca se confía de forma permanente, solo se descongela esa vez;
- en nada que haya usado un truco para leer sin ser visto se confía de forma permanente desde una alerta, y un truco anula la confianza que hubieras dado antes. Si una herramienta tuya de copias de seguridad o de seguridad lee de verdad los archivos así, permítela como administrador con `vexward ignore add "<ruta>" --signer <editor> --allow-tricks`.

Cuando algo está **congelado**, la ventana emergente pregunta “¿Finalizarlo?” y te recuerda que los juegos, mods, trampas y cracks nunca necesitan leer esto, en lugar de preguntar “¿es tuyo?” (ese juego crackeado *sí* lo iniciaste tú). Solo se puede confiar con un clic en programas firmados; todo lo demás se descongela esa vez (`vexward trust <id>` en una terminal sí confía en él, ligado al archivo). Un programa que sigue tocando un cebo sin que respondas solo muestra una ventana emergente cada 12 horas, salvo los hosts de scripts y todo lo crítico; el resto va a `vexward alerts`.

**Los agentes de programación** (Claude Code, Codex, Cursor, VS Code, Windsurf, Antigravity, T3 Code, Zed, la aplicación de Claude) leen y buscan en tus archivos todo el día, y los shells y herramientas que inician también. VexWard los reconoce por la firma de código de su editor (en Linux, por el paquete que los instaló), nunca por el nombre, y solo anota sus lecturas en silencio: nunca una ventana emergente, nunca congelados en ningún nivel, ni siquiera cuando repasan los datos de varias aplicaciones. Lo mismo vale para el shell o el `grep` que inició un agente, siempre que no haya nada sin firmar entre ellos (un script de un proyecto, una línea `python -c`, un programa de tus carpetas) y que al propio agente no lo haya iniciado algo en lo que VexWard no confía. Codex, Claude Code y Gemini CLI instalados con `npm install -g` no se pueden comprobar así: iniciados desde tu terminal, reciben un aviso que nunca los congela. [Cómo funciona y qué no cubre](docs/coding-agents.md) (en inglés).

**Modo aprendizaje** (Estricto y configuraciones personalizadas, 3 días por defecto): las amenazas críticas se detienen desde el primer minuto, mientras que los programas solo sospechosos únicamente avisan, para que puedas marcar tus propias aplicaciones antes de que Estricto empiece a congelarlas. Recibes una notificación cuando termina el modo aprendizaje. `vexward learn` lista todo lo que saltó para que puedas confiar en varios a la vez.

## Después de una captura: ¿se llevó tus datos reales?

Un cebo te dice que hay un ladrón de datos. No te dice si ya había pasado por tu navegador, tu monedero o tus claves reales antes de abrir el cebo, y eso es lo primero que necesitas saber. Por eso VexWard lleva un **registro de vuelo**: anota en silencio qué programa abre tus contraseñas, cookies, monederos, sesiones de Telegram y Discord y claves SSH y de la nube reales (los equivalentes reales de los cebos, en los lugares que los cebos ya conocen). Lo guarda en memoria, nunca avisa por ello y solo lo lee después de una captura.

Un momento después de la alerta, mientras el programa sigue congelado, VexWard lo examina y añade a la alerta una de tres respuestas:

- **Leyó estas cosas reales**, con cuándo (respecto al cebo) y qué hacer con cada una, ya: cerrar sesión en todos los sitios de ese navegador, mover los fondos de ese monedero, terminar las demás sesiones de Telegram, sustituir esas claves SSH. Para esta recibes una segunda notificación.
- **No hay indicios de que leyera nada real**, con lo que VexWard vigilaba y desde cuándo. Es lo que VexWard vio, no una prueba: nunca se formula como “no se llevó nada”.
- **VexWard no lo puede saber**, y por qué: el registro estaba desactivado o empezó después que el programa; algo abrió un almacén y VexWard no pudo atribuírselo con certeza a este programa; un almacén no estuvo vigilado todo el tiempo. Si el único motivo es que VexWard no estuvo vigilando el tiempo suficiente, y el programa es el auténtico de un fabricante (su firma y cada biblioteca que ejecuta tienen una firma válida, no es un intérprete de scripts ni una herramienta del propio Windows, nada fue más grave que un aviso y nada apunta a un robo), lo dice y omite la lista de contraseñas que cambiar; aun así dice qué hacer si nunca instalaste nada de ese fabricante.

**¿Ha salido algo de tu PC?** Haber abierto tus datos solo importa si salieron. Por eso, en Windows, VexWard lleva también un **registro de red**: qué programas envían algo por la red, adónde, cuándo y más o menos cuánto (y cuál inició a cuál, para que un ayudante que lanza un ladrón de datos cuente como el ladrón). Como el registro de vuelo, se queda en memoria y nunca avisa. Tras una captura, la autopsia responde también a esto:

- **No se envió nada**: “Abrió tu inicio de sesión de Discord, pero se congeló antes de enviar nada: nada ha salido de este PC. Finalízalo; no necesitas cambiar nada.” Solo cuando el registro funcionó todo el tiempo desde que abrió tus datos por primera vez, no se perdió nada y no vio ningún envío de él ni de nada que él iniciara. Aun así lo finalizas (`vexward kill`) y borras lo que haya dejado en una carpeta de inicio; no hay ninguna contraseña que cambiar.
- **Envió algo** después de abrir tus datos: “Abrió tu inicio de sesión de Discord y luego se conectó a discord.com, así que da por hecho que se envió. Actúa ya”, con adónde, cuándo y más o menos cuánto, y qué hacer. Cuenta cualquier conexión de salida, por pequeña que sea: un inicio de sesión robado ocupa unos cientos de bytes. Los envíos anteriores a que abriera nada no llevan nada de eso y solo se mencionan (“antes de abrir nada tuyo, envió unos 300 bytes a ip-api.com”).
- **VexWard no lo puede saber**, y por qué: el registro no estaba activo, Windows descartó parte de sus informes, el programa se inició antes que el servicio de VexWard, o una parte se ejecutó dentro de tu navegador en uso normal (que envía datos todo el rato). Entonces el consejo es el prudente.

El tráfico que se queda en este PC (loopback, donde vive el pool falso de la trampa para mineros) nunca cuenta. Un dispositivo de tu red local sí: un router o un proxy reenvía cosas. Una vez congelado, un programa ya no puede enviar nada más, y VexWard además lo ha desconectado de la red.

**Cuando el programa atrapado es uno de los hosts propios de Windows** (rundll32, regsvr32, mshta, wscript/cscript, PowerShell), su archivo es de Microsoft y no dice nada: lo que importa es qué le dijeron que ejecutara. VexWard lo averigua a partir de su línea de comandos tal como lo haría Windows (con o sin comillas, `dll,Function` o `#ordinal`, un nombre que Windows busca en sus propias carpetas o en la carpeta desde la que se ejecutó, `shell32.dll,Control_RunDLL x.cpl`, `-sta {CLSID}`, `regsvr32 /i:`, `-File`, código escrito en la propia línea de comandos) y lo muestra como si fuera el programa: “Ran this DLL: C:\…\helper.dll, function Start (not signed)”, con su huella y de dónde se descargó. La alerta sale primero, solo con la línea de comandos; VexWard busca el archivo un momento después y nunca deja que el programa atrapado dirija esa búsqueda: algo en otro ordenador, una ruta a la que se llega por un enlace, un archivo que retiene otro programa o uno de los cebos de VexWard (por el archivo en sí, se llame como se llame) se nombra pero nunca se abre, y cada búsqueda tiene un límite de tiempo. Mientras el programa está congelado, VexWard también lista los demás complementos (DLL) que tenía cargados y que no son de Windows ni de su propio fabricante (primero los sin firmar, hasta 20, nombrados por Windows a partir de lo que está proyectado en el programa, no de la lista del propio programa), y quién firmó cada programa de la cadena que lo inició (“Started by: explorer.exe → avscanner.exe → rundll32.exe”). Cuando una empresa de seguridad firmó el programa, lo que ejecutó o lo que lo inició, el informe lo dice claramente, ya que un antivirus que analiza un archivo puede hacer saltar un cebo así; VexWard no confía en nada por eso: decides tú.

También lista los archivos que el programa tiene abiertos, los archivos que aparecieron, mientras se ejecutaba, donde los ladrones de datos preparan lo que recopilan (y los nombres dentro de un archivo comprimido que creó, marcados cada uno como cebo, como copia exacta byte a byte de tu archivo real o solo con un nombre parecido), y adónde enviaba: sus conexiones abiertas y cualquier bot de Telegram, webhook de Discord o dirección web en su memoria y en su archivo de programa. Solo se buscan estos patrones genéricos, nunca la configuración de una familia concreta de ladrones de datos.

La ventana emergente correspondiente tiene un botón **Ver el informe completo** que abre todo esto como una página legible en tu navegador; más tarde, **VexWard reports** en el menú Inicio (en Mac o Linux, `sudo vexward reports`) lista todos los informes, del más reciente al más antiguo. Los informes se quedan donde solo los administradores pueden leerlos, porque nombran los archivos cebo de VexWard: la página se entrega una vez a tu navegador, solo desde este ordenador, en una dirección con una clave aleatoria de un solo uso, y no se guarda en ningún sitio (imprímela si quieres conservarla).

```
vexward report <id>       todo lo encontrado, en tu navegador (vexward autopsy <id>: en la terminal)
vexward export-ioc <id>   un archivo local para compartir si quieres: la huella del programa, los tokens de bots,
                      webhooks y direcciones que seguro son del atacante, el monedero de un clipper.
                      Nada tuyo, y no se sube nada.
```

**Ciérrale el buzón al ladrón.** Cuando el ladrón de datos enviaba a un webhook de Discord, el informe de la aplicación ofrece **Desactivar este webhook** (`vexward ioc webhook-delete <id> <n>`): Discord permite borrar un webhook a quien tenga su dirección, así que una sola petición (sin nada tuyo, solo cuando haces clic) impide que ese ladrón reciba nada ahí, desde todos los PC en los que esté. Un bot de Telegram solo lo puede desactivar Telegram: **Denunciar este bot** (`vexward ioc bot-report <id> <n>`) redacta el correo para el equipo de abusos de Telegram para que lo envíes tú; VexWard nunca usa la clave del bot. Los pasos de “Haz esto ahora” del informe se pueden marcar (`vexward alerts done <id> <n>`), y **Volver a colocar** (`vexward bait replant <id>`) coloca de nuevo un cebo con contraseñas falsas nuevas después de una captura.

Antes de que nada pueda finalizar el programa, se guarda una **carpeta de pruebas** que solo pueden leer los administradores: los hallazgos, una copia del programa, copias de lo que había preparado y una copia de su memoria. Esas dos últimas contienen lo que recopiló, que puede incluir tus propias contraseñas y cookies; la carpeta lo advierte, y `export-ioc` las deja fuera. `vexward kill` espera a que termine. Todas las carpetas de pruebas juntas se limitan a 2 GB: cuando hay más, las más antiguas pierden sus partes grandes (primero la copia de memoria) y conservan sus hallazgos.

Cómo funciona el registro de red: en **Windows**, con el seguimiento de eventos del propio Windows, sin controlador: una sesión de seguimiento privada (`VexWard Network Record`) con tres proveedores de Windows, filtrada por Windows a los pocos eventos que se usan: una conexión TCP establecida, datos TCP o UDP enviados (no los recibidos, que son la mayor parte del tráfico), un proceso iniciado o terminado, y las respuestas a resoluciones de nombres (para poder decir `discord.com` y no una dirección). Guarda un pequeño resumen por proceso (adónde, unas cuantas ráfagas de envío por destino, como mucho 64 direcciones), olvida un proceso tres horas después de que termine y cuesta muy por debajo de una décima de punto porcentual de un núcleo del procesador (medido navegando, descargando y subiendo 100 MB). Funciona mientras el registro de vuelo está activado (`vexward recorder off` detiene ambos). En Linux y macOS todavía no hay registro de red: la autopsia dice que no puede saber si salió algo.

Cómo vigila el registro de vuelo: en **Windows**, con una regla de auditoría en las carpetas donde están esos archivos, heredada solo por los archivos que están directamente en cada carpeta y solo para la lectura de datos (los navegadores sustituyen algunos de estos archivos constantemente, y una regla en un archivo se va con él). Una carpeta que registra más de 600 aperturas en una hora se deja de vigilar durante un día, para que el registro de seguridad guarde sitio para los cebos. En **Linux**, con marcas de fanotify en esas mismas carpetas, que informan de las aperturas (no se retiene nada). En **macOS**, con el flujo de eslogger que ya usan los cebos.

## Cebo del portapapeles (Windows)

Los clippers son malware que cambia una dirección de monedero de criptomonedas que copias por la del atacante, para que un pago que pegas acabe en sus manos. Mientras nadie usa el PC, VexWard pone una dirección de monedero en el portapapeles, y un programa que la cambia se congela como cualquier ladrón de datos, y tu portapapeles se restaura. Las direcciones son reales: VexWard las creó y tiene sus claves (`vexward clipboard key <dirección>`), así que un clipper que comprueba direcciones no puede distinguirlas y nada de lo que se envíe a una se pierde. `vexward clipboard test` deja que un clipper falso e inofensivo lo intente.

El recorrido de bienvenida de la aplicación lo ofrece (recomendado); el instalador por sí solo lo deja desactivado. Cámbialo cuando quieras en la aplicación (Ajustes › Trampas) o con `vexward clipboard on` o `vexward clipboard off`.

## Trampa para mineros (Windows)

Los mineros de criptomonedas ocultos usan tu PC para ganar dinero para otro: llegan con juegos crackeados, trampas y herramientas “gratis”, se esconden dentro de programas propios de Windows (`conhost.exe`, `explorer.exe`) y mantienen ocupado tu procesador. Para cobrar, un minero tiene que llegar a un pool de minería, y casi todos usan unas pocas docenas de pools públicos (hashvault.pro, supportxmr.com, moneroocean.stream, nanopool.org, c3pool.com, 2miners.com, herominers.com, unMineable…).

Con la trampa para mineros activada, los nombres de esos pools llevan a un pool falso en este PC. Un programa que inicia sesión ahí para minar se ha delatado, sea lo que sea y lo firme quien lo firme: se congela y se desconecta como un ladrón de datos ante un cebo, y la alerta dice para qué monedero mina, qué pool buscaba, cómo se hace llamar el minero y de dónde salió el programa. Puedes denunciar el monedero al pool, que puede bloquearlo. Nada llega al pool real, y VexWard no envía nada a ningún sitio.

- **Cómo:** una regla de resolución de nombres de Windows (la Name Resolution Policy Table, el mismo mecanismo que usan las VPN) envía las consultas de los nombres de los pools, y solo esas, a un pequeño servidor de nombres que el servicio de VexWard ejecuta en la dirección de loopback `127.97.98.97`. Este responde con esa misma dirección, donde el pool falso escucha en los puertos que usan los pools (443, 3333, 5555, 7777, 10128, 14444 y más), con o sin TLS. La lista de pools es [internal/minertrap/miner-pools.txt](internal/minertrap/miner-pools.txt), un archivo de texto que se instala junto a `vexward.exe` y que está cubierto por el `SHA256SUMS.txt` firmado (no va dentro del programa: los motores antivirus toman por minero a un programa que contiene nombres de pools de minería).
- **Si minas a propósito,** desactívala: `vexward miners off`. Con ella activada, tu minero se atrapa como cualquier otro, y la alerta lo dice. Mientras está activada, las webs de los pools tampoco se abren.
- **Lo que no puede atrapar:** un minero que se conecta a un pool por su dirección IP, a un pool privado o a un proxy, o mediante su propio DNS cifrado. Para eso sigue haciendo falta Defender. Mientras el servicio no está en marcha, los nombres de los pools no llevan a ningún sitio.
- `vexward miners test` deja que un minero falso e inofensivo lo intente: resuelve el nombre de un pool real e inicia sesión, y solo se conecta una vez que el nombre le ha llevado al pool falso. El recorrido de bienvenida de la aplicación ofrece la trampa (recomendada, salvo que mines tú); el instalador por sí solo la deja desactivada. `vexward miners on|off` la cambia; desactivarla o desinstalar quita la regla al momento.

## Ventana de contraseña falsa (macOS)

Los ladrones de datos de Mac (Atomic/AMOS, Poseidon, Odyssey, Banshee…) necesitan tu contraseña de inicio de sesión para abrir tu llavero y las contraseñas guardadas de tus navegadores, así que lo primero que hacen es pedírtela: una ventana que parece la del sistema (“Ajustes del Sistema necesita tu contraseña”), dibujada por `osascript`, en bucle hasta que `dscl` dice que la contraseña es correcta. Las ventanas de contraseña reales de macOS nunca vienen de `osascript`.

VexWard ve cómo arranca esa ventana, antes de que haya dibujado nada, y juzga qué hay detrás. Cuando es un programa del que nadie responde (sin firmar, desde una imagen de disco, un script en Descargas o `/tmp`, comandos canalizados a un shell), la ventana, su `sh` y el programa quedan **congelados y sin internet** en milisegundos, y VexWard te avisa: “Ventana de contraseña falsa congelada: no escribas tu contraseña en ella”. Una comprobación de contraseña (`dscl -authonly`) o un desbloqueo del llavero desde un programa así se atrapa igual. Una ventana que viene de un comando que escribiste tú solo recibe un aviso; las aplicaciones firmadas instaladas, las propias de Apple y los scripts de gestión de dispositivos que se ejecutan como root (Jamf, Kandji, Mosyle) no se tocan. Siempre está activo; las contraseñas nunca se guardan en los registros de VexWard. Resultados de laboratorio con una compilación real de AMOS y los casos que nunca lo activan: [docs/mac-password-prompt.md](docs/mac-password-prompt.md) (en inglés).

## NetShield (Windows, Linux, macOS)

NetShield bloquea los sitios dañinos para todos los programas del PC, no solo para los navegadores: para empezar, sitios de malware, phishing y estafas, y publicidad y rastreadores; y, si los activas, telemetría de dispositivos, sitios para adultos, apuestas, redes sociales, sitios de piratería y los servicios que permiten a los programas saltárselo (DNS cifrado público, VPN gratuitas). Complementa el SmartScreen de Defender, que comprueba lo que abre Edge y lo que ejecutas.

- **Cómo:** cada resolución de nombres pasa por un pequeño resolutor en el servicio de VexWard, que responde a los nombres de las listas que elegiste con “ninguna parte” (`0.0.0.0`) y pasa cualquier otra consulta a los servidores DNS que ya usas. Las listas son las [listas de bloqueo DNS de HaGeZi](https://github.com/hagezi/dns-blocklists) (GPL-3.0), que cada PC descarga una vez al día por HTTPS y comprueba antes de usarlas (una lista que encoge o crece de forma desmesurada, o que bloquearía Windows Update o GitHub, se rechaza y se mantiene la última copia buena). Windows Update, la activación, el inicio de sesión, Defender, las comprobaciones de “¿estoy en línea?”, las actualizaciones de VexWard y los servidores de tus alertas en el móvil nunca se bloquean.
- **Tu internet nunca depende de que VexWard esté en marcha.** En Windows, la regla de nombres pone tus propios servidores DNS después de los de VexWard, Windows la olvida en cada reinicio, y VexWard la quita antes de detenerse; en Linux, systemd retira el ajuste de resolved de VexWard en cuanto se detiene el servicio, se detenga como se detenga; en macOS, el ajuste es temporal y macOS lo elimina en el momento en que termina el proceso guardián de VexWard, y el guardián termina cuando el servicio se detiene, se cae o se cuelga.
- **Cámbialo** en la aplicación (Ajustes › NetShield: un interruptor por lista, desbloquear un sitio con un clic, pausar una hora) o con `vexward netshield on|off|lists|allow <site>|unallow <site>|pause`. El recorrido de bienvenida de la aplicación lo ofrece en Windows (malware y publicidad marcados); el instalador por sí solo lo deja desactivado. La configuración en la terminal (Linux, macOS) pregunta.
- **Lo que no ve:** un navegador configurado a mano con su propio DNS cifrado, y los programas que usan un servidor DNS fijo o se conectan por dirección. Detalles, mecanismo y mediciones: [docs/netshield.md](docs/netshield.md) (en inglés).

## Deshacer ransomware (Windows, macOS)

VexWard detiene el ransomware cuando llega a un cebo; lo que haya cifrado antes puede volver. Con **deshacer ransomware** activado, el sistema guarda una copia del disco en ese momento cada pocas horas (Windows: instantáneas de volumen, las que crea Restaurar sistema; Mac: instantáneas locales de APFS). Tras una captura, **Deshacer el daño** en el informe muestra qué archivos tuyos cambiaron mientras se ejecutaba el programa, y **Restaurar estos archivos** los deja como estaban antes de que empezara.

- **Desactivado hasta que lo actives tú**, porque ocupa espacio en disco: en Ajustes › Deshacer de la aplicación, o con `vexward undo on`. Nada lo ofrece ni lo activa por ti (ni el recorrido de bienvenida ni la configuración; la tarjeta “Novedades” solo remite a los Ajustes). Para instalaciones por script de TI, `/UNDO=1` en el instalador lo activa.
- **Valores por defecto:** una copia cada 4 horas, conservada 3 días (en Mac, un día, el límite del propio macOS), las copias de VexWard como mucho el 3 % del disco (Windows; opciones 2, 3, 5 %), y ninguna mientras quede menos del 10 % del disco libre. Cada uno se puede cambiar (`vexward undo set --every 8h --keep 7d --cap 5`).
- **No se sobrescribe nada.** Un archivo dañado se conserva junto al restaurado como `name (damaged copy).ext`; un archivo que hayas guardado después se queda, y el restaurado vuelve a su lado. Los archivos que cambiaste antes de que empezara, o después de que se detuviera, se quedan como están. Los archivos nuevos que aparecieron mientras se ejecutaba (las copias cifradas, la nota de rescate) se te listan para que los borres.
- **Solo se borran las copias propias de VexWard** (los puntos de Restaurar sistema, Time Machine y las copias de los programas de copia de seguridad no se tocan). Si se desactiva, sus copias caducan solas (para que lo que lo desactive no pueda llevárselas, y VexWard te avisa de que se desactivó); al desinstalar se borran. El límite de almacenamiento de instantáneas de Windows (compartido con Restaurar sistema) nunca se reduce por debajo de lo que tenías: VexWard lo amplía en su propio 3 % para que sus copias nunca desplacen puntos de restauración, deja en paz uno ilimitado, lo deja en paz en cuanto un administrador lo cambia y lo restablece después.
- **Lo que no puede hacer:** el ransomware que se ejecuta como administrador puede borrar las copias (VexWard te avisa si sus copias desaparecen); los archivos que solo están en la nube (OneDrive, iCloud) tienen su propia restauración; Linux no está soportado (la regla de ransomware de VexWard no funciona ahí, y la mayoría de los discos de Linux no guardan instantáneas). Detalles: [docs/ransomware-undo.md](docs/ransomware-undo.md) (en inglés).

```
vexward undo                       activado o no, las copias, el espacio que ocupan
vexward undo preview <alert-id>    qué devolvería una restauración (no cambia nada)
vexward undo restore <alert-id>    devolver los archivos (--path para una parte, --from para otra copia)
vexward undo list                  todas las copias de este ordenador, las de VexWard y las del sistema
```

## Alerta temprana de ransomware (opcional)

Los demás cebos están donde buscan los ladrones de datos. El ransomware no busca nada: lista una carpeta y cifra cada documento, uno tras otro. Los **documentos de alerta temprana** son un documento de Word, una hoja de cálculo, un PDF y una foto cuyos nombres empiezan por `!` (`!Notes.docx`, `!IMG_0001.jpg`…, cada instalación elige los suyos), colocados al principio de Documentos, Escritorio, Imágenes y Descargas.

- **En Windows van primero.** NTFS guarda las entradas de una carpeta por orden de nombre y las entrega así, y `!` se ordena antes que cualquier dígito o letra, así que un programa que recorre una de estas carpetas abre el cebo antes que cualquier archivo tuyo y se congela dentro de esa apertura. En Linux y macOS una carpeta se lista en el orden (de hash) del propio sistema de archivos, así que allí el cebo está en algún lugar de la carpeta, no el primero.
- **Son archivos reales de su tipo** (Word, Excel y los visores de fotos los abren), porque el ransomware elige los archivos por extensión y parte de él comprueba que un archivo es lo que dice su nombre.
- **Para VexWard son tus documentos:** un programa desconocido que abre uno se atrapa igual que uno que abre la lista de contraseñas, y cualquier programa que los reescriba en dos carpetas se detiene como ransomware, firmado o no (Windows y macOS).
- **Desactivados salvo que los elijas**, porque son lo primero que ves en esas carpetas: `vexward bait add early-documents` (y `early-desktop`, `early-pictures`, `early-downloads`), o el catálogo de la aplicación en *Ransomware*. Déjalos ahí; si abres uno tú en Word o Fotos, se anota, no se detiene.

## Alertas en el móvil

ntfy (gratis, sin cuenta), webhook de Discord, Pushover, Telegram (un bot propio: pega el token que te da @BotFather, escribe una vez al bot y VexWard encuentra el chat) o correo (SMTP con TLS). Un segundo destinatario (un padre o una madre, tu pareja o una segunda vía hacia ti) puede recibir todo lo que recibes tú. Llegan en el idioma de las ventanas emergentes de VexWard (el de la aplicación, si no el de tu sistema). Tu móvil también se entera cuando algo que no es el propio VexWard lo apaga (una actualización, una desinstalación), y cuando vuelve; nunca por un apagado o un reinicio. Los secretos se guardan cifrados con DPAPI en un archivo que solo pueden leer SYSTEM y los administradores. VexWard recuerda las direcciones IP del servidor de alertas, así que las alertas siguen saliendo cuando el PC está aislado y el DNS bloqueado.

**Comprobaciones que hace VexWard por su cuenta** (ambas activadas salvo que las desactives, Ajustes › Mantenimiento): una vez al mes, el analizador del sistema (Microsoft Defender en Windows, ClamAV en Linux si está instalado) analiza todo el ordenador, de día y con la prioridad más baja (`vexward full-scan`, `vexward full-scan now`, `vexward full-scan off`); una vez a la semana, un ladrón de datos falso e inofensivo lee en silencio uno de los cebos de VexWard para demostrar que VexWard todavía lo atrapa (`vexward self-test off`). Tu móvil se entera al momento si el análisis encuentra algo o si la autoprueba no se atrapa, y ambas aparecen en el resumen semanal.

**Resumen semanal** opcional (desactivado salvo que lo actives: Ajustes › Alertas en el móvil, o `vexward phone weekly on`): un mensaje corto el domingo por la tarde, solo cifras (“Semana tranquila: 20 cebos armados, 0 capturas, NetShield bloqueó 1240 sitios no deseados”), nunca un archivo, un programa ni un sitio.

Tu móvil recibe lo que te muestra el PC, a partir del nivel que elijas (sospechoso y crítico, por defecto): todo lo que VexWard congeló, desconectó o notificó con una ventana emergente. Lo que el PC solo anota en silencio (un programa firmado e instalado, como Copilot o Edge, leyendo la lista de contraseñas que ve en tu Escritorio) se queda en `vexward alerts` y nunca va al móvil, elijas lo que elijas; tampoco un programa sobre el que aún no has respondido que vuelve a leer el mismo cebo en menos de 12 horas.

## Actualizaciones

En Windows, VexWard se mantiene actualizado automáticamente desde el principio (desactívalo en el recorrido de bienvenida o en los Ajustes de la aplicación, con `vexward update auto off` o con `/AUTOUPDATE=0` en el instalador); la configuración en la terminal (Linux, macOS) pregunta. Ejecuta `vexward update` tú mismo cuando quieras.

Cuando está activado, el servicio consulta GitHub más o menos una vez al día. Una versión nueva solo se instala si:

1. el `SHA256SUMS.txt` de la versión lleva una **firma ed25519** válida de la clave de publicación de VexWard (la clave pública va integrada en VexWard), y
2. el `.exe` descargado coincide con su hash en esa lista firmada.

Así, un archivo de versión sustituido, un espejo comprometido o un proxy no pueden meter código en tu PC. La actualización cambia los ejecutables, reinicia el servicio y **vuelve atrás automáticamente** si la versión nueva no arranca. Nunca baja de versión, ignora las preversiones (un PC que pasaste al canal beta también toma las betas, ver más abajo) y nunca actualiza en mitad de un incidente (mientras algo está congelado o el PC aislado).

¿Quieres las versiones nuevas unos días antes? Activa **Recibir versiones nuevas antes (beta)** en Ajustes → Actualizaciones de la aplicación, o ejecuta `vexward update channel beta`. Las betas se firman y se comprueban igual que las versiones, y pasas a la versión final cuando sale: consulta [docs/beta.md](docs/beta.md) (en inglés).

## Límites, con honestidad

- **Es un cable trampa, no un escudo.** Atrapa a los infostealers que van buscando archivos. Un ladrón de datos que solo se lleva los datos reales de tu navegador y nunca toca un cebo no lo hace saltar. VexWard es de código abierto, así que se puede escribir un ladrón que lo conozca: lo que ya no puede hacer de forma barata es distinguir qué archivos son cebos (sus nombres cambian en cada instalación, los registros de VexWard le están cerrados, las aplicaciones falsas aguantan un vistazo, y comprobar que un navegador está realmente instalado no sirve contra un perfil falso dentro de él). Uno que lea la lista de perfiles de cada navegador y se lleve solo esos, y nada más del PC, sigue pasando por debajo del cable.
- **Contra el ransomware también es un cable trampa, y tardío.** VexWard detiene el ransomware cuando llega a un cebo, no antes: lo que cifró por el camino, y en la décima de segundo previa a la congelación, se pierde, salvo que [deshacer ransomware](#deshacer-ransomware-windows-macos) esté activado (entonces vuelve de la copia tomada antes de que empezara el programa, siempre que nada haya borrado esa copia: el ransomware que se ejecuta como administrador puede hacerlo). Los cebos están donde buscan los ladrones de datos, no al principio de cada carpeta que recorre el ransomware, salvo que añadas los [documentos de alerta temprana](#alerta-temprana-de-ransomware-opcional): esos van primero solo en Windows (en otros sistemas están en algún lugar de la carpeta), y solo en las cuatro carpetas donde están. El ransomware que lee un archivo antes de reescribirlo se atrapa como lector; dentro de un programa de tu confianza solo lo atrapa la regla de las dos carpetas, y solo donde el sistema indica que una apertura era para escribir (Windows y macOS, no Linux).
- **Velocidad.** Con la congelación instantánea, un ladrón de datos queda congelado unos 0,1 s después de abrir un cebo (recibe el contenido falso del cebo, no tus datos reales). Sin ella, VexWard espera al registro de eventos: de unos ms a 1 s aproximadamente. Un ladrón que sube cada elemento en el momento en que lo lee puede sacar algo antes; la congelación detiene lo que todavía no haya enviado.
- **Un lector que ya no está no lleva hasta su padre.** VexWard congela el programa que inició a un lector crítico mirándolo mientras sigue vivo (la congelación instantánea lo hace). Un lector que termina antes de que llegue su evento, en un PC donde la congelación instantánea no pudo identificarlo, se notifica y se desconecta, pero no se sabe qué lo inició. A su archivo se le sigue cortando internet en cualquier caso.
- **La congelación instantánea es prudente a propósito.** Se salta los programas que se ejecutan como administrador y todo lo que no puede identificar con certeza; a esos los atrapa igualmente la vía del registro de eventos, solo que un poco más tarde.
- **El código dentro del navegador que estás usando no se congela.** Cuando la ventana del navegador que usas abre el perfil falso (una extensión, o un ladrón que se inyectó en él), VexWard le corta internet a todas las ventanas de ese navegador hasta que se lo devuelvas; no puede sacar el código inyectado (cierra el navegador y vuelve a abrirlo). Congela el programa que metió el código solo mientras ese programa siga teniendo su vía de acceso al navegador, y solo si es uno que VexWard detendría por leer un cebo (uno firmado se nombra, no se detiene). Un navegador que funciona en segundo plano sin ninguna ventana abierta (el “seguir ejecutándose en segundo plano” de Chrome, el aumento de inicio de Edge) cuenta como uno que nadie usa, y se congela si abre el perfil falso. El navegador de un ladrón que ya ha terminado cuando VexWard mira se notifica, sin nada que congelar. Por ahora todo esto es solo en Windows; en Linux y macOS, que el navegador abra su perfil falso es un aviso.
- **Malware con derechos de administrador.** El malware que se ejecuta como administrador puede detener el servicio, borrar la directiva de auditoría o quitar filtros. VexWard avisa si se desactiva la auditoría, pero no puede defenderse de un atacante que ya es dueño de la máquina.
- **Si se mata el servicio en mitad de un incidente, lo que había congelado se finaliza.** Una retención que ya nadie puede liberar se quedaría congelada para siempre. Solo ocurre si el servicio se cae o se mata; detenerlo, actualizarlo o reinstalarlo libera las retenciones como es debido (los programas congelados siguen suspendidos).
- **La inyección se juzga por sus resultados, no se observa mientras ocurre.** Ver cómo un proceso escribe código en otro requiere un controlador de kernel o la firma de antivirus protegido de Microsoft, y VexWard no tiene ninguno de los dos. Atrapa a los ladrones inyectados por lo que leen (barridos) y, dentro de los programas de Windows, por el código inyectado que dejan en memoria. Un ladrón inyectado en una aplicación de tu confianza que lea *solo* el único cebo con el que confiaste en esa aplicación pasaría; nada real funciona así, pero es posible. La comprobación de memoria se salta los programas que generan código legítimamente (.NET, Java, navegadores), y los trucos más nuevos que disfrazan el código inyectado como un archivo del disco (module stomping, process ghosting) no los detecta; la regla de barrido se les sigue aplicando. Los procesos de escritorio propios de Windows (`explorer.exe` y algunos más) nunca se congelan, ni siquiera con código inyectado: en su lugar se les corta internet.
- **Las ventanas emergentes de escritorio necesitan que hayas iniciado sesión.** Las detecciones siempre se registran, las alertas en el móvil siempre salen y las respuestas se aplican igualmente.
- **Algún software legítimo lee archivos** (copias de seguridad, sincronización, herramientas de búsqueda, Edge al iniciarse). Si es software firmado e instalado, VexWard lo anota en silencio y no te interrumpe; todo lo demás pregunta, y un clic en *Es mío* lo resuelve. Anotar esas lecturas en silencio también significa que un ladrón escondido dentro de un programa instalado que lee un cebo y se para ahí no genera ventana emergente; uno que sigue leyendo los datos de varias aplicaciones, sí. Una herramienta de copias de seguridad que copia todo tu AppData parece un barrido; permítele leerlo todo con `vexward ignore add "<ruta>" --signer <editor>` (o *Es mío* en la alerta de barrido, para programas firmados).
- **En los agentes de programación se confía para leer.** Un agente de programación conocido trabajando nunca se detiene (consulta [Agentes de programación](docs/coding-agents.md)), así que tampoco lo que le haga leer en su nombre: una inyección de prompt, un comando que alguien te convence de pegar, una extensión maliciosa ejecutándose en VS Code o Cursor. Todo lo que no esté firmado entre el agente y la lectura, y todo lo no fiable que lo inicie, se sigue juzgando como antes.
- **`~/.aws/credentials` lo lee cualquier SDK de AWS** (OpenCode, Claude Code, VS Code, Terraform…), así que un programa *firmado* que lo lee solo se registra. Los programas sin firmar, los hosts de scripts y los entornos de ejecución siguen haciéndolo saltar, y los demás cebos no se ven afectados.
- **La autopsia solo puede decir lo que VexWard pudo ver.** El registro de vuelo ve que un programa *abre* un archivo, no lo que leyó. No ve un programa que lee el disco por debajo del sistema de archivos, que lee una instantánea o que consigue que tu navegador le entregue sus datos (por su puerto de depuración o con código inyectado en él): quien abre es entonces el navegador. No hay autopsia alguna para el navegador que estás usando cuando se le deja seguir funcionando: lee tus cookies reales todo el día, lo que parecería un robo. Solo conoce los lugares de su catálogo; los datos guardados en cualquier otro sitio no se vigilan. No puede responder de nada anterior a su inicio ni (en Windows y Linux) de una carpeta de perfil de navegador nueva hasta su siguiente comprobación, en 5 minutos como mucho. Un programa que ya había terminado cuando VexWard miró no se puede vincular con certeza a una apertura, y no se vincula. El registro de red ve lo que envían el programa y los programas que inició, no los datos que entregó a otro programa que ya estaba en marcha (código inyectado en tu navegador): “nada ha salido de este PC” significa que no salió nada de ellos. En Linux y macOS no hay registro de red, así que solo se conocen las conexiones que seguían abiertas cuando se congeló. En macOS, leer la memoria de un programa congelado falla con los programas compilados con el runtime reforzado de Apple (la mayoría de los ladrones de datos no lo están).
- **Discreto, no oculto.** El servicio y la carpeta del programa se llaman “File Access Monitor” para no anunciarse ante el malware que busca honeypots, mientras que la lista de Aplicaciones instaladas y el menú Inicio de Windows lo muestran como **VexWard** para que siempre puedas encontrarlo, igual que las propiedades del archivo del programa (consulta [¿Qué es famsvc.exe?](#qué-es-famsvcexe-file-access-monitor)).

## Qué cambia en tu PC

| Qué | Dónde | Se deshace al desinstalar |
|---|---|---|
| Programa | `C:\Program Files\File Access Monitor` | ✓ |
| Servicio | `FileAccessMonitor`, mostrado como “File Access Monitor”, ejecuta `famsvc.exe` (una copia de `vexward.exe`; LocalSystem, inicio automático) | ✓ |
| Datos, alertas, registros | `C:\ProgramData\FileAccessMonitor` (solo administradores; un resumen del estado en `public\`) | las alertas se conservan salvo con `--purge` |
| Directiva de auditoría | “Auditar el sistema de archivos: Correcto” | ✓ restaurada a como estaba |
| Registro de vuelo | una regla de auditoría (leer datos, solo archivos directamente en la carpeta) en las carpetas que contienen tus perfiles de navegador, monederos y claves reales; listada en el estado de VexWard | ✓ solo se quita esa regla |
| Registro de red | una sesión de seguimiento de eventos de Windows llamada `VexWard Network Record`, en memoria, solo mientras el servicio funciona | ✓ termina con el servicio |
| Pruebas | `C:\ProgramData\FileAccessMonitor\evidence` (solo administradores): una carpeta por programa atrapado | se conservan salvo con `--purge` |
| Cebos | tus carpetas + carpetas de aplicaciones falsas | ✓ (los archivos que creaste tú se conservan) |
| Filtros del cortafuegos | proveedor WFP “VexWard” (solo mientras responde) | ✓ |
| Reglas de nombres (trampa para mineros activada) | reglas de la Name Resolution Policy Table `{ABA0A0A0-…}` en `HKLM\SYSTEM\CurrentControlSet\Services\Dnscache\Parameters\DnsPolicyConfig`, solo para nombres de pools de minería | ✓ (y con `vexward miners off`) |
| Instantáneas (deshacer ransomware activado) | instantáneas de volumen del disco que contiene tus carpetas, las propias de VexWard (listadas en su estado y en su diario `undo\copies.log`); el límite de almacenamiento de instantáneas de Windows ampliado en el tope de VexWard (nunca por debajo de lo que había) | ✓ las copias de VexWard se borran; el límite se restablece salvo que ahora haya copias usando ese espacio (entonces lo dice) |
| Icono junto al reloj | `vexward-app.exe --tray`, iniciado por el servicio como tú al iniciar sesión (sin clave Run, sin tarea programada; `vexward tray off` lo oculta) | ✓ se cierra al desinstalar |
| Aplicaciones instaladas y menú Inicio | entrada **VexWard** en Aplicaciones instaladas y en el menú Inicio de Windows | ✓ |
| PATH | añade la carpeta del programa | ✓ |

**Qué sale por la red:** las alertas en el móvil que configures; si lo aceptas, la creación de canary tokens (tu correo se envía a canarytokens.org); con las actualizaciones automáticas activadas, una consulta diaria a `api.github.com` por la última versión; las listas de bloqueo de NetShield, si está activado; y, cuando falta en la instalación, la versión propia de VexWard de la lista de pools de la trampa para mineros o de la aplicación de escritorio, desde la misma versión de GitHub y comprobada con su firma. Nada más, sin telemetría.

## Preguntas frecuentes

Más en las [preguntas frecuentes](docs/FAQ.md), y cómo encaja VexWard junto a Defender, otras herramientas de seguridad y los canary tokens: [Cómo se compara VexWard](docs/comparison.md) (ambos en inglés).

### ¿VexWard ralentiza mi PC?

No, no como lo hace un antivirus tradicional. VexWard no tiene controlador de kernel, no analiza tus archivos y no inspecciona cada archivo que abren tus programas. Coloca unas pocas docenas de archivos cebo y deja que el sistema operativo vigile solo esos: en Windows, con su propia auditoría de archivos (una regla de auditoría NTFS en cada cebo) y un bloqueo oportunista en cada cebo, ambos integrados en Windows; en Linux, con marcas de fanotify; en macOS, con el eslogger de Apple. Un programa que nunca toca un cebo nunca se cruza con VexWard. Mientras nadie toca uno, el servicio sobre todo espera: en una prueba de 10 minutos en reposo en una máquina virtual con Windows 11 usó alrededor del 0,4 % de un núcleo del procesador y 70 MB de memoria, registro de vuelo y registro de red incluidos. Cuando se abre un cebo, VexWard comprueba ese programa concreto (su firma, desde dónde se ejecuta), lo que lleva milisegundos. El registro de red opcional midió muy por debajo de una décima de punto porcentual de un núcleo durante navegación, descargas y una subida de 100 MB, y el registro de vuelo solo anota quién abre tus archivos reales de navegador y de monedero. En macOS, eslogger informa de cada archivo abierto en el Mac y VexWard selecciona los cebos, lo que cuesta algo más en un Mac muy ocupado. La vista 3D animada de la aplicación de escritorio usa algo de procesador y gráfica mientras su ventana está abierta; ciérrala y VexWard sigue protegiéndote sin ella.

### ¿NetShield funciona con mi VPN?

Sí: consulta al servidor DNS de tu VPN, así que los nombres propios de tu VPN siguen funcionando y nada se filtra fuera del túnel (probado con WireGuard y OpenVPN en Windows, Linux y macOS). Hay dos casos en los que se hace a un lado y lo dice: una VPN que se encarga ella misma de todo el DNS (el “Override local DNS” de Tailscale, algunas VPN de empresa) y, en Windows, un interruptor de corte de VPN que solo deja que el DNS llegue al servidor de la VPN; vuelve en cuanto la VPN se desconecta. Deja desactivada la lista “DNS bypass” si usas una aplicación de VPN: bloquea las webs de los proveedores de VPN. Detalles: [docs/netshield.md](docs/netshield.md#vpns) (en inglés).

### ¿Qué es famsvc.exe (“File Access Monitor”)?

Es el servicio en segundo plano de VexWard, no malware. `famsvc.exe` es una copia idéntica de `vexward.exe` que Windows ejecuta como el servicio **File Access Monitor** (`FileAccessMonitor`), como LocalSystem, desde `C:\Program Files\File Access Monitor\famsvc.exe`. El nombre neutro es intencionado: un ladrón de datos que lista los servicios no ve “antivirus” ahí, mientras que Aplicaciones instaladas y el menú Inicio muestran VexWard por su nombre. Para comprobar el tuyo:

- Haz clic derecho sobre él, **Propiedades → Detalles**: nombre del producto *VexWard*, nombre de archivo original `vexward.exe`, la versión y la dirección de este proyecto.
- `vexward doctor` nombra el servicio y el programa exacto que ejecuta, y avisa si eso se cambió alguna vez.
- Las versiones no están firmadas con certificado de código, así que compara su SHA-256 con el `SHA256SUMS.txt` de la versión (la línea de `vexward_<version>_windows_amd64.exe`, o `arm64`): `(Get-FileHash "C:\Program Files\File Access Monitor\famsvc.exe").Hash`. Esa lista lleva a su vez la firma de publicación de VexWard, que el actualizador comprueba.

En macOS, el mismo servicio es el daemon de launchd `com.fileaccessmonitor.service`, que ejecuta `famsvc` dentro de `/Library/Application Support/File Access Monitor/File Access Monitor.app` (el nombre que activas en Acceso total al disco). En Linux es la unidad de systemd `file-access-monitor.service`, que ejecuta `/usr/local/lib/file-access-monitor/famsvc`. `sudo vexward doctor` muestra ambos, y `/usr/local/bin/vexward` es un enlace a ese mismo programa.

## Linux y macOS (recién llegados)

VexWard nació en Windows y es ahí donde más tiempo lleva en uso. Su protección principal funciona también en Linux y macOS. Cada cambio se prueba de principio a fin en Linux, en las máquinas de GitHub; macOS se compila y empaqueta con cada versión. Ambos son nuevos: [cuéntanos](https://github.com/4inzOoalGown/VexWard/issues) qué tal te va.

### macOS 14 o posterior

Descarga **[VexWard-macOS.pkg](https://github.com/4inzOoalGown/VexWard/releases/latest/download/VexWard-macOS.pkg)** (Apple silicon e Intel) y ábrelo. No está firmado con certificado de código, así que la primera vez macOS dice que no puede comprobar el paquete: abre *Ajustes del Sistema → Privacidad y seguridad*, baja hasta el final, haz clic en **Abrir igualmente** junto al mensaje sobre VexWard-macOS.pkg y vuelve a abrirlo. Antes, comprueba su SHA-256 con `SHA256SUMS-macos.txt` (`shasum -a 256 VexWard-macOS.pkg`). Después, activa el **Acceso total al disco** para **File Access Monitor** en *Ajustes del Sistema → Privacidad y seguridad → Acceso total al disco*: sin él, macOS no le dice a VexWard quién abre un archivo. Como VexWard no está firmado, macOS puede tomar un VexWard actualizado por otro programa y retirarle el Acceso total al disco; VexWard te avisa entonces en el escritorio y en el móvil, y `sudo vexward doctor --fix` abre el ajuste (desactívalo y vuelve a activarlo). En macOS 27, puede que el instalador no tenga permiso para crear algunas carpetas cebo en `~/Library/Application Support`; la configuración deja entonces fuera esos cebos, y VexWard los coloca por su cuenta en cuanto tiene Acceso total al disco (`sudo vexward doctor` lista los que siguen esperando).

- **Lo que funciona:** detectar la apertura de un cebo mediante el **`eslogger`** de Apple, unos milisegundos después de abrirse, incluidas las lecturas a través de enlaces duros y las copias hechas con el Finder, rastreadas hasta el script que se las pidió al Finder (el ayudante de copia del Finder se congela junto con ese script, y solo entonces). Congelar con **`pid_suspend`**, que el propio usuario del programa no puede deshacer. El registro de vuelo y la autopsia (lo que un programa atrapado ya había abierto, preparado y adónde enviaba, también desde su memoria; todavía no si algo salió del Mac, que necesita el registro de red que tiene Windows). Cerrar las conexiones de un programa congelado y, en modo Estricto, desconectar el Mac entero con **`pf`** mientras las alertas en el móvil de VexWard siguen saliendo. Juzgar los programas por su **firma de código** (Apple, Developer ID, App Store) y por lo que los inició. Ventanas emergentes de escritorio, alertas en el móvil, **NetShield** (a través de los ajustes de DNS del propio macOS, como ajuste temporal que macOS descarta en cuanto el servicio de VexWard se detiene o se cuelga), un servicio de **launchd**, actualizaciones automáticas y `vexward uninstall [--purge]`. Si iCloud Drive sincroniza tu Escritorio y tus Documentos, la configuración pregunta antes de colocar señuelos ahí, porque aparecerían en tus otros dispositivos Apple.
- **Todavía no:** pausar a quien abre dentro de su apertura, antes de que lea (necesita un permiso de Endpoint Security de Apple, ya solicitado), cortar internet a un solo programa (necesita un permiso de Network Extension) y la comprobación de código inyectado. Los secretos se guardan en un archivo que solo puede leer root, no en el llavero del sistema.

### Linux (con systemd)

```sh
curl -fsSL https://raw.githubusercontent.com/4inzOoalGown/VexWard/main/install.sh | sh
```

El script descarga la última versión para tu máquina, comprueba que su lista de sumas de verificación lleva una firma válida de la clave de publicación de VexWard, verifica la descarga con ella y ejecuta la configuración ([léelo antes](install.sh)). En [Releases](https://github.com/4inzOoalGown/VexWard/releases/latest) también hay archivos `.deb`, `.rpm` y tarball para amd64 y arm64: instala uno y luego ejecuta `sudo vexward install`.

- **Lo que funciona:** el kernel (**fanotify**) detiene un programa dentro de su `open()` de un cebo hasta que VexWard lo ha juzgado, así que un ladrón de datos queda congelado antes de leer un solo byte; se reconocen los enlaces duros y las copias renombradas. Congelar en un grupo **cgroup v2** que solo controla root, para que el usuario del programa no pueda descongelarlo. Desconectar de internet un programa congelado y, en modo Estricto, aislar la máquina, con **nftables** (las alertas en el móvil de VexWard siguen saliendo). Linux no tiene firmas de código, así que VexWard se guía por **quién instaló el programa** (un paquete: `dpkg`, `rpm`, `pacman`, `apk`, snap o flatpak del sistema, en carpetas donde solo puede escribir root) y **qué lo inició**: un `cat` escrito en tu terminal es un aviso; el mismo `cat` ejecutado por un script de una descarga es un ladrón de datos. Ventanas emergentes de escritorio con las mismas opciones que en Windows, un cebo borrado o sustituido vuelto a colocar en menos de un segundo (nombrando a quién lo hizo), confianza para una copia de seguridad programada ligada a su comando exacto, un perfil falso dentro de tu Firefox real y de tus navegadores basados en Chromium, un servicio de **systemd**, actualizaciones automáticas y `vexward uninstall [--purge]`. El registro de vuelo y la autopsia, como en Windows, con marcas de carpeta de fanotify (todavía sin el registro de red: la autopsia no puede decir si salió algo).
- **Todavía no:** los secretos se guardan en un archivo que solo puede leer root, no cifrados con una clave de la máquina; sin nftables (sistemas solo con iptables), VexWard sigue congelando pero no puede cortar internet, y lo dice.
- **SELinux** (Fedora, RHEL, CentOS Stream): la configuración etiqueta la carpeta del programa de VexWard como `bin_t`, para que systemd ejecute el servicio como un servicio normal (con una regla `semanage fcontext` cuando `semanage` está instalado; `sudo vexward uninstall` la quita). Probado en Fedora 45 (enforcing) y en Ubuntu 24.04 y 26.04 (AppArmor no necesita nada). `sudo vexward doctor` muestra la etiqueta y el dominio del servicio.

## Compilarlo

```
go test ./...
go run ./scripts/winres                 # iconos, manifiesto y propiedades de archivo de Windows (generados, no en git)
go build -o dist/vexward.exe ./cmd/vexward
```

Las pruebas de integración que necesitan derechos de administrador (reglas de auditoría reales, registro de seguridad, WFP) se ejecutan en la CI o, en local, desde un shell con privilegios elevados con `VEXWARD_INTEGRATION=1 go test ./internal/integration/`. La CI ejecuta además, en cada push, conjuntos completos de extremo a extremo (instalación → ladrones de datos falsos → congelar/finalizar/aislar → desinstalación) en máquinas Windows y Linux reales. Consulta [CONTRIBUTING.md](CONTRIBUTING.md).

## Créditos

VexWard es gratuito y de código abierto. El trabajo en el que se basa es de vulnix0x4: si te resulta útil, puedes apoyar al autor original en [Ko-fi](https://ko-fi.com/vulnix) o a través de [GitHub Sponsors](https://github.com/sponsors/vulnix0x4).

## Seguridad

¿Has encontrado una forma de saltarte o abusar de VexWard? Infórmalo en privado: consulta [SECURITY.md](SECURITY.md).

## Licencia

[MIT](LICENSE): el A Better Antivirus original es de sus colaboradores; los cambios de VexWard son de 4inzOoalGown.
