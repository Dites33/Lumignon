# Lumignon : repères pour la suite

Application Windows (Go + WebView2, interface sans dépendance). L'interface et le code sont en français ; tout ce qui se publie sur GitHub est en anglais. Voir `README.md` pour les fichiers et les commandes.

## Règles

- Publier en anglais seulement (demande de Christophe) : titres et textes des PR, messages de commit, notes de version, issues, commentaires, `README.md`, `SECURITY.md`, messages de `publier.yml`, captures du README.
- Lancer `go test ./...` et `GOOS=windows go vet .` avant de livrer.
- `php/twinkly-magie.php` est la référence du rendu sapin et rideau, validée sur de vraies guirlandes. Si un effet change en Go, le changer aussi en PHP, ou retirer l'effet de `TestIdentiqueAuPHP`.
- Quand le calcul d'un effet change, augmenter `versionRendu` dans `twinkly.go`, sinon les guirlandes gardent l'ancien film.
- Un nouvel effet s'ajoute dans `catalogue.go`, avec une ligne dans `accords`.
- Les effets des catégories fêtes, saisons et grand spectacle (`nouveau()`) ne sont pas dans le script PHP. Ils doivent savoir se réduire à une seule LED (`formeUnie`, `TestNouveauxSurUneLampe`) et ne jamais dépasser 3 éclats par seconde sur une LED.
- Un nouveau motif du créateur va dans `motifs` et `calque.point` (`creations.go`), puis dans `MOTIFS` (`ui/createur.js`). Un effet partagé reste une recette : jamais de code.
- Quand un module entre dans l'exe, ajouter sa licence à `ui/licences.txt` (`TestLicences`).
- Ne jamais effacer sans accord des effets que Lumignon n'a pas créés (`errMemoire`).
- Tout texte affiché s'écrit en français et passe par `tr` dans `ui/app.js` ; ajouter ses traductions (anglais, allemand, espagnol) dans `ui/langues.json`. `TestLangues` signale les oublis, y compris pour les messages du moteur.
- Quand un écran change, mettre à jour l'aide (`ui/aide/*.md`, les quatre langues) et ses captures. Un bouton cité s'écrit `[[Clé française]]`. `TestAide` compare les langues.
- Notes de version en anglais dans `notes/<version>.md` : `publier.yml` les met dans la release.
- La clé API du soleil ne ressort jamais de l'API locale en clair.

## Ce qu'on a appris du firmware Twinkly 2.11

- `movies/new` refuse un `unique_id` en majuscules (code 1111).
- L'effet se choisit par `movies/current` ; `led/movies/current` n'existe pas.
- Une seule session à la fois : « Invalid Token » ou `verify` en 1102 quand une autre application se connecte. Il faut tout reprendre depuis `login`, puis renvoyer l'effet entier.
- Pendant un chargement, la guirlande est en mode `color` : si on s'arrête avant le lancement, elle reste figée sur une couleur.
- En RGBW, l'ordre des octets est blanc, rouge, vert, bleu.

## Dates et compte à rebours

- Un film Twinkly boucle : minuit est dans le film (`decompte`, 22 s), lancé à T-10 s, puis remplacé à T+11 s.
- Charger un film coupe l'effet en cours : `precharger` le fait dans les dix minutes avant, puis remet l'effet.
- À confirmer sur de vraies guirlandes : le film repart-il de sa première image quand une autre était en cours ?

## Effets en direct, boutons, soleil, dessin

- Un film Twinkly boucle : l'heure et les compteurs (`minuteur.go`) passent par `enDirect` (`rt`, comme la musique). `e.direct()` : catégorie « Heure et compteurs », ou recette qui commence par `direct|`. Jamais dans une playlist.
- Le réglage d'un compteur suit l'identifiant : `rideau/chrono@<ms>` (marche), `rideau/chrono=<s>` (pause). `effetParID` et `accorde` l'ignorent ; en JS, passer par `base(id)`.
- `boutons.go` : une écoute WebSocket par clé de Dirigera (`wss://ip:8443/v1`), rouverte seule. `isOn` d'un détecteur ne compte que s'il n'annonce pas `isDetected`. Messages lus dans les projets de lpgera et de Leggin : à confirmer sur les vrais boutons de Christophe.
- Un effet lancé « pour un moment » passe par `passages`, qui remet l'état d'avant, sauf si la lampe a été changée à la main.
- Blanc du soleil : contenu `couleur` d'identifiant `soleil`. `suivreSoleil` ne rallume jamais une lampe éteinte ailleurs.
- Le mur d'inventaire est retiré de cette version depuis la 1.1.0 : il est réservé à la version Premium (dépôt privé). `inventaires.json` reste sur le PC, sans y toucher.
- Dessin : une couche `image` avec `Grille`, un point par LED (`surGrille`, `TestDessinSurGrille`). 1024 points au plus, 250 de côté. Le GIF exporté est agrandi 16 fois : rouvert dans l'atelier, il revient point pour point.
- Une nouvelle page JS s'ajoute à `ui/index.html` et à la liste de `TestLangues`.

## Rideau

- 400 LED : 20 fils de 20 ; 210 LED : 10 fils de 21. Fils à 15 cm, LED d'un fil à 10 cm (`ecartFils`) : 20 sur 20 n'est pas un carré. Christophe a trouvé les premiers effets trop gros et le texte illisible.
- Dessiner dans les proportions réelles : `st.kx`, `st.ky`, ou `led.x`, `led.y`. Tailles de points par `st.grain` et `st.visible`, jamais plus petites qu'une LED.
- Un relevé au téléphone est irrégulier : `parFils` retrouve la grille par l'ordre du câblage.
- Vérifier un effet en 20×20 et en 10×21.

## Govee

- Les couleurs passent par `octetsGovee` : une LED n'assombrit pas les teintes moyennes comme un écran. Sans `versLED`, l'orange devient jaune pâle (constaté sur H619A et H618A).
- Espacer les commandes de 120 ms, et n'envoyer `B1 01` qu'une fois : le répéter pendant l'animation peut éteindre le ruban (observé par govee-lights-app).
- API locale officielle : recherche en multicast 239.255.255.250:4001, réponses sur 4002, commandes sur 4003.
- Couleurs par segment (`segments_govee.go`), non documentées par Govee : flux `razer`, ou `ptReal` avec un masque pour les modèles déclarés sans `razer` (`sansRazer`, H618A). Activées d'office pour les modèles de `segmentsGovee`, sauf si l'utilisateur a choisi (`SegmentsChoisis`).
- Trop de segments demandés peut éteindre le ruban ; trop peu l'étire seulement. Dans le doute, prendre le plus petit nombre. H619A (10) et H618A (15) : à confirmer sur les vrais rubans.
- Après `B1 01`, attendre avant d'envoyer des couleurs. Pendant le flux, une lampe peut ne pas répondre à `devStatus`.
- Un ruban a 10 à 20 segments : un motif de moins de 4 segments clignote au lieu d'avancer, un point plus fin qu'un segment aussi (`fins`).

## Autres marques (WLED, LIFX, Nanoleaf, Yeelight, WiZ)

- Base commune `directe` (`marques.go`) : une marque écrit l'interface `lampe` et s'inscrit dans `fabriques`. `errFlux` veut dire « cette couleur passe par le flux ». Tout est essayé sur les fausses lampes de `marques_test.go`, rien sur de vraies.
- WLED : DDP sur UDP 4048, il reprend son effet quand le flux s'arrête. LIFX : UDP 56700. Nanoleaf : HTTP 16021, puis extControl v2 sur UDP 60222. Yeelight : TCP 55443 ; en mode musique, c'est la lampe qui se connecte au PC, sinon repli lent. WiZ : UDP 38899.
- Le jeton Nanoleaf (`Cle`) ne ressort jamais de l'API locale. Les Essentials (Thread ou Bluetooth) ne se pilotent pas.
- IKEA (`ikea.go`) : un boîtier Dirigera, plusieurs lampes, donc plusieurs `Appareil` avec la même clé (`jeton|empreinte du certificat`). Le jeton ne part que vers un certificat déjà vu ou signé par IKEA. Radio lente : une couleur toutes les 2 s par lampe, 250 ms entre deux ordres d'animation, pas de musique. `Blanc` : lampe sans couleurs, blanc fixe pendant un effet. Christophe a une Dirigera et des lampes de tous types.
- `lifx_modeles.go` vient de `products.json` de LIFX/products : le régénérer pour de nouveaux modèles.
- À confirmer sur de vraies lampes : couleurs de chaque marque, luminosité Nanoleaf pendant le flux, sens des tuiles LIFX, rallumage d'une Yeelight ou d'une WiZ éteinte ailleurs.

## Produits

- `produits.go` : fiches des boutiques fr-fr, relevées le 26 décembre 2026. Un état ne monte à « essayé » que si une vraie guirlande de ce modèle a servi. Ne rien deviner : un champ absent de la fiche reste vide.
- Listes d'origine : https://app-h5.govee.com/user-manual/wlan-guide (LAN officiel), govee-local-api (segments par masque, `segmentsConseilles`, jamais appliqués d'office), xled-docs (Twinkly).
- Les Twinkly « Gold » (GOP, blancs et ambre) : ordre des octets inconnu, à voir sur une vraie guirlande.
- Matrix (480 et 500 LED) : pas de 5 cm dans les deux sens (`matrice`).

## Téléphone et musique

- La page du téléphone a son propre serveur (`telephone.go`) : n'y ajouter que des actions sans danger, jamais `forcer`, les réglages ni la clé du soleil. Le jeton n'est gardé que haché.
- Musique : `led/mode` `rt`, puis UDP 7777, format 3, 900 octets au plus par datagramme. Écrit d'après xled-docs, à confirmer sur de vraies guirlandes. Sans envoi, la guirlande revient seule à son film.
- « musique » ne devient jamais `Dernier` : « Reprendre » doit rendre l'effet d'avant.
- Le micro se lit par un AudioWorklet (`ui/tic.js`), car les minuteries ralentissent quand la fenêtre est réduite.

- Sources : `pc` (WASAPI loopback, dans le moteur), `fichiers` (dans la fenêtre), vide pour le micro. L'analyse existe en double, `musique.go` et `ui/musique.js` : changer les deux.
- Wine ne connaît pas le mode loopback : le reste de `son_windows.go` s'y vérifie avec une entrée ordinaire (eCapture, sans l'option).
- Pas de compte Spotify ni Deezer : Spotify interdit aux applications connectées d'analyser sa musique, Deezer n'ouvre plus d'accès aux particuliers (vérifié en décembre 2026).

## Mode doux et docteur

- `doux.go` : `calmer` mesure les éclats (seuil de 10 % par couleur, un quart des LED, trois par seconde au plus), ralentit jusqu'à la moitié, sinon lisse (`lissage`). Mode éteint : le rendu ne change pas d'un octet. Dire « réduit les éclats », jamais « sans danger pour l'épilepsie ».
- La signature d'un film Twinkly ne change que pour les effets adoucis. Si `lissage` ou `calmer` change, augmenter `versionRendu`.
- Une image en direct passe par `animationDouce` ou, pour la musique, par `lissage` : ne pas créer d'autre chemin.
- `docteur.go` ne change rien à la lampe. Ses textes passent par `dit` (vérifiés par `TestLangues`) et ne contiennent ni adresse, ni nom, ni jeton. Un texte ne commence pas par `%d` : `trs` ne le traduirait pas. Toujours parler de cause probable.
- Le docteur n'a servi que sur des lampes simulées : à confirmer sur de vraies pannes.

## Données venues du réseau

- Une lampe peut mentir (`securite_test.go`) : borner les textes (`court`, `couper`), les positions (`coordsSaines`), les grilles (`zones.forme`) et le nombre d'adresses (`trouveesMax`, `chacun`).
- Un calcul lancé dans une goroutine se termine par `defer rattraper(...)` : une panique arrêterait toutes les lampes.
- Ne jamais écrire une réponse HTTP avec `mu` tenu.
- Fenêtre : sa taille est en pixels physiques, donc environ 880 × 573 à l'ouverture sur un écran à 150 %. Vérifier les écrans à cette taille.

## Idées

- « Annuler » après une suppression.
- Meilleure répartition des confettis et de la disco sur le sapin (remarque de la revue design).
- Onde dorée quand quelqu'un sonne, par Home Assistant.
- Version sans PC allumé (Raspberry Pi ou module Home Assistant).
