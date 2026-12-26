package main

// Produits des boutiques twinkly.com/fr-fr et eu.govee.com/fr-fr, relevés le 26 décembre 2026.
// Les accessoires, les lots et les appareils sans lumière n'y sont pas. Une fiche muette laisse le champ vide.

type produit struct {
	Marque    string   `json:"marque"`
	Famille   string   `json:"famille"`
	Genre     string   `json:"genre"` // type d'effets conseillé
	Nom       string   `json:"nom"`
	Modeles   []string `json:"modeles"` // débuts de référence, sans la couleur ni la prise
	Leds      string   `json:"leds"`
	Taille    string   `json:"taille"`
	Pose      string   `json:"pose"` // indice de protection
	Puissance string   `json:"puissance"`
	Couleur   string   `json:"couleur"` // rgb, rgbw, blancs ou vide
	Etat      string   `json:"etat"`
	Page      string   `json:"page"`     // de la boutique
	Segments  int      `json:"segments"` // rubans et lampes Govee : nombre connu, 0 sinon
}

// États, du plus sûr au moins sûr.
const (
	essaye       = "essaye"     // une vraie guirlande de ce modèle a servi à la mise au point
	documente    = "documente"  // le modèle figure dans la documentation de l'API locale, officielle ou libre
	communaute   = "communaute" // absent de la liste officielle, mais piloté par un projet libre
	probable     = "probable"   // même API que les autres produits de la marque, modèle non cité
	limite       = "limite"     // se pilote, mais Lumignon ne sait pas régler ses blancs
	nonPilote    = "non"        // aucune commande locale connue
	fRideaux     = "Rideaux, filets et matrices"
	fSapins      = "Sapins et décors"
	fCordons     = "Guirlandes"
	fGuinguette  = "Ampoules et guinguettes"
	fRubans      = "Rubans et néons"
	fExterieur   = "Façade et jardin"
	fPanneaux    = "Panneaux muraux"
	fLampes      = "Lampes et barres"
	fPlafond     = "Plafonniers et projecteurs"
	fControleurs = "Contrôleurs"
)

func m(s ...string) []string { return s }

var produits = []produit{
	{"twinkly", fRideaux, "rideau", "Curtain 400", m("TWW400"), "400", "20 × 20", "IP44", "36 W", "rgbw", essaye, "curtain", 0},
	{"twinkly", fRideaux, "rideau", "Curtain 210", m("TWW210"), "210", "10 × 21", "IP44", "36 W", "rgbw", documente, "curtain", 0},
	{"twinkly", fRideaux, "rideau", "Matrix 480", m("TWW480"), "480", "24 × 20, 1 m", "IP20", "36 W", "rgb", probable, "matrix", 0},
	{"twinkly", fRideaux, "rideau", "Matrix 500", m("TWW500"), "500", "10 × 50, 2,4 m", "IP20", "36 W", "rgb", probable, "matrix", 0},
	{"twinkly", fRideaux, "rideau", "Net Lights", m("TWN240"), "260", "1,9 × 1,2 m", "IP44", "15 W", "rgb", probable, "net-lights", 0},
	{"twinkly", fRideaux, "guirlande", "Icicle", m("TWI190STP", "TWI190SPP"), "190", "0,5 m", "IP44", "24 W", "rgbw", documente, "icicle-multicolor", 0},
	{"twinkly", fRideaux, "guirlande", "Icicle Gold", m("TWI190GOP"), "190", "0,5 m", "IP44", "24 W", "blancs", limite, "icicle-gold-silver", 0},
	{"twinkly", fPanneaux, "rideau", "Lightwall", m("TWDJ1120"), "1120", "", "", "", "rgb", probable, "lightwall", 0},
	{"twinkly", fPanneaux, "rideau", "Squares", m("TWQ064"), "64", "16 × 16 cm", "IP20", "65 W", "rgb", probable, "squares", 0},

	{"twinkly", fSapins, "arbre", "Light Tree 3D", m("TWP300", "TWP500", "TWP750", "TWP01K"), "300 / 450 / 750 / 1000", "2 / 3 / 4 / 6 m", "IP44", "36 – 60 W", "rgbw", probable, "light-tree", 0},
	{"twinkly", fSapins, "arbre", "Light Tree 2D", m("TWWT050"), "70", "2 × 1 m", "IP44", "24 W", "rgbw", probable, "light-tree-2d", 0},
	{"twinkly", fSapins, "arbre", "Pre-lit Tree", m("TG50", "TG60", "TG70"), "270 / 435 / 540", "1,5 / 1,8 / 2,1 m", "IP20", "49 W", "rgbw", probable, "pre-lit-tree", 0},
	{"twinkly", fSapins, "arbre", "Spritzer", m("TWB200"), "200", "Ø 40 cm", "IP44", "24 W", "rgb", probable, "spritzer", 0},
	{"twinkly", fSapins, "guirlande", "Pre-lit Garland", m("GT90"), "50", "", "IP20", "24 W", "rgbw", probable, "pre-lit-garland", 0},
	{"twinkly", fSapins, "guirlande", "Pre-lit Wreath", m("GD20"), "50", "Ø 60 cm", "IP20", "24 W", "rgbw", probable, "pre-lit-wreath", 0},
	{"twinkly", fSapins, "guirlande", "Reindeers", m("TW3R"), "160 – 250", "70 – 140 cm", "IP44", "24 – 36 W", "rgbw", probable, "reindeers", 0},
	{"twinkly", fSapins, "guirlande", "Tree Topper", m("TWTT030"), "", "", "", "15 W", "rgbw", probable, "tree-topper-new", 0},

	{"twinkly", fCordons, "arbre", "Strings RGB", m("TWS100STP", "TWS250STP", "TWS400STP", "TWS600STP", "TWS750STP"), "100 – 750", "8 – 60 m", "IP44", "24 – 36 W", "rgb", documente, "strings-multicolor", 0},
	{"twinkly", fCordons, "arbre", "Strings RGB+W", m("TWS250SPP", "TWS400SPP", "TWS600SPP"), "250 / 400 / 600", "20 / 32 / 48 m", "IP44", "24 – 36 W", "rgbw", probable, "strings-multicolor-white", 0},
	{"twinkly", fCordons, "arbre", "Strings Gold & Silver", m("TWS250GOP", "TWS400GOP"), "250 / 400", "20 / 32 m", "IP44", "24 – 36 W", "blancs", limite, "strings-gold-silver", 0},
	{"twinkly", fCordons, "arbre", "Strings HD", m("TWS500SPP", "TWS700SPP"), "500 / 700", "27,5 / 38,5 m", "IP44", "36 W", "rgbw", probable, "strings-hd", 0},
	{"twinkly", fCordons, "arbre", "Strings & Controller PLUS", m("TWPLUS"), "1000", "", "IP65", "", "rgbw", probable, "", 0},
	{"twinkly", fCordons, "arbre", "Cluster", m("TWC400STP", "TWC400SPP"), "400", "6 m", "IP44", "36 W", "rgbw", probable, "cluster-multicolor", 0},
	{"twinkly", fCordons, "arbre", "Cluster Gold", m("TWC400GOP"), "400", "6 m", "IP44", "36 W", "blancs", limite, "cluster-gold-silver", 0},
	{"twinkly", fCordons, "guirlande", "Strings USB-C: Candles, Hearts, Pearls, Stars", m("TWKC", "TWKH", "TWKP", "TWKS"), "100 / 200", "6 / 12 m", "IP20", "15 W", "rgb", probable, "strings-usb-c-candles", 0},
	{"twinkly", fCordons, "guirlande", "Dots", m("TWD060", "TWD200", "TWD400"), "60 / 200 / 400", "3 / 10 / 20 m", "IP20 / IP44", "4,5 / 24 W", "rgb", probable, "dots", 0},
	{"twinkly", fGuinguette, "guirlande", "Festoon", m("TWF020STP", "TWF040STP"), "20 / 40", "10 / 20 m", "IP44", "36 W", "rgb", documente, "festoon-multicolor", 0},
	{"twinkly", fGuinguette, "guirlande", "Festoon Gold", m("TWF020GOP", "TWF040GOP"), "20 / 40", "10 / 20 m", "IP44", "36 W", "blancs", limite, "festoon-gold-silver", 0},
	{"twinkly", fGuinguette, "guirlande", "C9 Bulbs", m("TWC9040", "TWC9080"), "40 / 80", "12 / 24 m", "IP44", "36 W", "rgb", probable, "c9-bulbs", 0},
	{"twinkly", fRubans, "guirlande", "Line", m("TWL100"), "90", "1,5 m", "IP20", "15 W", "rgb", probable, "line", 0},
	{"twinkly", fRubans, "guirlande", "Flex", m("TWFL200", "TWFL300"), "200 / 300", "2 / 3 m", "IP20", "15 W", "rgb", probable, "flex", 0},
	{"twinkly", fExterieur, "guirlande", "Permanent Lights", m("TWPL072"), "72", "30 m", "IP65", "72 W", "rgbw", probable, "permanent-lights", 0},

	{"govee", fRideaux, "guirlande", "Curtain Lights Pro", m("H70B6"), "", "1,58 × 1,76 m", "", "", "rgb", documente, "govee-curtain-lights-pro", 0},
	{"govee", fRideaux, "guirlande", "Curtain Lights 2", m("H70B3"), "", "", "IP65", "36 W", "rgb", communaute, "govee-curtain-lights-2", 0},
	{"govee", fRideaux, "guirlande", "Net Lights", m("H6810", "H6811"), "", "", "", "", "rgb", documente, "led-net-lights", 0},
	{"govee", fRideaux, "guirlande", "Icicle Lights", m("H70D1", "H70D2"), "", "10 / 20 m", "IP67", "48 W", "rgb", documente, "govee-icicle-lights", 0},
	{"govee", fSapins, "guirlande", "Christmas Tree Lights", m("H6800"), "", "", "", "25 W", "rgb", documente, "govee-christmas-tree-lights", 0},
	{"govee", fSapins, "guirlande", "Cone Tree Lights", m("H6840", "H6841", "H6842"), "", "", "IP67", "15 W", "rgb", documente, "govee-cone-tree-lights", 0},
	{"govee", fSapins, "guirlande", "Ball Lights", m("H6850"), "", "", "", "", "rgb", documente, "govee-ball-lights", 0},
	{"govee", fCordons, "guirlande", "Christmas String Lights 2", m("H70C4", "H70C5", "H70C7"), "", "20 / 30 / 50 m", "IP65", "36 W", "rgbw", documente, "christmas-string-lights-2", 0},
	{"govee", fCordons, "guirlande", "Christmas Sparkle String Lights", m("H6870", "H6871"), "", "20 / 30 m", "", "", "rgb", documente, "govee-christmas-sparkle-string-lights", 0},
	{"govee", fCordons, "guirlande", "Outdoor Chromatic String Lights", m("H7045"), "10", "", "IP67", "26 W", "rgb", documente, "govee-outdoor-chromatic-string-lights", 0},
	{"govee", fCordons, "guirlande", "Outdoor Solar String Lights", m("H3001"), "8", "10 m", "IP67", "6 W", "rgbw", nonPilote, "outdoor-solar-string-lights", 0},
	{"govee", fGuinguette, "guirlande", "Outdoor String Lights 2", m("H7037", "H7038", "H7039"), "", "15 / 30 / 45 m", "IP65", "54 W", "rgbw", documente, "govee-rgbicw-outdoor-string-lights", 0},
	{"govee", fGuinguette, "guirlande", "Outdoor Clear Bulb String Lights", m("H7025", "H7026"), "15 / 30", "15 / 30 m", "IP67", "24 W", "rgbw", documente, "govee-outdoor-clear-bulb-string-lights", 0},
	{"govee", fGuinguette, "guirlande", "Outdoor S14 Bulb String Lights 2", m("H702A", "H702B"), "", "", "IP66", "36 W", "rgbw", documente, "govee-outdoor-s14-bulb-string-lights-2", 0},
	{"govee", fGuinguette, "guirlande", "Smart LED Bulb A19 E27, 800 lm", m("H6008"), "1", "", "", "9 W", "rgbw", documente, "govee-smart-led-bulb", 0},
	{"govee", fGuinguette, "guirlande", "Smart LED Bulb A21 E27, 1600 lm", m("H1401"), "1", "", "", "13 W", "rgbw", documente, "a21-e27-led-light-bulb", 0},
	{"govee", fGuinguette, "guirlande", "Smart Bulb G45 E14, 500 lm", m("H14B1"), "1", "", "", "", "rgbw", documente, "govee-g45-smart-rgbww-led-light-bulb-e14-500lm", 0},
	{"govee", fGuinguette, "guirlande", "Edison Candle Bulb E14, 300 lm", m("H14C2"), "1", "", "", "", "rgbw", documente, "govee-e14-smart-edison-candle-light-bulb-300lm", 0},
	{"govee", fGuinguette, "guirlande", "Edison Bulb ST19 E27, 500 lm", m("H14C0"), "1", "", "", "", "rgbw", communaute, "led-edison-bulb", 0},
	{"govee", fGuinguette, "guirlande", "Smart Bulb MR16", m("H600D"), "1", "", "", "4,8 W", "rgbw", communaute, "govee-rgbww-smart-light-bulbs", 0},
	{"govee", fGuinguette, "guirlande", "Smart Candle Bulb B11 E14, 450 lm", m("H600C"), "1", "", "", "5 W", "rgbw", nonPilote, "govee-smart-e14-dimmable-led-light-bulbs", 0},
	{"govee", fRubans, "guirlande", "RGBIC LED Strip Lights with Protective Coating", m("H619A"), "", "5 m", "", "24 W", "rgb", essaye, "govee-rgbic-wi-fi-bluetooth-led-strip-lights-with-protective-coating", 0},
	{"govee", fRubans, "guirlande", "RGBIC LED Strip Lights with Protective Coating (H619C, H619E)", m("H619C", "H619E"), "", "10 / 20 m", "", "", "rgb", documente, "govee-rgbic-wi-fi-bluetooth-led-strip-lights-with-protective-coating", 0},
	{"govee", fRubans, "guirlande", "RGBIC LED Strip Lights (H618A)", m("H618A"), "", "", "", "", "rgb", essaye, "", 0},
	{"govee", fRubans, "guirlande", "Strip Light 2 Pro", m("H61F5", "H61F6"), "", "5 / 10 m", "", "72 W", "rgbw", documente, "govee-led-strip-light-2-pro", 0},
	{"govee", fRubans, "guirlande", "Strip Light 2", m("H1A43", "H1A44"), "", "5 m", "", "48 W", "rgbw", documente, "govee-strip-light-2", 0},
	{"govee", fRubans, "guirlande", "COB Strip Light 2", m("H1AB1", "H1AB2"), "", "3 m", "", "36 W", "rgb", documente, "govee-cob-strip-light-2", 0},
	{"govee", fRubans, "guirlande", "COB Strip Light 2 Pro", m("H1AA2", "H1AA5"), "", "5 m", "", "48 W", "rgbw", documente, "govee-cob-strip-light-2-pro", 0},
	{"govee", fRubans, "guirlande", "Neon Rope Light 2", m("H61D3", "H61D5", "H61D6"), "", "3 / 5 / 10 m", "", "48 W", "rgb", documente, "govee-neon-rope-light-2", 0},
	{"govee", fRubans, "guirlande", "RGBIC LED Neon Rope Lights for Desks", m("H61C3", "H61C5"), "", "3 m", "", "36 W", "rgb", documente, "govee-rgbic-led-neon-rope-lights-for-desks", 0},
	{"govee", fRubans, "guirlande", "Neon Rope Lights for Wall Lining", m("H6640", "H6641"), "", "", "", "", "rgb", communaute, "govee-neon-rope-lights-for-wall-lining", 0},
	{"govee", fRubans, "guirlande", "RGBIC Outdoor Neon Rope Light", m("H61A8"), "", "10 m", "IP67", "72 W", "rgb", documente, "govee-rgbic-outdoor-neon-rope-light", 0},
	{"govee", fRubans, "guirlande", "RGBICWW Outdoor LED Strip Lights", m("H70A1"), "", "", "IP65", "36 W", "rgbw", communaute, "govee-rgbicww-outdoor-led-strip-lights", 0},
	{"govee", fRubans, "guirlande", "RGBIC LED Strip Lights with Covers", m("H61B3", "H61B6"), "", "", "", "48 W", "rgb", documente, "govee-rgbic-led-strip-lights-with-covers", 0},
	{"govee", fRubans, "guirlande", "RGBIC LED Strip Lights with Covers (H61B5)", m("H61B5"), "", "5 m", "", "48 W", "rgb", communaute, "govee-rgbic-led-strip-lights-with-covers", 0},
	{"govee", fRubans, "guirlande", "Strip Light with Skyline Kit", m("H61B8"), "240", "4 m", "", "36 W", "rgbw", documente, "govee-strip-light-with-skyline-kit", 0},
	{"govee", fRubans, "guirlande", "TV Backlight 3", m("H2A40", "H2A41"), "", "3,6 m", "", "36 W", "rgbw", communaute, "govee-tv-backlight-3", 0},
	{"govee", fRubans, "guirlande", "TV Backlight 3 Lite", m("H6099", "H6097"), "", "3,6 m", "", "24 W", "rgbw", nonPilote, "govee-tv-backlight-3-lite", 0},
	{"govee", fRubans, "guirlande", "TV Backlight 3 Lite Kit", m("H605A"), "", "", "", "", "rgbw", nonPilote, "govee-tv-backlight-3-lite-kit", 0},
	{"govee", fRubans, "guirlande", "TV Backlight 3 Pro", m("H66A0", "H66A1"), "", "3,6 m", "", "36 W", "rgbw", nonPilote, "govee-tv-backlight-3-pro", 0},
	{"govee", fRubans, "guirlande", "Envisual TV Backlight T2", m("H605C"), "", "5 m", "", "48 W", "rgb", nonPilote, "govee-envisual-tv-backlight-t2", 0},
	{"govee", fRubans, "guirlande", "AI Sync Box Kit 2", m("H6603", "H6604"), "", "", "", "60 W", "rgb", nonPilote, "govee-ai-sync-box-kit-2", 0},
	{"govee", fRubans, "guirlande", "RGBIC Interior Car Lights", m("H6119", "H7090"), "", "", "", "", "rgb", nonPilote, "govee-rgbic-interior-car-lights", 0},
	{"govee", fExterieur, "guirlande", "Permanent Outdoor Lights 2", m("H705D", "H705E"), "72 (30 m)", "15 / 30 m", "IP67", "72 W", "rgbw", documente, "govee-permanent-outdoor-lights-2", 0},
	{"govee", fExterieur, "guirlande", "Permanent Outdoor Lights Pro", m("H706A"), "", "30 m", "IP67", "108 W", "rgbw", documente, "govee-permanent-outdoor-lights-pro", 0},
	{"govee", fExterieur, "guirlande", "Outdoor Up & Down Wall Light", m("H7076"), "34", "", "IP66", "24 W", "rgbw", documente, "govee-outdoor-up-down-wall-lights", 0},
	{"govee", fExterieur, "guirlande", "Outdoor Wall Light", m("H7075"), "2", "", "", "24 W", "rgbw", communaute, "govee-outdoor-wall-light", 0},
	{"govee", fExterieur, "guirlande", "Outdoor Wall Floodlight", m("H3351"), "1", "", "", "36 W", "blancs", nonPilote, "outdoor-motion-sensor-floodlight", 0},
	{"govee", fExterieur, "guirlande", "Outdoor Spotlights 2", m("H7093", "H7094"), "2 / 4", "", "IP67", "24 W", "rgbw", documente, "govee-outdoor-spotlights-2", 0},
	{"govee", fExterieur, "guirlande", "Outdoor Spotlights Lite", m("H3200"), "4", "", "IP67", "", "rgbw", documente, "outdoor-spotlights-lite", 0},
	{"govee", fExterieur, "guirlande", "Outdoor Flood Lights 2", m("H7057"), "4", "", "", "85 W", "rgb", documente, "govee-outdoor-flood-lights-2", 0},
	{"govee", fExterieur, "guirlande", "Outdoor Projector Lights", m("H7073"), "2", "", "", "24 W", "rgbw", documente, "outdoor-laser-light-projector", 0},
	{"govee", fExterieur, "guirlande", "Outdoor Decoration Projector Light", m("H7071"), "2", "", "", "20 W", "rgbw", documente, "outdoor-snowflake-christmas-lights-projector", 0},
	{"govee", fExterieur, "guirlande", "Outdoor Pathway Lights 2 Lite", m("H3500"), "", "", "", "24 W", "rgbw", documente, "outdoor-led-pathway-lights", 0},
	{"govee", fExterieur, "guirlande", "Outdoor Garden Lights", m("H7086"), "4", "", "", "36 W", "rgbw", documente, "govee-outdoor-garden-lights", 0},
	{"govee", fExterieur, "guirlande", "Outdoor Deck Lights 2", m("H3401"), "", "", "", "", "rgbw", documente, "govee-outdoor-deck-lights-2s", 0},
	{"govee", fExterieur, "guirlande", "Outdoor Light Show Box", m("H1167"), "10", "", "", "5 W", "", nonPilote, "govee-outdoor-light-show-box", 0},
	{"govee", fPanneaux, "guirlande", "Glide Hexa Light Panels", m("H6061"), "10", "", "", "36 W", "rgb", documente, "govee-glide-hexa-light-panels", 0},
	{"govee", fPanneaux, "guirlande", "Glide RGBIC Y Lights", m("H6065"), "252", "", "", "72 W", "rgb", documente, "govee-glide-rgbic-y-lights", 0},
	{"govee", fPanneaux, "guirlande", "Mini Panel Lights", m("H6069"), "20", "", "", "", "rgb", documente, "govee-mini-panel-lights", 0},
	{"govee", fPanneaux, "guirlande", "Gaming Pixel Light", m("H6630", "H6631"), "1024 / 1664", "32 × 32 / 52 × 32", "", "", "rgb", documente, "govee-gaming-pixel-light", 0},
	{"govee", fLampes, "guirlande", "Floor Lamp 3", m("H16B0"), "288", "", "", "48 W", "rgbw", documente, "govee-floor-lamp-3", 0},
	{"govee", fLampes, "guirlande", "Floor Lamp 3 Lite", m("H16C0"), "", "", "", "24 W", "rgbw", documente, "govee-floor-lamp-3-lite", 0},
	{"govee", fLampes, "guirlande", "RGBICW Smart Corner Floor Lamp", m("H6076"), "", "", "", "24 W", "rgbw", documente, "govee-rgbicw-smart-corner-floor-lamp", 0},
	{"govee", fLampes, "guirlande", "Uplighter Floor Lamp", m("H60B0", "H60B3"), "3", "", "", "24 W", "rgbw", documente, "govee-uplighter-floor-lamp", 0},
	{"govee", fLampes, "guirlande", "Tree Floor Lamp", m("H60B2"), "3", "", "", "48 W", "rgbw", documente, "govee-tree-floor-lamp", 0},
	{"govee", fLampes, "guirlande", "Lantern Floor Lamp", m("H1630"), "", "", "", "", "rgbw", documente, "govee-lantern-floor-lamp", 0},
	{"govee", fLampes, "guirlande", "Table Lamp 2", m("H6022"), "", "", "", "", "rgbw", documente, "led-table-lamp-2", 0},
	{"govee", fLampes, "guirlande", "Table Lamp 2 Pro x Sound by JBL", m("H6020"), "210", "", "", "", "rgbw", documente, "govee-table-lamp-2-pro-x-sound-by-jbl", 0},
	{"govee", fLampes, "guirlande", "Table Lamp Classic", m("H1741"), "8", "", "", "12 W", "", nonPilote, "black-cordless-led-table-lamp", 0},
	{"govee", fLampes, "guirlande", "Wallwash Table Lamp", m("H1771"), "", "", "", "", "rgbw", documente, "govee-wallwash-table-lamp", 0},
	{"govee", fLampes, "guirlande", "Flow Plus Light Bars", m("H6056"), "", "27 cm", "", "18 W", "rgbw", documente, "govee-rgbicww-wifi-bluetooth-flow-plus-light-bars", 0},
	{"govee", fLampes, "guirlande", "RGBIC TV Light Bars", m("H6046"), "", "38 cm", "", "24 W", "rgb", documente, "govee-rgbic-tv-light-bars-for-45-70-inch-tvs", 0},
	{"govee", fLampes, "guirlande", "RGBIC Gaming Light Bars", m("H6047"), "2", "", "", "", "rgb", documente, "govee-rgbic-wi-fi-gaming-light-bars-with-smart-controller", 0},
	{"govee", fLampes, "guirlande", "Gaming Light Bars Pro", m("H6048"), "", "", "", "24 W", "rgb", documente, "govee-gaming-light-bars-pro", 0},
	{"govee", fLampes, "guirlande", "Monitor Light Bar", m("H2800"), "", "48 cm", "", "", "rgbw", documente, "govee-monitor-light-bar", 0},
	{"govee", fPlafond, "guirlande", "Ceiling Light 30 cm", m("H60A1"), "", "Ø 30 cm", "", "", "rgbw", documente, "govee-rgbww-rgbic-smart-ceiling-light", 0},
	{"govee", fPlafond, "guirlande", "Square Ceiling Light 30 cm", m("H60A4"), "", "30 × 30 cm", "", "24 W", "rgbw", documente, "square-led-ceiling-lights", 0},
	{"govee", fPlafond, "guirlande", "Ceiling Light Pro 38 cm", m("H60A6", "H1232"), "133", "Ø 38 cm", "", "48,5 W", "rgbw", documente, "govee-38cm-rgbicww-smart-ceiling-light-pro", 0},
	{"govee", fPlafond, "guirlande", "Ceiling Light Pro 46 cm", m("H1250"), "200", "Ø 46 cm", "", "55 W", "rgbw", communaute, "govee-46cm-ceiling-light-pro", 0},
	{"govee", fPlafond, "guirlande", "Ceiling Light Ultra 53 cm", m("H1270"), "616", "Ø 53 cm", "", "", "rgbw", documente, "govee-53cm-smart-ceiling-light-ultra", 0},
	{"govee", fPlafond, "guirlande", "Sky Ceiling Light 53 cm", m("H12D0"), "", "Ø 53 cm", "", "125 W", "rgbw", documente, "govee-sky-ceiling-light", 0},
	{"govee", fPlafond, "guirlande", "Ceiling Fan with Lights 132 cm", m("H1310"), "", "", "", "60 W", "rgbw", documente, "govee-132cm-ceiling-fan-with-lights", 0},
	{"govee", fPlafond, "guirlande", "Pendant Light", m("H60C1"), "3", "", "", "21 W", "rgbw", documente, "govee-pendant-light", 0},
	{"govee", fPlafond, "guirlande", "Recessed Lighting Pro with Night Light", m("H601E"), "4", "99 mm", "", "11,5 W", "rgbw", nonPilote, "recessed-lighting-with-night-light", 0},
	{"govee", fPlafond, "guirlande", "Galaxy Light Projector 2 Pro", m("H609D"), "", "", "", "15 W", "rgb", documente, "govee-galaxy-light-projector-2-pro", 0},
	{"govee", fPlafond, "guirlande", "Star Light Projector", m("H6093"), "", "", "", "12 W", "rgb", documente, "govee-star-light-projector", 0},
	{"govee", fPlafond, "guirlande", "Star Light Projector, Ocean Wave", m("H6094"), "", "", "", "", "rgb", documente, "govee-star-light-projector-ocean-wave", 0},
	{"govee", fPlafond, "guirlande", "Star Light Projector, Nebula", m("H6095"), "", "", "", "7 W", "rgb", documente, "govee-star-light-projector-nebula", 0},

	// WLED, LIFX, Nanoleaf, Yeelight et WiZ : relevés dans la documentation de leur API locale ou dans les projets libres
	// qui la décrivent, pas en boutique.
	{"wled", fControleurs, "guirlande", "Contrôleur WLED", m("FOSS", "DIY light"), "", "", "", "", "", documente, "", 0},
	{"lifx", fRubans, "guirlande", "Lightstrip (LIFX Z)", m("LIFX Z", "LIFX Everyday Lightstrip"), "", "", "", "", "rgbw", documente, "", 0},
	{"lifx", fRubans, "guirlande", "Neon", m("LIFX Neon"), "", "", "", "", "rgbw", documente, "", 0},
	{"lifx", fLampes, "guirlande", "Beam", m("LIFX Beam"), "", "", "", "", "rgbw", documente, "", 0},
	{"lifx", fGuinguette, "guirlande", "String Light", m("LIFX String"), "", "", "", "", "rgbw", documente, "", 0},
	{"lifx", fExterieur, "guirlande", "Permanent Outdoor", m("LIFX Permanent Outdoor", "LIFX Everyday Permanent Outdoor"), "", "", "", "", "rgbw", documente, "", 0},
	{"lifx", fExterieur, "guirlande", "Path et Spot", m("LIFX Path", "LIFX Spot"), "", "", "", "", "rgbw", documente, "", 0},
	{"lifx", fPanneaux, "rideau", "Tile", m("LIFX Tile"), "", "", "", "", "rgbw", documente, "", 0},
	{"lifx", fPlafond, "rideau", "Ceiling", m("LIFX Ceiling"), "", "", "", "", "rgbw", documente, "", 0},
	{"lifx", fLampes, "guirlande", "Luna", m("LIFX Luna"), "", "", "", "", "rgbw", documente, "", 0},
	{"lifx", fLampes, "guirlande", "Tube", m("LIFX Tube"), "", "", "", "", "rgbw", documente, "", 0},
	{"lifx", fLampes, "guirlande", "Mirror", m("LIFX Mirror"), "", "", "", "", "rgbw", documente, "", 0},
	{"lifx", fLampes, "guirlande", "Ultra Trio Floor Lamp", m("LIFX Ultra Trio"), "", "", "", "", "rgbw", documente, "", 0},
	{"lifx", fGuinguette, "guirlande", "Candle Color", m("LIFX Candle"), "", "", "", "", "rgbw", documente, "", 0},
	{"lifx", fGuinguette, "guirlande", "Ampoules Color", m("LIFX Color", "LIFX Colour", "LIFX A19", "LIFX A21", "LIFX BR30", "LIFX GU10", "LIFX PAR38", "LIFX Mini Colo", "LIFX Everyday A19", "LIFX SuperColor", "LIFX Ultra Colo", "LIFX+", "LIFX (", "LIFX Nightvision", "LIFX Clean", "Original"), "", "", "", "", "rgbw", documente, "", 0},
	{"lifx", fPlafond, "guirlande", "Downlight", m("LIFX Downlight", "LIFX DL"), "", "", "", "", "rgbw", documente, "", 0},
	{"nanoleaf", fPanneaux, "guirlande", "Light Panels", m("NL22"), "", "", "", "", "rgbw", documente, "", 0},
	{"nanoleaf", fPanneaux, "guirlande", "Canvas", m("NL29"), "", "", "", "", "rgbw", documente, "", 0},
	{"nanoleaf", fPanneaux, "guirlande", "Shapes Hexagons", m("NL42"), "", "", "", "", "rgbw", documente, "", 0},
	{"nanoleaf", fPanneaux, "guirlande", "Shapes Triangles", m("NL47"), "", "", "", "", "rgbw", documente, "", 0},
	{"nanoleaf", fPanneaux, "guirlande", "Shapes Mini Triangles", m("NL48"), "", "", "", "", "rgbw", documente, "", 0},
	{"nanoleaf", fPanneaux, "guirlande", "Elements Hexagons", m("NL52"), "", "", "", "", "rgbw", documente, "", 0},
	{"nanoleaf", fPanneaux, "guirlande", "Lines", m("NL59"), "", "", "", "", "rgbw", documente, "", 0},
	{"nanoleaf", fGuinguette, "guirlande", "Essentials Smart Bulb", m("NL45"), "", "", "", "", "rgbw", nonPilote, "", 0},
	{"nanoleaf", fRubans, "guirlande", "Essentials Lightstrip", m("NL55"), "", "", "", "", "rgbw", nonPilote, "", 0},
	{"yeelight", fGuinguette, "guirlande", "Ampoules couleur", m("color"), "", "", "", "", "rgbw", documente, "", 0},
	{"yeelight", fRubans, "guirlande", "Rubans couleur", m("strip"), "", "", "", "", "rgbw", documente, "", 0},
	{"wiz", fGuinguette, "guirlande", "Ampoules et rubans couleur", m("ESP01_SHRGB", "ESP03_SHRGB", "ESP25_MHORGB"), "", "", "", "", "rgbw", communaute, "", 0},
	// IKEA : par la Dirigera. Références relevées dans zigbee-herdsman-converters, sans le culot ni la puissance.
	{"ikea", fGuinguette, "guirlande", "Ampoules couleur", m("TRADFRI bulb CWS", "KAJPLATS CWS"), "", "", "", "", "rgbw", communaute, "", 0},
	{"ikea", fGuinguette, "guirlande", "Ampoules blanches", m("TRADFRI bulb WS", "TRADFRI bulb WW", "TRADFRI bulb W", "KAJPLATS WS"), "", "", "", "", "blanc", communaute, "", 0},
	{"ikea", fRubans, "guirlande", "Ruban ORMANÄS", m("ORMANAS"), "", "", "", "", "rgbw", communaute, "", 0},
	{"ikea", fPlafond, "guirlande", "Panneau JETSTRÖM 30 × 30", m("JETSTROM 3030"), "", "", "", "", "rgbw", communaute, "", 0},
	{"ikea", fPlafond, "guirlande", "Panneaux blancs", m("JETSTROM 40100", "JETSTROM 6060", "FLOALT", "GUNNARP", "SURTE", "JORMLIEN"), "", "", "", "", "blanc", communaute, "", 0},
	{"ikea", fPlafond, "guirlande", "Plafonniers blancs", m("STOFTMOLN", "NYMANE", "LEPTITER", "Pendant lamp WW"), "", "", "", "", "blanc", communaute, "", 0},
	{"ikea", fLampes, "guirlande", "VARMBLIXT", m("VARMBLIXT"), "", "", "", "", "rgbw", communaute, "", 0},
	{"ikea", fLampes, "guirlande", "Transformateurs LED", m("TRADFRI Driver", "TRADFRI transformer", "SILVERGLANS"), "", "", "", "", "blanc", communaute, "", 0},
}

func init() {
	for i := range produits {
		for _, r := range produits[i].Modeles {
			if n := segmentsConnus()[r]; n > 0 && produits[i].Marque == "govee" {
				produits[i].Segments = n
				break
			}
		}
	}
}
