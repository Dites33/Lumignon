# Lumignon

**English** · [Français](#francais)

A portable Windows app (a single `.exe`, nothing to install) that animates **Twinkly** and **Govee** lights over your local network. The app speaks English, French, German and Spanish. Independent project, not affiliated with these brands.

![Lights](captures/lights-en.jpg)

**[Download the latest version](https://github.com/Dites33/Lumignon/releases/latest)** (`Lumignon.exe`, under "Assets")

## Compatibility

| System | Supported |
|---|---|
| Windows 11, 64-bit (Intel or AMD) | Yes |
| Windows 10, 64-bit, version 1709 or later | Yes |
| Windows 11 on ARM | Should work through x64 emulation, not tested |
| 32-bit Windows, Windows 7, 8 and 8.1 | No |
| macOS, Linux | No |
| Android, iPhone | No app, but a control page in the phone's browser while the PC is running |

- **Display**: Lumignon uses Microsoft Edge WebView2, already present on Windows 11 and most Windows 10 PCs. If it is missing, the interface opens in your browser.
- **Network**: the PC and the lights must be on the same local network. Allow Lumignon on private networks if Windows asks.
- **Twinkly**: models that can be controlled over the local network, RGB or RGBW. Developed with firmware 2.11.
- **Govee**: models that offer "LAN Control" in the Govee Home app.
- **Tested on real lights**: a 400-LED Twinkly curtain, Govee H619A and H618A strips. The "Products" screen says, for each other model, whether it is documented, likely to work or impossible to control.
- **Warning on first launch**: the `.exe` is not signed. Click "More info", then "Run anyway".

## Screenshots

| Effect creator | Schedules |
|---|---|
| ![Effect creator](captures/create-en.jpg) | ![Schedules](captures/schedule-en.jpg) |
| **Supported products** | **Effects for a product** |
| ![Supported products](captures/products-en.jpg) | ![Effects suggested for a curtain](captures/product-effects-en.jpg) |

## What it does

- **Finds** Twinkly and Govee lights on the PC's network and on other private networks or subnets (up to eight), or lets you add one by IP address.
- **93 effects**, each made for one type: 30 for a tree, 35 for a curtain, 28 for a string or strip. They cover Christmas, Valentine's Day, Halloween, birthdays, New Year, the seasons, and a few showstoppers (galaxy, phoenix, supernova).
- **Supported products**: a "Products" screen lists 121 products from the Twinkly and Govee shops, with their specifications, how sure we are that they work, and at least ten effects that suit each one that can be controlled.
- **Scrolling text** on a curtain: click "Text", type your message (80 characters) and see it live. Latin alphabet, digits and common punctuation; accents are removed.
- **Effect creator**: up to five layers (gradient, comets, spiral, twinkle, flames, scrolling text…) with colours, speed, size, direction and blending, and a live preview on a tree, curtain or string. Your effects then work everywhere, on Twinkly and Govee.
- **Images and GIFs**: converted to 32 × 32 points and 60 frames at most. They look sharpest on a curtain.
- **Sharing**: save an effect as a small `.lumignon` file that someone else opens under "Create".
- **Effect speed and colour intensity**, set for each light.
- **Matching**: the effect chosen for one light can bring the same theme to the others.
- **Playlists**: each step pairs one effect with each type of light, and they all change together.
- **Schedules**: days of the week, several slots a day, fixed times, sunrise or sunset with an offset.
- **Dates**: start an effect at an exact date and time, once or every year (New Year, Christmas, a birthday), with your own text and an optional ten-second countdown. A date takes priority over weekly schedules.
- **Try** a schedule or a date: the effects play for one minute, then the lights go back to what they were doing.
- **Fades**: gradual on and off, from 5 to 60 minutes. Any manual change stops them.
- **Phone**: from your home Wi-Fi, start an effect or a playlist, turn off, set the brightness. Off by default; turn it on under Settings > Phone, then pair with a six-digit code.
- **Music** (experimental): the lights follow what the PC is playing (Spotify, Deezer, YouTube, a film…), a music folder played by Lumignon (MP3, FLAC, WAV, OGG, Opus, M4A, AAC) or the microphone. A setting delays the lights for Bluetooth speakers.
- **Solid colour**, **adjustable white** from 2000 to 6500 K, and a **Find** button to tell which light is which.
- **Look**: light, dark or same as the system, six themes and your own themes.

## Good to know

- A Twinkly effect is stored in the lights: it keeps playing when the app is closed.
- A Govee light is animated live by Lumignon. If you quit, it stays on with its last colour, without animation. Closing the window does not quit: Lumignon keeps running next to the clock.
- On Govee strips, effects move from segment to segment. This is automatic for 10 models (H16C0, H6056, H608B, H610A, H612B, H616D, H618A, H619A, H61D3, H7038). For others, set the number of segments in the light's settings, otherwise the whole strip changes colour at once; for about thirty more models, the settings suggest a number. This mode is not documented by Govee, so it stays experimental.
- Lumignon corrects colours for Govee LEDs. Whites and warm tones still vary between models: the "Tint" slider in the light's settings corrects them live.
- Schedules and dates need Lumignon running and the PC on, not asleep.
- In the ten minutes before a date, Lumignon loads the effects into the Twinkly lights: the current effect may stop for a moment. Create the date at least ten minutes ahead.
- Music needs Twinkly firmware 2.4.14 or later. For a folder or the microphone, keep the window open, even minimised. A speaker that plays by itself (Spotify Connect, for example) does not go through the PC: use the microphone. The lights change quickly: avoid this near anyone who is photosensitive.
- Twinkly lights accept one session at a time: close the Twinkly app while an effect is loading.
- Twinkly lights hold up to 16 effects. Lumignon asks before deleting effects it did not create.

Settings are stored in `%APPDATA%\Lumignon\config.json`.

## Security

- The interface only listens on this PC (`127.0.0.1`) and refuses requests coming from websites.
- Phone access is off by default. When on, it opens a separate page on port 48632, limited to private addresses and paired phones (ten at most, removable one by one). The code works once, for five minutes, with five attempts. A phone cannot change settings or delete effects.
- That page is not encrypted (HTTP): leave it off on a Wi-Fi network shared with strangers, and never open this port to the Internet.
- The microphone is only used if you choose it, or briefly to list the sound outputs. Sound is analysed on this PC, as eight levels; nothing is recorded or sent.
- A `.lumignon` file only holds settings and a small image, never code. It is checked before being added.
- Internet services used: Sunrise-Sunset.org or ipgeolocation.io for sun times (your location is sent to them), and Open-Meteo to search for a city. Calculating on this PC avoids the first two. No usage statistics.
- The sun API key is stored unencrypted in `config.json`, in your Windows profile; the interface never shows it again.
- Twinkly and Govee do not encrypt local network traffic: someone already on your network can control the lights too.

## Reporting a security problem

Please do not open a public issue: use the [private report form](https://github.com/Dites33/Lumignon/security/advisories/new). Only you and the maintainer can read it. Details in [SECURITY.md](SECURITY.md).

## Licence

Lumignon is released under the [MIT licence](LICENSE): you may use, change and share it, without warranty, as long as you keep the copyright notice. Licences of the bundled libraries: [ui/licences.txt](ui/licences.txt).

## Building

```sh
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -H windowsgui" -o Lumignon.exe .
go test ./...
```

The code and comments are in French. The file guide and release steps are in the [French section](#développer).

Thanks to [govee-lights-app](https://github.com/SaarthurR/govee-lights-app), [govee-toolkit](https://github.com/damient/govee-toolkit), [govee-local-api](https://github.com/Galorhallen/govee-local-api), [twinklyjs](https://github.com/twinklyjs/twinklyjs), [twinkly-web](https://github.com/twinklyjs/twinkly-web) and [xled-docs](https://github.com/xled/xled-docs), for ideas and observations. No code was copied.

---

<a id="francais"></a>

# Lumignon (français)

Application Windows portable (un seul `.exe`, sans installation) qui anime les guirlandes **Twinkly** et **Govee** par le réseau local. Projet indépendant, sans lien avec ces marques.

![Guirlandes](captures/guirlandes.jpg)

**[Télécharger la dernière version](https://github.com/Dites33/Lumignon/releases/latest)** (`Lumignon.exe`, sous « Assets »)

## Compatibilité

| Système | Compatible |
|---|---|
| Windows 11, 64 bits (Intel ou AMD) | Oui |
| Windows 10, 64 bits, version 1709 ou plus récente | Oui |
| Windows 11 sur processeur ARM | Devrait fonctionner grâce à l'émulation x64, non testé |
| Windows 32 bits, Windows 7, 8 et 8.1 | Non |
| macOS, Linux | Non |
| Android, iPhone | Pas d'application, mais une page de pilotage dans le navigateur du téléphone, tant que le PC tourne |

- **Affichage** : Lumignon utilise Microsoft Edge WebView2, déjà présent sur Windows 11 et la plupart des Windows 10. S'il manque, l'interface s'ouvre dans le navigateur.
- **Réseau** : le PC et les guirlandes doivent être sur le même réseau local. Autorisez Lumignon sur le réseau privé si Windows le demande.
- **Twinkly** : modèles pilotables par le réseau local, RGB ou RGBW. Mis au point avec le firmware 2.11.
- **Govee** : modèles qui proposent « Contrôle LAN » dans l'appli Govee Home.
- **Essayés sur de vraies guirlandes** : rideau Twinkly de 400 LED, rubans Govee H619A et H618A. L'écran « Produits » dit, pour chaque autre modèle, s'il est documenté, probable ou impossible à piloter.
- **Avertissement au premier lancement** : l'exe n'est pas signé. Cliquez sur « Informations complémentaires », puis « Exécuter quand même ».

## Captures d'écran

| Rideau | Lampe Govee |
|---|---|
| ![Rideau qui joue l'effet Cheminée](captures/rideau.jpg) | ![Ruban Govee qui joue l'effet Bougies](captures/govee.jpg) |
| **Playlists** | **Horaires** |
| ![Playlists](captures/playlists.jpg) | ![Horaires](captures/horaires.jpg) |
| **Créateur d'effets** | **Une image sur un rideau** |
| ![Créateur d'effets](captures/createur.jpg) | ![Image convertie pour un rideau](captures/image.jpg) |
| **Thèmes** | **Réglage de la teinte** |
| ![Thèmes](captures/themes.jpg) | ![Réglages d'une lampe Govee](captures/reglages-govee.jpg) |
| **Produits supportés** | **Effets conseillés pour un produit** |
| ![Produits supportés](captures/produits.jpg) | ![Effets conseillés pour un rideau](captures/produit-effets.jpg) |

## Ce qu'elle fait

- **Détection** des guirlandes Twinkly et Govee sur le réseau du PC et sur d'autres réseaux ou sous-réseaux privés (huit au plus), ou ajout par adresse IP.
- **93 effets**, chacun propre à un type : 30 pour un sapin, 35 pour un rideau, 28 pour une guirlande droite ou un ruban. Ils couvrent Noël, la Saint-Valentin, Halloween, les anniversaires, le Nouvel An, les saisons, et quelques grands spectacles (galaxie, phénix, supernova).
- **Produits supportés** : l'écran « Produits » présente 121 produits des boutiques Twinkly et Govee, avec leurs caractéristiques, le degré de certitude qu'ils fonctionnent, et au moins dix effets adaptés à chaque produit pilotable.
- **Texte défilant** sur un rideau : cliquez sur « Texte », écrivez votre message (80 caractères) et voyez-le en direct. Alphabet latin, chiffres et ponctuation courante ; les accents sont retirés.
- **Créateur d'effets** : jusqu'à cinq couches (dégradé, comètes, spirale, scintillement, flammes, texte défilant…), avec couleurs, vitesse, taille, sens et mélange, et un aperçu en direct sur sapin, rideau ou guirlande. L'effet s'utilise ensuite partout, sur Twinkly et Govee.
- **Images et GIF** : converties en 32 points de côté et 60 dessins au plus. Le rendu est le plus net sur un rideau.
- **Partage** : un effet s'enregistre dans un petit fichier `.lumignon`, que quelqu'un d'autre ouvre dans « Créer ».
- **Vitesse des effets et intensité des couleurs**, réglables pour chaque guirlande.
- **Accords** : l'effet choisi pour une guirlande peut entraîner celui du même thème sur les autres.
- **Playlists** : chaque étape associe un effet par type de guirlande ; toutes changent en même temps.
- **Horaires** : jours de la semaine, plusieurs plages par jour (arrêt puis reprise), heure fixe, lever ou coucher du soleil avec décalage.
- **Dates** : lancer un effet à une date et une heure précises, une fois ou chaque année (Nouvel An, Noël, anniversaire), avec un texte propre à la date et, au choix, un compte à rebours de dix secondes. Une date passe avant les jours de la semaine.
- **Fondus** : allumage et extinction progressifs, de 5 à 60 minutes, pour un horaire ou une date. Un réglage fait à la main les arrête.
- **Téléphone** : depuis le Wi-Fi de la maison, lancer un effet ou une playlist, éteindre, régler la luminosité. Désactivé au départ, à activer dans Réglages > Téléphone, puis à associer avec un code à six chiffres.
- **Musique** (expérimental) : les guirlandes suivent en direct le son que joue le PC (Spotify, Deezer, YouTube, un film…), un dossier de musique lu par Lumignon (MP3, FLAC, WAV, OGG, Opus, M4A, AAC) ou le micro. Un réglage retarde les lumières pour les enceintes Bluetooth.
- **Essayer** un horaire ou une date : les effets jouent une minute, puis les guirlandes reprennent.
- **Couleur unie** au choix, **blanc réglable** de 2000 à 6500 K, et bouton **Repérer** pour reconnaître une guirlande.
- **Langues** : français, anglais, allemand et espagnol, au choix dans les réglages ou selon la langue de Windows.
- **Apparence** : clair, sombre ou comme le système, six thèmes et des thèmes personnels.

## À savoir

- Un effet Twinkly est enregistré dans la guirlande : il continue quand l'application est fermée.
- Une lampe Govee est animée en direct par Lumignon. Si vous le quittez, elle reste allumée sur sa dernière couleur, sans animation ; fermer la fenêtre ne l'arrête pas, il continue près de l'horloge. « Contrôle LAN » doit être activé dans l'appli Govee Home.
- Sur un ruban Govee, les effets avancent d'un segment à l'autre. C'est automatique pour 10 modèles (H16C0, H6056, H608B, H610A, H612B, H616D, H618A, H619A, H61D3, H7038). Pour les autres, indiquez le nombre de segments dans les réglages de la lampe, sinon le ruban change de couleur en entier ; pour une trentaine d'autres modèles, les réglages proposent un nombre. Govee ne documente pas ce mode : il reste expérimental.
- Lumignon corrige les couleurs pour les LED Govee. Les blancs et les teintes chaudes varient quand même d'un modèle à l'autre : le curseur « Teinte », dans les réglages de la lampe, les corrige en direct.
- Les horaires et les dates ont besoin que Lumignon tourne (icône près de l'horloge) et que le PC soit allumé, sans mise en veille.
- Dans les dix minutes avant une date, Lumignon met les effets dans les guirlandes Twinkly : l'effet en cours peut se couper un moment, puis il reprend. Créez la date au moins dix minutes avant l'heure.
- La musique demande une guirlande Twinkly au firmware 2.4.14 ou plus récent. Pour un dossier ou le micro, la fenêtre de Lumignon doit rester ouverte, même réduite ; pas pour le son du PC. Une enceinte qui lit la musique toute seule (Spotify Connect, par exemple) ne passe pas par le PC : prenez le micro. À l'arrêt, l'effet d'avant revient. Les lumières varient vite : à éviter en présence d'une personne photosensible.
- L'heure est celle de Windows.
- Une guirlande Twinkly n'accepte qu'une session à la fois : fermez l'appli Twinkly pendant un chargement.
- Une guirlande Twinkly garde 16 effets au plus. Lumignon demande avant d'effacer des effets qu'il n'a pas créés.

Les réglages sont dans `%APPDATA%\Lumignon\config.json`.

## Sécurité

- L'interface n'écoute que sur ce PC (`127.0.0.1`) et refuse les demandes venues d'un site web.
- L'accès depuis un téléphone est désactivé au départ. Activé, il ouvre une page séparée sur le port 48632, réservée aux adresses privées et aux téléphones associés (dix au plus, retirables un par un). Le code sert une seule fois, pendant cinq minutes, avec cinq essais. Un téléphone ne peut ni changer les réglages, ni effacer des effets.
- Cette page n'est pas chiffrée (HTTP) : sur un Wi-Fi partagé avec des inconnus, laissez-la désactivée. N'ouvrez jamais ce port sur Internet.
- Le micro ne s'allume que si vous le choisissez comme source, ou un instant pour lister les sorties du son. Le son du PC n'est écouté que tant qu'une guirlande le suit. Tout est analysé sur ce PC, en huit niveaux sonores ; rien n'est enregistré ni envoyé.
- Un effet reçu dans un fichier `.lumignon` ne contient que des réglages et une petite image, jamais de code. Il est vérifié avant d'être ajouté.
- Un dossier de musique est lu dans la fenêtre, en lecture seule, après votre accord.
- Lumignon ne contacte que des adresses du réseau local, et ne suit aucune redirection d'une guirlande.
- Seuls services Internet appelés : Sunrise-Sunset.org ou ipgeolocation.io pour les heures du soleil (votre position leur est transmise), et Open-Meteo pour chercher une ville. Le calcul sur ce PC évite les deux premiers. Aucune statistique d'usage.
- La clé API du soleil est enregistrée en clair dans `config.json`, dans votre profil Windows ; l'interface ne la réaffiche jamais.
- Twinkly et Govee n'offrent pas de chiffrement sur le réseau local : quelqu'un déjà connecté à votre réseau peut aussi piloter les guirlandes.

## Signaler un problème de sécurité

N'ouvrez pas d'« issue » publique : utilisez le [formulaire de signalement privé](https://github.com/Dites33/Lumignon/security/advisories/new). Seuls vous et le responsable du projet le lisez. Détails dans [SECURITY.md](SECURITY.md#sécurité).

## Licence

Lumignon est publié sous [licence MIT](LICENSE) : vous pouvez l'utiliser, le modifier et le redistribuer, sans garantie, en gardant la mention de droit d'auteur.

## Construire

```sh
go install github.com/tc-hib/go-winres@latest      # seulement si l'icône ou la version change
(cd winres && go-winres make --in winres.json --out ../rsrc)
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -H windowsgui" -o Lumignon.exe .
```

## Publier une version

1. Changer le numéro dans `config.go` (`version`) et dans `winres/winres.json` (`ProductVersion`, `FileVersion` et les deux champs `version` sur quatre chiffres), puis relancer `go-winres` comme ci-dessus.
2. Fusionner dans `main`. GitHub teste, compile et publie `Lumignon.exe` dans les [releases](https://github.com/Dites33/Lumignon/releases).

Si la version a déjà son exe, rien n'est publié. Une release créée à la main sans exe est complétée.

## Développer

```sh
go test ./...                                 # le test de rendu compare avec le script PHP si php est installé
DEMO=1 go test -run TestDemo -timeout 0 .     # interface avec trois fausses guirlandes sur http://127.0.0.1:48631/
```

| Fichier | Rôle |
|---|---|
| `catalogue.go` | Liste des effets, types de guirlande, accords |
| `effets_arbre.go`, `effets_rideau.go`, `effets_ligne.go`, `effets_decompte.go` | Calcul des effets |
| `effets_fetes.go`, `effets_fetes_rideau.go` | Fêtes, saisons et grands spectacles |
| `produits.go`, `ui/produits.js` | Écran « Produits supportés » : fiches, états, effets conseillés |
| `rendu.go` | Outils de calcul, position des LED, films |
| `creations.go`, `images.go`, `ui/createur.js` | Effets de l'utilisateur : couches, images, partage |
| `blancs.go` | Blancs en kelvins, intensité des couleurs |
| `essai.go` | Essai d'un horaire pendant une minute |
| `fondu.go` | Allumage et extinction progressifs |
| `musique.go`, `ui/musique.js` | Musique : analyse du son, dessin en direct, temps réel Twinkly |
| `son_windows.go` | Écoute du son joué par le PC (WASAPI) |
| `ui/lecteur.js` | Lecture d'un dossier de musique, choix de la sortie |
| `telephone.go`, `ui/telephone.*` | Page de pilotage pour le téléphone, association par code |
| `appareil.go` | Guirlandes connues, lancement simultané |
| `twinkly.go`, `govee.go` | Protocoles et détection |
| `segments_govee.go` | Couleurs par segment des rubans Govee |
| `langues.go`, `ui/langues.json` | Traductions : le texte français sert de clé |
| `reseau.go` | Réseaux explorés, adresses autorisées |
| `programmation.go`, `soleil.go` | Horaires, lever et coucher du soleil |
| `config.go` | Réglages conservés |
| `main.go` | API locale de l'interface |
| `app_windows.go` | Icône près de l'horloge, fenêtre WebView2, démarrage avec Windows |
| `ui/` | Interface (HTML, CSS, JavaScript, sans dépendance) |
| `php/twinkly-magie.php` | Script d'origine, référence du rendu |

Licences des bibliothèques liées à l'exe : [ui/licences.txt](ui/licences.txt), aussi dans Réglages > À propos.

Données solaires : [Sunrise-Sunset.org](https://sunrise-sunset.org/). Recherche de villes : [Open-Meteo](https://open-meteo.com/).

## Merci

Idées et observations reprises de [govee-lights-app](https://github.com/SaarthurR/govee-lights-app) (nombres de segments, espacement des commandes, repérage), [govee-toolkit](https://github.com/damient/govee-toolkit) et [govee-local-api](https://github.com/Galorhallen/govee-local-api) (couleurs par segment), [twinklyjs](https://github.com/twinklyjs/twinklyjs), [twinkly-web](https://github.com/twinklyjs/twinkly-web) et [xled-docs](https://github.com/xled/xled-docs). Aucun code n'en est copié.
