## demarrer | Premiers pas | guirlandes
Lumignon pilote vos lampes et vos guirlandes depuis ce PC, par le réseau de la maison. Il n'y a pas de compte à créer.
### Trouver vos lampes
1. Installez et connectez chaque lampe au Wi-Fi avec l'appli de sa marque, si ce n'est pas déjà fait.
2. Vérifiez que le PC est sur le même réseau. Un Wi-Fi « invité » empêche souvent les appareils de se voir.
3. Dans [[Guirlandes]], cliquez sur [[Chercher]], ou sur la flèche ronde en haut de la liste.
> Avec Govee et Yeelight, activez d'abord « Contrôle LAN » dans l'appli de la marque, dans les réglages de chaque lampe. Sans cela, Lumignon ne les voit pas.
### Ajouter une lampe qui n'apparaît pas
Cliquez sur + en haut de la liste. Choisissez la marque, puis tapez l'adresse de la lampe. Elle se trouve dans l'appli de la marque ou sur la page de votre box.
### Associer un boîtier
Nanoleaf et IKEA demandent un appui sur l'appareil, pour prouver que vous êtes chez vous. Cliquez sur [[Associer]] et suivez la consigne à l'écran. Pour IKEA, il faut le boîtier Dirigera : toutes ses lampes sont ajoutées d'un coup.
### Fermer la fenêtre
Lumignon continue près de l'horloge de Windows. Il en a besoin pour les horaires et pour animer la plupart des lampes. Pour l'arrêter vraiment, faites un clic droit sur son icône, puis [[Quitter Lumignon]].

## lampes | Allumer et régler une lampe | guirlandes
!lampes | La page d'une lampe : son état, ses commandes et ses effets.
Choisissez une lampe dans la liste. Un clic sur un effet le lance tout de suite.
- [[Luminosité]] : le curseur sous le nom de la lampe.
- [[Éteindre]] : la lampe s'éteint, et son dernier effet est retenu. [[Allumer]] le relance.
- [[Accorder aussi]] : les autres lampes choisies ici prennent en même temps un effet du même thème.
### Les réglages d'une lampe
L'onglet [[Réglages]] de la lampe permet de la renommer et de corriger ce que Lumignon a deviné.
- [[Type]] : sapin, rideau ou guirlande. Il décide des effets proposés.
- [[Inverser le sens]] et [[Effet miroir]] : si l'image est tête en bas ou si le texte se lit à l'envers.
- [[Vitesse des effets]] et [[Intensité des couleurs]] : pour cette lampe seulement.
- [[Teinte]] : pour les lampes trop froides ou trop chaudes, sauf Twinkly.
- [[Repérer]] : la lampe baisse et remonte trois fois, pour savoir laquelle c'est.
### Ce qui continue quand Lumignon est arrêté
Un effet Twinkly est gardé dans la guirlande : il continue. Les autres marques sont animées en direct et restent sur leur dernière couleur. WLED reprend son propre effet.
> Éteignez une lampe animée en direct depuis Lumignon. Si vous l'éteignez avec une autre appli, l'animation peut la rallumer.

## effets | Effets, couleurs et blancs | guirlandes
Les effets sont rangés par thème : Noël, fêtes, saisons, grand spectacle. L'aperçu montre le vrai calcul envoyé à la lampe. Le champ [[Rechercher un effet]], en haut, trouve un effet par son nom (Ctrl + K).
### Un message sur un rideau
L'effet « Texte » ouvre une fenêtre où vous tapez votre message, de 80 caractères au plus. Les accents sont retirés pour rester lisibles.
### L'heure, un compte à rebours, un chronomètre
Ces effets sont proposés pour un rideau, dans [[Heure et compteurs]]. Une fois lancés, des boutons [[Pause]] et [[Remettre à zéro]] apparaissent sous la lampe. Lumignon les envoie en direct : il doit rester ouvert.
### Une couleur ou un blanc
En bas de la liste, choisissez une [[Couleur unie]] ou un [[Blanc réglable]], de 2000 K (chaud) à 6500 K (froid).
[[Suivre le soleil]] change le blanc peu à peu : chaud le matin et le soir, plus froid à midi. Ses deux limites se règlent dans [[Lieu et soleil]].

## playlists | Playlists | playlists
!playlists | Une ligne par étape, une colonne par type de guirlande.
Une playlist enchaîne des effets. À chaque étape, toutes les lampes changent en même temps.
1. Cliquez sur + pour créer une playlist et donnez-lui un nom.
2. Réglez [[Durée d’une étape]], en secondes.
3. Cliquez sur [[Ajouter une étape]] et choisissez un effet.
4. Choisissez les lampes, puis cliquez sur [[Lancer]].
Avec [[Accorder les effets entre eux]], un effet choisi pour le sapin amène le même thème sur le rideau et la guirlande. Désactivez-le pour choisir chaque case.
> L'heure et les compteurs ne peuvent pas entrer dans une playlist, car une guirlande Twinkly la joue seule.

## creer | Créer un effet | createur
!creer | L'aperçu en haut, puis une carte par couche.
Un effet est une pile de couches, cinq au plus. La première est le fond, les autres se posent dessus.
1. Choisissez le motif de chaque couche : dégradé, comètes, flammes, texte, image, heure…
2. Changez les couleurs, la [[Vitesse]], la [[Taille]], la [[Force]] et le [[Sens]].
3. Regardez le résultat sur un sapin, un rideau ou une guirlande, avec les boutons sous l'aperçu.
4. Cliquez sur [[Enregistrer]], ou sur [[Enregistrer et lancer]].
En manque d'idées ? [[Surprise]] compose un effet au hasard, que vous pouvez ensuite modifier.
### Une photo ou un GIF
Choisissez le motif [[Image ou GIF]]. L'image est réduite à la taille des lampes : les dessins simples et contrastés passent le mieux.
### Partager un effet
[[Partager]] enregistre un petit fichier `.lumignon`. Votre ami l'ouvre avec le dossier en haut de [[Mes effets]].
> Si un effet clignote trop vite, un message le signale. [[Le calmer]] le ralentit pour vous.

## dessiner | Dessiner point par point | createur
!dessiner | L'atelier : un carré par LED.
L'atelier crée une image à la taille exacte de votre rideau ou de votre guirlande.
1. Dans [[Créer]], choisissez le motif [[Image ou GIF]], puis cliquez sur [[Dessiner]].
2. Choisissez votre guirlande, un nombre de LED, ou une largeur et une hauteur.
3. Dessinez avec le crayon, la gomme, le pot de peinture, le trait et les rectangles. Ctrl + Z annule.
4. Cliquez sur [[Utiliser ce dessin]].
### Animer le dessin
Sous [[Animation]], le bouton + ajoute une copie de l'image. Changez-la un peu, recommencez, puis cliquez sur [[Voir l’animation]].
### Garder ou envoyer le dessin
[[Exporter en PNG]] et [[Exporter en GIF]] donnent un fichier qui s'ouvre partout. Rouvert dans l'atelier, il revient point pour point.

## musique | Suivre la musique | guirlandes
!musique | Le choix de la source, en bas des effets d'une lampe.
En bas des effets d'une lampe, [[Musique]] propose trois sources.
- [[Son du PC]] : tout ce que joue Windows, comme Spotify, Deezer, YouTube ou un film.
- [[Un dossier de musique]] : Lumignon lit vos fichiers, avec un lecteur en bas de la fenêtre.
- [[Micro]] : pour une chaîne ou une enceinte qui ne passe pas par le PC.
Choisissez la source, puis cliquez sur [[Suivre la musique]]. [[Ne plus suivre la musique]], en haut, remet l'effet d'avant.
Avec une enceinte Bluetooth, le son arrive en retard : montez [[Retarder les lumières]] jusqu'à ce que tout tombe ensemble.
> Pour un dossier ou le micro, laissez la fenêtre ouverte, même réduite. Les lampes IKEA sont trop lentes pour suivre la musique.

## horaires | Horaires et dates | programme
!horaires | La journée en haut, puis les réglages de l'horaire.
Vos lampes s'allument et s'éteignent seules.
1. Dans [[Horaires]], cliquez sur +.
2. Choisissez les jours, puis une heure fixe, le lever ou le coucher du soleil.
3. Choisissez l'effet de chaque lampe.
4. Cliquez sur [[Essayer]] pour voir le résultat une minute, puis sur [[Enregistrer]].
[[Allumage progressif]] et [[Extinction progressive]] font monter et baisser la lumière, de 5 à 60 minutes.
### Une date précise
Avec [[Date]], l'effet part un jour donné, une fois ou [[Chaque année]] : Noël, un anniversaire, le Nouvel An. Vous pouvez y ajouter un texte et un [[Compte à rebours]] de dix secondes. Créez la date au moins dix minutes avant.
### Qui passe en premier ?
Une date passe avant un horaire de la semaine. [[Tout mettre en pause]] suspend tout.
> Le PC doit être allumé, sans mise en veille, et Lumignon ouvert, même réduit près de l'horloge.

## boutons | Boutons et capteurs IKEA | boutons
!boutons | Un bouton de l'entrée lance un effet sur les lampes choisies.
Un bouton IKEA peut commander toutes vos lampes, quelle que soit leur marque. Il faut un boîtier Dirigera associé à Lumignon.
1. Dans [[Horaires]], ouvrez [[Boutons]], puis cliquez sur +.
2. Cliquez sur [[Le trouver]] et faites le geste voulu : appui court, double ou long.
3. Choisissez les lampes et leur effet.
4. Cliquez sur [[Enregistrer]].
Un détecteur de mouvement, d'ouverture ou de fuite marche de la même façon. [[Remettre comme avant]] rend l'état précédent après la durée choisie, et [[Seulement la nuit]] évite d'allumer en plein jour.
> L'appli IKEA garde ses propres réglages : si le bouton y commande déjà une lampe, les deux se feront. Ne comptez pas sur Lumignon seul pour vous prévenir d'une fuite.

## telephone | Piloter depuis un téléphone | reglages:telephone
!telephone | L'adresse à ouvrir et le code à taper.
Depuis le Wi-Fi de la maison, un téléphone peut lancer un effet ou une playlist, éteindre et régler la luminosité.
1. Dans [[Réglages]], ouvrez [[Téléphone]] et activez l'accès. Si Windows demande une autorisation, acceptez pour les réseaux privés.
2. Sur le téléphone, ouvrez l'adresse affichée dans le navigateur.
3. Cliquez sur [[Associer un téléphone]] et tapez le code sur le téléphone. Il sert une fois et dure cinq minutes.
Un téléphone ne peut ni changer les réglages, ni effacer un effet. Vous pouvez le retirer à tout moment.
> La connexion n'est pas chiffrée. Évitez de l'activer sur un Wi-Fi partagé avec des inconnus, et n'ouvrez jamais cet accès vers Internet.

## produits | Produits supportés | produits
!produits | La liste des modèles et ce que l'on sait de chacun.
[[Produits]] liste les modèles connus, marque par marque, avec leurs caractéristiques et les effets qui leur vont.
La pastille dit à quel point nous sommes sûrs.
- [[Essayé]] : une vraie guirlande de ce modèle a servi.
- [[Documenté, pas essayé]] : le modèle est cité dans une documentation.
- [[Selon la communauté]] : un projet libre le pilote.
- [[Non pilotable]] : ce modèle n'a pas de commande par le réseau local.
Un modèle absent de la liste peut quand même marcher : lancez une recherche.

## reglages | Langue, thèmes et confort | reglages:apparence
!reglages | Les thèmes, clairs ou sombres.
- [[Apparence]] : mode clair ou sombre, thèmes, et vos propres couleurs.
- [[Langue]] : français, anglais, allemand ou espagnol.
- [[Lieu et soleil]] : votre ville, pour suivre le lever et le coucher du soleil.
- [[Réseau]] : pour chercher aussi sur un autre réseau de la maison.
- [[Application]] : lancer Lumignon avec Windows, et continuer fenêtre fermée.
### Le mode doux
Dans [[Confort et dépannage]], [[Réduire les éclats]] ralentit ou adoucit les effets qui dépassent trois éclats par seconde, musique comprise.
> Ce réglage rend les lumières plus calmes. Ce n'est pas une protection médicale : une personne photosensible doit suivre l'avis de son médecin.

## depannage | Une lampe ne répond pas | reglages:confort
!depannage | Le docteur donne la cause probable et le geste à essayer.
Cliquez sur [[Trouver la cause]], sur la page de la lampe ou dans [[Confort et dépannage]]. Lumignon vérifie le réseau, la lampe et sa marque, sans rien y changer. Il donne la cause probable et le premier geste à essayer.
### Les causes les plus fréquentes
- La lampe est coupée au mur, ou sur un autre Wi-Fi que le PC.
- « Contrôle LAN » n'est pas activé dans l'appli Govee ou Yeelight.
- L'appli Twinkly est ouverte : fermez-la, la guirlande n'accepte qu'une connexion à la fois.
- Le pare-feu de Windows bloque Lumignon : autorisez-le sur les réseaux privés.
### « Mémoire pleine »
Une guirlande Twinkly garde 16 effets au plus. Lumignon demande avant d'effacer ceux qu'il n'a pas créés.
### Un ruban Govee change de couleur en entier
Indiquez son nombre de segments dans les réglages de la lampe. Dans le doute, prenez le plus petit nombre.
### Demander de l'aide
[[Copier le rapport]] prépare un texte sans adresse, ni nom de lampe, ni clé. Collez-le dans votre message.

## donnees | Vos données | reglages:apropos
Tout reste sur ce PC. Lumignon n'a pas de compte et n'envoie aucune statistique.
- Vos réglages sont dans `%APPDATA%\Lumignon\config.json`. Copiez ce fichier pour les garder.
- Le son est analysé sur ce PC. Rien n'est enregistré ni envoyé.
- Internet ne sert qu'à deux choses : les heures du soleil et la recherche d'une ville. Avec [[Calcul sur ce PC]], les heures du soleil n'en ont plus besoin.
- Un effet reçu d'un ami ne contient que des réglages et une petite image, jamais de programme.
