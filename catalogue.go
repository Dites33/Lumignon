package main

import "strings"

// effet est propre à un genre de guirlande : son identifiant s'écrit « genre/nom ».
type effet struct {
	Genre       string  `json:"genre"`
	ID          string  `json:"id"`
	Nom         string  `json:"nom"`
	Description string  `json:"description"`
	Categorie   string  `json:"categorie"`
	Duree       float64 `json:"duree"`
	FPS         int     `json:"-"`
	prechauffe  bool
	recette     string // empreinte d'un effet créé par l'utilisateur
	fn          fxFunc
}

func (e *effet) cle() string { return e.ID[strings.IndexByte(e.ID, '/')+1:] }

// film est le nom enregistré dans la guirlande.
func (e *effet) film() string {
	c := e.cle()
	return strings.ToUpper(c[:1]) + c[1:]
}

// duree de la boucle ; un texte long défile à vitesse de lecture constante.
func (e *effet) duree(texte string, f forme) float64 {
	if e.ID == "rideau/texte" {
		s := tailleTexte(f.C, f.R)
		if d := float64(largeurTexte(texteNormalise(texte))*s+f.C) / (vitesseTexte * float64(s)); d > e.Duree {
			return d
		}
	}
	return e.Duree
}

type genre struct {
	ID  string `json:"id"`
	Nom string `json:"nom"`
}

var genres = []genre{{"arbre", "Sapin"}, {"rideau", "Rideau"}, {"guirlande", "Guirlande ou ruban"}}

const (
	voyage = "Voyage dans le temps"
	noel   = "Magie de Noël"
	calme  = "Doux"
	waouh  = "Waouh multicolore"
)

var categories = []string{noel, calme, waouh, voyage}

// Les effets « decompte » ne servent qu'aux dates : l'interface ne les propose pas ailleurs.
var effets = []effet{
	{"arbre", "arbre/scanner", "Scanner doré", "Un anneau d'or monte, l'étoile éclate en paillettes", noel, 10, 20, false, "", fxScanner},
	{"arbre", "arbre/neige", "Neige", "Les flocons tiennent au pied, puis fondent", noel, 32, 15, false, "", fxNeige},
	{"arbre", "arbre/or", "Or liquide", "Le sapin se remplit d'or, puis se vide", noel, 12, 20, false, "", fxOr},
	{"arbre", "arbre/ruban", "Sucre d'orge", "Une spirale rouge et blanche tourne", noel, 8, 20, false, "", fxRuban},
	{"arbre", "arbre/feu", "Feu d'artifice", "Fusées, gerbes et bouquet final", noel, 16, 20, false, "", fxFeu},
	{"arbre", "arbre/comete", "Comète", "Elle s'enroule et allume l'étoile", noel, 10, 20, false, "", fxComete},
	{"arbre", "arbre/americain", "Sapin américain", "Blanc chaud qui respire et scintille", calme, 20, 15, false, "", fxAmericain},
	{"arbre", "arbre/bougie", "Bougies", "Chaque ampoule vacille comme une flamme", calme, 12, 15, false, "", fxBougie},
	{"arbre", "arbre/aurore", "Aurore boréale", "Voiles lents sous un ciel étoilé", calme, 30, 12, false, "", fxAurore},
	{"arbre", "arbre/arcenciel", "Arc-en-ciel", "Un vortex qui tourne et se tord", waouh, 10, 20, false, "", fxArcenciel},
	{"arbre", "arbre/prisme", "Prisme", "Un faisceau blanc se décompose", waouh, 12, 20, false, "", fxPrisme},
	{"arbre", "arbre/confettis", "Confettis", "Des canons multicolores", waouh, 12, 20, false, "", fxConfettis},
	{"arbre", "arbre/plasma", "Plasma", "Couleurs liquides façon années 90", waouh, 20, 12, false, "", fxPlasma},
	{"arbre", "arbre/disco", "Disco", "Spots de boule à facettes", waouh, 8, 20, false, "", fxDisco},
	{"arbre", "arbre/annees70", "Années 70", "Grosses ampoules en verre coloré", voyage, 20, 15, false, "", fxAnnees70},
	{"arbre", "arbre/annees80", "Années 80", "Le boîtier 8 fonctions", voyage, 49.2, 12, true, "", fxRetro},
	{"arbre", "arbre/annees90", "Années 90", "Fibre optique et roue de couleurs", voyage, 12, 20, false, "", fxAnnees90},
	{"arbre", "arbre/annees2000", "Années 2000", "Premières LED bleues, éclats", voyage, 16, 20, false, "", fxAnnees2000},

	{"rideau", "rideau/texte", "Texte", "Votre message défile sous la neige", noel, 30, 15, false, "", fxTexte},
	{"rideau", "rideau/flocon", "Flocon géant", "Il naît, tourne et scintille", noel, 16, 20, false, "", fxFlocon},
	{"rideau", "rideau/traineau", "Traîneau", "Le Père Noël traverse le ciel", noel, 20, 20, false, "", fxTraineau},
	{"rideau", "rideau/dessin", "Sapin dessiné", "Il pousse, s'allume et se décore", noel, 24, 15, false, "", fxDessin},
	{"rideau", "rideau/etoiles", "Étoiles filantes", "Une nuit étoilée traversée d'éclats", noel, 16, 20, false, "", fxEtoiles},
	{"rideau", "rideau/cascade", "Cascade d'or", "Des gouttes ruissellent le long des fils", noel, 12, 20, false, "", fxCascade},
	{"rideau", "rideau/sucre", "Sucre d'orge", "Rayures en diagonale", noel, 8, 20, false, "", fxSucre},
	{"rideau", "rideau/neige", "Neige", "Les flocons tiennent en bas, puis fondent", noel, 32, 15, false, "", fxNeige},
	{"rideau", "rideau/feu", "Feu d'artifice", "Fusées, gerbes et bouquet final", noel, 16, 20, false, "", fxFeu},
	{"rideau", "rideau/americain", "Blanc chaud", "Respire doucement et scintille", calme, 20, 15, false, "", fxAmericain},
	{"rideau", "rideau/cheminee", "Cheminée", "Un feu qui crépite", calme, 12, 15, false, "", fxCheminee},
	{"rideau", "rideau/aurore", "Aurore boréale", "Voiles lents sous un ciel étoilé", calme, 30, 12, false, "", fxAurore},
	{"rideau", "rideau/bougie", "Bougies", "Chaque ampoule vacille comme une flamme", calme, 12, 15, false, "", fxBougie},
	{"rideau", "rideau/spirale", "Spirale", "Arc-en-ciel hypnotique", waouh, 10, 20, false, "", fxSpirale},
	{"rideau", "rideau/ondes", "Ronds dans l'eau", "Des gouttes de couleur", waouh, 12, 20, false, "", fxOndes},
	{"rideau", "rideau/plasma", "Plasma", "Couleurs liquides façon années 90", waouh, 20, 12, false, "", fxPlasma},
	{"rideau", "rideau/disco", "Disco", "Spots de boule à facettes", waouh, 8, 20, false, "", fxDisco},
	{"rideau", "rideau/confettis", "Confettis", "Des canons multicolores", waouh, 12, 20, false, "", fxConfettis},
	{"rideau", "rideau/matrix", "Pluie de code", "Vert sapin et or", waouh, 12, 15, false, "", fxMatrix},
	{"rideau", "rideau/annees70", "Années 70", "Grosses ampoules en verre coloré", voyage, 20, 15, false, "", fxAnnees70},
	{"rideau", "rideau/annees80", "Années 80", "Le boîtier 8 fonctions", voyage, 49.2, 12, true, "", fxRetro},
	{"rideau", "rideau/annees90", "Années 90", "Fibre optique et roue de couleurs", voyage, 12, 20, false, "", fxAnnees90},
	{"rideau", "rideau/glacons", "Glaçons 2000", "Gouttes bleu glacier et éclats", voyage, 16, 20, false, "", fxGlacons},

	{"guirlande", "guirlande/vagueor", "Vague d'or", "Une houle dorée et des paillettes", noel, 12, 15, false, "", fxVagueOr},
	{"guirlande", "guirlande/sucreligne", "Sucre d'orge", "Segments rouges et blancs", noel, 10, 15, false, "", fxSucreLigne},
	{"guirlande", "guirlande/flocons", "Flocons", "Éclats blancs sur bleu nuit", noel, 20, 15, false, "", fxFloconsLigne},
	{"guirlande", "guirlande/meteores", "Météores", "Têtes blanches, traînées d'or", noel, 12, 20, false, "", fxMeteores},
	{"guirlande", "guirlande/rencontre", "Rencontre", "Deux comètes se percutent", noel, 12, 20, false, "", fxRencontre},
	{"guirlande", "guirlande/americain", "Blanc chaud", "Respire doucement et scintille", calme, 20, 15, false, "", fxAmericain},
	{"guirlande", "guirlande/bougie", "Bougies", "Chaque ampoule vacille comme une flamme", calme, 12, 15, false, "", fxBougie},
	{"guirlande", "guirlande/auroreligne", "Aurore boréale", "Voiles verts et violets", calme, 20, 15, false, "", fxAuroreLigne},
	{"guirlande", "guirlande/respiration", "Respiration", "Rouge, or et vert en douceur", calme, 18, 15, false, "", fxRespiration},
	{"guirlande", "guirlande/arcligne", "Arc-en-ciel", "Il défile d'un bout à l'autre", waouh, 10, 15, false, "", fxArcLigne},
	{"guirlande", "guirlande/scintille", "Lucioles", "Des points de toutes les couleurs", waouh, 16, 15, false, "", fxScintille},
	{"guirlande", "guirlande/chenillard", "Chenillard", "Groupes de couleurs qui avancent", waouh, 12, 20, false, "", fxChenillard},
	{"guirlande", "guirlande/confettisligne", "Confettis", "Bouffées de couleurs", waouh, 12, 20, false, "", fxConfettisLigne},
	{"arbre", "arbre/decompte", "Compte à rebours", "Dix secondes, puis le bouquet", noel, dureeDecompte, 12, false, "", fxDecompteArbre},
	{"rideau", "rideau/decompte", "Compte à rebours", "Dix secondes, puis le bouquet", noel, dureeDecompte, 12, false, "", fxDecompteRideau},
	{"guirlande", "guirlande/decompte", "Compte à rebours", "Dix secondes, puis le bouquet", noel, dureeDecompte, 12, false, "", fxDecompteLigne},
	{"guirlande", "guirlande/annees70", "Années 70", "Grosses ampoules en verre coloré", voyage, 20, 15, false, "", fxAnnees70},
	{"guirlande", "guirlande/annees80", "Années 80", "Le boîtier 8 fonctions", voyage, 49.2, 12, true, "", fxRetro},
	{"guirlande", "guirlande/glace", "Années 2000", "Bleu et blanc froid, éclats", voyage, 12, 15, false, "", fxGlace},
}

func effetParID(id string) *effet {
	for i := range effets {
		if effets[i].ID == id {
			return &effets[i]
		}
	}
	l := effetsPerso()
	for i := range l {
		if l[i].ID == id {
			return &l[i]
		}
	}
	return nil
}

// accords : chaque ligne réunit des effets du même thème (arbre, rideau, guirlande).
// La première ligne qui contient l'effet demandé donne ses partenaires.
var accords = [][3]string{
	{"annees70", "annees70", "annees70"},
	{"annees80", "annees80", "annees80"},
	{"annees90", "annees90", "arcligne"},
	{"annees2000", "glacons", "glace"},
	{"scanner", "dessin", "vagueor"},
	{"neige", "neige", "flocons"},
	{"or", "cascade", "vagueor"},
	{"ruban", "sucre", "sucreligne"},
	{"feu", "feu", "rencontre"},
	{"comete", "etoiles", "meteores"},
	{"americain", "texte", "americain"},
	{"bougie", "cheminee", "bougie"},
	{"aurore", "aurore", "auroreligne"},
	{"arcenciel", "spirale", "arcligne"},
	{"prisme", "ondes", "arcligne"},
	{"confettis", "confettis", "confettisligne"},
	{"plasma", "ondes", "scintille"},
	{"disco", "disco", "chenillard"},
	{"neige", "flocon", "flocons"},
	{"comete", "traineau", "meteores"},
	{"annees2000", "matrix", "chenillard"},
	{"americain", "americain", "respiration"},
	{"bougie", "bougie", "bougie"},
	{"arcenciel", "plasma", "arcligne"},
	{"decompte", "decompte", "decompte"},
}

func rangGenre(g string) int {
	for i, x := range genres {
		if x.ID == g {
			return i
		}
	}
	return -1
}

// accorde renvoie l'effet du genre voulu qui va avec id.
func accorde(id, versGenre string) string {
	e := effetParID(id)
	if e == nil || e.Genre == versGenre {
		return id
	}
	de, vers := rangGenre(e.Genre), rangGenre(versGenre)
	if vers < 0 {
		return ""
	}
	if e.recette != "" { // une création existe pour tous les genres
		return versGenre + "/" + e.cle()
	}
	for _, l := range accords {
		if l[de] == e.cle() {
			return versGenre + "/" + l[vers]
		}
	}
	return ""
}

func ligne(ids ...string) map[string]string {
	m := map[string]string{}
	for _, id := range ids {
		m[effetParID(id).Genre] = id
	}
	return m
}

func ligneAccordee(id string) map[string]string {
	m := map[string]string{}
	for _, g := range genres {
		if x := accorde(id, g.ID); x != "" {
			m[g.ID] = x
		}
	}
	return m
}
