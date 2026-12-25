<div align="center">

<sub>[English](README.md) · [Deutsch](README.de.md) · [Español](README.es.md) · **Français**</sub>

# VexWard

VexWard est un détecteur d'infostealers gratuit et open source pour Windows, macOS et Linux. Il dépose de faux mots de passe, portefeuilles de cryptomonnaie, tokens Discord et identifiants de navigateur là où les voleurs de données cherchent, et gèle tout programme qui en ouvre un. À utiliser en complément de Windows Defender.

</div>

> **D'où il vient :** VexWard est basé sur [A Better Antivirus](https://github.com/vulnix0x4/a-better-antivirus) de vulnix0x4 (licence MIT). 4inzOoalGown l'a repris et étendu pour son propre usage : fenêtres d'alerte, alertes sur le téléphone et rapports en allemand et dans d'autres langues, une analyse complète mensuelle, une analyse Defender juste après une prise, un autotest hebdomadaire, et plus encore (voir [CHANGELOG.md](CHANGELOG.md)). Tout le monde peut l'utiliser, sous la même licence MIT.

<div align="center">

[![Version](https://img.shields.io/github/v/release/4inzOoalGown/VexWard?style=flat-square&color=30d158&label=version)](https://github.com/4inzOoalGown/VexWard/releases/latest)
[![Tests](https://img.shields.io/github/actions/workflow/status/4inzOoalGown/VexWard/ci.yml?branch=main&style=flat-square&label=tests)](https://github.com/4inzOoalGown/VexWard/actions/workflows/ci.yml)
[![Téléchargements](https://img.shields.io/github/downloads/4inzOoalGown/VexWard/total?style=flat-square&color=blue&label=t%C3%A9l%C3%A9chargements)](https://github.com/4inzOoalGown/VexWard/releases)
[![Windows | macOS | Linux](https://img.shields.io/badge/Windows%20%7C%20macOS%20%7C%20Linux-0078D6?style=flat-square)](#installation)
[![Licence : MIT](https://img.shields.io/badge/licence-MIT-lightgrey?style=flat-square)](LICENSE)

<a href="docs/demo.mp4"><img src="docs/demo.gif" alt="Un vrai voleur de tokens Discord, Windows Defender désactivé : VexWard le gèle dès qu'il ouvre un appât" width="800"></a>

<sub>Un vrai voleur de tokens Discord, Windows Defender désactivé. Il s'est jeté sur un faux token Discord et a été gelé 158 ms plus tard.<br><a href="docs/demo.mp4">Voir la vidéo complète avec le son (46 s, en anglais)</a></sub>

</div>

Malgré le nom de l'original, **laissez Windows Defender activé.** Un antivirus tente d'empêcher les logiciels malveillants de s'exécuter ; VexWard est le fil-piège pour le moment où quelque chose passe quand même, et c'est justement là que les antivirus sont faibles. ([Comment VexWard se situe](docs/comparison.md), en anglais)

<p align="center"><img src="docs/app-frozen.webp" alt="L'application VexWard après une prise : un grand titre « Frozen. » et le programme qui a ouvert un faux identifiant Discord représenté comme un virus rouge dans un bloc de glace, avec L'arrêter, Dégeler une fois et C'est le mien" width="800"></p>

VexWard est livré avec une application de bureau pour Windows, macOS et Linux. Elle affiche vos appâts sur une carte 3D, montre chaque prise au moment où elle a lieu, et vous permet d'arrêter le programme, de le laisser filer une fois ou de lui faire confiance. Tout ce que fait la commande `vexward` est aussi dans l'application. Le projet d'origine vous laisse [essayer l'application dans votre navigateur](https://abetterantivirus.com/#demo) avec des données inventées. Sous Windows, une petite icône VexWard près de l'horloge montre d'un coup d'œil si vous êtes protégé et ouvre l'application ; elle peut être masquée, et l'application peut s'ouvrir à chaque connexion ([détails](docs/tray.md)).

<p align="center"><img src="docs/app-home.webp" alt="L'écran d'accueil de l'application : Protégé, 14 appâts armés, affichés comme des gemmes lumineuses sur une toile verte" width="395">&nbsp;<img src="docs/app-report.webp" alt="Le rapport complet de l'application sur une prise : la chronologie des deux secondes décisives, ce qu'il faut faire maintenant et où le programme envoyait" width="395"></p>

## Installation

Sur Mac ou sous Linux ? Voir [Linux et macOS](#linux-et-macos-tout-récents).

### Programme d'installation (Windows 10/11, 64 bits)

Téléchargez **[VexWard-Setup.exe](https://github.com/4inzOoalGown/VexWard/releases/latest/download/VexWard-Setup.exe)** et double-cliquez dessus. Il contient les versions x64 et Arm64 de `vexward.exe`, ne pose aucune question et protège le PC tout de suite avec les appâts recommandés, la protection Équilibré et les mises à jour automatiques. L'application VexWard s'ouvre ensuite : sa courte visite de bienvenue propose les alertes sur le téléphone, les pièges à [clippers](#appât-du-presse-papiers-windows) et à [mineurs](#piège-à-mineurs-windows) et [NetShield](#netshield-windows-linux-macos) (désactivés tant que vous ne les activez pas ; les recommandés sont prêts, donc un clic chacun) et se termine par le **test sans risque**. Si vous le sautez, l'accueil affiche « Terminer la configuration » jusqu'à ce que vous le fassiez. Relancer le programme d'installation sur une installation existante met à jour ou répare VexWard sans changer vos réglages.

> Les versions ne sont pas signées par un certificat de code, donc Windows SmartScreen avertit que l'éditeur est inconnu. Vérifiez d'abord le SHA-256 du fichier avec `SHA256SUMS.txt` sur la page [Releases](https://github.com/4inzOoalGown/VexWard/releases/latest) :
> ```powershell
> (Get-FileHash .\VexWard-Setup.exe -Algorithm SHA256).Hash
> ```
> S'il correspond, cliquez sur **Informations complémentaires → Exécuter quand même**.

### PowerShell

Vous préférez le terminal (ou vous voulez choisir vous-même chaque appât et chaque réaction) ? Dans PowerShell :

```powershell
irm https://raw.githubusercontent.com/4inzOoalGown/VexWard/main/install.ps1 | iex
```

Le script télécharge la dernière version pour votre PC, vérifie que sa liste de sommes de contrôle porte une signature valide de la clé de publication de VexWard, contrôle le téléchargement avec elle et installe exactement comme VexWard-Setup.exe ([lisez d'abord le script](install.ps1) si vous le souhaitez) : aucune question, environ une minute, puis l'application VexWard s'ouvre avec sa visite de bienvenue et le **test sans risque** (un faux voleur de données inoffensif lit un appât et vous regardez VexWard le geler). Ensuite, `vexward` fonctionne dans la même fenêtre PowerShell. Pour choisir plutôt chaque appât et chaque réaction dans le terminal, définissez d'abord `$env:VEXWARD_ARGS = 'install'` (ou lancez `vexward configure` plus tard).

<p align="center"><img src="docs/setup.png" alt="La fin de la configuration : chaque étape cochée, puis une carte récapitulative indiquant que vous êtes protégé" width="720"></p>

<details>
<summary><b>Autres façons d'installer (options silencieuses, machines virtuelles de test, à la main)</b></summary>

**Installation silencieuse** (identique au double-clic : appâts recommandés, réaction Équilibré, mises à jour automatiques activées, et les extras désactivés sauf si vous les demandez ; une option que vous indiquez n'est pas non plus redemandée dans la visite de bienvenue de l'application) :

```powershell
.\VexWard-Setup.exe /VERYSILENT /SUPPRESSMSGBOXES /NORESTART
```

Options facultatives (première installation uniquement ; une installation existante garde ses réglages) :

| Option | Signification |
|---|---|
| `/NTFYTOPIC=my-topic` | Envoyer les alertes sur le téléphone à ce sujet [ntfy](https://ntfy.sh) (lettres, chiffres, `-`, `_`) |
| `/AUTOUPDATE=0` | Ne pas mettre à jour automatiquement (`1`, la valeur par défaut, le fait) |
| `/CLIPPERS=1` | Détecter les clippers avec l'appât du presse-papiers (`0` ou absent : désactivé) |
| `/MINERS=1` | Détecter les mineurs de cryptomonnaie cachés avec le piège à mineurs (`0` ou absent : désactivé) |
| `/UNDO=1` | Restauration après rançongiciel : garder des clichés instantanés du disque pour restaurer les fichiers après une prise (`0` ou absent : désactivé) |
| `/NETSHIELD=malware,ads` | Bloquer des sites avec NetShield : listes séparées par des virgules (`malware`, `ads`, `telemetry`, `adult`, `gambling`, `social`, `piracy`, `bypass`), ou `default`, `all`, `off` (absent : désactivé) |
| `/PRESET=alert\|balanced\|strict` | Niveau de protection (par défaut `balanced`) |
| `/LEARNING=3` | Jours en mode apprentissage ; ne change quelque chose qu'avec `strict` (par défaut `0`) |
| `/CANARYEMAIL=me@example.com` | Créer des canary tokens qui envoient un e-mail à cette adresse |
| `/BAITS=id,id` | Poser des appâts précis au lieu de l'ensemble recommandé (`vexward bait catalog` les liste) |
| `/LOG=setup.log` | Écrire le journal d'Inno Setup, sortie de VexWard comprise (gardez-le privé : il contient votre ligne de commande et votre dossier utilisateur) |

**Machine virtuelle de test, sans aucune question** (mode strict, sans période d'apprentissage) :

```powershell
$env:VEXWARD_ARGS = 'install --yes --preset strict --learning 0'; irm https://raw.githubusercontent.com/4inzOoalGown/VexWard/main/install.ps1 | iex
```

**À la main :** téléchargez `vexward_<version>_windows_amd64.exe` (ou `arm64`) depuis [Releases](https://github.com/4inzOoalGown/VexWard/releases/latest), vérifiez son SHA-256 avec `SHA256SUMS.txt` et lancez-le avec `install`.

> Ne collez des commandes `irm … | iex` que depuis des sources de confiance : c'est aussi comme cela que beaucoup d'infostealers s'installent (« collez ceci pour réparer votre PC »). Ce script est ouvert et refuse d'exécuter un téléchargement qui ne figure pas dans une liste de sommes de contrôle signée avec la clé de publication de VexWard.

</details>

## Pourquoi ça marche

Les infostealers (Lumma, RedLine, Vidar, StealC…) sont les logiciels malveillants les plus répandus sur les PC personnels. Ils fouillent vos navigateurs, portefeuilles, sessions Discord et Telegram et documents, compressent le tout et l'envoient, en général en quelques secondes. La plupart **collectent d'abord et envoient à la fin**, et collecter veut dire ouvrir des fichiers à des endroits connus. VexWard pose des fils-pièges exactement à ces endroits.

- **De faux fichiers** là où cherchent les collecteurs de fichiers : une liste de mots de passe sur le Bureau, dans Documents et dans votre dossier personnel, une phrase de récupération de portefeuille, des codes de secours 2FA et une base KeePass. Chaque installation leur donne des noms différents (d'après ce que cherchent les collecteurs), si bien qu'on ne peut pas les éviter par leur nom.
- **De fausses données d'applications que vous n'utilisez pas :** des profils des navigateurs Opera, Vivaldi, Yandex et Brave (de vraies bases SQLite avec identifiants et cookies enregistrés), des portefeuilles MetaMask, Exodus, Electrum et Atomic, des sessions Telegram, des tokens Discord, des serveurs FileZilla et des clés AWS. Rien de légitime ne lit cela quand l'application n'est pas installée, donc le signal est propre. VexWard vérifie ce que vous avez vraiment installé et ne falsifie jamais de données pour ces applications. Si vous en installez une plus tard, VexWard le remarque, retire ce leurre et vous le dit ; il faut que ce soit la vraie application, signée par son éditeur, dans son dossier d'installation : un fichier qui ressemble seulement à la vraie application est signalé à la place.
- **Un faux profil dans les navigateurs que vous utilisez :** un dossier `Profile 23` (ou similaire) à côté de vos vrais profils dans Chrome, Edge et Brave, avec identifiants et cookies enregistrés. Les voleurs de données emportent tous les dossiers de profil ; le navigateur, lui, n'ouvre que ceux qu'il connaît et ne touche donc jamais à celui-ci. Vérifier si le navigateur est installé n'aide pas un voleur à l'éviter. Exécuter son code dans le vrai navigateur pour contourner le chiffrement des cookies du navigateur non plus : sous Windows, un navigateur qui ouvre le faux profil et a été lancé suspendu, masqué, sans fenêtre à l'écran ou par un programme auquel VexWard ne ferait pas confiance est une copie jetable d'un voleur, et il est gelé entièrement avec ce qui l'a lancé. Si c'est la fenêtre du navigateur que vous utilisez vraiment, VexWard ne la gèle pas (vous perdriez votre travail) : il coupe Internet à toutes les fenêtres de ce navigateur et vous le dit, et un clic le lui rend. Le programme qui y a introduit son code (il garde un accès à la mémoire du navigateur) est gelé et coupé du réseau, si VexWard l'arrêterait aussi pour avoir lu un appât lui-même.
- **Canary tokens** (facultatif) : les fausses clés AWS et un lien dans `passwords.txt` sont de vrais tokens de [canarytokens.org](https://canarytokens.org). Si un infostealer récupère vos données et que quelqu'un les *utilise* plus tard, vous recevez un e-mail, même si votre PC n'a jamais été en ligne pour vous prévenir.

VexWard attrape les infostealers par **ce qu'ils font**, pas en reconnaissant le fichier, donc il fonctionne aussi sur les tout nouveaux pour lesquels aucun antivirus n'a encore de signature.

Des guides plus longs sur le site du projet d'origine (en anglais) : [What is an infostealer?](https://abetterantivirus.com/what-is-an-infostealer/) · [How to check your PC for an infostealer](https://abetterantivirus.com/check-for-infostealers/) · [Canary files against infostealers](https://abetterantivirus.com/canary-files/) · [VexWard vs antivirus](https://abetterantivirus.com/vexward-vs-antivirus/)

Voici `vexward test` dans le terminal (le terminal parle anglais) :

```
> vexward test

 A harmless copy of VexWard in your Temp folder is about to read passwords.txt on the Desktop,
 exactly the way a stealer would. Nothing leaves your PC and your network isn't touched.

 ✓ Caught      critical: unsigned program running from a user-writable folder: typical of stealers
 ✓ Frozen      72 ms after it opened the bait, before it could read a byte
 ✓ Alerted     popup on your desktop, and your phone (ntfy)
 ✓ Cleaned up  the fake stealer was killed and deleted
```

## Comment ça marche

```
 un voleur de données ouvre un appât
        │
        ├──► gel instantané : l'oplock cède aussitôt (~0,1 s jusqu'au gel) ───┐
        │                                                                     ▼
        └──► secours : règle d'audit NTFS ──► événement de sécurité 4663 ───► service VexWard (SYSTEM)
             (Windows les transmet en quelques ms à ~1 s)                     │
               1. verdict immédiat par chemin/nom ────────────────────────────┤ non signé + Temp/AppData/Téléchargements ? hôte de script ?
               2. geler l'arborescence de processus ──────────────────────────┤ (déjà gelé sur la voie instantanée)
               3. vérifier la signature du code ──────────────────────────────┤ application légitime signée ? → dégeler, simple note
               4. recueillir les traces pendant le gel ───────────────────────┤ ligne de commande, parents, hash, connexions
               5. bloquer / arrêter / isoler ─────────────────────────────────┤ selon la configuration
               6. alerter ────────────────────────────────────────────────────┤ fenêtre sur le bureau + notification + téléphone
               7. autopsie, toujours gelé ────────────────────────────────────┘ a-t-il déjà pris vos vraies données ?
```

- **Gel instantané** (activé par défaut, `vexward instant on|off`) : VexWard garde un *verrou opportuniste* (oplock) exclusif sur chaque appât, afin que Windows le prévienne à l'instant où l'un d'eux est ouvert. Si le programme qui l'ouvre est suspect, VexWard le gèle aussitôt, en général environ 0,1 s après l'ouverture (72–151 ms dans la CI), au lieu d'attendre le journal d'événements. Par prudence, il n'agit que sur des programmes ordinaires sans droits d'administrateur qui s'exécutent sous votre compte (jamais sur des processus système ni sur VexWard lui-même), et s'il ne peut pas identifier avec certitude le programme qui a ouvert l'appât, il ne devine pas.
- **Le secours par le journal d'événements** utilise l'audit de fichiers de Windows lui-même (une règle d'audit NTFS sur chaque appât, lue via le journal de sécurité). Pas de pilote noyau, pas d'analyse en arrière-plan, presque aucune charge processeur au repos. Un logiciel malveillant qui s'exécute sous votre compte ne peut ni voir ni supprimer les règles d'audit, ni lire les fichiers de VexWard pour découvrir où sont les appâts.

<details>
<summary><b>Sous le capot : oplocks, ouvertures non bloquantes, projections en exécution seule et liens physiques</b></summary>

- **Trouver le programme qui ouvre grâce à l'oplock :** quand un programme ouvre un appât surveillé, Windows le met en pause dans son appel d'ouverture et prévient VexWard, sans donner le PID. VexWard relève les threads entrés dans une attente noyau à cet instant précis et toujours bloqués quelques millisecondes plus tard, puis libère l'oplock. Le programme qui a ouvert se réveille exactement à ce moment-là ; un thread innocent qui attend autre chose (un tube, par exemple) reste bloqué. Identifié précisément, jamais deviné. Si plusieurs programmes se réveillent en même temps (OneDrive qui réagit au fichier que le programme écrit ensuite, par exemple), VexWard vérifie lequel s'est exécuté en premier après la libération : celui qui a ouvert, puisque c'est la libération qui le réveille. Si ce n'est pas clair, il laisse la décision au journal d'événements. (Si un programme déjà connu pour fouiller fait partie des threads en pause, VexWard décide pendant que son ouverture est encore retenue.) Un programme signé qui ne vaut qu'un avertissement est lui aussi gelé aussitôt, mais n'est signalé que lorsque le journal de Windows le nomme ; si le journal fonctionne et ne le fait pas en quelques secondes, le programme s'est simplement réveillé au mauvais moment et il est relâché.
- **Ouvertures non bloquantes (« fantômes ») :** un programme peut demander à Windows de *ne pas* le mettre en pause (`FILE_COMPLETE_IF_OPLOCKED`), si bien qu'aucun thread n'est jamais bloqué. Cette ouverture laisse quand même un handle, que VexWard interroge (`NtQueryInformationFile`) pour savoir qui détient désormais l'appât avant qu'il puisse lire à travers ce handle. Refuser d'être mis en pause est en soi signalé comme une tentative de contournement (**critique**).
- **Projections en exécution seule :** un programme peut ouvrir un appât avec le seul droit d'exécution (`FILE_EXECUTE`) et le projeter en mémoire pour en lire les octets sans jamais demander le droit de lecture. La garde par oplock de VexWard comme sa règle d'audit NTFS traitent l'accès en exécution à un appât comme une lecture, il est donc attrapé par les deux voies (et, combiné à une ouverture non bloquante, également signalé comme contournement).
- **Liens physiques :** tout ce qui s'exécute sous votre compte peut créer un lien physique vers un appât et l'ouvrir sous un chemin que VexWard n'a jamais vu. L'oplock et la règle d'audit appartiennent au fichier sous-jacent, donc VexWard rapproche les ouvertures auditées par l'identifiant de fichier NTFS ; et si le lien a été supprimé avant l'arrivée de l'événement, il le relie à l'ouverture par oplock qu'il vient de voir. Lire un appât via un lien physique est signalé comme contournement (**critique**).

</details>

- **La gravité** est automatique. Un logiciel malveillant sans droits d'administrateur ne peut pas écrire dans `Program Files` ni dans `Windows`, et les infostealers sont presque toujours des exécutables non signés dans des dossiers utilisateur modifiables, ou détournent des hôtes de script comme PowerShell ou mshta :

  | Qui lit | Gravité |
  |---|---|
  | Tout ce qui parcourt **les données de plusieurs applications** en 2 minutes (un balayage), seul ou réparti sur plusieurs programmes | **critique** |
  | Tout ce qui utilise une **astuce pour lire sans être vu** : ouvrir un appât sans que Windows le mette en pause, un lien physique, une copie de VexWard comme déguisement | **critique** |
  | Un programme Windows qui exécute du **code injecté** (du code qui ne provient d'aucun fichier sur le disque) | **critique** |
  | Programme non signé dans Temp, AppData, Téléchargements, Bureau… ou dans le dossier Windows | **critique** |
  | Programme signé dans un dossier utilisateur qui exécute une **DLL non signée de son propre dossier** (sideloading) | **critique** |
  | PowerShell, cmd, mshta, rundll32, wscript, les outils Windows qui copient ou envoient un fichier à votre place (certutil, extrac32, certreq, scp…) et les outils dans lesquels se cachent les voleurs de données (RegAsm, AppLaunch, vbc, MSBuild, more.com…) | **critique** |
  | Java, Python, Node… exécutant un script ou un `.jar` depuis votre Bureau, Téléchargements ou Temp (un « jeu » sur lequel vous avez double-cliqué) | **critique** |
  | Java, Python, Node… lancés par un **programme non signé dans vos dossiers** (un faux jeu, une application de films ou un outil dans AppData qui apporte son propre Java), directement ou via cmd/PowerShell. Ce programme et ses autres copies sont gelés eux aussi | **critique** |
  | Le vrai navigateur qui ouvre le **faux profil qu'il contient** (Windows) : du code tourne à l'intérieur. Lancé suspendu, masqué, sans fenêtre ou par un programme non approuvé : gelé entièrement, avec ce qui l'a lancé. Le navigateur que vous utilisez : laissé en marche, Internet coupé, et le programme non approuvé qui garde un accès à sa mémoire est gelé | **critique** |
  | Application signée dans un dossier utilisateur, environnements de script (Python, Node, Java) que vous lancez vous-même (un terminal, un éditeur, l'Explorateur, un lanceur signé, les lanceurs d'outils de pip et uv), autres programmes Windows de votre session, lectures sur des partages réseau | **avertissement** |
  | Codex, Claude Code ou Gemini CLI **installés avec npm**, lancés depuis un terminal dans lequel vous avez tapé ([détails](docs/coding-agents.md#agents-installed-with-npm)) | **avertissement**, jamais gelés |
  | Un **agent de programmation** que VexWard reconnaît à la signature de son éditeur (Claude Code, l'application Claude, Codex, Cursor, VS Code, Windsurf, Antigravity, T3 Code, Zed), et les shells et outils système qu'il lance ([détails](docs/coding-agents.md)) | **info**, jamais gelés, à aucun niveau |
  | Logiciels signés et installés (Program Files), services Windows, le volet de visualisation | **info** : noté discrètement, sans fenêtre d'alerte |
  | Defender, Windows Search, vos règles de confiance | ignorés |

- **Le comportement l'emporte sur l'identité.** Les infostealers se cachent souvent dans un programme légitime (injection / évidement de processus), donc *qui* a ouvert un appât peut mentir. *Ce qui* a été ouvert, non : une vraie application ne touche que ses propres données, alors qu'un voleur de données rafle en quelques secondes tout ce qu'il connaît. Un processus qui lit les appâts de plusieurs applications différentes (vos fichiers de mots de passe comptent pour une ; navigateurs, Discord, portefeuilles… comptent chacun à part) est arrêté comme voleur de données, quoi qu'il prétende être : signé, approuvé par vous ou partie de Windows. Seuls Defender, Windows Search, les programmes que vous autorisez explicitement à tout lire (un outil de sauvegarde, par exemple) et les [agents de programmation](docs/coding-agents.md) que VexWard connaît en sont exemptés. Quand un programme Windows lit un appât, VexWard y cherche aussi un programme entier qui tourne depuis la mémoire sans correspondre à aucun fichier : l'empreinte du code injecté.

- **Détruire un appât compte comme le lire.** Un programme qui ouvre un appât seulement pour y écrire, ou qui le supprime, n'a que faire de son contenu : c'est ce que font les rançongiciels et les effaceurs avec un fichier. Un programme qui serait arrêté pour avoir lu un appât (un programme non signé dans un dossier utilisateur modifiable, un hôte de script) est donc arrêté de la même façon quand il s'apprête à l'écraser ou à le supprimer, dans l'ouverture même, là où le système peut le retenir. Et un programme qui se met à écraser vos *documents* dans deux dossiers différents en deux minutes est arrêté comme rançongiciel, quel qu'il soit et quel que soit son signataire, sauf la synchronisation du système lui-même (OneDrive et iCloud remettent votre Bureau et vos Documents fichier par fichier). Un programme d'apparence légitime qui supprime un appât (vous dans l'Explorateur, un nettoyeur) est seulement signalé, et l'appât est reposé ; de même pour un hôte de script qui en supprime un (vous dans une invite de commande, ou un script à vous), mais un script qui supprime vos documents dans deux dossiers est arrêté comme effaceur.
- **Réactions** selon la gravité :

  | Niveau | Critique | Avertissement |
  |---|---|---|
  | Alerte seule | notifier | notifier |
  | **Équilibré** (par défaut) | geler + couper Internet à ce programme | notifier |
  | Strict | geler + couper + déconnecter le PC | geler |

  L'isolement utilise la Windows Filtering Platform (le même moteur que l'« isolement d'appareil » des entreprises). Il survit aux redémarrages, pour qu'un logiciel malveillant ne puisse pas attendre qu'il passe, et laisse quand même passer les alertes sur le téléphone de VexWard. `vexward release` annule tout.

- **Gelé veut dire gelé.** Un voleur de données est rarement un seul processus, et tout ce qui s'exécute sous votre compte peut relancer un processus suspendu. VexWard gèle l'ensemble — le lecteur et ce qu'il a lancé, le chargeur non signé ou l'hôte de script qui *l'*a lancé, et les autres copies en cours d'exécution du même fichier — et les garde dans un objet de tâche gelé auquel seul le service VexWard peut accéder, pour qu'aucun complice ne puisse les dégeler (`vexward resume` et `vexward release` le demandent au service). Les processus de Windows lui-même ne sont jamais gelés, vérifiés d'après le vrai fichier sur le disque : un voleur de données qui se fait appeler `svchost.exe`, si.

## Au quotidien

```
vexward              tableau de bord en direct
vexward test         simuler un voleur de données sans risque et le regarder se faire attraper
vexward alerts       ce qui a touché vos appâts (vexward alerts show <id> pour tout voir)
vexward doctor       vérifier que tout est armé (--fix pour réparer)
vexward learn        approuver plusieurs de vos applications d'un coup
```

Quand quelque chose se déclenche :

```
vexward trust <id>       c'est le vôtre : tout annuler et ne plus alerter à son sujet
vexward kill <id>        c'est un logiciel malveillant : arrêter ce que l'alerte a gelé (reste coupé, preuves conservées)
vexward resume <id>      pas sûr : le laisser repartir, sans l'approuver
vexward release          annuler toutes les réactions : réseau rétabli, tout dégelé/débloqué
vexward report <id>      a-t-il pris vos vraies données ? le rapport complet, en page dans votre navigateur
vexward reports          tous les rapports, du plus récent au plus ancien (Windows : menu Démarrer > VexWard reports)
vexward autopsy <id>     le même rapport dans le terminal
vexward export-ioc <id>  écrire un fichier de ce qui peut être partagé sans risque (rien n'est envoyé)
```

Configuration :

```
vexward configure    changer appâts, réaction, mode apprentissage, alertes sur le téléphone, mises à jour, canary tokens
vexward update       chercher une nouvelle version et l'installer (--check pour seulement regarder)
vexward bait list | show <id> | add <chemin ou id du catalogue> | remove <id> | rename | catalog
vexward ignore list | add <motif> [--signer X] | remove <n>
vexward instant [on|off]
vexward recorder [on|off]
vexward tray [on|off]              Windows : icône de VexWard près de l'horloge (activée)
vexward open-at-startup [on|off]   Windows : ouvrir l'application à la connexion (désactivé)
vexward phone test
vexward uninstall [--purge]
```

La plupart des commandes demandent des droits d'administrateur (une invite Windows) : ce qui a touché quel appât, et où se trouvent les appâts, c'est exactement ce qu'un infostealer aimerait lire, donc les fichiers de VexWard sont fermés à tout ce qui ne tourne pas en administrateur. Un simple `vexward` fonctionne sans : il indique si vous êtes protégé et si quelque chose vous attend.

**N'ouvrez pas vos fichiers appâts** : c'est une lecture. Utilisez plutôt `vexward bait show <id>`, qui affiche le contenu sans toucher au fichier. Si vous en ouvrez un, Windows l'ajoute aux *Fichiers récents*, et des applications comme Copilot le lisent ensuite (c'est comme ça que nous l'avons découvert). VexWard supprime ces raccourcis automatiquement.

## Quand c'est une de vos applications

Chaque alerte demande si ce programme devrait lire cet appât. Un clic sur *C'est le mien* annule tout ce qu'a fait VexWard (le dégèle, lui rend Internet) et met fin aux alertes à son sujet. Une lecture par un programme qui a déjà l'air légitime (un logiciel signé et installé, comme Edge qui ouvre la liste de mots de passe sur votre Bureau après son démarrage) ne demande rien du tout : elle est notée discrètement dans `vexward alerts`, sans fenêtre d'alerte, et vous pouvez l'approuver de là avec `vexward trust <id>` si vous aimez un historique propre. Si ce même programme se met ensuite à modifier ou supprimer un appât, vous en êtes informé. La confiance est gardée aussi étroite que possible pour qu'un logiciel malveillant ne puisse pas la réutiliser :

- elle ne couvre **que le ou les appâts que le programme a été vu en train de lire** : du code injecté dans une application approuvée qui s'attaque à autre chose est toujours attrapé ;
- un programme signé est lié à son dossier **et** à l'éditeur de sa signature de code ;
- un programme non signé est lié à **ce fichier précis** (son SHA-256), pas à son chemin, car n'importe quoi peut être déposé plus tard au même endroit ;
- un hôte de script ou un environnement d'exécution (`python.exe`, `powershell.exe`, `java.exe`…) est lié à **cette ligne de commande précise** : approuver votre script ne revient jamais à approuver tous les scripts ;
- un programme Windows (ou un hôte de script) qui a parcouru les données de plusieurs applications n'est jamais approuvé durablement, seulement dégelé cette fois-là ;
- rien de ce qui a utilisé une astuce pour lire sans être vu n'est approuvé durablement depuis une alerte, et une astuce annule une confiance accordée plus tôt. Si l'un de vos outils de sauvegarde ou de sécurité lit vraiment les fichiers ainsi, autorisez-le en administrateur avec `vexward ignore add "<chemin>" --signer <éditeur> --allow-tricks`.

Quand quelque chose est **gelé**, la fenêtre d'alerte demande « L'arrêter ? » et rappelle que les jeux, mods, triches et cracks n'ont jamais besoin de lire cela, au lieu de demander « est-ce le vôtre ? » (ce jeu cracké, c'est *bien* vous qui l'avez lancé). Seuls les programmes signés peuvent être approuvés d'un clic ; tout le reste est dégelé cette fois-là (`vexward trust <id>` dans un terminal l'approuve quand même, lié au fichier). Un programme qui continue à toucher un appât sans que vous répondiez n'affiche une fenêtre qu'une fois toutes les 12 heures, sauf les hôtes de script et tout ce qui est critique ; le reste va dans `vexward alerts`.

**Les agents de programmation** (Claude Code, Codex, Cursor, VS Code, Windsurf, Antigravity, T3 Code, Zed, l'application Claude) lisent et fouillent vos fichiers toute la journée, tout comme les shells et outils qu'ils lancent. VexWard les reconnaît à la signature de code de leur éditeur (sous Linux, au paquet qui les a installés), jamais à leur nom, et ne fait que noter discrètement leurs lectures : jamais de fenêtre d'alerte, jamais gelés à aucun niveau, même quand ils parcourent les données de plusieurs applications. Il en va de même pour le shell ou le `grep` qu'un agent a lancé, tant que rien de non signé ne s'intercale (un script de projet, une ligne `python -c`, un programme de vos dossiers) et que l'agent lui-même n'a pas été lancé par quelque chose auquel VexWard ne fait pas confiance. Codex, Claude Code et Gemini CLI installés avec `npm install -g` ne peuvent pas être vérifiés ainsi : lancés depuis votre terminal, ils reçoivent un avertissement qui ne les gèle jamais. [Comment ça marche et ce que cela ne couvre pas](docs/coding-agents.md) (en anglais).

**Mode apprentissage** (Strict et réglages personnalisés, 3 jours par défaut) : les menaces critiques sont arrêtées dès la première minute, tandis que les programmes seulement suspects ne font qu'alerter, pour que vous puissiez marquer vos propres applications avant que Strict ne commence à les geler. Vous recevez une notification à la fin du mode apprentissage. `vexward learn` liste tout ce qui s'est déclenché pour que vous puissiez en approuver plusieurs d'un coup.

## Après une prise : a-t-il pris vos vraies données ?

Un appât vous dit qu'un voleur de données est là. Il ne vous dit pas s'il était déjà passé par votre vrai navigateur, votre portefeuille ou vos clés avant d'ouvrir l'appât, et c'est la première chose que vous devez savoir. VexWard tient donc un **enregistreur de vol** : il note discrètement quel programme ouvre vos vrais mots de passe, cookies, portefeuilles, sessions Telegram et Discord, clés SSH et cloud (les vrais équivalents des appâts, aux endroits que les appâts connaissent déjà). Il garde cela en mémoire, n'alerte jamais à ce sujet et ne le lit qu'après une prise.

Un instant après l'alerte, pendant que le programme est encore gelé, VexWard examine la situation et ajoute à l'alerte l'une de trois réponses :

- **Il a lu ces vraies choses**, avec le moment (par rapport à l'appât) et ce qu'il faut faire pour chacune, maintenant : se déconnecter de tous les sites dans ce navigateur, déplacer les fonds de ce portefeuille, fermer les autres sessions Telegram, remplacer ces clés SSH. Pour celle-ci, vous recevez une deuxième notification.
- **Aucun signe qu'il ait lu quoi que ce soit de réel**, avec ce que VexWard surveillait et depuis quand. C'est ce que VexWard a vu, pas une preuve : ce n'est jamais formulé comme « rien n'a été pris ».
- **VexWard ne peut pas le dire**, et pourquoi : l'enregistreur était désactivé ou a démarré après le programme ; quelque chose a ouvert un magasin de données et VexWard n'a pas pu l'attribuer avec certitude à ce programme ; un magasin n'a pas été surveillé tout du long. Si la seule raison est que VexWard ne surveillait pas depuis assez longtemps, et que le programme est le vrai d'un éditeur (sa signature et chaque bibliothèque qu'il exécute sont valablement signées, ce n'est ni un hôte de scripts ni un outil de Windows lui-même, rien n'a dépassé l'avertissement et rien n'indique un vol), il le dit et omet la liste des mots de passe à changer ; il dit quand même quoi faire si vous n'avez jamais rien installé de cet éditeur.

**Quelque chose a-t-il quitté votre PC ?** Avoir ouvert vos données ne compte que si elles sont sorties. Sous Windows, VexWard tient donc aussi un **journal réseau** : quels programmes envoient quelque chose sur le réseau, vers où, quand et à peu près combien (et lequel a lancé lequel, pour qu'un auxiliaire lancé par un voleur de données compte comme le voleur). Comme l'enregistreur de vol, il reste en mémoire et n'alerte jamais. Après une prise, l'autopsie répond aussi à cette question :

- **Rien n'a été envoyé** : « Il a ouvert votre identifiant Discord, mais il a été gelé avant d'envoyer quoi que ce soit : rien n'a quitté ce PC. Arrêtez-le ; vous n'avez rien à changer. » Seulement si le journal a tourné tout le temps depuis le moment où il a ouvert vos données pour la première fois, n'a rien manqué et n'a vu aucun envoi de sa part ni de la part de quoi que ce soit qu'il a lancé. Vous l'arrêtez quand même (`vexward kill`) et supprimez ce qu'il a laissé dans un dossier de démarrage ; il n'y a aucun mot de passe à changer.
- **Il a envoyé quelque chose** après avoir ouvert vos données : « Il a ouvert votre identifiant Discord puis s'est connecté à discord.com, partez donc du principe qu'il a été envoyé. Agissez maintenant », avec vers où, quand et à peu près combien, et ce qu'il faut faire. Toute connexion sortante compte, aussi petite soit-elle : un identifiant volé pèse quelques centaines d'octets. Les envois antérieurs à toute ouverture n'en contiennent rien et sont seulement mentionnés (« avant d'ouvrir quoi que ce soit à vous, il a envoyé environ 300 octets à ip-api.com »).
- **VexWard ne peut pas le dire**, et pourquoi : le journal ne tournait pas, Windows a abandonné une partie de ses rapports, le programme a démarré avant le service de VexWard, ou une partie a tourné dans votre navigateur en fonctionnement normal (qui envoie des données en permanence). Le conseil est alors le plus prudent.

Le trafic qui reste sur ce PC (boucle locale, où vit le faux pool du piège à mineurs) ne compte jamais. Un appareil de votre réseau local, si : un routeur ou un proxy relaie les données. Une fois gelé, un programme ne peut plus rien envoyer, et VexWard l'a en plus coupé du réseau.

**Quand le programme attrapé est l'un des hôtes de Windows lui-même** (rundll32, regsvr32, mshta, wscript/cscript, PowerShell), son fichier est celui de Microsoft et ne dit rien : ce qui compte, c'est ce qu'on lui a demandé d'exécuter. VexWard le déduit de sa ligne de commande comme le ferait Windows (avec ou sans guillemets, `dll,Function` ou `#ordinal`, un nom que Windows cherche dans ses propres dossiers ou dans le dossier d'exécution, `shell32.dll,Control_RunDLL x.cpl`, `-sta {CLSID}`, `regsvr32 /i:`, `-File`, du code écrit dans la ligne de commande) et l'affiche comme s'il s'agissait du programme lui-même : « Ran this DLL: C:\…\helper.dll, function Start (not signed) », avec son empreinte et l'endroit d'où il a été téléchargé. L'alerte part d'abord, sur la seule base de la ligne de commande ; VexWard cherche le fichier un instant plus tard et ne laisse jamais le programme attrapé orienter cette recherche : quelque chose sur un autre ordinateur, un chemin atteint par un lien, un fichier qu'un autre programme garde ouvert ou l'un des appâts de VexWard (reconnu au fichier lui-même, quel que soit son nom) est nommé mais jamais ouvert, et chaque recherche a une limite de temps. Pendant que le programme est gelé, VexWard liste aussi les autres modules (DLL) qu'il avait chargés et qui ne viennent ni de Windows ni de son propre éditeur (les non signés d'abord, jusqu'à 20, nommés par Windows d'après ce qui est projeté dans le programme, pas d'après la liste du programme lui-même), et qui a signé chaque programme de la chaîne qui l'a lancé (« Started by: explorer.exe → avscanner.exe → rundll32.exe »). Quand un éditeur de sécurité a signé le programme, ce qu'il a exécuté ou ce qui l'a lancé, le rapport le dit clairement, car un antivirus qui analyse un fichier peut déclencher un appât de cette façon ; VexWard n'accorde aucune confiance pour autant : c'est vous qui décidez.

Il liste aussi les fichiers que le programme a ouverts, les fichiers apparus pendant son exécution là où les voleurs de données préparent ce qu'ils collectent (et les noms à l'intérieur d'une archive qu'il a créée, chacun marqué comme appât, comme copie octet pour octet de votre vrai fichier, ou seulement nommé comme tel), et où il envoyait : ses connexions ouvertes et tout bot Telegram, webhook Discord ou adresse web présents dans sa mémoire et son fichier programme. Seules ces formes génériques sont recherchées, jamais la configuration d'une famille précise de voleurs de données.

La fenêtre d'alerte correspondante a un bouton **Afficher le rapport complet** qui ouvre tout cela sous forme de page lisible dans votre navigateur ; plus tard, **VexWard reports** dans le menu Démarrer (sur Mac ou sous Linux, `sudo vexward reports`) liste tous les rapports, du plus récent au plus ancien. Les rapports restent là où seuls les administrateurs peuvent les lire, car ils nomment les fichiers appâts de VexWard : la page est transmise une seule fois à votre navigateur, depuis cet ordinateur uniquement, à une adresse munie d'une clé aléatoire à usage unique, et n'est enregistrée nulle part (imprimez-la pour la conserver).

```
vexward report <id>       tout ce qui a été trouvé, dans votre navigateur (vexward autopsy <id> : dans le terminal)
vexward export-ioc <id>   un fichier local à partager si vous le souhaitez : l'empreinte du programme, les tokens de bot,
                      webhooks et adresses qui appartiennent à coup sûr à l'attaquant, le portefeuille d'un clipper.
                      Rien de vous, et rien n'est envoyé.
```

**Fermer la boîte aux lettres du voleur.** Quand le voleur de données envoyait à un webhook Discord, le rapport de l'application propose **Désactiver ce webhook** (`vexward ioc webhook-delete <id> <n>`) : Discord permet à quiconque connaît l'adresse d'un webhook de le supprimer, donc une seule requête (rien de vous dedans, seulement quand vous cliquez) empêche ce voleur d'y recevoir quoi que ce soit, depuis tous les PC où il se trouve. Un bot Telegram ne peut être désactivé que par Telegram : **Signaler ce bot** (`vexward ioc bot-report <id> <n>`) rédige l'e-mail pour le service des abus de Telegram, que vous envoyez vous-même ; VexWard n'utilise jamais la clé du bot. Les étapes « À faire maintenant » du rapport peuvent être cochées (`vexward alerts done <id> <n>`), et **Reposer** (`vexward bait replant <id>`) pose de nouveau un appât avec de nouveaux faux mots de passe après une prise.

Avant que quoi que ce soit puisse arrêter le programme, un **dossier de preuves** lisible uniquement par les administrateurs est enregistré : les constatations, une copie du programme, des copies de ce qu'il avait préparé et une copie de sa mémoire. Ces deux dernières contiennent ce qu'il a collecté, peut-être vos propres mots de passe et cookies ; le dossier le signale, et `export-ioc` les laisse de côté. `vexward kill` attend qu'il soit prêt. L'ensemble des dossiers de preuves est limité à 2 Go : au-delà, les plus anciens perdent leurs grosses parties (la copie mémoire d'abord) et gardent leurs constatations.

Fonctionnement du journal réseau : sous **Windows**, avec le suivi d'événements de Windows lui-même, sans pilote : une session de suivi privée (`VexWard Network Record`) avec trois fournisseurs de Windows, filtrée par Windows sur les quelques événements utilisés : une connexion TCP établie, des données TCP ou UDP envoyées (pas celles reçues, qui forment l'essentiel du trafic), un processus lancé ou terminé, et les réponses aux résolutions de noms (pour pouvoir dire `discord.com` plutôt qu'une adresse). Il garde un petit résumé par processus (vers où, quelques salves d'envoi pour chaque destination, 64 adresses au plus), oublie un processus trois heures après sa fin et coûte bien moins d'un dixième de pour cent d'un cœur de processeur (mesuré pendant de la navigation, des téléchargements et un envoi de 100 Mo). Il tourne tant que l'enregistreur de vol est activé (`vexward recorder off` arrête les deux). Sous Linux et macOS, il n'y a pas encore de journal réseau : l'autopsie indique qu'elle ne peut pas savoir si quelque chose est sorti.

Comment l'enregistreur surveille : sous **Windows**, avec une règle d'audit sur les dossiers qui contiennent ces fichiers, héritée uniquement par les fichiers placés directement dans chaque dossier et seulement pour la lecture des données (les navigateurs remplacent certains de ces fichiers en permanence, et une règle posée sur un fichier part avec lui). Un dossier qui enregistre plus de 600 ouvertures en une heure est lâché pour une journée, afin que le journal de sécurité garde de la place pour les appâts. Sous **Linux**, avec des marques fanotify sur ces mêmes dossiers, qui signalent les ouvertures (rien n'est retenu). Sous **macOS**, avec le flux eslogger que les appâts utilisent déjà.

## Appât du presse-papiers (Windows)

Les clippers sont des logiciels malveillants qui remplacent une adresse de portefeuille de cryptomonnaie que vous copiez par celle de l'attaquant, pour qu'un paiement que vous collez arrive chez lui. Tant que personne n'utilise le PC, VexWard place une adresse de portefeuille dans le presse-papiers ; un programme qui la remplace est gelé comme n'importe quel voleur de données, et votre presse-papiers est rétabli. Les adresses sont réelles : VexWard les a créées et en détient les clés (`vexward clipboard key <adresse>`), donc un clipper qui vérifie les adresses ne peut pas les distinguer et rien de ce qui est envoyé à l'une d'elles n'est perdu. `vexward clipboard test` laisse un faux clipper inoffensif essayer.

La visite de bienvenue de l'application le propose (recommandé) ; le programme d'installation seul le laisse désactivé. Modifiable à tout moment dans l'application (Paramètres › Pièges) ou avec `vexward clipboard on` ou `vexward clipboard off`.

## Piège à mineurs (Windows)

Les mineurs de cryptomonnaie cachés utilisent votre PC pour gagner de l'argent pour quelqu'un d'autre : ils arrivent avec des jeux crackés, des triches et des outils « gratuits », se cachent dans des programmes de Windows lui-même (`conhost.exe`, `explorer.exe`) et occupent votre processeur. Pour être payé, un mineur doit joindre un pool de minage, et presque tous utilisent quelques dizaines de pools publics (hashvault.pro, supportxmr.com, moneroocean.stream, nanopool.org, c3pool.com, 2miners.com, herominers.com, unMineable…).

Avec le piège à mineurs activé, les noms de ces pools mènent à un faux pool sur ce PC. Un programme qui s'y connecte pour miner s'est trahi, quel qu'il soit et quel que soit son signataire : il est gelé et coupé du réseau comme un voleur de données devant un appât, et l'alerte indique pour quel portefeuille il mine, quel pool il voulait, comment le mineur se nomme et d'où vient le programme. Vous pouvez signaler le portefeuille au pool, qui peut le bloquer. Rien n'atteint le vrai pool, et VexWard n'envoie rien nulle part.

- **Comment :** une règle de résolution de noms de Windows (la Name Resolution Policy Table, le même mécanisme que celui des VPN) envoie les requêtes portant sur les noms des pools, et seulement celles-là, à un petit serveur de noms que le service de VexWard fait tourner sur l'adresse de boucle locale `127.97.98.97`. Il répond avec cette même adresse, où le faux pool écoute sur les ports qu'utilisent les pools (443, 3333, 5555, 7777, 10128, 14444 et d'autres), avec ou sans TLS. La liste des pools est [internal/minertrap/miner-pools.txt](internal/minertrap/miner-pools.txt), un simple fichier installé à côté de `vexward.exe` et couvert par le `SHA256SUMS.txt` signé (il n'est pas intégré au programme : les moteurs antivirus prennent pour un mineur un programme qui contient des noms de pools de minage).
- **Si vous minez volontairement,** désactivez-le : `vexward miners off`. S'il est activé, votre mineur est attrapé comme n'importe quel autre, et l'alerte le dit. Tant qu'il est activé, les sites web des pools ne s'ouvrent pas non plus.
- **Ce qu'il ne peut pas attraper :** un mineur qui se connecte à un pool par son adresse IP, à un pool privé ou à un proxy, ou via son propre DNS chiffré. Pour ceux-là, il faut toujours Defender. Tant que le service ne tourne pas, les noms des pools ne mènent nulle part.
- `vexward miners test` laisse un faux mineur inoffensif essayer : il résout le nom d'un vrai pool et s'y connecte, et ne se connecte qu'une fois que le nom l'a mené au faux pool. La visite de bienvenue de l'application propose le piège (recommandé, sauf si vous minez vous-même) ; le programme d'installation seul le laisse désactivé. `vexward miners on|off` le modifie ; le désactiver ou désinstaller supprime la règle immédiatement.

## Fausse fenêtre de mot de passe (macOS)

Les voleurs de données pour Mac (Atomic/AMOS, Poseidon, Odyssey, Banshee…) ont besoin de votre mot de passe de session pour ouvrir votre trousseau et les mots de passe enregistrés de vos navigateurs, alors la première chose qu'ils font est de vous le demander : une fenêtre qui ressemble à celle du système (« Réglages Système a besoin de votre mot de passe »), dessinée par `osascript`, en boucle jusqu'à ce que `dscl` confirme que le mot de passe est bon. Les vraies fenêtres de mot de passe de macOS ne viennent jamais d'`osascript`.

VexWard voit cette fenêtre démarrer, avant qu'elle ait dessiné quoi que ce soit, et juge ce qu'il y a derrière. Quand c'est un programme dont personne ne se porte garant (non signé, venant d'une image disque, un script dans Téléchargements ou `/tmp`, des commandes envoyées dans un shell), la fenêtre, son `sh` et le programme sont **gelés et coupés d'Internet** en quelques millisecondes, et VexWard vous prévient : « Fausse fenêtre de mot de passe gelée : n'y tapez pas votre mot de passe ». Une vérification de mot de passe (`dscl -authonly`) ou un déverrouillage du trousseau par un tel programme est attrapé de la même façon. Une fenêtre issue d'une commande que vous avez tapée vous-même ne reçoit qu'un avertissement ; les applications signées installées, celles d'Apple et les scripts de gestion des appareils exécutés en root (Jamf, Kandji, Mosyle) ne sont pas touchés. C'est toujours actif ; les mots de passe ne sont jamais conservés dans les journaux de VexWard. Résultats de laboratoire face à une vraie version d'AMOS, et les cas qui ne le déclenchent jamais : [docs/mac-password-prompt.md](docs/mac-password-prompt.md) (en anglais).

## NetShield (Windows, Linux, macOS)

NetShield bloque les sites nuisibles pour tous les programmes du PC, pas seulement les navigateurs : pour commencer, les sites de logiciels malveillants, d'hameçonnage et d'arnaque, ainsi que la publicité et les traqueurs ; et, si vous les activez, la télémétrie des appareils, les sites pour adultes, les jeux d'argent, les réseaux sociaux, les sites de piratage et les services qui permettent aux programmes de le contourner (DNS chiffré public, VPN gratuits). Il complète le SmartScreen de Defender, qui vérifie ce qu'ouvre Edge et ce que vous exécutez.

- **Comment :** chaque résolution de nom passe par un petit résolveur dans le service de VexWard, qui répond « nulle part » (`0.0.0.0`) aux noms figurant dans les listes que vous avez choisies et transmet toutes les autres questions aux serveurs DNS que vous utilisez déjà. Les listes sont les [listes de blocage DNS de HaGeZi](https://github.com/hagezi/dns-blocklists) (GPL-3.0), que chaque PC télécharge une fois par jour en HTTPS et vérifie avant de s'en servir (une liste qui rétrécit ou grossit de façon démesurée, ou qui bloquerait Windows Update ou GitHub, est refusée et la dernière bonne copie reste en place). Windows Update, l'activation, la connexion au compte, Defender, les vérifications « suis-je en ligne ? », les mises à jour de VexWard et les serveurs de vos alertes sur le téléphone ne sont jamais bloqués.
- **Votre Internet ne dépend jamais du bon fonctionnement de VexWard.** Sous Windows, la règle de noms place vos propres serveurs DNS après ceux de VexWard, Windows l'oublie à chaque redémarrage, et VexWard la retire avant de s'arrêter ; sous Linux, systemd retire le réglage resolved de VexWard dès que le service s'arrête, quelle que soit la façon dont il s'arrête ; sous macOS, le réglage est temporaire et macOS le supprime à l'instant où se termine le processus de garde de VexWard, et ce processus se termine quand le service s'arrête, plante ou se bloque.
- **Modifiez-le** dans l'application (Paramètres › NetShield : un interrupteur par liste, débloquer un site d'un clic, mettre en pause une heure) ou avec `vexward netshield on|off|lists|allow <site>|unallow <site>|pause`. La visite de bienvenue de l'application le propose sous Windows (logiciels malveillants et publicité cochés) ; le programme d'installation seul le laisse désactivé. La configuration dans le terminal (Linux, macOS) pose la question.
- **Ce qu'il ne voit pas :** un navigateur réglé à la main sur son propre DNS chiffré, et les programmes qui utilisent un serveur DNS fixe ou se connectent par adresse. Détails, fonctionnement et mesures : [docs/netshield.md](docs/netshield.md) (en anglais).

## Restauration après rançongiciel (Windows, macOS)

VexWard arrête un rançongiciel quand il atteint un appât ; ce qu'il a chiffré avant peut revenir. Avec la **restauration après rançongiciel** activée, le système garde toutes les quelques heures une copie du disque à cet instant (Windows : clichés instantanés de volume, comme ceux de la Restauration du système ; Mac : instantanés locaux APFS). Après une prise, **Réparer les dégâts** dans le rapport montre lesquels de vos fichiers ont changé pendant que le programme tournait, et **Restaurer ces fichiers** les remet dans l'état où ils étaient avant son lancement.

- **Désactivée tant que vous ne l'activez pas vous-même**, car elle occupe de l'espace disque : dans Paramètres › Restauration de l'application, ou avec `vexward undo on`. Rien ne la propose ni ne l'active à votre place (ni la visite de bienvenue, ni la configuration ; la carte « Nouveautés » renvoie seulement aux Paramètres). Pour les installations par script informatique, `/UNDO=1` dans le programme d'installation l'active.
- **Valeurs par défaut :** une copie toutes les 4 heures, conservée 3 jours (sur Mac, un jour, la limite de macOS lui-même), les copies de VexWard limitées à 3 % du disque (Windows ; au choix 2, 3, 5 %), et aucune tant qu'il reste moins de 10 % d'espace libre. Chacune se modifie (`vexward undo set --every 8h --keep 7d --cap 5`).
- **Rien n'est écrasé.** Un fichier endommagé est conservé à côté du fichier restauré sous le nom `name (damaged copy).ext` ; un fichier que vous avez enregistré depuis reste en place, et le fichier restauré revient à côté. Les fichiers que vous avez modifiés avant son lancement, ou après son arrêt, restent tels quels. Les nouveaux fichiers apparus pendant son exécution (les copies chiffrées, la demande de rançon) vous sont listés pour que vous les supprimiez.
- **Seules les copies de VexWard sont supprimées** (les points de restauration, Time Machine et les copies des logiciels de sauvegarde ne sont pas touchés). Désactivée, ses copies expirent d'elles-mêmes (pour que ce qui la désactive ne puisse pas les emporter, et VexWard vous prévient qu'elle a été désactivée) ; la désinstallation les supprime. La limite de stockage des clichés instantanés de Windows (partagée avec la Restauration du système) n'est jamais réduite en dessous de ce que vous aviez : VexWard l'augmente de ses propres 3 % pour que ses copies ne chassent jamais de points de restauration, laisse tranquille une limite illimitée, la laisse tranquille dès qu'un administrateur la modifie, et la rétablit ensuite.
- **Ce qu'elle ne peut pas faire :** un rançongiciel qui tourne en administrateur peut supprimer les copies (VexWard vous alerte si ses copies disparaissent) ; les fichiers qui ne sont que dans le cloud (OneDrive, iCloud) ont leur propre restauration ; Linux n'est pas pris en charge (la règle anti-rançongiciel de VexWard n'y fonctionne pas, et la plupart des disques Linux ne gardent pas d'instantanés). Détails : [docs/ransomware-undo.md](docs/ransomware-undo.md) (en anglais).

```
vexward undo                       activée ou non, les copies, la place qu'elles prennent
vexward undo preview <alert-id>    ce qu'une restauration remettrait (ne change rien)
vexward undo restore <alert-id>    remettre les fichiers (--path pour une partie, --from pour une autre copie)
vexward undo list                  toutes les copies de cet ordinateur, celles de VexWard et celles du système
```

## Alerte précoce contre les rançongiciels (facultatif)

Les autres appâts se trouvent là où cherchent les voleurs de données. Un rançongiciel ne cherche rien : il liste un dossier et chiffre chaque document, l'un après l'autre. Les **documents d'alerte précoce** sont un document Word, un tableur, un PDF et une photo dont le nom commence par `!` (`!Notes.docx`, `!IMG_0001.jpg`…, chaque installation choisit les siens), placés en tête de Documents, Bureau, Images et Téléchargements.

- **Sous Windows, ils passent en premier.** NTFS garde les entrées d'un dossier dans l'ordre des noms et les rend dans cet ordre, et `!` se classe avant tout chiffre et toute lettre, donc un programme qui parcourt l'un de ces dossiers ouvre l'appât avant n'importe lequel de vos fichiers et est gelé dans cette ouverture. Sous Linux et macOS, un dossier est listé dans l'ordre (de hachage) du système de fichiers lui-même, l'appât y est donc quelque part dans le dossier, pas en premier.
- **Ce sont de vrais fichiers de leur type** (Word, Excel et les visionneuses de photos les ouvrent), car les rançongiciels choisissent les fichiers par extension et certains vérifient qu'un fichier est bien ce que dit son nom.
- **Pour VexWard, ce sont vos documents :** un programme inconnu qui en ouvre un est attrapé comme un programme qui ouvre la liste de mots de passe, et tout programme qui les réécrit dans deux dossiers est arrêté comme rançongiciel, signé ou non (Windows et macOS).
- **Désactivés sauf si vous les choisissez**, car c'est la première chose que vous voyez dans ces dossiers : `vexward bait add early-documents` (et `early-desktop`, `early-pictures`, `early-downloads`), ou le catalogue de l'application sous *Ransomware*. Laissez-les en place ; si vous en ouvrez un vous-même dans Word ou Photos, c'est noté, pas arrêté.

## Alertes sur le téléphone

ntfy (gratuit, sans compte), webhook Discord, Pushover, Telegram (un bot à vous : collez le token que vous donne @BotFather, écrivez une fois au bot, VexWard trouve la conversation) ou e-mail (SMTP avec TLS). Un second destinataire (un parent, un ou une partenaire, ou un second moyen de vous joindre) peut recevoir tout ce que vous recevez. Les messages sont dans la langue des fenêtres d'alerte de VexWard (celle de l'application, sinon celle de votre système). Votre téléphone est aussi prévenu quand VexWard est désactivé par autre chose que VexWard lui-même (une mise à jour, une désinstallation), et quand il revient ; jamais lors d'un arrêt ou d'un redémarrage. Les secrets sont stockés chiffrés par DPAPI dans un fichier que seuls SYSTEM et les administrateurs peuvent lire. VexWard retient les adresses IP du serveur d'alertes, pour que les alertes sortent même quand le PC est isolé et le DNS bloqué.

**Vérifications que VexWard fait de lui-même** (toutes deux activées sauf si vous les désactivez, Paramètres › Entretien) : une fois par mois, l'analyseur du système (Microsoft Defender sous Windows, ClamAV sous Linux s'il est installé) analyse tout l'ordinateur, en journée et avec la priorité la plus basse (`vexward full-scan`, `vexward full-scan now`, `vexward full-scan off`) ; une fois par semaine, un faux voleur de données inoffensif lit discrètement l'un des appâts de VexWard pour prouver que VexWard l'attrape toujours (`vexward self-test off`). Votre téléphone est prévenu aussitôt si l'analyse trouve quelque chose ou si l'autotest n'est pas attrapé, et les deux figurent dans le résumé hebdomadaire.

**Résumé hebdomadaire** facultatif (désactivé sauf si vous l'activez : Paramètres › Alertes sur le téléphone, ou `vexward phone weekly on`) : un court message le dimanche soir, uniquement des chiffres (« Semaine calme : 20 appâts armés, 0 prise, NetShield a bloqué 1 240 sites indésirables »), jamais un fichier, un programme ou un site.

Votre téléphone reçoit ce que votre PC vous montre, à partir du niveau que vous choisissez (suspect et critique, par défaut) : tout ce que VexWard a gelé, coupé ou signalé par une fenêtre d'alerte. Ce que le PC se contente de noter discrètement (un programme signé et installé comme Copilot ou Edge qui lit la liste de mots de passe qu'il voit sur votre Bureau) reste dans `vexward alerts` et ne va jamais sur le téléphone, quel que soit votre choix ; pas plus qu'un programme à propos duquel vous n'avez pas encore répondu et qui relit le même appât dans les 12 heures.

## Mises à jour

Sous Windows, VexWard se tient à jour automatiquement dès le départ (désactivez-le dans la visite de bienvenue ou les Paramètres de l'application, avec `vexward update auto off`, ou avec `/AUTOUPDATE=0` dans le programme d'installation) ; la configuration dans le terminal (Linux, macOS) pose la question. Lancez `vexward update` vous-même quand vous voulez.

Quand c'est activé, le service interroge GitHub environ une fois par jour. Une nouvelle version n'est installée que si :

1. le `SHA256SUMS.txt` de la version porte une **signature ed25519** valide de la clé de publication de VexWard (la clé publique est intégrée à VexWard), et
2. le `.exe` téléchargé correspond à son hash dans cette liste signée.

Un fichier de version remplacé, un miroir compromis ou un proxy ne peuvent donc pas faire entrer du code sur votre PC. La mise à jour remplace les exécutables, redémarre le service et **revient automatiquement en arrière** si la nouvelle version ne démarre pas. Elle ne rétrograde jamais, ignore les préversions (un PC que vous avez passé sur le canal bêta prend aussi les bêtas, voir plus bas) et ne met jamais à jour au milieu d'un incident (tant que quelque chose est gelé ou que le PC est isolé).

Vous voulez les nouvelles versions quelques jours plus tôt ? Activez **Recevoir les nouvelles versions en avance (bêta)** dans Paramètres → Mises à jour de l'application, ou lancez `vexward update channel beta`. Les bêtas sont signées et vérifiées exactement comme les versions, et vous passez à la version finale dès sa sortie : voir [docs/beta.md](docs/beta.md) (en anglais).

## Limites, en toute honnêteté

- **C'est un fil-piège, pas un bouclier.** Il attrape les infostealers qui vont chercher des fichiers. Un voleur de données qui ne prend que les vraies données de votre navigateur et ne touche jamais un appât ne le déclenche pas. VexWard est open source, donc un voleur peut être écrit en le connaissant : ce qu'il ne peut plus faire à peu de frais, c'est distinguer quels fichiers sont des appâts (leurs noms changent à chaque installation, les enregistrements de VexWard lui sont fermés, les fausses applications résistent à un examen, et vérifier qu'un navigateur est vraiment installé n'aide pas face à un faux profil à l'intérieur). Un voleur qui lit la liste des profils de chaque navigateur et ne prend que ceux-là, et rien d'autre sur le PC, passe quand même sous le fil.
- **Face aux rançongiciels, c'est aussi un fil-piège, et un fil tardif.** VexWard arrête un rançongiciel quand il atteint un appât, pas avant : ce qu'il a chiffré en chemin, et dans le dixième de seconde avant le gel, est perdu, sauf si la [restauration après rançongiciel](#restauration-après-rançongiciel-windows-macos) est activée (il revient alors depuis la copie prise avant le lancement du programme, tant que rien n'a supprimé cette copie : un rançongiciel exécuté en administrateur le peut). Les appâts se trouvent là où cherchent les voleurs de données, pas en tête de chaque dossier que parcourt un rançongiciel, sauf si vous ajoutez les [documents d'alerte précoce](#alerte-précoce-contre-les-rançongiciels-facultatif) : ceux-ci ne passent en premier que sous Windows (ailleurs, ils sont quelque part dans le dossier), et seulement dans les quatre dossiers où ils se trouvent. Un rançongiciel qui lit un fichier avant de le réécrire est attrapé comme lecteur ; à l'intérieur d'un programme que vous avez approuvé, il n'est attrapé que par la règle des deux dossiers, et seulement là où le système indique qu'une ouverture était en écriture (Windows et macOS, pas Linux).
- **Vitesse.** Avec le gel instantané, un voleur de données est gelé environ 0,1 s après avoir ouvert un appât (il reçoit le faux contenu de l'appât, pas vos vraies données). Sans lui, VexWard attend le journal d'événements : de quelques ms à environ 1 s. Un voleur qui envoie chaque élément au moment où il le lit peut faire sortir quelque chose d'abord ; le gel arrête ce qu'il n'a pas encore envoyé.
- **Un lecteur déjà parti ne mène pas à son parent.** VexWard gèle le programme qui a lancé un lecteur critique en l'examinant pendant qu'il est encore en vie (c'est ce que fait le gel instantané). Un lecteur qui se termine avant l'arrivée de son événement, sur un PC où le gel instantané n'a pas pu l'isoler, est signalé et coupé, mais ce qui l'a lancé reste inconnu. L'accès à Internet de son fichier reste coupé dans tous les cas.
- **Le gel instantané est volontairement prudent.** Il ignore les programmes qui tournent en administrateur et tout ce qu'il ne peut pas identifier avec certitude ; ceux-là sont quand même attrapés par la voie du journal d'événements, juste un peu plus tard.
- **Le code dans le navigateur que vous utilisez n'est pas gelé.** Quand la fenêtre du navigateur que vous utilisez ouvre le faux profil (une extension, ou un voleur qui s'y est injecté), VexWard coupe plutôt Internet à toutes les fenêtres de ce navigateur jusqu'à ce que vous le lui rendiez ; il ne peut pas retirer le code injecté (fermez le navigateur et rouvrez-le). Il ne gèle le programme qui a introduit le code que tant que ce programme garde son accès au navigateur, et seulement s'il s'agit d'un programme que VexWard arrêterait pour avoir lu un appât (un programme signé est nommé, pas arrêté). Un navigateur qui tourne en arrière-plan sans fenêtre ouverte (le « continuer à exécuter en arrière-plan » de Chrome, l'accélération du démarrage d'Edge) compte comme un navigateur que personne n'utilise, et il est gelé s'il ouvre le faux profil. Le navigateur d'un voleur qui s'est déjà terminé quand VexWard regarde est signalé, sans plus rien à geler. Tout cela ne concerne pour l'instant que Windows ; sous Linux et macOS, un navigateur qui ouvre son faux profil donne un avertissement.
- **Logiciel malveillant avec droits d'administrateur.** Un logiciel malveillant exécuté en administrateur peut arrêter le service, effacer la stratégie d'audit ou supprimer des filtres. VexWard alerte si l'audit est désactivé, mais ne peut pas se défendre contre un attaquant qui possède déjà la machine.
- **Si le service est tué en plein incident, ce qu'il avait gelé est arrêté.** Une retenue que plus personne ne peut libérer resterait sinon gelée pour de bon. Cela n'arrive que si le service plante ou est tué ; l'arrêter, le mettre à jour ou le réinstaller libère correctement les retenues (les programmes gelés restent suspendus).
- **L'injection est jugée à ses résultats, pas observée pendant qu'elle a lieu.** Voir un processus écrire du code dans un autre exige un pilote noyau ou la signature d'antivirus protégé de Microsoft, et VexWard n'a ni l'un ni l'autre. Il attrape les voleurs injectés par ce qu'ils lisent (balayages) et, dans les programmes Windows, par le code injecté qu'ils laissent en mémoire. Un voleur injecté dans une application que vous avez approuvée et qui ne lit *que* l'appât pour lequel vous avez approuvé cette application passerait ; rien de réel ne fonctionne ainsi, mais c'est possible. La vérification de la mémoire ignore les programmes qui génèrent légitimement du code (.NET, Java, navigateurs), et les astuces plus récentes qui déguisent du code injecté en fichier sur le disque (module stomping, process ghosting) ne sont pas détectées par elle ; la règle de balayage s'applique quand même à elles. Les processus de bureau de Windows lui-même (`explorer.exe` et quelques autres) ne sont jamais gelés, même avec du code injecté : on leur coupe Internet à la place.
- **Les fenêtres d'alerte sur le bureau nécessitent que vous soyez connecté.** Les détections sont toujours journalisées, les alertes sur le téléphone partent toujours, et les réactions ont lieu dans tous les cas.
- **Certains logiciels légitimes lisent des fichiers** (sauvegarde, synchronisation, outils de recherche, Edge au démarrage). S'il s'agit d'un logiciel signé et installé, VexWard le note discrètement et ne vous dérange pas ; tout le reste pose la question, et un clic sur *C'est le mien* règle l'affaire. Noter ces lectures discrètement signifie aussi qu'un voleur caché dans un programme installé qui lit un appât et s'arrête là ne provoque pas de fenêtre d'alerte ; un voleur qui continue en lisant les données de plusieurs applications, si. Un outil de sauvegarde qui copie tout votre AppData ressemble à un balayage ; autorisez-le à tout lire avec `vexward ignore add "<chemin>" --signer <éditeur>` (ou *C'est le mien* sur l'alerte de balayage, pour les programmes signés).
- **Les agents de programmation sont autorisés à lire.** Un agent de programmation connu au travail n'est jamais arrêté (voir [Agents de programmation](docs/coding-agents.md)), donc ce qui pousse l'agent à lire pour lui non plus : une injection de prompt, une commande qu'on vous persuade de coller, une extension malveillante qui tourne dans VS Code ou Cursor. Tout ce qui est non signé entre l'agent et la lecture, et tout ce qui n'est pas approuvé et le lance, reste jugé comme avant.
- **`~/.aws/credentials` est lu par tous les SDK AWS** (OpenCode, Claude Code, VS Code, Terraform…), donc un programme *signé* qui le lit est seulement journalisé. Les programmes non signés, les hôtes de script et les environnements d'exécution le déclenchent toujours, et les autres appâts ne sont pas concernés.
- **L'autopsie ne peut dire que ce que VexWard a pu voir.** L'enregistreur de vol voit qu'un programme *ouvre* un fichier, pas ce qu'il a lu. Il ne voit pas un programme qui lit le disque sous le système de fichiers, lit un cliché instantané ou se fait remettre les données par votre navigateur (via son port de débogage ou du code injecté dedans) : c'est alors le navigateur qui ouvre. Il n'y a aucune autopsie pour le navigateur que vous utilisez quand on le laisse tourner : il lit vos vrais cookies toute la journée, ce qui ressemblerait à un vol. Il ne connaît que les emplacements de son catalogue ; les données gardées ailleurs ne sont pas surveillées. Il ne peut se porter garant de rien d'antérieur à son démarrage, ni (sous Windows et Linux) d'un nouveau dossier de profil de navigateur avant sa vérification suivante, dans les 5 minutes. Un programme qui s'était déjà terminé quand VexWard a regardé ne peut pas être rattaché avec certitude à une ouverture, et ne l'est pas. Le journal réseau voit ce qu'envoient le programme et les programmes qu'il a lancés, pas les données qu'il a remises à un autre programme déjà en cours d'exécution (du code injecté dans votre navigateur) : « rien n'a quitté ce PC » signifie que rien n'est sorti de leur part. Sous Linux et macOS, il n'y a pas de journal réseau, seules les connexions encore ouvertes au moment du gel sont donc connues. Sous macOS, la lecture de la mémoire d'un programme gelé échoue pour les programmes compilés avec le runtime renforcé d'Apple (la plupart des voleurs de données ne le sont pas).
- **Discret, pas caché.** Le service et le dossier du programme s'appellent « File Access Monitor » pour ne pas se signaler aux logiciels malveillants qui cherchent des pots de miel, tandis que la liste des applications installées et le menu Démarrer de Windows l'affichent sous le nom **VexWard** pour que vous le trouviez toujours, tout comme les propriétés du fichier du programme (voir [Qu'est-ce que famsvc.exe ?](#quest-ce-que-famsvcexe-file-access-monitor)).

## Ce qui change sur votre PC

| Quoi | Où | Annulé à la désinstallation |
|---|---|---|
| Programme | `C:\Program Files\File Access Monitor` | ✓ |
| Service | `FileAccessMonitor`, affiché comme « File Access Monitor », exécute `famsvc.exe` (une copie de `vexward.exe` ; LocalSystem, démarrage automatique) | ✓ |
| Données, alertes, journaux | `C:\ProgramData\FileAccessMonitor` (administrateurs uniquement ; un résumé de l'état dans `public\`) | alertes conservées sauf avec `--purge` |
| Stratégie d'audit | « Auditer le système de fichiers : Succès » | ✓ remise comme avant |
| Enregistreur de vol | une règle d'audit (lecture des données, fichiers placés directement dans le dossier uniquement) sur les dossiers qui contiennent vos vrais profils de navigateur, portefeuilles et clés ; listée dans l'état de VexWard | ✓ seule cette règle est retirée |
| Journal réseau | une session de suivi d'événements Windows nommée `VexWard Network Record`, en mémoire, seulement pendant que le service tourne | ✓ se termine avec le service |
| Preuves | `C:\ProgramData\FileAccessMonitor\evidence` (administrateurs uniquement) : un dossier par programme attrapé | conservées sauf avec `--purge` |
| Appâts | vos dossiers + faux dossiers d'applications | ✓ (les fichiers que vous avez créés vous-même sont conservés) |
| Filtres de pare-feu | fournisseur WFP « VexWard » (uniquement pendant une réaction) | ✓ |
| Règles de noms (piège à mineurs activé) | règles de la Name Resolution Policy Table `{ABA0A0A0-…}` sous `HKLM\SYSTEM\CurrentControlSet\Services\Dnscache\Parameters\DnsPolicyConfig`, pour les seuls noms de pools de minage | ✓ (et avec `vexward miners off`) |
| Clichés instantanés (restauration après rançongiciel activée) | clichés instantanés de volume du disque qui contient vos dossiers, ceux de VexWard (listés dans son état et son journal `undo\copies.log`) ; la limite de stockage des clichés de Windows augmentée du plafond de VexWard (jamais abaissée sous sa valeur d'avant) | ✓ copies de VexWard supprimées ; la limite est rétablie, sauf si des copies occupent désormais cette place (il le dit alors) |
| Icône près de l'horloge | `vexward-app.exe --tray`, lancé sous votre compte par le service à votre connexion (pas de clé Run, pas de tâche planifiée ; `vexward tray off` la masque) | ✓ fermée à la désinstallation |
| Applications installées et menu Démarrer | entrée **VexWard** dans les applications installées et le menu Démarrer de Windows | ✓ |
| PATH | ajoute le dossier du programme | ✓ |

**Ce qui passe par le réseau :** les alertes sur le téléphone que vous configurez ; si vous l'acceptez, la création de canary tokens (votre adresse e-mail est envoyée à canarytokens.org) ; avec les mises à jour automatiques activées, une requête quotidienne à `api.github.com` pour connaître la dernière version ; les listes de blocage de NetShield, s'il est activé ; et, lorsqu'elle manque dans l'installation, la version propre à VexWard de la liste des pools du piège à mineurs ou de l'application de bureau, depuis la même version GitHub et vérifiée avec sa signature. Rien d'autre, aucune télémétrie.

## Questions fréquentes

Plus de réponses dans la [FAQ](docs/FAQ.md), et la place de VexWard à côté de Defender, d'autres outils de sécurité et des canary tokens : [Comment VexWard se situe](docs/comparison.md) (tous deux en anglais).

### VexWard ralentit-il mon PC ?

Non, pas comme le fait un antivirus classique. VexWard n'a pas de pilote noyau, n'analyse pas vos fichiers et n'inspecte pas chaque fichier qu'ouvrent vos programmes. Il dépose quelques dizaines de fichiers appâts et laisse le système d'exploitation ne surveiller que ceux-là : sous Windows, avec son propre audit de fichiers (une règle d'audit NTFS sur chaque appât) et un verrou opportuniste sur chaque appât, tous deux intégrés à Windows ; sous Linux, avec des marques fanotify ; sous macOS, avec l'eslogger d'Apple. Un programme qui ne touche jamais un appât ne croise jamais VexWard. Tant que rien n'en touche un, le service attend surtout : lors d'un test de 10 minutes au repos sur une machine virtuelle Windows 11, il a utilisé environ 0,4 % d'un cœur de processeur et 70 Mo de mémoire, enregistreur de vol et journal réseau compris. Quand un appât est ouvert, VexWard vérifie ce seul programme (sa signature, l'endroit d'où il s'exécute), ce qui prend quelques millisecondes. Le journal réseau facultatif a mesuré bien moins d'un dixième de pour cent d'un cœur pendant de la navigation, des téléchargements et un envoi de 100 Mo, et l'enregistreur de vol ne note que qui ouvre vos vrais fichiers de navigateur et de portefeuille. Sous macOS, eslogger signale chaque fichier ouvert sur le Mac et VexWard y repère les appâts, ce qui coûte un peu plus sur un Mac très sollicité. La vue 3D animée de l'application de bureau utilise un peu de processeur et de carte graphique tant que sa fenêtre est ouverte ; fermez-la et VexWard continue de vous protéger sans elle.

### NetShield fonctionne-t-il avec mon VPN ?

Oui : il interroge le serveur DNS de votre VPN, donc les noms propres à votre VPN continuent de fonctionner et rien ne fuit hors du tunnel (testé avec WireGuard et OpenVPN sous Windows, Linux et macOS). Deux cas où il s'efface et le dit : un VPN qui prend lui-même en charge tout le DNS (le « Override local DNS » de Tailscale, certains VPN d'entreprise) et, sous Windows, un coupe-circuit de VPN qui ne laisse le DNS joindre que le serveur du VPN ; il revient dès que le VPN se déconnecte. Laissez la liste « DNS bypass » désactivée si vous utilisez une application VPN : elle bloque les sites des fournisseurs de VPN. Détails : [docs/netshield.md](docs/netshield.md#vpns) (en anglais).

### Qu'est-ce que famsvc.exe (File Access Monitor) ?

C'est le service d'arrière-plan de VexWard, pas un logiciel malveillant. `famsvc.exe` est une copie identique de `vexward.exe` que Windows exécute comme le service **File Access Monitor** (`FileAccessMonitor`), en LocalSystem, depuis `C:\Program Files\File Access Monitor\famsvc.exe`. Le nom neutre est voulu : un voleur de données qui liste les services n'y voit pas « antivirus », tandis que les applications installées et le menu Démarrer affichent VexWard sous son nom. Pour vérifier le vôtre :

- Clic droit dessus, **Propriétés → Détails** : nom du produit *VexWard*, nom de fichier d'origine `vexward.exe`, la version et l'adresse de ce projet.
- `vexward doctor` nomme le service et le programme exact qu'il exécute, et le signale si cela a déjà été modifié.
- Les versions ne sont pas signées par un certificat de code, comparez donc son SHA-256 avec le `SHA256SUMS.txt` de la version (la ligne de `vexward_<version>_windows_amd64.exe`, ou `arm64`) : `(Get-FileHash "C:\Program Files\File Access Monitor\famsvc.exe").Hash`. Cette liste porte elle-même la signature de publication de VexWard, que le programme de mise à jour vérifie.

Sous macOS, le même service est le démon launchd `com.fileaccessmonitor.service`, qui exécute `famsvc` dans `/Library/Application Support/File Access Monitor/File Access Monitor.app` (le nom que vous activez sous Accès complet au disque). Sous Linux, c'est l'unité systemd `file-access-monitor.service`, qui exécute `/usr/local/lib/file-access-monitor/famsvc`. `sudo vexward doctor` affiche les deux, et `/usr/local/bin/vexward` est un lien vers ce même programme.

## Linux et macOS (tout récents)

C'est sous Windows que VexWard a commencé et qu'il est utilisé depuis le plus longtemps. Sa protection de base fonctionne aussi sous Linux et macOS. Chaque modification est testée de bout en bout sous Linux, sur les machines de GitHub ; macOS est compilé et empaqueté à chaque version. Les deux sont nouveaux : [dites-nous](https://github.com/4inzOoalGown/VexWard/issues) comment cela se passe chez vous.

### macOS 14 ou plus récent

Téléchargez **[VexWard-macOS.pkg](https://github.com/4inzOoalGown/VexWard/releases/latest/download/VexWard-macOS.pkg)** (Apple silicon et Intel) et ouvrez-le. Il n'est pas signé par un certificat de code, donc la première fois macOS dit qu'il ne peut pas vérifier le paquet : ouvrez *Réglages Système → Confidentialité et sécurité*, faites défiler vers le bas, cliquez sur **Ouvrir quand même** à côté du message concernant VexWard-macOS.pkg, puis ouvrez-le à nouveau. Vérifiez d'abord son SHA-256 avec `SHA256SUMS-macos.txt` (`shasum -a 256 VexWard-macOS.pkg`). Activez ensuite l'**Accès complet au disque** pour **File Access Monitor** dans *Réglages Système → Confidentialité et sécurité → Accès complet au disque* : sans lui, macOS ne dit pas à VexWard qui ouvre un fichier. Comme VexWard n'est pas signé, macOS peut prendre un VexWard mis à jour pour un autre programme et lui retirer l'Accès complet au disque ; VexWard vous avertit alors sur le bureau et sur votre téléphone, et `sudo vexward doctor --fix` ouvre le réglage (désactivez-le puis réactivez-le). Sous macOS 27, il se peut que le programme d'installation ne soit pas autorisé à créer certains dossiers d'appâts dans `~/Library/Application Support` ; la configuration laisse alors ces appâts de côté, et VexWard les pose de lui-même dès qu'il a l'Accès complet au disque (`sudo vexward doctor` liste ceux qui attendent encore).

- **Ce qui fonctionne :** remarquer l'ouverture d'un appât grâce à l'**`eslogger`** d'Apple, quelques millisecondes après l'ouverture, y compris les lectures via des liens physiques et les copies faites par le Finder, remontées jusqu'au script qui les a demandées au Finder (l'assistant de copie du Finder est gelé avec ce script, et seulement dans ce cas). Geler avec **`pid_suspend`**, que l'utilisateur du programme ne peut pas annuler. L'enregistreur de vol et l'autopsie (ce qu'un programme attrapé avait déjà ouvert, préparé et vers où il envoyait, y compris depuis sa mémoire ; pas encore si quelque chose a quitté le Mac, ce qui demande le journal réseau dont dispose Windows). Fermer les connexions d'un programme gelé et, en mode Strict, couper tout le Mac avec **`pf`** pendant que les alertes sur le téléphone de VexWard continuent de sortir. Juger les programmes à leur **signature de code** (Apple, Developer ID, App Store) et à ce qui les a lancés. Fenêtres d'alerte sur le bureau, alertes sur le téléphone, **NetShield** (via les réglages DNS de macOS lui-même, en réglage temporaire que macOS abandonne dès que le service de VexWard s'arrête ou se bloque), un service **launchd**, les mises à jour automatiques et `vexward uninstall [--purge]`. Si iCloud Drive synchronise votre Bureau et vos Documents, la configuration demande avant d'y poser des leurres, car ils apparaîtraient sur vos autres appareils Apple.
- **Pas encore :** mettre en pause le programme dans son ouverture, avant qu'il lise (il faut pour cela une autorisation Endpoint Security d'Apple, demandée), couper Internet à un seul programme (il faut une autorisation Network Extension), et la vérification du code injecté. Les secrets sont gardés dans un fichier que seul root peut lire, pas dans le trousseau du système.

### Linux (avec systemd)

```sh
curl -fsSL https://raw.githubusercontent.com/4inzOoalGown/VexWard/main/install.sh | sh
```

Le script télécharge la dernière version pour votre machine, vérifie que sa liste de sommes de contrôle porte une signature valide de la clé de publication de VexWard, contrôle le téléchargement avec elle et lance la configuration ([lisez-le d'abord](install.sh)). La page [Releases](https://github.com/4inzOoalGown/VexWard/releases/latest) propose aussi des fichiers `.deb`, `.rpm` et tarball, pour amd64 et arm64 : installez-en un, puis lancez `sudo vexward install`.

- **Ce qui fonctionne :** le noyau (**fanotify**) arrête un programme dans son `open()` d'un appât jusqu'à ce que VexWard l'ait jugé, si bien qu'un voleur de données est gelé avant d'avoir lu un seul octet ; les liens physiques et les copies renommées sont reconnus. Geler dans un groupe **cgroup v2** que seul root contrôle, pour que l'utilisateur du programme ne puisse pas le dégeler. Couper Internet à un programme gelé et, en mode Strict, isoler la machine, avec **nftables** (les alertes sur le téléphone de VexWard continuent de sortir). Linux n'a pas de signatures de code, donc VexWard se fie à **qui a installé le programme** (un paquet : `dpkg`, `rpm`, `pacman`, `apk`, snap ou flatpak système, dans des dossiers où seul root peut écrire) et à **ce qui l'a lancé** : un `cat` tapé dans votre terminal est un avertissement, le même `cat` lancé par un script issu d'un téléchargement est un voleur de données. Des fenêtres d'alerte sur le bureau avec les mêmes choix que sous Windows, un appât supprimé ou remplacé reposé en moins d'une seconde (avec le nom de qui l'a fait), une confiance pour une sauvegarde planifiée liée à sa commande exacte, un faux profil dans votre vrai Firefox et vos navigateurs basés sur Chromium, un service **systemd**, les mises à jour automatiques et `vexward uninstall [--purge]`. L'enregistreur de vol et l'autopsie, comme sous Windows, avec des marques fanotify sur les dossiers (pas encore le journal réseau : l'autopsie ne peut pas dire si quelque chose est sorti).
- **Pas encore :** les secrets sont gardés dans un fichier que seul root peut lire, non chiffrés avec une clé machine ; sans nftables (systèmes uniquement iptables), VexWard gèle toujours mais ne peut pas couper Internet, et le dit.
- **SELinux** (Fedora, RHEL, CentOS Stream) : la configuration étiquette le dossier du programme VexWard en `bin_t`, pour que systemd exécute le service comme un service ordinaire (avec une règle `semanage fcontext` quand `semanage` est installé ; `sudo vexward uninstall` la retire). Testé sous Fedora 45 (mode enforcing) et sous Ubuntu 24.04 et 26.04 (AppArmor n'a besoin de rien). `sudo vexward doctor` affiche l'étiquette et le domaine du service.

## Compiler

```
go test ./...
go run ./scripts/winres                 # icônes, manifeste et propriétés de fichier Windows (générés, pas dans git)
go build -o dist/vexward.exe ./cmd/vexward
```

Les tests d'intégration qui demandent les droits d'administrateur (vraies règles d'audit, journal de sécurité, WFP) tournent dans la CI, ou en local depuis un shell élevé avec `VEXWARD_INTEGRATION=1 go test ./internal/integration/`. La CI exécute aussi, à chaque push, des suites complètes de bout en bout (installation → faux voleurs de données → geler/arrêter/isoler → désinstallation) sur de vraies machines Windows et Linux. Voir [CONTRIBUTING.md](CONTRIBUTING.md).

## Remerciements

VexWard est gratuit et open source. Le travail sur lequel il repose est celui de vulnix0x4 : s'il vous est utile, vous pouvez soutenir l'auteur d'origine sur [Ko-fi](https://ko-fi.com/vulnix) ou via [GitHub Sponsors](https://github.com/sponsors/vulnix0x4).

## Sécurité

Vous avez trouvé un moyen de contourner ou de détourner VexWard ? Signalez-le en privé : voir [SECURITY.md](SECURITY.md).

## Licence

[MIT](LICENSE) : le A Better Antivirus d'origine est de ses contributeurs, les modifications de VexWard sont de 4inzOoalGown.
