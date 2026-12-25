<div align="center">

<sub>[English](README.md) · **Deutsch** · [Español](README.es.md) · [Français](README.fr.md)</sub>

# VexWard

VexWard erkennt Infostealer, kostenlos und quelloffen, für Windows, macOS und Linux. Es legt gefälschte Passwörter, Krypto-Wallets, Discord-Tokens und Browser-Logins genau dort aus, wo Datendiebe suchen, und friert jedes Programm ein, das einen davon öffnet. Gedacht als Ergänzung zu Windows Defender.

</div>

> **Woher es kommt:** VexWard basiert auf [A Better Antivirus](https://github.com/vulnix0x4/a-better-antivirus) von vulnix0x4 (MIT-Lizenz). 4inzOoalGown hat es übernommen und für den eigenen Gebrauch erweitert: Popups, Handy-Benachrichtigungen und Berichte auf Deutsch und in weiteren Sprachen, ein monatlicher Komplett-Scan, ein Defender-Scan direkt nach einem Fang, ein wöchentlicher Selbsttest und mehr (siehe [CHANGELOG.md](CHANGELOG.md)). Alle dürfen es nutzen, unter derselben MIT-Lizenz.

<div align="center">

[![Release](https://img.shields.io/github/v/release/4inzOoalGown/VexWard?style=flat-square&color=30d158)](https://github.com/4inzOoalGown/VexWard/releases/latest)
[![Tests](https://img.shields.io/github/actions/workflow/status/4inzOoalGown/VexWard/ci.yml?branch=main&style=flat-square&label=tests)](https://github.com/4inzOoalGown/VexWard/actions/workflows/ci.yml)
[![Downloads](https://img.shields.io/github/downloads/4inzOoalGown/VexWard/total?style=flat-square&color=blue)](https://github.com/4inzOoalGown/VexWard/releases)
[![Windows | macOS | Linux](https://img.shields.io/badge/Windows%20%7C%20macOS%20%7C%20Linux-0078D6?style=flat-square)](#installieren)
[![Lizenz: MIT](https://img.shields.io/badge/Lizenz-MIT-lightgrey?style=flat-square)](LICENSE)

<a href="docs/demo.mp4"><img src="docs/demo.gif" alt="Ein echter Discord-Token-Stealer bei ausgeschaltetem Windows Defender: VexWard friert ihn ein, sobald er einen Köder öffnet" width="800"></a>

<sub>Ein echter Discord-Token-Stealer, Windows Defender ausgeschaltet. Er griff nach einem gefälschten Discord-Token und war 158 ms später eingefroren.<br><a href="docs/demo.mp4">Das ganze Video mit Ton ansehen (46 s, Englisch)</a></sub>

</div>

Trotz des Namens des Originals: **Lassen Sie Windows Defender eingeschaltet.** Ein Virenschutz versucht, Schadsoftware am Starten zu hindern. VexWard ist der Stolperdraht für den Fall, dass trotzdem etwas durchkommt, und genau darin sind Virenschutzprogramme schwach. ([Wie sich VexWard einordnet](docs/comparison.md), Englisch)

<p align="center"><img src="docs/app-frozen.webp" alt="Die VexWard-App nach einem Fang: große Überschrift „Frozen.“, das Programm, das einen gefälschten Discord-Login geöffnet hat, als roter Virus in einem Eisblock, mit Beenden, Einmal auftauen und Gehört mir" width="800"></p>

VexWard bringt eine Desktop-App für Windows, macOS und Linux mit. Sie zeigt Ihre Köder auf einer 3D-Karte, jeden Fang in dem Moment, in dem er passiert, und lässt Sie das Programm beenden, einmal laufen lassen oder ihm vertrauen. Alles, was der Befehl `vexward` kann, geht auch in der App. Beim Originalprojekt können Sie [die App im Browser ausprobieren](https://abetterantivirus.com/#demo), mit erfundenen Daten. Unter Windows zeigt ein kleines VexWard-Symbol neben der Uhr auf einen Blick, ob Sie geschützt sind, und öffnet die App. Es lässt sich ausblenden, und die App kann sich bei jeder Anmeldung öffnen ([Details](docs/tray.md)).

<p align="center"><img src="docs/app-home.webp" alt="Der Startbildschirm der App: Geschützt, 14 Köder scharf, als leuchtende Edelsteine auf einem grünen Netz" width="395">&nbsp;<img src="docs/app-report.webp" alt="Der vollständige Bericht der App zu einem Fang: eine Zeitleiste der zwei entscheidenden Sekunden, was jetzt zu tun ist und wohin das Programm gesendet hat" width="395"></p>

## Installieren

Auf einem Mac oder unter Linux? Siehe [Linux und macOS](#linux-und-macos-noch-neu).

### Installationsprogramm (Windows 10/11, 64 Bit)

Laden Sie **[VexWard-Setup.exe](https://github.com/4inzOoalGown/VexWard/releases/latest/download/VexWard-Setup.exe)** herunter und doppelklicken Sie darauf. Es enthält die x64- und die Arm64-Version von `vexward.exe`, stellt keine Fragen und schützt den PC sofort mit den empfohlenen Ködern, der Schutzstufe Ausgewogen und automatischen Updates. Danach öffnet sich die VexWard-App: Ihr kurzer Willkommensrundgang bietet Handy-Benachrichtigungen, die [Clipper](#zwischenablage-köder-windows)- und die [Miner](#miner-falle-windows)-Falle sowie [NetShield](#netshield-windows-linux-macos) an (aus, bis Sie sie einschalten; die empfohlenen sind vorbereitet, also je ein Klick) und endet mit dem **sicheren Test**. Überspringen Sie ihn, zeigt die Startseite „Einrichtung abschließen“, bis Sie ihn nachholen. Setup auf einer bestehenden Installation erneut auszuführen, aktualisiert oder repariert VexWard, ohne Ihre Einstellungen zu ändern.

> Die Releases sind nicht codesigniert, deshalb warnt Windows SmartScreen vor einem unbekannten Herausgeber. Prüfen Sie zuerst den SHA-256 der Datei gegen `SHA256SUMS.txt` unter [Releases](https://github.com/4inzOoalGown/VexWard/releases/latest):
> ```powershell
> (Get-FileHash .\VexWard-Setup.exe -Algorithm SHA256).Hash
> ```
> Stimmt er überein, klicken Sie auf **Weitere Informationen → Trotzdem ausführen**.

### PowerShell

Lieber im Terminal (oder möchten Sie jeden Köder und jede Reaktion selbst wählen)? In PowerShell:

```powershell
irm https://raw.githubusercontent.com/4inzOoalGown/VexWard/main/install.ps1 | iex
```

Das Skript lädt das neueste Release für Ihren PC, prüft, dass dessen Prüfsummenliste eine gültige Signatur des VexWard-Release-Schlüssels trägt, prüft den Download dagegen und installiert genauso wie VexWard-Setup.exe ([das Skript vorher lesen](install.ps1), wenn Sie möchten): keine Fragen, etwa eine Minute, dann öffnet sich die VexWard-App mit ihrem Willkommensrundgang und dem **sicheren Test** (ein harmloser gefälschter Datendieb liest einen Köder, und Sie sehen zu, wie VexWard ihn einfriert). Danach funktioniert `vexward` im selben PowerShell-Fenster. Um stattdessen jeden Köder und jede Reaktion im Terminal zu wählen, setzen Sie vorher `$env:VEXWARD_ARGS = 'install'` (oder führen Sie später `vexward configure` aus).

<p align="center"><img src="docs/setup.png" alt="Das Ende der Einrichtung: jeder Schritt abgehakt, dann eine Zusammenfassung, dass Sie geschützt sind" width="720"></p>

<details>
<summary><b>Andere Arten der Installation (stille Parameter, Test-VMs, von Hand)</b></summary>

**Stilles Installationsprogramm** (dasselbe wie ein Doppelklick: empfohlene Köder, Reaktion Ausgewogen, automatische Updates an, die Extras aus, außer Sie verlangen sie; ein Parameter, den Sie angeben, wird im Willkommensrundgang der App auch nicht noch einmal abgefragt):

```powershell
.\VexWard-Setup.exe /VERYSILENT /SUPPRESSMSGBOXES /NORESTART
```

Optionale Parameter (nur bei der Erstinstallation; eine bestehende Installation behält ihre Einstellungen):

| Parameter | Bedeutung |
|---|---|
| `/NTFYTOPIC=my-topic` | Handy-Benachrichtigungen an dieses [ntfy](https://ntfy.sh)-Thema senden (Buchstaben, Ziffern, `-`, `_`) |
| `/AUTOUPDATE=0` | Nicht automatisch aktualisieren (`1`, die Vorgabe, aktualisiert) |
| `/CLIPPERS=1` | Clipper mit dem Zwischenablage-Köder erkennen (`0` oder nicht angegeben: aus) |
| `/MINERS=1` | Versteckte Krypto-Miner mit der Miner-Falle erkennen (`0` oder nicht angegeben: aus) |
| `/UNDO=1` | Ransomware-Wiederherstellung: Schattenkopien des Laufwerks behalten, um Dateien nach einem Fang zurückzuholen (`0` oder nicht angegeben: aus) |
| `/NETSHIELD=malware,ads` | Websites mit NetShield sperren: Listen durch Kommas getrennt (`malware`, `ads`, `telemetry`, `adult`, `gambling`, `social`, `piracy`, `bypass`) oder `default`, `all`, `off` (nicht angegeben: aus) |
| `/PRESET=alert\|balanced\|strict` | Schutzstufe (Vorgabe `balanced`) |
| `/LEARNING=3` | Tage im Lernmodus; wirkt nur mit `strict` (Vorgabe `0`) |
| `/CANARYEMAIL=me@example.com` | Canary Tokens anlegen, die an diese Adresse mailen |
| `/BAITS=id,id` | Bestimmte Köder auslegen statt der empfohlenen (`vexward bait catalog` listet sie auf) |
| `/LOG=setup.log` | Das Protokoll von Inno Setup schreiben, samt Ausgabe von VexWard (vertraulich behandeln: es enthält Ihre Befehlszeile und Ihren Benutzerordner) |

**Test-VM, ohne Rückfragen** (Streng, ohne Lernphase):

```powershell
$env:VEXWARD_ARGS = 'install --yes --preset strict --learning 0'; irm https://raw.githubusercontent.com/4inzOoalGown/VexWard/main/install.ps1 | iex
```

**Von Hand:** `vexward_<version>_windows_amd64.exe` (oder `arm64`) unter [Releases](https://github.com/4inzOoalGown/VexWard/releases/latest) herunterladen, den SHA-256 gegen `SHA256SUMS.txt` prüfen und mit `install` ausführen.

> Fügen Sie `irm … | iex`-Befehle nur aus Quellen ein, denen Sie vertrauen: Genau so werden auch viele Infostealer installiert („einfach das hier einfügen, dann läuft der PC wieder“). Dieses Skript ist offen und führt keinen Download aus, der nicht in einer mit dem VexWard-Release-Schlüssel signierten Prüfsummenliste steht.

</details>

## Warum das funktioniert

Infostealer (Lumma, RedLine, Vidar, StealC …) sind die häufigste Schadsoftware auf privaten PCs. Sie durchkämmen Ihre Browser, Wallets, Discord- und Telegram-Sitzungen und Dokumente, packen alles in ein ZIP und laden es hoch, meist innerhalb von Sekunden. Die meisten **sammeln zuerst und laden erst am Ende hoch**, und Sammeln heißt: Dateien an bekannten Orten öffnen. Genau an diese Orte legt VexWard seine Stolperdrähte.

- **Gefälschte Dateien** dort, wo Datei-Grabber suchen: eine Passwortliste auf dem Desktop, in Dokumente und in Ihrem Benutzerordner, eine Wiederherstellungsphrase für eine Wallet, 2FA-Ersatzcodes und eine KeePass-Datenbank. Jede Installation benennt sie anders (nach dem, wonach Grabber suchen), damit man sie nicht am Namen erkennen und überspringen kann.
- **Gefälschte App-Daten für Apps, die Sie nicht nutzen:** Browserprofile von Opera, Vivaldi, Yandex und Brave (echte SQLite-Datenbanken mit gespeicherten Logins und Cookies), MetaMask-, Exodus-, Electrum- und Atomic-Wallets, Telegram-Sitzungen, Discord-Tokens, FileZilla-Server und AWS-Schlüssel. Kein legitimes Programm liest diese, wenn die App nicht installiert ist, also ist das Signal sauber. VexWard prüft, was Sie tatsächlich installiert haben, und fälscht für diese Apps nie Daten. Installieren Sie eine davon später, bemerkt VexWard das, nimmt diesen Köder zurück und sagt es Ihnen. Dafür muss es die echte App sein, signiert von ihrem Herausgeber, in ihrem Installationsordner; eine Datei, die nur so aussieht wie die echte App, wird stattdessen gemeldet.
- **Ein gefälschtes Profil in den Browsern, die Sie nutzen:** ein Ordner `Profile 23` (oder ähnlich) neben Ihren echten Profilen in Chrome, Edge und Brave, mit gespeicherten Logins und Cookies. Datendiebe nehmen jeden Profilordner mit; der Browser selbst öffnet nur die, die er kennt, und rührt diesen also nie an. Zu prüfen, ob der Browser installiert ist, hilft einem Datendieb nicht, ihm auszuweichen. Ebenso wenig, seinen Code im echten Browser laufen zu lassen, um die Cookie-Verschlüsselung des Browsers zu umgehen: Unter Windows gilt ein Browser, der das gefälschte Profil öffnet und angehalten, versteckt, ohne Fenster auf Ihrem Bildschirm oder von einem Programm gestartet wurde, dem VexWard nicht vertrauen würde, als Wegwerfkopie eines Datendiebs. Er wird als Ganzes eingefroren, zusammen mit dem, was ihn gestartet hat. Ist es das Browserfenster, das Sie gerade benutzen, friert VexWard es nicht ein (Sie würden Ihre Arbeit verlieren): Es sperrt das Internet für jedes Fenster dieses Browsers und sagt es Ihnen, und ein Klick gibt es zurück. Das Programm, das seinen Code hineingebracht hat (es hält einen Zugang zum Speicher des Browsers), wird eingefroren und vom Netz getrennt, wenn VexWard es auch für das Lesen eines Köders stoppen würde.
- **Canary Tokens** (optional): Die gefälschten AWS-Schlüssel und ein Link in `passwords.txt` sind echte Tokens von [canarytokens.org](https://canarytokens.org). Gelangen Ihre Daten an einen Infostealer und jemand *verwendet* sie später, bekommen Sie eine E-Mail, selbst wenn Ihr PC nie online war, um es Ihnen zu melden.

VexWard erwischt Infostealer an dem, **was sie tun**, nicht daran, dass es die Datei wiedererkennt. Darum wirkt es auch bei brandneuen, für die noch kein Virenschutz eine Signatur hat.

Längere Anleitungen auf der Website des Originalprojekts (Englisch): [What is an infostealer?](https://abetterantivirus.com/what-is-an-infostealer/) · [How to check your PC for an infostealer](https://abetterantivirus.com/check-for-infostealers/) · [Canary files against infostealers](https://abetterantivirus.com/canary-files/) · [VexWard vs antivirus](https://abetterantivirus.com/vexward-vs-antivirus/)

So sieht `vexward test` im Terminal aus (das Terminal spricht Englisch):

```
> vexward test

 A harmless copy of VexWard in your Temp folder is about to read passwords.txt on the Desktop,
 exactly the way a stealer would. Nothing leaves your PC and your network isn't touched.

 ✓ Caught      critical: unsigned program running from a user-writable folder: typical of stealers
 ✓ Frozen      72 ms after it opened the bait, before it could read a byte
 ✓ Alerted     popup on your desktop, and your phone (ntfy)
 ✓ Cleaned up  the fake stealer was killed and deleted
```

## Wie es funktioniert

```
 Datendieb öffnet einen Köder
        │
        ├──► Sofort-Einfrieren: Oplock bricht sofort (~0,1 s bis eingefroren) ───┐
        │                                                                        ▼
        └──► Reserve: NTFS-Überwachungsregel ──► Sicherheitsereignis 4663 ─────► VexWard-Dienst (SYSTEM)
             (Windows liefert diese nach wenigen ms bis ~1 s)                    │
               1. Sofort-Urteil nach Pfad/Name ──────────────────────────────────┤ unsigniert + Temp/AppData/Downloads? Skript-Host?
               2. Prozessbaum einfrieren ────────────────────────────────────────┤ (auf dem Sofort-Weg schon eingefroren)
               3. Code-Signatur prüfen ──────────────────────────────────────────┤ signierte legitime App? → auftauen, nur notieren
               4. Spuren sichern, solange eingefroren ───────────────────────────┤ Befehlszeile, Eltern, Hash, Verbindungen
               5. sperren / beenden / isolieren ─────────────────────────────────┤ wie eingestellt
               6. warnen ────────────────────────────────────────────────────────┤ Desktop-Popup + Toast + Handy
               7. Auswertung, noch eingefroren ──────────────────────────────────┘ Hat es Ihre echten Daten schon?
```

- **Sofort-Einfrieren** (standardmäßig an, `vexward instant on|off`): VexWard hält auf jedem Köder einen exklusiven *Opportunistic Lock*, damit Windows ihm in dem Moment Bescheid gibt, in dem einer geöffnet wird. Ist das öffnende Programm verdächtig, friert VexWard es sofort ein, typischerweise etwa 0,1 s nach dem Öffnen (72–151 ms in der CI), statt auf das Ereignisprotokoll zu warten. Zur Sicherheit greift es nur bei gewöhnlichen Programmen ohne Adminrechte ein, die als Sie laufen (nie bei Systemprozessen oder VexWard selbst), und wenn es das öffnende Programm nicht mit Sicherheit bestimmen kann, rät es nicht.
- **Die Reserve über das Ereignisprotokoll** nutzt die Dateiüberwachung von Windows selbst (eine NTFS-Überwachungsregel auf jedem Köder, gelesen über das Sicherheitsprotokoll). Kein Kernel-Treiber, kein Scannen im Hintergrund, im Leerlauf fast keine CPU-Last. Schadsoftware, die als Sie läuft, kann die Überwachungsregeln weder sehen noch entfernen und auch die Dateien von VexWard nicht lesen, um herauszufinden, wo die Köder liegen.

<details>
<summary><b>Unter der Haube: Oplocks, nicht blockierende Öffnungen, Execute-only-Mappings und Hardlinks</b></summary>

- **Das öffnende Programm über den Oplock finden:** Öffnet ein Programm einen bewachten Köder, hält Windows es in seinem Öffnen-Aufruf an und benachrichtigt VexWard, ohne die PID zu nennen. VexWard hält fest, welche Threads in genau diesem Moment in eine Kernel-Wartestellung gegangen sind und ein paar Millisekunden später noch immer hängen, und gibt dann den Oplock frei. Das öffnende Programm wacht genau in diesem Augenblick auf; ein unschuldiger Thread, der auf etwas anderes wartet (etwa eine Pipe), hängt weiter. Genau bestimmt, nie geraten. Wachen mehrere Programme gleichzeitig auf (etwa OneDrive, das auf die Datei reagiert, die das öffnende Programm als Nächstes schreibt), prüft VexWard, welches nach der Freigabe zuerst lief: das öffnende, denn die Freigabe ist das, was es weckt. Ist das nicht eindeutig, überlässt es den Fall dem Ereignisprotokoll. (Ist ein Programm, das bereits als durchkämmend bekannt ist, unter den angehaltenen Threads, entscheidet VexWard, solange dessen Öffnen noch festgehalten wird.) Ein signiertes Programm, das nur eine Warnung ist, wird ebenfalls sofort eingefroren, aber erst gemeldet, wenn das Windows-Protokoll es nennt; tut es das trotz laufendem Protokoll binnen weniger Sekunden nicht, ist das Programm nur im falschen Moment aufgewacht und wird wieder freigegeben.
- **Nicht blockierende („Geister“-)Öffnungen:** Ein Programm kann Windows bitten, es *nicht* anzuhalten (`FILE_COMPLETE_IF_OPLOCKED`), dann hängt nie ein Thread. Das Öffnen hinterlässt trotzdem ein Handle, das VexWard abfragt (`NtQueryInformationFile`), um herauszufinden, wer den Köder neu hält, bevor über das Handle gelesen werden kann. Sich nicht anhalten lassen zu wollen, wird selbst als Umgehungsversuch gewertet (**kritisch**).
- **Execute-only-Mappings:** Ein Programm kann einen Köder nur mit Ausführungsrecht (`FILE_EXECUTE`) öffnen und ihn in den Speicher abbilden, um seine Bytes zu lesen, ohne je Leserechte anzufordern. Sowohl der Oplock-Wächter von VexWard als auch seine NTFS-Überwachungsregel werten Ausführungszugriff auf einen Köder als Lesen, also wird es auf beiden Wegen erwischt (und zusammen mit einer nicht blockierenden Öffnung auch als Umgehungsversuch gewertet).
- **Hardlinks:** Alles, was als Sie läuft, kann einen Hardlink auf einen Köder anlegen und ihn unter einem Pfad öffnen, den VexWard nie gesehen hat. Oplock und Überwachungsregel gehören zur zugrunde liegenden Datei, darum ordnet VexWard überwachte Öffnungen über die NTFS-Datei-ID zu. Wurde der Link gelöscht, bevor das Ereignis eintraf, verknüpft es ihn mit der Oplock-Öffnung, die es gerade gesehen hat. Einen Köder über einen Hardlink zu lesen, wird als Umgehungsversuch gewertet (**kritisch**).

</details>

- **Die Schwere** ergibt sich automatisch. Schadsoftware ohne Adminrechte kann nicht in `Program Files` oder `Windows` schreiben, und Infostealer sind fast immer unsignierte Programme in beschreibbaren Benutzerordnern oder missbrauchen Skript-Hosts wie PowerShell oder mshta:

  | Wer liest | Schwere |
  |---|---|
  | Alles, was innerhalb von 2 Minuten die **Daten mehrerer Apps** durchgeht (ein Durchkämmen), allein oder auf mehrere Programme verteilt | **kritisch** |
  | Alles, was einen **Trick nutzt, um ungesehen zu lesen**: einen Köder so öffnen, dass Windows nicht anhält, ein Hardlink, eine Kopie von VexWard als Tarnung | **kritisch** |
  | Ein Windows-Programm, das **eingeschleusten Code** ausführt (Code, der aus keiner Datei auf dem Laufwerk stammt) | **kritisch** |
  | Unsigniertes Programm in Temp, AppData, Downloads, Desktop … oder im Windows-Ordner | **kritisch** |
  | Signiertes Programm in einem Benutzerordner, das eine **unsignierte DLL aus dem eigenen Ordner** lädt (Sideloading) | **kritisch** |
  | PowerShell, cmd, mshta, rundll32, wscript, Windows-Werkzeuge, die eine Datei für einen kopieren oder hochladen (certutil, extrac32, certreq, scp …), und Werkzeuge, in denen sich Datendiebe verstecken (RegAsm, AppLaunch, vbc, MSBuild, more.com …) | **kritisch** |
  | Java, Python, Node …, die ein Skript oder eine `.jar` vom Desktop, aus Downloads oder Temp ausführen (ein „Spiel“, das Sie doppelgeklickt haben) | **kritisch** |
  | Java, Python, Node …, gestartet von einem **unsignierten Programm in Ihren Ordnern** (ein gefälschtes Spiel, eine Film-App oder ein Werkzeug in AppData, das sein eigenes Java mitbringt), direkt oder über cmd/PowerShell. Dieses Programm und seine anderen Kopien werden ebenfalls eingefroren | **kritisch** |
  | Der echte Browser öffnet das **gefälschte Profil in ihm** (Windows): In ihm läuft fremder Code. Angehalten gestartet, versteckt, ohne Fenster oder von einem nicht vertrauenswürdigen Programm: als Ganzes eingefroren, mit dem, was ihn gestartet hat. Der Browser, den Sie gerade nutzen: läuft weiter, sein Internet wird gesperrt, und das nicht vertrauenswürdige Programm, das einen Zugang zu seinem Speicher hält, wird eingefroren | **kritisch** |
  | Signierte App in einem Benutzerordner, Skript-Laufzeiten (Python, Node, Java), die Sie selbst starten (ein Terminal, ein Editor, der Explorer, ein signierter Launcher, die Werkzeug-Starter von pip und uv), andere Windows-Programme in Ihrer Sitzung, Lesen von Netzwerkfreigaben | **Warnung** |
  | Codex, Claude Code oder Gemini CLI, **mit npm installiert**, gestartet aus einem Terminal, in das Sie getippt haben ([Details](docs/coding-agents.md#agents-installed-with-npm)) | **Warnung**, nie eingefroren |
  | Ein **Coding-Agent**, den VexWard an der Signatur seines Herausgebers erkennt (Claude Code, die Claude-App, Codex, Cursor, VS Code, Windsurf, Antigravity, T3 Code, Zed), und die Shells und Systemwerkzeuge, die er startet ([Details](docs/coding-agents.md)) | **Info**, auf keiner Stufe eingefroren |
  | Signierte, installierte Software (Program Files), Windows-Dienste, das Vorschaufenster | **Info**: still notiert, kein Popup |
  | Defender, Windows Search, Ihre Vertrauensregeln | ignoriert |

- **Verhalten schlägt Identität.** Infostealer verstecken sich oft in einem legitimen Programm (Process Injection / Hollowing), also kann *wer* einen Köder geöffnet hat, lügen. *Was* geöffnet wurde, kann es nicht: Eine echte App rührt nur ihre eigenen Daten an, ein Datendieb greift sich in Sekunden alles, was er kennt. Ein Prozess, der Köder mehrerer verschiedener Apps liest (Ihre Passwortdateien zählen als eine; Browser, Discord, Wallets … zählen jeweils für sich), wird als Datendieb gestoppt, egal, was er zu sein behauptet: signiert, von Ihnen als vertrauenswürdig markiert oder Teil von Windows. Ausgenommen sind nur Defender, Windows Search, Programme, denen Sie ausdrücklich erlauben, alles zu lesen (etwa ein Backup-Werkzeug), und die [Coding-Agents](docs/coding-agents.md), die VexWard kennt. Liest ein Windows-Programm einen Köder, sucht VexWard außerdem in ihm nach einem ganzen Programm, das aus dem Speicher läuft und zu keiner Datei gehört: dem Fußabdruck von eingeschleustem Code.

- **Einen Köder zu zerstören, zählt wie ihn zu lesen.** Ein Programm, das einen Köder nur öffnet, um hineinzuschreiben, oder ihn löscht, braucht seinen Inhalt nicht: So gehen Ransomware und Wiper mit einer Datei um. Ein Programm, das fürs Lesen eines Köders gestoppt würde (ein unsigniertes Programm in einem beschreibbaren Benutzerordner, ein Skript-Host), wird also genauso gestoppt, wenn es ihn überschreiben oder löschen will, noch im Öffnen-Aufruf, wo das System es festhalten kann. Und ein Programm, das sich innerhalb von zwei Minuten daranmacht, Ihre *Dokumente* in zwei verschiedenen Ordnern zu überschreiben, wird als Ransomware gestoppt, egal, was es ist oder wer es signiert hat, außer der Synchronisierung des Systems selbst (OneDrive und iCloud legen Desktop und Dokumente Datei für Datei zurück). Ein legitim aussehendes Programm, das einen Köder löscht (Sie im Explorer, ein Aufräumprogramm), wird nur gemeldet und der Köder neu ausgelegt; ebenso ein Skript-Host, der einen löscht (Sie an der Eingabeaufforderung oder ein Skript von Ihnen). Ein Skript, das Ihre Dokumente in zwei Ordnern löscht, wird aber als Wiper gestoppt.
- **Reaktionen** je nach Schwere:

  | Schutzstufe | Kritisch | Warnung |
  |---|---|---|
  | Nur warnen | melden | melden |
  | **Ausgewogen** (Vorgabe) | einfrieren + Internet dieses Programms sperren | melden |
  | Streng | einfrieren + sperren + PC vom Netz trennen | einfrieren |

  Die Isolation nutzt die Windows Filtering Platform (dieselbe Technik wie „Gerät isolieren“ in Unternehmen). Sie übersteht Neustarts, damit Schadsoftware sie nicht aussitzen kann, und lässt die Handy-Benachrichtigungen von VexWard trotzdem durch. `vexward release` macht alles rückgängig.

- **Eingefroren heißt eingefroren.** Ein Datendieb ist selten nur ein Prozess, und alles, was als Sie läuft, kann einen angehaltenen Prozess wieder fortsetzen. VexWard friert das Ganze ein: den Leser und was er gestartet hat, den unsignierten Loader oder Skript-Host, der *ihn* gestartet hat, und andere laufende Kopien derselben Datei. Es hält sie in einem eingefrorenen Job-Objekt, an das nur der VexWard-Dienst herankommt, damit kein Komplize sie auftauen kann (`vexward resume` und `vexward release` bitten den Dienst darum). Die eigenen Prozesse von Windows werden nie eingefroren, geprüft an der echten Datei auf dem Laufwerk: Ein Datendieb, der sich `svchost.exe` nennt, schon.

## Im Alltag

```
vexward              Live-Übersicht
vexward test         einen Datendieb gefahrlos nachstellen und zusehen, wie er erwischt wird
vexward alerts       was Ihre Köder berührt hat (vexward alerts show <id> für alles)
vexward doctor       prüfen, ob alles scharf ist (--fix zum Reparieren)
vexward learn        mehreren eigenen Apps auf einmal vertrauen
```

Wenn etwas auslöst:

```
vexward trust <id>       gehört Ihnen: alles rückgängig machen und nicht mehr darüber warnen
vexward kill <id>        ist Schadsoftware: beenden, was die Warnung eingefroren hat (bleibt abgeschnitten, Beweise bleiben)
vexward resume <id>      unsicher: wieder laufen lassen, ohne ihm zu vertrauen
vexward release          alle Reaktionen rückgängig: Netz zurück, alles aufgetaut/freigegeben
vexward report <id>      hat es echte Daten mitgenommen? der vollständige Bericht als Seite im Browser
vexward reports          alle Berichte, neueste zuerst (Windows: Startmenü > VexWard reports)
vexward autopsy <id>     derselbe Bericht im Terminal
vexward export-ioc <id>  eine Datei mit dem schreiben, was man gefahrlos teilen kann (nichts wird hochgeladen)
```

Einrichtung:

```
vexward configure    Köder, Reaktion, Lernmodus, Handy-Benachrichtigungen, Updates, Canary Tokens ändern
vexward update       nach einer neuen Version suchen und sie installieren (--check: nur nachsehen)
vexward bait list | show <id> | add <Pfad oder Katalog-ID> | remove <id> | rename | catalog
vexward ignore list | add <Muster> [--signer X] | remove <n>
vexward instant [on|off]
vexward recorder [on|off]
vexward tray [on|off]              Windows: VexWard-Symbol neben der Uhr (an)
vexward open-at-startup [on|off]   Windows: App bei der Anmeldung öffnen (aus)
vexward phone test
vexward uninstall [--purge]
```

Die meisten Befehle verlangen Administratorrechte (eine Windows-Rückfrage): Was welchen Köder berührt hat und wo die Köder liegen, ist genau das, was ein Infostealer gern lesen würde. Darum sind die Dateien von VexWard für alles gesperrt, was nicht als Administrator läuft. Ein einfaches `vexward` geht ohne: Es zeigt, ob Sie geschützt sind und ob etwas auf Sie wartet.

**Öffnen Sie Ihre Köderdateien nicht**: Das ist ein Lesen. Nehmen Sie stattdessen `vexward bait show <id>`; das zeigt den Inhalt, ohne die Datei anzurühren. Öffnen Sie doch einen, trägt Windows ihn in *Zuletzt verwendet* ein, und Apps wie Copilot lesen ihn dann (so haben wir es herausgefunden). VexWard entfernt diese Verknüpfungen automatisch.

## Wenn es eins Ihrer Programme ist

Jede Warnung fragt, ob dieses Programm diesen Köder lesen sollte. Ein Klick auf *Gehört mir* macht alles rückgängig, was VexWard getan hat (auftauen, Internet zurückgeben), und es warnt nicht mehr davor. Liest ein Programm, das schon legitim aussieht (signierte, installierte Software, etwa Edge, das nach dem Start die Passwortliste auf Ihrem Desktop öffnet), wird gar nicht gefragt: Es wird still in `vexward alerts` notiert, ohne Popup, und Sie können ihm von dort mit `vexward trust <id>` vertrauen, wenn Sie einen sauberen Verlauf möchten. Ändert oder löscht dasselbe Programm danach einen Köder, erfahren Sie es. Vertrauen wird so eng wie möglich gefasst, damit Schadsoftware es nicht mitbenutzen kann:

- Es gilt **nur für den Köder (oder die Köder), die das Programm beim Lesen beobachtet wurde**: In eine vertrauenswürdige App eingeschleuster Code, der sich an etwas anderes macht, wird weiterhin erwischt;
- ein signiertes Programm ist an seinen Ordner **und** an seinen Code-Signatur-Herausgeber gebunden;
- ein unsigniertes Programm ist an **genau diese Datei** gebunden (ihren SHA-256), nicht an ihren Pfad, denn unter demselben Pfad kann später alles Mögliche abgelegt werden;
- ein Skript-Host oder eine Laufzeit (`python.exe`, `powershell.exe`, `java.exe` …) ist an **genau diese Befehlszeile** gebunden: Ihrem Skript zu vertrauen heißt nie, jedem Skript zu vertrauen;
- einem Windows-Programm (oder Skript-Host), das die Daten mehrerer Apps durchgegangen ist, wird nie dauerhaft vertraut, es wird nur dieses eine Mal aufgetaut;
- nichts, was einen Trick genutzt hat, um ungesehen zu lesen, wird aus einer Warnung heraus dauerhaft vertraut, und ein Trick hebt früher gewährtes Vertrauen auf. Liest eines Ihrer Backup- oder Sicherheitswerkzeuge Dateien wirklich auf diese Weise, erlauben Sie es als Administrator mit `vexward ignore add "<Pfad>" --signer <Herausgeber> --allow-tricks`.

Ist etwas **eingefroren**, fragt das Popup „Beenden?“ und erinnert daran, dass Spiele, Mods, Cheats und Cracks so etwas nie lesen müssen, statt zu fragen „Gehört es Ihnen?“ (das gecrackte Spiel haben Sie ja *wirklich* selbst gestartet). Nur signierten Programmen kann man mit einem Klick vertrauen; alles andere wird dieses eine Mal aufgetaut (`vexward trust <id>` im Terminal vertraut ihm trotzdem, gebunden an die Datei). Ein Programm, das immer wieder einen Köder berührt, ohne dass Sie antworten, meldet sich nur alle 12 Stunden per Popup, außer Skript-Hosts und allem Kritischen; der Rest landet in `vexward alerts`.

**Coding-Agents** (Claude Code, Codex, Cursor, VS Code, Windsurf, Antigravity, T3 Code, Zed, die Claude-App) lesen und durchsuchen den ganzen Tag Ihre Dateien, und die Shells und Werkzeuge, die sie starten, ebenso. VexWard erkennt sie an der Code-Signatur ihres Herausgebers (unter Linux am Paket, das sie installiert hat), nie am Namen, und notiert ihre Lesezugriffe nur still: nie ein Popup, auf keiner Stufe eingefroren, selbst wenn sie die Daten mehrerer Apps durchgehen. Dasselbe gilt für die Shell oder das `grep`, das ein Agent gestartet hat, solange nichts Unsigniertes dazwischensteht (ein Skript eines Projekts, ein `python -c`-Einzeiler, ein Programm aus Ihren Ordnern) und der Agent selbst nicht von etwas gestartet wurde, dem VexWard nicht vertraut. Codex, Claude Code und Gemini CLI, installiert mit `npm install -g`, lassen sich so nicht prüfen: Aus Ihrem Terminal gestartet, bekommen sie eine Warnung, die sie nie einfriert. [Wie das funktioniert und was es nicht abdeckt](docs/coding-agents.md) (Englisch).

**Lernmodus** (Streng und eigene Einstellungen, standardmäßig 3 Tage): Kritische Bedrohungen werden ab der ersten Minute gestoppt, während bloß verdächtige Programme nur warnen, damit Sie Ihre eigenen Apps markieren können, bevor Streng sie einfriert. Sie bekommen eine Benachrichtigung, wenn der Lernmodus endet. `vexward learn` listet alles auf, was ausgelöst hat, damit Sie mehreren auf einmal vertrauen können.

## Nach einem Fang: Hat es echte Daten mitgenommen?

Ein Köder sagt Ihnen, dass ein Datendieb da ist. Er sagt Ihnen nicht, ob dieser schon Ihren echten Browser, Ihre Wallet oder Ihre Schlüssel durchgegangen war, bevor er den Köder öffnete, und genau das müssen Sie zuerst wissen. Darum führt VexWard einen **Flugschreiber**: Er notiert still, welches Programm Ihre echten Passwörter, Cookies, Wallets, Telegram- und Discord-Sitzungen, SSH- und Cloud-Schlüssel öffnet (die echten Gegenstücke der Köder, an den Orten, die die Köder schon kennen). Er hält das im Arbeitsspeicher, warnt nie deswegen und liest es erst nach einem Fang aus.

Einen Moment nach der Warnung, während das Programm noch eingefroren ist, sieht VexWard sich die Sache an und ergänzt die Warnung um eine von drei Antworten:

- **Es hat diese echten Dinge gelesen**, mit Zeitpunkt (bezogen auf den Köder) und was jeweils zu tun ist, und zwar jetzt: sich in diesem Browser überall abmelden, das Guthaben dieser Wallet verschieben, die anderen Telegram-Sitzungen beenden, diese SSH-Schlüssel ersetzen. Dazu bekommen Sie eine zweite Benachrichtigung.
- **Kein Hinweis, dass es etwas Echtes gelesen hat**, mit dem, was VexWard seit wann beobachtet hat. Das ist, was VexWard gesehen hat, kein Beweis: Es heißt nie „es wurde nichts genommen“.
- **VexWard kann es nicht sagen**, und warum: Der Flugschreiber war aus oder startete nach dem Programm; etwas hat einen Speicher geöffnet, und VexWard konnte es diesem Programm nicht sicher zuordnen; ein Speicher wurde nicht die ganze Zeit beobachtet. Ist der einzige Grund, dass VexWard nicht lange genug zugesehen hat, und ist das Programm das echte eines Herstellers (seine Signatur und jede Bibliothek, die es ausführt, sind gültig signiert, es ist kein Skript-Host und kein Werkzeug von Windows selbst, nichts war schlimmer als eine Warnung, und nichts deutet auf einen Diebstahl hin), sagt es das und lässt die Liste der Passwörter weg, die zu ändern wären; es sagt aber, was zu tun ist, wenn Sie nie etwas von diesem Hersteller installiert haben.

**Hat etwas Ihren PC verlassen?** Dass Ihre Daten geöffnet wurden, zählt nur, wenn sie hinausgelangt sind. Darum führt VexWard unter Windows außerdem eine **Netzwerkaufzeichnung**: welche Programme etwas über das Netz senden, wohin, wann und ungefähr wie viel (und welches welches gestartet hat, damit ein Helfer, den ein Datendieb startet, als der Datendieb zählt). Wie der Flugschreiber bleibt sie im Arbeitsspeicher und warnt nie. Nach einem Fang beantwortet die Auswertung auch das:

- **Es wurde nichts gesendet**: „Es hat Ihren Discord-Login geöffnet, wurde aber eingefroren, bevor es etwas gesendet hat: Nichts hat diesen PC verlassen. Beenden Sie es; Sie müssen nichts ändern.“ Nur wenn die Aufzeichnung ab dem Moment, in dem es Ihre Daten zum ersten Mal geöffnet hat, die ganze Zeit lief, nichts verpasst hat und überhaupt kein Senden durch es oder etwas, das es gestartet hat, gesehen hat. Sie beenden es trotzdem (`vexward kill`) und löschen, was es in einem Autostart-Ordner hinterlassen hat; ein Passwort müssen Sie nicht ändern.
- **Es hat etwas gesendet**, nachdem es Ihre Daten geöffnet hatte: „Es hat Ihren Discord-Login geöffnet und sich danach mit discord.com verbunden, gehen Sie also davon aus, dass er gesendet wurde. Handeln Sie jetzt“, mit Ziel, Zeitpunkt und ungefährer Menge und was zu tun ist. Jede ausgehende Verbindung zählt, so klein sie auch ist: Ein gestohlener Login sind ein paar hundert Bytes. Was vor dem Öffnen gesendet wurde, enthält nichts davon und wird nur erwähnt („bevor es etwas von Ihnen geöffnet hat, hat es etwa 300 Bytes an ip-api.com gesendet“).
- **VexWard kann es nicht sagen**, und warum: Die Aufzeichnung lief nicht, Windows hat einige seiner Meldungen verworfen, das Programm startete vor dem Dienst von VexWard, oder ein Teil davon lief in Ihrem normal laufenden Browser (der ständig sendet). Dann lautet der Rat auf Vorsicht.

Verkehr, der auf diesem PC bleibt (Loopback, wo der gefälschte Pool der Miner-Falle lebt), zählt nie. Ein Gerät in Ihrem lokalen Netz schon: Ein Router oder ein Proxy reicht Dinge weiter. Eingefroren kann ein Programm nichts mehr senden, und VexWard hat es außerdem vom Netz abgeschnitten.

**Ist das erwischte Programm einer der Windows-eigenen Hosts** (rundll32, regsvr32, mshta, wscript/cscript, PowerShell), stammt seine Datei von Microsoft und sagt nichts aus: Entscheidend ist, was es ausführen sollte. VexWard ermittelt das aus seiner Befehlszeile so, wie Windows es tun würde (mit oder ohne Anführungszeichen, `dll,Function` oder `#ordinal`, ein Name, den Windows in seinen eigenen Ordnern oder dem Ordner sucht, in dem es lief, `shell32.dll,Control_RunDLL x.cpl`, `-sta {CLSID}`, `regsvr32 /i:`, `-File`, in die Befehlszeile geschriebener Code), und zeigt es wie das Programm selbst: „Ran this DLL: C:\…\helper.dll, function Start (not signed)“, mit seinem Fingerabdruck und woher es heruntergeladen wurde. Die Warnung geht zuerst hinaus, allein aufgrund der Befehlszeile; VexWard sucht die Datei einen Moment später und lässt das erwischte Programm diese Suche nie lenken: Etwas auf einem anderen Computer, ein Pfad, der über einen Link erreicht wird, eine Datei, die ein anderes Programm festhält, oder einer der Köder von VexWard (an der Datei selbst erkannt, unter welchem Namen auch immer) wird genannt, aber nie geöffnet, und jede Suche hat ein Zeitlimit. Solange das Programm eingefroren ist, listet VexWard außerdem die anderen Erweiterungen (DLLs) auf, die es geladen hatte und die weder von Windows noch von seinem eigenen Hersteller stammen (unsignierte zuerst, bis zu 20, benannt von Windows anhand dessen, was im Programm abgebildet ist, nicht anhand der programmeigenen Liste), und wer jedes Programm in der Kette signiert hat, die es gestartet hat („Started by: explorer.exe → avscanner.exe → rundll32.exe“). Hat eine Sicherheitsfirma das Programm, das, was es ausgeführt hat, oder das, was es gestartet hat, signiert, sagt der Bericht das klar, denn ein Virenschutz, der eine Datei scannt, kann auf diese Weise einen Köder auslösen; VexWard vertraut deswegen nichts: Sie entscheiden.

Der Bericht listet außerdem die Dateien auf, die das Programm geöffnet hat, Dateien, die während seiner Laufzeit dort aufgetaucht sind, wo Datendiebe ihre Beute zwischenlagern (und die Namen in einem Archiv, das es angelegt hat, jeweils markiert als Köder, als byte-genaue Kopie Ihrer echten Datei oder nur so benannt), und wohin es gesendet hat: seine offenen Verbindungen und jeden Telegram-Bot, Discord-Webhook oder jede Webadresse in seinem Speicher und seiner Programmdatei. Gesucht wird nur nach diesen allgemeinen Mustern, nie nach der Konfiguration einer bestimmten Datendieb-Familie.

Das Popup dazu hat die Schaltfläche **Vollständigen Bericht anzeigen**, die all das als lesbare Seite in Ihrem Browser öffnet; später listet **VexWard reports** im Startmenü (auf einem Mac oder unter Linux `sudo vexward reports`) jeden Bericht auf, neueste zuerst. Die Berichte bleiben dort, wo nur Administratoren sie lesen können, weil sie die Köderdateien von VexWard nennen: Die Seite wird Ihrem Browser einmal übergeben, nur von diesem Computer aus, unter einer Adresse mit einem zufälligen Einmal-Schlüssel, und nirgends gespeichert (drucken Sie sie aus, um sie zu behalten).

```
vexward report <id>       alles Gefundene, in Ihrem Browser (vexward autopsy <id>: im Terminal)
vexward export-ioc <id>   eine lokale Datei zum Teilen, wenn Sie möchten: der Fingerabdruck des Programms,
                      die Bot-Tokens, Webhooks und Adressen, die sicher dem Angreifer gehören, die Wallet eines Clippers.
                      Nichts von Ihnen, und nichts wird hochgeladen.
```

**Den Briefkasten des Diebs schließen.** Hat der Datendieb an einen Discord-Webhook gesendet, bietet der Bericht der App **Diesen Webhook abschalten** (`vexward ioc webhook-delete <id> <n>`): Discord erlaubt jedem, der die Adresse eines Webhooks kennt, ihn zu löschen. Eine einzige Anfrage (nichts von Ihnen darin, nur wenn Sie klicken) sorgt also dafür, dass dieser Dieb dort nichts mehr empfängt, von keinem PC, auf dem er läuft. Einen Telegram-Bot kann nur Telegram abschalten: **Diesen Bot melden** (`vexward ioc bot-report <id> <n>`) schreibt die E-Mail an die Missbrauchsstelle von Telegram, die Sie dann senden; VexWard verwendet nie den Schlüssel des Bots. Die Schritte unter „Jetzt erledigen“ im Bericht lassen sich abhaken (`vexward alerts done <id> <n>`), und **Neu auslegen** (`vexward bait replant <id>`) legt nach einem Fang wieder einen Köder mit frischen gefälschten Passwörtern aus.

Bevor irgendetwas das Programm beenden kann, wird ein **Beweisordner** gesichert, den nur Administratoren lesen können: die Befunde, eine Kopie des Programms, Kopien dessen, was es zwischengelagert hat, und eine Kopie seines Speichers. Die letzten beiden enthalten, was es gesammelt hat, möglicherweise Ihre eigenen Passwörter und Cookies; der Ordner sagt das, und `export-ioc` lässt sie weg. `vexward kill` wartet darauf. Alle Beweisordner zusammen werden auf 2 GB begrenzt: Wird es mehr, verlieren die ältesten ihre großen Teile (die Speicherkopie zuerst) und behalten ihre Befunde.

So funktioniert die Netzwerkaufzeichnung: unter **Windows** über die Ereignisablaufverfolgung von Windows selbst, ohne Treiber: eine private Trace-Sitzung (`VexWard Network Record`) mit drei Windows-Anbietern, von Windows auf die wenigen benötigten Ereignisse gefiltert: eine aufgebaute TCP-Verbindung, gesendete TCP- oder UDP-Daten (nicht empfangene, die den Großteil des Verkehrs ausmachen), ein gestarteter oder beendeter Prozess und die Antworten auf Namensauflösungen (um `discord.com` statt einer Adresse sagen zu können). Sie behält eine kleine Zusammenfassung pro Prozess (wohin, jeweils ein paar Sendeschübe, höchstens 64 Adressen), vergisst einen Prozess drei Stunden nach seinem Ende und kostet deutlich unter einem Zehntelprozent eines Prozessorkerns (gemessen beim Surfen, bei Downloads und einem Upload von 100 MB). Sie läuft, solange der Flugschreiber an ist (`vexward recorder off` stoppt beide). Unter Linux und macOS gibt es noch keine Netzwerkaufzeichnung: Die Auswertung sagt dann, dass sie nicht weiß, ob etwas hinausgelangt ist.

So beobachtet der Flugschreiber: unter **Windows** mit einer Überwachungsregel auf den Ordnern, in denen diese Dateien liegen, nur auf die Dateien direkt in jedem Ordner vererbt und nur für das Lesen von Daten (Browser ersetzen einige dieser Dateien ständig, und eine Regel auf einer Datei geht mit ihr). Ein Ordner, der mehr als 600 Öffnungen pro Stunde protokolliert, wird für einen Tag losgelassen, damit das Sicherheitsprotokoll Platz für die Köder behält. Unter **Linux** mit fanotify-Markierungen auf denselben Ordnern, die Öffnungen melden (nichts wird festgehalten). Unter **macOS** über den eslogger-Datenstrom, den die Köder schon nutzen.

## Zwischenablage-Köder (Windows)

Clipper sind Schadsoftware, die eine Krypto-Wallet-Adresse, die Sie kopieren, gegen die des Angreifers austauscht, damit eine Zahlung, die Sie einfügen, bei ihm landet. Solange niemand den PC benutzt, legt VexWard eine Wallet-Adresse in die Zwischenablage. Ein Programm, das sie austauscht, wird wie jeder Datendieb eingefroren, und Ihre Zwischenablage wird wiederhergestellt. Die Adressen sind echte, die VexWard erzeugt hat und zu denen es die Schlüssel hält (`vexward clipboard key <Adresse>`). Ein Clipper, der Adressen prüft, kann sie also nicht unterscheiden, und nichts, was an eine davon gesendet wird, geht verloren. Mit `vexward clipboard test` können Sie es einen harmlosen gefälschten Clipper versuchen lassen.

Der Willkommensrundgang der App bietet ihn an (empfohlen); das Setup allein lässt ihn aus. Ändern lässt er sich jederzeit in der App (Einstellungen › Fallen) oder mit `vexward clipboard on` bzw. `vexward clipboard off`.

## Miner-Falle (Windows)

Versteckte Krypto-Miner nutzen Ihren PC, um für jemand anderen Geld zu verdienen: Sie kommen mit gecrackten Spielen, Cheats und „kostenlosen“ Werkzeugen, verstecken sich in Windows' eigenen Programmen (`conhost.exe`, `explorer.exe`) und halten Ihren Prozessor beschäftigt. Um bezahlt zu werden, muss ein Miner einen Mining-Pool erreichen, und fast alle nutzen ein paar Dutzend öffentliche Pools (hashvault.pro, supportxmr.com, moneroocean.stream, nanopool.org, c3pool.com, 2miners.com, herominers.com, unMineable …).

Bei eingeschalteter Miner-Falle führen die Namen dieser Pools zu einem gefälschten Pool auf diesem PC. Ein Programm, das sich dort zum Minen anmeldet, hat sich verraten, egal, was es ist und wer es signiert hat: Es wird eingefroren und vom Netz abgeschnitten wie ein Datendieb an einem Köder, und die Warnung sagt, für welche Wallet es mint, welchen Pool es wollte, wie der Miner sich nennt und woher das Programm kam. Sie können die Wallet dem Pool melden, der sie sperren kann. Nichts erreicht den echten Pool, und VexWard sendet nirgendwohin etwas.

- **Wie:** Eine Namensauflösungsregel von Windows (die Name Resolution Policy Table, derselbe Mechanismus, den VPNs nutzen) schickt Abfragen nach den Namen der Pools, und nur diese, an einen kleinen Nameserver, den der Dienst von VexWard auf der Loopback-Adresse `127.97.98.97` betreibt. Er antwortet mit genau dieser Adresse, wo der gefälschte Pool auf den Ports lauscht, die Pools nutzen (443, 3333, 5555, 7777, 10128, 14444 und mehr), mit oder ohne TLS. Die Liste der Pools ist [internal/minertrap/miner-pools.txt](internal/minertrap/miner-pools.txt), eine einfache Datei, die neben `vexward.exe` installiert wird und von der signierten `SHA256SUMS.txt` abgedeckt ist (sie ist nicht ins Programm eingebaut: Virenschutzprogramme halten ein Programm, das die Namen von Mining-Pools enthält, für einen Miner).
- **Wenn Sie absichtlich minen,** schalten Sie sie aus: `vexward miners off`. Ist sie an, wird Ihr Miner wie jeder andere erwischt, und die Warnung sagt das. Solange sie an ist, öffnen sich auch die Websites der Pools nicht.
- **Was sie nicht erwischen kann:** einen Miner, der sich über die IP-Adresse mit einem Pool verbindet, mit einem privaten Pool oder Proxy oder über eigenes verschlüsseltes DNS. Dafür braucht es weiterhin Defender. Solange der Dienst nicht läuft, führen die Namen der Pools nirgendwohin.
- Mit `vexward miners test` können Sie es einen harmlosen gefälschten Miner versuchen lassen: Er löst den Namen eines echten Pools auf und meldet sich an, verbindet sich aber erst, nachdem der Name zum gefälschten Pool geführt hat. Der Willkommensrundgang der App bietet die Falle an (empfohlen, außer Sie minen selbst); das Setup allein lässt sie aus. `vexward miners on|off` ändert sie; Ausschalten oder Deinstallieren entfernt die Regel sofort.

## Gefälschtes Passwortfenster (macOS)

Mac-Datendiebe (Atomic/AMOS, Poseidon, Odyssey, Banshee …) brauchen Ihr Anmeldepasswort, um Ihren Schlüsselbund und die gespeicherten Passwörter Ihrer Browser zu öffnen. Darum fragen sie als Erstes danach: ein Fenster, das aussieht wie das des Systems („Systemeinstellungen benötigt Ihr Passwort“), gezeichnet von `osascript`, in einer Schleife, bis `dscl` meldet, dass das Passwort stimmt. Die echten Passwortfenster von macOS kommen nie von `osascript`.

VexWard sieht dieses Fenster starten, bevor es etwas gezeichnet hat, und beurteilt, was dahintersteckt. Ist es ein Programm, für das niemand bürgt (unsigniert, von einem Disk-Image, ein Skript in Downloads oder `/tmp`, Befehle, die in eine Shell geleitet werden), werden das Fenster, sein `sh` und das Programm innerhalb von Millisekunden **eingefroren und vom Internet getrennt**, und VexWard sagt Ihnen: „Gefälschtes Passwortfenster eingefroren: Geben Sie Ihr Passwort dort nicht ein“. Eine Passwortprüfung (`dscl -authonly`) oder ein Entsperren des Schlüsselbunds durch ein solches Programm wird genauso erwischt. Ein Fenster aus einem Befehl, den Sie selbst getippt haben, bekommt nur eine Warnung; installierte signierte Apps, Apples eigene und als root laufende Skripte der Geräteverwaltung (Jamf, Kandji, Mosyle) bleiben unbehelligt. Die Funktion ist immer an; Passwörter landen nie in den Protokollen von VexWard. Laborergebnisse gegen einen echten AMOS-Build und die Fälle, die sie nie auslösen: [docs/mac-password-prompt.md](docs/mac-password-prompt.md) (Englisch).

## NetShield (Windows, Linux, macOS)

NetShield sperrt schädliche Websites für jedes Programm auf dem PC, nicht nur für Browser: zunächst Schadsoftware-, Phishing- und Betrugsseiten sowie Werbung und Tracker, und, wenn Sie sie einschalten, Gerätetelemetrie, Seiten für Erwachsene, Glücksspiel, soziale Medien, Piraterieseiten und die Dienste, mit denen Programme es umgehen könnten (öffentliches verschlüsseltes DNS, kostenlose VPNs). Es ergänzt SmartScreen von Defender, das prüft, was Edge öffnet und was Sie ausführen.

- **Wie:** Jede Namensauflösung läuft über einen kleinen Resolver im Dienst von VexWard, der Namen auf den von Ihnen gewählten Listen mit „nirgendwo“ (`0.0.0.0`) beantwortet und jede andere Frage an die DNS-Server weitergibt, die Sie ohnehin nutzen. Die Listen sind die [DNS-Sperrlisten von HaGeZi](https://github.com/hagezi/dns-blocklists) (GPL-3.0), die jeder PC einmal täglich über HTTPS herunterlädt und vor der Verwendung prüft (eine Liste, die stark schrumpft oder wächst oder Windows Update oder GitHub sperren würde, wird abgelehnt, und die letzte gute Kopie bleibt). Windows Update, Aktivierung, Anmeldung, Defender, „Bin ich online?“-Prüfungen, die Updates von VexWard und die Server Ihrer Handy-Benachrichtigungen werden nie gesperrt.
- **Ihr Internet hängt nie davon ab, dass VexWard läuft.** Unter Windows führt die Namensregel Ihre eigenen DNS-Server nach denen von VexWard auf, Windows vergisst sie bei jedem Neustart, und VexWard nimmt sie heraus, bevor es stoppt; unter Linux nimmt systemd die resolved-Einstellung von VexWard heraus, sobald der Dienst stoppt, wie auch immer er gestoppt wurde; unter macOS ist die Einstellung eine vorübergehende, die macOS in dem Moment entfernt, in dem der Wächterprozess von VexWard endet, und der Wächter endet, wenn der Dienst stoppt, abstürzt oder hängt.
- **Ändern** in der App (Einstellungen › NetShield: ein Schalter pro Liste, eine Website mit einem Klick freigeben, eine Stunde pausieren) oder mit `vexward netshield on|off|lists|allow <site>|unallow <site>|pause`. Der Willkommensrundgang der App bietet es unter Windows an (Schadsoftware und Werbung angehakt); das Setup allein lässt es aus. Die Einrichtung im Terminal (Linux, macOS) fragt nach.
- **Was es nicht sieht:** einen Browser, den Sie von Hand auf sein eigenes verschlüsseltes DNS eingestellt haben, und Programme, die einen festen DNS-Server nutzen oder sich über eine Adresse verbinden. Details, Mechanismus und Messungen: [docs/netshield.md](docs/netshield.md) (Englisch).

## Ransomware-Wiederherstellung (Windows, macOS)

VexWard stoppt Ransomware, wenn sie einen Köder erreicht; was sie vorher verschlüsselt hat, kann zurückkommen. Ist die **Ransomware-Wiederherstellung** an, legt das System alle paar Stunden eine Kopie des Laufwerks zu diesem Zeitpunkt an (Windows: Volumeschattenkopien, wie sie die Systemwiederherstellung erstellt; Mac: lokale APFS-Snapshots). Nach einem Fang zeigt **Schaden rückgängig machen** im Bericht, welche Ihrer Dateien sich geändert haben, während das Programm lief, und **Diese Dateien wiederherstellen** setzt sie auf den Stand vor seinem Start zurück.

- **Aus, bis Sie sie selbst einschalten**, weil sie Speicherplatz braucht: in der App unter Einstellungen › Wiederherstellung oder mit `vexward undo on`. Nichts bietet sie an oder schaltet sie für Sie ein (weder der Willkommensrundgang noch die Einrichtung; die Karte „Neuigkeiten“ verweist nur auf die Einstellungen). Für Installationen per IT-Skript schaltet `/UNDO=1` im Setup sie ein.
- **Vorgaben:** eine Kopie alle 4 Stunden, 3 Tage aufbewahrt (auf dem Mac ein Tag, die Grenze von macOS selbst), die Kopien von VexWard höchstens 3 % des Laufwerks (Windows; wählbar 2, 3, 5 %), und keine, solange weniger als 10 % des Laufwerks frei sind. Jede Vorgabe lässt sich ändern (`vexward undo set --every 8h --keep 7d --cap 5`).
- **Nichts wird überschrieben.** Eine beschädigte Datei bleibt neben der wiederhergestellten als `name (damaged copy).ext` erhalten; eine Datei, die Sie seitdem gespeichert haben, bleibt, und die wiederhergestellte kommt daneben zurück. Dateien, die Sie geändert haben, bevor es startete oder nachdem es gestoppt wurde, bleiben, wie sie sind. Neue Dateien, die während seiner Laufzeit entstanden sind (die verschlüsselten Kopien, die Lösegeldforderung), werden Ihnen zum Löschen aufgelistet.
- **Gelöscht werden nur die eigenen Kopien von VexWard** (Wiederherstellungspunkte, Time Machine und Kopien von Backup-Programmen bleiben unberührt). Ausgeschaltet, laufen seine Kopien von selbst aus (damit, was immer sie ausschaltet, sie nicht mitnehmen kann; VexWard warnt Sie, dass sie ausgeschaltet wurde); beim Deinstallieren werden sie gelöscht. Die Grenze des Schattenkopiespeichers von Windows (geteilt mit der Systemwiederherstellung) wird nie kleiner gemacht, als sie war: VexWard erhöht sie um seine eigenen 3 %, damit seine Kopien nie Wiederherstellungspunkte verdrängen, lässt eine unbegrenzte in Ruhe, lässt sie in Ruhe, sobald ein Administrator sie ändert, und stellt sie danach wieder her.
- **Was sie nicht kann:** Ransomware, die als Administrator läuft, kann die Kopien löschen (VexWard warnt Sie, wenn seine Kopien verschwinden); Dateien, die nur in der Cloud liegen (OneDrive, iCloud), haben ihre eigene Wiederherstellung; Linux wird nicht unterstützt (die Ransomware-Regel von VexWard funktioniert dort nicht, und die meisten Linux-Laufwerke haben keine Snapshots). Details: [docs/ransomware-undo.md](docs/ransomware-undo.md) (Englisch).

```
vexward undo                       an oder aus, die Kopien, der Platz, den sie belegen
vexward undo preview <alert-id>    was eine Wiederherstellung zurückholen würde (ändert nichts)
vexward undo restore <alert-id>    die Dateien zurückholen (--path für einen Teil, --from für eine andere Kopie)
vexward undo list                  jede Kopie auf diesem Computer, die von VexWard und die des Systems
```

## Ransomware-Frühwarnung (optional)

Die anderen Köder liegen dort, wo Datendiebe suchen. Ransomware sucht nichts: Sie listet einen Ordner auf und verschlüsselt jedes Dokument darin, eins nach dem anderen. Die **Frühwarn-Dokumente** sind ein Word-Dokument, eine Tabelle, ein PDF und ein Foto, deren Namen mit `!` beginnen (`!Notes.docx`, `!IMG_0001.jpg` …, jede Installation wählt eigene), ganz oben in Dokumente, Desktop, Bilder und Downloads.

- **Unter Windows kommen sie zuerst.** NTFS hält die Einträge eines Ordners in Namensreihenfolge und gibt sie so heraus, und `!` wird vor jeder Ziffer und jedem Buchstaben einsortiert. Ein Programm, das einen dieser Ordner durchgeht, öffnet also den Köder vor jeder Ihrer Dateien darin und wird in diesem Öffnen eingefroren. Unter Linux und macOS wird ein Ordner in der eigenen (Hash-)Reihenfolge des Dateisystems aufgelistet, dort liegt der Köder also irgendwo im Ordner, nicht zuerst.
- **Sie sind echte Dateien ihres Typs** (Word, Excel und Bildbetrachter öffnen sie), denn Ransomware wählt Dateien nach der Endung aus, und manche prüft, ob eine Datei das ist, was ihr Name sagt.
- **Für VexWard sind sie Ihre Dokumente:** Ein unbekanntes Programm, das eines öffnet, wird erwischt wie eines, das die Passwortliste öffnet, und jedes Programm, das sie in zwei Ordnern umschreibt, wird als Ransomware gestoppt, signiert oder nicht (Windows und macOS).
- **Aus, außer Sie wählen sie**, weil sie das Erste sind, was Sie in diesen Ordnern sehen: `vexward bait add early-documents` (sowie `early-desktop`, `early-pictures`, `early-downloads`) oder im Katalog der App unter *Ransomware*. Lassen Sie sie dort liegen; öffnen Sie selbst eines in Word oder Fotos, wird das notiert, nicht gestoppt.

## Handy-Benachrichtigungen

ntfy (kostenlos, ohne Konto), Discord-Webhook, Pushover, Telegram (ein eigener Bot: das Token einfügen, das @BotFather Ihnen gibt, dem Bot einmal schreiben, VexWard findet den Chat) oder E-Mail (SMTP mit TLS). Ein zweiter Empfänger (ein Elternteil, ein Partner oder ein zweiter Weg zu Ihnen) kann alles bekommen, was Sie bekommen. Die Nachrichten sind in der Sprache der Popups von VexWard (der Sprache der App, sonst der Ihres Systems). Ihr Handy erfährt auch, wenn VexWard von etwas anderem als VexWard selbst (einem Update, einer Deinstallation) ausgeschaltet wird und wenn es wieder läuft; nie bei einem Herunterfahren oder Neustart. Geheimnisse werden DPAPI-verschlüsselt in einer Datei gespeichert, die nur SYSTEM und Administratoren lesen können. VexWard merkt sich die IP-Adressen des Benachrichtigungsservers, damit Warnungen auch dann hinausgehen, wenn der PC isoliert und DNS gesperrt ist.

**Prüfungen, die VexWard von selbst macht** (beide an, außer ausgeschaltet, Einstellungen › Wartung): Einmal im Monat scannt der Scanner des Systems (Microsoft Defender unter Windows, ClamAV unter Linux, falls installiert) den ganzen Computer, tagsüber und mit niedrigster Priorität (`vexward full-scan`, `vexward full-scan now`, `vexward full-scan off`); einmal pro Woche liest ein harmloser gefälschter Datendieb still einen der Köder von VexWard, um zu beweisen, dass VexWard ihn noch erwischt (`vexward self-test off`). Ihr Handy erfährt sofort, wenn der Scan etwas findet oder der Selbsttest nicht erwischt wird, und beides steht in der Wochenzusammenfassung.

Optionale **Wochenzusammenfassung** (aus, außer Sie schalten sie ein: Einstellungen › Handy-Benachrichtigungen oder `vexward phone weekly on`): eine kurze Nachricht am Sonntagabend, nur Zahlen („Ruhige Woche: 20 Köder scharf, 0 Fänge, NetShield hat 1240 unerwünschte Websites gesperrt“), nie eine Datei, ein Programm oder eine Website.

Ihr Handy bekommt, was Ihr PC Ihnen zeigt, ab der Stufe, die Sie wählen (standardmäßig verdächtig und kritisch): alles, was VexWard eingefroren, abgeschnitten oder per Popup gemeldet hat. Was der PC nur still notiert (ein signiertes, installiertes Programm wie Copilot oder Edge, das die Passwortliste liest, die es auf Ihrem Desktop sieht), bleibt in `vexward alerts` und geht nie aufs Handy, egal, was Sie gewählt haben; ebenso wenig ein Programm, zu dem Sie noch nicht geantwortet haben und das denselben Köder innerhalb von 12 Stunden erneut liest.

## Updates

Unter Windows hält sich VexWard von Anfang an automatisch aktuell (ausschalten im Willkommensrundgang oder in den Einstellungen der App, mit `vexward update auto off` oder mit `/AUTOUPDATE=0` im Setup); die Einrichtung im Terminal (Linux, macOS) fragt nach. Führen Sie `vexward update` jederzeit selbst aus.

Ist es an, fragt der Dienst etwa einmal täglich bei GitHub nach. Eine neue Version wird nur installiert, wenn:

1. die `SHA256SUMS.txt` des Releases eine gültige **ed25519-Signatur** des VexWard-Release-Schlüssels trägt (der öffentliche Schlüssel ist in VexWard eingebaut), und
2. die heruntergeladene `.exe` zu ihrem Hash in dieser signierten Liste passt.

Eine ausgetauschte Release-Datei, ein kompromittierter Spiegelserver oder ein Proxy können also keinen Code auf Ihren PC bringen. Das Update tauscht die Programmdateien aus, startet den Dienst neu und **kehrt automatisch zur alten Version zurück**, wenn die neue nicht startet. Es stuft nie zurück, ignoriert Vorabversionen (ein PC, den Sie auf den Beta-Kanal umgestellt haben, nimmt auch Betas, siehe unten) und aktualisiert nie mitten in einem Vorfall (solange etwas eingefroren oder der PC isoliert ist).

Möchten Sie neue Versionen ein paar Tage früher? Schalten Sie in der App unter Einstellungen → Updates **Neue Versionen früher erhalten (Beta)** ein oder führen Sie `vexward update channel beta` aus. Betas werden genau wie Releases signiert und geprüft, und Sie wechseln zum Release, sobald es erscheint: siehe [docs/beta.md](docs/beta.md) (Englisch).

## Ehrliche Grenzen

- **Es ist ein Stolperdraht, kein Schutzschild.** Es erwischt Infostealer, die nach Dateien suchen. Ein Datendieb, der nur Ihre echten Browserdaten nimmt und nie einen Köder berührt, löst es nicht aus. VexWard ist quelloffen, also kann ein Datendieb so geschrieben werden, dass er es kennt: Was er nicht mehr billig kann, ist erkennen, welche Dateien Köder sind (ihre Namen unterscheiden sich je Installation, die eigenen Aufzeichnungen von VexWard sind für ihn gesperrt, die gefälschten Apps halten einem Blick stand, und zu prüfen, ob ein Browser wirklich installiert ist, hilft nicht gegen ein gefälschtes Profil darin). Einer, der die Profilliste jedes Browsers liest und nur diese Profile nimmt, und sonst nichts auf dem PC, bleibt trotzdem unter dem Draht.
- **Gegen Ransomware ist es auch ein Stolperdraht, und ein später.** VexWard stoppt Ransomware, wenn sie einen Köder erreicht, nicht vorher: Was sie auf dem Weg dorthin und in der Zehntelsekunde vor dem Einfrieren verschlüsselt hat, ist weg, außer die [Ransomware-Wiederherstellung](#ransomware-wiederherstellung-windows-macos) ist an (dann kommt es aus der Kopie zurück, die vor dem Start des Programms angelegt wurde, solange nichts diese Kopie gelöscht hat: Ransomware, die als Administrator läuft, kann das). Köder liegen dort, wo Datendiebe suchen, nicht am Anfang jedes Ordners, den Ransomware durchgeht, außer Sie fügen die [Frühwarn-Dokumente](#ransomware-frühwarnung-optional) hinzu: Diese kommen nur unter Windows zuerst (anderswo liegen sie irgendwo im Ordner), und nur in den vier Ordnern, in denen sie liegen. Ransomware, die eine Datei liest, bevor sie sie umschreibt, wird als Leser erwischt; in einem Programm, dem Sie vertrauen, wird sie nur von der Zwei-Ordner-Regel erwischt, und nur dort, wo das System sagt, dass eine Öffnung zum Schreiben war (Windows und macOS, nicht Linux).
- **Tempo.** Mit Sofort-Einfrieren ist ein Datendieb etwa 0,1 s nach dem Öffnen eines Köders eingefroren (er bekommt den gefälschten Köderinhalt, nicht Ihre echten Daten). Ohne wartet VexWard auf das Ereignisprotokoll: ein paar ms bis etwa 1 s. Ein Datendieb, der jedes Stück in dem Moment hochlädt, in dem er es liest, bekommt womöglich zuerst etwas hinaus; das Einfrieren stoppt, was er noch nicht gesendet hat.
- **Ein Leser, der schon weg ist, führt nicht zu seinem Elternprozess.** VexWard friert das Programm ein, das einen kritischen Leser gestartet hat, indem es ihn ansieht, solange er noch lebt (das Sofort-Einfrieren tut das). Ein Leser, der sich beendet, bevor sein Ereignis eintrifft, auf einem PC, auf dem das Sofort-Einfrieren ihn nicht herausgreifen konnte, wird gemeldet und abgeschnitten, aber was ihn gestartet hat, bleibt unbekannt. Das Internet seiner Datei bleibt so oder so gesperrt.
- **Das Sofort-Einfrieren ist absichtlich vorsichtig.** Es überspringt Programme, die als Administrator laufen, und alles, was es nicht mit Sicherheit bestimmen kann; diese werden trotzdem über das Ereignisprotokoll erwischt, nur etwas später.
- **Code im Browser, den Sie gerade nutzen, wird nicht eingefroren.** Öffnet das Browserfenster, das Sie nutzen, das gefälschte Profil (eine Erweiterung oder ein Datendieb, der sich hineingeschleust hat), sperrt VexWard stattdessen das Internet jedes Fensters dieses Browsers, bis Sie es zurückgeben; den eingeschleusten Code kann es nicht herausnehmen (schließen Sie den Browser und öffnen Sie ihn neu). Es friert das Programm, das den Code hineingebracht hat, nur ein, solange dieses noch seinen Zugang zum Browser hält, und nur eines, das VexWard auch fürs Lesen eines Köders stoppen würde (ein signiertes wird genannt, nicht gestoppt). Ein Browser, der im Hintergrund ohne offenes Fenster läuft („im Hintergrund weiterlaufen“ von Chrome, der Startup-Boost von Edge), gilt als einer, den niemand nutzt, und wird eingefroren, wenn er das gefälschte Profil öffnet. Der Browser eines Datendiebs, der sich schon beendet hat, wenn VexWard hinsieht, wird gemeldet, ohne dass es noch etwas einzufrieren gäbe. All das gilt vorerst nur unter Windows; unter Linux und macOS ist ein Browser, der sein gefälschtes Profil öffnet, eine Warnung.
- **Schadsoftware mit Adminrechten.** Schadsoftware, die als Administrator läuft, kann den Dienst stoppen, die Überwachungsrichtlinie löschen oder Filter entfernen. VexWard warnt, wenn die Überwachung ausgeschaltet wird, kann sich aber nicht gegen einen Angreifer wehren, dem die Maschine schon gehört.
- **Wird der Dienst mitten in einem Vorfall beendet, wird beendet, was er eingefroren hat.** Ein Halt, den niemand mehr lösen kann, bliebe sonst für immer eingefroren. Das passiert nur, wenn der Dienst abstürzt oder beendet wird; Stoppen, Aktualisieren oder Neuinstallieren löst Halte ordnungsgemäß (eingefrorene Programme bleiben angehalten).
- **Einschleusen wird an seinen Folgen beurteilt, nicht beim Geschehen beobachtet.** Zu sehen, wie ein Prozess Code in einen anderen schreibt, braucht einen Kernel-Treiber oder die Signatur für geschützte Virenschutzprogramme von Microsoft, und beides hat VexWard nicht. Es erwischt eingeschleuste Datendiebe an dem, was sie lesen (Durchkämmen), und in Windows-Programmen an dem eingeschleusten Code, den sie im Speicher hinterlassen. Ein Datendieb, der in eine App eingeschleust ist, der Sie vertraut haben, und der *nur* den einen Köder liest, mit dem Sie dieser App vertraut haben, käme durch; nichts Reales funktioniert so, aber es ist möglich. Die Speicherprüfung überspringt Programme, die legitim Code erzeugen (.NET, Java, Browser), und neuere Tricks, die eingeschleusten Code als Datei auf dem Laufwerk tarnen (Module Stomping, Process Ghosting), erkennt sie nicht; die Durchkämm-Regel gilt für sie trotzdem. Die Desktop-Prozesse von Windows selbst (`explorer.exe` und ein paar andere) werden nie eingefroren, auch nicht mit eingeschleustem Code: Stattdessen wird ihr Internet gesperrt.
- **Desktop-Popups setzen voraus, dass Sie angemeldet sind.** Erkennungen werden immer protokolliert, Handy-Benachrichtigungen gehen immer hinaus, und Reaktionen geschehen so oder so.
- **Manche legitime Software liest Dateien** (Backup, Synchronisierung, Suchwerkzeuge, Edge nach dem Start). Ist es signierte, installierte Software, notiert VexWard das still und unterbricht Sie nicht; alles andere fragt nach, und ein Klick auf *Gehört mir* erledigt das. Solche Zugriffe still zu notieren, heißt auch: Ein Datendieb, der sich in einem installierten Programm versteckt, einen Köder liest und dann aufhört, erzeugt kein Popup; einer, der danach die Daten mehrerer Apps liest, schon. Ein Backup-Werkzeug, das Ihr ganzes AppData kopiert, sieht aus wie ein Durchkämmen; erlauben Sie ihm mit `vexward ignore add "<Pfad>" --signer <Herausgeber>`, alles zu lesen (oder *Gehört mir* bei der Durchkämm-Warnung, für signierte Programme).
- **Coding-Agents wird beim Lesen vertraut.** Ein bekannter Coding-Agent bei der Arbeit wird nie gestoppt (siehe [Coding-Agents](docs/coding-agents.md)), also auch nicht, was immer den Agent für sich lesen lässt: eine Prompt-Injection, ein Befehl, zu dessen Einfügen man Sie überredet, eine bösartige Erweiterung, die in VS Code oder Cursor läuft. Alles Unsignierte zwischen dem Agent und dem Lesen und alles Nicht-Vertrauenswürdige, das ihn startet, wird weiterhin wie zuvor beurteilt.
- **`~/.aws/credentials` wird von jedem AWS-SDK gelesen** (OpenCode, Claude Code, VS Code, Terraform …), darum wird ein *signiertes* Programm, das sie liest, nur protokolliert. Unsignierte Programme, Skript-Hosts und Laufzeiten lösen weiterhin aus, und die anderen Köder sind nicht betroffen.
- **Die Auswertung kann nur sagen, was VexWard sehen konnte.** Der Flugschreiber sieht, dass ein Programm eine Datei *öffnet*, nicht, was es gelesen hat. Er sieht kein Programm, das das Laufwerk unterhalb des Dateisystems liest, eine Schattenkopie liest oder sich die Daten von Ihrem Browser übergeben lässt (über dessen Debugging-Port oder hineingeschleusten Code): Das öffnende Programm ist dann der Browser. Für den Browser, den Sie gerade nutzen, gibt es gar keine Auswertung, wenn er weiterlaufen darf: Er liest den ganzen Tag Ihre echten Cookies, was wie Diebstahl aussähe. Er kennt nur die Orte in seinem Katalog; Daten, die anderswo liegen, werden nicht beobachtet. Er kann nicht für etwas bürgen, das vor seinem Start war, oder (unter Windows und Linux) für einen neuen Browser-Profilordner bis zu seiner nächsten Prüfung, innerhalb von 5 Minuten. Ein Programm, das sich schon beendet hatte, als VexWard hinsah, kann einer Öffnung nicht sicher zugeordnet werden und wird es auch nicht. Die Netzwerkaufzeichnung sieht, was das Programm und die Programme, die es gestartet hat, senden, nicht Daten, die es einem anderen, schon laufenden Programm übergeben hat (in Ihren Browser eingeschleuster Code): „Nichts hat diesen PC verlassen“ heißt, dass von ihnen nichts hinausgegangen ist. Unter Linux und macOS gibt es keine Netzwerkaufzeichnung, bekannt sind also nur die Verbindungen, die beim Einfrieren noch offen waren. Unter macOS scheitert das Lesen des Speichers eines eingefrorenen Programms bei Programmen, die mit Apples Hardened Runtime gebaut sind (die meisten Datendiebe sind es nicht).
- **Unauffällig, nicht versteckt.** Dienst und Programmordner heißen „File Access Monitor“, damit sie sich nicht Schadsoftware zu erkennen geben, die nach Honeypots sucht. Die Liste installierter Apps und das Startmenü von Windows zeigen es aber als **VexWard**, damit Sie es immer finden, und ebenso die Dateieigenschaften des Programms (siehe [Was ist famsvc.exe?](#was-ist-famsvcexe-file-access-monitor)).

## Was auf Ihrem PC verändert wird

| Was | Wo | Beim Deinstallieren rückgängig |
|---|---|---|
| Programm | `C:\Program Files\File Access Monitor` | ✓ |
| Dienst | `FileAccessMonitor`, angezeigt als „File Access Monitor“, führt `famsvc.exe` aus (eine Kopie von `vexward.exe`; LocalSystem, automatischer Start) | ✓ |
| Daten, Warnungen, Protokolle | `C:\ProgramData\FileAccessMonitor` (nur Administratoren; eine Statuszusammenfassung in `public\`) | Warnungen bleiben, außer mit `--purge` |
| Überwachungsrichtlinie | „Dateisystem überwachen: Erfolg“ | ✓ auf den vorherigen Stand zurückgesetzt |
| Flugschreiber | eine Überwachungsregel (Daten lesen, nur Dateien direkt im Ordner) auf den Ordnern mit Ihren echten Browserprofilen, Wallets und Schlüsseln; im Zustand von VexWard aufgeführt | ✓ nur diese Regel wird entfernt |
| Netzwerkaufzeichnung | eine Windows-Ablaufverfolgungssitzung namens `VexWard Network Record`, im Arbeitsspeicher, nur solange der Dienst läuft | ✓ endet mit dem Dienst |
| Beweise | `C:\ProgramData\FileAccessMonitor\evidence` (nur Administratoren): ein Ordner pro erwischtem Programm | bleiben, außer mit `--purge` |
| Köder | Ihre Ordner + gefälschte App-Ordner | ✓ (Dateien, die Sie selbst angelegt haben, bleiben) |
| Firewall-Filter | WFP-Anbieter „VexWard“ (nur während einer Reaktion) | ✓ |
| Namensregeln (Miner-Falle an) | Regeln der Name Resolution Policy Table `{ABA0A0A0-…}` unter `HKLM\SYSTEM\CurrentControlSet\Services\Dnscache\Parameters\DnsPolicyConfig`, nur für die Namen von Mining-Pools | ✓ (und mit `vexward miners off`) |
| Schattenkopien (Ransomware-Wiederherstellung an) | Volumeschattenkopien des Laufwerks mit Ihren Ordnern, die eigenen von VexWard (in seinem Zustand und seinem Journal `undo\copies.log` aufgeführt); die Grenze des Schattenkopiespeichers von Windows um die Obergrenze von VexWard angehoben (nie unter den vorherigen Wert gesenkt) | ✓ die Kopien von VexWard gelöscht; die Grenze zurückgesetzt, außer Kopien belegen den Platz jetzt (dann sagt es das) |
| Symbol neben der Uhr | `vexward-app.exe --tray`, vom Dienst als Sie gestartet, wenn Sie sich anmelden (kein Run-Schlüssel, keine geplante Aufgabe; `vexward tray off` blendet es aus) | ✓ beim Deinstallieren geschlossen |
| Installierte Apps & Startmenü | Eintrag **VexWard** in den installierten Apps und im Startmenü von Windows | ✓ |
| PATH | fügt den Programmordner hinzu | ✓ |

**Was über das Netz geht:** Handy-Benachrichtigungen, die Sie einrichten; wenn Sie zustimmen, das Anlegen von Canary Tokens (Ihre E-Mail-Adresse geht an canarytokens.org); bei automatischen Updates eine tägliche Anfrage an `api.github.com` nach dem neuesten Release; die Sperrlisten von NetShield, wenn es an ist; und, wenn sie in der Installation fehlt, die eigene Version der Pool-Liste der Miner-Falle oder der Desktop-App von VexWard, aus demselben GitHub-Release und gegen dessen Signatur geprüft. Sonst nichts, keine Telemetrie.

## Häufige Fragen

Mehr in den [FAQ](docs/FAQ.md), und wie VexWard neben Defender, anderen Sicherheitswerkzeugen und Canary Tokens passt: [Wie sich VexWard einordnet](docs/comparison.md) (beides Englisch).

### Macht VexWard meinen PC langsamer?

Nein, nicht so wie ein klassischer Virenschutz. VexWard hat keinen Kernel-Treiber, scannt Ihre Dateien nicht und prüft nicht jede Datei, die Ihre Programme öffnen. Es legt ein paar Dutzend Köderdateien aus und lässt das Betriebssystem nur diese beobachten: unter Windows mit dessen eigener Dateiüberwachung (eine NTFS-Überwachungsregel auf jedem Köder) und einem Opportunistic Lock auf jedem Köder, beides in Windows eingebaut; unter Linux mit fanotify-Markierungen; unter macOS mit Apples eslogger. Ein Programm, das nie einen Köder berührt, begegnet VexWard nie. Solange keiner berührt wird, wartet der Dienst meistens: In einem 10-minütigen Leerlauftest auf einer virtuellen Maschine mit Windows 11 brauchte er etwa 0,4 % eines Prozessorkerns und 70 MB Arbeitsspeicher, Flugschreiber und Netzwerkaufzeichnung inbegriffen. Wird ein Köder geöffnet, prüft VexWard dieses eine Programm (seine Signatur, woher es läuft), was Millisekunden dauert. Die optionale Netzwerkaufzeichnung lag beim Surfen, bei Downloads und einem Upload von 100 MB deutlich unter einem Zehntelprozent eines Prozessorkerns, und der Flugschreiber notiert nur, wer Ihre echten Browser- und Wallet-Dateien öffnet. Unter macOS meldet eslogger jede auf dem Mac geöffnete Datei, und VexWard pickt die Köder heraus, was auf einem stark beschäftigten Mac etwas mehr kostet. Die animierte 3D-Ansicht der Desktop-App braucht etwas Prozessor und Grafik, solange ihr Fenster offen ist; schließen Sie es, und VexWard schützt Sie ohne sie weiter.

### Funktioniert NetShield mit meinem VPN?

Ja: Es fragt den DNS-Server Ihres VPN, also funktionieren die eigenen Namen Ihres VPN weiter, und nichts sickert außerhalb des Tunnels durch (getestet mit WireGuard und OpenVPN unter Windows, Linux und macOS). Zwei Fälle, in denen es zur Seite tritt und das sagt: ein VPN, das das gesamte DNS selbst übernimmt (Tailscales „Override local DNS“, manche Firmen-VPNs), und, unter Windows, ein VPN-Kill-Switch, der DNS nur zum Server des VPN durchlässt; es ist zurück, sobald das VPN getrennt wird. Lassen Sie die Liste „DNS bypass“ aus, wenn Sie eine VPN-App nutzen: Sie sperrt die Websites von VPN-Anbietern. Details: [docs/netshield.md](docs/netshield.md#vpns) (Englisch).

### Was ist famsvc.exe („File Access Monitor“)?

Es ist der Hintergrunddienst von VexWard, keine Schadsoftware. `famsvc.exe` ist eine identische Kopie von `vexward.exe`, die Windows als Dienst **File Access Monitor** (`FileAccessMonitor`) ausführt, als LocalSystem, aus `C:\Program Files\File Access Monitor\famsvc.exe`. Der neutrale Name ist Absicht: Ein Datendieb, der Dienste auflistet, sieht dort kein „Antivirus“, während die installierten Apps und das Startmenü VexWard beim Namen nennen. So prüfen Sie Ihre:

- Rechtsklick darauf, **Eigenschaften → Details**: Produktname *VexWard*, ursprünglicher Dateiname `vexward.exe`, die Version und die Adresse dieses Projekts.
- `vexward doctor` nennt den Dienst und das genaue Programm, das er ausführt, und sagt es, falls das je geändert wurde.
- Die Releases sind nicht codesigniert, also vergleichen Sie den SHA-256 mit der `SHA256SUMS.txt` des Releases (die Zeile für `vexward_<version>_windows_amd64.exe` oder `arm64`): `(Get-FileHash "C:\Program Files\File Access Monitor\famsvc.exe").Hash`. Diese Liste trägt selbst die Release-Signatur von VexWard, die das Update-Programm prüft.

Unter macOS ist derselbe Dienst der launchd-Daemon `com.fileaccessmonitor.service`, der `famsvc` in `/Library/Application Support/File Access Monitor/File Access Monitor.app` ausführt (der Name, den Sie unter Festplattenvollzugriff einschalten). Unter Linux ist es die systemd-Unit `file-access-monitor.service`, die `/usr/local/lib/file-access-monitor/famsvc` ausführt. `sudo vexward doctor` zeigt beides, und `/usr/local/bin/vexward` ist ein Link auf dasselbe Programm.

## Linux und macOS (noch neu)

Unter Windows hat VexWard angefangen, und dort wird es am längsten genutzt. Sein Kernschutz läuft auch unter Linux und macOS. Jede Änderung wird unter Linux von Anfang bis Ende getestet, auf den Maschinen von GitHub; macOS wird mit jedem Release gebaut und gepackt. Beides ist neu: [Erzählen Sie uns](https://github.com/4inzOoalGown/VexWard/issues), wie es bei Ihnen läuft.

### macOS 14 oder neuer

Laden Sie **[VexWard-macOS.pkg](https://github.com/4inzOoalGown/VexWard/releases/latest/download/VexWard-macOS.pkg)** herunter (Apple Silicon und Intel) und öffnen Sie es. Es ist nicht codesigniert, deshalb sagt macOS beim ersten Mal, dass es das Paket nicht prüfen kann: Öffnen Sie *Systemeinstellungen → Datenschutz & Sicherheit*, scrollen Sie nach unten, klicken Sie neben der Meldung zu VexWard-macOS.pkg auf **Trotzdem öffnen** und öffnen Sie es erneut. Prüfen Sie zuerst seinen SHA-256 gegen `SHA256SUMS-macos.txt` (`shasum -a 256 VexWard-macOS.pkg`). Schalten Sie danach in *Systemeinstellungen → Datenschutz & Sicherheit → Festplattenvollzugriff* den **Festplattenvollzugriff** für **File Access Monitor** ein: Ohne ihn sagt macOS VexWard nicht, wer eine Datei öffnet. Weil VexWard nicht signiert ist, hält macOS ein aktualisiertes VexWard womöglich für ein anderes Programm und entzieht ihm den Festplattenvollzugriff; VexWard warnt Sie dann auf dem Desktop und auf dem Handy, und `sudo vexward doctor --fix` öffnet die Einstellung (aus- und wieder einschalten). Unter macOS 27 darf das Installationsprogramm manche Köderordner in `~/Library/Application Support` womöglich nicht anlegen; die Einrichtung lässt diese Köder dann weg, und VexWard legt sie selbst aus, sobald es Festplattenvollzugriff hat (`sudo vexward doctor` listet die, die noch warten).

- **Was funktioniert:** das Öffnen eines Köders über Apples **`eslogger`** bemerken, ein paar Millisekunden nach dem Öffnen, auch Lesen über Hardlinks und Kopien über den Finder, zurückverfolgt bis zu dem Skript, das den Finder darum gebeten hat (der Kopierhelfer des Finders wird mit diesem Skript eingefroren, und nur dann). Einfrieren mit **`pid_suspend`**, was der eigene Benutzer des Programms nicht rückgängig machen kann. Der Flugschreiber und die Auswertung (was ein erwischtes Programm schon geöffnet, zwischengelagert hatte und wohin es sendete, auch aus seinem Speicher; noch nicht, ob etwas den Mac verlassen hat, dafür braucht es die Netzwerkaufzeichnung, die Windows hat). Die Verbindungen eines eingefrorenen Programms schließen und im Modus Streng den ganzen Mac mit **`pf`** abschneiden, während die Handy-Benachrichtigungen von VexWard trotzdem hinausgehen. Programme nach ihrer **Code-Signatur** beurteilen (Apple, Developer ID, App Store) und danach, was sie gestartet hat. Desktop-Popups, Handy-Benachrichtigungen, **NetShield** (über die DNS-Einstellungen von macOS selbst, als vorübergehende Einstellung, die macOS in dem Moment verwirft, in dem der Dienst von VexWard stoppt oder hängt), ein **launchd**-Dienst, automatische Updates und `vexward uninstall [--purge]`. Synchronisiert iCloud Drive Ihren Desktop und Ihre Dokumente, fragt die Einrichtung, bevor sie dort Köder auslegt, denn diese würden auf Ihren anderen Apple-Geräten auftauchen.
- **Noch nicht:** das öffnende Programm im Öffnen anhalten, bevor es liest (dafür braucht es eine Endpoint-Security-Berechtigung von Apple, beantragt), nur einem Programm das Internet sperren (braucht eine Network-Extension-Berechtigung) und die Prüfung auf eingeschleusten Code. Geheimnisse liegen in einer Datei, die nur root lesen kann, nicht im Systemschlüsselbund.

### Linux (mit systemd)

```sh
curl -fsSL https://raw.githubusercontent.com/4inzOoalGown/VexWard/main/install.sh | sh
```

Das Skript lädt das neueste Release für Ihre Maschine, prüft, dass dessen Prüfsummenliste eine gültige Signatur des VexWard-Release-Schlüssels trägt, prüft den Download dagegen und führt die Einrichtung aus ([vorher lesen](install.sh)). Unter [Releases](https://github.com/4inzOoalGown/VexWard/releases/latest) gibt es außerdem `.deb`-, `.rpm`- und Tarball-Dateien für amd64 und arm64: eine davon installieren, dann `sudo vexward install` ausführen.

- **Was funktioniert:** Der Kernel (**fanotify**) hält ein Programm in seinem `open()` eines Köders an, bis VexWard es beurteilt hat, sodass ein Datendieb eingefroren wird, bevor er ein Byte liest; Hardlinks und umbenannte Kopien werden erkannt. Einfrieren in einer **cgroup-v2**-Gruppe, die nur root steuert, sodass der Benutzer des Programms es nicht auftauen kann. Ein eingefrorenes Programm vom Internet trennen und im Modus Streng die Maschine isolieren, mit **nftables** (die Handy-Benachrichtigungen von VexWard gehen trotzdem hinaus). Linux hat keine Code-Signaturen, darum richtet sich VexWard danach, **wer das Programm installiert hat** (ein Paket: `dpkg`, `rpm`, `pacman`, `apk`, Snap oder System-Flatpak, in Ordnern, in die nur root schreiben kann) und **was es gestartet hat**: `cat`, in Ihrem Terminal getippt, ist eine Warnung, dasselbe `cat`, von einem Skript aus einem Download gestartet, ist ein Datendieb. Desktop-Popups mit denselben Auswahlmöglichkeiten wie unter Windows, ein gelöschter oder ersetzter Köder innerhalb einer Sekunde neu ausgelegt (mit Nennung, wer es war), Vertrauen für ein geplantes Backup, gebunden an seinen genauen Befehl, ein gefälschtes Profil in Ihrem echten Firefox und Ihren Chromium-basierten Browsern, ein **systemd**-Dienst, automatische Updates und `vexward uninstall [--purge]`. Der Flugschreiber und die Auswertung wie unter Windows, mit fanotify-Ordnermarkierungen (noch ohne Netzwerkaufzeichnung: Die Auswertung kann nicht sagen, ob etwas hinausgelangt ist).
- **Noch nicht:** Geheimnisse liegen in einer Datei, die nur root lesen kann, nicht mit einem Maschinenschlüssel verschlüsselt; ohne nftables (Systeme nur mit iptables) friert VexWard weiterhin ein, kann aber das Internet nicht sperren und sagt das.
- **SELinux** (Fedora, RHEL, CentOS Stream): Die Einrichtung kennzeichnet den Programmordner von VexWard mit `bin_t`, damit systemd den Dienst als gewöhnlichen Dienst ausführt (mit einer `semanage fcontext`-Regel, wenn `semanage` installiert ist; `sudo vexward uninstall` entfernt sie). Getestet unter Fedora 45 (enforcing) sowie Ubuntu 24.04 und 26.04 (AppArmor braucht nichts). `sudo vexward doctor` zeigt die Kennzeichnung und die Domäne des Dienstes.

## Selbst bauen

```
go test ./...
go run ./scripts/winres                 # Windows-Symbole, Manifest und Dateieigenschaften (erzeugt, nicht im Git)
go build -o dist/vexward.exe ./cmd/vexward
```

Integrationstests, die Adminrechte brauchen (echte Überwachungsregeln, Sicherheitsprotokoll, WFP), laufen in der CI oder lokal aus einer Shell mit erhöhten Rechten mit `VEXWARD_INTEGRATION=1 go test ./internal/integration/`. Die CI führt außerdem bei jedem Push vollständige End-to-End-Durchläufe (Installation → gefälschte Datendiebe → einfrieren/beenden/isolieren → Deinstallation) auf echten Windows- und Linux-Maschinen aus. Siehe [CONTRIBUTING.md](CONTRIBUTING.md).

## Dank

VexWard ist kostenlos und quelloffen. Die Arbeit, auf der es aufbaut, stammt von vulnix0x4: Wenn es Ihnen nützt, können Sie den ursprünglichen Autor auf [Ko-fi](https://ko-fi.com/vulnix) oder über [GitHub Sponsors](https://github.com/sponsors/vulnix0x4) unterstützen.

## Sicherheit

Einen Weg gefunden, VexWard zu umgehen oder zu missbrauchen? Bitte melden Sie ihn vertraulich: siehe [SECURITY.md](SECURITY.md).

## Lizenz

[MIT](LICENSE): Das ursprüngliche A Better Antivirus stammt von seinen Mitwirkenden, die Änderungen in VexWard von 4inzOoalGown.
