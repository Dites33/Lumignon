# Lumignon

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

## Ce qu'elle fait

- **Détection** des guirlandes Twinkly et Govee sur le réseau du PC et sur d'autres réseaux ou sous-réseaux privés (huit au plus), ou ajout par adresse IP.
- **57 effets**, chacun propre à un type : 18 pour un sapin, 23 pour un rideau, 16 pour une guirlande droite ou un ruban.
- **Créateur d'effets** : jusqu'à cinq couches (dégradé, comètes, spirale, scintillement, flammes…), avec couleurs, vitesse, taille, sens et mélange, et un aperçu en direct sur sapin, rideau ou guirlande. L'effet s'utilise ensuite partout, sur Twinkly et Govee.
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

Idées et observations reprises de [govee-lights-app](https://github.com/SaarthurR/govee-lights-app) (nombres de segments, espacement des commandes, repérage), [twinklyjs](https://github.com/twinklyjs/twinklyjs), [twinkly-web](https://github.com/twinklyjs/twinkly-web) et [xled-docs](https://github.com/xled/xled-docs), tous sous licence MIT. Aucun code n'en est copié.
