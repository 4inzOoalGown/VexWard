# The app does what the CLI does

The owner's requirement: everything a person can do with `vexward` they can do
in the desktop app. The CLI stays (the app runs it for every action).

Each row is a user-facing command, subcommand, flag or `vexward configure`
step, with what the app reads it from (a bridge method, see CONTRACT.md)
and the `Act(kind, id, arg)` that does it. Every Act runs the installed
`vexward.exe … --json --yes`; secrets go to it on standard input, never on its
command line (where any program on the PC can read them).

## Everyday

| CLI | App reads | App does (Act) | Notes |
|---|---|---|---|
| `vexward`, `vexward status`, `status --once` | `Snapshot()` | | the Home screen is the dashboard |
| `vexward alerts`, `alerts --all` | `History()` (the newest 500) | | |
| `vexward alerts show <id>` | `Alert(id)` | | what a host program ran (`program.payload`), what it had loaded (`program.modules`), the chain that started it (`program.startChain`); `--json`: the whole alert |
| `vexward alerts json <id>` | | `alert-json` (id) | details: the alert file as is (for "Copy raw") |
| `vexward test` | | `test` | progress via `Progress()` |
| `vexward doctor` | | `doctor` | details: `{checks}`; a check, so an Act (it looks at the service, Windows auditing, every bait file's metadata) rather than a read on every refresh |
| `vexward doctor --fix` | | `doctor-fix` | details: `{fixed, checks}` |
| `vexward learn` (list) | `Trusted().suggestions`, `.learning` | | |
| `vexward learn` (tick several, trust them) | | `learn-trust` (arg: suggestion IDs, comma-separated) | new flag `vexward learn --trust <id,…>` |
| `vexward learn --extend N`, `--stop`, setup's "learning mode N days" | `Settings().learningUntil`, `Trusted().learning` | `learn-days` (arg `0`–`30`) | new flag `vexward learn --days N` (N days from now; 0 ends it). `--extend` adds to the current end; the app sets it from now, as setup does |

## When something trips

| CLI | App reads | App does (Act) | Notes |
|---|---|---|---|
| `vexward trust <id>` | `Alert(id).buttons`, `trustForGood` | `trust` (id) | |
| `vexward kill <id>` | | `kill` (id) | |
| `vexward resume <id>` | | `resume` (id) | |
| `vexward resume <id> --ignore` | | `trust` (id) | the same thing ("It's mine") |
| `vexward release` | | `release` ("") | |
| `vexward release <id>` | | `release` (id) | |
| `vexward report <id>`, `vexward reports` | `Alert(id).report`, `History()` | | the app is the report now: no browser page |
| `vexward autopsy <id>` | `Alert(id).report` (`sections` = what it prints) | | |
| `vexward autopsy <id> --now` | | `autopsy-now` (id) | then read `Alert(id)` again |
| `vexward export-ioc <id>` (`-o file`) | | `export-ioc` (id) | see "Where export-ioc writes" below; details `{path, ioc}` |
| `vexward ioc list <id>` | `Alert(id).report.addresses` (`n`, `takedown`) | | the numbers are the same |
| `vexward ioc webhook-delete <id> <n>` | `Alert(id).report.addresses[].takedown` | `webhook-delete` (id, arg: n) | "Shut down this webhook"; the page sends the number, never the address |
| `vexward ioc bot-report <id> <n>` | | `bot-report` (id, arg: n) | "Report this bot": details `{report}` (to copy and send) |
| `vexward alerts done <id> <n or step id> [--undo]` | `Alert(id).todo` | `step-done` / `step-undo` (id, arg: the step's id) | the ticks on "Do these now"; `vexward alerts show` and `vexward autopsy` show them too |

## Setup

| CLI | App reads | App does (Act) | Notes |
|---|---|---|---|
| `vexward bait list` | `Baits()` | | |
| `vexward bait catalog` | `Catalog()` | | |
| `vexward bait show <id>` | | `bait-show` (id) | |
| `vexward bait add <catalog id>`, setup's bait list (tick) | `Catalog()` | `bait-add` (id) | |
| `vexward bait add <path>` | | `bait-add-file` (arg: the path) | new flag `vexward bait add --file` (the argument is a path even if it looks like an ID); paths are checked (below) |
| `vexward bait remove <id>`, setup's bait list (untick) | | `bait-remove` (id) | catalog or custom |
| `vexward bait rename` | | `bait-rename` | |
| `vexward bait replant <id>` | `Baits().items[].replant`, `.replantWhy` | `bait-replant` (id) | fresh fake content under the same name, through the bait guard |
| `vexward ignore list` | `Trusted().rules` | | each rule has an `id` |
| `vexward ignore add <pattern> [--signer S] [--note N] [--allow-tricks]` | | `ignore-add` (arg: JSON `{path, signer, note, allowTricks}`) | pattern checked (below) |
| `vexward ignore remove <number>` | | `ignore-remove` (id: the rule's ID) | new: `ignore remove` also takes the rule's ID, which can't come to mean another rule the way a number can |
| `vexward preset`, `preset alert/balanced/strict`, setup's "What should happen" | `Settings().preset`, `.presets` | `preset` (arg) | |
| setup's "Custom" response (per tier) | `Settings().responses`, `.actions` | `responses` (arg: JSON `{warn, critical}`) | new: `vexward preset custom --warn a,b --critical a,b` |
| `vexward instant on/off` | `Settings().instant` | `instant` | |
| `vexward recorder on/off` | `Settings().recorder` | `recorder` | |
| `vexward clipboard on/off`, setup's "Detect clippers?" | `Settings().clipboard` | `clipboard` | |
| `vexward clipboard test` | | `clipboard-test` | |
| `vexward clipboard key <address>` | | `clipboard-key` (id: the address) | the key is shown in a window of the app's own (not the page); see "Secrets" |
| `vexward miners on/off`, setup's "Detect hidden crypto miners?" | `Settings().miners` | `miners` | |
| `vexward miners test` | | `miners-test` | |
| `vexward netshield`, `status` | `Settings().netshield`, `Snapshot().traps.netshield` | | Home's capsule, Settings › NetShield |
| `vexward netshield on/off`, setup's "Block harmful sites with NetShield?" | `Settings().netshield.on` | `netshield` (`on`/`off`) | |
| `vexward netshield lists`, `lists <list> on/off` | `Settings().netshield.lists` | `netshield-list` (id: the list, arg `on`/`off`) | |
| `vexward netshield allow/unallow <site>` | `Settings().netshield.allow`, `.recent` | `netshield-allow` / `netshield-unallow` (arg: the site) | checked in Go (`netshield.ParseSite`): a name, or an address with one |
| `vexward netshield pause [minutes/off]` | `Settings().netshield.pausedUntil` | `netshield-pause` (arg `1`–`1440` or `off`) | |
| `vexward netshield update` | `Settings().netshield.lists[].updated` | `netshield-update` | |
| `vexward netshield forget` | | `netshield-forget` | clears the recent blocks |
| `vexward netshield level [normal/strong/strict]` | `Settings().netshield.level`, `.levels` | `netshield-level` (arg) | |
| `vexward netshield block/unblock <site>` | `Settings().netshield.block` | `netshield-block` / `netshield-unblock` (arg: the site) | checked in Go (`netshield.ParseSite`) |
| `vexward netshield custom [add/remove <address>]` | `Settings().netshield.custom` | `netshield-custom` / `netshield-uncustom` (arg: the address) | checked in Go (`netshield.ParseListURL`): https only |
| `vexward undo`, `undo on/off`, `vexward install --undo` (Setup's `/UNDO=1`) | `Settings().undo`, `Snapshot().traps.undo` | `undo` (`on`/`off`) | Settings › Undo only (never offered by setup, the welcome tour or What's new); docs/ransomware-undo.md |
| `vexward undo now` | `Settings().undo.newest` | `undo-now` | |
| `vexward undo set --every/--keep/--cap` | `Settings().undo.everyHours`, `.keepDays`, `.capPercent` | `undo-every` / `undo-keep` / `undo-cap` | |
| `vexward undo preview <alert>` | `Alert().undo` | `undo-preview` (id: the alert) | the report's "Undo the damage" |
| `vexward undo restore <alert> [--plan <digest>] [--unsure]` | `Alert().undo.restored` | `undo-restore` (id: the alert, arg the preview's digest, `,unsure`) | `--path` and `--from` are terminal only |
| `vexward undo list` | | | terminal only (every copy on the disk, VexWard's and the system's) |
| `vexward update` | `Settings().update` | `update` | |
| `vexward update --check` | | `update-check` | |
| `vexward update auto on/off`, setup's "Keep it up to date" | `Settings().update.auto` | `auto-update` | |
| `vexward update channel stable/beta` | `Settings().update.beta` | `update-channel` | new: betas a few days early (docs/beta.md) |
| `vexward phone test` | | `phone-test` | |
| setup's phone alerts: ntfy (topic, server, token) | `Settings().phone.ntfy` (topic masked) | `phone-set` (arg: JSON, see CONTRACT.md) | new: `vexward phone set` reads the same JSON on standard input |
| setup's phone alerts: Discord webhook | `Settings().phone.discord` (only that it's set) | `phone-set` | |
| setup's phone alerts: Pushover (app token, user key) | `Settings().phone.pushover` | `phone-set` | |
| setup's phone alerts: email (SMTP host, port, TLS, username, password, to) | `Settings().phone.email` (no password) | `phone-set` | `implicitTls` true = TLS from the start (465), false = STARTTLS (587) |
| new: phone alerts by Telegram (your own bot's token; the chat is found) | `Settings().phone.telegram` (only that it's set, chat masked) | `phone-set` | `vexward phone set` |
| new: a second recipient (a parent, a partner, or a second way to you) | `Settings().phone.extra` | `phone-set` with `"slot": "extra"`, `phone-off` `extra` | `vexward phone off --extra` |
| setup's "Get alerts on your phone too?" → Not now | `Settings().phone.on` | `phone-off` | new: `vexward phone off` |
| setup's "Which alerts should reach your phone?" | `Settings().phone.minTier` | `phone-tier` (arg `info`/`warn`/`critical`) | new: `vexward phone tier` |
| (see the ntfy topic you set) | | `phone-reveal` | shown in a window of the app's own |
| `vexward phone weekly on/off` | `Settings().phone.weekly` | `weekly-summary` (arg `on`/`off`) | off unless switched on; needs phone alerts |
| `vexward tray on/off` (Windows) | `Settings().tray.on` | `tray` (arg `on`/`off`) | new: VexWard in the taskbar's corner (docs/tray.md); on unless switched off |
| `vexward open-at-startup on/off` (Windows) | `Settings().tray.openAtStartup` | `open-at-startup` (arg `on`/`off`) | new: VexWard's window as someone signs in; off unless switched on |
| `vexward alert-sound alarm/chime/off` | `Settings().attention.sound` | `alert-sound` (arg `alarm`/`chime`/`off`) | new: the notification's sound at a catch |
| `vexward alert-flash on/off` (Windows) | `Settings().attention.flash` | `alert-flash` (arg `on`/`off`) | new: the screen flashes at a catch; off unless switched on |
| `vexward full-scan on/off` | `Settings().checks.fullScan` | `full-scan` (arg `on`/`off`) | new: the monthly full scan with Defender or ClamAV; on unless switched off |
| `vexward full-scan now` | | | CLI only: it can take hours |
| `vexward self-test on/off` | `Settings().checks.selfTest` | `self-test` (arg `on`/`off`) | new: the weekly quiet self-test; on unless switched off |
| `vexward game-mode on/off` (Windows) | `Settings().attention.gameMode` | `game-mode` (arg `on`/`off`) | new: the popup waits while a game or film fills the screen; on unless switched off |
| setup's "Add canary tokens?" + email | `Settings().canary` | `canary-on` (arg: JSON `{email}`) | new: `vexward canary` (status), `vexward canary on` (email on standard input, or `--email` in a terminal) |
| setup's "Keep baits out of your Recent files?" | `Settings().cleanRecent` | `recent` (`on`/`off`) | new: `vexward recent on/off` |
| `vexward hide-baits on/off` (Windows) | `Settings().hideBaits` | `hide-baits` (arg `on`/`off`) | new: the bait documents hidden in Explorer; off unless switched on |
| setup's "Learning mode?" | see `learn-days` | | |
| `vexward configure` (the whole wizard) | all of the above | each step on its own | the app changes one thing at a time, as the CLI commands above do; nothing is reinstalled |
| `vexward uninstall` | | `uninstall` (""; runs `vexward uninstall --from-app`) | the app closes once it's done (and has shown the canary links) |
| `vexward uninstall --purge` | | `uninstall` (`purge`) | |

## Not in the app

| CLI | Why |
|---|---|
| `vexward install` (all its flags) | The app is installed by it (or by VexWard-Setup.exe); there's no app before VexWard is installed. Repairing an install is `doctor-fix`; every setting it takes is above. |
| `vexward configure`'s "Keep my settings" (repair/upgrade in place) | That's `vexward install --yes --keep-settings`, the setup program's job (it replaces the program files the app runs from). `doctor-fix` repairs what can be repaired while running. |
| `vexward service run` | the service itself |
| `vexward notify` | the service's popup and toast, run in your session |
| `vexward test-reader`, `test-clipper`, `test-miner` | the harmless fake stealer, clipper and miner the tests start |
| `vexward clipboard-guard`, `clipboard-free`, `clipboard-keeper` | the clipboard bait's helpers, started by the service |
| `vexward window-check` | the service's helper for the instant freeze |
| `vexward update apply` | the second half of an update, run by `vexward update` |
| `vexward notify --demo`, the hidden preview commands | for developers |
| `--json`, `--yes`, `--pause` | how the app runs the CLI |
| canary tokens off | not in the CLI either: once made, a token is in your baits and can only be switched off at canarytokens.org (the management links are in VexWard's secrets file; uninstalling prints them) |

## Where export-ioc writes

The app is elevated, so writing a file is writing it as an administrator.
A path from the page (or a Save dialog the page opens) would let anything
that can drive the page choose where an administrator writes. So the app
asks for `vexward export-ioc --downloads <id>`, which writes
`vexward-ioc-<id>.json` into the protected person's own Downloads folder
(`config.User.Downloads`), never overwriting anything (it creates a new
file, `vexward-ioc-<id> (2).json` and so on if the name is taken). The result
has the path (to show) and the file's contents (`details.ioc`, so the page
can offer Copy as well). Nothing is uploaded.

## What the app checks before the CLI runs

On top of the CLI's own checks (Command in act.go):

- IDs: alert IDs and bait IDs as before; a catalog bait must be in the
  catalog; a rule ID and a suggestion ID are 12 lowercase hex digits; an
  alert, planted bait or rule must exist.
- Custom bait paths: an absolute local path (`C:\…`), no `..`, no
  `\\?\` or network paths, no wildcards or control characters, at most 260
  characters, a file name at the end, and not in Windows, Program Files,
  ProgramData or VexWard's own folders.
- Ignore patterns: an absolute local path pattern (or `**\…`), no control
  characters or quotes, at most 400 characters, and the file name part
  must name something (`*.exe`, `*`, `**` refused). Signer and note: plain
  text, at most 200 characters.
- Phone settings: ntfy server a plain `https://` (or `http://`) address,
  topic `A–Z a–z 0–9 _ -` up to 64; Discord a `https://discord.com/api/webhooks/<id>/<token>`
  address; Pushover keys 30 letters and digits; a Telegram bot token
  `<digits>:<30–50 of A–Z a–z 0–9 _ ->`, its chat a number; email host a host name,
  port 1–65535, addresses plain `name@domain`, no line breaks anywhere.
- Canary email: a plain address. Clipboard key: a Bitcoin, Ethereum or Tron
  address's shape.
- Responses: only the five actions, no repeats.
- Addresses a caught program sent to: by their number in the alert (1 to
  999), never the address itself; the CLI reads the address from the
  alert's own file and checks it's a Discord webhook (or a Telegram bot for
  `bot-report`). Steps of "Do these now": a step's ID (12 lowercase hex).

## Secrets

- The page never gets a stored secret back: not the ntfy topic (masked)
  or token, the Discord webhook, Pushover's keys, the SMTP password, the
  canary management links, or a clipboard bait's private key. (The page's
  WebView2 processes run with the person's ordinary rights: see
  docs/app-phase0.md.)
- The two things a person may need to see whole (their ntfy topic, to
  subscribe on the phone; a bait address's private key, should money ever
  be sent to it) are shown by the app itself in a native window
  (`phone-reveal`, `clipboard-key`); the page only learns it was shown.
- Secrets the page sends (`phone-set`, `canary-on`) reach the CLI on
  standard input, as JSON, never on its command line.
- `phone-set` with a secret field left empty keeps the stored one, when
  the channel is the same kind as now (so the form can be saved without
  typing the password again).
