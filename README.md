# Lumignon

Application Windows portable (un seul `.exe`, sans installation) qui anime les guirlandes **Twinkly** et **Govee** par le réseau local. Projet indépendant, sans lien avec ces marques.

![Guirlandes](captures/guirlandes.jpg)

## Ce qu'elle fait

- **Détection** des guirlandes Twinkly et Govee, ou ajout par adresse IP.
- **57 effets**, chacun propre à un type : 18 pour un sapin, 23 pour un rideau, 16 pour une guirlande droite ou un ruban.
- **Accords** : l'effet choisi pour une guirlande peut entraîner celui du même thème sur les autres.
- **Playlists** : chaque étape associe un effet par type de guirlande ; toutes changent en même temps.
- **Horaires** : jours de la semaine, plusieurs plages par jour (arrêt puis reprise), heure fixe, lever ou coucher du soleil avec décalage.
- **Apparence** : clair, sombre ou comme le système, six thèmes et des thèmes personnels.

## À savoir

- Un effet Twinkly est enregistré dans la guirlande : il continue quand l'application est fermée.
- Une lampe Govee ne mémorise rien : Lumignon l'anime en direct et doit rester ouvert. « Contrôle LAN » doit être activé dans l'appli Govee Home.
- Les horaires ont besoin que Lumignon tourne (icône près de l'horloge) et que le PC soit allumé.
- Une guirlande Twinkly n'accepte qu'une session à la fois : fermez l'appli Twinkly pendant un chargement.
- Une guirlande Twinkly garde 16 effets au plus. Lumignon demande avant d'effacer des effets qu'il n'a pas créés.

Les réglages sont dans `%APPDATA%\Lumignon\config.json`.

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
| `effets_arbre.go`, `effets_rideau.go`, `effets_ligne.go` | Calcul des effets |
| `rendu.go` | Outils de calcul, position des LED, films |
| `appareil.go` | Guirlandes connues, lancement simultané |
| `twinkly.go`, `govee.go` | Protocoles et détection |
| `programmation.go`, `soleil.go` | Horaires, lever et coucher du soleil |
| `config.go` | Réglages conservés |
| `main.go` | API locale de l'interface |
| `app_windows.go` | Icône près de l'horloge, fenêtre WebView2, démarrage avec Windows |
| `ui/` | Interface (HTML, CSS, JavaScript, sans dépendance) |
| `php/twinkly-magie.php` | Script d'origine, référence du rendu |

Données solaires : [Sunrise-Sunset.org](https://sunrise-sunset.org/). Recherche de villes : [Open-Meteo](https://open-meteo.com/).
