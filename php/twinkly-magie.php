<?php
declare(strict_types=1);

/**
 * twinkly-magie.php — Effets de Noël pour le sapin ET le rideau Twinkly.
 *
 * Le plus simple : lancer sans rien et suivre le menu.
 *   php twinkly-magie.php
 *
 * Menu : 1. sapin seul  2. rideau seul  3. les deux accordés (le rideau suit le thème du sapin)
 *        4. les deux, chacun son effet
 *
 * Commandes directes :
 *   php twinkly-magie.php sapin    <effet|playlist|tous> [--remplacer]
 *   php twinkly-magie.php rideau   <effet|playlist|tous> [--remplacer]
 *   php twinkly-magie.php accordes <effet|playlist du sapin> [--remplacer]
 *   php twinkly-magie.php sapin layout       (ou rideau layout) -> vérifie le mapping
 *   php twinkly-magie.php rideau texte --texte="BONNE ANNEE 2027"
 *   ... --dry-run   -> calcule sans rien envoyer (sapin/rideau simulés)
 *
 * Options :
 *   --luminosite=0.9   0..1           --duree=45   secondes par effet dans une playlist
 *   --inverser         sapin : si les effets partent du haut
 *   --inverser-rideau  rideau : si l'image est la tête en bas
 *   --miroir-rideau    rideau : si le texte s'affiche à l'envers (en miroir)
 *   --remplacer        efface TOUS les films de l'appareil avant l'envoi
 *   --ip-sapin=…  --ip-rideau=…   si une adresse change
 *
 * Adresses : sapin 192.168.0.30, rideau 192.168.0.164 (constantes IP_SAPIN / IP_RIDEAU).
 */

const DORE        = [255, 140, 15, 40];   // R, G, B, W
const BLANC_NEIGE = [40, 70, 120, 230];
const NUIT        = [10, 15, 40, 0];
const BLANC_CHAUD = [255, 200, 120, 255];

/** nom => [durée de la boucle (s), images/s, préchauffage] */
const EFFETS = [
    // voyage dans le temps
    'annees70'   => [20.0, 15, false],
    'annees80'   => [49.2, 12, true],
    'annees90'   => [12.0, 20, false],
    'annees2000' => [16.0, 20, false],
    // magie de Noël
    'scanner'    => [10.0, 20, false],
    'neige'      => [32.0, 15, false],
    'or'         => [12.0, 20, false],
    'ruban'      => [8.0, 20, false],
    'feu'        => [16.0, 20, false],
    'comete'     => [10.0, 20, false],
    // doux
    'americain'  => [20.0, 15, false],
    'aurore'     => [30.0, 12, false],
    'bougie'     => [12.0, 15, false],
    // waouh multicolore
    'arcenciel'  => [10.0, 20, false],
    'prisme'     => [12.0, 20, false],
    'confettis'  => [12.0, 20, false],
    'plasma'     => [20.0, 12, false],
    'disco'      => [8.0, 20, false],
];

/** Playlists à thème (16 films max par contrôleur). */
const GROUPES = [
    'voyage' => ['annees70', 'annees80', 'annees90', 'annees2000'],
    'waouh'  => ['arcenciel', 'prisme', 'confettis', 'plasma', 'disco', 'feu', 'comete'],
    'doux'   => ['americain', 'bougie', 'aurore', 'neige', 'or'],
    'noel'   => ['scanner', 'neige', 'or', 'ruban', 'feu', 'comete', 'americain'],
];
const ALIAS = ['retro' => 'annees80'];

// ================================================================ outils

function hasard(int $a, int $b, int $sel = 0): float
{
    return (crc32("$a:$b:$sel") % 100000) / 100000;
}

function ajoute(array &$px, array $col, float $k): void
{
    if ($k <= 0.002) {
        return;
    }
    for ($c = 0; $c < 4; $c++) {
        $px[$c] += $col[$c] * $k;
    }
}

function melange(array $a, array $b, float $k): array
{
    $k = max(0.0, min(1.0, $k));
    return array_map(fn ($x, $y) => $x + ($y - $x) * $k, $a, $b);
}

function doux(float $x): float
{
    $x = max(0.0, min(1.0, $x));
    return $x * $x * (3 - 2 * $x);
}

function fract(float $x): float
{
    return $x - floor($x);
}

/** Distance « autour du sapin » en tenant compte du bouclage. */
function da(float $a, float $b, bool $enroule): float
{
    $d = abs($a - $b);
    if ($enroule) {
        $d = fmod($d, 1.0);
        return min($d, 1 - $d);
    }
    return $d;
}

/** Halo gaussien d'un point (hp, ap) sur toutes les LED. */
function halo(array &$px, array $leds, bool $enr, float $hp, float $ap, float $rh, float $ra, array $col, float $k): void
{
    if ($k <= 0.002) {
        return;
    }
    foreach ($leds as $i => $l) {
        $dh = ($l['h'] - $hp) / $rh;
        if ($dh > 3 || $dh < -3) {
            continue;
        }
        $dA = da($l['a'], $ap, $enr) / $ra;
        ajoute($px[$i], $col, $k * exp(-($dh * $dh + $dA * $dA)));
    }
}

function vide(int $n, array $fond = [0, 0, 0, 0]): array
{
    return array_fill(0, $n, $fond);
}

/** Les fils d'un rideau Twinkly sont à 15 cm l'un de l'autre, les LED d'un fil à 10 cm. */
const ECART_FILS = 1.5;

/** Largeur et hauteur réelles d'un rideau, le plus petit côté valant 1. */
function proportions(int $C, int $R): array
{
    [$l, $h] = [ECART_FILS * max(1, $C - 1), max(1, $R - 1)];
    return ['kx' => $l / min($l, $h), 'ky' => $h / min($l, $h)];
}

/** Agrandit un point trop fin, qui disparaîtrait entre deux LED du rideau. */
function visible(array $st, float $rh, float $ra): array
{
    return ($st['type'] ?? 'sapin') === 'rideau'
        ? [max($rh, 0.55 / max(1, $st['R'] - 1)), max($ra, 0.55 / max(1, $st['C'] - 1))] : [$rh, $ra];
}

/** Adapte au rideau un point prévu pour le sapin : plus fin et rond, mais jamais plus petit qu'une LED. */
function grain(array $st, float $rh, float $ra): array
{
    return ($st['type'] ?? 'sapin') === 'rideau'
        ? visible($st, 0.65 * $rh / $st['ky'], 0.65 * 1.25 * $ra / $st['kx']) : [$rh, $ra];
}

/**
 * Positions des LED : h = hauteur 0 (pied) .. 1 (cime), a = position autour (0..1).
 * Retourne [leds, enroule] — enroule = true si « a » boucle (3D ou linéaire).
 */
function positions(array $coords, string $source, bool $inverser): array
{
    $n = count($coords);
    $xs = array_column($coords, 'x');
    $ys = array_column($coords, 'y');
    $zs = array_column($coords, 'z');
    [$minY, $maxY, $minX, $maxX] = [min($ys), max($ys), min($xs), max($xs)];
    $cx = ($minX + $maxX) / 2;
    $cz = (min($zs) + max($zs)) / 2;
    $out = [];
    foreach ($coords as $i => $p) {
        if ($source === 'linear') {
            $h = $i / max(1, $n - 1);
            $a = fract($i * 0.083); // spirale supposée ~12 tours
        } else {
            $h = ($maxY > $minY) ? ($p['y'] - $minY) / ($maxY - $minY) : $i / $n;
            $a = ($source === '3d')
                ? atan2($p['z'] - $cz, $p['x'] - $cx) / (2 * M_PI) + 0.5
                : (($maxX > $minX) ? ($p['x'] - $minX) / ($maxX - $minX) : 0.5);
        }
        $out[] = ['i' => $i, 'h' => $inverser ? 1 - $h : $h, 'a' => $a];
    }
    return [$out, $source !== '2d'];
}

/** Sapin simulé pour --dry-run : spirale conique de 12 tours. */
function sapinSimule(int $n): array
{
    $c = [];
    for ($i = 0; $i < $n; $i++) {
        $h = $i / ($n - 1);
        $t = 2 * M_PI * 12 * $h;
        $r = (1 - $h) * 0.45;
        $c[] = ['x' => $r * cos($t), 'y' => $h, 'z' => $r * sin($t)];
    }
    return $c;
}

// ================================================================ effets
// Signature commune : (leds, enroule, t, T, &état) => [[R,G,B,W], ...]

/** Guirlande années 80-90 : boîtier 8 fonctions, filaments, verre coloré. */
function fx_retro(array $leds, bool $enr, float $t, float $T, array &$st): array
{
    static $PAL = [[255, 18, 0], [10, 170, 20], [20, 50, 255], [255, 120, 0], [255, 25, 110]];
    $C = 4;
    $seq = [['vagues', 7.2], ['sequentiel', 6.75], ['sloglo', 8], ['poursuite', 5.28], ['fondu', 12], ['scintille', 6], ['fixe', 4]];
    $m = 'fixe';
    $tl = $t;
    foreach ($seq as [$nom, $d]) {
        if ($tl < $d) {
            $m = $nom;
            break;
        }
        $tl -= $d;
    }
    $st['b'] ??= array_fill(0, $C, 0.0);
    $alpha = 1 - exp(-$st['dt'] / 0.12); // inertie du filament
    for ($k = 0; $k < $C; $k++) {
        $cible = match ($m) {
            'vagues'     => 0.5 + 0.5 * sin(2 * M_PI * ($tl / 2.4 - $k / $C)),
            'sequentiel' => ($k < (int) floor($tl / 0.45) % ($C + 1)) ? 1.0 : 0.0,
            'sloglo'     => 0.5 + 0.5 * sin(2 * M_PI * $tl / 4.0 + ($k % 2) * M_PI),
            'poursuite'  => ((int) floor($tl / 0.22) % $C === $k) ? 1.0 : 0.0,
            'fondu'      => 0.5 - 0.5 * cos(2 * M_PI * $tl / 6.0),
            'scintille'  => ($k % 2 === 0) ? 0.85 : (hasard($k, (int) floor($tl / 0.12)) < 0.5 ? 1.0 : 0.0),
            default      => 1.0,
        };
        $st['b'][$k] += ($cible - $st['b'][$k]) * $alpha;
    }
    $px = [];
    foreach ($leds as $i => $l) {
        $n = max(0.0, min(1.0, $st['b'][$l['i'] % $C])) ** 2;
        [$r, $g, $b] = $PAL[$l['i'] % 5];
        $px[$i] = [$r * $n, $g * $n, $b * $n, 0];
    }
    return $px;
}

/** Scanner doré. */
function fx_scanner(array $leds, bool $enr, float $t, float $T, array &$st): array
{
    $montee = 4.5;
    $s = $t / $montee * 1.15 - 0.05;
    $px = vide(count($leds));
    foreach ($leds as $i => $l) {
        if ($t < $montee) {
            $d = ($l['h'] - $s) / 0.045;
            ajoute($px[$i], DORE, exp(-$d * $d));
            if ($l['h'] < $s) {
                ajoute($px[$i], DORE, 0.3 * exp(-($s - $l['h']) / 0.35));
            }
        }
        $te = $t - $montee;
        if ($te > 0 && $l['h'] > 0.86) {
            $k = ($l['h'] - 0.86) / 0.14;
            ajoute($px[$i], BLANC_CHAUD, $k * exp(-$te / 0.35));
            ajoute($px[$i], DORE, 0.5 * $k * exp(-$te / 1.5));
        }
    }
    for ($e = 0; $e < 70; $e++) {
        $age = $t - ($montee + 0.05 + hasard($e, 1) * 0.5);
        if ($age <= 0 || $age > 4.0) {
            continue;
        }
        $vit = 0.15 + hasard($e, 2) * 0.25;
        $eclat = exp(-$age / 1.6) * (0.55 + 0.45 * sin($age * (9 + 7 * hasard($e, 4))));
        halo($px, $leds, $enr, 0.95 - $vit * $age - 0.03 * $age * $age, hasard($e, 3), 0.035, 0.035,
            hasard($e, 5) < 0.3 ? BLANC_CHAUD : DORE, $eclat);
    }
    return $px;
}

/** Neige qui tient. */
function fx_neige(array $leds, bool $enr, float $t, float $T, array &$st): array
{
    $accu = 0.8 * $T;
    $max = ($st['type'] ?? 'sapin') === 'rideau' ? 0.2 : 0.45;   // rideau : 4 rangs au plus
    $niveau = ($t < $accu) ? $max * ($t / $accu) ** 1.2 : $max * (1 - ($t - $accu) / ($T - $accu)) ** 2;
    $px = vide(count($leds), NUIT);
    foreach ($leds as $i => $l) {
        $couche = 1 / (1 + exp(-($niveau - $l['h']) / 0.03));
        $reflet = 0.75 + 0.25 * sin($t * (2 + 3 * hasard($i, 7)) + 6 * hasard($i, 8));
        ajoute($px[$i], BLANC_NEIGE, $couche * $reflet);
    }
    [$rh, $ra] = visible($st, 0.04, 0.03);
    for ($f = 0; $f < 28; $f++) {
        $chutes = 2 + (int) floor(hasard($f, 1) * 3);
        $phase = $t / $T * $chutes + hasard($f, 2);
        $n = (int) floor($phase);
        $u = $phase - $n;
        $hp = 1.08 - $u * 1.15;
        if ($hp < $niveau) {
            continue;
        }
        $ap = hasard($f, 3 + ($n % $chutes)) + 0.015 * sin(2 * M_PI * $u * 3 + $f);
        halo($px, $leds, $enr, $hp, $ap, $rh, $ra, BLANC_NEIGE, 0.8);
    }
    return $px;
}

/** Or liquide : le sapin se remplit, ondule, bouillonne, puis se vide. */
function fx_or(array $leds, bool $enr, float $t, float $T, array &$st): array
{
    $niveau = match (true) {
        $t < 7.0  => 1.1 * doux($t / 7.0),
        $t < 8.5  => 1.1,
        $t < 11.5 => 1.1 * (1 - doux(($t - 8.5) / 3.0)),
        default   => 0.0,
    };
    $ambre = [190, 55, 0, 0];
    $px = vide(count($leds));
    foreach ($leds as $i => $l) {
        $surface = $niveau + 0.03 * sin(2 * M_PI * (2 * $l['a'] + $t * 0.9))
            + 0.015 * sin(2 * M_PI * (3 * $l['a'] - $t * 1.3));
        $d = $surface - $l['h'];
        if ($d > 0) {
            $chatoie = 0.7 + 0.3 * sin(2 * M_PI * ($l['h'] * 5 - $t * 0.6) + 2 * M_PI * $l['a']);
            ajoute($px[$i], melange([255, 170, 50, 60], $ambre, $d / 0.5), $chatoie);
        }
        ajoute($px[$i], [255, 210, 90, 200], exp(-($d / 0.025) ** 2)); // le ménisque brillant
    }
    for ($b = 0; $b < 14; $b++) { // bulles qui remontent
        $hb = fract($t * (0.18 + 0.12 * hasard($b, 1)) + hasard($b, 2)) * $niveau;
        halo($px, $leds, $enr, $hb, hasard($b, 3) + 0.02 * sin($t * 4 + $b), 0.03, 0.03, BLANC_CHAUD, 0.7 * doux($niveau * 4));
    }
    return $px;
}

/** Ruban sucre d'orge qui tourne en montant. */
function fx_ruban(array $leds, bool $enr, float $t, float $T, array &$st): array
{
    $rouge = [255, 0, 0, 0];
    $blanc = [30, 30, 40, 220];
    $px = [];
    foreach ($leds as $i => $l) {
        $phase = 2 * $l['a'] + 3 * $l['h'] - 4 * $t / $T;   // 2 rubans, boucle parfaite
        $k = max(-1.0, min(1.0, cos(2 * M_PI * $phase) * 2.5));
        $p = [0.0, 0.0, 0.0, 0.0];
        ajoute($p, $rouge, (1 + $k) / 2 * 0.9);
        $paillette = hasard($i, (int) floor($t * 6)) < 0.04 ? 1.0 : 0.75;
        ajoute($p, $blanc, (1 - $k) / 2 * $paillette);
        $px[$i] = $p;
    }
    return $px;
}

/** Feu d'artifice : 3 fusées puis un bouquet final double. */
function fx_feu(array $leds, bool $enr, float $t, float $T, array &$st): array
{
    static $fusees = [ // départ, couleur
        [0.3, [255, 20, 0, 0]], [3.6, [0, 255, 60, 0]], [6.9, [255, 150, 0, 40]],
        [10.6, [40, 60, 255, 60]], [10.9, [255, 0, 140, 0]],
    ];
    $px = vide(count($leds), [0, 0, 4, 0]);
    [$th0, $ta0] = grain($st, 0.05, 0.035);    // fusée
    [$th1, $ta1] = grain($st, 0.15, 0.15);     // éclair
    [$th2, $ta2] = grain($st, 0.05, 0.04);     // étincelles
    $gerbe = ($st['type'] ?? 'sapin') === 'rideau' ? 0.7 : 1.0;
    foreach ($fusees as $r => [$t0, $col]) {
        $u = ($t - $t0) / 1.1;               // montée
        $hb = 0.55 + 0.3 * hasard($r, 1);
        $a0 = hasard($r, 2);
        if ($u > 0 && $u < 1) {
            for ($j = 0; $j < 6; $j++) {      // tête + traînée d'étincelles
                $uj = $u - $j * 0.045;
                if ($uj < 0) {
                    break;
                }
                $hj = $hb * (1 - (1 - $uj) ** 2);
                halo($px, $leds, $enr, $hj, $a0 + 0.02 * sin($uj * 9), $th0, $ta0,
                    $j === 0 ? BLANC_CHAUD : [255, 110, 10, 30], exp(-$j / 2));
            }
        }
        $age = $t - $t0 - 1.1;               // explosion
        if ($age > 0 && $age < 2.6) {
            halo($px, $leds, $enr, $hb, $a0, $th1, $ta1, BLANC_CHAUD, 1.5 * exp(-$age / 0.15));
            $coeur = melange(BLANC_CHAUD, $col, $age / 0.35);
            for ($p = 0; $p < 40; $p++) {
                $th = 2 * M_PI * ($p + hasard($r, $p, 1)) / 40;
                $v = $gerbe * (0.22 + 0.14 * hasard($r, $p, 2));
                $hp = $hb + $v * sin($th) * $age / $st['ky'] - 0.1 * $age * $age;
                $ap = $a0 + $v * cos($th) * $age / $st['kx'];
                $eclat = 1.6 * exp(-$age / 1.0);
                if ($age > 0.9) { // crépitement
                    $eclat *= hasard($r * 100 + $p, (int) floor($t * 14)) < 0.5 ? 1.6 : 0.1;
                }
                halo($px, $leds, $enr, $hp, $ap, $th2, $ta2, $coeur, $eclat);
            }
        }
    }
    return $px;
}

/** Aurore boréale sous un ciel étoilé. */
function fx_aurore(array $leds, bool $enr, float $t, float $T, array &$st): array
{
    [$vert, $turq, $violet] = [[0, 255, 70, 0], [0, 190, 170, 0], [150, 0, 255, 0]];
    $px = [];
    foreach ($leds as $i => $l) {
        $a = $l['a'];
        $c = 0.55 + 0.15 * sin(2 * M_PI * ($a + $t / $T)) + 0.07 * sin(2 * M_PI * (3 * $a - 2 * $t / $T));
        $rel = ($l['h'] - $c) / 0.18;
        $voile = exp(-$rel * $rel) * (0.5 + 0.5 * sin(2 * M_PI * (4 * $a + 3 * $t / $T) + 3 * $l['h']));
        $col = $rel < 0 ? melange($vert, $turq, $rel + 1) : melange($turq, $violet, $rel);
        $p = [0.0, 1.0, 10.0, 0.0];
        ajoute($p, $col, $voile * 1.2);
        if (hasard($i, 9) < 0.08) { // étoiles
            ajoute($p, [20, 20, 30, 90], 0.5 + 0.5 * sin(2 * M_PI * (5 + (int) (hasard($i, 10) * 6)) * $t / $T + 7 * $i));
        }
        $px[$i] = $p;
    }
    return $px;
}

/** Forêt de bougies : chaque LED vacille comme une flamme. */
function fx_bougie(array $leds, bool $enr, float $t, float $T, array &$st): array
{
    $flamme = [235, 72, 0, 40]; // peu de blanc : au-delà, la flamme paraît jaune pâle sur les LED
    $souffle = 0.92 + 0.08 * sin(2 * M_PI * 2 * $t / $T);   // léger courant d'air commun
    $px = [];
    foreach ($leds as $i => $l) {
        $b = 0.62;
        for ($k = 0; $k < 3; $k++) { // fréquences entières => boucle parfaite
            $f = 6 + (int) (hasard($i, $k, 1) * 40);
            $b += (0.2 - 0.05 * $k) * sin(2 * M_PI * $f * $t / $T + 6.3 * hasard($i, $k, 2));
        }
        if (hasard($i, (int) floor($t * 3), 3) < 0.03) {
            $b *= 0.3;                                   // la flamme se couche un instant
        }
        $px[$i] = array_map(fn ($c) => $c * max(0.12, $b * $souffle), $flamme);
    }
    return $px;
}

/** Comète en spirale qui allume l'étoile, puis le sapin s'étoile. */
function fx_comete(array $leds, bool $enr, float $t, float $T, array &$st): array
{
    $vol = 4.5;
    $px = vide(count($leds), [0, 0, 5, 0]);
    for ($j = 0; $j < 26; $j++) { // tête blanche, traîne bleutée
        $tj = $t - $j * 0.04;
        if ($tj < 0 || $tj > $vol) {
            continue;
        }
        $u = $tj / $vol;
        $col = melange([60, 60, 80, 255], [20, 70, 255, 0], $j / 8);
        halo($px, $leds, $enr, $u ** 0.9, 0.2 + 3 * $u, 0.05, 0.04, $col, 1.6 * exp(-$j / 8));
    }
    $te = $t - $vol;
    if ($te > 0) {
        $etoile = doux($te / 0.2) * (1 - doux(($te - 3.5) / 1.5));
        foreach ($leds as $i => $l) {
            if ($l['h'] > 0.87) {
                $k = ($l['h'] - 0.87) / 0.13;
                ajoute($px[$i], BLANC_CHAUD, $k * 1.5 * exp(-$te / 0.3));
                ajoute($px[$i], DORE, $k * $etoile);
            }
            if (hasard($i, 11) < 0.35) { // poussière d'étoiles
                $apparait = doux(($te - 0.3 - $l['h'] * 0.8) / 0.6) * (1 - doux(($te - 4.0) / 1.4));
                ajoute($px[$i], [120, 110, 90, 160], $apparait * (0.5 + 0.5 * sin($t * (3 + 5 * hasard($i, 12)) + $i)));
            }
        }
    }
    return $px;
}


// ---------------------------------------------------------------- couleurs

function hsv(float $h, float $s = 1.0, float $v = 1.0): array
{
    $h = fract($h) * 6;
    $i = (int) floor($h);
    $f = $h - $i;
    [$p, $q, $u] = [$v * (1 - $s), $v * (1 - $s * $f), $v * (1 - $s * (1 - $f))];
    [$r, $g, $b] = match ($i % 6) {
        0 => [$v, $u, $p], 1 => [$q, $v, $p], 2 => [$p, $v, $u],
        3 => [$p, $q, $v], 4 => [$u, $p, $v], default => [$v, $p, $q],
    };
    return [$r * 255, $g * 255, $b * 255, 0];
}

// ---------------------------------------------------------------- voyage dans le temps

/** Années 70 : grosses ampoules C9 en verre coloré, quelques « clignoteurs » thermiques. */
function fx_annees70(array $leds, bool $enr, float $t, float $T, array &$st): array
{
    static $PAL = [[255, 30, 0, 0], [20, 160, 10, 0], [30, 60, 255, 0], [255, 110, 0, 0], [90, 60, 20, 170]];
    $px = [];
    foreach ($leds as $i => $l) {
        $n = $l['i'];
        $usure = 0.6 + 0.4 * hasard($n, 20);            // chaque ampoule a vieilli différemment
        $b = 0.85 * $usure * (0.78 + 0.22 * sin(2 * M_PI * (1 + (int) (hasard($n, 24) * 3)) * $t / $T + 6.3 * hasard($n, 25)));
        if (hasard($n, 21) < 0.15) {                    // ampoule clignotante à bilame
            $k = 6 + (int) (hasard($n, 22) * 9);
            $b = $usure * (0.5 + 0.5 * tanh(3 * sin(2 * M_PI * $k * $t / $T + 6.3 * hasard($n, 23))));
        }
        $px[$i] = array_map(fn ($c) => $c * $b, $PAL[$n % 5]);
    }
    return $px;
}

/** Années 90 : le sapin en fibre optique et sa roue de couleurs qui tourne. */
function fx_annees90(array $leds, bool $enr, float $t, float $T, array &$st): array
{
    static $ROUE = [[255, 0, 0, 0], [255, 170, 0, 0], [0, 255, 0, 0], [0, 200, 255, 0], [0, 0, 255, 0], [255, 0, 200, 0]];
    $px = [];
    foreach ($leds as $i => $l) {
        $x = fract($l['a'] + 0.5 * $l['h'] - 2 * $t / $T) * 6;
        $k = (int) floor($x);
        $col = melange($ROUE[$k % 6], $ROUE[($k + 1) % 6], doux(($x - $k - 0.75) / 0.25));
        $pointe = 0.6 + 0.4 * sin(2 * M_PI * (4 + (int) (hasard($i, 30) * 8)) * $t / $T + 6.3 * hasard($i, 31));
        $px[$i] = array_map(fn ($c) => $c * $pointe, $col);
    }
    return $px;
}

/** Années 2000 : premières LED bleues et blanc froid, stroboscopes et stalactites. */
function fx_annees2000(array $leds, bool $enr, float $t, float $T, array &$st): array
{
    $bleu = [0, 40, 255, 0];
    $froid = [40, 70, 140, 170];
    $px = [];
    foreach ($leds as $i => $l) {
        $n = $l['i'];
        $b = match (true) {                              // le boîtier : poursuite, fixe, fondu
            $t < 6  => ((int) floor($t / 0.5) + $n) % 2 === 0 ? 1.0 : 0.15,
            $t < 11 => 1.0,
            default => 0.55 + 0.45 * cos(2 * M_PI * ($t - 11) / 5),
        };
        $p = array_map(fn ($c) => $c * $b * 0.8, $n % 2 ? $bleu : $froid);
        if (hasard($n, 40) < 0.1 && fract($t * 2.5 + hasard($n, 41)) < 0.06) {
            ajoute($p, [255, 255, 255, 255], 1.0);       // flash stroboscopique
        }
        $px[$i] = $p;
    }
    for ($d = 0; $d < 9; $d++) {                         // stalactites qui gouttent
        $k = 2 + (int) (hasard($d, 1) * 2);
        $u = fract($t / $T * $k + hasard($d, 2));
        if ($u > 0.25) {
            continue;
        }
        $h0 = 0.5 + 0.45 * hasard($d, 3);
        for ($j = 0; $j < 5; $j++) {
            $pr = $u / 0.25 - $j * 0.06;
            if ($pr < 0) {
                break;
            }
            halo($px, $leds, $enr, $h0 - $pr * 0.35, hasard($d, 4), 0.045, 0.03, [60, 90, 200, 255], exp(-$j / 1.5));
        }
    }
    return $px;
}

// ---------------------------------------------------------------- doux

/** Sapin américain : blanc chaud des mini-ampoules, respiration lente, scintillement léger. */
function fx_americain(array $leds, bool $enr, float $t, float $T, array &$st): array
{
    $px = [];
    foreach ($leds as $i => $l) {
        $n = $l['i'];
        $teinte = melange([70, 40, 8, 210], [95, 50, 6, 170], hasard($n, 50)); // chaque ampoule a sa chaleur
        $b = 0.75 * (0.94 + 0.06 * sin(2 * M_PI * $t / $T + 2 * $l['h'])) * (0.88 + 0.12 * hasard($n, 51));
        $p = array_map(fn ($c) => $c * $b, $teinte);
        if (hasard($n, 52) < 0.18) {
            $k = 3 + (int) (hasard($n, 53) * 6);
            $eclat = max(0.0, sin(2 * M_PI * $k * $t / $T + 6.3 * hasard($n, 54))) ** 16;
            ajoute($p, [90, 40, 5, 255], 0.7 * $eclat);
        }
        $px[$i] = $p;
    }
    return $px;
}

// ---------------------------------------------------------------- waouh multicolore

/** Arc-en-ciel en vortex : les couleurs tournent et la spirale se tord. */
function fx_arcenciel(array $leds, bool $enr, float $t, float $T, array &$st): array
{
    $torsion = 1.2 + 0.8 * sin(2 * M_PI * $t / $T);
    $px = [];
    foreach ($leds as $i => $l) {
        $p = hsv($l['a'] + $torsion * $l['h'] - 2 * $t / $T, 1, 0.9);
        if (hasard($i, (int) floor($t * 10)) < 0.02) {
            ajoute($p, [0, 0, 0, 255], 1.0);
        }
        $px[$i] = $p;
    }
    return $px;
}

/** Prisme : un faisceau blanc monte puis se décompose en arc-en-ciel qui s'ouvre vers le bas. */
function fx_prisme(array $leds, bool $enr, float $t, float $T, array &$st): array
{
    $px = vide(count($leds), [0, 0, 4, 0]);
    $hp = 0.62;
    foreach ($leds as $i => $l) {
        $h = $l['h'];
        if ($t < 3) {
            $s = $t / 3 * $hp;
            $d = ($h - $s) / 0.05;
            ajoute($px[$i], [60, 60, 60, 255], exp(-$d * $d));
            if ($h < $s) {
                ajoute($px[$i], [20, 20, 30, 120], 0.4 * exp(-($s - $h) / 0.15));
            }
            continue;
        }
        $te = $t - 3;
        $fin = 1 - doux(($t - 9) / 1.2);
        if ($h >= $hp) {                                  // le faisceau continue vers l'étoile
            ajoute($px[$i], [60, 60, 60, 255], $fin * exp(-($h - $hp) / 0.2) * doux($te / 0.5));
        } else {
            $ouverture = 0.62 * doux($te / 2.5);
            $x = $ouverture > 0 ? ($hp - $h) / $ouverture : 2;
            if ($x <= 1) {
                $bord = doux($x / 0.06) * doux((1 - $x) / 0.06);
                $col = hsv($x * 0.8 + 0.04 * sin(2 * M_PI * ($l['a'] + $te / 3)));
                ajoute($px[$i], $col, $fin * $bord * (0.8 + 0.2 * sin(2 * M_PI * (3 * $l['a'] - $te / 2))));
            }
        }
        if ($t > 9.5 && hasard($i, 70) < 0.25) {          // il retombe en poussière irisée
            ajoute($px[$i], hsv(hasard($i, 71)), exp(-($t - 9.5) / 0.8) * (0.5 + 0.5 * sin($t * 11 + $i)));
        }
    }
    return $px;
}

/** Canons à confettis multicolores qui voltigent en retombant. */
function fx_confettis(array $leds, bool $enr, float $t, float $T, array &$st): array
{
    static $tirs = [0.2, 2.2, 4.0, 6.1, 8.0, 9.6];
    $px = vide(count($leds));
    [$th0, $ta0] = grain($st, 0.1, 0.1);
    [$th1, $ta1] = grain($st, 0.06, 0.05);
    foreach ($tirs as $r => $t0) {
        foreach ([$t - $t0, $t + $T - $t0] as $age) {     // boucle parfaite
            if ($age <= 0 || $age > 3.5) {
                continue;
            }
            $hb = 0.3 + 0.6 * hasard($r, 1);
            $ab = hasard($r, 2);
            halo($px, $leds, $enr, $hb, $ab, $th0, $ta0, [80, 80, 80, 255], exp(-$age / 0.1));
            $elan = (1 - exp(-$age * 3)) / 3;
            for ($p = 0; $p < 40; $p++) {
                $th = 2 * M_PI * hasard($r, $p, 1);
                $v = 0.6 + 0.6 * hasard($r, $p, 2);
                $volte = 0.55 + 0.45 * sin($age * (6 + 10 * hasard($r, $p, 4)) + $p);
                $fondu = 1 - doux(($age - 2.5) / 1.0);
                halo($px, $leds, $enr, $hb + $v * sin($th) * $elan / $st['ky'] - 0.07 * $age, $ab + $v * cos($th) * $elan / $st['kx'],
                    $th1, $ta1, hsv(hasard($r, $p, 3)), 2.0 * $volte * $fondu);
            }
        }
    }
    return $px;
}

/** Plasma psychédélique façon démo des années 90. */
function fx_plasma(array $leds, bool $enr, float $t, float $T, array &$st): array
{
    $px = [];
    $w = 2 * M_PI;
    foreach ($leds as $i => $l) {
        [$a, $h] = [$l['a'], $l['h']];
        if (($st['type'] ?? 'sapin') === 'rideau') { // grille : motifs plus lents
            $v = sin($w * (1.4 * $a + $t / $T)) + sin($w * (1.5 * $h - $t / $T))
               + sin($w * (0.9 * $a + 1.0 * $h + $t / $T)) + sin($w * (1.6 * $a - 0.9 * $h - $t / $T));
        } else {
            $v = sin($w * (2 * $a + $t / $T)) + sin($w * (3 * $h - 2 * $t / $T))
               + sin($w * ($a + 2 * $h + 3 * $t / $T)) + sin($w * (3 * $a - 2 * $h - $t / $T));
        }
        $px[$i] = hsv($v / 8 + $t / $T, 1, 0.55 + 0.45 * sin(M_PI * $v / 2));
    }
    return $px;
}

/** Boule à facettes : des spots colorés tournent autour du sapin, éclats de miroir. */
function fx_disco(array $leds, bool $enr, float $t, float $T, array &$st): array
{
    $px = vide(count($leds), [6, 0, 14, 0]);
    [$rh, $ra] = grain($st, 0.1, 0.08);
    for ($s = 0; $s < 12; $s++) {
        $sens = $s % 2 ? 1 : -1;
        $hs = 0.05 + 0.8 * hasard($s, 60) + 0.05 * sin(2 * M_PI * 2 * $t / $T + $s);
        halo($px, $leds, $enr, $hs, fract(hasard($s, 61) + $sens * $t / $T), $rh, $ra, hsv($s / 12), 1.4);
    }
    foreach ($leds as $i => $l) {
        if (hasard($i, (int) floor($t * 12)) < 0.03) {
            ajoute($px[$i], [0, 0, 0, 255], 1.0);
        }
    }
    return $px;
}


// ================================================================ effets du RIDEAU (2D)
// Chaque LED a aussi c (colonne, 0 = gauche) et r (rangée, 0 = haut) ; $st['C'], $st['R'] = taille de la grille.

const COEUR = "\x03"; // ♥

/** Police du texte : lettres étroites de 7 rangées (les fils sont plus écartés que les LED d'un même fil). */
const POLICE = [
    'A' => ['.#.', '#.#', '#.#', '###', '#.#', '#.#', '#.#'],
    'B' => ['##.', '#.#', '#.#', '##.', '#.#', '#.#', '##.'],
    'C' => ['.##', '#..', '#..', '#..', '#..', '#..', '.##'],
    'D' => ['##.', '#.#', '#.#', '#.#', '#.#', '#.#', '##.'],
    'E' => ['###', '#..', '#..', '##.', '#..', '#..', '###'],
    'F' => ['###', '#..', '#..', '##.', '#..', '#..', '#..'],
    'G' => ['.##', '#..', '#..', '#.#', '#.#', '#.#', '.##'],
    'H' => ['#.#', '#.#', '#.#', '###', '#.#', '#.#', '#.#'],
    'I' => ['#', '#', '#', '#', '#', '#', '#'],
    'J' => ['..#', '..#', '..#', '..#', '..#', '#.#', '.#.'],
    'K' => ['#.#', '#.#', '##.', '##.', '##.', '#.#', '#.#'],
    'L' => ['#..', '#..', '#..', '#..', '#..', '#..', '###'],
    'M' => ['#...#', '##.##', '#.#.#', '#.#.#', '#...#', '#...#', '#...#'],
    'N' => ['#..#', '##.#', '##.#', '#.##', '#.##', '#..#', '#..#'],
    'O' => ['.#.', '#.#', '#.#', '#.#', '#.#', '#.#', '.#.'],
    'P' => ['##.', '#.#', '#.#', '##.', '#..', '#..', '#..'],
    'Q' => ['.#.', '#.#', '#.#', '#.#', '#.#', '.#.', '..#'],
    'R' => ['##.', '#.#', '#.#', '##.', '#.#', '#.#', '#.#'],
    'S' => ['.##', '#..', '#..', '.#.', '..#', '..#', '##.'],
    'T' => ['###', '.#.', '.#.', '.#.', '.#.', '.#.', '.#.'],
    'U' => ['#.#', '#.#', '#.#', '#.#', '#.#', '#.#', '###'],
    'V' => ['#.#', '#.#', '#.#', '#.#', '#.#', '#.#', '.#.'],
    'W' => ['#...#', '#...#', '#...#', '#.#.#', '#.#.#', '##.##', '#...#'],
    'X' => ['#.#', '#.#', '.#.', '.#.', '.#.', '#.#', '#.#'],
    'Y' => ['#.#', '#.#', '#.#', '.#.', '.#.', '.#.', '.#.'],
    'Z' => ['###', '..#', '..#', '.#.', '#..', '#..', '###'],
    '0' => ['###', '#.#', '#.#', '#.#', '#.#', '#.#', '###'],
    '1' => ['.#.', '##.', '.#.', '.#.', '.#.', '.#.', '###'],
    '2' => ['##.', '..#', '..#', '.#.', '#..', '#..', '###'],
    '3' => ['##.', '..#', '..#', '.#.', '..#', '..#', '##.'],
    '4' => ['#.#', '#.#', '#.#', '###', '..#', '..#', '..#'],
    '5' => ['###', '#..', '#..', '##.', '..#', '..#', '##.'],
    '6' => ['.##', '#..', '#..', '##.', '#.#', '#.#', '.#.'],
    '7' => ['###', '..#', '..#', '.#.', '.#.', '.#.', '.#.'],
    '8' => ['.#.', '#.#', '#.#', '.#.', '#.#', '#.#', '.#.'],
    '9' => ['.#.', '#.#', '#.#', '.##', '..#', '..#', '##.'],
    '!' => ['#', '#', '#', '#', '#', '.', '#'],
    '-' => ['...', '...', '...', '###', '...', '...', '...'],
    '*' => ['...', '...', '#.#', '.#.', '#.#', '...', '...'],
    '.' => ['.', '.', '.', '.', '.', '.', '#'],
    ',' => ['..', '..', '..', '..', '..', '.#', '#.'],
    ':' => ['.', '.', '#', '.', '#', '.', '.'],
    ';' => ['..', '..', '.#', '..', '..', '.#', '#.'],
    '?' => ['##.', '..#', '..#', '.#.', '.#.', '...', '.#.'],
    "'" => ['#', '#', '.', '.', '.', '.', '.'],
    '"' => ['#.#', '#.#', '...', '...', '...', '...', '...'],
    '+' => ['...', '...', '.#.', '###', '.#.', '...', '...'],
    '=' => ['...', '...', '###', '...', '###', '...', '...'],
    '/' => ['..#', '..#', '..#', '.#.', '#..', '#..', '#..'],
    '%' => ['#.#', '..#', '..#', '.#.', '#..', '#..', '#.#'],
    '&' => ['.#..', '#.#.', '#.#.', '.#..', '#.##', '#.#.', '.#.#'],
    '(' => ['.#', '#.', '#.', '#.', '#.', '#.', '.#'],
    ')' => ['#.', '.#', '.#', '.#', '.#', '.#', '#.'],
    COEUR => ['.....', '.#.#.', '#####', '#####', '.###.', '..#..', '.....'],
    ' ' => ['..', '..', '..', '..', '..', '..', '..'],
];

/** Met un texte en majuscules sans accents (sans extension mbstring). */
function texteNormalise(string $s): string
{
    static $table = null;
    if ($table === null) {
        foreach ([
            ["A", "àáâãäåāăąÀÁÂÃÄÅĀĂĄ"],
            ["AE", "æÆ"],
            ["C", "çćčÇĆČ"],
            ["D", "ďđðĎĐÐ"],
            ["E", "èéêëēėęěÈÉÊËĒĖĘĚ"],
            ["G", "ğĞ"],
            ["I", "ìíîïīįıÌÍÎÏĪĮİ"],
            ["L", "łľĺŁĽĹ"],
            ["N", "ñńňÑŃŇ"],
            ["O", "òóôõöøőōÒÓÔÕÖØŐŌ"],
            ["OE", "œŒ"],
            ["R", "řŕŘŔ"],
            ["S", "śšşșŚŠŞȘ"],
            ["SS", "ßẞ"],
            ["T", "ťţțŤŢȚ"],
            ["TH", "þÞ"],
            ["U", "ùúûüūůűųÙÚÛÜŪŮŰŲ"],
            ["Y", "ýÿÝŸ"],
            ["Z", "źżžŹŻŽ"],
            ["'", "’‘ʼ`´"],
            ["\"", "«»“”„"],
            ["-", "–—‑"],
            ["...", "…"],
            [COEUR, "♥❤"],
            ["", "¡¿\u{FE0F}"],
        ] as [$lettre, $variantes]) {
            foreach (preg_split('//u', $variantes, -1, PREG_SPLIT_NO_EMPTY) as $v) {
                $table[$v] = $lettre;
            }
        }
    }
    $s = strtr($s, $table);
    $s = strtoupper($s);
    return implode('', array_map(fn ($ch) => isset(POLICE[$ch]) ? $ch : ' ', preg_split('//u', $s, -1, PREG_SPLIT_NO_EMPTY) ?: [' ']));
}

/** Petite neige légère d'arrière-plan (sans accumulation). */
function neigeLegere(array &$px, array $leds, float $t, float $T, array $st, int $nb, float $k): void
{
    [$rh, $ra] = visible($st, 0.035, 0.03);
    for ($f = 0; $f < $nb; $f++) {
        $chutes = 1 + (int) floor(hasard($f, 101) * 3);
        $u = fract($t / $T * $chutes + hasard($f, 102));
        $ap = hasard($f, 103 + (int) floor($t / $T * $chutes + hasard($f, 102)) % $chutes)
            + 0.02 * sin(2 * M_PI * $u * 2 + $f);
        halo($px, $leds, false, 1.08 - $u * 1.16, $ap, $rh, $ra, BLANC_NEIGE, $k);
    }
}

/** Ciel étoilé d'arrière-plan. */
function cielEtoile(array &$px, array $leds, float $t, float $T, float $densite = 0.12): void
{
    foreach ($leds as $i => $l) {
        ajoute($px[$i], NUIT, 0.8);
        if (hasard($l['i'], 110) < $densite) {
            $f = 3 + (int) (hasard($l['i'], 111) * 7);
            ajoute($px[$i], [20, 20, 40, 120], 0.25 + 0.25 * sin(2 * M_PI * $f * $t / $T + 7 * hasard($l['i'], 112)));
        }
    }
}

/** Largeur du texte en fils, avec un fil éteint après chaque lettre. */
function largeurTexte(string $txt): int
{
    return array_sum(array_map(fn ($ch) => strlen(POLICE[$ch][0]) + 1, str_split($txt)));
}

/** Rang de la lettre qui allume le point (x, y), ou null. */
function lettre(string $txt, int $x, int $y): ?int
{
    foreach (str_split($txt) as $i => $ch) {
        $l = POLICE[$ch][$y];
        if ($x < strlen($l)) {
            return $x >= 0 && $l[$x] === '#' ? $i : null;
        }
        $x -= strlen($l) + 1;
    }
    return null;
}

const VITESSE_TEXTE = 4.5; // fils par seconde : le temps de lire

/** Texte qui défile (par défaut JOYEUX NOEL) sous une neige légère. */
function fx_texte(array $leds, bool $enr, float $t, float $T, array &$st): array
{
    [$C, $R] = [$st['C'], $st['R']];
    $txt = texteNormalise($st['texte'] ?? 'JOYEUX NOEL');
    $s = $R >= 20 && $C >= 48 ? 2 : 1;             // lettres doublées si plusieurs tiennent encore
    $trajet = largeurTexte($txt) * $s + $C;
    $passages = max(1, floor($T * VITESSE_TEXTE * $s / $trajet + 0.01));
    $y0 = intdiv($R - 7 * $s, 2);
    $decal = fract($t / $T * $passages) * $trajet - $C;
    $px = vide(count($leds));
    cielEtoile($px, $leds, $t, $T, 0.05);
    neigeLegere($px, $leds, $t, $T, $st, 14, 0.6);
    foreach ($leds as $i => $l) {
        $Y = $l['r'] - $y0;
        if ($Y < -1 || $Y > 7 * $s) {
            continue;
        }
        $px[$i] = array_map(fn ($c) => $c * 0.4, NUIT);              // pas de neige derrière les lettres
        $X = (int) floor($l['c'] + $decal);
        if ($X < 0 || $Y < 0 || $Y >= 7 * $s) {
            continue;
        }
        $k = lettre($txt, intdiv($X, $s), intdiv($Y, $s));
        if ($k !== null) {
            $px[$i] = $k % 2 ? [255, 150, 20, 50] : [255, 25, 0, 0]; // une couleur sur deux
        }
    }
    return $px;
}

/** Flocon géant à six branches qui naît, tourne et scintille. */
function fx_flocon(array $leds, bool $enr, float $t, float $T, array &$st): array
{
    $px = vide(count($leds));
    cielEtoile($px, $leds, $t, $T);
    $taille = 0.47 * doux($t / (0.25 * $T)) * (1 - doux(($t - 0.85 * $T) / (0.15 * $T)));
    $rot = 2 * M_PI * ($t / $T) / 6;               // un sixième de tour : la boucle se raccorde
    $glace = [40, 100, 220, 200];
    foreach ($leds as $i => $l) {
        $X = ($l['a'] - 0.5) * $st['kx'];
        $Y = ($l['h'] - 0.5) * $st['ky'];
        $r = sqrt($X * $X + $Y * $Y);
        $th = atan2($Y, $X) - $rot;
        $sec = fmod($th, M_PI / 3);
        if ($sec < 0) {
            $sec += M_PI / 3;
        }
        $dev = min($sec, M_PI / 3 - $sec);
        [$xb, $pp] = [$r * cos($dev), $r * sin($dev)];
        $b = 0.0;
        if ($taille > 0.02 && $xb < $taille) {
            $b = max($b, exp(-($pp / 0.045) ** 2));                     // branche principale
            foreach ([0.4, 0.68] as $k => $pos) {                       // petites branches à 60°
                $dx = $xb - $pos * $taille;
                $u = $dx * 0.5 + $pp * 0.866;
                $v = -$dx * 0.866 + $pp * 0.5;
                if ($u > 0 && $u < (0.3 - 0.1 * $k) * $taille) {
                    $b = max($b, exp(-($v / 0.04) ** 2));
                }
            }
        }
        $b = max($b, exp(-($r / max(0.01, 0.1 * $taille / 0.47)) ** 2));  // cœur du flocon
        ajoute($px[$i], $glace, $b);
        if ($b > 0.3 && hasard($l['i'], (int) floor($t * 8)) < 0.08) {
            ajoute($px[$i], DORE, 1.0);                                 // reflets dorés
        }
    }
    return $px;
}

/** Le traîneau du Père Noël traverse le ciel en semant de la poussière d'or. */
function fx_traineau(array $leds, bool $enr, float $t, float $T, array &$st): array
{
    static $PETIT = [
        '..a.a..........',
        '...a.......w...',
        'nbb.......www..',
        '.bbbbb---sssss.',
        '.bbbb....ssssss',
        '.b..b...ggggggg',
    ];
    static $GRAND = [
        '.a..a.......a..a.................',
        '..aa.........aa..............w...',
        'nbb.........nbb.............www..',
        '.bbbbbbb-----bbbbbbb----.ssssssss',
        '.bbbbbbb.....bbbbbbb....sssssssss',
        '.b.b..b.b....b.b..b.b...ssssssss.',
        '........................gggggggggg',
    ];
    static $COUL = [
        'a' => [110, 55, 15, 0], 'b' => [140, 70, 20, 0], 'n' => [255, 0, 0, 0], '-' => [255, 140, 15, 40],
        's' => [255, 0, 15, 0], 'w' => [60, 60, 60, 255], 'g' => [255, 150, 20, 60],
    ];
    [$C, $R] = [$st['C'], $st['R']];
    $SPRITE = $C >= 40 ? $GRAND : $PETIT;                      // l'attelage entier demande 40 fils
    $W = max(array_map('strlen', $SPRITE));
    $px = vide(count($leds));
    cielEtoile($px, $leds, $t, $T);
    $passages = 2;
    $u = fract($t / $T * $passages);
    $x0 = $C - $u * ($C + $W + 2);                             // de droite à gauche
    $y0 = (int) round($R * 0.3 + ($R * 0.15) * sin(2 * M_PI * $u) + 1.2 * sin(2 * M_PI * $u * 6));
    // poussière d'or semée derrière le traîneau, qui retombe en scintillant
    [$rh, $ra] = visible($st, 0.03, 0.03);
    for ($d = 0; $d < 90; $d++) {
        $ue = $d / 90;
        $age = ($u - $ue) * $T / $passages;
        if ($age < 0 || $age > 2.5) {
            continue;
        }
        $xe = $C - $ue * ($C + $W + 2) + $W - 1;
        $ye = round($R * 0.3 + ($R * 0.15) * sin(2 * M_PI * $ue)) + 4;
        $ap = $C > 1 ? ($xe + 2 * hasard($d, 120) - 1) / ($C - 1) : 0.5;
        $hp = 1 - ($ye / max(1, $R - 1)) - 0.12 * $age;
        $eclat = 1.4 * exp(-$age / 1.0) * (0.6 + 0.4 * sin($age * 13 + $d));
        halo($px, $leds, false, $hp, $ap, $rh, $ra, hasard($d, 121) < 0.3 ? BLANC_CHAUD : DORE, $eclat);
    }
    foreach ($leds as $i => $l) {
        $sx = (int) floor($l['c'] - $x0);
        $sy = $l['r'] - $y0;
        if ($sx >= 0 && $sx < $W && $sy >= 0 && $sy < count($SPRITE)) {
            $ch = $SPRITE[$sy][$sx] ?? '.';
            if ($ch !== '.') {
                $px[$i] = $COUL[$ch];
                if ($ch === 'n') {
                    $px[$i] = array_map(fn ($c) => $c * (0.6 + 0.4 * sin($t * 9)), $px[$i]); // le nez rouge clignote
                }
            }
        }
    }
    return $px;
}

/** Un sapin se dessine sur le rideau : il pousse, la guirlande s'allume, les boules clignotent, l'étoile brille. */
function fx_dessin(array $leds, bool $enr, float $t, float $T, array &$st): array
{
    $px = vide(count($leds));
    cielEtoile($px, $leds, $t, $T, 0.06);
    neigeLegere($px, $leds, $t, $T, $st, 10, 0.45);
    $pousse = doux($t / (0.15 * $T));
    $guirl = doux(($t - 0.15 * $T) / (0.15 * $T));
    $fin = 1 - doux(($t - 0.9 * $T) / (0.1 * $T));
    static $BOULES = [[255, 0, 0, 0], [255, 140, 0, 40], [30, 60, 255, 0], [60, 60, 60, 255], [200, 0, 150, 0]];
    $large = $st['kx'] / $st['ky'];                                    // largeur du rideau, en hauteurs
    $pied = min(0.42, 0.46 * $large);
    foreach ($leds as $i => $l) {
        [$X, $Y] = [($l['a'] - 0.5) * $large, $l['h']];
        if ($Y < 0.05) {
            ajoute($px[$i], BLANC_NEIGE, 0.6 * $fin);                  // tapis de neige
        }
        if (abs($X) < 0.06 && $Y >= 0.05 && $Y < 0.13) {
            ajoute($px[$i], [120, 35, 0, 0], $fin * doux($pousse * 5)); // le tronc
        }
        $hRel = ($Y - 0.13) / 0.75;
        if ($hRel < 0 || $hRel > 1 || $hRel > $pousse) {
            continue;
        }
        $etage = fract($hRel * 3);
        $demi = $pied * (1 - $hRel) * (0.75 + 0.25 * (1 - $etage)) + 0.02;
        if (abs($X) > $demi) {
            continue;
        }
        $vert = [0, 110, 12, 0];
        ajoute($px[$i], $vert, $fin * (0.7 + 0.3 * sin(2 * M_PI * (2 * $t / $T) + $Y * 9)));
        // guirlande dorée en zigzag, qui s'allume de bas en haut
        $g = fract($hRel * 3 + 0.35 + 0.5 * $X / max(0.05, $demi) * 0.3);
        if (abs($g - 0.5) < 0.09 && $hRel < $guirl) {
            $px[$i] = $vert;
            ajoute($px[$i], DORE, $fin * (0.75 + 0.25 * sin(2 * M_PI * (6 * $t / $T) - $X * 20)));
        }
        // boules qui clignotent doucement
        if (hasard($l['i'], 95) < 0.16 && $t > 0.3 * $T) {
            $f = 2 + (int) (hasard($l['i'], 96) * 5);
            $on = 0.55 + 0.45 * sin(2 * M_PI * $f * $t / $T + 6 * hasard($l['i'], 97));
            $px[$i] = array_map(fn ($c) => $c * $on * $fin, $BOULES[(int) (hasard($l['i'], 98) * 5)]);
        }
    }
    // l'étoile au sommet, qui s'allume d'un flash puis pulse
    $te = $t - 0.33 * $T;
    if ($te > 0) {
        $k = (1.6 * exp(-$te / 0.3) + 0.8 + 0.2 * sin($t * 4)) * $fin;
        halo($px, $leds, false, 0.92, 0.5, 0.035, 0.04 / $large, BLANC_CHAUD, $k * 1.4);
        halo($px, $leds, false, 0.92, 0.5, 0.06, 0.07 / $large, [255, 170, 0, 60], $k * 0.9);
    }
    return $px;
}

/** Nuit étoilée traversée d'étoiles filantes. */
function fx_etoiles(array $leds, bool $enr, float $t, float $T, array &$st): array
{
    $px = vide(count($leds));
    cielEtoile($px, $leds, $t, $T, 0.18);
    for ($e = 0; $e < 5; $e++) {
        $k = 1 + (int) (hasard($e, 130) * 2);
        $u = fract($t / $T * $k + hasard($e, 131));
        if ($u > 0.22) {
            continue;
        }
        $p = $u / 0.22;
        [$dx, $dy] = [-0.78, -0.62];                            // vers le bas à gauche
        $x0 = 0.55 + 0.6 * hasard($e, 132 + (int) floor($t / $T * $k + hasard($e, 131)) % 3);
        $tx = $x0 + $dx * 1.4 * $p / $st['kx'];
        $ty = 1.05 + $dy * 1.4 * $p / $st['ky'];
        $col = [120, 90, 40, 220];                              // blanc chaud
        foreach ($leds as $i => $l) {
            $vx = ($l['a'] - $tx) * $st['kx'];
            $vy = ($l['h'] - $ty) * $st['ky'];
            $long = -($vx * $dx + $vy * $dy);                   // distance derrière la tête
            $perp = abs($vx * $dy - $vy * $dx);
            if ($long < -0.06 || $long > 0.4) {
                continue;
            }
            $b = $long < 0 ? exp(-($long / 0.04) ** 2) : (1 - $long / 0.4) ** 1.3;
            ajoute($px[$i], $long < 0.05 ? [120, 120, 120, 255] : $col, 1.6 * $b * exp(-($perp / 0.035) ** 2) * (1 - doux(($p - 0.8) / 0.2)));
        }
    }
    return $px;
}

/** Cascade d'or : des gouttes de lumière dorée ruissellent le long des fils. */
function fx_cascade(array $leds, bool $enr, float $t, float $T, array &$st): array
{
    $px = [];
    foreach ($leds as $i => $l) {
        $c = $l['c'];
        $p = [0.0, 0.0, 0.0, 0.0];
        for ($d = 0; $d < (hasard($c, 79) < 0.35 ? 2 : 1); $d++) {
            $k = 1 + (int) (hasard($c, 80 + $d) * 2);
            $u = fract($t / $T * $k + hasard($c, 82 + $d));
            $dh = $l['h'] - (1.15 - $u * 1.4);
            $b = $dh >= 0 ? exp(-$dh / 0.18) : exp(-($dh / 0.03) ** 2);
            ajoute($p, melange(BLANC_CHAUD, DORE, max(0.0, $dh) / 0.06), $b);
        }
        ajoute($p, [30, 15, 0, 0], exp(-$l['h'] / 0.08) * (0.7 + 0.3 * sin(2 * M_PI * (3 * $l['a'] + 2 * $t / $T))));
        $px[$i] = $p;
    }
    return $px;
}

/** Glaçons des années 2000 : gouttière blanche, gouttes bleu glacier, éclats. */
function fx_glacons(array $leds, bool $enr, float $t, float $T, array &$st): array
{
    $px = [];
    foreach ($leds as $i => $l) {
        $c = $l['c'];
        $p = [0.0, 3.0, 18.0, 0.0];
        if ($l['h'] > 0.93) {
            ajoute($p, [30, 50, 120, 200], 0.9);
        }
        $k = 2 + (int) (hasard($c, 140) * 3);
        $u = fract($t / $T * $k + hasard($c, 141));
        $long = 0.25 + 0.5 * hasard($c, 142);                   // longueur du glaçon
        if ($u < 0.5) {
            $tete = 0.95 - ($u / 0.5) * $long;
            $dh = $l['h'] - $tete;
            if ($dh >= 0 && $l['h'] < 0.95) {
                ajoute($p, [10, 60, 255, 60], exp(-$dh / 0.1));
            }
            ajoute($p, [40, 70, 160, 255], exp(-($dh / 0.03) ** 2));
        }
        if (hasard($l['i'], (int) floor($t * 5)) < 0.015) {
            ajoute($p, [80, 80, 80, 255], 1.0);                 // éclat stroboscopique
        }
        $px[$i] = $p;
    }
    return $px;
}

/** Rayures sucre d'orge en diagonale qui défilent. */
function fx_sucre(array $leds, bool $enr, float $t, float $T, array &$st): array
{
    $px = [];
    foreach ($leds as $i => $l) {
        $phase = 2.5 * ($l['a'] * $st['kx'] + $l['h'] * $st['ky']) - 2 * $t / $T;
        $k = max(-1.0, min(1.0, cos(2 * M_PI * $phase) * 2.5));
        $p = [0.0, 0.0, 0.0, 0.0];
        ajoute($p, [255, 0, 0, 0], (1 + $k) / 2 * 0.9);
        ajoute($p, [0, 0, 0, 240], (1 - $k) / 2 * (hasard($l['i'], (int) floor($t * 6)) < 0.04 ? 1.0 : 0.75));
        if (abs(fract($phase) - 0.25) < 0.035) {
            $p = [0, 160, 20, 0];                                // fin liseré vert
        }
        $px[$i] = $p;
    }
    return $px;
}

/** Spirale hypnotique arc-en-ciel. */
function fx_spirale(array $leds, bool $enr, float $t, float $T, array &$st): array
{
    $px = [];
    foreach ($leds as $i => $l) {
        $X = ($l['a'] - 0.5) * $st['kx'];
        $Y = ($l['h'] - 0.5) * $st['ky'];
        $r = sqrt($X * $X + $Y * $Y);
        $th = atan2($Y, $X) / (2 * M_PI);
        $px[$i] = hsv(2 * $th + 2.5 * $r - 2 * $t / $T, 1,
            0.5 + 0.5 * cos(2 * M_PI * (2 * $th + 4 * $r - 3 * $t / $T)));
    }
    return $px;
}

/** Ondes : des gouttes tombent dans un lac de lumière et font des ronds colorés. */
function fx_ondes(array $leds, bool $enr, float $t, float $T, array &$st): array
{
    $px = vide(count($leds), [0, 2, 12, 0]);
    for ($s = 0; $s < 5; $s++) {
        $k = 2 + (int) (hasard($s, 150) * 2);
        $n = (int) floor($t / $T * $k + hasard($s, 151));
        $age = fract($t / $T * $k + hasard($s, 151));
        $cx = 0.15 + 0.7 * hasard($s, 152 + $n % 3);
        $cy = 0.15 + 0.7 * hasard($s, 155 + $n % 3);
        $rayon = $age * 1.1;
        $teinte = hasard($s, 158 + $n % 3);
        foreach ($leds as $i => $l) {
            $X = ($l['a'] - $cx) * $st['kx'];
            $Y = ($l['h'] - $cy) * $st['ky'];
            $d = sqrt($X * $X + $Y * $Y);
            $b = exp(-(($d - $rayon) / 0.05) ** 2) * (1 - $age) ** 1.2;
            $b += exp(-($d / 0.05) ** 2) * exp(-$age * 12 * 1.0);   // impact de la goutte
            ajoute($px[$i], hsv($teinte + 0.15 * $age), $b);
        }
    }
    return $px;
}

/** Feu de cheminée : des langues d'un à deux fils de large, plus hautes au milieu, des braises et des étincelles. */
function fx_cheminee(array $leds, bool $enr, float $t, float $T, array &$st): array
{
    [$C, $R, $w] = [$st['C'], $st['R'], 2 * M_PI];
    $nb = max(3, (int) round($C * 0.5));
    $langues = [];
    for ($f = 0; $f < $nb; $f++) {
        $x = ($f + 0.5) / $nb * $C - 0.5 + hasard($f, 170) - 0.5;
        $haut = $R * (0.2 + 0.42 * hasard($f, 171)) * (0.5 + 0.5 * sin(M_PI * max(0, min(1, ($x + 0.5) / $C))));
        $haut *= 1 + 0.22 * sin($w * ((9 + (int) (hasard($f, 172) * 7)) * $t / $T + hasard($f, 173)))
            + 0.16 * sin($w * ((20 + (int) (hasard($f, 174) * 14)) * $t / $T + hasard($f, 175)));
        $langues[] = [$x, max(1.5, $haut), 0.7 + 0.5 * hasard($f, 176), 7 + (int) (hasard($f, 177) * 6), hasard($f, 178)];
    }
    static $PAL = [[0, 0, 0, 0], [70, 0, 0, 0], [200, 15, 0, 0], [255, 70, 0, 0], [255, 150, 5, 20], [255, 190, 60, 150]];
    $px = [];
    foreach ($leds as $i => $l) {
        [$y, $v] = [$R - 1 - $l['r'], 0.0];
        foreach ($langues as [$fx, $haut, $large, $k, $ph]) {
            $z = $y / $haut;
            if ($z >= 1) {
                continue;
            }
            $x = $l['c'] - $fx - 0.9 * $z * sin($w * ($k * $t / $T - 0.6 * $z + $ph));   // la pointe ondule
            $v = max($v, (1 - $z) ** 0.7 * exp(-($x / ($large * (1 - 0.5 * $z))) ** 2));
        }
        $v *= 0.85 + 0.15 * hasard($l['i'], (int) floor($t * 10), 179);
        if ($y < 1) {
            $v = max($v, 0.4 + 0.25 * hasard($l['c'], (int) floor($t * 4), 180));       // braises
        }
        $v *= 5;
        $k = (int) min(4.999, $v);
        $px[$i] = melange($PAL[$k], $PAL[$k + 1], $v - $k);
    }
    for ($e = 0; $e < max(3, intdiv($C, 3)); $e++) {                                     // étincelles
        $ph = $t / $T * (3 + (int) (hasard($e, 181) * 4)) + hasard($e, 182);
        $u = fract($ph) / 0.45;
        if ($u >= 1) {
            continue;
        }
        $x = $C * (0.2 + 0.6 * hasard($e, (int) floor($ph) % 3, 183)) + sin($u * 5 + $e);
        $y = $R * (0.3 + 0.6 * $u);
        foreach ($leds as $i => $l) {
            if (abs($l['c'] - $x) < 0.5 && abs($R - 1 - $l['r'] - $y) < 0.5) {
                ajoute($px[$i], [255, 90, 0, 10], 1 - $u);
            }
        }
    }
    return $px;
}

/** Pluie de code façon Matrix, en vert sapin et or. */
function fx_matrix(array $leds, bool $enr, float $t, float $T, array &$st): array
{
    $px = [];
    foreach ($leds as $i => $l) {
        $c = $l['c'];
        $or = hasard($c, 160) < 0.2;
        $p = [0.0, 0.0, 0.0, 0.0];
        for ($d = 0; $d < 2; $d++) {
            $k = 2 + (int) (hasard($c, 161 + $d) * 3);
            $u = fract($t / $T * $k + hasard($c, 163 + $d));
            $dh = $l['h'] - (1.1 - $u * 1.5);
            if ($dh < -0.03) {
                continue;
            }
            $glyphe = 0.55 + 0.45 * hasard($l['i'], (int) floor($t * 8) + $d * 1000);
            ajoute($p, $or ? DORE : [0, 255, 40, 0], exp(-max(0.0, $dh) / 0.14) * $glyphe);
            ajoute($p, [40, 80, 40, 230], exp(-($dh / 0.025) ** 2));   // tête blanche
        }
        $px[$i] = $p;
    }
    return $px;
}

// ================================================================ calcul d'un film

/** Fond permanent (revue design : pas de noir complet dans un salon). */
const FONDS = [
    'scanner' => [34, 16, 0, 8], 'or' => [34, 18, 0, 8], 'prisme' => [5, 5, 14, 8],
    'comete'  => [3, 4, 16, 6],  'feu' => [4, 3, 12, 0],
];
/** Plafond de luminosité des effets plein champ (revue design). */
const PLAFONDS = ['spirale' => 0.6, 'sucre' => 0.6, 'plasma' => 0.6, 'annees80' => 0.75, 'arcenciel' => 0.8];

/** Calcule le film complet d'un effet (toutes les images bout à bout). */
function film(string $nom, float $duree, int $fps, bool $prechauffe, array $leds, bool $enr,
              bool $rgbw, float $lum, array $ctx = []): array
{
    $nbImg = max(1, (int) round($duree * $fps));
    $st = $ctx + ['dt' => 1 / $fps, 'C' => 20, 'R' => 20];
    $st += ($st['type'] ?? 'sapin') === 'rideau' ? proportions($st['C'], $st['R']) : ['kx' => 1.25, 'ky' => 1.0];
    $fn = $nom === 'annees80' ? 'fx_retro' : "fx_$nom";
    $fond = FONDS[$nom] ?? [0, 0, 0, 0];
    $lum *= PLAFONDS[$nom] ?? 1.0;
    $bin = '';
    for ($pass = $prechauffe ? 0 : 1; $pass < 2; $pass++) {
        for ($f = 0; $f < $nbImg; $f++) {
            $px = $fn($leds, $enr, $f / $fps, $duree, $st);
            if ($pass === 0) {
                continue;
            }
            foreach ($px as [$r, $g, $b, $w]) {
                [$r, $g, $b, $w] = [max($r, $fond[0]), max($g, $fond[1]), max($b, $fond[2]), max($w, $fond[3])];
                if (!$rgbw) {
                    [$r, $g, $b, $w] = [$r + $w, $g + $w * 0.85, $b + $w * 0.6, 0];
                }
                $v = array_map(fn ($c) => chr((int) min(255, max(0, round($c * $lum)))), [$w, $r, $g, $b]);
                $bin .= $rgbw ? implode('', $v) : $v[1] . $v[2] . $v[3];
            }
        }
    }
    return [$bin, $nbImg, $fps];
}

// ================================================================ API Twinkly

final class Twinkly
{
    private ?string $token = null;

    public function __construct(private string $ip) {}

    public function call(string $method, string $path, ?array $json = null, ?string $binaire = null): array
    {
        for ($essai = 1; ; $essai++) {
            try {
                return $this->brut($method, $path, $json, $binaire);
            } catch (RuntimeException $e) {
                // session perdue (l'appli ou un autre programme s'est connecté) : on se reconnecte
                if ($essai >= 4 || stripos($e->getMessage(), 'token') === false) {
                    throw $e;
                }
                $this->login();
            }
        }
    }

    private function brut(string $method, string $path, ?array $json, ?string $binaire): array
    {
        $headers = [];
        $body = '';
        if ($json !== null) {
            $headers[] = 'Content-Type: application/json';
            $body = json_encode($json);
        } elseif ($binaire !== null) {
            $headers[] = 'Content-Type: application/octet-stream';
            $body = $binaire;
        }
        if ($this->token) {
            $headers[] = 'X-Auth-Token: ' . $this->token;
        }
        $ctx = stream_context_create(['http' => [
            'method' => $method, 'header' => implode("\r\n", $headers),
            'content' => $body, 'ignore_errors' => true, 'timeout' => 30,
        ]]);
        $res = @file_get_contents("http://{$this->ip}/xled/v1/$path", false, $ctx);
        if ($res === false) {
            throw new RuntimeException("Pas de réponse de {$this->ip} ($path)");
        }
        $data = json_decode($res, true);
        if (!is_array($data) || ($data['code'] ?? 0) !== 1000) {
            throw new RuntimeException("Erreur sur $path : $res");
        }
        return $data;
    }

    /** Ouvre une session ; recommence depuis le début si le contrôleur refuse ou ne répond pas. */
    public function login(): void
    {
        for ($essai = 1; ; $essai++) {
            try {
                $this->token = null;
                $r = $this->brut('POST', 'login', ['challenge' => base64_encode(random_bytes(32))], null);
                $this->token = $r['authentication_token'];
                $this->brut('POST', 'verify', ['challenge-response' => $r['challenge-response'] ?? ''], null);
                return;
            } catch (RuntimeException $e) {
                if ($essai >= 6) {
                    throw $e;
                }
                sleep(min($essai, 3));   // on laisse souffler le contrôleur
            }
        }
    }
}

function uuid4(): string
{
    $b = random_bytes(16);
    $b[6] = chr((ord($b[6]) & 0x0f) | 0x40);
    $b[8] = chr((ord($b[8]) & 0x3f) | 0x80);
    return vsprintf('%s%s-%s-%s-%s-%s%s%s', str_split(bin2hex($b), 4));
}

/** Crée le film sur le contrôleur (méthode validée sur firmware 2.11). Retourne le film tel que listé. */
function envoyer(Twinkly $tw, string $nom, string $bin, int $nbLed, int $nbImg, int $fps, bool $rgbw): array
{
    $tw->call('POST', 'led/mode', ['mode' => 'color']);
    $uid = uuid4();
    $tw->call('POST', 'movies/new', [
        'name' => $nom, 'unique_id' => $uid,
        'descriptor_type' => $rgbw ? 'rgbw_raw' : 'rgb_raw',
        'leds_per_frame' => $nbLed, 'frames_number' => $nbImg, 'fps' => $fps,
    ]);
    $tw->call('POST', 'movies/full', null, $bin);
    $films = $tw->call('GET', 'movies')['movies'] ?? [];
    $norm = fn ($s) => strtolower(str_replace('-', '', (string) $s));
    $film = null;
    foreach ($films as $m) {
        if ($norm($m['unique_id'] ?? '') === $norm($uid)) {
            $film = $m;
        }
    }
    if ($film === null) { // à défaut, le dernier ajouté
        usort($films, fn ($x, $y) => $y['id'] <=> $x['id']);
        $film = $films[0] ?? throw new RuntimeException('Film envoyé mais introuvable.');
    }
    return $film;
}

function jouer(Twinkly $tw, int $id): void
{
    try {
        $tw->call('POST', 'movies/current', ['id' => $id]);
    } catch (RuntimeException) {
        $tw->call('POST', 'led/movies/current', ['id' => $id]);
    }
    $tw->call('POST', 'led/mode', ['mode' => 'movie']);
}

// ================================================================ appareils

const IP_SAPIN  = '192.168.0.30';
const IP_RIDEAU = '192.168.0.164';

/** Effets du rideau : nom => [durée de la boucle (s), images/s, préchauffage] */
const RIDEAU = [
    // magie de Noël
    'texte'      => [30.0, 15, false],
    'flocon'     => [16.0, 20, false],
    'traineau'   => [20.0, 20, false],
    'dessin'     => [24.0, 15, false],
    'etoiles'    => [16.0, 20, false],
    'cascade'    => [12.0, 20, false],
    'sucre'      => [8.0, 20, false],
    'neige'      => [32.0, 15, false],
    'feu'        => [16.0, 20, false],
    // doux
    'americain'  => [20.0, 15, false],
    'cheminee'   => [12.0, 15, false],
    'aurore'     => [30.0, 12, false],
    'bougie'     => [12.0, 15, false],
    // waouh multicolore
    'spirale'    => [10.0, 20, false],
    'ondes'      => [12.0, 20, false],
    'plasma'     => [20.0, 12, false],
    'disco'      => [8.0, 20, false],
    'confettis'  => [12.0, 20, false],
    'matrix'     => [12.0, 15, false],
    // voyage dans le temps
    'annees70'   => [20.0, 15, false],
    'annees80'   => [49.2, 12, true],
    'annees90'   => [12.0, 20, false],
    'glacons'    => [16.0, 20, false],
];

/** Mode accordé : effet du sapin => effet du rideau qui l'accompagne (même durée, même thème). */
const ACCORDS = [
    'annees70'   => 'annees70',
    'annees80'   => 'annees80',
    'annees90'   => 'annees90',
    'annees2000' => 'glacons',
    'scanner'    => 'dessin',    // la guirlande dorée monte avec le scanner
    'neige'      => 'neige',
    'or'         => 'cascade',
    'ruban'      => 'sucre',
    'feu'        => 'feu',
    'comete'     => 'etoiles',
    'americain'  => 'texte',     // sapin calme en blanc chaud, le message brille
    'bougie'     => 'cheminee',
    'aurore'     => 'aurore',
    'arcenciel'  => 'spirale',
    'prisme'     => 'ondes',
    'confettis'  => 'confettis',
    'plasma'     => 'ondes',     // évite deux plein champ saturés qui se battent
    'disco'      => 'disco',
];

const CATEGORIES = [
    'sapin' => [
        'Voyage dans le temps' => ['annees70', 'annees80', 'annees90', 'annees2000'],
        'Magie de Noël'        => ['scanner', 'neige', 'or', 'ruban', 'feu', 'comete'],
        'Doux'                 => ['americain', 'bougie', 'aurore'],
        'Waouh multicolore'    => ['arcenciel', 'prisme', 'confettis', 'plasma', 'disco'],
    ],
    'rideau' => [
        'Magie de Noël'        => ['texte', 'flocon', 'traineau', 'dessin', 'etoiles', 'cascade', 'sucre', 'neige', 'feu'],
        'Doux'                 => ['americain', 'cheminee', 'aurore', 'bougie'],
        'Waouh multicolore'    => ['spirale', 'ondes', 'plasma', 'disco', 'confettis', 'matrix'],
        'Voyage dans le temps' => ['annees70', 'annees80', 'annees90', 'glacons'],
    ],
];

const R_GROUPES = [
    'noel'   => ['texte', 'flocon', 'traineau', 'dessin', 'etoiles', 'cascade', 'neige'],
    'waouh'  => ['spirale', 'ondes', 'plasma', 'disco', 'confettis', 'feu', 'matrix'],
    'doux'   => ['americain', 'cheminee', 'aurore', 'bougie', 'neige'],
    'voyage' => ['annees70', 'annees80', 'annees90', 'glacons'],
];

const DESCRIPTIONS = [
    'annees70'   => 'grosses ampoules C9 en verre coloré, clignoteurs à bilame',
    'annees80'   => 'le boîtier 8 fonctions des guirlandes à filament',
    'annees90'   => 'la fibre optique et sa roue de couleurs',
    'annees2000' => 'premières LED bleu et blanc froid, strobos, stalactites',
    'scanner'    => "anneau d'or qui monte, l'étoile éclate en paillettes",
    'neige'      => 'flocons qui tombent, tiennent en bas, puis fondent',
    'or'         => "le sapin se remplit d'or liquide, puis se vide",
    'ruban'      => "spirale sucre d'orge rouge et blanche qui tourne",
    'feu'        => "feu d'artifice : fusées, gerbes, bouquet final",
    'comete'     => "une comète s'enroule et allume l'étoile",
    'americain'  => 'blanc chaud, respire doucement et scintille un peu',
    'bougie'     => 'chaque LED devient une flamme de bougie',
    'aurore'     => 'aurore boréale sous un ciel étoilé',
    'arcenciel'  => 'vortex arc-en-ciel qui tourne et se tord',
    'prisme'     => 'un faisceau blanc se décompose en arc-en-ciel',
    'confettis'  => 'canons à confettis qui voltigent',
    'plasma'     => 'plasma psychédélique façon démo des années 90',
    'disco'      => 'boule à facettes, spots colorés qui tournent',
    // rideau
    'texte'      => 'JOYEUX NOEL (ou ton texte) défile sous la neige',
    'flocon'     => 'flocon géant à six branches qui naît et tourne',
    'traineau'   => "le traîneau du Père Noël traverse le ciel, poussière d'or",
    'dessin'     => "un sapin se dessine : guirlande, boules, l'étoile s'allume",
    'etoiles'    => "nuit étoilée traversée d'étoiles filantes",
    'cascade'    => "des gouttes d'or ruissellent le long des fils",
    'sucre'      => "rayures sucre d'orge en diagonale qui défilent",
    'cheminee'   => 'un feu de cheminée qui crépite',
    'spirale'    => 'spirale hypnotique arc-en-ciel',
    'ondes'      => 'des gouttes font des ronds de lumière colorés',
    'matrix'     => "pluie de code façon Matrix, vert sapin et or",
    'glacons'    => 'glaçons des années 2000 : gouttes bleu glacier, éclats',
];

const DESC_GROUPES = [
    'sapin' => [
        'voyage' => 'les années 70, 80, 90 et 2000 à la suite',
        'noel'   => 'scanner, neige, or, ruban, feu, comète, américain',
        'doux'   => 'américain, bougie, aurore, neige, or',
        'waouh'  => 'arc-en-ciel, prisme, confettis, plasma, disco, feu, comète',
    ],
    'rideau' => [
        'noel'   => 'texte, flocon, traîneau, sapin dessiné, étoiles, cascade, neige',
        'waouh'  => 'spirale, ondes, plasma, disco, confettis, feu, matrix',
        'doux'   => 'américain, cheminée, aurore, bougie, neige',
        'voyage' => 'années 70, 80, 90 et les glaçons des années 2000',
    ],
];

final class Appareil
{
    public ?Twinkly $tw = null;
    public array $leds = [];
    public bool $enr = false;
    public bool $rgbw = true;
    public int $nbLed = 0;
    public array $ctx = [];

    public function __construct(public string $type, public string $ip) {}

    public function catalogue(): array
    {
        return $this->type === 'sapin' ? EFFETS : RIDEAU;
    }

    public function groupes(): array
    {
        return $this->type === 'sapin' ? GROUPES : R_GROUPES;
    }
}

/** Grappes de valeurs proches (colonnes ou rangées du rideau). */
function grappes(array $v): array
{
    sort($v);
    $centres = [];
    $grp = [$v[0]];
    for ($k = 1; $k < count($v); $k++) {
        if ($v[$k] - $v[$k - 1] > 0.02) {
            $centres[] = array_sum($grp) / count($grp);
            $grp = [];
        }
        $grp[] = $v[$k];
    }
    $centres[] = array_sum($grp) / count($grp);
    return $centres;
}

function proche(array $centres, float $v): int
{
    $best = 0;
    foreach ($centres as $k => $c) {
        if (abs($c - $v) < abs($centres[$best] - $v)) {
            $best = $k;
        }
    }
    return $best;
}

/** Corrélation entre le rang et la valeur, de -1 à 1. */
function pente(array $v): float
{
    $n = count($v);
    [$mx, $my] = [($n - 1) / 2, array_sum($v) / $n];
    $xx = $yy = $xy = 0.0;
    foreach (array_values($v) as $i => $y) {
        $xx += ($i - $mx) ** 2;
        $yy += ($y - $my) ** 2;
        $xy += ($i - $mx) * ($y - $my);
    }
    return $xx * $yy < 1e-12 ? 0.0 : $xy / sqrt($xx * $yy);
}

/** Relevé irrégulier : retrouve les fils par l'ordre du câblage, puis remet tout d'équerre. */
function parFils(array &$leds): ?array
{
    [$n, $mieux, $R] = [count($leds), 0.55, 0];
    for ($r = 5; $r <= intdiv($n, 2); $r++) {
        if ($n % $r) {
            continue;
        }
        $note = 0.0;
        foreach (array_chunk($leds, $r) as $f) {
            [$h, $a] = [array_column($f, 'h'), array_column($f, 'a')];
            $note += (abs(pente($h)) * (max($h) - min($h)) - 0.5 * (max($a) - min($a))) * $r / $n;
        }
        if ($note > $mieux) {
            [$mieux, $R] = [$note, $r];
        }
    }
    if (!$R) {
        return null;
    }
    $C = intdiv($n, $R);
    $fils = array_chunk($leds, $R);
    $milieu = array_map(fn ($f) => array_sum(array_column($f, 'a')) / $R, $fils);
    $s = pente($milieu);
    if (abs($s) > 0.9) {
        $ordre = $s > 0 ? range(0, $C - 1) : range($C - 1, 0);
    } else {
        asort($milieu);
        $ordre = array_flip(array_keys($milieu));
    }
    foreach ($fils as $k => $f) {
        $monte = pente(array_column($f, 'h')) > 0;
        for ($i = 0; $i < $R; $i++) {
            $r = $monte ? $R - 1 - $i : $i;
            $leds[$k * $R + $i] = array_merge($leds[$k * $R + $i],
                ['c' => $ordre[$k], 'r' => $r, 'a' => $ordre[$k] / ($C - 1), 'h' => 1 - $r / ($R - 1)]);
        }
    }
    return [$C, $R];
}

/** Ajoute à chaque LED sa colonne (c, 0 = gauche) et sa rangée (r, 0 = haut). */
function grille(array &$leds, bool $miroir): array
{
    $cols = grappes(array_column($leds, 'a'));
    $rows = grappes(array_column($leds, 'h'));
    if (count($cols) * count($rows) !== count($leds) && ($g = parFils($leds))) {
        if ($miroir) {
            foreach ($leds as &$l) {
                [$l['c'], $l['a']] = [$g[0] - 1 - $l['c'], 1 - $l['a']];
            }
            unset($l);
        }
        return $g;
    }
    if (count($cols) > 60 || count($rows) > 60 || count($cols) < 2 || count($rows) < 2) {
        $C = (int) max(2, round(sqrt(count($leds))));
        $R = (int) max(2, ceil(count($leds) / $C));
        $cols = array_map(fn ($k) => $k / ($C - 1), range(0, $C - 1));
        $rows = array_map(fn ($k) => $k / ($R - 1), range(0, $R - 1));
    }
    [$C, $R] = [count($cols), count($rows)];
    foreach ($leds as &$l) {
        $l['c'] = proche($cols, $l['a']);
        $l['r'] = $R - 1 - proche($rows, $l['h']);
        if ($miroir) {
            $l['c'] = $C - 1 - $l['c'];
            $l['a'] = 1 - $l['a'];
        }
    }
    unset($l);
    return [$C, $R];
}

/** Rideau simulé pour --dry-run : 20 fils de 20 LED, câblés en serpentin. */
function rideauSimule(int $C = 20, int $R = 20): array
{
    $c = [];
    for ($i = 0; $i < $C * $R; $i++) {
        $col = intdiv($i, $R);
        $k = $i % $R;
        $row = $col % 2 ? $R - 1 - $k : $k;
        $c[] = ['x' => $col / ($C - 1), 'y' => 1 - $row / ($R - 1), 'z' => 0];
    }
    return $c;
}

function connecter(string $type, string $ip, array $opts, bool $dryRun): Appareil
{
    $app = new Appareil($type, $ip);
    if ($dryRun) {
        $coords = $type === 'sapin' ? sapinSimule(250) : rideauSimule();
        $source = $type === 'sapin' ? '3d' : '2d';
        $app->nbLed = count($coords);
    } else {
        echo "Connexion au $type ($ip)…\n";
        $app->tw = new Twinkly($ip);
        $g = $app->tw->call('GET', 'gestalt');
        $app->nbLed = (int) $g['number_of_led'];
        $app->rgbw = ($g['led_profile'] ?? 'RGB') === 'RGBW';
        $app->tw->login();
        $lay = $app->tw->call('GET', 'led/layout/full');
        $coords = $lay['coordinates'] ?? [];
        $source = strtolower((string) ($lay['source'] ?? 'linear'));
        if (count($coords) !== $app->nbLed) {
            $source = 'linear';
        }
        if ($type === 'rideau') {
            if ($source === 'linear') {
                echo "  Pas de mapping : je suppose 20 fils câblés en serpentin.\n";
                $coords = rideauSimule(20, (int) max(2, ceil($app->nbLed / 20)));
                $coords = array_slice($coords, 0, $app->nbLed);
            }
            $source = '2d';
        } elseif ($source === 'linear') {
            echo "  Pas de mapping 3D : les effets supposent une spirale du pied vers la cime.\n";
            $coords = array_fill(0, $app->nbLed, ['x' => 0, 'y' => 0, 'z' => 0]);
        }
    }
    [$app->leds, $app->enr] = positions($coords, $source, isset($opts[$type === 'sapin' ? 'inverser' : 'inverser-rideau']));
    if ($type === 'rideau') {
        $app->enr = false;
        [$C, $R] = grille($app->leds, isset($opts['miroir-rideau']));
    } else {
        foreach ($app->leds as &$l) {
            [$l['c'], $l['r']] = [0, 0];
        }
        unset($l);
        [$C, $R] = [20, 20];
    }
    $app->ctx = ['type' => $type, 'C' => $C, 'R' => $R, 'texte' => is_string($opts['texte'] ?? null) ? $opts['texte'] : 'JOYEUX NOEL'];
    return $app;
}

// ================================================================ chargement

function effacer(Appareil $app): void
{
    $app->tw->call('POST', 'led/mode', ['mode' => 'color']);
    try {
        $app->tw->call('DELETE', 'playlist');
    } catch (RuntimeException) {
    }
    $app->tw->call('DELETE', 'movies');
    echo "  [$app->type] effets déjà chargés effacés.\n";
}

/**
 * Calcule et envoie une liste d'effets. $items = [[nom, durée imposée ou null], ...].
 * Retourne [[film, durée dans la playlist], ...] sans rien lancer.
 */
function charger(Appareil $app, array $items, float $lum, int $parEffet): array
{
    $charges = [];
    foreach ($items as $pos => [$nom, $Timpose]) {
        try {
            [$duree, $fps, $pre] = $app->catalogue()[$nom];
            if ($nom === 'texte' && $Timpose === null) { // vitesse de lecture confortable
                $duree = max($duree, (largeurTexte(texteNormalise($app->ctx['texte'])) + $app->ctx['C']) / VITESSE_TEXTE);
            }
            $duree = $Timpose ?? $duree;
            $etat = $app->tw->call('GET', 'movies');
            if (count($etat['movies'] ?? []) >= 16) {
                echo "  [$app->type] $nom : déjà 16 effets dans le $app->type, ignoré (choisis « effacer »).\n";
                continue;
            }
            $dispo = (int) ($etat['available_frames'] ?? PHP_INT_MAX);
            if ($duree * $fps > $dispo) {
                $fps = (int) floor($dispo / $duree);
                if ($fps < 6) {
                    echo "  [$app->type] $nom : plus assez de mémoire, ignoré (choisis « effacer »).\n";
                    continue;
                }
            }
            echo "  [$app->type] $nom : calcul…";
            [$bin, $nbImg, $fps] = film($nom, $duree, $fps, $pre, $app->leds, $app->enr, $app->rgbw, $lum, $app->ctx);
            echo ' envoi…';
            for ($essai = 1; ; $essai++) {
                try {
                    $film = envoyer($app->tw, ucfirst($nom), $bin, $app->nbLed, $nbImg, $fps, $app->rgbw);
                    break;
                } catch (RuntimeException $e) {
                    if ($essai >= 3) {
                        throw $e;
                    }
                    echo ' coupure, je recommence…';
                    sleep(2);
                    $app->tw->login();
                }
            }
            $charges[$pos] = [$film, (int) round(max($duree, ceil($parEffet / $duree) * $duree))];
            printf(" ok (%d i/s, %d Ko)\n", $fps, strlen($bin) / 1024);
        } catch (RuntimeException $e) {
            echo "\n  [$app->type] $nom : raté, je continue sans lui (" . $e->getMessage() . ")\n";
        }
    }
    return $charges;
}

/** Efface si demandé, charge chaque appareil, puis lance tout ce qui est arrivé à bon port. */
function executer(array $apps, array $plan, array $regl, int $duree, bool $accordes): void
{
    $charges = [];
    foreach ($plan as $type => $items) {
        $charges[$type] = [];
        try {
            $apps[$type]->tw->login();   // session neuve : l'autre appareil a pu prendre du temps
            if ($regl[$type][0]) {
                effacer($apps[$type]);
            }
            $charges[$type] = charger($apps[$type], $items, $regl[$type][1], $duree);
        } catch (RuntimeException $e) {
            echo "  [$type] problème : " . $e->getMessage() . "\n";
        }
    }
    if ($accordes) {   // on ne garde que les paires complètes, pour rester synchrones
        $paires = array_intersect_key($charges['sapin'], $charges['rideau']);
        if ($paires && (count($paires) < count($charges['sapin']) || count($paires) < count($charges['rideau']))) {
            echo "  Un effet manque d'un côté : je joue seulement les paires complètes.\n";
            $charges = array_map(fn ($ch) => array_intersect_key($ch, $paires), $charges);
        }
    }
    $rates = 0;
    foreach ($charges as $type => $ch) {
        try {
            lancer($apps[$type], array_values($ch));
        } catch (RuntimeException $e) {
            echo "  [$type] lancement raté : " . $e->getMessage() . "\n";
        }
        $rates += $ch ? 0 : 1;
    }
    echo $rates ? "Terminé, mais tout n'est pas passé : relance en choisissant « effacer ».\n" : "Joyeux Noël !\n";
}

/** Lance ce qui a été chargé : un effet seul, ou une playlist. */
function lancer(Appareil $app, array $charges): void
{
    if (!$charges) {
        echo "  [$app->type] rien à lancer.\n";
        return;
    }
    if (count($charges) > 1) {
        try {
            $app->tw->call('DELETE', 'playlist');
        } catch (RuntimeException) {
        }
        $app->tw->call('POST', 'playlist', ['entries' => array_map(
            fn ($c) => ['unique_id' => $c[0]['unique_id'], 'duration' => $c[1]], $charges)]);
        $app->tw->call('POST', 'led/mode', ['mode' => 'playlist']);
        echo "  [$app->type] playlist de " . count($charges) . " effets lancée.\n";
    } else {
        jouer($app->tw, (int) $charges[0][0]['id']);
        echo "  [$app->type] effet lancé.\n";
    }
}

function resoudre(Appareil $app, string $mode): array
{
    $mode = ALIAS[$mode] ?? $mode;
    return match (true) {
        $mode === 'tous'                  => array_slice(array_keys($app->catalogue()), 0, 16),
        isset($app->groupes()[$mode])     => $app->groupes()[$mode],
        isset($app->catalogue()[$mode])   => [$mode],
        default => throw new InvalidArgumentException("« $mode » n'existe pas pour le $app->type."),
    };
}

// ================================================================ menu interactif

function demander(string $question, string $defaut = ''): string
{
    echo $question . ($defaut !== '' ? " [$defaut]" : '') . ' : ';
    $r = fgets(STDIN);
    $r = $r === false ? '' : trim($r);
    return $r === '' ? $defaut : $r;
}

function oui(string $question, bool $defaut = false): bool
{
    $r = strtolower(demander($question . ($defaut ? ' (O/n)' : ' (o/N)')));
    return $r === '' ? $defaut : in_array($r[0], ['o', 'y'], true);
}

/** Affiche le catalogue d'un appareil et retourne la liste choisie (null = retour). */
function choisir(Appareil $app): ?array
{
    $films = array_column($app->tw->call('GET', 'movies')['movies'] ?? [], 'name');
    $Nom = ucfirst($app->type);
    echo "\n=============== " . strtoupper($app->type) . " ===============\n";
    echo count($films)
        ? "$Nom : " . count($films) . ' effet(s) déjà chargé(s) : ' . implode(', ', $films) . "\n"
        : "$Nom : aucun effet chargé par ce script.\n";
    $choix = [];
    $n = 1;
    echo "\n── Playlists (enchaînent plusieurs effets) ──\n";
    foreach ($app->groupes() as $g => $liste) {
        printf("  %2d. %-11s %s\n", $n, $g, DESC_GROUPES[$app->type][$g]);
        $choix[$n++] = $liste;
    }
    foreach (CATEGORIES[$app->type] as $cat => $effets) {
        echo "\n── $cat ──\n";
        foreach ($effets as $e) {
            printf("  %2d. %-11s %s\n", $n, $e, DESCRIPTIONS[$e]);
            $choix[$n++] = [$e];
        }
    }
    echo "\nUn numéro, ou plusieurs séparés par des virgules pour composer ta playlist. 0 pour revenir.\n";
    while (true) {
        $r = demander("Effet(s) pour le $app->type");
        if ($r === '0') {
            return null;
        }
        if ($r === '') {
            continue;
        }
        $liste = [];
        foreach (preg_split('/[\s,;]+/', $r) as $num) {
            if (!preg_match('/^\d+$/', $num) || !isset($choix[(int) $num])) {
                $liste = null;
                break;
            }
            $liste = array_merge($liste, $choix[(int) $num]);
        }
        if ($liste) {
            break;
        }
        echo "Je n'ai pas compris, tape un ou plusieurs numéros de la liste.\n";
    }
    $liste = array_values(array_unique($liste));
    if (count($liste) > 16) {
        $liste = array_slice($liste, 0, 16);
        echo "16 effets au maximum par appareil : j'ai gardé les 16 premiers.\n";
    }
    return $liste;
}

/** Questions propres à un appareil : effacer ? luminosité ? */
function reglages(Appareil $app, array $items): array
{
    $etat = $app->tw->call('GET', 'movies');
    $films = count($etat['movies'] ?? []);
    $besoin = 0;
    foreach ($items as [$nom, $T]) {
        [$d, $fps] = $app->catalogue()[$nom];
        $besoin += ($T ?? $d) * $fps;
    }
    $plein = $films + count($items) > 16 || $besoin > (int) ($etat['available_frames'] ?? PHP_INT_MAX);
    $effacer = $films > 0 && oui("Effacer d'abord les $films effet(s) déjà dans le $app->type ?"
        . ($plein ? ' (conseillé, sinon il manquera de place)' : ''), $plein);
    $lum = max(5, min(100, (int) demander("Luminosité du $app->type en %", '90'))) / 100;
    return [$effacer, $lum];
}

function demanderTexte(Appareil $rideau, array $liste): void
{
    if (in_array('texte', $liste, true)) {
        $rideau->ctx['texte'] = demander('Texte à faire défiler sur le rideau', $rideau->ctx['texte']);
    }
}

// ================================================================ main

$opts = [];
$pos = [];
foreach (array_slice($argv, 1) as $a) {
    if (str_starts_with($a, '--')) {
        [$k, $v] = array_pad(explode('=', substr($a, 2), 2), 2, true);
        $opts[$k] = $v;
    } else {
        $pos[] = $a;
    }
}
$dryRun = isset($opts['dry-run']);
$lum = (float) ($opts['luminosite'] ?? 0.9);
$parEffet = (int) ($opts['duree'] ?? 45);

try {
    // ---------- mode commande directe
    if (isset($pos[1])) {
        $cible = $pos[0];
        $mode = $pos[1];
        $cible = match (true) {
            $cible === IP_RIDEAU               => 'rideau',
            $cible === '-' || $cible === IP_SAPIN || filter_var($cible, FILTER_VALIDATE_IP) => 'sapin',
            default                            => $cible,
        };
        if (!in_array($cible, ['sapin', 'rideau', 'accordes'], true)) {
            throw new InvalidArgumentException("Cible inconnue : $cible (sapin, rideau ou accordes)");
        }
        $types = $cible === 'accordes' ? ['sapin', 'rideau'] : [$cible];
        $apps = [];
        foreach ($types as $type) {
            $ip = $type === 'sapin'
                ? (filter_var($pos[0], FILTER_VALIDATE_IP) && $pos[0] !== IP_RIDEAU ? $pos[0] : ($opts['ip-sapin'] ?? IP_SAPIN))
                : ($opts['ip-rideau'] ?? IP_RIDEAU);
            $apps[$type] = connecter($type, $ip, $opts, $dryRun);
        }
        if ($mode === 'layout') {
            foreach ($apps as $app) {
                printf("%s : %d LED, grille %dx%d. LED n°1 : hauteur %.2f, colonne %d\n", ucfirst($app->type),
                    count($app->leds), $app->ctx['C'], $app->ctx['R'], $app->leds[0]['h'], $app->leds[0]['c']);
            }
            exit(0);
        }
        $listeS = resoudre($apps[$types[0]], $mode);
        $plan = [];
        if ($cible === 'accordes') {
            $plan['sapin'] = array_map(fn ($n) => [$n, null], $listeS);
            $plan['rideau'] = array_map(fn ($n) => [ACCORDS[$n], EFFETS[$n][0]], $listeS);
        } else {
            $plan[$cible] = array_map(fn ($n) => [$n, null], $listeS);
        }
        if ($dryRun) {
            foreach ($plan as $type => $items) {
                $app = $apps[$type];
                foreach ($items as [$nom, $T]) {
                    [$duree, $fps, $pre] = $app->catalogue()[$nom];
                    [$bin, $nbImg, $fps] = film($nom, $T ?? $duree, $fps, $pre, $app->leds, $app->enr, $app->rgbw, $lum, $app->ctx);
                    file_put_contents("$type-$nom.bin", $bin);
                    printf("%-7s %-10s %4d images à %2d i/s, %4d Ko -> %s-%s.bin\n", $type, $nom, $nbImg, $fps, strlen($bin) / 1024, $type, $nom);
                }
            }
            exit(0);
        }
        $regl = array_map(fn () => [isset($opts['remplacer']), $lum], $plan);
        executer($apps, $plan, $regl, $parEffet, $cible === 'accordes');
        exit(0);
    }

    // ---------- menu interactif
    $apps = [];
    $obtenir = function (string $type) use (&$apps, $opts): Appareil {
        return $apps[$type] ??= connecter($type, $type === 'sapin' ? ($opts['ip-sapin'] ?? IP_SAPIN) : ($opts['ip-rideau'] ?? IP_RIDEAU), $opts, false);
    };
    do {
        echo "\n=============== NOËL MAGIQUE ===============\n";
        echo "  1. Le sapin seul\n";
        echo "  2. Le rideau seul\n";
        echo "  3. Les deux, accordés : le rideau suit le thème du sapin\n";
        echo "  4. Les deux, chacun son effet\n";
        echo "  0. Quitter\n";
        $c = demander('Que veux-tu animer ?', '3');
        if ($c === '0') {
            break;
        }
        if (!in_array($c, ['1', '2', '3', '4'], true)) {
            echo "Tape 1, 2, 3, 4 ou 0.\n";
            continue;
        }
        try {
            $plan = [];
            if ($c === '1' || $c === '2') {
                $app = $obtenir($c === '1' ? 'sapin' : 'rideau');
                $liste = choisir($app);
                if (!$liste) {
                    continue;
                }
                if ($app->type === 'rideau') {
                    demanderTexte($app, $liste);
                }
                $plan[$app->type] = array_map(fn ($n) => [$n, null], $liste);
            } elseif ($c === '3') {
                $sapin = $obtenir('sapin');
                $rideau = $obtenir('rideau');
                $liste = choisir($sapin);
                if (!$liste) {
                    continue;
                }
                echo "\nLe rideau accompagnera ainsi :\n";
                foreach ($liste as $n) {
                    printf("  sapin : %-11s ->  rideau : %s\n", $n, ACCORDS[$n]);
                }
                demanderTexte($rideau, array_map(fn ($n) => ACCORDS[$n], $liste));
                $plan['sapin'] = array_map(fn ($n) => [$n, null], $liste);
                $plan['rideau'] = array_map(fn ($n) => [ACCORDS[$n], EFFETS[$n][0]], $liste);
            } else {
                $sapin = $obtenir('sapin');
                $listeS = choisir($sapin);
                if (!$listeS) {
                    continue;
                }
                $rideau = $obtenir('rideau');
                $listeR = choisir($rideau);
                if (!$listeR) {
                    continue;
                }
                demanderTexte($rideau, $listeR);
                $plan['sapin'] = array_map(fn ($n) => [$n, null], $listeS);
                $plan['rideau'] = array_map(fn ($n) => [$n, null], $listeR);
            }
            $regl = [];
            foreach ($plan as $type => $items) {
                echo "\n";
                $regl[$type] = reglages($obtenir($type), $items);
            }
            $max = max(array_map('count', $plan));
            $duree = $max > 1 ? max(5, (int) demander('Secondes sur chaque effet des playlists', '45')) : 45;
            echo "\n";
            executer($apps, $plan, $regl, $duree, $c === '3');
        } catch (RuntimeException $e) {
            echo 'Oups : ' . $e->getMessage() . "\n";
        }
    } while (oui("\nAnimer autre chose ?"));
    echo "À bientôt, et joyeux Noël !\n";
} catch (Throwable $e) {
    fwrite(STDERR, 'Erreur : ' . $e->getMessage() . "\n");
    exit(1);
}
