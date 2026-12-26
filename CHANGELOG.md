# Changelog

## v0.12.9

**Big programs on a busy PC**

- Claude Code (over 300 MB) could be frozen and cut off from the internet as if it were unsigned when the PC was too
  busy to check its signature within 5 seconds. A program that takes that long now stays frozen while VexWard
  finishes the check (up to 30 seconds), and is judged after that. The same goes for the programs that started it.
- A program whose signature turns out to be missing or can't be checked even then is stopped exactly as before.

## v0.12.8

**No more alerts about programs that only woke at the wrong moment**

- When something touched a bait, instant freeze could take a program that happened to wake at that very moment for
  the one that opened it (OneDrive, for a wallet bait). A signed program that's only a warning is still frozen at
  once, but VexWard now waits for Windows' log to name it. When the log is working and doesn't, the program is let
  go within a few seconds, without an alert. If it reads the bait after that, it's caught as before.
- Programs that look like stealers are frozen and reported exactly as before.
- Built with Go 1.27.5, which fixes six vulnerabilities in Go's own library.

## v0.12.7

**Claude Code's short Git Bash commands**

- v0.12.6 still took Git Bash for a stealer when Claude Code's whole command was over before Windows reported the
  read. VexWard now follows its record up to Claude Code itself, and you get a warning instead.
- VexWard's record of program starts mixed up two programs when Windows gave the second one the first one's process
  number within a second. It now keeps them apart.

## v0.12.6

**Calmer reports for genuine programs**

- When a program from a known maker touches a bait (an NVIDIA tool that GIGABYTE's Control Center runs from Temp,
  for example) and VexWard can't tell what it read only because it wasn't watching long enough, the report no
  longer asks you to change all your passwords. It says it's that maker's genuine program and what to do if you
  never installed anything from them. VexWard checks that the program and every library it runs are validly
  signed; script hosts, Windows' own tools and anything with a sign of theft still get the full list.
- A step that appeared twice in a report (the two parts of Windows' Credential Manager) is listed once.

**Claude Code's Git Bash is recognized again**

- VexWard took Git's `bash.exe` for a stealer when Claude Code listed your home folder with it: Git's certificate
  has run out, so its signature no longer checks out. Git installed in Program Files now counts as Git without it,
  since only an administrator can put files there.
- Git Bash makes short-lived copies of itself that are gone before VexWard can look at them. When VexWard's record
  shows that one came from a command Claude Code was running, you get a warning instead of "Possible stealer", and
  bash keeps its internet.
- A Microsoft Defender scan that failed is no longer shown as "1 threat found".

## v0.12.5

**Instant freeze on PCs with OneDrive**

- Instant freeze finds the program that opened a bait right away more often, on PCs with OneDrive in particular.
  OneDrive (and other programs that watch for file changes) often woke at the same moment as a stealer writing
  what it read, and VexWard then left the stealer to the event log, a few seconds later. Now it checks which one
  ran first after it let go: the opener, since letting go is what wakes it. When that isn't clear, it still
  doesn't guess.

## v0.12.4

**VexWard's name everywhere, the program files too**

- The program files are called VexWard as well: `vexward.exe` and `vexward-app.exe` on Windows, `vexward` and
  `vexward-app` on Linux, `VexWard.app` on macOS, and `vexward_…`/`vexward-app_…` in the releases. Your settings
  and alerts stay; the old files are removed, shortcuts and the Start menu point to the new ones.
- The command is only `vexward` now: the old second name `aba` is removed. The Linux package is called `vexward`.
- Coming from v0.12.3 or older: install this version once with `VexWard-Setup.exe` (or `install.ps1`/`install.sh`),
  it doesn't arrive as an automatic update. From here on updates come by themselves again.
- What was left of the old name in VexWard's texts, the report pages, the website and the docs now says VexWard.

**NetShield: more say in what's blocked**

- Ads & trackers in three strengths: Normal (as before), Strong and Strict.
- Block sites yourself, next to unblocking them (at most 500).
- Up to 5 lists of your own by address (https), updated daily like the others.
- The last 30 days and a total since the start, next to today's count.

## v0.12.3

**Dark by default, the `vexward` command, and the downloads are called VexWard**

- A new install starts dark. Light, or following your system, is still one click away in Settings › Display.
  Installs that already chose stay as they are.
- The downloads are called VexWard: `VexWard-Setup.exe`, `VexWard-macOS.pkg`, and `vexward_<version>_…` for the
  zips, the `.deb`, the `.rpm` and the Linux tarballs. The `aba_…` and `aba-app_…` program files keep their names,
  because that's what every installed copy looks for when it updates itself.
- The command is now also called `vexward` (`vexward test`, `vexward doctor`, `vexward bait show`…), and that's what
  VexWard's own messages say. `aba` still works the same. An installed copy gets `vexward` with this update.
- Each release's notes are now this changelog's section for that version.
- The macOS checks that ran on every change are gone (they were always cancelled); each release still builds the
  macOS files.
- v0.12.2 was never published with files: a test of this changelog failed on Windows.

## v0.12.1

**Renamed to VexWard**

- The app is now called VexWard everywhere you see it: the app, the tray, popups, phone alerts, reports, Setup,
  Installed apps and the Start menu (the old entries are renamed on the next update). VexWard is based on A Better
  Antivirus by vulnix0x4 and extended by 4inzOoalGown; anyone may use it under the MIT License. The `aba` command, the
  service and its folders keep their names, so updates and your settings carry on as they were.
- Right after a critical catch (not a program that's only suspicious) Microsoft Defender scans the program's
  file and the folder it came from (ClamAV on Linux where it's installed). The report says what it found, and
  your phone hears at once when it found something.
- New switch, off unless you turn it on: hide the bait documents in Explorer (password lists, seed phrase, backup
  codes, the KeePass file, the ransomware early-warning files), so you don't open one by mistake. Programs that list
  the folder still see them, but a stealer that skips hidden files skips them too, which the switch says.
  Settings › Traps, or `vexward hide-baits on|off` (Windows).
- Git for Windows' `ls`, `dir` and `vdir` (installed in Program Files) reading a bait is only noted, no longer a
  warning: they peek into every file they list. Its other tools, and copies anywhere else, are judged as before.

## v0.12.0

**A monthly full scan, a weekly self-test, reports in your language, and a review of the whole code**

- Once a month VexWard has the system's own scanner look at the whole computer: Microsoft Defender's full scan on
  Windows, ClamAV on Linux where it's installed (macOS has none a program can start). It starts in the day, at the
  lowest priority, and gives up after 12 hours. What it found goes to your phone and into the weekly summary;
  `vexward full-scan` says how the last one went, `vexward full-scan now` runs one, `vexward full-scan off` stops them
  (Settings › Upkeep › Checks VexWard does by itself).
- Once a week VexWard tests itself: a harmless fake stealer quietly reads one of its baits, with no popup and no phone
  alert, and is cleaned up after. The weekly summary says whether it was caught, and in how many milliseconds; your
  phone hears at once if it wasn't. `vexward self-test off` stops it.
- What a program had already opened before VexWard caught it (the autopsy) is in your language too: its popup, its
  notification, its phone alert and the report page (`vexward report`), in German, Spanish, French and Portuguese.
  The page's detailed lists stay English for now, marked as such.
- OneDrive uploading the documents in your folders (VexWard's among them, the ransomware early-warning photo in
  Pictures too) is noted, never frozen, whatever the protection level. Only Microsoft's own OneDrive, where it
  installs itself, and it's still checked for a DLL riding in it.
- VexWard updates itself from its own releases (github.com/4inzOoalGown/VexWard), checked with VexWard's own release
  key: Settings › Updates › Check now, or `vexward update`. Releases of the original project aren't taken.
- Fixes from a review of the whole code, among them: state and alert files are written so a power cut can't leave
  half a file; an install or update that fails half-way starts the service again; the public health check no
  longer shows paths; the Linux firewall lets only the DHCP client's own traffic through while cut off; macOS' pf
  rules let IPv6 neighbour discovery through; a program whose process number is reused is no longer taken for the
  one VexWard froze; Windows Defender is never asked to quarantine a file VexWard hadn't checked; a forged code signature
  on macOS is no longer read as signed; the app's popup game-mode wait gives up after 15 minutes.
- More from that review, on what a stealer could do to get past VexWard:
  - Windows: while the PC is isolated, only VexWard's service itself gets out, not any program started from VexWard's
    file; a certificate that merely has "Microsoft" (or an app's maker) somewhere in its name no longer passes
    for theirs; several programs calling Defender's settings at once can't hide which one changed them.
  - Linux: a program cut off the network loses the connections it already had; a bait watch that stopped on an
    error is reported and the service starts again.
  - macOS: moving or removing a folder above a bait is reported like moving the bait.
  - A signed program run from Temp or Downloads no longer reads the `~/.aws` bait unnoticed; `vexward ignore
    --allow-tricks` with a wildcard needs `--signer`; block lists only follow redirects on their own server;
    NetShield on Windows stays off rather than leave the PC without DNS.
  - The app shows a real catch that happens during the safe test once the test is over (it was dropped), the
    phone settings and the clipboard seed can't overwrite each other, and the autopsy no longer offers your
    router's login page (a web address with a password, in the stealer's memory) as the thief's.

**Telegram, a second recipient for phone alerts**

- Phone alerts by Telegram: make a bot with @BotFather, paste its token, write to the bot once; VexWard finds your chat
  by itself. The token is kept encrypted like the other secrets.
- A second recipient (Settings › Phone › Second recipient, or `vexward phone set` with `"slot": "extra"`): a parent, a
  partner, or a second way to you gets everything your phone gets, by any of the five channels. A retry reaches
  only the one that missed the alert. `vexward phone off --extra` removes only the second.
- Phone alerts can't be stopped by a program's name any more: a name with control characters (a DEL, a line break)
  made ntfy refuse the alert and could add lines to the alert mail's header; a very long one made Discord refuse it.
  Titles are one line now, and every channel's text is cut to what it takes. Mail to an SMTP server that answers and
  then goes quiet gives up at the alert's deadline, and email setup asks for a "from" when the user name isn't an
  address.

**Game mode, a phone warning when VexWard is switched off, the weekly summary in your language**

- Game mode (Windows, on unless switched off: `vexward game-mode off`, or Settings › Display): while a game or a film
  fills the screen, the popup at a catch waits until it's closed or you switch away, instead of throwing you out
  of it. The program is frozen at once as before; a short sound (Windows holds the notification's back in full
  screen), the flash and the phone alert come at once.
- Your phone hears when VexWard is switched off, where phone alerts are set up: at once when the service is stopped
  some other way than VexWard's own (an update, a reinstall, an uninstall, a repair announce theirs), and when it runs
  again, for how long it was off. A service that ended without stopping (killed, or a crash) while the computer
  kept running is reported once it has started again. A shutdown or a restart of the computer is never reported.
  (macOS can't tell a shutdown from a stop, so there the phone hears only when VexWard is back.)
- The weekly summary (`vexward phone weekly on`), the test alerts and the message as phone alerts are set up are in
  your language too. The app no longer says phone alerts are in English, and its previews of them are translated.

**Getting your attention at a catch: sound, screen flash, phone alerts in your language**

- Choose the sound a catch makes (Settings › Display, or `vexward alert-sound alarm|chime|off`): the alarm as before,
  a short chime, or none. Windows, macOS and Linux notifications follow it.
- Windows: `vexward alert-flash on` (or the switch under Settings › Display) flashes the screen red three times when VexWard
  catches something, slowly (400 ms on, 400 ms off) and see-through, so it can't take a click or a key away from you.
  Off by default; tests and info alerts never flash. A game in exclusive fullscreen may hide it.
- Phone alerts (ntfy, Discord, Pushover, email) now say what happened, which program and what VexWard did in the
  language the popups use. Like before, they name a bait's file and never the folder it's in.

**Popups and notifications in your language**

- The popup at a catch and its notification were English only, while the app speaks five languages. They now
  speak the language you picked in the app (Settings › Display), else your system's: English, Spanish, Portuguese
  (Brazil), French or German, the app's five (`internal/notify/words_<lang>.go`; a test checks every catalog has
  every word, with the same values).
- In those languages the popup says, each under its own heading, what happened (which bait, where), which program (its name,
  process number, folder, signature, where it was downloaded from, what started it) and what VexWard did, then asks
  what to do. The notification names the program and what it did; it still carries no paths.
- On Linux and macOS the popup's buttons are in that language too. On Windows the buttons are the system's
  (Sí/No/Cancelar, Sim/Não/Cancelar, Oui/Non/Annuler, Ja/Nein/Abbrechen), and the popup's lines name them the same way.
- A program frozen as it went to overwrite or delete a bait was said to be "frozen while reading" it: the popup now
  says what it went to do.

**Ransomware early warning: decoy documents that come first in your folders (opt-in)**

- Ransomware goes through a folder file by file; VexWard's baits sat where stealers look, so it reached one only
  after whatever came before it was encrypted. Four new baits put a Word document, a spreadsheet, a PDF and a photo
  whose names begin with `!` at the top of Documents, Desktop, Pictures and Downloads (`early-documents`,
  `early-desktop`, `early-pictures`, `early-downloads`). On Windows, where a folder is listed in name order, they
  are the first file a program going through the folder opens, and it's frozen inside that open.
- They're real files of their kind and each install names them its own way. They count as your documents: an
  unknown program opening one is caught, and rewriting them in two folders is ransomware whatever the program.
- Off unless chosen (`vexward bait add early-documents`, or the app's catalog), since they're the first thing you see in
  those folders. VexWard now also knows where your Pictures folder is (Windows' known folder, `XDG_PICTURES_DIR`,
  `~/Pictures`); a configuration from before it knew waits for `vexward configure` to run once before planting there.
- Not done: on Linux and macOS a folder is listed in hash order, so there the bait is somewhere in the folder, not
  first; and only the four folders get one.

**A stealer that blinds Defender or your browser first is caught, and what it changed is put back (Windows)**

- Right after a stealer gets administrator rights, it often makes room for itself: it adds an exclusion to
  Defender (its own folder, or the whole drive), tries to switch Defender's real-time protection off, switches off
  your browser's App-Bound Encryption (the protection that keeps other programs from decrypting Chrome's or Edge's
  saved passwords and cookies) with a policy value, or drops a program into the browser's install folder. Defender
  lets an administrator add exclusions without a word, even with Tamper Protection on. VexWard now watches for all
  four: Defender's own log of its setting changes, the policy keys, and the browsers' install folders.
- VexWard names the program behind the change, not the PowerShell or reg.exe it had do the job: Windows' log of WMI
  calls names the program behind Add-MpPreference, and the Security log names the one that set a policy value or
  wrote into a browser's folder (VexWard adds the audit rules for that, and removes them when it's uninstalled).
- If what's behind it is a program nothing vouches for (unsigned, in your folders or anywhere outside Windows), or
  it got administrator rights through a way around the prompt, it's frozen with the tool it used, cut off from the
  internet, and the change is put back: the exclusion removed, the policy value deleted, the dropped file moved
  aside into VexWard's evidence folder. A change Tamper Protection stopped isn't touched (nothing took), but the
  program that tried is still caught.
- If it was you at an administrator console, a part of Windows (Windows Security, Group Policy, an installer) or a
  signed app (developer tools exclude their projects on purpose), VexWard only tells you, with how to undo it
  yourself, and you can trust the app from the alert.
- Not done: what an excluded folder holds isn't treated as suspect on its own, and a policy set through a remote
  WMI call is named as Windows' WMI host (a warning, not a freeze).

**A Mac stealer's fake password window is frozen before you can type in it (macOS)**

- Atomic (AMOS), Poseidon, Odyssey, Banshee and their relatives all start the same way: a window that looks like
  the system's own asks for your Mac's password, in a loop until the password checks out, and then they open your
  keychain and your browsers' saved passwords with it. macOS's real password windows never come from `osascript`,
  which is what draws theirs. VexWard now sees that window start and looks at what's behind it. A program nobody
  vouches for (unsigned, on a disk image, a script in Downloads or `/tmp`, commands piped into a shell) is frozen
  with the window and cut off from the internet, before the window has even appeared, and VexWard says: "Fake password
  window frozen: don't type your password in it". In the lab, a real Atomic build was frozen 4 milliseconds after
  it asked; without this change, a stand-in doing the same got the password and sent it, with no alert.
- A check of a password (`dscl -authonly`) or a use of your keychain (`security unlock-keychain`, a browser's key)
  from such a program is caught the same way, and so is the check that follows a warned-about window.
- No false alarms in the lab: a window from a command you typed yourself gets a warning only; your own scripts in
  Script Editor, Homebrew, Keychain Access, System Settings' password prompts, real "administrator privileges"
  prompts and device-management scripts run as root (Jamf, Kandji, Mosyle) are left alone.
- Passwords on command lines (`dscl -authonly`, `security -p`, `sudo -S`…) are never written into VexWard's alerts,
  log or evidence.
- Every alert that also froze what started a program now says so ("Froze it; with it: Meeting Helper"), instead
  of counting it as a process the program started. The kill popup on a Mac now says which password window that
  follows is the real one. Details: [docs/mac-password-prompt.md](docs/mac-password-prompt.md).

**Windows Setup finishes when it can't put baits in Documents (#116)**

- With Controlled folder access on (Windows Security > Ransomware protection), Windows doesn't let programs it
  doesn't know make files in Documents, and tells them "The system cannot find the file specified". VexWard's programs
  aren't signed yet, so Setup couldn't plant the four baits that go in Documents, and it stopped there: no
  background service, nothing on your PATH, no app. Now Setup plants every other bait and finishes. The four wait,
  and Setup, `vexward doctor` and the app's health check say how to let VexWard in (allow its service, famsvc.exe, in
  "Allow an app through Controlled folder access"). VexWard plants them by itself within 5 minutes of that. It doesn't
  keep trying while Windows still blocks it, so Windows Security doesn't show you a "blocked" message every few
  minutes. VexWard doesn't add itself to the allowed apps: that's your antivirus's call.
- A Documents folder that isn't there (moved to OneDrive that isn't set up on this PC, or to a drive that's gone)
  stopped Setup too: Windows didn't say where it was at all. Now Setup leaves the Documents baits out, as it does
  for any folder that isn't there; ones you had chosen already wait until it's back. VexWard never makes your
  Documents, Desktop or Downloads folder itself. Anything else that goes wrong planting a bait (a full disk, a file
  of yours already there) still stops Setup, as before.
- Uninstalling can't delete the baits in Documents while Controlled folder access blocks VexWard either: it now says
  so, and that you can delete them in File Explorer.

**VexWard by the clock, and an option to open it as you sign in (Windows, #115)**

- A small VexWard icon in the taskbar's corner shows at a glance whether you're protected: VexWard's logo when all is well,
  a red mark when something was caught or waits for you, an amber one when something needs a look, greyed out when
  VexWard isn't running. Its tooltip says it in one line. Click it to open VexWard; right-click for the latest alert and
  **Hide this icon**. It's on for new installs and upgrades; Settings › Display or `vexward tray off` hides it.
- **Open VexWard as you sign in** (Settings › Display, `vexward open-at-startup on`) opens the app each time someone signs
  in; Windows asks for administrator rights first, as from the Start menu. Off unless you turn it on.
- The icon is tiny: no web page behind it, it only reads the status summary anyone may read and can do nothing the
  app's locked view can't. VexWard's service starts it as you when you sign in, so there's no startup entry in the
  registry or a scheduled task, and nothing for the uninstall to clean up. Windows 11 puts it under the `^` arrow
  at first: drag it out next to the clock. Details: [docs/tray.md](docs/tray.md).

**Java started by a fake app that has already closed, or made administrator without the prompt, is caught too (Windows)**

- Since v0.11.1, Java or Python started by an unsigned program in your folders is frozen the moment it opens a bait.
  But a fake app can start its Java and close at once (BigoApp, reported on #101, does): when the Java read your
  browser data, nothing running said who had started it, and VexWard only told you. VexWard now remembers which program
  started which (in the network record, on by default with the flight recorder), so the fake app is still named
  after it has closed: the Java is frozen, the fake app's other copies still running are frozen with it, and both
  programs are cut off from the internet. The same goes when the Java restarts itself as administrator through
  Windows' usual "run as administrator" first.
- The real BigoApp goes one step further: its Java restarts itself as administrator through CMSTPLUA, a part of
  Windows that runs a program elevated without showing the prompt. Then Windows names one of its own helpers
  (dllhost.exe) as the Java's parent, and nothing leads back to the fake app. Nothing you start yourself goes
  that way, so Java, Python or another script runtime started like that and reading a bait is now frozen and cut
  off from the internet on its own. That covers CMSTPLUA and the four other well-known Windows parts used for this
  (ColorDataProxy, FwCplLua, EditionUpgradeManager, Security Center). Other Windows parts that start programs as
  administrator for good reasons are judged as before, and nothing of Windows itself is frozen or cut off.
- Only what VexWard is sure of counts: a program it didn't see start, or whose number Windows has since given to
  another program, is never blamed; nor is a Windows helper whose job VexWard couldn't read while it ran. Java you start
  yourself, from a terminal, a batch file or a signed launcher, is judged as before.
- Still open: Java started by a scheduled task the fake app made (after a restart) is a warning, as before. If VexWard
  caught it the first time, that Java program stays cut off from the internet. VexWard remembers closed programs for
  3 hours, so a fake app that closed longer ago than that isn't named. Mac and Linux don't keep this record yet.

**Coding agents can do their work**

- An AI coding agent reads and searches your files all day, and so do the shells and tools it starts: to VexWard that
  looked like a stealer going through your baits, and on Strict it was frozen. Now the agents VexWard knows (Claude
  Code, the Claude app, Codex, Cursor, VS Code, Windsurf, Antigravity, T3 Code, Zed) are recognized by their
  publisher's code signature: on macOS the Developer ID team and the program's signing identifier, on Windows the
  certificate's name and the product name in the program's version information, on Linux the package that
  installed them. Never by name or folder. Their reads, and those of a shell or tool they started, are only noted
  quietly, never frozen at any level, and may go through several apps' data.
- The trust doesn't stretch: anything unsigned between the agent and the read (a project's script, a `python -c`
  one-liner, a program from your folders), an agent started by something untrusted, a command-line agent started in
  the background, and an agent made to run someone else's code (as Node.js on a foreign script, with a debugger port
  or a slipped-in library) are judged exactly as before. An agent that goes to rewrite or delete your documents in
  two folders is still stopped as ransomware.
- Codex, Claude Code and Gemini CLI installed with `npm install -g` can't be checked by a signature: started from a
  terminal you typed into, they get a warning that never freezes them. From a project's own `node_modules`, or
  started by `npm start` or a script, they're judged as before.
- Which programs, how each was checked, and what this can't cover: docs/coding-agents.md.

**A new logo**

- VexWard's icon is now a green web, VexWard's traps, with a red virus caught on it, instead of the ice-blue pentagon:
  on the programs, the app's title bar, Setup, the Mac app, notifications and the website. Small sizes (16 to
  32 pixels) get a simpler drawing of their own, so the icon stays clear in a taskbar or a browser tab.

**A leaked release key is no longer the end of automatic updates**

- VexWard now also trusts a backup release key, made ahead of time and kept offline (never on GitHub). If the main key
  ever leaked, the next version would be signed with the backup and would tell every PC never to trust the old key
  again. `scripts/keygen` makes such a key; `scripts/sign` signs with any key VexWard trusts, from a file too. How to
  rotate: docs/release-security.md.

**Release builds are harder to tamper with**

- The Linux release job, which signs `SHA256SUMS-linux.txt` with the release key, now runs in the protected
  `release` environment, like the Windows and macOS jobs. The release workflow's token gets no permissions by
  default, each job asks for what it needs, and checkouts don't keep it.
- Every GitHub Action is pinned to a commit, not a tag that can be moved.
- Every published file comes with a build provenance attestation: `gh attestation verify <file> --repo
  vulnix0x4/a-better-antivirus` shows the workflow and commit that built it.
- A new Security workflow runs govulncheck (Windows, Linux, macOS), CodeQL (Go and the app's JavaScript) and
  OpenSSF Scorecard. What the maintainer sets up on GitHub for all this to hold: docs/release-security.md.

## v0.11.2

**Installing on macOS 27 no longer fails over one bait (macOS)**

- On macOS 27, the installer package stopped with "The installation failed": macOS didn't let it make the folder of
  one bait (the fake Exodus wallet in ~/Library/Application Support), and that one bait failed the whole setup.
  Now a bait macOS refuses that way is left out for the moment, the install finishes, and its last steps say which
  baits wait. VexWard's service plants them by itself as soon as macOS lets it, once it has Full Disk Access, and checks
  again every 5 minutes. Until then they aren't counted as planted: `vexward doctor`, `vexward bait list` and the app say
  which ones wait.
- Uninstalling says which bait files it couldn't delete (and where they are) instead of leaving them quietly.
- Thanks to the person who reported the failed install on macOS 27, with the install log (#102).

## v0.11.1

**Java and Python stealers started by an unknown program are frozen (Windows)**

- A fake app installed in your user folders (a "movie app", a game, a tool) that brings its own Java or Python and
  has it read your browser and wallet data is now frozen the moment it opens a bait, at the default level, together
  with the fake app and its other copies, and both are cut off from the internet. Before, VexWard only told you: the
  Java or Python it started is a genuine, signed program, and its code sat in AppData, where tools you install with
  pip or npm live too. What counts now is what started it: an unsigned program in your folders (directly or through
  cmd or PowerShell) gives it away.
- Java, Python and Node that you start yourself are judged as before: from a terminal, an editor, Explorer, a signed
  launcher (Minecraft's, an IDE's), Program Files, a Windows service, or a tool pip or uv installed for you.
- Thanks to the person who tested VexWard against a real stealer and reported it (#101).

## v0.11.0

**A caught program can't stall or slow its own freeze (Windows)**

- Before its alert, VexWard no longer reads the caught program's file by name: its signature, its fingerprint and
  whether it's VexWard's own program are looked up without following links, never waiting on a file the program holds
  open with an oplock, and within a time limit; what couldn't be checked is never trusted. Its download mark and
  fingerprint are read after the alert. A program that held its own file used to stop its alert (or its freeze)
  for good; one padded to 1.5 GB used to get 6-7 seconds before the freeze, now about 0.1 s like any other.
- The autopsy and "Kill it" read the program's files the same way, so a held file can't make them wait.
- Sideloading is judged from the DLLs Windows says are loaded, not the program's own list, and every DLL from its
  folder is checked: one that isn't signed, or that the program kept VexWard from checking (holding it, a link, padded
  past 512 MB), counts against it; one that was merely slow to check is mentioned, not held against a genuine app.
  DLLs with no signature of their own are checked first, so big signed ones loaded before can't use up the time; one
  with none of its own that can't be checked (out of time, a slow disk) counts against the program; a "signature of
  its own" must look like one, not just a number in the file's header. While the program is held frozen, VexWard takes
  up to 30 s for all of this when checks are slow.
- Baits in a profile or app folder moved by a junction to another local folder keep their identity; VexWard's own
  program installed through one is still known as VexWard's.
- What a program causes itself never earns it a pass: only a slow signature check lets an administrator's program
  in an admin-only folder wait for the event log, and the Windows folders standard users can write to (Tasks,
  tracing, spool\drivers\color…) count as user folders. VexWard being too busy to look is never a pass either.
- Trusting a program from the popup or the app never reads its file (it uses the fingerprint read after the alert,
  or reads it the safe way). "It's mine" says "from now on" exactly when it will be: when it says "this once", it
  trusts nothing, whatever VexWard learns about the program meanwhile. `vexward trust` typed by hand works the same way:
  on a program VexWard couldn't fingerprint (one holding its own file, or over 512 MB) it now lets it run once and
  trusts nothing.
- Where the genuine app a decoy imitates installs (Discord in your own folders), a signature check that's merely
  slow no longer lets the program go on its place alone: it's held frozen while VexWard checks it for up to 30 s, then
  let go (the genuine app) or kept (critical). If VexWard stops meanwhile (an update, a crash), it lets the program go
  when it starts again. A busy worker never holds up VexWard's other bait events or its own controls.
- A signature check that's merely slow (right after an update or sign-in) no longer makes a Windows program, the
  search indexer or the genuine app reading its own decoy critical. A program too big to check before its alert
  is checked afterwards, so a signed one can be trusted by its publisher.
- A file that never answers can't use up VexWard's looks: one look per file at a time; isolation no longer needs a look
  at VexWard's own file at that moment (and cuts the PC off even without VexWard's exception).
- OneDrive files that are on the PC (in sync) are fingerprinted and checked like any file again; `attrib +O` no
  longer passes a file off as a cloud file.
- A program on another computer (a UNC path, a mapped network drive) is now always taken as unsigned before its
  alert, and trust rules pinned to a fingerprint don't match it; it can still be cut off from the network (its
  firewall name is made from its path). The popup and phone alert say where the program was downloaded from when
  that can be read within 0.2 s; otherwise the app and the report show it a moment later.
- Windows programs whose memory VexWard couldn't look through in time (a busy PC) are no longer taken as injected;
  that's only said.

**Fix: Chrome's own backup after an update no longer looks like a stealer (#81)**

- **On a work or school PC, the first Chrome start after a version update raised "Something inside your Chrome read
  a bait".** Chrome, Edge and Brave on a PC joined to a domain or to Microsoft Entra (or managed through Chrome's cloud
  management) back up every "Profile N" folder into `User Data\Snapshots\<old version>` the first time they start on a
  new version, so they could go back to it. They find the folders by listing `User Data`, so VexWard's fake profile was
  copied too, by the genuine browser you started: its Login Data and Web Data read, the alert, and every Chrome
  window's internet cut. Nothing was running inside Chrome and nothing was taken.
- **VexWard now recognises that copy and stays quiet** (a line in VexWard's log, no alert): the read must come from the
  browser's main process within 2 minutes of its start, in a browser nobody else drives (no `--headless`, no remote
  debugging), and match a fresh copy of the same file, the same size (on Windows the same time too), in the browser's
  own snapshot folder, made within seconds of the read, reached with no link on the way but to another folder on the same PC. Each copy explains one read,
  so code inside the browser reading the fake profile at the same moment is still caught; a browser created
  suspended, started hidden or by a suspect program never gets this pass, and the fake profile's cookies (which the
  backup never copies) still alert. ChromElevator is still caught. Windows and macOS; on Linux the alert stays.
  Details: docs/browser-update-snapshot.md.

**What a caught Windows host program really ran (#78)**

- **When VexWard catches rundll32.exe, regsvr32.exe, mshta.exe, wscript/cscript or PowerShell**, the report, the app, the
  popup, `vexward alerts show` and the phone alert now name what it was told to run, not just Windows' own file: "Ran
  this DLL: C:\…\helper.dll, function Start (not signed)", with the DLL's fingerprint, signature and download mark,
  like the program's. Worked out from the command line the way Windows would (quotes, `dll,Function`, `#ordinal`,
  names looked up in Windows' folders and the folder it ran in, `Control_RunDLL x.cpl`, `-sta {CLSID}`,
  `regsvr32 /i:`, `-File`, `-EncodedCommand`, `javascript:`, `-localserver`). The alert goes out from the command line
  alone; the file is looked at afterwards, within a time limit, and never through a link, on another computer, while
  another program holds it, or when it's one of VexWard's baits (recognised by the file, not its name).
- **The other add-ons (DLLs) it had loaded** that aren't Windows' own or its own maker's, unsigned first (up to 20),
  named by Windows from what's mapped into it (not the program's own list), listed while it's frozen, after the alert
  is out; nothing it can do holds up the alert, the freeze or the kill.
- **The whole chain that started it** ("Started by: explorer.exe → avscanner.exe (pid 812) → rundll32.exe"), and
  who signed each. When a security company signed the program, what it ran or what started it (by the signer's exact
  name), the report says so plainly: an antivirus scanning a file can trip a bait this way. VexWard trusts nothing for
  it; you decide. Hidden characters and terminal escapes in any of it are shown as ‹U+…› everywhere.
- The checklist's VirusTotal step and `vexward export-ioc` (new `payload`) use the fingerprint of the DLL or script it
  ran, not Windows' own rundll32.exe.
- `vexward alerts show <id> --json` now gives the whole alert. The app's read model has `program.payload`,
  `program.modules`, `program.startChain` and `program.security` (CONTRACT.md), and `program.startSteps` and
  `program.securityNotes` so the app says them in each of its five languages.

**The app in five languages, a light theme, and accessibility**

- **Español, Português (Brasil), Français, Deutsch** besides English: the app (every screen, the welcome tour,
  What's new, NetShield, ransomware undo, the webhook takedown), Windows Setup and the website. The app follows the
  system's language unless Settings › Display says otherwise; numbers, dates and plurals are written the language's
  way. VexWard's reports, the terminal, phone alerts and the CLI's reasons stay English (marked as English for screen
  readers); docs/translations.md says why, and holds the rules and the glossary.
- **A light theme**, as finished as the dark one (the 3D scene, icons, charts, ice), following the system unless
  Settings › Display picks Dark or Light. **Text size** 100–200 % (Ctrl/Cmd + and −): the screens stack and scroll
  instead of overlapping.
- **Accessibility:** everything works from the keyboard with a visible focus ring; a catch announces itself to screen
  readers and moves the focus to it; the 3D scene is described in words; reduced motion, Windows High Contrast and
  WCAG AA contrast in both themes. Checked with axe-core on every screen in both themes.

**Ransomware undo (Windows, macOS)**

- **Get your files back after ransomware.** With it on, the system keeps a copy of your disk every few hours
  (Windows: Volume Shadow Copies, made through Windows' own backup API; Mac: APFS local snapshots). After a catch, the
  report's **Undo the damage** shows exactly which of your files changed while the program ran, and **Restore these
  files** puts them back as they were before it started. Nothing is overwritten: a damaged file is kept next to its
  restored one as "(damaged copy)", your own changes from before it started or after it was stopped are left alone,
  and the encrypted copies and the ransom note are listed for you to delete. `vexward undo preview|restore <alert>`
  in the terminal (`--path`, `--from`), `vexward undo list`.
- **Off until you turn it on yourself** (it uses disk space): Settings › Undo or `vexward undo on`. Nothing offers it or
  turns it on for you: the welcome tour and the terminal setup don't ask, and the "What's new" card only says it
  exists and opens Settings › Undo. For IT, Setup's `/UNDO=1` (`vexward install --undo`) is an explicit opt-in.
  Defaults: a copy every 4 hours, kept 3 days (a Mac: a day, macOS's limit), VexWard's copies at most 3% of the disk
  (Windows; 2, 3 or 5%), none while less than 10% is free; all changeable.
- **Only VexWard's own copies are ever deleted**, known by ID and kept in a journal: System Restore points, Time Machine
  and backup programs' copies are never touched. Turned off, VexWard's copies age out by themselves and VexWard warns that
  undo went off (whatever turned it off can't take the copies along); uninstalling deletes them. Windows' shadow
  storage limit, shared with System Restore, is never made smaller than what the person, System Restore or Windows
  had set: VexWard raises it by its own cap (so its copies never push restore points out; this includes a limit
  already above the cap, such as an administrator's 12 %, which becomes 15 %), leaves an unlimited one alone, lowers
  what it raised only when the copies fit well under the new limit (Windows would delete copies otherwise), leaves
  it once an administrator changes it, and puts it back only once VexWard's last copy on that disk is gone (turned off,
  VexWard's copies stay up to 3 days, and the limit with them) and the copies left fit well under it. If VexWard's state
  can't be read or saved, the limit isn't touched. VexWard's cap counts only its own share.
- After a catch, the copy its restore would use is kept 14 days whatever the "keep" setting; after a stealer's catch
  one more copy is taken (ransomware often comes second). If VexWard's copies vanish without VexWard (ransomware with
  administrator rights deletes them first), a critical alert says so at once; Windows dropping them itself (a full
  disk, a feature update) is only noted.
- A restore writes only into the very folders the preview looked at (a folder swapped for a junction meanwhile gets
  nothing), only if a fresh look finds exactly the preview's plan, and only with room to spare.
- `vexward doctor` and Home's health check it; uninstall deletes VexWard's copies. Linux: not available (VexWard's ransomware rule
  doesn't work there, and most Linux disks keep no snapshots). Details: docs/ransomware-undo.md.

**Get new versions early (beta)**

- **Opt in to betas:** the app's Settings → Updates → "Get new versions early (beta)", or `vexward update channel beta`.
  Off by default. A PC on the beta channel gets each new version a few days before everyone else, signed and checked
  exactly like a release, and moves to the release when it's out. Back on stable (`vexward update channel stable`), a PC
  on a beta keeps it until a release at least as new is out: VexWard never installs an older version.
- Betas are tagged `vX.Y.Z-beta.N` and published by the same Release workflow as a GitHub pre-release, never as
  "Latest", so the website's download links, `install.ps1` and `install.sh` keep handing out the release. The
  workflow now refuses any other `v*` tag and checks how GitHub shows the result. Setup, the Windows file properties,
  the macOS package and the `.deb`/`.rpm` all order a beta before its release. Details: docs/beta.md.

**On GitHub**

- New issue forms (bug, false positive, idea), a pull request template, an [FAQ](docs/FAQ.md) and
  [How VexWard compares](docs/comparison.md) (VexWard next to Defender, other security tools and canary tokens).

**Antivirus false alarms**

- **Kaspersky no longer calls VexWard for macOS a password stealer** (`HEUR:Trojan-PSW.OSX.Agent.b`, on every macOS
  `vexward` and the `.pkg` since at least v0.10.2). The flight recorder's list of your real stores (browser password and
  cookie files, the login keychain, Safari's cookies, SSH and cloud keys) sat in the program as plain text, the same
  list a stealer carries. macOS builds now carry that list scrambled (`internal/baits/storelist.txt` is the readable
  copy), so none of it is readable in the program. Windows and Linux keep it as it was (scrambled, it made Elastic's
  machine learning flag `vexward.exe`). What VexWard watches is exactly the same on every system. Should a Mac's copy ever be
  unreadable, VexWard keeps watching the real files its baits stand in for, logs it, and `vexward doctor` says so.

**Fixes from testing against real malware**

- **"Alert only" now really only alerts.** Read back from its settings file, Alert only (and a custom setup with
  nothing for critical readers) picked up Balanced's response again: programs caught were frozen and cut off from
  the internet anyway, and `vexward status` showed "Alert only" next to "critical frozen + internet cut". After this
  update, VexWard tells you and leaves programs running, as Alert only promises. Nothing else changes for Balanced and
  Strict.
- **A miner's watchdog is frozen with the miner.** A real miner loader (SilentCryptoMiner) hollowed out two Windows
  console hosts, a miner and a watchdog, and exited. VexWard froze the miner; the watchdog started a new one 18 seconds
  after "Kill it". Programs running hidden code that the same, now finished, program started alongside the caught
  one are frozen with it, and VexWard now recognises a hollowed-out program however small its hidden code is.
- **A stealer's other threads wait while VexWard decides.** A stealer that opens several baits at once had them all let
  through while VexWard was still deciding about the first. Opens by a program being decided right now are held until
  that decision (Windows: those Windows still has paused; Linux: at most 2 seconds, under fanotify's limit).
- **The report no longer contradicts itself** about a connection that was already sending when the program opened
  your data: it says it went on sending past that moment, instead of "after it opened your data … at" an earlier
  time.

**The app's extras: shut the thief's webhook down, a 30-day chart, ticks that stay, Replant, a weekly summary**

- **Shut down this webhook.** When a caught stealer was sending to a Discord webhook (found in its memory or its file),
  the report's "Where it was sending" has **Shut down this webhook**. After you confirm, VexWard sends one request to
  that webhook's own address, which Discord allows anyone holding it to make, and the thief's program can't send
  anything there again, from any computer it runs on. Nothing of yours is sent. The card says what happened (shut
  down, already gone, couldn't, or Discord asked to wait, with **Try again**), and the alert keeps it. Not while the
  PC is cut off from the internet. Terminal: `vexward ioc list <id>`, `vexward ioc webhook-delete <id> <n>`.
- **Report this bot.** A Telegram bot can't be deleted by outsiders, so VexWard writes the report for Telegram's abuse
  desk (abuse@telegram.org: the bot's ID and token, the program's fingerprint, nothing of yours) for you to copy and
  send. VexWard never uses the bot's token itself (logging a bot out only keeps it away ten minutes). Terminal:
  `vexward ioc bot-report <id> <n>`.
- **Home: "Bait touches, last 30 days".** A line of every day's bait touches, harmless ones included (Defender,
  Windows Search, programs you trust: until now only in VexWard's log), with each catch as a diamond that opens its
  report, and the day under the pointer in a tooltip. The service keeps the counts (counts only, five weeks, a few
  KB, administrators only); an update starts them from the alert history. The weekly summary uses them too.
- **"Do these now" ticks that stay.** Tick the steps off in the report ("1 of 3 done"); VexWard keeps the ticks in the
  alert, so they're there after a restart and in `vexward alerts show` and `vexward autopsy`. Terminal:
  `vexward alerts done <id> <n>` (`--undo`).
- **Replant.** Baits › a bait › **Replant**: the same bait again, under the same name, with new fake passwords, keys
  and tokens (the thief has the old ones after a catch). Through the same guard as planting: a file of yours, or one
  something rewrote since, is never written over. Terminal: `vexward bait replant <id>`.
- **The autopsy finds webhooks and bots in Go-built stealers again.** Their strings sit back to back in the program:
  the next one ran on into a webhook's token, and a long run of them hid every webhook in it. Tokens now end at their
  own length, and a long run is split where the next address starts.
- **Weekly phone summary, off unless you switch it on** (Settings › Phone alerts, `vexward phone weekly on`): one short
  message on Sunday evening (or when the computer is next on, by Wednesday, between 9:00 and 21:00), counts only.

**Code put into the browser you're using: the program behind it is stopped too**

- When the browser you're using opens its fake profile, something put its code into it. VexWard already left the browser
  running (you'd lose your tabs) and cut its internet. Now it also finds **the program that put the code there** (it
  holds a handle that can write into the browser's memory) and, if VexWard would stop it for reading a bait itself, freezes
  it (elevated or not, never the browser, even when that program started it) and looks into it: that program is where
  the stolen data goes next. Its file loses its internet only when it's an unsigned program in your folders. The popup offers to kill it; the browser
  stays cut off until you give it its internet back. Tested with real tools: ChromElevator (App-Bound Encryption
  bypass) on Chrome, Edge and Brave 158 caught 9 of 9 times, frozen 132–235 ms after it opened the fake profile.
  Details and evidence: docs/browser-hijack.md.
- Fixed: `vexward kill` on such an alert could raise an alert against VexWard's own program (the evidence step read a bait
  from the command line). The command line's evidence step never opens a bait now.
- The keyboard-listener trap from the roadmap is **not** built: a two-line AutoHotkey script and PowerToys install the
  same keyboard hook as real keyloggers, and Defender for Endpoint already watches that. Evidence: docs/keylogger-trap.md.

**The VexWard app on macOS and Linux**

- **The same app as on Windows, now on a Mac and on Linux** (GNOME, KDE and others; Wayland and X11): Home, the
  catch with Kill it / Unfreeze once / It's mine, the full report, History, Baits, Trusted, Settings with NetShield,
  the welcome tour, and removing VexWard. It says "Mac" or "computer" and takes `/…` paths. macOS: VexWard in Applications,
  Launchpad and Spotlight; Linux: VexWard in the desktop's applications (from the .deb, the .rpm, or `vexward install`).
- **When VexWard catches something, the app opens by itself** for an administrator at the screen, straight on the catch,
  as on Windows; anyone else sees what's frozen and that an administrator has to decide.
- **Opened by hand, it asks for an administrator's password first** (macOS's own prompt; polkit's on Linux, which
  now says "A Better Antivirus needs an administrator's password."). Cancelled: the locked view, whose "Open VexWard"
  asks again.
- **How it's kept safe:** the window runs with your own rights, never root's. Everything that needs root it asks of
  VexWard's service, which checks every request the way the Windows app does and only answers an app it gave a one-time
  pass to (after the password, or on a catch). Details: docs/app-unix.md.
- Updates bring the app along; `VEXWARD_NO_APP=1` at install leaves it out. Without a desktop (a server) nothing
  changes: popups, phone alerts and the terminal as before. Linux needs WebKitGTK 4.1 (the packages recommend it).

**What's new, for people updated from the terminal-only VexWard**

- **One notification when an update brings the app:** "VexWard has an app now: open VexWard from the Start menu (Mac:
  Applications, Launchpad or Spotlight; Linux: your applications) to see what's new." Once, and never on a first
  install; also after an update by hand (`vexward update`) from v0.10.x. Clicking it opens nothing (the app runs as
  administrator; opened by hand, the system asks first).
- **A short "What's new" card the first time the app opens after the update,** not the first-run tour (your settings
  came along): the app with a quick look around, then NetShield with its recommended lists (malware, ads) ticked,
  **Turn on** or **Not now**, then ransomware undo (what it is, and **Open Settings › Undo**: it stays off). Nothing
  turns on unless you click it, and each item is shown once. A first install gets the welcome tour only. Later
  releases can add items the same way (`internal/whatsnew`, `docs/whats-new.md`).
- **Windows: VexWard's notifications now say they're from "VexWard", with its gem,** instead of "Windows PowerShell" (the
  install registers VexWard's notification name; the notification itself is shown the same way as before).

**Setup asks nothing; the app asks on first open (Windows)**

- **VexWard-Setup.exe is welcome, Install, Finish.** Its phone, traps, NetShield, updates and WebView2 pages are gone. VexWard
  protects the PC as soon as Setup is done, with the recommended baits, the Balanced response and automatic updates.
  The last page opens the VexWard app (ticked), where the welcome tour offers phone alerts, the clipboard bait, the miner
  trap and NetShield (and shows automatic updates, already on), with the recommended ones already chosen (both traps,
  NetShield's malware and ads lists): accepting is one click a step, and the tour ends with the safe test. Skipped,
  they stay off, and Home (and Settings › Upkeep) says "Finish setting up" until the tour is gone through. "What Setup
  changes on your PC" is a link on the welcome page now. WebView2, when missing, is downloaded without asking
  (`/WEBVIEW2=0` still doesn't).
- **`install.ps1` works the same:** no questions, then the app opens (Windows asks for permission once for setup and
  once for the app). Without the app (`VEXWARD_NO_APP=1`) the extras stay off; `vexward configure` turns them on. For the
  terminal's full guided setup, `$env:VEXWARD_ARGS = 'install'`.
- **For IT, every silent option still works** (`/NTFYTOPIC`, `/CLIPPERS`, `/MINERS`, `/NETSHIELD`, `/PRESET`,
  `/LEARNING`, `/CANARYEMAIL`, `/BAITS`, `/AUTOUPDATE`, `/USER`), and now on a double-click too. What one decides
  isn't asked again in the tour; with all five tour options given, the tour doesn't come up at all.
- **Updates and repairs never ask, and never change a setting.** Installs from before this change are treated as
  having seen the tour: no tour, no "Finish setting up".
- macOS and Linux: `sudo vexward install` is still the terminal's guided setup. The macOS package and
  `vexward install --yes` set up the recommended protection and leave phone alerts, NetShield and updates to the app's
  welcome tour, as Setup does on Windows.

**Who is protected, and when protection stops (every system)**

- **VexWard protects the person using the computer, not the administrator whose password was typed.** A child's
  (standard) account that runs VexWard-Setup.exe and gets an administrator's password from a parent used to have the
  parent's account protected. Setup, `install.ps1` and `vexward install` now protect the account signed in where Setup
  runs (Windows) or the account that logged in before `su`/`sudo` (macOS, Linux). Over SSH or in CI: the account
  it runs as. An administrator can name the account: `vexward install --user <name>` (VexWard-Setup.exe `/USER=<name>`);
  on Linux and macOS `VEXWARD_USER` still works when it's set for root (`sudo VEXWARD_USER=<name> …`). On Windows
  `VEXWARD_USER` no longer counts: a person's own environment shouldn't decide whose files VexWard protects.
- **Already installed for the administrator instead of the person at the PC?** That stays as it is until VexWard
  protects every account on the PC (the next stage). To move protection to the right account now, run
  `vexward install --keep-settings --user <name>` as an administrator (or Setup with `/USER=<name>`).
- **Running Setup again from another administrator's account no longer switches who is protected.** It keeps
  protecting the person VexWard was set up for, and says so. Every bait now records whose folders it's in, so repairing
  and uninstalling always work through the right person's folders. Installs an older version had switched get
  their first person back, and any bait planted in the wrong account moves; uninstalling leaves nothing behind in
  either account.
- **"VexWard isn't protecting this PC" warning.** If VexWard's service is stopped, removed, or its program is gone (another
  antivirus quarantining it), a message says so on the screen: at sign-in, every hour, and (Windows) right after the
  service stops unexpectedly. It's run by the system's own scheduler with the system's own tools (Task Scheduler and
  the Windows script host; launchd; a systemd user timer), so it works without VexWard. `vexward doctor` reports it and
  says why the service isn't running. No phone alert yet.
- **Smart App Control and S mode, said plainly.** Setup and `install.ps1` check before installing: S mode can't run
  VexWard (Setup stops and says so); with Smart App Control on, Windows will most likely block VexWard's unsigned programs,
  so Setup asks before trying. `vexward doctor` and a failed service start say when Smart App Control is the likely
  reason.
- **Deleting one of your own baits in Explorer is no longer alarming (Windows).** When you delete a single bait
  for good or to the Recycle Bin, it's put back quietly at the next check and the delete is noted in the
  history; no popup, no phone alert. Several baits at once, a bait moved somewhere else, or anything that reads
  the moved file is still alerted, and the moved file stays watched. On macOS and Linux every delete is still
  alerted (a program can have the file manager do it for it, and VexWard can't tell the two apart there).

**NetShield: block harmful sites for every app (Windows, Linux, macOS)**

- New: NetShield blocks malware, phishing and scam sites, ads and trackers for every program on the PC, with a switch
  per list for device telemetry, adult sites, gambling, social media, piracy and DNS-bypass services. The lists are
  HaGeZi's public DNS blocklists, downloaded once a day and checked before use; nothing of them is inside VexWard.
- In the app: Settings › NetShield (today's blocks, the lists behind "Choose", unblock a site, pause), a line on
  Home, and a step in the welcome tour. Setup's `/NETSHIELD=` sets it for silent installs;
  `vexward netshield` does it all in a terminal.
- If VexWard's service stops for any reason, name lookups go straight to your own DNS servers: your internet never
  depends on VexWard running. See docs/netshield.md.
- **macOS too:** NetShield puts a resolver for every name in macOS's own DNS settings (configd), as a temporary
  setting that macOS itself removes the moment the small process holding it ends. That process ends when VexWard's
  service stops, dies or hangs (its resolver missing three questions in a row), so lookups go straight to your DNS
  servers again within seconds; nothing of it is written to disk. A VPN's own company names and `/etc/resolver`
  files keep going to their servers. `vexward netshield` and `vexward install --netshield=` work on a Mac.
- **Works with VPNs** (tested with real WireGuard and OpenVPN clients on all three systems, full and split
  tunnel, kill switches on and off; table in docs/netshield.md). Fixed on the way: with a full-tunnel VPN,
  NetShield no longer asks your home network's DNS server past the tunnel (a DNS leak; Linux, Windows); on Linux
  a full-tunnel VPN no longer undoes the blocks after the first lookup (NetworkManager, wg-quick); on a Mac an
  OpenVPN 2.7 connection no longer takes every lookup past NetShield; on Windows a VPN's kill switch (WireGuard's
  "Block untunneled traffic", OpenVPN's block-outside-dns) no longer makes every lookup a second slower:
  NetShield stands back while it's on, says so, and is back within seconds of the VPN disconnecting (as it now
  is, everywhere, when a VPN that took over all of DNS lets go). The "DNS bypass" list says plainly that it can
  stop VPN apps from connecting.

**Linux and macOS**

- **Fedora, RHEL, CentOS Stream and other systems with SELinux: VexWard now works there** (#60). SELinux ran VexWard's
  service in systemd's own domain, which may not watch files in a home folder, so no bait was watched and `vexward test`
  failed. Setup now labels the program folder as a program (`bin_t`, with a `semanage` rule when that tool is
  installed, so a full relabel keeps it), and the service fixes the label itself when it starts from a wrong one.
  Uninstalling removes the rule. **Already installed on Fedora?** Run `sudo vexward update` once (or the install command
  again): the broken install can't update itself.
- `vexward doctor` no longer says "Watching baits" is fine when baits aren't watched: it counts them, says how many
  aren't and why, and on SELinux systems shows the label and the service's domain, with `sudo vexward doctor --fix` to
  put them right. Setup also waits for the service's first check and says if the baits aren't watched.
- When the system refuses VexWard the kernel's "hold the opener" events, the log now says it was refused (and points at
  SELinux), instead of claiming the kernel can't do it.
- A bait you open yourself is taken out of the desktop's recent-files lists (GNOME/GTK and KDE), as on Windows.
- Custom baits (`vexward bait add --file`) must be files of yours in your home folder, reached without links, as on
  Windows; files VexWard writes into your folders (`vexward export-ioc --downloads`) are made with your rights.
- Uninstalling no longer leaves behind an empty folder that VexWard made for its baits (such as `~/.config` on a fresh
  account).
- macOS: a file you write and then make a bait yourself no longer gets the program that wrote it frozen (macOS
  reports file events a moment late, and the write was taken for a write to the bait).
- macOS: uninstalling an install made from the `.pkg` takes away its log and macOS's package record too, and with
  `--purge` leaves no VexWard folder behind.
- A script or a terminal deleting one bait with `rm` (or `unlink`, `rmdir`, `shred`, `srm`, `wipe`, `trash`) is no
  longer handled as a wiper: the bait is put back and you're told, and nothing is frozen, least of all whatever
  started the script (an editor's helper in your home folder, a CI runner). Deleting baits folder after folder is
  still a wiper. Ubuntu 26.04's `gnurm`, `gnumv` and `gnucp` count as `rm`, `mv` and `cp`.
- macOS: a Mac VexWard never cut off is no longer reported as "ISOLATED" in VexWard's health check (pf's note about an
  empty rule list was counted as a rule), and the flight recorder counts as watching from the service's start
  instead of five minutes later: right after an install or update the app no longer says "Needs a look".

**The VexWard app (Windows)**

- VexWard now has a window of its own. **Home** shows whether you're protected and what VexWard did lately; **Caught** shows
  a program VexWard stopped, what it took, and buttons to kill it, let it go or say it's yours; the **full report** (what
  it opened of yours, where it sent things, what it left behind, how to report the thief) is in the app now, with
  **History** (every alert), **Baits** (each bait and whether it's armed) and **Settings** (how strict VexWard is, the
  traps, automatic updates).
- **It opens by itself when VexWard catches something**, on the alert, with a small notification that names no files.
  You no longer need to find the popup or the browser page. If the app can't open (say a WebView2 update broke it),
  you get the popup instead, with its answer buttons.
- When VexWard tells you something about itself (ransomware undo or file auditing switched off, a bait put back,
  restore copies gone), the app shows it as a notice, "Heads up.", not as a catch: no program was caught.
- **In the Start menu it's called "VexWard"**, and it's the only VexWard entry there: it replaces "A Better Antivirus" (the
  terminal dashboard) and "VexWard reports". `vexward` in a terminal works as before.
- **Opening it asks for the Windows admin approval**, every time, because it shows what only administrators may see
  (which files are baits, what a caught program did). Say no and it opens a locked view that only says whether you're
  protected, with an **Open VexWard** button to approve it after all. On a PC where you're not an administrator, that
  locked view is what you get: only an administrator can see the details and decide what happens.
- It needs Microsoft Edge WebView2, which Windows 11 and most Windows 10 PCs already have; if yours doesn't, Setup
  downloads it from Microsoft (not with `/WEBVIEW2=0`). Without it, VexWard works exactly as before: the popup, and the
  report in your web browser.
- `VexWard-Setup.exe` is bigger: about 19 MB instead of 11. Updates bring the app along by themselves, checked against
  the release's signed checksum list like VexWard itself.
- **Don't want it?** Install with the PowerShell command and `$env:VEXWARD_NO_APP = '1'` first: you get VexWard without the
  app (and the two old Start menu entries), and updates leave it out too.

**Phone alerts match what your PC shows**

- **A program that looks legitimate no longer reaches your phone.** With phone alerts set to "Everything", Copilot
  (or Edge) reading the password list on your Desktop after every start sent a phone alert each time, while the PC,
  rightly, only noted it quietly in `vexward alerts`. Now your phone gets exactly what your PC shows you, from the level
  you chose: everything VexWard froze, cut off or popped up about, and nothing it only noted or already told you about
  in the last 12 hours.

**Easier to tell it's VexWard**

- `vexward.exe`, `famsvc.exe` (the copy the File Access Monitor service runs) and the VexWard app now say what they are in
  their file properties (Properties → Details): A Better Antivirus, its makers, the project's address and the
  version. People found `famsvc.exe` in Task Manager and took it for malware.
- `vexward doctor` names the service and the exact program it runs, and if the service was ever set to run something
  else, says so and puts VexWard's own program back with `vexward doctor --fix`.
- The README answers "What is famsvc.exe?" and "Does VexWard slow down my PC?".

**Security**

- VexWard run as administrator (the app, `vexward` in an admin terminal, setup) now finds Windows, Program Files and
  ProgramData from the machine's own settings, not from environment variables. Your environment variables are
  yours (and any program's running as you) to change, and Windows hands them to what you run as administrator: a
  program could have pointed an elevated VexWard at a data folder of its own.
- **Setup no longer runs anything a program running as you could have swapped.** `VexWard-Setup.exe` unpacked into
  your Temp folder and ran `vexward.exe` from there as administrator; a program running as you could replace that folder
  while Setup was open and have its own program run with admin rights. Setup now checks every file it runs against
  the hash it was built with, from a folder of its own in Program Files (the WebView2 installer it downloads must
  be signed by Microsoft). `install.sh` (Linux) checks the release again as root, on copies only root can change,
  and runs that copy. And `vexward install` only installs the app that came with its own release.
- VexWard's cleanup of Windows' Recent files (shortcuts to baits), and its own temporary files from `vexward test`, no
  longer go through junctions or links a program running as you could plant there to make VexWard delete other files.
- **Uninstalling from the app shows your canary tokens' links** before the app closes (it used to close first).
- Phone alerts through ntfy: a plain `http://` server is only accepted on your own network (localhost, a
  192.168.x.x or 10.x.x.x address, a name like `nas.local`); anything else needs `https://`. A setting made earlier
  that doesn't fit is refused when sending, with a message saying so: change it with `vexward phone`.

## v0.10.2

**Releases are no longer code-signed**

- VexWard's Windows and macOS files aren't code-signed any more. What protects VexWard's downloads and updates is unchanged: every release's checksum list is signed with VexWard's own release key, and the
  auto-updater refuses anything that doesn't match it.
- **Windows:** SmartScreen warns about `VexWard-Setup.exe` again ("Unknown publisher"). Check its SHA-256 against
  `SHA256SUMS.txt`, then click **More info → Run anyway**. On a PC with Smart App Control on, Windows may block it.
- **macOS:** the first time, macOS won't open `VexWard-macOS.pkg`. Click **Open Anyway** in *System Settings → Privacy &
  Security*, then open it again. After an update, macOS may stop File Access Monitor's Full Disk Access; VexWard warns
  you when it does, and `sudo vexward doctor --fix` opens the setting (switch it off and on again).
- Nothing else changed in VexWard itself.

## v0.10.1

**VexWard no longer looks like malware to antivirus programs (Windows)**

- VexWard's Windows programs were code-signed in this version only (from v0.10.2 they aren't).

- Windows Defender and 13 of about 70 antivirus engines took version 0.10.0 for malware, and Defender could remove
  VexWard from your PC. We tested which parts of VexWard they reacted to and changed those parts, without changing what VexWard
  catches or does. Measured on VirusTotal, VexWard's Windows program went from 14 engines flagging it to 1, and Defender
  no longer flags it.
- **The miner trap's list of mining pools is now a file of its own** (`miner-pools.txt`, next to `vexward.exe`) instead
  of being built into the program. Antivirus engines look for those pool names inside a program to spot crypto
  miners, so VexWard looked like one. The list comes with VexWard-Setup.exe and with every update, and it's checked against
  the release's signed checksum list just like the program. If it's ever missing (for example right after updating
  from 0.10.0), the trap keeps working with the pool names it already had, and VexWard fetches the list for its own
  version from the release by itself.
- **Cutting a program off the internet no longer uses the Windows call that a tool for blinding antivirus programs
  is built around**, so Kaspersky no longer takes VexWard for that tool. VexWard works out the same firewall name for the
  program in another way; the result is exactly the same.
- **The popup notification no longer starts PowerShell with a scrambled (Base64) command**, which security tools
  rightly find suspicious. It's now a short, readable command that's the same every time, and the alert's text is
  passed to it separately, as plain text.

## v0.10.0

**The full report, one click from the popup, and every report in the Start menu**

- The popup that says what a caught program had already taken now has a **Show full report** button. It opens
  everything VexWard found as a readable page in your web browser: the answer and what to do first, what it opened of
  yours (with times), where it sent things, what it left behind (like a hidden copy of itself that starts at
  sign-in), the stealer's own Discord webhook or Telegram bot (with how to report it so it's shut down), the
  program's details, and what VexWard did, with what's left to do about it. Light and dark mode, and it prints.
- A new Start menu entry, **VexWard reports**, lists every report, newest first; pick one to see it whole. It asks for
  the Windows admin approval first. Also `vexward report <id>` and `vexward reports`; the dashboard and `vexward alerts` point to them.
- The reports stay in VexWard's protected folder, where only administrators can read them, because they name VexWard's
  bait files: a lasting copy you could read would tell a stealer running as you which files to leave alone. So the
  page is never saved anywhere: your browser gets it once, from this computer only, at an address with a random
  one-time key, and is told not to keep a copy. To keep a report, print it.
- On a Mac the popup has the same button; on Linux it's a button on the notification where the desktop shows
  buttons. There's no menu entry on a Mac or Linux yet: `sudo vexward reports` in a terminal.

**Stealers that make themselves administrator are frozen instantly too (Windows)**

- Umbral and Blank Grabber, two real stealers, give themselves administrator rights before they start stealing
  (Umbral asks with the Windows admin prompt; Blank Grabber gets them without any prompt, through a known
  Windows trick). Instant freeze used to step aside for every program running as administrator, so these two
  were only caught by the backup check, about a second after their first bait, by which time they had opened
  several more baits and Umbral had read your real Edge data.
- Now a program running as administrator is judged the same way as any other: in the lab, Umbral was frozen
  98 ms after it opened its first bait and Blank Grabber 127 ms after (before: 884 ms and 968 ms). Blank Grabber
  no longer got to send anything at all, and Umbral never reached Edge.
- Nothing changes for VexWard's own tools, signed admin tools (backup, system tools), or programs you trusted; and as
  before, an admin tool going through several apps' data doesn't count as a sweep. On Linux, programs running
  as root are still left to the regular check.

**The autopsy says whether anything left your PC (Windows)**

- VexWard now keeps a **network record** on Windows: which programs send something over the network, where to, when
  and roughly how much, from Windows' own event tracing (no driver). It stays in memory, never alerts, and costs
  well under a tenth of a percent of one processor core.
- After a catch, the autopsy uses it to say whether your data got out before the freeze, with one of three
  answers: **nothing was sent** (then there's nothing to change, only the program to end), **it sent something**
  after opening your data (where to, roughly how much, and what to do now), or **VexWard can't tell**, and why. A
  program it started counts as it; sends from before it opened anything of yours are only mentioned; traffic that
  stays on this PC never counts.
- In the lab, Phemedrone got "nothing left this PC". Umbral and Blank Grabber got "it sent something": each sent
  the Discord login it had just read to discord.com (to check it) about a tenth of a second after reading it,
  before the freeze landed. VexWard can't see inside encrypted traffic, so it says to assume the login was taken.
- The popup, the phone alert and `vexward autopsy` say so in plain words; the `vexward` dashboard shows whether the
  network record is running. On Linux and macOS the autopsy says it can't tell yet.

**The autopsy, tested against real stealers**

- Tested in an isolated lab against three real stealers (Umbral, Phemedrone, Blank Grabber): each was frozen
  before it uploaded what it collected, and the autopsy found where it was sending (its Discord webhook or
  Telegram bot) in its memory or program file, and what real data it had opened first. (Two of them had already
  sent the Discord login they read to discord.com, to check it, in the second before the freeze: the network
  record below now shows that.)
- A stealer that unpacks itself (a Python one, for example) no longer floods "Files that appeared while it ran"
  with its own libraries: those are counted in one line per folder, and what it collected stays listed.
- A copy of itself that a stealer puts in a startup folder is now found, with a line saying to delete it.
- A folder named with invisible characters (to hide what a stealer collects) is shown with them marked.
- Shorter "Where it was sending": at most eight addresses found only in its memory are shown (all are kept in the
  evidence folder), and pieces of saved logins run together are no longer taken for web addresses.
- An empty file is no longer taken for a copy of a bait; the Credential Manager is listed once.

## v0.9.0

**Miner trap: hidden crypto miners are detected (Windows)**

- **A new trap for miners.** Hidden miners use your PC to make money for someone else, and to be paid they have
  to reach a mining pool. With the trap on, the names of the public pools miners use lead to a fake pool on this
  PC (a Windows name-resolution rule for those names only, and a small name server and fake pool in VexWard's
  service, on the loopback address `127.97.98.97`). A program that logs in there to mine is frozen and cut off
  like a stealer at a bait, whatever it is: a miner hidden inside `conhost.exe`, a program Microsoft signed, is
  caught by its login, which no signature or trust rule changes. The alert names the wallet it mines for, the
  pool it wanted, what the miner calls itself and where the program came from. Nothing reaches the real pool
  and nothing is sent anywhere. Tested against a real SilentCryptoMiner (XMRig inside two hollowed `conhost.exe`)
  in an isolated lab.
- `vexward miners on|off|test`. The test runs a harmless fake miner that looks up a real pool's name and logs in.
  Turning the trap off, or uninstalling, removes the rule at once. `vexward doctor` and the dashboard show it.
- Someone who mines on purpose is told, in the alert, how to turn the trap off and let their miner go.
- The alert also says to run a full antivirus scan: whatever started the miner (often a hidden watchdog) may
  still be on the PC and start it again.

**Setup asks about clippers and miners**

- Both setups (terminal and VexWard-Setup.exe) ask whether to detect clippers (the clipboard bait, which used to be
  off unless you knew to switch it on) and hidden miners, each with a sentence on what it does. Both are
  recommended; the miner trap unless you mine yourself. An install from before is asked once, the next time setup
  runs with "Keep my settings". The review and the "Saving your settings" line say what's on.
- A silent install, an update and `vexward install --yes` never switch either on by themselves: `/CLIPPERS=1`,
  `/MINERS=1` and `--clippers`, `--miners` do.

**Fixed**

- **A stealer going through several apps' data is frozen again in every case.** Since v0.8.0, a program already
  caught sweeping other apps' data that then opened the fake Brave's `Local State` (on a PC without Brave) could
  leave VexWard waiting on itself: VexWard checked whether a real Brave had taken over the fake profile by reading that same
  bait while it was holding it. The program stayed paused but was never reported as critical, and that bait went
  unguarded. VexWard no longer reads its own baits to decide.

## v0.8.0

After a catch, VexWard answers the question it used to leave you with: did it already take my real passwords,
cookies or keys?

**Installing a browser is no longer taken for a stealer**

- **A browser looking for other browsers to import from is left alone.** Brave, installed the normal way,
  opened the fake Vivaldi, Opera and Yandex `Local State` files on its first start (it does on every start)
  and was frozen as a stealer going through three apps' data, its internet cut, with an autopsy saying to
  change your passwords. A genuine, installed browser opening another browser's `Local State` (the list of
  its profiles) is now a quiet note and never counts toward a sweep. The same browser going on to other
  browsers' saved passwords, cookies or card data is stopped as before.
- **A real app that moves into its decoy is at home there.** Its reads and writes of that folder, and of a
  bait living inside it (the MetaMask wallet in a fake browser), no longer count toward a sweep or turn an
  alert into "possible ransomware".
- **A browser that moves into its fake profile starts without "Profile error occurred".** The fake profile's
  Web Data claimed a version Brave then failed to upgrade; it now carries one old enough that the browser
  starts that file afresh. The decoy is retired once the browser has closed, not from under it; you're told
  once (not on every start in between), and the browser holding those files open meanwhile isn't reported
  as weakening VexWard.
- **When the event log shows that a program caught as a stealer went to overwrite or delete the bait**, you're
  told again (it's ransomware or a wiper, and what to do differs), so the popup and `vexward alerts show` say the
  same thing. A program frozen inside that open "went to" overwrite it: it never did.
- Alerts VexWard raises itself (a decoy retired, a bait put back) name VexWard, not "unknown process".

**A stealer running inside the genuine browser (Windows)**

- **The browser opening the fake profile inside it is critical now, not a warning.** Cookie stealers get past
  the browser's own encryption by starting the genuine browser themselves, suspended and without a window,
  and running their code inside it; that code goes through every profile, the fake one included.
- **Which browser it is decides what happens.** One that was started suspended and never ran, started
  hidden, has no window on your screen, or was started by a program VexWard would stop itself is nobody's
  browser: it's frozen whole, from its main process, together with what started it (even a signed runtime
  like Python, when it created the browser suspended). The starter's internet is cut, never the browser's.
  A browser created suspended is frozen while its open of the fake profile is still held, so the code
  inside gets nothing.
- **The browser window you're using is never frozen or killed**, whatever the preset: VexWard cuts the internet
  of every window of that browser and tells you so. The popup's *Yes* gives it back (`vexward resume`); nothing
  gets trusted. VexWard first gives it a moment, in case you just added a profile and it's taking the folder as
  its own, and skips the autopsy (your browser reads your real cookies all day).
- **One that had already exited when VexWard looked** is reported as critical, with nothing left to freeze.
- **One alert and one freeze per browser**, however many of its processes open the fake profile. Such an
  alert is never trusted from the popup or `vexward trust`: that would let every later stealer inside the same
  browser through.
- **A browser installed in your own folders** is no longer frozen for a moment on the first,
  unsigned-looking guess before its signature is checked.
- **Adding a profile in your browser no longer walks into the fake one.** Chrome, Edge and Brave name a new
  profile after how many they have ever made; when that count comes near the fake profile's number, VexWard
  moves the fake further out. If the browser takes its folder all the same, VexWard says so in plain words,
  cuts nothing, and puts a new fake profile under another name instead of retiring it.
- **A browser's fake-profile read no longer counts toward a sweep split over several programs.** Your own
  browser reading a bait once could be frozen as the "last member" of a stealer's team; and the autopsy no
  longer counts a genuine browser's opens of its own data as taken.
- **A read by a program that looks legitimate no longer interrupts you.** Edge, for one, opens the password
  list on your Desktop after every start; VexWard rated that "looks legitimate" and still popped up a question,
  again every 12 hours. Such reads (signed, installed software, nothing done about them) are now noted quietly:
  in `vexward alerts`, where you can trust them, but no popup, nothing waiting for an answer, and on the phone only
  if you asked for every alert there. If the same program goes on to change or delete a bait, or turns out to
  be part of a sweep, you hear about it as before.
- **After you resume or release an alert, the same program going for a bait again is a new alert** with a new
  response; it used to be added quietly to the old one for two minutes.
- **`vexward alerts show`** prints when each bait was touched in local time, like the rest of the alert.
- **The autopsy no longer calls a browser's own work a theft.** When something in a browser that had been
  running normally (one you started, or one waiting in the background) opened the fake profile, the autopsy
  said "It opened your Brave. Act on it now." because the browser had opened its own profile, as it always
  does. Now it says it can't tell which of those opens were for the code inside it, and to treat what's saved
  in that browser as taken. A browser a stealer started suspended is judged as before, and a browser
  rewriting its own Local State is no longer reported as a copy of it.
- **`vexward alerts`** says "left running" for the browser you're using, instead of an empty item in its line.
- **Your answer to an alert stays answered.** When you resumed or killed a program while its autopsy was still
  running, the autopsy's result put the alert back to "open"; what you did is now kept.

**The flight recorder**

- **VexWard quietly notes who opens your real secrets**: the browser profiles, wallets, Telegram and Discord
  sessions, SSH and cloud keys, and the system's own password store, in the places the baits already know
  about. It keeps that in memory and never alerts on it; it's only read after VexWard has caught something.
  `vexward recorder on|off` (on by default).
- **On Windows** it's an audit rule on the folders those files are in, inherited only by the files directly
  in each folder and only for reading data, added beside any rules already there. Browsers replace some of
  these files all the time, which takes a rule on the file itself with it; a rule on the folder covers the
  new file at once. A folder that logs more than 600 opens in an hour is let go of for a day, so the
  Security log keeps room for the baits. The folders are listed in VexWard's state and the rules come off on
  uninstall.
- **On Linux** it's fanotify marks on the same folders, reporting opens of the files in them (never reads,
  and nothing is held). **On macOS** it's the same eslogger stream the baits use, whose filter is now about
  ten times cheaper per line than before, with the recorder's paths included.

**The autopsy**

- **A moment after the alert, while the program is still frozen,** VexWard looks into it: which real stores it,
  or something it started, opened and when (relative to the bait); the files it has open; files that
  appeared where stealers stage what they collect, and the names inside an archive it made (each marked as
  a bait, a byte-for-byte copy of your real file, or merely named like one); and where it was sending, from
  its open connections and from the shapes of a Telegram bot, a Discord webhook or a web address in its
  memory and its program file. Never per-family config parsing.
- **One of three answers, in the alert:** it read these real things (and what to do about each, now); no
  sign it read anything real, with what VexWard was watching and since when; or VexWard can't tell, and why (the
  recorder was off or started after the program, an opener it couldn't pin down, a store that wasn't
  watched the whole time). "It read" needs proof; "no sign" is never worded as "nothing was taken".
- **When it read real data, you're told again,** on the desktop and the phone, with the first thing to do.
- **`vexward autopsy <id>`** shows everything found. **`vexward export-ioc <id>`** writes a local file of what's safe
  to share: the program's fingerprint, the bot tokens, webhooks and addresses that are certainly the
  attacker's, the attacker's wallet for a clipper, and nothing of yours. Nothing is ever uploaded.
- **An evidence folder** (administrators only) is saved before anything can end the program: what was found,
  a copy of the program, copies of what it staged, and a copy of its memory. The last two may hold your own
  passwords and cookies, and say so. **`vexward kill`** waits for it (or saves it itself), and a configured
  automatic kill waits for the autopsy.
- **Alerts say that only connections still open are known**: one the program had already closed isn't.

**Ransomware and wipers**

- **A program that destroys a bait is stopped like one that reads it.** Until now an open that couldn't
  read the bait was let through: opening it only to write, or deleting it, was at most reported. Now a
  program that would be stopped for reading a bait (unsigned in a user-writable folder, a script host) is
  stopped for going to overwrite or delete one, on Windows inside the open, before it can write. The alert
  says "Possible ransomware" or "Possible wiper or ransomware", and what it went to do.
- **Rewriting your documents in folder after folder is ransomware, whatever does it.** A program that goes
  to overwrite document baits in two different folders within two minutes is stopped even if it's signed
  or trusted by a rule: ransomware often runs inside a legitimate program. The system's own sync (OneDrive,
  iCloud) is exempt, and so is anything you've allowed to read everything.
- **A program that looks legitimate deleting a bait** (you in Explorer, a cleaner, a sync client) is still
  only reported, and the bait put back. So is PowerShell, cmd or another script host deleting one: that's
  you at a prompt. A script that deletes your documents in two folders within two minutes is stopped.
- **An alert made the instant a program opened a bait says what it went on to do.** Windows rarely says
  what an open asked for, so a wiper caught inside its open was first reported as a stealer; when the event
  log then says it overwrote or deleted the bait, the alert becomes one about ransomware or a wiper.
- **Windows** audits writes to a bait as well as reads and deletes (existing baits get the new rule when
  the service starts). **macOS** reports an open that only writes. **Linux** already held every open of a
  bait; a program that deletes one is now frozen when it's one that would be for reading it.
- VexWard still doesn't bring back files ransomware reached before a bait: see *Honest limitations*.

**Baits**

- **A file of your own is never taken for a bait.** If the name VexWard picked for a bait (say `Passwords.kdbx`
  in Documents) was already a file of yours, VexWard used your file as the bait: it watched it, alerted when
  your own programs opened it, kept a text file's contents in its records, and put it back if you deleted
  it. Now the bait gets another name from its list, and if every one of them is taken, that bait isn't
  planted (`vexward bait catalog` says why). A file you add yourself with `vexward bait add <path>` is still used as
  it is. An install where this already happened isn't changed by updating: `vexward bait remove <id>` takes
  VexWard's hands off the file and leaves the file where it is.
- The licence names the project by its current name, and the one-line description no longer says "only
  malware would ever read" a bait: backup and sync tools do too, as the README has always said further down.

**macOS**

- Built with cgo (one package, for reading a frozen program's memory) for macOS 14 and later, signed with
  one hardened-runtime exception (`com.apple.security.cs.debugger`) that macOS requires for that.

**Installing (Windows)**

- **The one-line installer (`irm … | iex`) checks the release's signature**, like the Linux installer and the
  automatic updates already did. It only compared the download with the checksum list published next to it,
  which whoever could change the download could change too. Now that list has to be signed with VexWard's
  release key, or nothing is run. (Windows PowerShell can't check this kind of signature itself, so the
  script carries the arithmetic; the tests run it against signatures that must and mustn't pass.)

## v0.7.1

The clipboard bait now works on real copies, and alerts say where a program came from.

**Clipboard bait**

- **Baits go out over what people really copy.** As SYSTEM, VexWard's clipboard guard could read only the plain
  text of a copy, not the HTML a browser or editor puts next to it, nor what the new Notepad copies. It
  won't put a bait over what it can't put back, so it skipped nearly every real copy. Your clipboard is
  now saved and put back by a short-lived helper running as you; catching and freezing the clipper stays
  with SYSTEM.
- **`vexward clipboard test` says why at once** when no bait went out (and what to do), instead of waiting
  30 seconds and saying VexWard didn't catch it. It also says when the mouse or keyboard was used midway, and
  its own fake clipper no longer sets off a real alert.

**Alerts and baits**

- **Alerts say where the program came from.** VexWard reads the mark browsers leave on what they download
  (Windows' Mark of the Web, macOS's quarantine and "where from" attributes, the address Linux browsers,
  curl and wget record) on the program, the script it ran, or what started it, and shows the address in
  `vexward alerts show`, the popup and phone alerts. A program can fake that mark, so it's a lead, not proof.
- **Phone alerts name the computer**, for whoever gets alerts from more than one.
- **A fake profile inside your real Firefox** on Windows and macOS, as on Linux, and **saved git passwords**
  (`~/.git-credentials`) on Windows. Run `vexward setup` to add them to an existing install.
- **The Windows SSH key bait gets its own name per install**, like the other files. Existing installs keep
  theirs until `vexward bait rename`.
- **The after-a-detection checklist fits the computer:** no "reset Windows" on a Mac or Linux, and a clipper
  alert gets its own steps (check recent crypto transfers).

## v0.7.0

A click-through installer, VexWard on macOS and Linux, a bait for clippers, and a website:
[abetterantivirus.com](https://abetterantivirus.com).

**Installing**

- **`VexWard-Setup.exe`.** Download, double-click, answer two questions. It carries both the x64 and the Arm64
  program and installs the right one. Running it again repairs or upgrades VexWard without touching your
  settings. It can also install silently with options (see `installer/README.md`). The PowerShell one-liner
  still works.
- **VexWard shows up in Installed apps and the Start menu** as "A Better Antivirus", so you can find and
  uninstall it like any other program. The service keeps its low-profile name.

**macOS (early)**

- **VexWard runs on macOS 14 or newer**, Apple silicon and Intel. It sees a program open a bait a few
  milliseconds after the open (through Apple's `eslogger`). It freezes the program with `pid_suspend`,
  which the program's own user can't undo, closes its connections, and in Strict mode cuts the whole Mac off
  the internet while VexWard's own alerts still get out. It judges programs by their code signature and by what
  started them.
- **Copies made through Finder are traced back.** A script that has Finder copy a bait (Atomic's method)
  is found from Finder's own log and frozen. Finder's copy helper is frozen with it, but only then.
- **`VexWard-macOS.pkg`** is signed and notarized by Apple, so it opens without a warning. VexWard needs Full Disk
  Access: switch it on for "File Access Monitor" in System Settings. If iCloud syncs your Desktop and
  Documents, setup asks before planting decoys there, since they would show up on your other devices.
- **Not yet:** pausing a program inside its open before it reads (that needs an entitlement Apple hasn't
  granted yet), cutting just one program's internet, and the injected-code check.

**Linux (early)**

- **VexWard runs on Linux with systemd.** The kernel (fanotify) stops a program inside its `open()` of a bait
  until VexWard has judged it, so a stealer is frozen before it reads a byte. It's frozen in a control group its
  user can't thaw, cut off the internet (nftables), and in Strict mode the machine is isolated. Linux has no
  code signatures, so VexWard goes by who installed the program (a package, in folders only root can write) and
  by what started it: `cat` typed in your terminal is a warning, the same `cat` run by a script from a
  download is a stealer.
- **Desktop popups** with the same choices as on Windows, a decoy put back within a second of being deleted
  (naming whoever did it), trust for a scheduled backup pinned to its exact command, and the full set of
  baits including a fake Firefox profile.
- **Install** with `curl -fsSL https://raw.githubusercontent.com/vulnix0x4/a-better-antivirus/main/install.sh | sh`
  (it checks the release's signature first), or with the `.deb`, `.rpm` or tarball. `vexward update` works.

**Clipboard bait (Windows, off by default)**

- **`vexward clipboard on`** catches clippers: malware that swaps a wallet address you copy for the
  attacker's. While nobody is using the PC, VexWard puts a wallet address on the clipboard. A program that
  swaps it is frozen and your clipboard is put back. The addresses are real ones whose keys VexWard holds
  (`vexward clipboard key`). `vexward clipboard test` shows it catching a harmless fake clipper.
- **A frozen program no longer makes every copy wait.** While a frozen program owned the clipboard, copying
  anything took about 5 seconds. VexWard now takes the clipboard back from it.

**Fixes**

- **The service could crash at the moment it cut a frozen program's internet.** The program stayed frozen,
  but its internet block (and in Strict mode the PC's isolation) didn't happen. The cause was the Windows
  firewall library VexWard uses, which put data at addresses Go's memory manager doesn't allow; VexWard now carries
  a fixed copy of it.
- **A bait added a moment ago could be read without an alert,** if the read arrived before the service had
  taken in the new bait.
- **Removing a bait could leave its file behind for good,** where VexWard no longer knew about it: when a
  program that had just read it still had it open, or when the service's regular check was running at that
  moment and put it back. `vexward bait remove` now also says when it leaves a file in place, and why.
- **Messages no longer talk about Windows on macOS and Linux.**

## v0.6.0

Closing the ways around it. Every item here was a working bypass, found by going through VexWard the way a
stealer's author would. The fixes come with tests that replay the bypasses.

**Finding the baits without touching them**

- **VexWard's own files no longer give the baits away.** `C:\ProgramData\FileAccessMonitor` was readable by
  every program: `state.json` lists every bait, `config.json` every program you trusted and for which bait,
  the alerts and the log name baits too. One file read, and a stealer could walk around every tripwire. The
  folder is now for SYSTEM and administrators only (existing installs are tightened when the new service
  first starts). `vexward` without admin rights still shows whether you're protected, from a small summary the
  service publishes (health and counts; no paths, names or alerts). `vexward alerts`, `vexward bait list`,
  `vexward doctor` and the like now ask for admin. Alert popups get their alert handed over directly by the
  service instead of reading a file.
- **A fake "app installed" file no longer retires a decoy.** Decoys are retired when the real app turns up,
  and most of those apps install into your own profile, where no admin rights are needed: an empty
  `Discord\Update.exe` made VexWard delete its Discord decoy within five minutes. Eight empty files and a short
  wait removed most of the tripwires. Now only a file signed by the app's publisher counts (or one in Program
  Files); anything else is reported as an attempt to switch a bait off, and the decoy stays. A real
  retirement is a warning you hear about, not a quiet note, and a second one within a day is refused.
- **"The real app read its own decoy" needs the real install.** The genuine, signed `Discord.exe` copied to
  another folder (or run with a DLL of the attacker's next to it) counted as Discord and retired the decoy.
- **Baits pass for ordinary files.** A folder listing shows a file's properties without opening it. Planted
  baits had all three timestamps identical to the tick, sat in folders created a minute ago, belonged to
  "Administrators", and were the only files in Documents marked "don't index". All four are fixed (owner and
  indexing on existing installs too).
- **Fake browser databases look used.** `Login Data`, `Cookies`, `Web Data`, `key4.db` were empty databases
  of exactly 4096 bytes on every install. They're now real SQLite files with the browser's tables and a few
  rows, of a size that differs per install (existing installs are upgraded in place).
- **Every install names its baits differently.** VexWard is open source, so "skip `wallet recovery phrase.txt`"
  was a one-line bypass. New installs pick each file's name from a pool of what grabbers look for (and their
  own Firefox profile and LevelDB file names). Existing installs keep their names until you run
  `vexward bait rename`, which picks a new set and replants the baits under it.
- **Baits inside the browsers you do use.** Decoys are fake data for apps you *don't* have, so a stealer
  that first checks the app is really installed never opens one. VexWard now also plants a fake extra profile
  (`Profile 23` or so, next to `Default`) inside your real Chrome, Edge and Brave: stealers take every
  profile folder they find, and there "is it installed?" says yes. The browser only opens profiles it has
  listed, so it never touches the folder; if it ever takes it as a profile of its own, the bait is retired.
  The real browser reading a profile it doesn't know is a warning (something inside it is going through its
  data). On by default for new installs; existing ones get it the next time you run `vexward install` or
  `vexward configure`, or right away with `vexward bait add chrome-profile` (`edge-profile`, `brave-profile`).
- `vexward bait add` takes a catalog ID as well as a path, to switch on one bait without going through setup.

**Reading a bait without being seen**

- **Opening a bait "without waiting" no longer blinds instant freeze.** A program can ask Windows not to
  pause its open (`FILE_COMPLETE_IF_OPLOCKED`); then no thread is ever stuck and VexWard found no one. Windows
  will say which programs hold a file open, though, and that open can't read until VexWard lets go: the opener is
  now identified from that and frozen before it reads. Opening a bait that way is treated as what it is.
- **Reading through an execute-only mapping is logged.** A file opened for "execute" only can be mapped into
  memory and read there without read access ever being requested, which the audit rule didn't cover. It does
  now (existing baits get the new rule at the next start).
- **Reading through a hard link is recognised.** A hard link gives a bait a second name; the event then
  shows a path VexWard had never heard of. Baits are now recognised by the file's identity, also when the link
  was deleted again right after.
- Any of these tricks makes the reader **critical whatever it is**: signed, part of Windows, or trusted by
  you. *It's mine* on such an alert never trusts it permanently. For the rare backup or security tool that
  really reads files that way, an administrator can allow it by name: `vexward ignore add "<path>" --signer
  <publisher> --allow-tricks`.

**Escaping the response**

- **A frozen stealer stays frozen.** Any program running as you can resume a suspended process with one
  call, so a stealer with a second process un-froze itself. Frozen processes are now also held in a frozen
  job object that only the service can reach; `vexward resume` and `vexward release` have the service let go of it.
- **The whole stealer is frozen, not just the process that touched the bait:** the unsigned loader or script
  host that started it, and other running copies of the same file. A sweep split over several programs
  freezes all of them.
- **A stealer called `svchost.exe` can be frozen.** "Windows processes VexWard never touches" went by name, so
  naming your malware `svchost.exe`, `explorer.exe` or `conhost.exe` made it untouchable from any folder. It
  now takes the real file in the folder Windows keeps it in.
- **Sweeps split over several processes are sweeps.** Reading three apps' data counted per process: one
  process (or one Windows tool) per app never reached three. Reads are now also counted across programs.
- **A program is judged by the file that's running.** A running program can rename its own file and put a
  signed one at the old path; VexWard then verified the wrong file. Signature results are also no longer reused
  after the file at that path changed.
- **A copy of VexWard is not a disguise.** A reader with VexWard's own fingerprint was ignored completely: start a
  copy of `vexward.exe`, inject into it, read everything. Now only VexWard running as administrator is.
- **Sideloading is critical at the first bait.** A signed program in a user folder running an unsigned DLL
  from that same folder used to be a warning, like any signed program.
- **Running as you from a scheduled task isn't "a Windows service".** Such a task runs in session 0, which
  VexWard treated as services: no sweep detection, no injection check, and Windows programs counted as harmless.
- Unsigned programs inside the Windows folder are critical (parts of it are writable without admin rights),
  and Windows tools that copy or upload a file for you (`extrac32`, `replace`, `print`, `certreq`, `scp`,
  `ftp`, `clip`…) count as script hosts, as do `more.com` and `choice.exe`, which loaders run inside.

**Also**

- **Fix: `vexward test` could be used to run a program as administrator.** It wrote the fake stealer into your
  Temp folder under a guessable name and started it elevated, so anything running as you could swap the
  file in between. The file now has a random name, is locked and checked until it runs, and runs without
  admin rights (as a real stealer would). If the fake stealer itself fails to run, `vexward test` now says that
  instead of reporting that VexWard missed it.
- **Only administrators can send the service commands.** Windows lets every signed-in user send a service
  custom commands, and one of VexWard's starts a full health check: any program could keep the service busy
  checking itself instead of watching. Existing installs are tightened when the new service first starts.
- The service's description no longer says it watches decoy files, and the status summary anyone can read no
  longer says how VexWard is set to respond ("alerts only" or "still learning" told a stealer nothing would stop
  it). `vexward` without admin rights shows health and counts; the response settings need admin.
- VexWard says so when something keeps a bait open (which stops instant freeze from guarding it), and can no
  longer be locked out of a bait by changing the file's permissions.
- After a program lets go of a bait, instant freeze guards it again within a tenth of a second. It could
  take a full second, and an open in that gap wasn't paused (only logged).
- If the service is killed while something is frozen, what it froze is ended rather than left frozen with
  no way to thaw it.

## v0.5.4

- **A sweeping program is frozen before it gets the third app's data.** Instant freeze identifies who opened a
  bait by letting the open finish and seeing who wakes, so a program going through several apps' data was
  frozen just *after* opening the third, and a quick one (`find.exe` in a test) could read it and exit first.
  Now, when a program that already read two other apps' data is among those paused inside the open, it's
  frozen while still paused: it never gets the file.

## v0.5.3

- **Fix: instant freeze could blame the wrong program.** When VexWard itself read one of its baits (its health
  check does, a second after the service starts), instant freeze looked for whichever program woke at that
  moment but left VexWard's own threads out, so a program that happened to wake then could be reported as the
  opener and frozen for a read it never made. VexWard's own reads are now recognised and blamed on no one.
  Found through an intermittent end-to-end test failure.

## v0.5.2

- **Stealers that run on Java, Python or Node are stopped at the first bait.** A `.jar` "game" double-clicked
  on the Desktop runs as `javaw.exe`, which is signed, so its first reads only counted as suspicious and it was
  stopped by sweep detection at the third app's data. Now a signed runtime running a script or `.jar` from your
  Desktop, Downloads or Temp folder is critical, like an unsigned program there: frozen the moment it opens
  the first bait. Scripts elsewhere (your projects, tools installed with npm or pip) are unchanged. Found by
  running a real Java stealer against v0.5.1.

## v0.5.1

- **Fix: the frozen popup's question was back to front.** It asked "Did you expect it to read this?" with
  *Yes = Kill it*, so answering honestly that you expected it killed the program. It now asks "Kill it?"
  (*Yes* kills it, *No* means it's yours), with the same reminder that games, mods, cheats and cracks never
  need to read your data.

## v0.5.0

A new look, and a setup that takes a minute.

- **Setup, rethought.** *Recommended* asks two things (phone alerts, automatic updates) and uses the
  recommended baits and response; *Customize* asks everything. A review screen shows what's about to
  happen before anything is installed. Running setup again offers *Keep my settings* (repair/upgrade in
  place) or *Change settings*; `vexward configure` goes straight to changing them.
- **It ends with proof.** Setup sends a test to your phone when you've just set phone alerts up, then
  offers the safe test: a harmless fake stealer reads a bait and you watch VexWard freeze it.
- **Clearer progress and a summary.** Install steps show what each one did, and the summary card shows
  what you're protected with and the three commands worth knowing.
- **One design everywhere.** A new wordmark, one colour palette (adapts to light terminals), and a
  status line at the top of the dashboard: *Protected*, *Needs attention*, *Not protected* or
  *Responding to a threat*. Alert lists show plain words ("frozen · internet cut") and short IDs, alert
  details wrap to the window, the network section groups connections by destination and hides local
  ones, and "What now" lists `trust`, `kill` and `resume` for that alert.
- **`vexward --help`** groups commands by when you need them, most useful first.
- **The one-line installer** downloads quickly (no PowerShell progress bar), uses a fresh folder each time
  and removes it afterwards, explains what went wrong instead of dumping a PowerShell error, and makes
  `vexward` work in the same window right away.
- Windows paths in setup no longer lose their backslashes.
- **Fix: a stealer could be frozen twice.** When Windows logged the read faster than instant freeze finished
  checking the program's signature, both detection paths froze it and raised an alert each; one "unfreeze"
  then left it suspended. Now only one path ever freezes a process: the event log waits for an instant
  decision in progress, and instant freeze stands down for a process the event log already froze.

## v0.4.0

Catching stealers that hide inside other programs, and trust that malware can't reuse.

- **Sweep detection.** A process that reads several different apps' baits within 2 minutes (your password
  files count as one; browsers, Discord, wallets… each count on their own) is stopped as a stealer, whatever
  it is: signed, trusted by you, or part of Windows. This catches stealers injected into a legitimate
  program, which look like that program to every identity check. With instant freeze it's frozen before it
  can open the third.
- **Injected-code check.** When a Windows program reads a bait, VexWard looks inside it for a whole program
  running from memory that isn't backed by any file on disk, the footprint of process injection/hollowing.
  Found: critical, even if you trusted that program.
- **Windows programs are no longer trusted by default.** Before, any Microsoft-signed program under
  `C:\Windows` reading a bait was only noted, so a stealer hollowed into `AppLaunch.exe` or injected into
  `explorer.exe` raised no popup. Now Windows programs in your session are *suspicious* (Windows services and
  the preview pane stay quiet), and the .NET tools stealers hollow out most (AppLaunch, vbc, csc, jsc,
  aspnet_compiler, AddInProcess, cvtres, CasPol, ilasm) are critical, like RegAsm and MSBuild already were.
- **Trust is now as narrow as possible:**
  - covers only the bait(s) the program was seen reading;
  - unsigned programs are pinned to that exact file (SHA-256), not just its path;
  - script hosts and runtimes (`python.exe`, `powershell.exe`, `java.exe`…) are pinned to the exact command
    line, so trusting one script no longer trusts every script that runtime ever runs.
  Existing rules keep working as before (all baits).
- **The frozen popup asks the right question.** "Did you expect it to read this? Games, mods, cheats, cracks
  and "free" tools never need to, even ones you started yourself." Only signed programs can be trusted
  permanently in one click from it; anything else is unfrozen that once.
- **Repeat suppression no longer hides attacks:** script hosts/runtimes and critical alerts always notify.
- `vexward ignore list` and `vexward learn` show exactly what each rule covers.

## v0.3.0

- **One click to trust your own apps.** Every alert now asks "Is this program yours?". *It's mine* undoes
  whatever VexWard did and stops alerting on that program (rule pinned to its path and publisher). The frozen
  popup's "It's mine" now trusts the program too, instead of only unfreezing it. New `vexward trust <alert-id>`.
- **No more alert spam.** A program that keeps reading the same bait without being acted on pops up once
  every 12 hours, not on every launch. Everything is still in `vexward alerts`.
- **Learning mode never leaves you unprotected.** Critical threats (unsigned programs from user folders,
  script hosts) are stopped from the first minute; learning only holds back the response to merely
  suspicious programs. Setup only asks about it when it changes something (Strict, custom), and you get a
  notification when it ends.
- **Far fewer false positives from developer tools.** `~/.aws/credentials` is read by every AWS SDK on
  startup (OpenCode, Claude Code, VS Code, Terraform…). Signed programs doing that are now only logged;
  unsigned programs, script hosts and runtimes still trip it.

## v0.2.0

- **Automatic updates.** Setup now asks whether to keep VexWard up to date (default: yes). The service checks
  GitHub about once a day and only installs releases whose checksum list is signed with VexWard's release key
  (ed25519) and whose download matches the signed hash. It rolls back if the new version doesn't start,
  never downgrades, and waits until any incident is resolved.
- `vexward update` installs a new version by hand; `vexward update --check` only looks.
- `vexward install --auto-update=false` for unattended installs that shouldn't update themselves.
- The dashboard shows the running version and whether auto-update is on.
- Releases now include `SHA256SUMS.txt.sig`.
- Tested against a real Discord token stealer with Windows Defender off: frozen 158 ms after it read a fake
  Discord token ([video](docs/demo.mp4)).

**Upgrading from v0.1.0:** v0.1.0 can't update itself, so run the install command once more (your settings
are kept), and answer the new question about automatic updates.

## v0.1.0

First release: baits for 18 apps, instant freeze, Security-log backup detection, per-severity responses
(freeze, block, kill, isolate), phone alerts (ntfy, Discord, Pushover, email), canary tokens, learning mode,
full uninstall.
