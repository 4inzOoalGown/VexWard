<div align="center">

<sub>**English** · [Deutsch](README.de.md) · [Español](README.es.md) · [Français](README.fr.md)</sub>

# VexWard

VexWard is a free, open-source infostealer detector for Windows, macOS and Linux. It plants fake passwords, crypto wallets, Discord tokens and browser logins where stealers look, and freezes any program that opens one. Use it alongside Windows Defender.

</div>

> **Where it comes from:** VexWard is based on [A Better Antivirus](https://github.com/vulnix0x4/a-better-antivirus) by vulnix0x4 (MIT License). 4inzOoalGown took it and extended it for their own use: popups, phone alerts and reports in German and other languages, a monthly full scan, a Defender scan right after a catch, a weekly self-test, and more (see [CHANGELOG.md](CHANGELOG.md)). Anyone may use it, under the same MIT License.

<div align="center">

[![Release](https://img.shields.io/github/v/release/4inzOoalGown/VexWard?style=flat-square&color=30d158)](https://github.com/4inzOoalGown/VexWard/releases/latest)
[![Tests](https://img.shields.io/github/actions/workflow/status/4inzOoalGown/VexWard/ci.yml?branch=main&style=flat-square&label=tests)](https://github.com/4inzOoalGown/VexWard/actions/workflows/ci.yml)
[![Downloads](https://img.shields.io/github/downloads/4inzOoalGown/VexWard/total?style=flat-square&color=blue)](https://github.com/4inzOoalGown/VexWard/releases)
[![Windows | macOS | Linux](https://img.shields.io/badge/Windows%20%7C%20macOS%20%7C%20Linux-0078D6?style=flat-square)](#install)
[![License: MIT](https://img.shields.io/badge/license-MIT-lightgrey?style=flat-square)](LICENSE)

<a href="docs/demo.mp4"><img src="docs/demo.gif" alt="A real Discord token stealer, Windows Defender off: VexWard freezes it the moment it opens a bait" width="800"></a>

<sub>A real Discord token stealer with Windows Defender off. It went for a fake Discord token and was frozen 158 ms later.<br><a href="docs/demo.mp4">Watch the full video with sound (46 s)</a></sub>

</div>

Despite the name, **keep Windows Defender on.** Antivirus tries to stop malware from running; VexWard is the tripwire for when something gets past it, and that's the part antivirus is bad at. ([How VexWard compares](docs/comparison.md))

<p align="center"><img src="docs/app-frozen.webp" alt="The VexWard app after a catch: a big “Frozen.” headline, and the program that opened a fake Discord login shown as a red virus inside a block of ice, with Kill it, Unfreeze once and It's mine" width="800"></p>

VexWard comes with a desktop app on Windows, macOS and Linux. It shows your baits on a 3D map, shows each catch as it happens, and lets you kill the program, let it go once or trust it. Everything the `vexward` command does is in the app too. The original project lets you [try the app in your browser](https://abetterantivirus.com/#demo) on made-up data. On Windows a small VexWard icon by the clock shows at a glance whether you're protected and opens the app; it can be hidden, and the app can open each time you sign in ([details](docs/tray.md)).

<p align="center"><img src="docs/app-home.webp" alt="The app's home screen: Protected, 14 baits armed, shown as glowing gems on a green web" width="395">&nbsp;<img src="docs/app-report.webp" alt="The app's full report on a catch: a timeline of the two seconds that mattered, what to do now, and where the program was sending" width="395"></p>

## Install

On a Mac or Linux? See [Linux and macOS](#linux-and-macos-early).

### Installer (Windows 10/11, 64-bit)

Download **[VexWard-Setup.exe](https://github.com/4inzOoalGown/VexWard/releases/latest/download/VexWard-Setup.exe)** and double-click it. It carries both the x64 and Arm64 builds of `vexward.exe`, asks no questions, and protects the PC right away with the recommended baits, Balanced protection and automatic updates. Then the VexWard app opens: its short welcome tour offers phone alerts, the [clipper](#clipboard-bait-windows) and [miner](#miner-trap-windows) traps and [NetShield](#netshield-windows-linux-macos) (off until you turn them on; the recommended ones are ready, so it's one click each) and ends with a **safe test**. Skip it and Home says "Finish setting up" until you do. Running Setup again on an existing install updates or repairs VexWard without changing your settings.

> Releases aren't code-signed, so Windows SmartScreen warns that the publisher is unknown. Check the file's SHA-256 against `SHA256SUMS.txt` on [Releases](https://github.com/4inzOoalGown/VexWard/releases/latest) first:
> ```powershell
> (Get-FileHash .\VexWard-Setup.exe -Algorithm SHA256).Hash
> ```
> If it matches, click **More info → Run anyway**.

### PowerShell

Prefer the terminal (or want to pick every bait and response yourself)? In PowerShell:

```powershell
irm https://raw.githubusercontent.com/4inzOoalGown/VexWard/main/install.ps1 | iex
```

It downloads the latest release for your PC, checks that its checksum list carries a valid signature from VexWard's release key, checks the download against it, and installs the same way as VexWard-Setup.exe ([read the script first](install.ps1) if you like): no questions, about a minute, then the VexWard app opens with its welcome tour and the **safe test** (a harmless fake stealer reads a bait and you watch VexWard freeze it). Afterwards `vexward` works in the same PowerShell window. To pick every bait and response in the terminal instead, set `$env:VEXWARD_ARGS = 'install'` first (or run `vexward configure` later).

<p align="center"><img src="docs/setup.png" alt="The end of setup: every step ticked, then a summary card saying you're protected" width="720"></p>

<details>
<summary><b>Other ways to install (silent flags, test VMs, by hand)</b></summary>

**Silent installer** (the same as double-clicking it: recommended baits, Balanced response, automatic updates on, and the extras off unless you ask for them; a flag you give is also not asked again in the app's welcome tour):

```powershell
.\VexWard-Setup.exe /VERYSILENT /SUPPRESSMSGBOXES /NORESTART
```

Optional flags (first install only; an existing install keeps its settings):

| Flag | Meaning |
|---|---|
| `/NTFYTOPIC=my-topic` | Send phone alerts to this [ntfy](https://ntfy.sh) topic (letters, digits, `-`, `_`) |
| `/AUTOUPDATE=0` | Don't update automatically (`1`, the default, does) |
| `/CLIPPERS=1` | Detect clippers with the clipboard bait (`0` or not given: off) |
| `/MINERS=1` | Detect hidden crypto miners with the miner trap (`0` or not given: off) |
| `/UNDO=1` | Ransomware undo: keep shadow copies of the disk to restore files after a catch (`0` or not given: off) |
| `/NETSHIELD=malware,ads` | Block sites with NetShield: lists separated by commas (`malware`, `ads`, `telemetry`, `adult`, `gambling`, `social`, `piracy`, `bypass`), or `default`, `all`, `off` (not given: off) |
| `/PRESET=alert\|balanced\|strict` | Response preset (default `balanced`) |
| `/LEARNING=3` | Days of learning mode; only changes something with `strict` (default `0`) |
| `/CANARYEMAIL=me@example.com` | Create canary tokens that email this address |
| `/BAITS=id,id` | Plant specific baits instead of the recommended set (`vexward bait catalog` lists them) |
| `/LOG=setup.log` | Write Inno Setup's log, including VexWard's output (keep it private: it records your command line and user folder) |

**Test VM, no questions asked** (strict mode, no learning period):

```powershell
$env:VEXWARD_ARGS = 'install --yes --preset strict --learning 0'; irm https://raw.githubusercontent.com/4inzOoalGown/VexWard/main/install.ps1 | iex
```

**By hand:** download `vexward_<version>_windows_amd64.exe` (or `arm64`) from [Releases](https://github.com/4inzOoalGown/VexWard/releases/latest), verify its SHA-256 against `SHA256SUMS.txt`, and run it with `install`.

> Only ever paste `irm … | iex` commands from sources you trust: it's also how many infostealers get installed ("paste this to fix your PC"). This script is open, and refuses to run a download that isn't in a checksum list signed with VexWard's release key.

</details>

## Why this works

Infostealers (Lumma, RedLine, Vidar, StealC…) are the most common malware on personal PCs. They sweep your browsers, wallets, Discord and Telegram sessions, and documents, zip it all up and upload it — usually within seconds. Most **collect first and upload at the end**, and collecting means opening files in known places. VexWard puts tripwires in those exact places.

- **Fake files** where file grabbers look: a password list on the Desktop, in Documents and in your home folder, a wallet recovery phrase, 2FA backup codes, and a KeePass database. Every install names them differently (from what grabbers search for), so they can't be skipped by name.
- **Fake app data for apps you don't use:** Opera, Vivaldi, Yandex and Brave browser profiles (real SQLite databases with saved logins and cookies), MetaMask, Exodus, Electrum and Atomic wallets, Telegram sessions, Discord tokens, FileZilla servers, and AWS keys. Nothing legitimate reads these when the app isn't installed, so the signal is clean. VexWard checks what you actually have installed and never fakes data for those apps. If you install one later, VexWard notices, retires that decoy and tells you — it has to be the real thing, signed by its publisher in its install folder; a file that merely looks like the real app is reported instead.
- **A fake profile inside the browsers you do use:** a `Profile 23` (or similar) folder next to your real profiles in Chrome, Edge and Brave, with saved logins and cookies. Stealers take every profile folder; the browser itself only opens the ones it knows, so it never touches this one. Checking whether the browser is installed doesn't help a stealer dodge it. Nor does running its code inside the genuine browser to get past the browser's own cookie encryption: on Windows, a browser that opens the fake profile and was started suspended, hidden, with no window on your screen, or by a program VexWard wouldn't trust, is a stealer's throwaway copy, and it's frozen whole along with whatever started it. If it's the browser window you're actually using, VexWard doesn't freeze it (you'd lose your work): it cuts the internet of every window of that browser and tells you, and one click gives it back. The program that put its code in (it holds a way into the browser's memory) is frozen and cut off, if VexWard would stop it for reading a bait itself.
- **Canary tokens** (optional): the fake AWS keys and a link in `passwords.txt` are real [canarytokens.org](https://canarytokens.org) tokens. If an infostealer gets your data and someone *uses* them later, you get an email — even if your PC was never online to tell you.

VexWard catches infostealers by **what they do**, not by recognising the file, so it works on brand-new ones no antivirus has a signature for yet.

Longer guides on the original project's website: [What is an infostealer?](https://abetterantivirus.com/what-is-an-infostealer/) · [How to check your PC for an infostealer](https://abetterantivirus.com/check-for-infostealers/) · [Canary files against infostealers](https://abetterantivirus.com/canary-files/) · [VexWard vs antivirus](https://abetterantivirus.com/vexward-vs-antivirus/)

```
> vexward test

 A harmless copy of VexWard in your Temp folder is about to read passwords.txt on the Desktop,
 exactly the way a stealer would. Nothing leaves your PC and your network isn't touched.

 ✓ Caught      critical: unsigned program running from a user-writable folder: typical of stealers
 ✓ Frozen      72 ms after it opened the bait, before it could read a byte
 ✓ Alerted     popup on your desktop, and your phone (ntfy)
 ✓ Cleaned up  the fake stealer was killed and deleted
```

## How it works

```
 stealer opens a bait
        │
        ├──► instant freeze: oplock breaks immediately (~0.1 s to freeze) ──┐
        │                                                                    ▼
        └──► backup: NTFS audit rule ──► Security event 4663 ──► VexWard service (SYSTEM)
             (Windows delivers these in a few ms to ~1 s)                    │
               1. instant verdict from path/name ───┤ unsigned + Temp/AppData/Downloads? script host?
               2. freeze the process tree ──────────┤ (already frozen on the instant path)
               3. verify the code signature ────────┤ signed legit app? → unfreeze, just note it
               4. collect forensics while frozen ───┤ command line, parents, hash, connections
               5. block / kill / isolate ───────────┤ as configured
               6. alert ────────────────────────────┤ desktop popup + toast + phone
               7. autopsy, still frozen ────────────┘ did it already take your real data?
```

- **Instant freeze** (on by default, `vexward instant on|off`): VexWard holds an exclusive *opportunistic lock* on every bait so Windows tells it the moment one is opened. If the opener is suspicious, VexWard freezes it right away — typically ~0.1 s after the open (72–151 ms in CI) — instead of waiting for the event log. To stay safe, it only acts on ordinary non-admin programs running as you (never system processes or VexWard itself), and if it can't pinpoint the opener with certainty it doesn't guess.
- **Event-log backup** uses Windows' own file auditing (an NTFS audit rule on each bait, read through the Security event log). No kernel driver, no background scanning, next to no CPU use while idle. Malware running as you can neither see nor remove the audit rules, and can't read VexWard's files to find out where the baits are.

<details>
<summary><b>Under the hood: oplocks, non-blocking opens, execute-only mappings and hard links</b></summary>

- **Finding the opener from an oplock:** When a program opens a guarded bait, Windows pauses it inside its open call and notifies VexWard, without naming the PID. VexWard snapshots the threads that entered a kernel wait at that moment and are still stuck a few milliseconds later, then releases the oplock. The opener wakes at that exact instant; an innocent thread waiting on something else (like a pipe) stays stuck. Identified precisely, never guessed. If more than one program wakes at once (OneDrive reacting to the file the opener writes next, say), VexWard checks which one ran first after it let go: the opener, since letting go is what wakes it. If that isn't clear, it leaves it to the event log. (If a program already known to be sweeping is among the paused threads, VexWard decides while its open is still held.) A signed program that's only a warning is frozen at once too, but reported only once Windows' log names it; when the log works and doesn't within a few seconds, the program just woke at the wrong moment and is let go again.
- **Non-blocking ("ghost") opens:** A program can ask Windows *not* to pause it (`FILE_COMPLETE_IF_OPLOCKED`), so no thread is ever stuck. That open still leaves a handle behind, which VexWard queries (`NtQueryInformationFile`) to find who newly holds the bait before it can read through the handle. Refusing to be paused is itself flagged as evasion (**critical**).
- **Execute-only mappings:** A program can open a bait for execute access only (`FILE_EXECUTE`) and map it into memory to read its bytes without ever asking for read access. Both VexWard's oplock guard and its NTFS audit rule treat execute access on a bait as a read, so it's caught on both paths (and paired with a non-blocking open, it's also flagged as evasion).
- **Hard links:** Anything running as you can create a hard link to a bait and open it under a path VexWard has never seen. The oplock and audit rule belong to the underlying file, so VexWard matches audited opens by NTFS file ID — and if the link was deleted before the event arrived, correlates it with the oplock open it just saw. Reading a bait through a hard link is flagged as evasion (**critical**).

</details>

- **Severity** is automatic. Malware without admin rights can't write to `Program Files` or `Windows`, and infostealers are almost always unsigned binaries in user-writable folders or abuse script hosts like PowerShell or mshta:

  | Reader | Severity |
  |---|---|
  | Anything that goes through **several apps' data** within 2 minutes (a sweep), alone or split over several programs | **critical** |
  | Anything using a **trick to read unseen**: opening a bait so Windows doesn't pause it, a hard link, a copy of VexWard as a disguise | **critical** |
  | A Windows program running **injected code** (code that isn't from any file on disk) | **critical** |
  | Unsigned program in Temp, AppData, Downloads, Desktop… or inside the Windows folder | **critical** |
  | Signed program in a user folder running an **unsigned DLL from its own folder** (sideloading) | **critical** |
  | PowerShell, cmd, mshta, rundll32, wscript, Windows tools that copy or upload a file for you (certutil, extrac32, certreq, scp…), and tools stealers hide in (RegAsm, AppLaunch, vbc, MSBuild, more.com…) | **critical** |
  | Java, Python, Node… running a script or `.jar` from your Desktop, Downloads or Temp (a "game" you double-clicked) | **critical** |
  | Java, Python, Node… started by an **unsigned program in your folders** (a fake game, movie app or tool in AppData that brings its own Java), directly or through cmd/PowerShell. That program and its other copies are frozen too | **critical** |
  | The genuine browser opening the **fake profile inside it** (Windows): code is running inside it. Started suspended, hidden, with no window, or by an untrusted program: frozen whole, with what started it. The browser you're using: left running, its internet cut, and the untrusted program holding a way into its memory frozen | **critical** |
  | Signed app in a user folder, scripting runtimes (Python, Node, Java) you start yourself (a terminal, an editor, Explorer, a signed launcher, pip's and uv's tool launchers), other Windows programs in your session, network share reads | **warn** |
  | Codex, Claude Code or Gemini CLI **installed with npm**, started from a terminal you typed into ([details](docs/coding-agents.md#agents-installed-with-npm)) | **warn**, never frozen |
  | A **coding agent** VexWard knows by its publisher's signature (Claude Code, the Claude app, Codex, Cursor, VS Code, Windsurf, Antigravity, T3 Code, Zed), and the shells and system tools it runs ([details](docs/coding-agents.md)) | **info**, never frozen at any level |
  | Signed, installed software (Program Files), Windows services, the preview pane | **info**: noted quietly, no popup |
  | Defender, Windows Search, your trust rules | ignored |

- **Behaviour beats identity.** Infostealers often hide inside a legitimate program (process injection / hollowing), so *who* opened a bait can lie. *What* it opened can't: a real app only touches its own data, while a stealer grabs everything it knows in seconds. A process that reads several different apps' baits (your password files count as one; browsers, Discord, wallets… each count on their own) is stopped as a stealer whatever it claims to be — signed, trusted by you, or part of Windows. Only Defender, Windows Search, programs you explicitly allow to read everything (such as a backup tool) and the [coding agents](docs/coding-agents.md) VexWard knows are exempt. When a Windows program reads a bait, VexWard also looks inside it for a whole program running from memory that isn't backed by any file, the footprint of injected code.

- **Destroying a bait counts like reading one.** A program that opens a bait only to write to it, or deletes it, has no use for what's in it: that's what ransomware and wipers do to a file. So one that would be stopped for reading a bait (an unsigned program in a user-writable folder, a script host) is stopped the same way for going to overwrite or delete it, inside the open where the system can hold it there. And a program that goes to overwrite your *documents* in two different folders within two minutes is stopped as ransomware whatever it is or is signed by, except the system's own sync (OneDrive and iCloud put your Desktop and Documents back file by file). A program that looks legitimate deleting one bait (you in Explorer, a cleaner) is only reported, and the bait put back; so is a script host deleting one (you at a prompt, or a script of yours), but a script that deletes your documents in two folders is stopped as a wiper.
- **Responses** per severity:

  | Preset | Critical | Warn |
  |---|---|---|
  | Alert only | notify | notify |
  | **Balanced** (default) | freeze + block that program's internet | notify |
  | Strict | freeze + block + isolate the PC | freeze |

  Isolation uses the Windows Filtering Platform (the same engine enterprise "isolate device" uses). It survives reboots so malware can't wait it out, and still lets VexWard's own phone alerts through. `vexward release` undoes everything.

- **Frozen means frozen.** A stealer is rarely one process, and anything running as you can un-suspend a suspended process. VexWard freezes the whole thing — the reader and what it started, the unsigned loader or script host that started *it*, and other running copies of the same file — and holds them in a frozen job object that only the VexWard service can reach, so no accomplice can thaw them (`vexward resume` and `vexward release` ask the service to). Windows' own processes are never frozen, checked by the real file on disk: a stealer that calls itself `svchost.exe` is.

## Everyday use

```
vexward              live dashboard
vexward test         simulate a stealer safely and watch it get caught
vexward alerts       what touched your baits (vexward alerts show <id> for everything)
vexward doctor       check everything is armed (--fix to repair)
vexward learn        trust several of your own apps at once
```

When something trips:

```
vexward trust <id>       it's yours: undo everything and stop alerting about it
vexward kill <id>        it's malware: end what the alert froze (it stays cut off; the evidence is kept)
vexward resume <id>      not sure: let it run again, without trusting it
vexward release          undo all responses: network back, everything unfrozen/unblocked
vexward report <id>      did it take your real data? the full report, as a page in your web browser
vexward reports          every report, newest first (Windows: Start menu > VexWard reports)
vexward autopsy <id>     the same report in the terminal
vexward export-ioc <id>  write a file of what's safe to share about it (nothing is uploaded)
```

Setup:

```
vexward configure    change baits, response, learning mode, phone alerts, updates, canary tokens
vexward update       check for a new version and install it (--check to only look)
vexward bait list | show <id> | add <path or catalog id> | remove <id> | rename | catalog
vexward ignore list | add <pattern> [--signer X] | remove <n>
vexward instant [on|off]
vexward recorder [on|off]
vexward tray [on|off]              Windows: VexWard's icon by the clock (on)
vexward open-at-startup [on|off]   Windows: open the app as you sign in (off)
vexward phone test
vexward uninstall [--purge]
```

Most commands ask for administrator rights (a Windows prompt): what touched which bait, and where the baits are, is exactly what an infostealer would like to read, so VexWard's files are closed to everything not running as admin. Plain `vexward` works without: it shows whether you're protected and whether anything is waiting for you.

**Don't open your bait files**: that's a read. Use `vexward bait show <id>` instead; it prints the content without touching the file. If you do open one, Windows adds it to *Recent files*, and apps like Copilot then read it (that's how we found out). VexWard removes those shortcuts automatically.

## When it's one of your apps

Every alert asks whether that program should be reading that bait. One click on *It's mine* undoes anything VexWard did (unfreezes it, restores its internet) and stops alerting on it. A read by a program that already looks legitimate (signed, installed software, like Edge opening the password list on your Desktop after it starts) doesn't ask at all: it's noted quietly in `vexward alerts`, with no popup, and you can trust it from there with `vexward trust <id>` if you like a clean history. Should that same program go on to change or delete a bait, you hear about it. Trust is kept as narrow as possible so malware can't reuse it:

- it covers **only the bait(s) the program was seen reading**: code injected into a trusted app that goes after anything else is still caught;
- a signed program is pinned to its folder **and** its code-signing publisher;
- an unsigned program is pinned to **that exact file** (its SHA-256), not its path, since anything can be dropped at the same path later;
- a script host or runtime (`python.exe`, `powershell.exe`, `java.exe`…) is pinned to **the exact command line**: trusting your script never trusts every script;
- a Windows program (or script host) that went through several apps' data is never trusted permanently, only unfrozen that once;
- nothing that used a trick to read unseen is trusted permanently from an alert, and a trick overrides trust you gave earlier. If a backup or security tool of yours really reads files that way, allow it as administrator with `vexward ignore add "<path>" --signer <publisher> --allow-tricks`.

When something is **frozen**, the popup asks "Kill it?" and reminds you that games, mods, cheats and cracks never need to read this, rather than asking "is it yours?" (you *did* start that cracked game yourself). Only signed programs can be trusted in one click; anything else is unfrozen that once (`vexward trust <id>` in a terminal still trusts it, pinned to the file). A program that keeps touching a bait without you answering only pops up once every 12 hours, except script hosts and anything critical; the rest goes to `vexward alerts`.

**Coding agents** (Claude Code, Codex, Cursor, VS Code, Windsurf, Antigravity, T3 Code, Zed, the Claude app) read and search your files all day, and so do the shells and tools they start. VexWard recognizes them by their publisher's code signature (on Linux, by the package that installed them), never by name, and only notes their reads quietly: never a popup, never frozen at any level, even when they go through several apps' data. The same goes for the shell or `grep` an agent started, as long as nothing unsigned stands between them (a project's script, a `python -c` one-liner, a program from your folders) and the agent itself wasn't started by something VexWard doesn't trust. Codex, Claude Code and Gemini CLI installed with `npm install -g` can't be checked that way: started from your terminal, they get a warning that never freezes them. [How it works, and what it doesn't cover](docs/coding-agents.md).

**Learning mode** (Strict and custom setups, 3 days by default): critical threats are stopped from minute one, while merely suspicious programs only alert so you can mark your own apps before Strict starts freezing them. You get a notification when learning mode ends. `vexward learn` lists everything that tripped so you can trust several at once.

## After a catch: did it take your real data?

A bait tells you a stealer is there. It doesn't tell you whether it had already been through your real browser, wallet or keys before it opened the bait, and that's the first thing you need to know. So VexWard keeps a **flight recorder**: it quietly notes which program opens your real passwords, cookies, wallets, Telegram and Discord sessions, SSH and cloud keys (the real counterparts of the baits, in the places the baits already know). It keeps that in memory, never alerts on it, and only reads it after a catch.

A moment after the alert, while the program is still frozen, VexWard looks into it and adds one of three answers to the alert:

- **It read these real things**, with when (relative to the bait) and what to do about each, now: sign out of every site in that browser, move the funds in that wallet, terminate the other Telegram sessions, replace those SSH keys. You get a second notification for this one.
- **No sign it read anything real**, with what VexWard was watching and since when. That's what VexWard saw, not proof: it's never worded as "nothing was taken".
- **VexWard can't tell**, and why: the recorder was off, or started after the program did; something opened a store and VexWard couldn't pin it on this program for certain; a store wasn't watched the whole time. When the only reason is that VexWard wasn't watching long enough, and the program is a publisher's genuine one (its signature and every library it runs are validly signed, it isn't a script host or one of Windows' own tools, nothing was worse than a warning, and nothing points to a theft), it says so and leaves out the list of passwords to change; it still says what to do if you never installed anything from that publisher.

**Did anything leave your PC?** Having opened your data only matters if it got out. So on Windows VexWard also keeps a **network record**: which programs send something over the network, where to, when and roughly how much (and which program started which, so a helper a stealer starts counts as the stealer). Like the flight recorder it stays in memory and never alerts. After a catch the autopsy answers this too:

- **Nothing was sent**: "It opened your Discord login, but it was frozen before it sent anything: nothing left this PC. End it; you don't need to change anything." Only when the record ran the whole time from the moment it first opened your data, missed nothing, and saw no send at all by it or anything it started. You still end it (`vexward kill`) and delete anything it left in a startup folder; there's no password to change.
- **It sent something** after opening your data: "It opened your Discord login and then connected to discord.com, so assume it was sent. Act on it now", with where to, when and roughly how much, and what to do. Any connection out counts, however small: a stolen login is a few hundred bytes. Sends from before it opened anything carry none of it, and are only mentioned ("before it opened anything of yours, it sent about 300 bytes to ip-api.com").
- **VexWard can't tell**, and why: the record wasn't running, Windows dropped some of its reports, the program started before VexWard's service did, or part of it ran inside your normally running browser (which sends all the time). Then the advice is the cautious one.

Traffic that stays on this PC (loopback, where the miner trap's fake pool lives) never counts. A device on your local network does: a router or a proxy passes things on. Once frozen, a program can't send anything more, and VexWard has cut it off from the network as well.

**When the caught program is one of Windows' own hosts** (rundll32, regsvr32, mshta, wscript/cscript, PowerShell), its file is Microsoft's and says nothing: what matters is what it was told to run. VexWard works that out from its command line the way Windows would (quoted or not, `dll,Function` or `#ordinal`, a name Windows looks up in its own folders or the folder it ran in, `shell32.dll,Control_RunDLL x.cpl`, `-sta {CLSID}`, `regsvr32 /i:`, `-File`, code written into the command line) and shows it like the program itself: "Ran this DLL: C:\…\helper.dll, function Start (not signed)", with its fingerprint and where it was downloaded from. The alert goes out first, from the command line alone; VexWard looks for the file a moment later and never lets the caught program steer that look: something on another computer, a path reached through a link, a file another program is holding, or one of VexWard's baits (by the file itself, under whatever name) is named but never opened, and every look has a time limit. While the program is frozen VexWard also lists the other add-ons (DLLs) it had loaded that aren't Windows' own or its own maker's (unsigned first, up to 20, named by Windows from what's mapped into the program, not by the program's own list), and who signed each program in the chain that started it ("Started by: explorer.exe → avscanner.exe → rundll32.exe"). When a security company signed the program, what it ran or what started it, the report says so plainly, since an antivirus scanning a file can trip a bait this way; VexWard trusts nothing for it: you decide.

It also lists the files the program has open, files that appeared where stealers stage what they collect while it ran (and the names inside an archive it made, each marked as a bait, a byte-for-byte copy of your real file, or merely named like one), and where it was sending: its open connections, and any Telegram bot, Discord webhook or web address in its memory and its program file. Only these generic shapes are looked for, never one stealer family's config.

The popup about it has a **Show full report** button that opens all of this as a readable page in your web browser; later, the Start menu's **VexWard reports** (on a Mac or Linux, `sudo vexward reports`) lists every report, newest first. The reports stay where only administrators can read them, because they name VexWard's bait files: the page is handed to your browser once, from this computer only, at an address with a random one-time key, and isn't saved anywhere (print it to keep it).

```
vexward report <id>       everything found, in your web browser (vexward autopsy <id>: in the terminal)
vexward export-ioc <id>   a local file to share if you want: the program's fingerprint, the bot tokens,
                      webhooks and addresses that are certainly the attacker's, a clipper's wallet.
                      Nothing of yours, and nothing is uploaded.
```

**Shut the thief's mailbox down.** When the stealer was sending to a Discord webhook, the app's report has **Shut down this webhook** (`vexward ioc webhook-delete <id> <n>`): Discord lets whoever has a webhook's address delete it, so one request (nothing of yours in it, only when you click) stops that thief receiving anything there, from every PC it's on. A Telegram bot can only be shut down by Telegram: **Report this bot** (`vexward ioc bot-report <id> <n>`) writes the email for Telegram's abuse desk for you to send; VexWard never uses the bot's key. The report's "Do these now" steps can be ticked off (`vexward alerts done <id> <n>`), and **Replant** (`vexward bait replant <id>`) plants a bait again with fresh fake passwords after a catch.

Before anything can end the program, an **evidence folder** only administrators can read is saved: the findings, a copy of the program, copies of what it staged, and a copy of its memory. Those last two hold whatever it collected, which may be your own passwords and cookies; the folder says so, and `export-ioc` leaves them out. `vexward kill` waits for it. All the evidence folders together are kept to 2 GB: when there's more, the oldest lose their big parts (the memory copy first) and keep their findings.

How the network record works: on **Windows**, from Windows' own event tracing, no driver: one private trace session (`VexWard Network Record`) with three of Windows' providers, filtered by Windows to the few events used: a TCP connection made, TCP or UDP data sent (not what's received, which is most traffic), a process started or exited, and the answers to name lookups (to say `discord.com`, not an address). It keeps a small summary per process (where to, a few bursts of sending each, at most 64 addresses), forgets a process three hours after it exits, and costs well under a tenth of a percent of one processor core (measured during browsing, downloads and a 100 MB upload). It runs while the flight recorder is on (`vexward recorder off` stops both). On Linux and macOS there's no network record yet: the autopsy says it can't tell whether anything left.

How the recorder watches: on **Windows**, an audit rule on the folders those files are in, inherited only by the files directly in each folder and only for reading data (browsers replace some of these files all the time, and a rule on a file goes with it). A folder that logs more than 600 opens in an hour is let go of for a day, so the Security log keeps room for the baits. On **Linux**, fanotify marks on the same folders, reporting opens (nothing is held). On **macOS**, the eslogger stream the baits already use.

## Clipboard bait (Windows)

Clippers are malware that swap a crypto wallet address you copy for the attacker's, so a payment you paste goes to them. While nobody is using the PC, VexWard puts a wallet address on the clipboard, and a program that swaps it is frozen like any stealer, and your clipboard put back. The addresses are real ones VexWard made and holds the keys to (`vexward clipboard key <address>`), so a clipper that checks addresses can't tell them apart and nothing sent to one is lost. `vexward clipboard test` lets a harmless fake clipper try it.

The app's welcome tour offers it (recommended); Setup alone leaves it off. Change it any time in the app (Settings › Traps) or with `vexward clipboard on` or `vexward clipboard off`.

## Miner trap (Windows)

Hidden crypto miners use your PC to make money for someone else: they come with cracked games, cheats and "free" tools, hide inside Windows' own programs (`conhost.exe`, `explorer.exe`) and keep your processor busy. To be paid, a miner has to reach a mining pool, and nearly all of them use a few dozen public pools (hashvault.pro, supportxmr.com, moneroocean.stream, nanopool.org, c3pool.com, 2miners.com, herominers.com, unMineable…).

With the miner trap on, those pools' names lead to a fake pool on this PC. A program that logs in there to mine has given itself away, whatever it is and whoever signed it: it's frozen and cut off like a stealer at a bait, and the alert says which wallet it mines for, which pool it wanted, what the miner calls itself and where the program came from. You can report the wallet to the pool, which can block it. Nothing reaches the real pool, and VexWard sends nothing anywhere.

- **How:** a Windows name-resolution rule (the Name Resolution Policy Table, the same mechanism VPNs use) sends lookups of the pools' names, and only those, to a small name server VexWard's service runs on the loopback address `127.97.98.97`. It answers with that same address, where the fake pool listens on the ports pools use (443, 3333, 5555, 7777, 10128, 14444 and more), with or without TLS. The list of pools is [internal/minertrap/miner-pools.txt](internal/minertrap/miner-pools.txt), a plain file installed next to `vexward.exe` and covered by the signed `SHA256SUMS.txt` (it isn't built into the program: antivirus engines take a program that holds mining pools' names for a miner).
- **If you mine on purpose,** turn it off: `vexward miners off`. With it on, your miner is caught like any other, and the alert says so. While it's on, the pools' websites don't open either.
- **What it can't catch:** a miner that connects to a pool by its IP address, to a private pool or proxy, or through its own encrypted DNS. Those still need Defender. While the service isn't running, the pools' names lead nowhere.
- `vexward miners test` lets a harmless fake miner try it: it looks up a real pool's name and logs in, and connects only once the name has led to the fake pool. The app's welcome tour offers the trap (recommended, unless you mine yourself); Setup alone leaves it off. `vexward miners on|off` changes it; turning it off or uninstalling removes the rule at once.

## Fake password window (macOS)

Mac stealers (Atomic/AMOS, Poseidon, Odyssey, Banshee…) need your login password to open your keychain and your browsers' saved passwords, so the first thing they do is ask for it: a window that looks like the system's own ("System Settings needs your password"), drawn by `osascript`, in a loop until `dscl` says the password is right. macOS's real password windows never come from `osascript`.

VexWard sees that window start, before it has drawn anything, and judges what's behind it. When it's a program nobody vouches for (unsigned, from a disk image, a script in Downloads or `/tmp`, commands piped into a shell), the window, its `sh` and the program are **frozen and cut off from the internet** within milliseconds, and VexWard tells you: "Fake password window frozen: don't type your password in it". A password check (`dscl -authonly`) or a keychain unlock from such a program is caught the same way. A window from a command you typed yourself gets a warning only; installed signed apps, Apple's own, and device-management scripts run as root (Jamf, Kandji, Mosyle) are left alone. It's always on; passwords are never kept in VexWard's logs. Lab results against a real AMOS build, and the cases that never trigger it: [docs/mac-password-prompt.md](docs/mac-password-prompt.md).

## NetShield (Windows, Linux, macOS)

NetShield blocks harmful sites for every program on the PC, not only browsers: malware, phishing and scam sites and ads and trackers to start with, and, if you switch them on, device telemetry, adult sites, gambling, social media, piracy sites and the services that let programs skip it (public encrypted DNS, free VPNs). It adds to Defender's SmartScreen, which checks what Edge opens and what you run.

- **How:** every name lookup goes through a small resolver in VexWard's service, which answers names on the lists you picked with "nowhere" (`0.0.0.0`) and passes every other question to the DNS servers you already use. The lists are [HaGeZi's DNS blocklists](https://github.com/hagezi/dns-blocklists) (GPL-3.0), downloaded by each PC once a day over HTTPS and checked before use (a list that shrinks or grows wildly, or would block Windows Update or GitHub, is refused and the last good copy stays). Windows Update, activation, sign-in, Defender, "am I online?" checks, VexWard's updates and your phone alerts' servers are never blocked.
- **Your internet never depends on VexWard running.** On Windows the name rule lists your own DNS servers after VexWard's, Windows forgets it at every restart, and VexWard takes it out before it stops; on Linux, systemd takes VexWard's resolved setting out whenever the service stops, however it stopped; on macOS the setting is a temporary one that macOS removes the moment VexWard's guard process ends, and the guard ends when the service stops, dies or hangs.
- **Change it** in the app (Settings › NetShield: a switch per list, unblock a site with one click, pause for an hour) or with `vexward netshield on|off|lists|allow <site>|unallow <site>|pause`. The app's welcome tour offers it on Windows (malware and ads ticked); Setup alone leaves it off. The terminal setup (Linux, macOS) asks.
- **What it can't see:** a browser set to its own encrypted DNS by hand, and programs that use a fixed DNS server or connect by address. Details, mechanism and measurements: [docs/netshield.md](docs/netshield.md).

## Ransomware undo (Windows, macOS)

VexWard stops ransomware when it reaches a bait; what it scrambled before that can come back. With **ransomware undo** on, the system keeps a point-in-time copy of your disk every few hours (Windows: Volume Shadow Copies, the kind System Restore makes; Mac: APFS local snapshots). After a catch, the report's **Undo the damage** shows which of your files changed while the program ran, and **Restore these files** puts them back as they were before it started.

- **Off until you turn it on yourself**, because it uses disk space: in the app's Settings › Undo, or `vexward undo on`. Nothing offers it or turns it on for you (not the welcome tour, not setup; the "What's new" card only points to Settings). For IT scripting installs, Setup's `/UNDO=1` turns it on.
- **Defaults:** a copy every 4 hours, kept 3 days (a Mac: a day, macOS's own limit), VexWard's copies at most 3% of the disk (Windows; choices 2, 3, 5%), and none while less than 10% of the disk is free. Each can be changed (`vexward undo set --every 8h --keep 7d --cap 5`).
- **Nothing is overwritten.** A damaged file is kept next to its restored one as `name (damaged copy).ext`; a file you saved since stays, and the restored one comes back next to it. Files you changed before it started, or after it was stopped, are left as they are. New files that appeared while it ran (the encrypted copies, the ransom note) are listed for you to delete.
- **Only VexWard's own copies are ever deleted** (System Restore points, Time Machine and backup programs' copies are left alone). Turned off, its copies age out by themselves (so whatever turns it off can't take them along, and VexWard warns you that it went off); uninstalling deletes them. Windows' shadow storage limit (shared with System Restore) is never made smaller than what you had: VexWard raises it by its own 3% so its copies never push restore points out, leaves an unlimited one alone, leaves it once an administrator changes it, and puts it back afterwards.
- **What it can't do:** ransomware running as administrator can delete the copies (VexWard alerts you if its copies vanish); files only in the cloud (OneDrive, iCloud) have their own restore; Linux isn't supported (VexWard's ransomware rule doesn't work there, and most Linux disks keep no snapshots). Details: [docs/ransomware-undo.md](docs/ransomware-undo.md).

```
vexward undo                       on or off, the copies, the room they take
vexward undo preview <alert-id>    what a restore would put back (changes nothing)
vexward undo restore <alert-id>    put the files back (--path for part of it, --from for another copy)
vexward undo list                  every copy on this computer, VexWard's and the system's
```

## Ransomware early warning (opt-in)

The other baits sit where stealers look. Ransomware doesn't look for anything: it lists a folder and encrypts every document in it, one after another. The **early-warning documents** are a Word document, a spreadsheet, a PDF and a photo whose names begin with `!` (`!Notes.docx`, `!IMG_0001.jpg`…, each install picks its own), put at the top of Documents, Desktop, Pictures and Downloads.

- **On Windows they come first.** NTFS keeps a folder's entries in name order and hands them out that way, and `!` sorts before every digit and letter, so a program going through one of these folders opens the bait before any file of yours there, and is frozen inside that open. On Linux and macOS a folder is listed in the file system's own (hash) order, so there the bait is somewhere in the folder, not first.
- **They're real files of their kind** (Word, Excel and photo viewers open them), because ransomware picks files by extension and some of it checks a file is what its name says.
- **They're your documents to VexWard:** an unknown program opening one is caught like one opening the password list, and any program rewriting them in two folders is stopped as ransomware, signed or not (Windows and macOS).
- **Off unless you choose them**, because they're the first thing you see in those folders: `vexward bait add early-documents` (and `early-desktop`, `early-pictures`, `early-downloads`), or the app's catalog under *Ransomware*. Leave them there; opening one yourself in Word or Photos is noted, not stopped.

## Phone alerts

ntfy (free, no account), Discord webhook, Pushover, Telegram (a bot of your own: paste the token @BotFather gives you, write to the bot once, VexWard finds the chat) or email (SMTP with TLS). A second recipient (a parent, a partner, or a second way to you) can get everything yours gets. They're in the language of VexWard's popups (the app's language, else your system's). Your phone also hears when VexWard is switched off by anything but VexWard itself (an update, an uninstall), and when it's back; never for a shutdown or a restart. Secrets are stored DPAPI-encrypted in a file only SYSTEM and Administrators can read. VexWard remembers the alert server's IP addresses, so alerts still get out when the PC is isolated and DNS is blocked.

**Checks VexWard does by itself** (both on unless switched off, Settings › Upkeep): once a month the system's own scanner (Microsoft Defender on Windows, ClamAV on Linux if installed) scans the whole computer, in the day and at the lowest priority (`vexward full-scan`, `vexward full-scan now`, `vexward full-scan off`); once a week a harmless fake stealer quietly reads one of VexWard's baits to prove VexWard still catches it (`vexward self-test off`). Your phone hears at once when the scan finds something or the self-test isn't caught, and both are in the weekly summary.

Optional **weekly summary** (off unless you switch it on: Settings › Phone alerts, or `vexward phone weekly on`): one short message on Sunday evening, counts only ("All quiet this week: 20 baits armed, 0 catches, NetShield blocked 1,240 unwanted sites"), never a file, a program or a site.

Your phone gets what your PC shows you, from the level you choose (suspicious and critical, by default): anything VexWard froze, cut off or popped up about. What the PC only notes quietly (a signed, installed program such as Copilot or Edge reading the password list it sees on your Desktop) stays in `vexward alerts` and never goes to the phone, whatever you chose; neither does a program you haven't answered about reading the same bait again within 12 hours.

## Updates

On Windows VexWard keeps itself up to date automatically from the start (turn it off in the app's welcome tour or Settings, with `vexward update auto off`, or with Setup's `/AUTOUPDATE=0`); the terminal setup (Linux, macOS) asks. Run `vexward update` yourself any time.

When it's on, the service checks GitHub about once a day. A new version is only installed if:

1. the release's `SHA256SUMS.txt` carries a valid **ed25519 signature** from VexWard's release key (the public key is built into VexWard), and
2. the downloaded `.exe` matches its hash in that signed list.

So a swapped release file, a compromised mirror or a proxy can't get code onto your PC. The update swaps the binaries, restarts the service, and **rolls back automatically** if the new version doesn't start. It never downgrades, ignores pre-releases (a PC you switched to the beta channel also takes betas, see below), and never updates in the middle of an incident (while something is frozen or the PC is isolated).

Want new versions a few days early? Turn on **Get new versions early (beta)** in the app's Settings → Updates, or run `vexward update channel beta`. Betas are signed and checked exactly like releases, and you move to the release when it's out: see [docs/beta.md](docs/beta.md).

## Honest limitations

- **It's a tripwire, not a shield.** It catches infostealers that go looking for files. A stealer that only grabs your real browser data and never touches a bait won't trip it. VexWard is open source, so a stealer can be written to know it: what it can't do cheaply any more is tell which files are baits (their names differ per install, VexWard's own records are closed to it, the fake apps hold up to a look, and checking that a browser is really installed doesn't help against a fake profile inside it). One that reads each browser's own list of profiles and takes only those, and nothing else on the PC, still stays under the wire.
- **Against ransomware it's a tripwire too, and a late one.** VexWard stops ransomware when it reaches a bait, not before: whatever it encrypted on the way there, and in the tenth of a second before the freeze, is gone, unless [ransomware undo](#ransomware-undo-windows-macos) is on (then it comes back from the copy taken before the program started, as long as nothing deleted that copy: ransomware running as administrator can). Baits sit where stealers look, not at the start of every folder ransomware walks, unless you add the [early-warning documents](#ransomware-early-warning-opt-in): those come first only on Windows (elsewhere they're somewhere in the folder), and only in the four folders they're in. Ransomware that reads a file before rewriting it is caught as a reader; inside a program you trust it's only caught by the two-folder rule, and only where the system says an open was for writing (Windows and macOS, not Linux).
- **Speed.** With instant freeze a stealer is frozen about 0.1 s after it opens a bait (it gets the fake bait contents, not your real data). Without it, VexWard waits for the event log: a few ms to about 1 s. A stealer that uploads each item the moment it reads it may get something out first; freezing stops whatever it hasn't sent yet.
- **A reader that's already gone can't lead to its parent.** VexWard freezes the program that started a critical reader by looking at it while it's alive (instant freeze does). A reader that exits before its event arrives, on a PC where instant freeze couldn't single it out, is reported and cut off, but whatever started it isn't known. Its file's internet stays cut either way.
- **Instant freeze is deliberately cautious.** It skips programs running as administrator and anything it can't pinpoint with certainty; those are still caught by the event-log path, just a little later.
- **Code inside the browser you're using isn't frozen.** When the browser window you're using opens the fake profile (an add-on, or a stealer that injected into it), VexWard cuts the internet of every window of that browser instead, until you give it back; it can't take the injected code out (close the browser and open it again). It freezes the program that put the code in only while that program still holds its way into the browser, and only one VexWard would stop for reading a bait (a signed one is named, not stopped). A browser running in the background with no window open (Chrome's "keep running in the background", Edge's startup boost) counts as one nobody is using, and is frozen if it opens the fake profile. A stealer's browser that has already exited when VexWard looks is reported, with nothing left to freeze. All of this is Windows only for now; on Linux and macOS the browser opening its fake profile is a warning.
- **Admin malware.** Malware running as administrator can stop the service, clear the audit policy or remove filters. VexWard alerts if auditing is switched off, but it can't defend against an attacker who already owns the machine.
- **If the service is killed mid-incident, what it froze is ended.** A hold that nobody is left to release would otherwise stay frozen for good. That only happens if the service crashes or is killed; stopping, updating or reinstalling it releases holds properly (frozen programs stay suspended).
- **Injection is judged by its results, not watched as it happens.** Seeing one process write code into another needs a kernel driver or Microsoft's protected-antivirus signing, which VexWard doesn't have. It catches injected stealers by what they read (sweeps) and, inside Windows programs, by the injected code they leave in memory. A stealer injected into an app you trusted that reads *only* the one bait you trusted that app with would get through; nothing real works that way, but it's possible. The memory check skips programs that legitimately generate code (.NET, Java, browsers), and newer tricks that disguise injected code as a file on disk (module stomping, process ghosting) aren't detected by it; the sweep rule still applies to them. Windows' own desktop processes (`explorer.exe` and a few others) are never frozen even with code injected into them: their internet is cut instead.
- **Desktop popups need you to be signed in.** Detections are always logged and phone alerts always go out, and responses happen either way.
- **Some legit software reads files** (backup, sync, search tools, Edge after it starts). If it's signed, installed software, VexWard notes it quietly and doesn't interrupt you; anything else asks, and one click on *It's mine* handles that. Noting such reads quietly also means a stealer hiding inside an installed program that reads one bait and stops there doesn't make a popup; one that goes on to read several apps' data still does. A backup tool that copies your whole AppData looks like a sweep; allow it to read everything with `vexward ignore add "<path>" --signer <publisher>` (or *It's mine* on the sweep alert, for signed programs).
- **Coding agents are trusted to read.** A known coding agent at work is never stopped (see [Coding agents](docs/coding-agents.md)), so whatever makes the agent read for it is too: a prompt injection, a command someone talks you into pasting, a malicious extension running inside VS Code or Cursor. Anything unsigned between the agent and the read, and anything untrusted that starts it, is still judged as before.
- **`~/.aws/credentials` is read by every AWS SDK** (OpenCode, Claude Code, VS Code, Terraform…), so a *signed* program reading it is only logged. Unsigned programs, script hosts and runtimes still trip it, and the other baits are unaffected.
- **The autopsy can only say what VexWard could see.** The flight recorder sees a program *open* a file, not what it read. It doesn't see a program that reads the disk underneath the file system, reads a shadow copy, or has your browser hand over its data (through its debugging port, or code injected into it): the opener is then the browser. There's no autopsy at all for the browser you're using when it's left running: it reads your real cookies all day, which would look like theft. It only knows the places in its catalog; data kept anywhere else isn't watched. It can't vouch for anything from before it started, or (on Windows and Linux) for a new browser profile folder until its next check, within 5 minutes. A program that had exited by the time VexWard looked can't be tied to an open with certainty, and isn't. The network record sees what the program and the programs it started send, not data it handed to another program that was already running (code injected into your browser): "nothing left this PC" means nothing left from them. On Linux and macOS there's no network record, so only the connections still open when it was frozen are known. On macOS, reading a frozen program's memory fails for programs built with Apple's hardened runtime (most stealers aren't).
- **Low profile, not hidden.** The service and program folder are called "File Access Monitor" so they don't advertise themselves to malware that checks for honeypots, while Windows' Installed apps list and Start menu show it as **VexWard** so you can always find it, and so do the program's file properties (see [What is famsvc.exe?](#what-is-famsvcexe-file-access-monitor)).

## What gets changed on your PC

| What | Where | Undone by uninstall |
|---|---|---|
| Program | `C:\Program Files\File Access Monitor` | ✓ |
| Service | `FileAccessMonitor`, shown as "File Access Monitor", runs `famsvc.exe` (a copy of `vexward.exe`; LocalSystem, auto-start) | ✓ |
| Data, alerts, logs | `C:\ProgramData\FileAccessMonitor` (admins only; a status summary in `public\`) | alerts kept unless `--purge` |
| Audit policy | "Audit File System: Success" | ✓ restored to what it was |
| Flight recorder | an audit rule (read data, files directly in the folder only) on the folders holding your real browser profiles, wallets and keys; listed in VexWard's state | ✓ only that rule is removed |
| Network record | a Windows event-tracing session named `VexWard Network Record`, in memory, only while the service runs | ✓ ends with the service |
| Evidence | `C:\ProgramData\FileAccessMonitor\evidence` (admins only): one folder per caught program | kept unless `--purge` |
| Baits | your folders + fake app folders | ✓ (files you made yourself are kept) |
| Firewall filters | WFP provider "VexWard" (only while responding) | ✓ |
| Name rules (miner trap on) | Name Resolution Policy Table rules `{ABA0A0A0-…}` under `HKLM\SYSTEM\CurrentControlSet\Services\Dnscache\Parameters\DnsPolicyConfig`, for mining pools' names only | ✓ (and by `vexward miners off`) |
| Shadow copies (ransomware undo on) | Volume Shadow Copies of the disk holding your folders, VexWard's own (listed in its state and its journal `undo\copies.log`); Windows' shadow storage limit raised by VexWard's cap (never lowered below what it was) | ✓ VexWard's copies deleted; the limit put back unless copies now use the room (then it says so) |
| Icon by the clock | `vexward-app.exe --tray`, started as you by the service when you sign in (no Run key, no scheduled task; `vexward tray off` hides it) | ✓ closed by uninstall |
| Installed apps & Start menu | **VexWard** entry in Windows' Installed apps and Start menu | ✓ |
| PATH | adds the program folder | ✓ |

**What goes over the network:** phone alerts you set up; if you opt in, canary token creation (your email is sent to canarytokens.org); with automatic updates on, a daily request to `api.github.com` for the latest release; NetShield's block lists, if it's on; and, when one is missing from the install, VexWard's own version of the miner trap's pool list or the desktop app, from the same GitHub release and checked against its signature. Nothing else, no telemetry.

## Common questions

More in the [FAQ](docs/FAQ.md), and how VexWard fits next to Defender, other security tools and canary tokens: [How VexWard compares](docs/comparison.md).

### Does VexWard slow down my PC?

No, not the way traditional antivirus does. VexWard has no kernel driver, doesn't scan your files and doesn't inspect every file your programs open. It puts out a few dozen bait files and lets the operating system watch just those: on Windows, its own file auditing (an NTFS audit rule on each bait) and an opportunistic lock on each bait, both built into Windows; on Linux, fanotify marks; on macOS, Apple's eslogger. A program that never touches a bait never meets VexWard. While nothing touches one, the service mostly waits: in a 10-minute idle test on a Windows 11 virtual machine it used about 0.4% of one processor core and 70 MB of memory, flight recorder and network record included. When a bait is opened, VexWard checks that one program (its signature, where it runs from), which takes milliseconds. The optional network record measured well under a tenth of a percent of one processor core during browsing, downloads and a 100 MB upload, and the flight recorder only notes who opens your real browser and wallet files. On macOS, eslogger reports every file opened on the Mac and VexWard picks out the baits, which costs a little more on a busy Mac. The desktop app's animated 3D view uses some processor and graphics while its window is open; close it and VexWard keeps protecting you without it.

### Does NetShield work with my VPN?

Yes: it asks your VPN's DNS server, so your VPN's own names keep working and nothing leaks outside the tunnel (tested with WireGuard and OpenVPN on Windows, Linux and macOS). Two cases where it steps aside and says so: a VPN that takes over all of DNS itself (Tailscale's "Override local DNS", some company VPNs), and, on Windows, a VPN kill switch that lets DNS reach only the VPN's server; it's back as soon as the VPN disconnects. Leave the "DNS bypass" list off if you use a VPN app: it blocks VPN providers' sites. Details: [docs/netshield.md](docs/netshield.md#vpns).

### What is famsvc.exe ("File Access Monitor")?

It's VexWard's background service, not malware. `famsvc.exe` is an identical copy of `vexward.exe` that Windows runs as the service **File Access Monitor** (`FileAccessMonitor`), as LocalSystem, from `C:\Program Files\File Access Monitor\famsvc.exe`. The neutral name is on purpose: a stealer listing services doesn't see "antivirus" there, while Installed apps and the Start menu show VexWard by name. To check yours:

- Right-click it, **Properties → Details**: product name *VexWard*, original file name `vexward.exe`, the version, and this project's address.
- `vexward doctor` names the service and the exact program it runs, and says so if that was ever changed.
- Releases aren't code-signed, so compare its SHA-256 with the release's `SHA256SUMS.txt` (the line for `vexward_<version>_windows_amd64.exe`, or `arm64`): `(Get-FileHash "C:\Program Files\File Access Monitor\famsvc.exe").Hash`. That list itself carries VexWard's release signature, which the updater checks.

On macOS the same service is the launchd daemon `com.fileaccessmonitor.service`, running `famsvc` inside `/Library/Application Support/File Access Monitor/File Access Monitor.app` (the name you switch on under Full Disk Access). On Linux it's the systemd unit `file-access-monitor.service`, running `/usr/local/lib/file-access-monitor/famsvc`. `sudo vexward doctor` shows both, and `/usr/local/bin/vexward` is a link to that same program.

## Linux and macOS (early)

Windows is where VexWard started and where it's been used longest. Its core protection also runs on Linux and macOS. Every change is tested end to end on Linux, on GitHub's machines; macOS is built and packed with each release. Both are new: [tell us](https://github.com/4inzOoalGown/VexWard/issues) how it goes on yours.

### macOS 14 or newer

Download **[VexWard-macOS.pkg](https://github.com/4inzOoalGown/VexWard/releases/latest/download/VexWard-macOS.pkg)** (Apple silicon and Intel) and open it. It isn't code-signed, so the first time macOS says it can't check the package: open *System Settings → Privacy & Security*, scroll down, click **Open Anyway** next to the message about VexWard-macOS.pkg, and open it again. Check its SHA-256 against `SHA256SUMS-macos.txt` first (`shasum -a 256 VexWard-macOS.pkg`). Then switch on **Full Disk Access** for **File Access Monitor** in *System Settings → Privacy & Security → Full Disk Access*: without it, macOS doesn't tell VexWard who opens a file. Because VexWard isn't signed, macOS may take an updated VexWard for a different program and stop its Full Disk Access; VexWard then warns you on the desktop and your phone, and `sudo vexward doctor --fix` opens the setting (switch it off and on again). On macOS 27 the installer may not be allowed to make some bait folders in `~/Library/Application Support`; setup then leaves those baits out, and VexWard plants them by itself once it has Full Disk Access (`sudo vexward doctor` lists the ones still waiting).

- **What works:** noticing a bait being opened through Apple's **`eslogger`**, a few milliseconds after the open, including reads through hard links and copies made through Finder, traced back to the script that asked Finder for them (Finder's copy helper is frozen with that script, and only then). Freezing with **`pid_suspend`**, which the program's own user can't undo. The flight recorder and the autopsy (what a caught program had already opened, staged and was sending to, from its memory too; not yet whether anything left the Mac, which needs the network record Windows has). Closing a frozen program's connections, and in Strict mode cutting the whole Mac off with **`pf`** while VexWard's phone alerts still get out. Judging programs by their **code signature** (Apple, Developer ID, App Store) and by what started them. Desktop popups, phone alerts, **NetShield** (through macOS's own DNS settings, as a temporary setting macOS drops the moment VexWard's service stops or hangs), a **launchd** service, automatic updates, and `vexward uninstall [--purge]`. If iCloud Drive syncs your Desktop and Documents, setup asks before planting decoys there, since they would show up on your other Apple devices.
- **Not there yet:** pausing the opener inside its open, before it reads (that needs an Endpoint Security entitlement from Apple, requested), cutting just one program's internet (needs a Network Extension entitlement), and the injected-code check. Secrets are kept in a file only root can read, not in the system keychain.

### Linux (with systemd)

```sh
curl -fsSL https://raw.githubusercontent.com/4inzOoalGown/VexWard/main/install.sh | sh
```

The script downloads the latest release for your machine, checks that its checksum list carries a valid signature from VexWard's release key, checks the download against it, and runs the setup ([read it first](install.sh)). There are also `.deb`, `.rpm` and tarball files on [Releases](https://github.com/4inzOoalGown/VexWard/releases/latest), for amd64 and arm64: install one, then run `sudo vexward install`.

- **What works:** the kernel (**fanotify**) stops a program inside its `open()` of a bait until VexWard has judged it, so a stealer is frozen before it reads a byte; hard links and renamed copies are recognised. Freezing in a **cgroup v2** group only root controls, so the program's user can't thaw it. Cutting a frozen program off the internet, and in Strict mode isolating the machine, with **nftables** (VexWard's phone alerts still get out). Linux has no code signatures, so VexWard goes by **who installed the program** (a package: `dpkg`, `rpm`, `pacman`, `apk`, snap or system flatpak, in folders only root can write) and **what started it**: `cat` typed in your terminal is a warning, the same `cat` run by a script from a download is a stealer. Desktop popups with the same choices as on Windows, a deleted or replaced bait put back within a second (naming who did it), trust for a scheduled backup pinned to its exact command, a fake profile inside your real Firefox and Chromium-based browsers, a **systemd** service, automatic updates, and `vexward uninstall [--purge]`. The flight recorder and the autopsy, as on Windows, with fanotify folder marks (not yet the network record: the autopsy can't say whether anything left).
- **Not there yet:** secrets are kept in a file only root can read, not encrypted with a machine key; without nftables (iptables-only systems) VexWard still freezes, but can't cut the internet, and says so.
- **SELinux** (Fedora, RHEL, CentOS Stream): setup labels VexWard's program folder `bin_t`, so that systemd runs the service as an ordinary service (with a `semanage fcontext` rule when `semanage` is installed; `sudo vexward uninstall` removes it). Tested on Fedora 45 (enforcing) and Ubuntu 24.04 and 26.04 (AppArmor needs nothing). `sudo vexward doctor` shows the label and the service's domain.

## Building

```
go test ./...
go run ./scripts/winres                 # Windows icons, manifest and file properties (made, not kept in git)
go build -o dist/vexward.exe ./cmd/vexward
```

Admin-only integration tests (real audit rules, Security log, WFP) run in CI, or locally from an elevated shell with `VEXWARD_INTEGRATION=1 go test ./internal/integration/`. CI also runs full end-to-end suites (install → fake stealers → freeze/kill/isolate → uninstall) on real Windows and Linux machines for every push. See [CONTRIBUTING.md](CONTRIBUTING.md).

## Credits

VexWard is free and open source. The work it is built on is vulnix0x4's: if it's useful to you, you can support the original author on [Ko-fi](https://ko-fi.com/vulnix) or through [GitHub Sponsors](https://github.com/sponsors/vulnix0x4).

## Security

Found a way to bypass or abuse VexWard? Please report it privately: see [SECURITY.md](SECURITY.md).

## License

[MIT](LICENSE): the original A Better Antivirus is by its contributors, the changes in VexWard are by 4inzOoalGown.
