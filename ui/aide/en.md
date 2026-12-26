## demarrer | Getting started | guirlandes
Lumignon controls your lamps and light strings from this PC, over your home network. There is no account to create.
### Find your lights
1. Install each light and connect it to the Wi-Fi with its brand's app, if you have not done it yet.
2. Check that the PC is on the same network. A “guest” Wi-Fi often stops devices from seeing each other.
3. In [[Guirlandes]], click [[Chercher]], or the round arrow at the top of the list.
> With Govee and Yeelight, first turn on “LAN Control” in the brand's app, in the settings of each light. Lumignon cannot see them without it.
### Add a light that does not show up
Click + at the top of the list. Choose the brand, then type the address of the light. You will find it in the brand's app or on your router's page.
### Pair a hub
Nanoleaf and IKEA ask you to press a button on the device, to prove that you are at home. Click [[Associer]] and follow the instructions on screen. IKEA needs the Dirigera hub: all its lamps are added at once.
### Close the window
Lumignon keeps running next to the Windows clock. It needs to, for schedules and to animate most lights. To really stop it, right-click its icon, then [[Quitter Lumignon]].

## lampes | Turn on and adjust a light | guirlandes
!lampes | The page of a light: its state, its controls and its effects.
Choose a light in the list. Clicking an effect plays it right away.
- [[Luminosité]]: the slider under the name of the light.
- [[Éteindre]]: the light goes off and its last effect is remembered. [[Allumer]] plays it again.
- [[Accorder aussi]]: the other lights chosen here get an effect with the same theme at the same time.
### The settings of a light
The [[Réglages]] tab of the light lets you rename it and correct what Lumignon guessed.
- [[Type]]: tree, curtain or string. It decides which effects are offered.
- [[Inverser le sens]] and [[Effet miroir]]: when the picture is upside down or the text reads backwards.
- [[Vitesse des effets]] and [[Intensité des couleurs]]: for this light only.
- [[Teinte]]: for lights that look too cold or too warm, except Twinkly.
- [[Repérer]]: the light dims and brightens three times, so you know which one it is.
### What keeps going when Lumignon is stopped
A Twinkly effect is stored in the lights: it keeps playing. Other brands are animated live and stay on their last colour. WLED goes back to its own effect.
> Turn off a live-animated light from Lumignon. If you turn it off with another app, the animation may turn it back on.

## effets | Effects, colours and whites | guirlandes
Effects are sorted by theme: Christmas, holidays, seasons, showstoppers. The preview shows the real calculation sent to the light. The [[Rechercher un effet]] field, at the top, finds an effect by name (Ctrl + K).
### A message on a curtain
The “Text” effect opens a window where you type your message, up to 80 characters. Accents are removed so that it stays readable.
### The time, a countdown, a stopwatch
These effects are offered for a curtain, under [[Heure et compteurs]]. Once one is playing, the [[Pause]] and [[Remettre à zéro]] buttons appear under the light. Lumignon sends them live: it has to stay open.
### A colour or a white
At the bottom of the list, choose a [[Couleur unie]] or an [[Blanc réglable]], from 2000 K (warm) to 6500 K (cool).
[[Suivre le soleil]] changes the white little by little: warm in the morning and evening, cooler at midday. Set its two limits under [[Lieu et soleil]].

## playlists | Playlists | playlists
!playlists | One row per step, one column per type of light.
A playlist plays effects one after the other. At each step, all the lights change at the same time.
1. Click + to create a playlist and give it a name.
2. Set the [[Durée d’une étape]], in seconds.
3. Click [[Ajouter une étape]] and choose an effect.
4. Choose the lights, then click [[Lancer]].
With [[Accorder les effets entre eux]], an effect chosen for the tree brings the same theme to the curtain and the string. Turn it off to choose each cell.
> The time and the counters cannot go into a playlist, because Twinkly lights play it on their own.

## creer | Create an effect | createur
!creer | The preview at the top, then one card per layer.
An effect is a stack of layers, five at most. The first one is the background, the others go on top.
1. Choose the pattern of each layer: gradient, comets, flames, text, image, time…
2. Change the colours, [[Vitesse]], [[Taille]], [[Force]] and [[Sens]].
3. See the result on a tree, a curtain or a string, with the buttons under the preview.
4. Click [[Enregistrer]], or [[Enregistrer et lancer]].
Out of ideas? [[Surprise]] makes up an effect that you can then change.
### A photo or a GIF
Choose the [[Image ou GIF]] pattern. The picture is reduced to the size of the lights: simple drawings with strong contrast work best.
### Share an effect
[[Partager]] saves a small `.lumignon` file. Your friend opens it with the folder at the top of [[Mes effets]].
> If an effect flashes too fast, a message tells you. [[Le calmer]] slows it down for you.

## dessiner | Draw dot by dot | createur
!dessiner | The workshop: one square per LED.
The workshop makes a picture at the exact size of your curtain or string.
1. Under [[Créer]], choose the [[Image ou GIF]] pattern, then click [[Dessiner]].
2. Choose your light, a number of LEDs, or a width and a height.
3. Draw with the pencil, the eraser, the paint bucket, the line and the rectangles. Ctrl + Z undoes.
4. Click [[Utiliser ce dessin]].
### Animate the drawing
Under [[Animation]], the + button adds a copy of the picture. Change it a little, do it again, then click [[Voir l’animation]].
### Keep or send the drawing
[[Exporter en PNG]] and [[Exporter en GIF]] give a file that opens anywhere. Opened again in the workshop, it comes back dot for dot.

## musique | Follow the music | guirlandes
!musique | Choosing the source, below the effects of a light.
Below the effects of a light, [[Musique]] offers three sources.
- [[Son du PC]]: everything Windows plays, such as Spotify, Deezer, YouTube or a film.
- [[Un dossier de musique]]: Lumignon plays your files, with a player at the bottom of the window.
- [[Micro]]: for a hi-fi or a speaker that does not go through the PC.
Choose the source, then click [[Suivre la musique]]. [[Ne plus suivre la musique]], at the top, brings the previous effect back.
With a Bluetooth speaker, the sound comes late: raise [[Retarder les lumières]] until everything falls together.
> For a folder or the microphone, keep the window open, even minimised. IKEA lamps are too slow to follow music.

## horaires | Schedules and dates | programme
!horaires | The day at the top, then the settings of the schedule.
Your lights turn on and off by themselves.
1. Under [[Horaires]], click +.
2. Choose the days, then a fixed time, sunrise or sunset.
3. Choose the effect of each light.
4. Click [[Essayer]] to see the result for one minute, then [[Enregistrer]].
[[Allumage progressif]] and [[Extinction progressive]] raise and lower the light over 5 to 60 minutes.
### An exact date
With [[Date]], the effect starts on a given day, once or [[Chaque année]]: Christmas, a birthday, New Year. You can add a text and a ten-second [[Compte à rebours]]. Create the date at least ten minutes ahead.
### Which one comes first?
A date comes before a weekly schedule. [[Tout mettre en pause]] suspends everything.
> The PC has to be on, not asleep, and Lumignon open, even minimised next to the clock.

## boutons | IKEA buttons and sensors | boutons
!boutons | A button in the hall plays an effect on the lights you choose.
An IKEA button can control all your lights, whatever their brand. You need a Dirigera hub paired with Lumignon.
1. Under [[Horaires]], open [[Boutons]], then click +.
2. Click [[Le trouver]] and do the gesture you want: short, double or long press.
3. Choose the lights and their effect.
4. Click [[Enregistrer]].
A motion, door or leak sensor works the same way. [[Remettre comme avant]] restores the previous state after the time you choose, and [[Seulement la nuit]] avoids turning lights on in daylight.
> The IKEA app keeps its own settings: if the button already controls a lamp there, both will happen. Do not rely on Lumignon alone to warn you of a leak.

## telephone | Control from a phone | reglages:telephone
!telephone | The address to open and the code to type.
From your home Wi-Fi, a phone can play an effect or a playlist, turn lights off and set the brightness.
1. Under [[Réglages]], open [[Téléphone]] and turn on access. If Windows asks for permission, accept for private networks.
2. On the phone, open the address shown in the browser.
3. Click [[Associer un téléphone]] and type the code on the phone. It works once and lasts five minutes.
A phone can neither change settings nor delete an effect. You can remove it at any time.
> The connection is not encrypted. Avoid turning it on on a Wi-Fi shared with strangers, and never open this access to the Internet.

## produits | Supported products | produits
!produits | The list of models and what we know about each one.
[[Produits]] lists the known models, brand by brand, with their specifications and the effects that suit them.
The dot tells you how sure we are.
- [[Essayé]]: real lights of this model were used.
- [[Documenté, pas essayé]]: the model is mentioned in a documentation.
- [[Selon la communauté]]: an open project controls it.
- [[Non pilotable]]: this model has no control over the local network.
A model that is not in the list may still work: run a search.

## reglages | Language, themes and comfort | reglages:apparence
!reglages | The themes, light or dark.
- [[Apparence]]: light or dark mode, themes, and your own colours.
- [[Langue]]: French, English, German or Spanish.
- [[Lieu et soleil]]: your town, to follow sunrise and sunset.
- [[Réseau]]: to search another network of the house as well.
- [[Application]]: start Lumignon with Windows, and keep running with the window closed.
### Gentle mode
Under [[Confort et dépannage]], [[Réduire les éclats]] slows down or smooths the effects that exceed three flashes per second, music included.
> This setting makes lights calmer. It is not medical protection: a photosensitive person should follow their doctor's advice.

## depannage | A light does not respond | reglages:confort
!depannage | The doctor gives the probable cause and what to try.
Click [[Trouver la cause]], on the page of the light or under [[Confort et dépannage]]. Lumignon checks the network, the light and its brand, without changing anything. It gives the probable cause and the first thing to try.
### The most common causes
- The light is switched off at the wall, or on another Wi-Fi than the PC.
- “LAN Control” is not turned on in the Govee or Yeelight app.
- The Twinkly app is open: close it, the lights accept only one connection at a time.
- The Windows firewall blocks Lumignon: allow it on private networks.
### “Memory full”
Twinkly lights hold 16 effects at most. Lumignon asks before deleting those it did not create.
### A Govee strip changes colour all at once
Give its number of segments in the settings of the light. If in doubt, take the smallest number.
### Ask for help
[[Copier le rapport]] prepares a text with no address, light name or key. Paste it into your message.

## donnees | Your data | reglages:apropos
Everything stays on this PC. Lumignon has no account and sends no statistics.
- Your settings are in `%APPDATA%\Lumignon\config.json`. Copy this file to keep them.
- Sound is analysed on this PC. Nothing is recorded or sent.
- The Internet is only used for two things: sunrise and sunset times, and searching for a town. With [[Calcul sur ce PC]], sun times no longer need it.
- An effect received from a friend only holds settings and a small picture, never a program.
