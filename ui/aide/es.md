## demarrer | Primeros pasos | guirlandes
Lumignon controla sus lámparas y guirnaldas desde este PC, por la red de casa. No hay que crear ninguna cuenta.
### Encontrar sus lámparas
1. Instale cada lámpara y conéctela al wifi con la aplicación de su marca, si aún no lo ha hecho.
2. Compruebe que el PC está en la misma red. En un wifi «de invitados», los aparatos a menudo no se ven entre sí.
3. En [[Guirlandes]], haga clic en [[Chercher]] o en la flecha redonda de arriba de la lista.
> Con Govee y Yeelight, active primero «Control LAN» en la aplicación de la marca, en los ajustes de cada lámpara. Si no, Lumignon no las ve.
### Añadir una lámpara que no aparece
Haga clic en + arriba de la lista. Elija la marca y escriba la dirección de la lámpara. La encontrará en la aplicación de la marca o en la página de su router.
### Vincular un aparato
Nanoleaf e IKEA piden pulsar un botón del aparato, para probar que está en casa. Haga clic en [[Associer]] y siga las indicaciones de la pantalla. IKEA necesita el concentrador Dirigera: todas sus lámparas se añaden de una vez.
### Cerrar la ventana
Lumignon sigue junto al reloj de Windows. Lo necesita para los horarios y para animar la mayoría de las lámparas. Para detenerlo del todo, haga clic derecho en su icono y luego en [[Quitter Lumignon]].

## lampes | Encender y ajustar una lámpara | guirlandes
!lampes | La página de una lámpara: su estado, sus mandos y sus efectos.
Elija una lámpara de la lista. Un clic en un efecto lo inicia enseguida.
- [[Luminosité]]: el control deslizante bajo el nombre de la lámpara.
- [[Éteindre]]: la lámpara se apaga y se recuerda su último efecto. [[Allumer]] lo vuelve a iniciar.
- [[Accorder aussi]]: las otras lámparas elegidas aquí reciben a la vez un efecto del mismo tema.
### Los ajustes de una lámpara
La pestaña [[Réglages]] de la lámpara permite cambiar su nombre y corregir lo que Lumignon ha adivinado.
- [[Type]]: árbol, cortina o guirnalda. Decide los efectos propuestos.
- [[Inverser le sens]] y [[Effet miroir]]: si la imagen está boca abajo o el texto se lee al revés.
- [[Vitesse des effets]] e [[Intensité des couleurs]]: solo para esta lámpara.
- [[Teinte]]: para lámparas demasiado frías o cálidas, excepto Twinkly.
- [[Repérer]]: la lámpara baja y sube tres veces, para saber cuál es.
### Lo que sigue cuando Lumignon está parado
Un efecto Twinkly se guarda en la guirnalda: continúa. Las otras marcas se animan en directo y se quedan en su último color. WLED vuelve a su propio efecto.
> Apague desde Lumignon una lámpara animada en directo. Si la apaga con otra aplicación, la animación puede volver a encenderla.

## effets | Efectos, colores y blancos | guirlandes
Los efectos están ordenados por tema: Navidad, fiestas, estaciones, gran espectáculo. La vista previa muestra el cálculo real que se envía a la lámpara. El campo [[Rechercher un effet]], arriba, encuentra un efecto por su nombre (Ctrl + K).
### Un mensaje en una cortina
El efecto «Texto» abre una ventana donde escribe su mensaje, de 80 caracteres como máximo. Los acentos se quitan para que se lea bien.
### La hora, una cuenta atrás, un cronómetro
Estos efectos se proponen para una cortina, en [[Heure et compteurs]]. Una vez iniciados, aparecen los botones [[Pause]] y [[Remettre à zéro]] bajo la lámpara. Lumignon los envía en directo: debe quedar abierto.
### Un color o un blanco
Al final de la lista, elija [[Couleur unie]] o [[Blanc réglable]], de 2000 K (cálido) a 6500 K (frío).
[[Suivre le soleil]] cambia el blanco poco a poco: cálido por la mañana y por la noche, más frío a mediodía. Sus dos límites se ajustan en [[Lieu et soleil]].

## playlists | Listas de efectos | playlists
!playlists | Una fila por paso, una columna por tipo de guirnalda.
Una lista reproduce efectos uno tras otro. En cada paso, todas las lámparas cambian a la vez.
1. Haga clic en + para crear una lista y póngale un nombre.
2. Ajuste [[Durée d’une étape]], en segundos.
3. Haga clic en [[Ajouter une étape]] y elija un efecto.
4. Elija las lámparas y haga clic en [[Lancer]].
Con [[Accorder les effets entre eux]], un efecto elegido para el árbol lleva el mismo tema a la cortina y a la guirnalda. Desactívelo para elegir cada casilla.
> La hora y los contadores no pueden entrar en una lista, porque una guirnalda Twinkly la reproduce sola.

## creer | Crear un efecto | createur
!creer | La vista previa arriba y luego una tarjeta por capa.
Un efecto es una pila de capas, cinco como máximo. La primera es el fondo y las otras se ponen encima.
1. Elija el motivo de cada capa: degradado, cometas, llamas, texto, imagen, hora…
2. Cambie los colores, [[Vitesse]], [[Taille]], [[Force]] y [[Sens]].
3. Vea el resultado en un árbol, una cortina o una guirnalda, con los botones bajo la vista previa.
4. Haga clic en [[Enregistrer]] o en [[Enregistrer et lancer]].
¿Sin ideas? [[Surprise]] compone un efecto al azar, que luego puede modificar.
### Una foto o un GIF
Elija el motivo [[Image ou GIF]]. La imagen se reduce al tamaño de las lámparas: los dibujos sencillos y con contraste quedan mejor.
### Compartir un efecto
[[Partager]] guarda un pequeño archivo `.lumignon`. Su amigo lo abre con la carpeta de arriba en [[Mes effets]].
> Si un efecto parpadea demasiado rápido, un mensaje lo avisa. [[Le calmer]] lo ralentiza por usted.

## dessiner | Dibujar punto por punto | createur
!dessiner | El taller: un cuadrado por LED.
El taller crea una imagen del tamaño exacto de su cortina o de su guirnalda.
1. En [[Créer]], elija el motivo [[Image ou GIF]] y haga clic en [[Dessiner]].
2. Elija su guirnalda, un número de LED, o una anchura y una altura.
3. Dibuje con el lápiz, la goma, el bote de pintura, la línea y los rectángulos. Ctrl + Z deshace.
4. Haga clic en [[Utiliser ce dessin]].
### Animar el dibujo
En [[Animation]], el botón + añade una copia de la imagen. Cámbiela un poco, repita y haga clic en [[Voir l’animation]].
### Guardar o enviar el dibujo
[[Exporter en PNG]] y [[Exporter en GIF]] dan un archivo que se abre en cualquier parte. Abierto de nuevo en el taller, vuelve punto por punto.

## musique | Seguir la música | guirlandes
!musique | La elección de la fuente, bajo los efectos de una lámpara.
Bajo los efectos de una lámpara, [[Musique]] ofrece tres fuentes.
- [[Son du PC]]: todo lo que suena en Windows, como Spotify, Deezer, YouTube o una película.
- [[Un dossier de musique]]: Lumignon reproduce sus archivos, con un reproductor en la parte inferior de la ventana.
- [[Micro]]: para un equipo o un altavoz que no pasa por el PC.
Elija la fuente y haga clic en [[Suivre la musique]]. [[Ne plus suivre la musique]], arriba, devuelve el efecto anterior.
Con un altavoz Bluetooth, el sonido llega tarde: suba [[Retarder les lumières]] hasta que todo coincida.
> Para una carpeta o el micrófono, deje la ventana abierta, aunque esté minimizada. Las lámparas IKEA son demasiado lentas para seguir la música.

## horaires | Horarios y fechas | programme
!horaires | El día arriba y luego los ajustes del horario.
Sus lámparas se encienden y se apagan solas.
1. En [[Horaires]], haga clic en +.
2. Elija los días y luego una hora fija, la salida o la puesta del sol.
3. Elija el efecto de cada lámpara.
4. Haga clic en [[Essayer]] para ver el resultado durante un minuto y luego en [[Enregistrer]].
[[Allumage progressif]] y [[Extinction progressive]] suben y bajan la luz en 5 a 60 minutos.
### Una fecha exacta
Con [[Date]], el efecto empieza un día concreto, una vez o [[Chaque année]]: Navidad, un cumpleaños, Año Nuevo. Puede añadir un texto y una [[Compte à rebours]] de diez segundos. Cree la fecha al menos diez minutos antes.
### ¿Qué va primero?
Una fecha pasa antes que un horario semanal. [[Tout mettre en pause]] lo suspende todo.
> El PC debe estar encendido, sin suspender, y Lumignon abierto, aunque esté minimizado junto al reloj.

## boutons | Botones y sensores IKEA | boutons
!boutons | Un botón de la entrada inicia un efecto en las lámparas elegidas.
Un botón IKEA puede controlar todas sus lámparas, sea cual sea su marca. Hace falta un concentrador Dirigera vinculado a Lumignon.
1. En [[Horaires]], abra [[Boutons]] y haga clic en +.
2. Haga clic en [[Le trouver]] y haga el gesto deseado: pulsación corta, doble o larga.
3. Elija las lámparas y su efecto.
4. Haga clic en [[Enregistrer]].
Un detector de movimiento, de apertura o de fugas funciona igual. [[Remettre comme avant]] devuelve el estado anterior tras el tiempo elegido, y [[Seulement la nuit]] evita encender a plena luz del día.
> La aplicación IKEA conserva sus propios ajustes: si el botón ya controla allí una lámpara, se harán las dos cosas. No confíe solo en Lumignon para avisarle de una fuga.

## telephone | Controlar desde un teléfono | reglages:telephone
!telephone | La dirección que hay que abrir y el código que hay que escribir.
Desde el wifi de casa, un teléfono puede iniciar un efecto o una lista, apagar y ajustar el brillo.
1. En [[Réglages]], abra [[Téléphone]] y active el acceso. Si Windows pide permiso, acepte para las redes privadas.
2. En el teléfono, abra en el navegador la dirección indicada.
3. Haga clic en [[Associer un téléphone]] y escriba el código en el teléfono. Sirve una vez y dura cinco minutos.
Un teléfono no puede cambiar los ajustes ni borrar un efecto. Puede retirarlo en cualquier momento.
> La conexión no está cifrada. No la active en un wifi compartido con desconocidos y no abra nunca este acceso a Internet.

## produits | Productos compatibles | produits
!produits | La lista de modelos y lo que se sabe de cada uno.
[[Produits]] muestra los modelos conocidos, marca por marca, con sus características y los efectos que les van bien.
El punto indica hasta qué punto estamos seguros.
- [[Essayé]]: se ha usado una guirnalda real de este modelo.
- [[Documenté, pas essayé]]: el modelo se cita en una documentación.
- [[Selon la communauté]]: un proyecto libre lo controla.
- [[Non pilotable]]: este modelo no se puede controlar por la red local.
Un modelo que no está en la lista puede funcionar igualmente: inicie una búsqueda.

## reglages | Idioma, temas y confort | reglages:apparence
!reglages | Los temas, claros u oscuros.
- [[Apparence]]: modo claro u oscuro, temas y sus propios colores.
- [[Langue]]: francés, inglés, alemán o español.
- [[Lieu et soleil]]: su ciudad, para seguir la salida y la puesta del sol.
- [[Réseau]]: para buscar también en otra red de la casa.
- [[Application]]: iniciar Lumignon con Windows y seguir con la ventana cerrada.
### El modo suave
En [[Confort et dépannage]], [[Réduire les éclats]] ralentiza o suaviza los efectos que superan tres destellos por segundo, incluida la música.
> Este ajuste hace las luces más tranquilas. No es una protección médica: una persona fotosensible debe seguir el consejo de su médico.

## depannage | Una lámpara no responde | reglages:confort
!depannage | El doctor da la causa probable y lo que hay que probar.
Haga clic en [[Trouver la cause]], en la página de la lámpara o en [[Confort et dépannage]]. Lumignon comprueba la red, la lámpara y su marca, sin cambiar nada. Da la causa probable y lo primero que hay que probar.
### Las causas más frecuentes
- La lámpara está apagada en la pared, o en otro wifi que el PC.
- «Control LAN» no está activado en la aplicación Govee o Yeelight.
- La aplicación Twinkly está abierta: ciérrela, la guirnalda solo acepta una conexión a la vez.
- El cortafuegos de Windows bloquea Lumignon: permítalo en las redes privadas.
### «Memoria llena»
Una guirnalda Twinkly guarda 16 efectos como máximo. Lumignon pregunta antes de borrar los que no ha creado.
### Una tira Govee cambia de color entera
Indique su número de segmentos en los ajustes de la lámpara. En caso de duda, use el número más pequeño.
### Pedir ayuda
[[Copier le rapport]] prepara un texto sin dirección, nombre de lámpara ni clave. Péguelo en su mensaje.

## donnees | Sus datos | reglages:apropos
Todo se queda en este PC. Lumignon no tiene cuenta ni envía estadísticas.
- Sus ajustes están en `%APPDATA%\Lumignon\config.json`. Copie este archivo para conservarlos.
- El sonido se analiza en este PC. No se graba ni se envía nada.
- Internet solo sirve para dos cosas: las horas del sol y la búsqueda de una ciudad. Con [[Calcul sur ce PC]], las horas del sol ya no lo necesitan.
- Un efecto recibido de un amigo solo contiene ajustes y una pequeña imagen, nunca un programa.
