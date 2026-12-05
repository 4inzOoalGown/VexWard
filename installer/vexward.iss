; VexWard-Setup.exe: the "Next, Next, Finish" way to install VexWard.
;
;
; This is a front end for VexWard's own installer, not a second one. It asks no
; questions: it runs
;
;     vexward.exe install --yes --keep-settings ...
;
; which protects the PC with the recommended baits, the Balanced response and
; automatic updates. The optional extras (phone alerts, the clipboard and
; miner traps, NetShield) stay off: the VexWard app's welcome tour offers them
; the first time it opens, which is what Setup's last page does (vexward install
; leaves it what to ask: internal/tour). Ransomware undo stays off too and is
; never offered: it uses disk space, so it's turned on in the app's
; Settings > Undo only. Options on
; Setup's command line (/NTFYTOPIC=, /MINERS=, ...: for IT) are passed on, and
; the tour doesn't ask those again; /UNDO=1 is IT's explicit way to turn undo
; on at install.
;
; from the copy it carries. VexWard does everything itself: it copies itself to
; Program Files, creates the service, plants the baits, and adds its own entry
; to Windows' "Installed apps" list and the Start menu. So this program
; installs no files and registers no uninstaller: uninstalling is always
; `vexward uninstall`, whichever way VexWard was installed. (While it runs, it keeps
; what it runs in a folder of its own in Program Files: see Stage.)
;
; Build it with `go run ./installer/build` (see installer/README.md), which
; passes these:
;
;   /DAppVersion=v1.2.3         the version of the vexward.exe inside
;   /DAppVersionNumeric=1.2.3   the same as numbers, for the file properties
;   /DBinDir=<folder>           holds vexward-amd64.exe and vexward-arm64.exe, and the
;                               desktop app: vexward-app-amd64.exe, vexward-app-arm64.exe
;   /DSha256_<file>_<arch>=...  the SHA-256 of each file in BinDir, and
;   /DSha256_pools=...          of miner-pools.txt: Setup checks its copies
;                               against them before running anything (RunVexWard)
;   /DOutDir=<folder>           where VexWard-Setup.exe goes
;   /DPreview                   a look-only build: it carries no vexward.exe and
;                               can't install anything (see README.md)

#ifndef AppVersion
  #error AppVersion is not set. Build with: go run ./installer/build
#endif
#ifndef AppVersionNumeric
  #define AppVersionNumeric "0.0.0"
#endif
#ifndef OutDir
  #define OutDir "."
#endif
#ifndef Preview
  #ifndef BinDir
    #error BinDir is not set. Build with: go run ./installer/build
  #endif
  #if !FileExists(AddBackslash(BinDir) + "vexward-amd64.exe") || !FileExists(AddBackslash(BinDir) + "vexward-arm64.exe")
    #error BinDir must hold vexward-amd64.exe and vexward-arm64.exe
  #endif
  #if !FileExists(AddBackslash(BinDir) + "vexward-app-amd64.exe") || !FileExists(AddBackslash(BinDir) + "vexward-app-arm64.exe")
    #error BinDir must hold vexward-app-amd64.exe and vexward-app-arm64.exe
  #endif
  #if !Defined(Sha256_vexward_amd64) || !Defined(Sha256_vexward_arm64) || !Defined(Sha256_vexward_app_amd64) || !Defined(Sha256_vexward_app_arm64) || !Defined(Sha256_pools)
    #error The files' SHA-256 aren't set. Build with: go run ./installer/build
  #endif
#endif

; The miner trap's list of mining pools: plain data, installed next to vexward.exe
; (internal/minertrap/pools.go says why it isn't inside the program).
#define PoolsFile "..\internal\minertrap\miner-pools.txt"
#ifndef Preview
  #if !FileExists(AddBackslash(SourcePath) + PoolsFile)
    #error internal\minertrap\miner-pools.txt is missing
  #endif
#endif

#define AppName "VexWard"
#define AppURL "https://github.com/4inzOoalGown/VexWard"
; Where VexWard puts itself (internal/paths). Low-profile names, on purpose.
#define ProgramDir "{commonpf}\File Access Monitor"
#define InstalledExe ProgramDir + "\vexward.exe"
#define InstalledApp ProgramDir + "\vexward-app.exe"
; before v0.12.4 the command was only aba.exe
#define LegacyExe ProgramDir + "\aba.exe"
#define DataDir "{commonappdata}\FileAccessMonitor"

[Setup]
AppId=ABA-Setup
AppName={#AppName}
AppVersion={#AppVersion}
AppVerName={#AppName} {#AppVersion}
AppPublisher=4inzOoalGown (based on A Better Antivirus)
AppPublisherURL={#AppURL}
AppSupportURL={#AppURL}/issues
VersionInfoVersion={#AppVersionNumeric}
VersionInfoProductName={#AppName}
VersionInfoDescription={#AppName} Setup
VersionInfoProductTextVersion={#AppVersion}

OutputDir={#OutDir}
#ifdef Preview
OutputBaseFilename=VexWard-Setup-preview
PrivilegesRequired=lowest
#else
OutputBaseFilename=VexWard-Setup
PrivilegesRequired=admin
#endif

; VexWard is built for 64-bit Windows 10 and 11, x64 and Arm64. Setup itself is a
; 32-bit program that runs on both; "64-bit install mode" makes {commonpf} the
; real Program Files folder.
MinVersion=10.0
ArchitecturesAllowed=x64os or arm64
ArchitecturesInstallIn64BitMode=x64os or arm64

; VexWard installs and uninstalls itself. Nothing for Inno Setup to put on disk,
; nothing for it to undo.
CreateAppDir=no
Uninstallable=no
CreateUninstallRegKey=no
CloseApplications=no
RestartApplications=no

; The look of the VexWard app: always dark, VexWard's near-black page, its ice-blue
; gem in the corner and the tripwire web of glowing baits on the first and
; last page (installer/art, README.md there says how it's made). Several
; sizes of each picture: Setup picks the one that fits this screen's scaling,
; so it stays sharp from 100% to 250%. In a Windows high-contrast theme Inno
; Setup drops the custom colors and uses the theme's own.
WizardStyle=modern dark hidebevels includetitlebar
WizardBackColor=#0b0c0b
WizardImageFile=art\welcome-202.png,art\welcome-269.png,art\welcome-336.png,art\welcome-403.png,art\welcome-534.png
WizardImageBackColor=#0b0c0b
WizardSmallImageFile=art\header-58.png,art\header-77.png,art\header-97.png,art\header-116.png,art\header-159.png
WizardSmallImageBackColor=none
SetupIconFile=art\vexward-setup.ico
DisableWelcomePage=no
DisableReadyPage=yes
ShowLanguageDialog=no
SetupMutex=ABA-Setup-Running,Global\ABA-Setup-Running
Compression=lzma2/max
; Each vexward.exe is compressed on its own: only one of them is ever unpacked.
SolidCompression=no

; Setup speaks the language Windows is shown in (LanguageDetectionMethod's
; default), English when it isn't one of these. Inno Setup's own words come
; from its official translations; VexWard's are in installer\messages.iss
; (docs/translations.md has the glossary).
[Languages]
Name: "en"; MessagesFile: "compiler:Default.isl"
Name: "es"; MessagesFile: "compiler:Languages\Spanish.isl"
Name: "ptbr"; MessagesFile: "compiler:Languages\BrazilianPortuguese.isl"
Name: "fr"; MessagesFile: "compiler:Languages\French.isl"
Name: "de"; MessagesFile: "compiler:Languages\German.isl"

#include "messages.iss"

#ifndef Preview
[Files]
; Byte for byte the vexward_<version>_windows_<arch>.exe files of the same release.
Source: "{#AddBackslash(BinDir)}vexward-amd64.exe"; Flags: dontcopy
Source: "{#AddBackslash(BinDir)}vexward-arm64.exe"; Flags: dontcopy
; vexward install puts it in place, from next to the vexward.exe it runs.
Source: "{#PoolsFile}"; Flags: dontcopy
; The desktop app, byte for byte the vexward-app_<version>_windows_<arch>.exe
; files; vexward install puts it next to vexward.exe, from next to the vexward.exe it runs.
Source: "{#AddBackslash(BinDir)}vexward-app-amd64.exe"; Flags: dontcopy
Source: "{#AddBackslash(BinDir)}vexward-app-arm64.exe"; Flags: dontcopy

[Run]
; Offered on the last page. A first install opens the app: its welcome tour
; shows VexWard, offers the extras Setup left off, and ends with the safe test.
; The app needs administrator rights, which Setup has: it opens without
; another prompt.
Filename: "{#InstalledApp}"; Description: "{cm:VexWardOpen}"; Flags: postinstall nowait skipifsilent runascurrentuser; Check: AppReady and Fresh
Filename: "{#InstalledApp}"; Description: "{cm:VexWardOpen}"; Flags: postinstall nowait skipifsilent unchecked runascurrentuser; Check: AppReady and not Fresh
; Without the app (or WebView2): the safe test in a terminal window
; (--elevated-pause keeps it open to read the result), and the dashboard.
Filename: "{#InstalledExe}"; Parameters: "test --elevated-pause"; Description: "{cm:VexWardRunTest}"; Flags: postinstall nowait skipifsilent runascurrentuser; Check: not AppReady
Filename: "{#InstalledExe}"; Description: "{cm:VexWardDashboard}"; Flags: postinstall nowait skipifsilent unchecked; Check: not AppReady
#else
[Run]
; Look-only build: the same boxes, wired to nothing.
Filename: "{sys}\cmd.exe"; Parameters: "/c rem"; Description: "{cm:VexWardOpen}"; Flags: postinstall nowait skipifsilent runhidden; Check: AppReady
Filename: "{sys}\cmd.exe"; Parameters: "/c rem"; Description: "{cm:VexWardRunTest}"; Flags: postinstall nowait skipifsilent runhidden; Check: not AppReady
#endif

[Code]
const
  BundledVersion = '{#AppVersion}';
  // Microsoft Edge WebView2, which draws the app's window: its client key
  // (the same for every channel of the Evergreen runtime), and Microsoft's
  // link to the Evergreen bootstrapper, a small installer that fetches the
  // rest.
  WebView2Client = 'SOFTWARE\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}';
  WebView2Bootstrapper = 'https://go.microsoft.com/fwlink/p/?LinkId=2124703';
  // Where Windows keeps the state of Smart App Control and S mode (see
  // AppControlCheck).
  CIPolicyKey = 'SYSTEM\CurrentControlSet\Control\CI\Policy';
  // A release's place after its betas (ParseVersion): above any beta number.
  ReleaseRank = 1000000;

var
  // What's on this PC already (worked out once, in InitializeSetup).
  Existing: Boolean;        // VexWard is set up here: keep its settings, change nothing
  ExistingVersion: String;  // '' if there is no vexward.exe, '?' if it wouldn't say
  IsUpgrade: Boolean;       // the installed version is older than this one

  ChangesLink: TNewStaticText; // "What Setup changes on your PC", on the first page
  ProgressPage: TOutputProgressWizardPage;
  NeedWebView2: Boolean;    // no machine-wide WebView2 runtime (worked out in InitializeSetup)

  // Filled in while vexward.exe install runs.
  StepsDone, StepsExpected: Integer;
  LastStepLine: String;  // the last "<mark> <step> <detail>" line
  Warnings: String;      // steps that didn't work but don't stop setup
  StageDir: String;      // where Setup's own programs are checked and run from (see Stage)

function BCryptGenRandom(hAlgorithm: Cardinal; var Buffer: Cardinal; cbBuffer, dwFlags: Cardinal): Integer;
  external 'BCryptGenRandom@bcrypt.dll stdcall';

// ---- small helpers ----

function YesNo(B: Boolean): String;
begin
  if B then Result := 'yes' else Result := 'no';
end;

function Param(const Name, Default: String): String;
begin
  Result := Trim(ExpandConstant('{param:' + Name + '|' + Default + '}'));
end;

// OnlyChars reports whether S is 1 to MaxLen characters, all of them in Allowed.
// Every answer that ends up on vexward.exe's command line goes through this, so
// nothing typed into Setup (or passed to it) can add or change an option.
function OnlyChars(const S, Allowed: String; MaxLen: Integer): Boolean;
var
  I: Integer;
begin
  Result := (Length(S) >= 1) and (Length(S) <= MaxLen);
  if Result then
    for I := 1 to Length(S) do
      if Pos(S[I], Allowed) = 0 then begin
        Result := False;
        Exit;
      end;
end;

function ValidTopic(const S: String): Boolean;
begin
  Result := OnlyChars(S, 'abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_', 64);
end;

// ParseVersion reads vX.Y.Z or vX.Y.Z-beta.N (the only forms releases use),
// numbers without leading zeros.
// D is N for a beta and ReleaseRank for the release itself, so a beta comes
// before its release (docs/beta.md). Anything else, like a development
// build, can't be compared.
function ParseVersion(S: String; var A, B, C, D: Integer): Boolean;
var
  P, I, N: Integer;
  Part, Pre: String;
  V: array[0..2] of Integer;
begin
  Result := False;
  S := Trim(S);
  if (Length(S) < 2) or (S[1] <> 'v') then
    Exit;
  Delete(S, 1, 1);
  D := ReleaseRank;
  P := Pos('-', S);
  if P > 0 then begin
    Pre := Copy(S, P + 1, Length(S));
    S := Copy(S, 1, P - 1);
    if Copy(Pre, 1, 5) <> 'beta.' then
      Exit;
    Delete(Pre, 1, 5);
    if not OnlyChars(Pre, '0123456789', 6) then
      Exit;
    if Copy(Pre, 1, 1) = '0' then
      Exit;
    D := StrToIntDef(Pre, 0);
    if D < 1 then
      Exit;
  end;
  for I := 0 to 2 do begin
    P := Pos('.', S);
    if I < 2 then begin
      if P = 0 then
        Exit;
      Part := Copy(S, 1, P - 1);
      Delete(S, 1, P);
    end else begin
      if P <> 0 then
        Exit;
      Part := S;
    end;
    if not OnlyChars(Part, '0123456789', 6) then
      Exit;
    if (Length(Part) > 1) and (Copy(Part, 1, 1) = '0') then
      Exit;
    N := StrToIntDef(Part, -1);
    if N < 0 then
      Exit;
    V[I] := N;
  end;
  A := V[0];
  B := V[1];
  C := V[2];
  Result := True;
end;

// CompareVersions: -1 if X is older than Y, 0 if the same, 1 if newer.
// Comparable is False if either isn't a release or beta version.
function CompareVersions(const X, Y: String; var Comparable: Boolean): Integer;
var
  A1, B1, C1, D1, A2, B2, C2, D2: Integer;
begin
  Result := 0;
  Comparable := ParseVersion(X, A1, B1, C1, D1) and ParseVersion(Y, A2, B2, C2, D2);
  if not Comparable then
    Exit;
  if A1 <> A2 then begin
    if A1 < A2 then Result := -1 else Result := 1;
  end else if B1 <> B2 then begin
    if B1 < B2 then Result := -1 else Result := 1;
  end else if C1 <> C2 then begin
    if C1 < C2 then Result := -1 else Result := 1;
  end else if D1 <> D2 then begin
    if D1 < D2 then Result := -1 else Result := 1;
  end;
end;

function ProgramDir: String;
begin
  Result := ExpandConstant('{#ProgramDir}');
end;

// InstalledVersion asks the installed vexward.exe for its version ("A Better
// Antivirus v1.2.3"). It lives in Program Files, which only administrators can
// change, and --version needs no rights and changes nothing.
function InstalledVersion: String;
var
  Exe, Line: String;
  Code: Integer;
  Output: TExecOutput;
begin
  Result := '';
  Exe := ExpandConstant('{#InstalledExe}');
  if not FileExists(Exe) then
    Exe := ExpandConstant('{#LegacyExe}');
  if not FileExists(Exe) then
    Exit;
  Result := '?';
  try
    if ExecAndCaptureOutput(Exe, '--version', '', SW_SHOWNORMAL, ewWaitUntilTerminated, Code, Output) and
       (Code = 0) and (GetArrayLength(Output.StdOut) > 0) then begin
      Line := Trim(Output.StdOut[0]);
      if RPos(' ', Line) > 0 then
        Result := Copy(Line, RPos(' ', Line) + 1, Length(Line));
    end;
  except
    Log('Could not ask the installed vexward.exe for its version: ' + GetExceptionMessage);
  end;
end;

// ---- Microsoft Edge WebView2, for the app ----

// WebView2Version is the version of the WebView2 runtime installed under
// Root, or '' if there is none. Microsoft's way to tell ("Detect if a
// WebView2 Runtime is already installed"): the pv value under the client key
// is there and isn't empty or 0.0.0.0. A machine-wide runtime is registered
// in the 32-bit part of HKLM (WOW6432Node), one for a single person in HKCU.
function WebView2Version(Root: Integer): String;
begin
  if not RegQueryStringValue(Root, WebView2Client, 'pv', Result) then
    Result := '';
  if Result = '0.0.0.0' then
    Result := '';
end;

// The app uses only the machine-wide runtime (in Program Files, which only
// administrators can change: see internal/appsec), so a runtime installed for
// one person doesn't count.
function MachineWebView2: String;
begin
  Result := WebView2Version(HKLM32);
end;

// AppReady: the app is installed and has its WebView2, so the last page can
// offer to open it.
function AppReady: Boolean;
begin
#ifdef Preview
  Result := not NeedWebView2;
#else
  Result := FileExists(ExpandConstant('{#InstalledApp}')) and (MachineWebView2 <> '');
#endif
end;

// ---- what Windows lets run ----

// CIPolicy reads one of Windows' code integrity settings (0 if it isn't set).
function CIPolicy(const Name: String): Cardinal;
var
  Root: Integer;
  Value: Cardinal;
begin
  Result := 0;
  Root := HKLM;
  if IsWin64 then
    Root := HKLM64;
  if RegQueryDWordValue(Root, CIPolicyKey, Name, Value) then
    Result := Value;
end;

// AppControlText is what to tell someone whose Windows refused to start one
// of VexWard's programs: Smart App Control (or a company's app policy) blocks
// programs it doesn't know, and VexWard's aren't signed yet.
function AppControlText: String;
begin
  Result := CustomMessage('VexWardAppControl');
end;

// AppControlCheck runs before anything else: S mode can't run VexWard at all,
// and Smart App Control will most likely block it. Said plainly, before
// Setup gets to a confusing failure. /PREVIEWSAC=1 (on) or 2 (evaluating)
// and /PREVIEWSMODE=1 pretend, in the look-only build.
function AppControlCheck: Boolean;
var
  SacState: Cardinal;
  SMode: Boolean;
begin
  Result := True;
#ifdef Preview
  SacState := StrToIntDef(Param('PREVIEWSAC', '0'), 0);
  SMode := Param('PREVIEWSMODE', '0') = '1';
#else
  SacState := CIPolicy('VerifiedAndReputablePolicyState');
  SMode := CIPolicy('SkuPolicyRequired') = 1;
#endif
  Log('Smart App Control: ' + IntToStr(SacState) + ' (0 off, 1 on, 2 evaluating). S mode: ' + YesNo(SMode) + '.');
  if SMode then begin
    SuppressibleMsgBox(CustomMessage('VexWardSMode'), mbError, MB_OK, IDOK);
    Log('Stopping: S mode.');
    Result := False;
    Exit;
  end;
  if SacState = 1 then begin
    // Asked, not stopped: Windows may know VexWard by now. A silent install tries.
    if SuppressibleMsgBox(CustomMessage('VexWardSacAsk'),
         mbConfirmation, MB_YESNO or MB_DEFBUTTON2, IDYES) <> IDYES then begin
      Log('Stopping: Smart App Control is on and trying anyway was not chosen.');
      Result := False;
    end;
  end;
end;

// ---- what is on this PC already ----

function InitializeSetup: Boolean;
var
  Comparable: Boolean;
  Order: Integer;
#ifdef Preview
  State: String;
#endif
begin
  Result := AppControlCheck;
  Existing := False;
  IsUpgrade := False;
  if not Result then
    Exit;

#ifdef Preview
  // Look-only build: pretend, as told by /PREVIEWSTATE=fresh|upgrade|repair|newer|unknown.
  State := Lowercase(Param('PREVIEWSTATE', 'fresh'));
  ExistingVersion := '';
  if State = 'upgrade' then ExistingVersion := 'v0.0.1';
  if State = 'repair' then ExistingVersion := BundledVersion;
  if State = 'newer' then ExistingVersion := 'v999.0.0';
  if State = 'unknown' then ExistingVersion := 'dev';
  Existing := ExistingVersion <> '';
  NeedWebView2 := Lowercase(Param('PREVIEWWEBVIEW2', 'there')) = 'missing';
#else
  // VexWard counts as set up when its settings file exists (the same test VexWard
  // itself uses). `vexward uninstall` removes that file.
  Existing := FileExists(ExpandConstant('{#DataDir}\config.json'));
  ExistingVersion := InstalledVersion;
  NeedWebView2 := MachineWebView2 = '';
  Log('WebView2 runtime: machine-wide "' + MachineWebView2 + '", for this user only "' + WebView2Version(HKCU) + '".');
#endif
  Log('Already set up: ' + YesNo(Existing) + '. Installed version: "' + ExistingVersion + '". This installer: ' + BundledVersion + '.');

  if ExistingVersion = '' then
    Exit; // no vexward.exe on this PC: nothing to compare with

  Order := CompareVersions(ExistingVersion, BundledVersion, Comparable);
  if Comparable and (Order > 0) then begin
    // Never replace a newer version with an older one.
    SuppressibleMsgBox(FmtMessage(CustomMessage('VexWardNewer'), [ExistingVersion, BundledVersion]), mbInformation, MB_OK, IDOK);
    Log('Stopping: the installed version is newer.');
    Result := False;
    Exit;
  end;
  if not Comparable and (ExistingVersion <> BundledVersion) then begin
    // A development build on one side or the other. Don't guess: ask. With
    // message boxes switched off (a silent install) the answer is No.
    if SuppressibleMsgBox(FmtMessage(CustomMessage('VexWardCantCompare'), [ExistingVersion, BundledVersion]),
         mbConfirmation, MB_YESNO or MB_DEFBUTTON2, IDNO) <> IDYES then begin
      Log('Stopping: the versions can''t be compared and replacing was not confirmed.');
      Result := False;
      Exit;
    end;
  end;
  IsUpgrade := Comparable and (Order < 0);
end;


// Fresh: nothing is set up here yet (the last page opens the app's tour).
function Fresh: Boolean;
begin
  Result := not Existing;
end;

// ---- what Setup passes on ----
// Setup asks nothing. Whatever is on its command line (for IT: silent
// installs, but a double-click with options counts the same) is passed on;
// what isn't, vexward install leaves off, and the app's welcome tour asks.

// WantWebView2: Setup fetches WebView2 for the app when it's missing, unless
// /WEBVIEW2=0.
function WantWebView2: Boolean;
begin
  Result := Param('WEBVIEW2', '1') = '1';
end;

// ShieldParam is /NETSHIELD= as given ('' when it isn't): lists separated by
// commas, or default, all, off (1 and 0 mean default and off).
function ShieldParam: String;
begin
  Result := Lowercase(Param('NETSHIELD', ''));
  if Result = '1' then
    Result := 'default'
  else if Result = '0' then
    Result := 'off';
end;

// OnOffArgument is --Flag=true or --Flag=false for /Name=1 or 0, and ''
// when /Name isn't given: left as it is (off on a first install, and the
// app's tour asks).
function OnOffArgument(const Flag, Name: String): String;
begin
  Result := '';
  if Param(Name, '') = '1' then
    Result := ' --' + Flag + '=true'
  else if Param(Name, '') = '0' then
    Result := ' --' + Flag + '=false';
end;

function ParamPreset: String;
begin
  Result := Lowercase(Param('PRESET', 'balanced'));
end;

function ParamLearning: String;
begin
  // The terminal setup's Recommended path starts without a learning period
  // (it only matters with the strict preset).
  Result := Param('LEARNING', '0');
end;

// VexWardArguments is the command line for vexward.exe install. --keep-settings is
// always there: if VexWard turns out to be set up already, it keeps what it has
// and the rest is ignored, so Setup can never reset anyone's settings.
function VexWardArguments: String;
begin
  Result := 'install --yes --keep-settings --preset ' + ParamPreset + ' --learning ' + ParamLearning;
  // Automatic updates are on unless /AUTOUPDATE=0 (given: the tour doesn't ask).
  Result := Result + OnOffArgument('auto-update', 'AUTOUPDATE');
  if Param('NTFYTOPIC', '') <> '' then
    Result := Result + ' --ntfy-topic ' + Param('NTFYTOPIC', '');
  Result := Result + OnOffArgument('clippers', 'CLIPPERS') + OnOffArgument('miners', 'MINERS');
  Result := Result + OnOffArgument('undo', 'UNDO');
  if ShieldParam <> '' then
    Result := Result + ' --netshield=' + ShieldParam;
  if Param('CANARYEMAIL', '') <> '' then
    Result := Result + ' --canary-email ' + Param('CANARYEMAIL', '');
  if Param('BAITS', '') <> '' then
    Result := Result + ' --baits ' + Param('BAITS', '');
  // /USER=: the account to protect, named by whoever runs Setup (IT, an
  // administrator). Without it: the person signed in where Setup runs, or
  // whom VexWard protects already.
  if Param('USER', '') <> '' then
    Result := Result + ' --user "' + Param('USER', '') + '"';
end;

// CheckParameters refuses anything on Setup's command line that isn't plainly
// a preset name, a number, an email address or a list of bait names.
function CheckParameters: String;
var
  P: String;
begin
  Result := '';
  P := ParamPreset;
  if (P <> 'alert') and (P <> 'balanced') and (P <> 'strict') then
    Result := CustomMessage('VexWardOptPreset');
  if not OnlyChars(ParamLearning, '0123456789', 3) then
    Result := CustomMessage('VexWardOptLearning');
  P := Param('AUTOUPDATE', '');
  if (P <> '') and (P <> '0') and (P <> '1') then
    Result := CustomMessage('VexWardOptAutoupdate');
  P := Param('CLIPPERS', '');
  if (P <> '') and (P <> '0') and (P <> '1') then
    Result := CustomMessage('VexWardOptClippers');
  P := Param('MINERS', '');
  if (P <> '') and (P <> '0') and (P <> '1') then
    Result := CustomMessage('VexWardOptMiners');
  P := Param('UNDO', '');
  if (P <> '') and (P <> '0') and (P <> '1') then
    Result := CustomMessage('VexWardOptUndo');
  P := ShieldParam;
  if (P <> '') and not OnlyChars(P, 'abcdefghijklmnopqrstuvwxyz,', 200) then
    Result := CustomMessage('VexWardOptNetshield');
  P := Param('WEBVIEW2', '1');
  if (P <> '0') and (P <> '1') then
    Result := CustomMessage('VexWardOptWebview2');
  P := Param('NTFYTOPIC', '');
  if (P <> '') and not ValidTopic(P) then
    Result := CustomMessage('VexWardOptNtfy');
  P := Param('CANARYEMAIL', '');
  if (P <> '') and (not OnlyChars(P, 'abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789@._+-', 254) or (Pos('@', P) < 2) or (P[1] = '-')) then
    Result := CustomMessage('VexWardOptCanary');
  P := Param('BAITS', '');
  if (P <> '') and (not OnlyChars(P, 'abcdefghijklmnopqrstuvwxyz0123456789-,', 2000) or (P[1] = '-')) then
    Result := CustomMessage('VexWardOptBaits');
  P := Param('USER', '');
  if (P <> '') and (not OnlyChars(P, 'abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789 ._-@\', 104) or (P[1] = '-')) then
    Result := CustomMessage('VexWardOptUser');
end;

// ---- what changes ----

// RtfText escapes S for the RTF in the "what changes" window: \ { } get a
// backslash, and every character past ASCII is written as \uN? so accented
// words (Setup's five languages) read right whatever the PC's code page is.
function RtfText(const S: String): String;
var
  I, C: Integer;
begin
  Result := '';
  for I := 1 to Length(S) do
  begin
    C := Ord(S[I]);
    if (S[I] = '\') or (S[I] = '{') or (S[I] = '}') then
      Result := Result + '\' + S[I]
    else if C > 127 then
    begin
      if C > 32767 then
        C := C - 65536;
      Result := Result + '\u' + IntToStr(C) + '?';
    end
    else
      Result := Result + S[I];
  end;
end;

// One "what changes" entry: a bold heading and a sentence or two under it.
function RtfItem(const Heading, Body: String): String;
begin
  Result := '\b ' + RtfText(Heading) + '\b0\par ' + RtfText(Body) + '\par\par ';
end;

// ChangesText is the README's "What gets changed on your PC" table in sentences.
function ChangesText: String;
begin
  Result := '{\rtf1\ansi ' +
    RtfText(CustomMessage('VexWardChIntro')) + '\par\par ' +
    RtfItem(CustomMessage('VexWardChProgram'), FmtMessage(CustomMessage('VexWardChProgramText'), [ProgramDir])) +
    RtfItem(CustomMessage('VexWardChService'), CustomMessage('VexWardChServiceText')) +
    RtfItem(CustomMessage('VexWardChBaits'), CustomMessage('VexWardChBaitsText')) +
    RtfItem(CustomMessage('VexWardChSetting'), CustomMessage('VexWardChSettingText')) +
    RtfItem(CustomMessage('VexWardChData'), FmtMessage(CustomMessage('VexWardChDataText'), [ExpandConstant('{#DataDir}')])) +
    RtfItem(CustomMessage('VexWardChStart'), CustomMessage('VexWardChStartText')) +
    RtfItem(CustomMessage('VexWardChFirewall'), CustomMessage('VexWardChFirewallText')) +
    RtfItem(CustomMessage('VexWardChPools'), CustomMessage('VexWardChPoolsText')) +
    RtfItem(CustomMessage('VexWardChDns'), CustomMessage('VexWardChDnsText')) +
    RtfItem(CustomMessage('VexWardChNet'), CustomMessage('VexWardChNetText')) +
    RtfText(CustomMessage('VexWardChOutro')) + '\par }';
end;


// ---- the look (the colors and pictures are in [Setup]) ----

// The first and the last page open with a big headline, like the app's
// "Protected", with the text right under it. Called when the page shows:
// Setup lays these pages out again each time.
procedure Headline(Title, Body: TNewStaticText);
var
  Bottom: Integer;
begin
  Bottom := Body.Top + Body.Height;
  Title.Font.Name := 'Segoe UI Semibold';
  Title.Font.Style := [];
  Title.Font.Size := 18;
  // One line: every headline here is short ("Update VexWard" is
  // the longest). The label is laid out two lines tall: make it one.
  Title.Height := (-Title.Font.Height) * 4 / 3;
  Body.Top := Title.Top + Title.Height + ScaleY(10);
  Body.Height := Bottom - Body.Top;
end;

// VexWard's green, for "You're protected". Only with Setup's own dark colors: a
// high-contrast theme turns them off, and its own colors must win then.
procedure MakeGreen(L: TNewStaticText);
begin
  if not IsDarkInstallMode then
    Exit;
  L.StyleElements := L.StyleElements - [seFont];
  L.Font.Color := $A0E76E; // #6ee7a0, written blue-green-red
end;


// ShowChanges is the "What Setup changes on your PC" window: the README's
// table of the same name in sentences.
procedure ShowChanges(Sender: TObject);
var
  Form: TSetupForm;
  Memo: TRichEditViewer;
  CloseButton: TNewButton;
begin
  Form := CreateCustomForm(ScaleX(560), ScaleY(460), False, True);
  try
    Form.Caption := CustomMessage('VexWardChTitle');
    CloseButton := TNewButton.Create(Form);
    CloseButton.Parent := Form;
    CloseButton.Caption := CustomMessage('VexWardClose');
    CloseButton.ModalResult := mrOk;
    CloseButton.Default := True;
    CloseButton.Cancel := True;
    CloseButton.Width := ScaleX(90);
    CloseButton.Height := ScaleY(26);
    CloseButton.Left := Form.ClientWidth - CloseButton.Width - ScaleX(12);
    CloseButton.Top := Form.ClientHeight - CloseButton.Height - ScaleY(12);
    Memo := TRichEditViewer.Create(Form);
    Memo.Parent := Form;
    Memo.Left := ScaleX(12);
    Memo.Top := ScaleY(12);
    Memo.Width := Form.ClientWidth - ScaleX(24);
    Memo.Height := CloseButton.Top - ScaleY(24);
    Memo.ReadOnly := True;
    Memo.ScrollBars := ssVertical;
    Memo.UseRichEdit := True;
    Memo.RTFText := ChangesText;
    Form.ActiveControl := CloseButton;
    Form.ShowModal;
  finally
    Form.Free;
  end;
end;

procedure InitializeWizard;
begin
  // ---- welcome: the only page before Setup works ----
  if not Existing then begin
    WizardForm.WelcomeLabel2.Caption := CustomMessage('VexWardWelcome') + #13#10#13#10;
    if NeedWebView2 and WantWebView2 then
      WizardForm.WelcomeLabel2.Caption := WizardForm.WelcomeLabel2.Caption + CustomMessage('VexWardNeedWebView2') + #13#10#13#10;
    WizardForm.WelcomeLabel2.Caption := WizardForm.WelcomeLabel2.Caption + FmtMessage(CustomMessage('VexWardWelcomeEnd'), [BundledVersion]);
  end else begin
    if IsUpgrade then begin
      WizardForm.WelcomeLabel1.Caption := CustomMessage('VexWardUpdateTitle');
      WizardForm.WelcomeLabel2.Caption := FmtMessage(CustomMessage('VexWardUpdateText'), [ExistingVersion, BundledVersion]);
    end else begin
      WizardForm.WelcomeLabel1.Caption := CustomMessage('VexWardRepairTitle');
      WizardForm.WelcomeLabel2.Caption := CustomMessage('VexWardRepairText');
    end;
    WizardForm.WelcomeLabel2.Caption := WizardForm.WelcomeLabel2.Caption + #13#10#13#10 + CustomMessage('VexWardKeep');
    if NeedWebView2 and WantWebView2 then
      WizardForm.WelcomeLabel2.Caption := WizardForm.WelcomeLabel2.Caption + #13#10#13#10 + CustomMessage('VexWardNeedWebView2');
  end;

  // "What Setup changes on your PC": a link under the text (placed in
  // CurPageChanged, once the text is laid out). An update or a repair
  // changes nothing new.
  ChangesLink := TNewStaticText.Create(WizardForm);
  ChangesLink.Parent := WizardForm.WelcomePage;
  ChangesLink.Caption := CustomMessage('VexWardChTitle');
  ChangesLink.Cursor := crHand;
  ChangesLink.Font.Style := [fsUnderline];
  ChangesLink.TabStop := True;
  ChangesLink.OnClick := @ShowChanges;
  ChangesLink.Visible := not Existing;
  if IsDarkInstallMode then begin
    ChangesLink.StyleElements := ChangesLink.StyleElements - [seFont];
    ChangesLink.Font.Color := $FFDBA6; // VexWard's ice blue, #a6dbff, written blue-green-red
  end;

  // ---- progress, shown while vexward.exe works ----
  ProgressPage := CreateOutputProgressPage(CustomMessage('VexWardProgressTitle'), CustomMessage('VexWardProgressText'));
end;

function NextButtonClick(CurPageID: Integer): Boolean;
var
  Problem: String;
begin
  Result := True;
  if CurPageID = wpWelcome then begin
    // (Also reached on a silent install, before anything is done.)
    Problem := CheckParameters;
    if Problem <> '' then begin
      SuppressibleMsgBox(FmtMessage(CustomMessage('VexWardBadOption'), [Problem]), mbError, MB_OK, IDOK);
      Log('Stopping: ' + Problem);
      Result := False;
    end;
  end;
end;

// ---- running vexward.exe install ----

// StepLine picks VexWard's step lines out of its output. Each step prints one line
// when it's done: a mark, a space, then the step and what it did:
//     <ok> Planting baits 14 in place
//     ! Sending a test to your phone: couldn't reach ...
//     <bad> Starting the background service: ...
// The marks aren't plain ASCII except "!", so they're recognised by position
// (one to three characters at the very start of the line, not a letter or
// digit) rather than by value. Everything else VexWard prints is indented or
// starts with a word.
function StepLine(const S: String; var Mark, Rest: String): Boolean;
var
  P: Integer;
  C: Char;
begin
  Result := False;
  P := Pos(' ', S);
  if (P < 2) or (P > 4) or (Length(S) <= P) or (S[P + 1] = ' ') then
    Exit;
  C := S[1];
  if ((C >= 'a') and (C <= 'z')) or ((C >= 'A') and (C <= 'Z')) or ((C >= '0') and (C <= '9')) then
    Exit;
  Mark := Copy(S, 1, P - 1);
  Rest := Trim(Copy(S, P + 1, Length(S)));
  Result := True;
end;

procedure ShowStep(const Rest: String);
begin
  StepsDone := StepsDone + 1;
  if StepsDone > StepsExpected then
    StepsExpected := StepsDone;
  ProgressPage.SetText(CustomMessage('VexWardDoneSoFar'), Rest);
  ProgressPage.SetProgress(StepsDone, StepsExpected + 1);
end;

procedure OnVexWardOutput(const S: String; const Error, FirstLine: Boolean);
var
  Mark, Rest: String;
begin
  Log('vexward: ' + S);
  if Error or not StepLine(S, Mark, Rest) then
    Exit;
  LastStepLine := Rest;
  if Mark = '!' then begin
    if Warnings <> '' then
      Warnings := Warnings + #13#10;
    Warnings := Warnings + Rest;
  end;
  ShowStep(Rest);
end;

#ifdef Preview
// Look-only build: play back what a real run prints. Nothing is executed.
// /PREVIEWRESULT=ok|warn|fail picks the ending.
function RunVexWard(var Problem: String): Boolean;
var
  Lines: TArrayOfString;
  I: Integer;
  Ending, Ok, Bad: String;
begin
  Ending := Lowercase(Param('PREVIEWRESULT', 'ok'));
  Log('A real build would run: vexward.exe ' + VexWardArguments);
  SetArrayLength(Lines, 9);
  // The marks VexWard prints: a tick and a cross.
  Ok := #$2713;
  Bad := #$2717;
  Lines[0] := 'Setting up VexWard';
  Lines[1] := Ok + ' Checking this PC protecting PC\you';
  Lines[2] := Ok + ' Installing program files ' + ProgramDir;
  Lines[3] := Ok + ' Saving your settings Balanced (recommended), 14 baits, automatic updates';
  Lines[4] := Ok + ' Turning on Windows file auditing how VexWard sees who opens a bait';
  Lines[5] := Ok + ' Planting baits 14 in place';
  if Ending = 'fail' then
    Lines[6] := Bad + ' Starting the background service: the service did not start (preview)'
  else
    Lines[6] := Ok + ' Starting the background service "File Access Monitor", starts with Windows';
  Lines[7] := Ok + ' Installing the VexWard app in the Start menu as "VexWard"';
  if Ending = 'warn' then
    Lines[8] := '! Adding VexWard to Installed apps and the Start menu: access is denied (preview)'
  else
    Lines[8] := Ok + ' Optional extras phone alerts, the clipboard and miner traps, NetShield and updates: the app asks when it opens';
  for I := 0 to GetArrayLength(Lines) - 1 do begin
    Sleep(350);
    OnVexWardOutput(Lines[I], False, I = 0);
    if (Ending = 'fail') and (I = 6) then
      Break;
  end;
  Result := Ending <> 'fail';
  if not Result then
    Problem := LastStepLine;
end;
#else
// ---- running Setup's own programs ----
//
// Setup's temporary folder ({tmp}) is in your Temp folder. Setup makes it
// writable by administrators only, but Temp is yours: a program running as
// you can rename that folder away while Setup runs (tested: Inno Setup
// 6.7.4, on the welcome page) and put one of its own in its place, so what
// Setup unpacks there can't be trusted to be what it unpacked. Setup
// therefore copies what it runs into a new folder of its own in Program
// Files, where only administrators can make or change anything, checks each
// copy there against the SHA-256 it was built with (or, for Microsoft's
// WebView2 installer, its signature), and runs it from there. The folder is
// deleted when Setup closes.

// RemoveOldStageDirs takes away what an earlier Setup that didn't get to
// close (a crash, a restart) left in Program Files. Only one Setup runs at a
// time (SetupMutex), so none of these is in use.
procedure RemoveOldStageDirs;
var
  F: TFindRec;
  Dir: String;
begin
  if not FindFirst(ExpandConstant('{commonpf}\VexWard Setup *'), F) then
    Exit;
  try
    repeat
      // Folders only, and not a junction or link (Program Files: only
      // administrators make anything there anyway).
      if (F.Attributes and $10 <> 0) and (F.Attributes and $400 = 0) then begin
        Dir := ExpandConstant('{commonpf}\') + F.Name;
        Log('Removing what an earlier Setup left: ' + Dir + ': ' + YesNo(DelTree(Dir, True, True, True)));
      end;
    until not FindNext(F);
  finally
    FindClose(F);
  end;
end;

function MakeStageDir: Boolean;
var
  R: Cardinal;
  I: Integer;
begin
  Result := StageDir <> '';
  if Result then
    Exit;
  RemoveOldStageDirs;
  for I := 1 to 5 do begin
    R := 0;
    if BCryptGenRandom(0, R, 4, 2 { use the system's preferred generator }) <> 0 then
      Exit;
    // CreateDir fails if it's there already: always a folder Setup made.
    if CreateDir(ExpandConstant('{commonpf}\VexWard Setup ') + IntToStr(Integer(R and $7FFFFFFF))) then begin
      StageDir := ExpandConstant('{commonpf}\VexWard Setup ') + IntToStr(Integer(R and $7FFFFFFF));
      Log('Setup''s own folder: ' + StageDir);
      Result := True;
      Exit;
    end;
  end;
end;

// Stage copies {tmp}\Name to StageDir\AsName and checks the copy is what
// Setup was built with (Sha256, '' for a file checked another way).
procedure Stage(const Name, AsName, Sha256: String);
var
  Dst: String;
begin
  if not MakeStageDir then
    RaiseException('couldn''t make a folder in ' + ExpandConstant('{commonpf}'));
  Dst := StageDir + '\' + AsName;
  if not FileCopy(ExpandConstant('{tmp}\') + Name, Dst, True) then
    RaiseException('couldn''t copy ' + Name + ' to ' + StageDir);
  if (Sha256 <> '') and (Lowercase(GetSHA256OfFile(Dst)) <> Lowercase(Sha256)) then begin
    DeleteFile(Dst);
    RaiseException(AsName + ' isn''t the file Setup carries (it was changed after Setup unpacked it), so it wasn''t run');
  end;
end;

procedure DeinitializeSetup;
begin
  if StageDir <> '' then
    DelTree(StageDir, True, True, True);
end;

function RunVexWard(var Problem: String): Boolean;
var
  Arch, Name, Exe: String;
  Code: Integer;
begin
  Result := False;
  // The copy built for this PC's processor.
  if IsArm64 then
    Arch := 'arm64'
  else
    Arch := 'amd64';
  Name := 'vexward-' + Arch + '.exe';
  try
    ExtractTemporaryFile(Name);
    ExtractTemporaryFile('miner-pools.txt');
    ExtractTemporaryFile('vexward-app-' + Arch + '.exe');
    if IsArm64 then begin
      Stage(Name, Name, '{#Sha256_vexward_arm64}');
      // The app, named the way vexward install looks for it (next to vexward.exe).
      Stage('vexward-app-' + Arch + '.exe', 'vexward-app.exe', '{#Sha256_vexward_app_arm64}');
    end else begin
      Stage(Name, Name, '{#Sha256_vexward_amd64}');
      Stage('vexward-app-' + Arch + '.exe', 'vexward-app.exe', '{#Sha256_vexward_app_amd64}');
    end;
    Stage('miner-pools.txt', 'miner-pools.txt', '{#Sha256_pools}');
  except
    Problem := FmtMessage(CustomMessage('VexWardCantUnpack'), [GetExceptionMessage]);
    Exit;
  end;
  Exe := StageDir + '\' + Name;
  Log('Running ' + Name + ' install (already set up: ' + YesNo(Existing) + ')');
  try
    if not ExecAndLogOutput(Exe, VexWardArguments, StageDir, SW_SHOWNORMAL, ewWaitUntilTerminated, Code, @OnVexWardOutput) then begin
      Problem := FmtMessage(CustomMessage('VexWardCantStart'), [SysErrorMessage(Code)]);
      // Refused by Windows itself: say why in words.
      if ((Code >= 4550) and (Code <= 4590)) or (Code = 1260) then
        Problem := Problem + #13#10#13#10 + AppControlText;
      if (Code = 225) or (Code = 226) then
        Problem := Problem + #13#10#13#10 + CustomMessage('VexWardAvBlocked');
      Exit;
    end;
  except
    Problem := FmtMessage(CustomMessage('VexWardCantStart'), [GetExceptionMessage]);
    Exit;
  end;
  Log('vexward install ended with exit code ' + IntToStr(Code));
  if Code <> 0 then begin
    // On a failure the last step line is the step that failed, and why.
    if LastStepLine <> '' then
      Problem := LastStepLine
    else
      Problem := FmtMessage(CustomMessage('VexWardExitCode'), [IntToStr(Code)]);
    Exit;
  end;
  Result := True;
end;
#endif

// AddWarning notes something that didn't work but doesn't stop Setup: the
// last page lists it.
procedure AddWarning(const S: String);
begin
  if Warnings <> '' then
    Warnings := Warnings + #13#10;
  Warnings := Warnings + S;
end;

// InstallWebView2 downloads Microsoft's Evergreen bootstrapper over HTTPS
// from Microsoft, checks it's signed by Microsoft, and runs it from Setup's
// own folder (see Stage): being run as administrator, it installs the
// runtime for the whole PC. Anything that goes wrong is a warning: VexWard
// protects the PC without the app.
procedure InstallWebView2;
var
  Exe: String;
  Code: Integer;
begin
  ProgressPage.SetText(CustomMessage('VexWardWv2Installing'), CustomMessage('VexWardWv2Wait'));
#ifdef Preview
  Log('A real build would download ' + WebView2Bootstrapper + ' and run it with /silent /install.');
  Sleep(1500);
#else
  try
    DownloadTemporaryFile(WebView2Bootstrapper, 'MicrosoftEdgeWebview2Setup.exe', '', nil);
  except
    Log('WebView2: the download failed: ' + GetExceptionMessage);
    AddWarning(CustomMessage('VexWardWv2Download'));
    Exit;
  end;
  // Run from Setup's own folder once VexWard (just installed, in Program Files)
  // has checked it's signed by Microsoft (see Stage).
  Exe := StageDir + '\MicrosoftEdgeWebview2Setup.exe';
  try
    Stage('MicrosoftEdgeWebview2Setup.exe', 'MicrosoftEdgeWebview2Setup.exe', '');
  except
    Log('WebView2: ' + GetExceptionMessage);
    AddWarning(CustomMessage('VexWardWv2Stage'));
    Exit;
  end;
  if not Exec(ExpandConstant('{#InstalledExe}'), 'signed-by-microsoft "' + Exe + '"', '', SW_HIDE, ewWaitUntilTerminated, Code) or (Code <> 0) then begin
    Log('WebView2: the downloaded installer isn''t signed by Microsoft (check exit code ' + IntToStr(Code) + ')');
    DeleteFile(Exe);
    AddWarning(CustomMessage('VexWardWv2Unsigned'));
    Exit;
  end;
  if not Exec(Exe, '/silent /install', '', SW_HIDE, ewWaitUntilTerminated, Code) then begin
    Log('WebView2: the installer didn''t start: ' + SysErrorMessage(Code));
    AddWarning(CustomMessage('VexWardWv2NoStart'));
    Exit;
  end;
  Log('WebView2: the installer ended with exit code ' + IntToStr(Code) + '; machine-wide runtime now "' + MachineWebView2 + '"');
  if MachineWebView2 = '' then
    AddWarning(FmtMessage(CustomMessage('VexWardWv2Failed'), [IntToStr(Code)]));
#endif
end;

// Setup calls this after Install is clicked (and on a silent install). A text
// result stops Setup on a page showing it, with exit code 7.
function PrepareToInstall(var NeedsRestart: Boolean): String;
var
  Problem, Next: String;
begin
  Result := '';
  StepsDone := 0;
  LastStepLine := '';
  Warnings := '';
  Problem := '';
  // About how many steps VexWard will report, for the bar (it grows if there are more).
  StepsExpected := 13;
  if not Existing and (Param('NTFYTOPIC', '') <> '') then
    StepsExpected := StepsExpected + 1;
  if not Existing and (Param('CANARYEMAIL', '') <> '') then
    StepsExpected := StepsExpected + 1;

  ProgressPage.SetText(CustomMessage('VexWardGettingReady'), '');
  ProgressPage.SetProgress(0, StepsExpected + 1);
  ProgressPage.Show;
  try
    if not RunVexWard(Problem) then begin
      if WizardSilent then
        Next := CustomMessage('VexWardNextAgain')
      else
        Next := CustomMessage('VexWardNextBack');
      Result := FmtMessage(CustomMessage('VexWardStopped'), [Problem, Next]);
    end;
    if (Result = '') and NeedWebView2 and WantWebView2 then
      InstallWebView2;
    if Result = '' then
      ProgressPage.SetProgress(StepsExpected + 1, StepsExpected + 1);
  finally
    ProgressPage.Hide;
  end;
  if Result <> '' then
    Log('Setup did not finish: ' + Problem);
end;


// ---- the first and the last page ----

// ---- the last page's words, from what was given ----

// WhatItDoes is what VexWard does now: the response chosen (/PRESET) and updates (/AUTOUPDATE).
function WhatItDoes: String;
var
  Key: String;
begin
  // (whole sentences in messages.iss: which baits, which response, and updates)
  Key := 'VexWardWhatRec';
  if Param('BAITS', '') <> '' then
    Key := 'VexWardWhatMine';
  if ParamPreset = 'alert' then
    Key := Key + 'Alert'
  else if ParamPreset = 'strict' then
    Key := Key + 'Strict'
  else
    Key := Key + 'Balanced';
  if Param('AUTOUPDATE', '') = '0' then
    Result := FmtMessage(CustomMessage('VexWardWhatManual'), [CustomMessage(Key)])
  else
    Result := FmtMessage(CustomMessage('VexWardWhatAuto'), [CustomMessage(Key)]);
end;

// ExtrasOff names the optional extras left to the app's welcome tour: off,
// and not given on the command line (what was given, on or off, the tour
// doesn't ask: see internal/tour). Plural says whether it's more than one.
function ExtrasOff(var Plural: Boolean): String;
var
  Items: array of String;
  N, I: Integer;
begin
  SetArrayLength(Items, 4);
  N := 0;
  Plural := False;
  if Param('NTFYTOPIC', '') = '' then begin
    Items[N] := CustomMessage('VexWardOffPhone');
    N := N + 1;
    Plural := True;
  end;
  if (Param('CLIPPERS', '') = '') and (Param('MINERS', '') = '') then begin
    Items[N] := CustomMessage('VexWardOffTraps');
    N := N + 1;
    Plural := True;
  end else if Param('CLIPPERS', '') = '' then begin
    Items[N] := CustomMessage('VexWardOffClipboard');
    N := N + 1;
  end else if Param('MINERS', '') = '' then begin
    Items[N] := CustomMessage('VexWardOffMiners');
    N := N + 1;
  end;
  if ShieldParam = '' then begin
    Items[N] := 'NetShield';
    N := N + 1;
  end;
  // "a, b and c": VexWardListComma is "%1, %2", VexWardListAnd "%1 and %2"
  Result := '';
  for I := 0 to N - 1 do begin
    if I = 0 then
      Result := Items[I]
    else if I = N - 1 then
      Result := FmtMessage(CustomMessage('VexWardListAnd'), [Result, Items[I]])
    else
      Result := FmtMessage(CustomMessage('VexWardListComma'), [Result, Items[I]]);
  end;
  if N > 1 then
    Plural := True;
end;


procedure CurPageChanged(CurPageID: Integer);
var
  Text, Off: String;
  Bottom: Integer;
  Plural: Boolean;
begin
  if CurPageID = wpWelcome then begin
    Headline(WizardForm.WelcomeLabel1, WizardForm.WelcomeLabel2);
    // The only page before Setup works: its button says what happens.
    if not Existing then
      WizardForm.NextButton.Caption := CustomMessage('VexWardInstall')
    else if IsUpgrade then
      WizardForm.NextButton.Caption := CustomMessage('VexWardUpdate')
    else
      WizardForm.NextButton.Caption := CustomMessage('VexWardRepair');
    // The link right under the text.
    WizardForm.AdjustLabelHeight(WizardForm.WelcomeLabel2);
    ChangesLink.Left := WizardForm.WelcomeLabel2.Left;
    ChangesLink.Top := WizardForm.WelcomeLabel2.Top + WizardForm.WelcomeLabel2.Height + ScaleY(4);
  end;
  if CurPageID <> wpFinished then
    Exit;
  if not Existing then begin
    Text := FmtMessage(CustomMessage('VexWardInstalled'), [WhatItDoes]) + #13#10#13#10;
    Off := ExtrasOff(Plural);
    if AppReady and (Off <> '') then
      Text := Text + FmtMessage(CustomMessage('VexWardOpensNextOff'), [Off])
    else if AppReady then
      Text := Text + CustomMessage('VexWardOpensNext')
    else if Off <> '' then
      Text := Text + FmtMessage(CustomMessage('VexWardOffNoApp'), [Off]);
    Text := Text + #13#10#13#10 + CustomMessage('VexWardDontOpen');
  end else begin
    WizardForm.FinishedHeadingLabel.Caption := CustomMessage('VexWardAllSet');
    if IsUpgrade then
      Text := FmtMessage(CustomMessage('VexWardUpdated'), [BundledVersion])
    else
      Text := CustomMessage('VexWardRepaired');
  end;
  if Warnings <> '' then
    Text := Text + #13#10#13#10 + CustomMessage('VexWardOneThing') + #13#10 + Warnings
  else if not Existing and (Param('NTFYTOPIC', '') <> '') then
    Text := Text + #13#10#13#10 + CustomMessage('VexWardPhoneTest');
  WizardForm.FinishedLabel.Caption := Text;
  Headline(WizardForm.FinishedHeadingLabel, WizardForm.FinishedLabel);
  if Warnings = '' then
    MakeGreen(WizardForm.FinishedHeadingLabel);

  // The text is longer than the one Setup laid the page out for: move the
  // list of check boxes down to make room.
  Bottom := WizardForm.RunList.Top + WizardForm.RunList.Height;
  WizardForm.AdjustLabelHeight(WizardForm.FinishedLabel);
  WizardForm.RunList.Top := WizardForm.FinishedLabel.Top + WizardForm.FinishedLabel.Height + ScaleY(14);
  if Bottom - WizardForm.RunList.Top >= ScaleY(44) then
    WizardForm.RunList.Height := Bottom - WizardForm.RunList.Top;
end;
