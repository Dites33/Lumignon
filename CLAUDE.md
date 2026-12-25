# Lumignon : repères pour la suite

Application Windows (Go + WebView2, interface sans dépendance). Tout est en français : interface, code, commits. Voir `README.md` pour les fichiers et les commandes.

## Règles

- Lancer `go test ./...` et `GOOS=windows go vet .` avant de livrer.
- `php/twinkly-magie.php` est la référence du rendu sapin et rideau, validée sur de vraies guirlandes. Si un effet change en Go, le changer aussi en PHP, ou retirer l'effet de `TestIdentiqueAuPHP`.
- Quand le calcul d'un effet change, augmenter `versionRendu` dans `twinkly.go`, sinon les guirlandes gardent l'ancien film.
- Un nouvel effet s'ajoute dans `catalogue.go`, avec une ligne dans `accords`.
- Ne jamais effacer sans accord des effets que Lumignon n'a pas créés (`errMemoire`).
- Tout texte affiché s'écrit en français et passe par `tr` dans `ui/app.js` ; ajouter ses traductions (anglais, allemand, espagnol) dans `ui/langues.json`. `TestLangues` signale les oublis, y compris pour les messages du moteur.
- La clé API du soleil ne ressort jamais de l'API locale en clair.

## Ce qu'on a appris du firmware Twinkly 2.11

- `movies/new` refuse un `unique_id` en majuscules (code 1111).
- L'effet se choisit par `movies/current` ; `led/movies/current` n'existe pas.
- Une seule session à la fois : « Invalid Token » ou `verify` en 1102 quand une autre application se connecte. Il faut tout reprendre depuis `login`, puis renvoyer l'effet entier.
- Pendant un chargement, la guirlande est en mode `color` : si on s'arrête avant le lancement, elle reste figée sur une couleur.
- En RGBW, l'ordre des octets est blanc, rouge, vert, bleu.

## Govee

- API locale officielle : recherche en multicast 239.255.255.250:4001, réponses sur 4002, commandes sur 4003.
- Couleurs par segment : commande `razer`, non documentée par Govee, donc expérimentale et réglée à 0 par défaut.

## Idées

- Meilleure répartition des confettis et de la disco sur le sapin (remarque de la revue design).
- Compte à rebours du 31 décembre.
- Onde dorée quand quelqu'un sonne, par Home Assistant.
- Version sans PC allumé (Raspberry Pi ou module Home Assistant).
