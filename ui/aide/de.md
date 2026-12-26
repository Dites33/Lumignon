## demarrer | Erste Schritte | guirlandes
Lumignon steuert Ihre Lampen und Lichterketten von diesem PC aus, über das Heimnetz. Sie brauchen kein Konto.
### Ihre Lampen finden
1. Installieren Sie jede Lampe und verbinden Sie sie mit der App der Marke mit dem WLAN, falls das noch nicht geschehen ist.
2. Prüfen Sie, ob der PC im selben Netz ist. In einem „Gast“-WLAN sehen sich die Geräte oft nicht.
3. Klicken Sie unter [[Guirlandes]] auf [[Chercher]] oder auf den runden Pfeil oben in der Liste.
> Schalten Sie bei Govee und Yeelight zuerst „LAN-Steuerung“ in der App der Marke ein, in den Einstellungen jeder Lampe. Sonst sieht Lumignon sie nicht.
### Eine Lampe hinzufügen, die nicht erscheint
Klicken Sie oben in der Liste auf +. Wählen Sie die Marke und geben Sie die Adresse der Lampe ein. Sie steht in der App der Marke oder auf der Seite Ihres Routers.
### Ein Gerät koppeln
Bei Nanoleaf und IKEA müssen Sie eine Taste am Gerät drücken, als Beweis, dass Sie zu Hause sind. Klicken Sie auf [[Associer]] und folgen Sie der Anleitung am Bildschirm. IKEA braucht den Dirigera-Hub: Alle seine Lampen kommen auf einmal dazu.
### Das Fenster schließen
Lumignon läuft neben der Windows-Uhr weiter. Das ist für Zeitpläne nötig und um die meisten Lampen zu animieren. Zum Beenden klicken Sie mit der rechten Maustaste auf das Symbol, dann auf [[Quitter Lumignon]].

## lampes | Eine Lampe einschalten und einstellen | guirlandes
!lampes | Die Seite einer Lampe: Zustand, Bedienung und Effekte.
Wählen Sie eine Lampe in der Liste. Ein Klick auf einen Effekt startet ihn sofort.
- [[Luminosité]]: der Regler unter dem Namen der Lampe.
- [[Éteindre]]: Die Lampe geht aus, ihr letzter Effekt bleibt gemerkt. [[Allumer]] startet ihn wieder.
- [[Accorder aussi]]: Die anderen hier gewählten Lampen bekommen gleichzeitig einen Effekt mit demselben Thema.
### Die Einstellungen einer Lampe
Im Reiter [[Réglages]] der Lampe können Sie sie umbenennen und berichtigen, was Lumignon erraten hat.
- [[Type]]: Baum, Vorhang oder Kette. Davon hängen die angebotenen Effekte ab.
- [[Inverser le sens]] und [[Effet miroir]]: wenn das Bild auf dem Kopf steht oder der Text rückwärts läuft.
- [[Vitesse des effets]] und [[Intensité des couleurs]]: nur für diese Lampe.
- [[Teinte]]: für Lampen, die zu kalt oder zu warm wirken, außer Twinkly.
- [[Repérer]]: Die Lampe wird dreimal dunkler und heller, damit Sie wissen, welche es ist.
### Was weiterläuft, wenn Lumignon beendet ist
Ein Twinkly-Effekt ist in der Lichterkette gespeichert und läuft weiter. Andere Marken werden live animiert und bleiben auf ihrer letzten Farbe. WLED kehrt zu seinem eigenen Effekt zurück.
> Schalten Sie eine live animierte Lampe in Lumignon aus. Wenn Sie eine andere App benutzen, kann die Animation sie wieder einschalten.

## effets | Effekte, Farben und Weiß | guirlandes
Die Effekte sind nach Themen geordnet: Weihnachten, Feste, Jahreszeiten, große Show. Die Vorschau zeigt genau das, was an die Lampe geht. Das Feld [[Rechercher un effet]] oben findet einen Effekt nach Namen (Strg + K).
### Eine Nachricht auf einem Vorhang
Der Effekt „Text“ öffnet ein Fenster für Ihre Nachricht, höchstens 80 Zeichen. Akzente werden entfernt, damit sie lesbar bleibt.
### Uhrzeit, Countdown, Stoppuhr
Diese Effekte gibt es für einen Vorhang, unter [[Heure et compteurs]]. Sobald einer läuft, erscheinen unter der Lampe die Tasten [[Pause]] und [[Remettre à zéro]]. Lumignon sendet sie live und muss offen bleiben.
### Eine Farbe oder ein Weiß
Am Ende der Liste wählen Sie [[Couleur unie]] oder [[Blanc réglable]], von 2000 K (warm) bis 6500 K (kalt).
[[Suivre le soleil]] ändert das Weiß nach und nach: warm am Morgen und am Abend, kälter am Mittag. Die beiden Grenzen stellen Sie unter [[Lieu et soleil]] ein.

## playlists | Playlists | playlists
!playlists | Eine Zeile pro Schritt, eine Spalte pro Art von Lichterkette.
Eine Playlist spielt Effekte nacheinander. Bei jedem Schritt wechseln alle Lampen gleichzeitig.
1. Klicken Sie auf +, um eine Playlist zu erstellen, und geben Sie ihr einen Namen.
2. Stellen Sie [[Durée d’une étape]] in Sekunden ein.
3. Klicken Sie auf [[Ajouter une étape]] und wählen Sie einen Effekt.
4. Wählen Sie die Lampen und klicken Sie auf [[Lancer]].
Mit [[Accorder les effets entre eux]] bringt ein Effekt für den Baum dasselbe Thema auf den Vorhang und die Kette. Schalten Sie es aus, um jedes Feld selbst zu wählen.
> Uhrzeit und Zähler passen nicht in eine Playlist, denn Twinkly-Lichter spielen sie allein ab.

## creer | Einen Effekt erstellen | createur
!creer | Oben die Vorschau, darunter eine Karte pro Ebene.
Ein Effekt besteht aus höchstens fünf Ebenen. Die erste ist der Hintergrund, die anderen liegen darüber.
1. Wählen Sie das Muster jeder Ebene: Verlauf, Kometen, Flammen, Text, Bild, Uhrzeit…
2. Ändern Sie Farben, [[Vitesse]], [[Taille]], [[Force]] und [[Sens]].
3. Sehen Sie das Ergebnis auf Baum, Vorhang oder Kette, mit den Tasten unter der Vorschau.
4. Klicken Sie auf [[Enregistrer]] oder auf [[Enregistrer et lancer]].
Keine Idee? [[Surprise]] stellt einen zufälligen Effekt zusammen, den Sie danach ändern können.
### Ein Foto oder ein GIF
Wählen Sie das Muster [[Image ou GIF]]. Das Bild wird auf die Größe der Lampen verkleinert: Einfache, kontrastreiche Zeichnungen wirken am besten.
### Einen Effekt teilen
[[Partager]] speichert eine kleine Datei `.lumignon`. Ihre Freunde öffnen sie mit dem Ordner oben unter [[Mes effets]].
> Wenn ein Effekt zu schnell blinkt, erscheint ein Hinweis. [[Le calmer]] verlangsamt ihn für Sie.

## dessiner | Punkt für Punkt zeichnen | createur
!dessiner | Die Werkstatt: ein Quadrat pro LED.
Die Werkstatt erstellt ein Bild genau in der Größe Ihres Vorhangs oder Ihrer Kette.
1. Wählen Sie unter [[Créer]] das Muster [[Image ou GIF]] und klicken Sie auf [[Dessiner]].
2. Wählen Sie Ihre Lichterkette, eine Anzahl von LEDs oder Breite und Höhe.
3. Zeichnen Sie mit Stift, Radierer, Farbeimer, Linie und Rechtecken. Strg + Z macht rückgängig.
4. Klicken Sie auf [[Utiliser ce dessin]].
### Die Zeichnung animieren
Unter [[Animation]] fügt die Taste + eine Kopie des Bildes hinzu. Ändern Sie sie ein wenig, wiederholen Sie das und klicken Sie auf [[Voir l’animation]].
### Die Zeichnung behalten oder verschicken
[[Exporter en PNG]] und [[Exporter en GIF]] ergeben eine Datei, die sich überall öffnen lässt. In der Werkstatt geöffnet, kommt sie Punkt für Punkt zurück.

## musique | Der Musik folgen | guirlandes
!musique | Die Wahl der Quelle, unter den Effekten einer Lampe.
Unter den Effekten einer Lampe bietet [[Musique]] drei Quellen.
- [[Son du PC]]: alles, was Windows abspielt, etwa Spotify, Deezer, YouTube oder ein Film.
- [[Un dossier de musique]]: Lumignon spielt Ihre Dateien ab, mit einem Player unten im Fenster.
- [[Micro]]: für eine Anlage oder einen Lautsprecher ohne Verbindung zum PC.
Wählen Sie die Quelle und klicken Sie auf [[Suivre la musique]]. [[Ne plus suivre la musique]] oben bringt den vorherigen Effekt zurück.
Bei einem Bluetooth-Lautsprecher kommt der Ton verspätet: Erhöhen Sie [[Retarder les lumières]], bis alles zusammenpasst.
> Lassen Sie bei einem Ordner oder dem Mikrofon das Fenster offen, auch minimiert. IKEA-Lampen sind zu langsam für Musik.

## horaires | Zeitpläne und Termine | programme
!horaires | Oben der Tag, darunter die Einstellungen des Zeitplans.
Ihre Lampen gehen von selbst an und aus.
1. Klicken Sie unter [[Horaires]] auf +.
2. Wählen Sie die Tage und dann eine feste Uhrzeit, den Sonnenaufgang oder den Sonnenuntergang.
3. Wählen Sie den Effekt jeder Lampe.
4. Klicken Sie auf [[Essayer]], um das Ergebnis eine Minute lang zu sehen, dann auf [[Enregistrer]].
[[Allumage progressif]] und [[Extinction progressive]] lassen das Licht in 5 bis 60 Minuten heller und dunkler werden.
### Ein genaues Datum
Mit [[Date]] startet der Effekt an einem bestimmten Tag, einmal oder [[Chaque année]]: Weihnachten, ein Geburtstag, Neujahr. Sie können einen Text und einen [[Compte à rebours]] von zehn Sekunden hinzufügen. Legen Sie das Datum mindestens zehn Minuten vorher an.
### Was hat Vorrang?
Ein Datum geht vor einem wöchentlichen Zeitplan. [[Tout mettre en pause]] hält alles an.
> Der PC muss eingeschaltet sein, nicht im Ruhezustand, und Lumignon offen, auch minimiert neben der Uhr.

## boutons | IKEA-Tasten und Sensoren | boutons
!boutons | Eine Taste im Flur startet einen Effekt auf den gewählten Lampen.
Eine IKEA-Taste kann alle Ihre Lampen steuern, egal welcher Marke. Sie brauchen einen Dirigera-Hub, der mit Lumignon gekoppelt ist.
1. Öffnen Sie unter [[Horaires]] die [[Boutons]] und klicken Sie auf +.
2. Klicken Sie auf [[Le trouver]] und machen Sie die gewünschte Geste: kurz, doppelt oder lang drücken.
3. Wählen Sie die Lampen und ihren Effekt.
4. Klicken Sie auf [[Enregistrer]].
Ein Bewegungs-, Tür- oder Wassermelder funktioniert genauso. [[Remettre comme avant]] greift nach der gewählten Dauer, und [[Seulement la nuit]] verhindert Licht am hellen Tag.
> Die IKEA-App behält ihre eigenen Einstellungen: Steuert die Taste dort schon eine Lampe, geschieht beides. Verlassen Sie sich bei einem Wasserleck nicht allein auf Lumignon.

## telephone | Mit dem Telefon steuern | reglages:telephone
!telephone | Die Adresse zum Öffnen und der Code zum Eintippen.
Im WLAN zu Hause kann ein Telefon einen Effekt oder eine Playlist starten, ausschalten und die Helligkeit einstellen.
1. Öffnen Sie unter [[Réglages]] den Punkt [[Téléphone]] und schalten Sie den Zugriff ein. Wenn Windows fragt, erlauben Sie private Netze.
2. Öffnen Sie auf dem Telefon die angezeigte Adresse im Browser.
3. Klicken Sie auf [[Associer un téléphone]] und tippen Sie den Code am Telefon ein. Er gilt einmal und fünf Minuten lang.
Ein Telefon kann weder Einstellungen ändern noch einen Effekt löschen. Sie können es jederzeit entfernen.
> Die Verbindung ist nicht verschlüsselt. Schalten Sie sie nicht in einem WLAN ein, das Sie mit Fremden teilen, und öffnen Sie diesen Zugriff nie zum Internet.

## produits | Unterstützte Produkte | produits
!produits | Die Liste der Modelle und was über jedes bekannt ist.
[[Produits]] listet die bekannten Modelle nach Marke auf, mit ihren Daten und den passenden Effekten.
Der Punkt zeigt, wie sicher wir sind.
- [[Essayé]]: Eine echte Lichterkette dieses Modells wurde benutzt.
- [[Documenté, pas essayé]]: Das Modell steht in einer Dokumentation.
- [[Selon la communauté]]: Ein freies Projekt steuert es.
- [[Non pilotable]]: Dieses Modell lässt sich nicht über das lokale Netz steuern.
Ein Modell, das nicht in der Liste steht, kann trotzdem funktionieren: Starten Sie eine Suche.

## reglages | Sprache, Themen und Komfort | reglages:apparence
!reglages | Die Themen, hell oder dunkel.
- [[Apparence]]: heller oder dunkler Modus, Themen und eigene Farben.
- [[Langue]]: Französisch, Englisch, Deutsch oder Spanisch.
- [[Lieu et soleil]]: Ihr Ort, um Sonnenaufgang und Sonnenuntergang zu folgen.
- [[Réseau]]: um auch in einem anderen Netz im Haus zu suchen.
- [[Application]]: Lumignon mit Windows starten und bei geschlossenem Fenster weiterlaufen lassen.
### Der sanfte Modus
Unter [[Confort et dépannage]] macht [[Réduire les éclats]] Effekte langsamer oder weicher, die mehr als dreimal pro Sekunde blitzen, auch bei Musik.
> Diese Einstellung macht das Licht ruhiger. Sie ist kein medizinischer Schutz: Lichtempfindliche Personen sollten dem Rat ihres Arztes folgen.

## depannage | Eine Lampe antwortet nicht | reglages:confort
!depannage | Der Doktor nennt die wahrscheinliche Ursache und was Sie versuchen können.
Klicken Sie auf [[Trouver la cause]], auf der Seite der Lampe oder unter [[Confort et dépannage]]. Lumignon prüft das Netz, die Lampe und ihre Marke, ohne etwas zu ändern. Es nennt die wahrscheinliche Ursache und den ersten Schritt.
### Die häufigsten Ursachen
- Die Lampe ist an der Wand ausgeschaltet oder in einem anderen WLAN als der PC.
- „LAN-Steuerung“ ist in der App von Govee oder Yeelight nicht eingeschaltet.
- Die Twinkly-App ist offen: Schließen Sie sie, die Lichterkette erlaubt nur eine Verbindung.
- Die Windows-Firewall blockiert Lumignon: Erlauben Sie es in privaten Netzen.
### „Speicher voll“
Twinkly-Lichter speichern höchstens 16 Effekte. Lumignon fragt, bevor es Effekte löscht, die es nicht erstellt hat.
### Ein Govee-Streifen wechselt die Farbe als Ganzes
Geben Sie in den Einstellungen der Lampe die Anzahl der Segmente an. Nehmen Sie im Zweifel die kleinste Zahl.
### Um Hilfe bitten
[[Copier le rapport]] erstellt einen Text ohne Adresse, Lampennamen oder Schlüssel. Fügen Sie ihn in Ihre Nachricht ein.

## donnees | Ihre Daten | reglages:apropos
Alles bleibt auf diesem PC. Lumignon hat kein Konto und sendet keine Statistik.
- Ihre Einstellungen liegen in `%APPDATA%\Lumignon\config.json`. Kopieren Sie diese Datei, um sie zu behalten.
- Der Ton wird auf diesem PC ausgewertet. Nichts wird aufgenommen oder gesendet.
- Das Internet dient nur zwei Dingen: den Sonnenzeiten und der Suche nach einem Ort. Mit [[Calcul sur ce PC]] brauchen die Sonnenzeiten es nicht mehr.
- Ein Effekt von Freunden enthält nur Einstellungen und ein kleines Bild, nie ein Programm.
