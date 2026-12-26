# Lumignon

A portable Windows app (a single `.exe`, nothing to install) that animates **Twinkly**, **Govee**, **WLED**, **LIFX**, **Nanoleaf**, **Yeelight**, **WiZ** and **IKEA** lights over your local network. The app speaks English, French, German and Spanish. Independent project, not affiliated with these brands.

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
- **WLED**: any controller on the network, strip or matrix, nothing to turn on.
- **LIFX**: colour bulbs, strips, tiles and other matrix lights, nothing to turn on.
- **Nanoleaf**: Light Panels, Canvas, Shapes, Elements, Lines and other lights with a controller. Hold the controller's power button for 5 to 7 seconds, then click "Pair". Essentials bulbs and strips cannot be controlled.
- **Yeelight**: colour lamps with "LAN Control" turned on in the Yeelight app.
- **WiZ**: colour lamps with local communication left on in the WiZ app.
- **IKEA**: lamps connected to a Dirigera hub, colour or white. Click "Pair", then press the button under the hub once, within a minute. All its lamps are added. The older TRÅDFRI gateway is not supported.
- **Tested on real lights**: a 400-LED Twinkly curtain, Govee H619A and H618A strips. **WLED, LIFX, Nanoleaf, Yeelight, WiZ and IKEA are new and have only been tested against simulated lamps**: please report what works and what does not. The "Products" screen says, for each other model, whether it is documented, likely to work or impossible to control.
- **Warning on first launch**: the `.exe` is not signed. Click "More info", then "Run anyway".

## Screenshots

| Effect creator | Schedules |
|---|---|
| ![Effect creator](captures/create-en.jpg) | ![Schedules](captures/schedule-en.jpg) |
| **Supported products** | **Effects for a product** |
| ![Supported products](captures/products-en.jpg) | ![Effects suggested for a curtain](captures/product-effects-en.jpg) |
| **Drawing workshop** | **Inventory wall** |
| ![Drawing workshop](captures/drawing-en.jpg) | ![Inventory wall](captures/inventory-en.jpg) |

## What it does

- **Finds** lights of the eight brands on the PC's network and on other private networks or subnets (up to eight), or lets you add one by IP address.
- **96 effects**, each made for one type: 30 for a tree, 38 for a curtain, 28 for a string or strip. They cover Christmas, Valentine's Day, Halloween, birthdays, New Year, the seasons, and a few showstoppers (galaxy, phoenix, supernova).
- **Supported products**: a "Products" screen lists 157 products from eight brands, with their specifications, how sure we are that they work, and at least ten effects that suit each one that can be controlled.
- **Scrolling text** on a curtain: click "Text", type your message (80 characters) and see it live. Latin alphabet, digits and common punctuation; accents are removed.
- **Effect creator**: up to five layers (gradient, comets, spiral, twinkle, flames, scrolling text…) with colours, speed, size, direction and blending, and a live preview on a tree, curtain or string. Your effects then work everywhere, on every brand.
- **Time, countdown and stopwatch** on a curtain: ready-made effects, with pause and reset, or a layer in the effect creator with your own colours and background.
- **Drawing workshop**, under "Create": make a picture at the size of your light, one dot per LED, from its number of LEDs or a width and height. Pencil, eraser, fill, lines, rectangles, undo, and several frames to animate it. Export it as PNG or GIF, or use it as a layer.
- **IKEA buttons and sensors**: a short, double or long press, motion, a door opening or a leak starts an effect on any light of any brand, for a while or until you change it, and only at night if you wish. Needs a paired Dirigera hub.
- **White that follows the sun**: warm at night, cooler at midday, between two limits you choose.
- **Inventory wall**: paste a list or open a CSV file, then scan barcodes. Each item has its place on the curtain and turns green once scanned; missing ones stay orange and can pulse. Unknown codes are kept, and the result exports as CSV.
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
- **Gentle mode**: Lumignon measures how often each effect flashes. Above three flashes per second, it slows the effect down or smooths it, music included. Off by default, under Settings > Comfort and help. The effect creator also warns when an effect flashes too fast, and can calm it down.
- **Light doctor**: when a light does not respond, "Find the cause" checks the network, the light and its brand, then gives the probable cause and what to try. The report can be copied; it contains no address, light name or key.
- **Solid colour**, **adjustable white** from 2000 to 6500 K, and a **Find** button to tell which light is which.
- **Look**: light, dark or same as the system, six themes and your own themes.

## Good to know

- A Twinkly effect is stored in the lights: it keeps playing when the app is closed.
- The time, countdowns, the stopwatch, the inventory wall and the white that follows the sun are sent live: Lumignon has to keep running, whatever the brand. Playlists cannot contain the first four. On a panel too small for digits, only their colour shows.
- IKEA buttons keep what the IKEA app makes them do: Lumignon acts in addition.
- A Govee light is animated live by Lumignon. If you quit, it stays on with its last colour, without animation. Closing the window does not quit: Lumignon keeps running next to the clock.
- On Govee strips, effects move from segment to segment. This is automatic for 10 models (H16C0, H6056, H608B, H610A, H612B, H616D, H618A, H619A, H61D3, H7038). For others, set the number of segments in the light's settings, otherwise the whole strip changes colour at once; for about thirty more models, the settings suggest a number. This mode is not documented by Govee, so it stays experimental.
- WLED, LIFX, Nanoleaf, Yeelight and WiZ lights are animated live too, so Lumignon has to keep running. If you quit, WLED goes back to its own effect.
- Turn a live-animated lamp off from Lumignon: if you turn it off in another app, the animation may turn it back on.
- A single-colour lamp (most Yeelight and WiZ lamps, LIFX bulbs) shows the colours of an effect one after the other. White-only lamps are not supported, except IKEA ones.
- IKEA lamps receive each command by radio through the hub. A colour lamp follows an effect slowly, with fades, at most one colour every two seconds. A white lamp shows a steady white, warmer or cooler depending on the effect if it can adjust it. Both follow schedules and fades; they do not follow music.
- For a smooth animation, a Yeelight lamp connects back to the PC: allow Lumignon on private networks if Windows asks. Otherwise the animation is slower.
- Lumignon corrects colours for Govee LEDs. Whites and warm tones still vary between models: the "Tint" slider in the light's settings corrects them live.
- Schedules and dates need Lumignon running and the PC on, not asleep. They follow the Windows clock.
- In the ten minutes before a date, Lumignon loads the effects into the Twinkly lights: the current effect may stop for a moment. Create the date at least ten minutes ahead.
- Music needs Twinkly firmware 2.4.14 or later. For a folder or the microphone, keep the window open, even minimised. A speaker that plays by itself (Spotify Connect, for example) does not go through the PC: use the microphone. The lights change quickly: avoid this near anyone who is photosensitive. Gentle mode reduces flashes, but it is not medical protection.
- Twinkly lights accept one session at a time: close the Twinkly app while an effect is loading.
- Twinkly lights hold up to 16 effects. Lumignon asks before deleting effects it did not create.

Settings are stored in `%APPDATA%\Lumignon\config.json`, inventories in `inventaires.json` next to it.

## Security

- The interface only listens on this PC (`127.0.0.1`) and refuses requests coming from websites.
- Phone access is off by default. When on, it opens a separate page on port 48632, limited to private addresses and paired phones (ten at most, removable one by one). The code works once, for five minutes, with five attempts. A phone cannot change settings or delete effects.
- That page is not encrypted (HTTP): leave it off on a Wi-Fi network shared with strangers, and never open this port to the Internet.
- The microphone is only used if you choose it, or briefly to list the sound outputs. Sound is analysed on this PC, as eight levels; nothing is recorded or sent.
- A music folder is read in the window, read-only, once you allow it.
- Lumignon only contacts lights at local network addresses, and never follows a redirect from a light.
- A `.lumignon` file only holds settings and a small image, never code. It is checked before being added.
- Internet services used: Sunrise-Sunset.org or ipgeolocation.io for sun times (your location is sent to them), and Open-Meteo to search for a city. Calculating on this PC avoids the first two. No usage statistics.
- The sun API key is stored unencrypted in `config.json`, in your Windows profile; the interface never shows it again.
- The access token of a paired Nanoleaf or Dirigera is stored the same way, and the interface never shows it. Removing its lights from Lumignon forgets it. If a paired Nanoleaf no longer answers, a search shows its token, unencrypted, to other devices on your network that look like a Nanoleaf, in case its address has changed.
- The Dirigera uses an encrypted connection. Lumignon only sends the token to the hub it was paired with, or to a hub whose certificate is signed by IKEA.
- The seven other brands do not encrypt the local network traffic Lumignon uses: someone already on your network can control the lights too.
- When a Yeelight animation starts, Lumignon opens a port for a few seconds at most and only accepts the connection of that lamp.

## Reporting a security problem

Please do not open a public issue: use the [private report form](https://github.com/Dites33/Lumignon/security/advisories/new). Only you and the maintainer can read it. Details in [SECURITY.md](SECURITY.md).

## Licence

Lumignon is released under the [MIT licence](LICENSE): you may use, change and share it, without warranty, as long as you keep the copyright notice. Licences of the bundled libraries: [ui/licences.txt](ui/licences.txt).

## Building

```sh
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -H windowsgui" -o Lumignon.exe .
go test ./...
```

The code and its comments are in French.

To change the icon or the version, regenerate the Windows resources first:

```sh
go install github.com/tc-hib/go-winres@latest
(cd winres && go-winres make --in winres.json --out ../rsrc)
```

## Releasing a version

1. Change the number in `config.go` (`version`) and in `winres/winres.json` (`ProductVersion`, `FileVersion` and both four-part `version` fields), then run `go-winres` as above.
2. Merge into `main`. GitHub tests, builds and publishes `Lumignon.exe` in the [releases](https://github.com/Dites33/Lumignon/releases).

If the version already has its exe, nothing is published. A release created by hand without an exe gets one.

## Developing

```sh
go test ./...                                 # the render test compares with the PHP script if php is installed
DEMO=1 go test -run TestDemo -timeout 0 .     # interface with fake lights of each brand on http://127.0.0.1:48631/
```

| File | Role |
|---|---|
| `catalogue.go` | List of effects, light types, matching themes |
| `effets_arbre.go`, `effets_rideau.go`, `effets_ligne.go`, `effets_decompte.go` | Effect calculations |
| `effets_fetes.go`, `effets_fetes_rideau.go` | Holidays, seasons and showstoppers |
| `produits.go`, `ui/produits.js` | "Supported products" screen: product sheets, statuses, suggested effects |
| `rendu.go` | Calculation tools, LED positions, films |
| `creations.go`, `images.go`, `ui/createur.js` | User effects: layers, images, sharing |
| `blancs.go` | Whites in kelvins, colour intensity |
| `essai.go` | One-minute trial of a schedule |
| `doux.go` | Gentle mode: measures flashes, slows down or smooths |
| `docteur.go` | Light doctor: checks, probable cause, what to try |
| `fondu.go` | Gradual on and off |
| `musique.go`, `ui/musique.js` | Music: sound analysis, live drawing, Twinkly real time |
| `son_windows.go` | Captures the sound played by the PC (WASAPI) |
| `ui/lecteur.js` | Plays a music folder, chooses the sound output |
| `telephone.go`, `ui/telephone.*` | Control page for the phone, pairing by code |
| `appareil.go` | Known lights, simultaneous start |
| `twinkly.go`, `govee.go` | Protocols and detection |
| `marques.go` | Common base of the lamps animated live: detection, animation, music |
| `wled.go`, `lifx.go`, `nanoleaf.go`, `yeelight.go`, `wiz.go` | Protocol of each brand |
| `ikea.go` | IKEA lamps through the Dirigera hub |
| `boutons.go`, `websocket.go`, `ui/boutons.js` | IKEA buttons and sensors: listening to the hub, actions |
| `minuteur.go` | Time, countdown, stopwatch |
| `soleil_blanc.go` | White that follows the sun |
| `inventaire.go`, `ui/inventaire.js` | Inventory wall |
| `ui/dessin.js` | Drawing workshop, PNG and GIF export |
| `lifx_modeles.go` | Colour LIFX models, from the list published by LIFX |
| `segments_govee.go` | Colours by segment on Govee strips |
| `langues.go`, `ui/langues.json` | Translations: the French text is the key |
| `reseau.go` | Networks searched, allowed addresses |
| `programmation.go`, `soleil.go` | Schedules, sunrise and sunset |
| `config.go` | Saved settings |
| `main.go` | Local API used by the interface |
| `app_windows.go` | Icon next to the clock, WebView2 window, start with Windows |
| `ui/` | Interface (HTML, CSS, JavaScript, no dependency) |
| `php/twinkly-magie.php` | Original script, render reference |

Solar data: [Sunrise-Sunset.org](https://sunrise-sunset.org/). City search: [Open-Meteo](https://open-meteo.com/).

## Thanks

Ideas and observations came from [govee-lights-app](https://github.com/SaarthurR/govee-lights-app), [govee-toolkit](https://github.com/damient/govee-toolkit), [govee-local-api](https://github.com/Galorhallen/govee-local-api), [twinklyjs](https://github.com/twinklyjs/twinklyjs), [twinkly-web](https://github.com/twinklyjs/twinkly-web) and [xled-docs](https://github.com/xled/xled-docs). No code was copied.

The protocols of the other brands were read in [WLED](https://github.com/wled/WLED), the [LIFX product list](https://github.com/LIFX/products), [aionanoleaf](https://github.com/milanmeu/aionanoleaf), [python-yeelight](https://gitlab.com/stavros/python-yeelight), [pywizlight](https://github.com/sbidy/pywizlight), dirigera by [lpgera](https://github.com/lpgera/dirigera) and [Leggin](https://github.com/Leggin/dirigera), and [zigbee-herdsman-converters](https://github.com/Koenkk/zigbee-herdsman-converters).
