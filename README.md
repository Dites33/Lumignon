# Lumignon

Application Windows portable (un seul `.exe`, sans installation) qui détecte les guirlandes lumineuses du réseau local et y charge des effets. Compatible avec les guirlandes Twinkly (firmware 2.x) ; projet indépendant, sans lien avec la marque.

- 18 effets et 4 playlists, portés de `php/twinkly-magie.php` (rendu identique, vérifié image par image).
- Les effets sont envoyés comme films sur le contrôleur : ils continuent après fermeture de l'appli.
- Détection : diffusion UDP 5555 et balayage HTTP du /24 local.
- Interface : WebView2 (inclus dans Windows 10/11), servie en local par l'exécutable.

## Construire

```sh
go install github.com/tc-hib/go-winres@latest
(cd winres && go-winres make --in winres.json --out ../rsrc)
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -H windowsgui" -o Lumignon.exe .
```

Hors Windows, `go run .` lance l'interface sur http://127.0.0.1:8777/ (développement).

## Fichiers

| Fichier | Rôle |
|---|---|
| `effects.go` | Effets et calcul des films |
| `device.go` | API Twinkly (connexion, films, playlists) et détection |
| `main.go` | API locale de l'interface, aperçus |
| `app_windows.go` | Fenêtre WebView2 |
| `index.html` | Interface |
| `mock_test.go` | Faux contrôleur pour les tests |
