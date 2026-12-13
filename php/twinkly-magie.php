<?php
declare(strict_types=1);

/**
 * twinkly-magie.php — Effets de Noël pour sapin Twinkly (mapping 3D recommandé).
 *
 * Usage :
 *   php twinkly-magie.php <ip> layout              -> vérifie le mapping du sapin
 *   php twinkly-magie.php <ip> <effet> [options]   -> charge et lance un effet
 *   php twinkly-magie.php <ip> <playlist>          -> charge un thème qui tourne tout seul
 *   php twinkly-magie.php - <effet> --dry-run      -> test sans guirlande (sapin simulé)
 *
 * Voyage dans le temps (playlist « voyage ») :
 *   annees70   grosses ampoules C9 en verre coloré, quelques clignoteurs à bilame
 *   annees80   le boîtier 8 fonctions des guirlandes à filament (alias : retro)
 *   annees90   le sapin en fibre optique et sa roue de couleurs
 *   annees2000 premières LED bleu et blanc froid, stroboscopes, stalactites
 *
 * Magie de Noël (playlist « noel ») :
 *   scanner    anneau d'or qui monte, l'étoile éclate en paillettes
 *   neige      flocons qui tombent et s'accumulent au pied, puis fondent
 *   or         le sapin se remplit d'or liquide, puis se vide
 *   ruban      spirale sucre d'orge rouge et blanche qui tourne
 *   feu        feu d'artifice : fusées, gerbes, bouquet final
 *   comete     une comète s'enroule jusqu'à la cime et allume l'étoile
 *
 * Doux (playlist « doux ») :
 *   americain  blanc chaud des mini-ampoules, respire et scintille un peu
 *   bougie     chaque LED devient une flamme de bougie
 *   aurore     aurore boréale qui ondule sous un ciel étoilé
 *
 * Waouh multicolore (playlist « waouh ») :
 *   arcenciel  vortex arc-en-ciel qui tourne et se tord
 *   prisme     un faisceau blanc monte et se décompose en arc-en-ciel
 *   confettis  canons à confettis qui voltigent en retombant
 *   plasma     plasma psychédélique façon démo des années 90
 *   disco      boule à facettes : spots colorés qui tournent, éclats de miroir
 *
 * Options :
 *   --inverser        si les effets partent du haut au lieu du bas
 *   --luminosite=0.9  0..1
 *   --duree=45        (mode tous) secondes passées sur chaque effet
 *   --remplacer       efface TOUS les films du contrôleur avant l'envoi
 *   --dry-run         ne rien envoyer, écrire magie-<effet>.bin
 */

const DORE        = [255, 140, 15, 40];   // R, G, B, W
const BLANC_NEIGE = [40, 70, 120, 230];
const NUIT        = [0, 4, 28, 0];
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
                ajoute($px[$i], DORE, 0.22 * exp(-($s - $l['h']) / 0.18));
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
    $niveau = ($t < $accu) ? 0.45 * ($t / $accu) ** 1.2 : 0.45 * (1 - ($t - $accu) / ($T - $accu)) ** 2;
    $px = vide(count($leds), NUIT);
    foreach ($leds as $i => $l) {
        $couche = 1 / (1 + exp(-($niveau - $l['h']) / 0.03));
        $reflet = 0.75 + 0.25 * sin($t * (2 + 3 * hasard($i, 7)) + 6 * hasard($i, 8));
        ajoute($px[$i], BLANC_NEIGE, $couche * $reflet);
    }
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
        halo($px, $leds, $enr, $hp, $ap, 0.04, 0.03, BLANC_NEIGE, 0.8);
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
            ajoute($px[$i], melange(DORE, $ambre, $d / 0.5), $chatoie);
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
                halo($px, $leds, $enr, $hj, $a0 + 0.02 * sin($uj * 9), 0.05, 0.035,
                    $j === 0 ? BLANC_CHAUD : [255, 110, 10, 30], exp(-$j / 2));
            }
        }
        $age = $t - $t0 - 1.1;               // explosion
        if ($age > 0 && $age < 2.6) {
            halo($px, $leds, $enr, $hb, $a0, 0.15, 0.15, BLANC_CHAUD, 1.5 * exp(-$age / 0.15));
            $coeur = melange(BLANC_CHAUD, $col, $age / 0.35);
            for ($p = 0; $p < 40; $p++) {
                $th = 2 * M_PI * ($p + hasard($r, $p, 1)) / 40;
                $v = 0.22 + 0.14 * hasard($r, $p, 2);
                $hp = $hb + $v * sin($th) * $age - 0.1 * $age * $age;
                $ap = $a0 + $v * cos($th) * $age * 0.8;
                $eclat = 1.6 * exp(-$age / 1.0);
                if ($age > 0.9) { // crépitement
                    $eclat *= hasard($r * 100 + $p, (int) floor($t * 14)) < 0.5 ? 1.6 : 0.1;
                }
                halo($px, $leds, $enr, $hp, $ap, 0.05, 0.04, $coeur, $eclat);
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
    $flamme = [80, 26, 0, 210];
    $souffle = 0.92 + 0.08 * sin(2 * M_PI * 2 * $t / $T);   // léger courant d'air commun
    $px = [];
    foreach ($leds as $i => $l) {
        $b = 0.72;
        for ($k = 0; $k < 3; $k++) { // fréquences entières => boucle parfaite
            $f = 6 + (int) (hasard($i, $k, 1) * 40);
            $b += (0.13 - 0.03 * $k) * sin(2 * M_PI * $f * $t / $T + 6.3 * hasard($i, $k, 2));
        }
        $px[$i] = array_map(fn ($c) => $c * max(0.15, $b * $souffle), $flamme);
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
        $b = 0.85 * $usure;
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
        $teinte = melange([70, 28, 0, 200], [110, 38, 0, 140], hasard($n, 50)); // chaque ampoule a sa chaleur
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
    foreach ($tirs as $r => $t0) {
        foreach ([$t - $t0, $t + $T - $t0] as $age) {     // boucle parfaite
            if ($age <= 0 || $age > 3.5) {
                continue;
            }
            $hb = 0.3 + 0.6 * hasard($r, 1);
            $ab = hasard($r, 2);
            halo($px, $leds, $enr, $hb, $ab, 0.1, 0.1, [80, 80, 80, 255], exp(-$age / 0.1));
            $elan = (1 - exp(-$age * 3)) / 3;
            for ($p = 0; $p < 40; $p++) {
                $th = 2 * M_PI * hasard($r, $p, 1);
                $v = 0.6 + 0.6 * hasard($r, $p, 2);
                $volte = 0.55 + 0.45 * sin($age * (6 + 10 * hasard($r, $p, 4)) + $p);
                $fondu = 1 - doux(($age - 2.5) / 1.0);
                halo($px, $leds, $enr, $hb + $v * sin($th) * $elan - 0.07 * $age, $ab + $v * cos($th) * $elan * 0.8,
                    0.06, 0.05, hsv(hasard($r, $p, 3)), 2.0 * $volte * $fondu);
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
        $v = sin($w * (2 * $a + $t / $T)) + sin($w * (3 * $h - 2 * $t / $T))
           + sin($w * ($a + 2 * $h + 3 * $t / $T)) + sin($w * (3 * $a - 2 * $h - $t / $T));
        $px[$i] = hsv($v / 8 + $t / $T, 1, 0.55 + 0.45 * sin(M_PI * $v / 2));
    }
    return $px;
}

/** Boule à facettes : des spots colorés tournent autour du sapin, éclats de miroir. */
function fx_disco(array $leds, bool $enr, float $t, float $T, array &$st): array
{
    $px = vide(count($leds), [6, 0, 14, 0]);
    for ($s = 0; $s < 12; $s++) {
        $sens = $s % 2 ? 1 : -1;
        $hs = 0.05 + 0.8 * hasard($s, 60) + 0.05 * sin(2 * M_PI * 2 * $t / $T + $s);
        halo($px, $leds, $enr, $hs, fract(hasard($s, 61) + $sens * $t / $T), 0.1, 0.08, hsv($s / 12), 1.4);
    }
    foreach ($leds as $i => $l) {
        if (hasard($i, (int) floor($t * 12)) < 0.03) {
            ajoute($px[$i], [0, 0, 0, 255], 1.0);
        }
    }
    return $px;
}

/** Calcule le film complet d'un effet. */
function film(string $nom, array $leds, bool $enr, bool $rgbw, float $lum, ?int $fps = null): array
{
    [$duree, $fpsDef, $prechauffe] = EFFETS[$nom];
    $fps ??= $fpsDef;
    $nbImg = (int) round($duree * $fps);
    $st = ['dt' => 1 / $fps];
    $fn = $nom === 'annees80' ? 'fx_retro' : "fx_$nom";
    $bin = '';
    for ($pass = $prechauffe ? 0 : 1; $pass < 2; $pass++) {
        for ($f = 0; $f < $nbImg; $f++) {
            $px = $fn($leds, $enr, $f / $fps, $duree, $st);
            if ($pass === 0) {
                continue;
            }
            foreach ($px as [$r, $g, $b, $w]) {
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
        try {
            return $this->brut($method, $path, $json, $binaire);
        } catch (RuntimeException $e) {
            // une seule session à la fois : si l'appli a repris la main, on se reconnecte
            if ($this->token && $path !== 'login' && $path !== 'verify'
                && stripos($e->getMessage(), 'token') !== false) {
                $this->token = null;
                $this->login();
                return $this->brut($method, $path, $json, $binaire);
            }
            throw $e;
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

    public function login(): void
    {
        $r = $this->call('POST', 'login', ['challenge' => base64_encode(random_bytes(32))]);
        $this->token = $r['authentication_token'];
        $this->call('POST', 'verify', ['challenge-response' => $r['challenge-response'] ?? '']);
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

// ================================================================ chargement

/** Charge une liste d'effets dans le sapin ; un seul = joué, plusieurs = playlist. */
function charger(Twinkly $tw, array $liste, array $leds, bool $enr, bool $rgbw, int $nbLed,
                 float $lum, bool $remplacer, int $parEffet): void
{
    if ($remplacer) {
        $tw->call('POST', 'led/mode', ['mode' => 'color']);
        try {
            $tw->call('DELETE', 'playlist');
        } catch (RuntimeException) {
        }
        $tw->call('DELETE', 'movies');
        echo "Effets déjà chargés effacés.\n";
    }
    $charges = [];
    foreach ($liste as $nom) {
        [$duree, $fps] = EFFETS[$nom];
        $etat = $tw->call('GET', 'movies');
        if (count($etat['movies'] ?? []) >= 16) {
            echo "  $nom : le sapin contient déjà 16 effets, ignoré (choisis « effacer » la prochaine fois).\n";
            continue;
        }
        $dispo = (int) ($etat['available_frames'] ?? PHP_INT_MAX);
        if ($duree * $fps > $dispo) { // s'adapte à la mémoire restante
            $fps = (int) floor($dispo / $duree);
            if ($fps < 6) {
                echo "  $nom : plus assez de mémoire, ignoré (choisis « effacer » la prochaine fois).\n";
                continue;
            }
        }
        echo "  $nom : calcul…";
        [$bin, $nbImg, $fps] = film($nom, $leds, $enr, $rgbw, $lum, $fps);
        echo " envoi…";
        $film = envoyer($tw, ucfirst($nom), $bin, $nbLed, $nbImg, $fps, $rgbw);
        $charges[] = [$film, $duree];
        printf(" ok (%d i/s, %d Ko)\n", $fps, strlen($bin) / 1024);
    }
    if (!$charges) {
        throw new RuntimeException('Aucun effet chargé.');
    }
    if (count($charges) > 1) {
        $entrees = array_map(fn ($c) => [
            'unique_id' => $c[0]['unique_id'],
            'duration'  => (int) max($c[1], ceil($parEffet / $c[1]) * $c[1]), // boucles entières
        ], $charges);
        try {
            $tw->call('DELETE', 'playlist');
        } catch (RuntimeException) {
        }
        $tw->call('POST', 'playlist', ['entries' => $entrees]);
        $tw->call('POST', 'led/mode', ['mode' => 'playlist']);
        echo "Playlist de " . count($entrees) . " effets lancée. Joyeux Noël !\n";
    } else {
        jouer($tw, (int) $charges[0][0]['id']);
        echo "C'est en place !\n";
    }
}

// ================================================================ menu interactif

const IP_DEFAUT = '192.168.0.30';

const CATEGORIES = [
    'Voyage dans le temps' => ['annees70', 'annees80', 'annees90', 'annees2000'],
    'Magie de Noël'        => ['scanner', 'neige', 'or', 'ruban', 'feu', 'comete'],
    'Doux'                 => ['americain', 'bougie', 'aurore'],
    'Waouh multicolore'    => ['arcenciel', 'prisme', 'confettis', 'plasma', 'disco'],
];

const DESCRIPTIONS = [
    'annees70'   => 'grosses ampoules C9 en verre coloré, clignoteurs à bilame',
    'annees80'   => 'le boîtier 8 fonctions des guirlandes à filament',
    'annees90'   => 'le sapin en fibre optique et sa roue de couleurs',
    'annees2000' => 'premières LED bleu et blanc froid, strobos, stalactites',
    'scanner'    => "anneau d'or qui monte, l'étoile éclate en paillettes",
    'neige'      => 'flocons qui tombent, tiennent au pied, puis fondent',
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
];

const DESC_GROUPES = [
    'voyage' => 'les années 70, 80, 90 et 2000 à la suite',
    'noel'   => 'scanner, neige, or, ruban, feu, comète, américain',
    'doux'   => 'américain, bougie, aurore, neige, or',
    'waouh'  => 'arc-en-ciel, prisme, confettis, plasma, disco, feu, comète',
];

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

/** Affiche le menu et pose les questions. Retourne null pour quitter. */
function menu(Twinkly $tw): ?array
{
    $etat = $tw->call('GET', 'movies');
    $films = array_column($etat['movies'] ?? [], 'name');
    echo "\n=============== SAPIN MAGIQUE ===============\n";
    echo count($films)
        ? 'Le sapin contient ' . count($films) . ' effet(s) : ' . implode(', ', $films) . "\n"
        : "Le sapin ne contient aucun effet chargé par ce script.\n";

    $choix = [];
    $n = 1;
    echo "\n── Playlists (enchaînent plusieurs effets) ──\n";
    foreach (GROUPES as $g => $liste) {
        printf("  %2d. %-11s %s\n", $n, $g, DESC_GROUPES[$g]);
        $choix[$n++] = $liste;
    }
    foreach (CATEGORIES as $cat => $effets) {
        echo "\n── $cat ──\n";
        foreach ($effets as $e) {
            printf("  %2d. %-11s %s\n", $n, $e, DESCRIPTIONS[$e]);
            $choix[$n++] = [$e];
        }
    }
    echo "\nUn numéro pour un effet ou une playlist, ou plusieurs séparés par des virgules\n";
    echo "pour composer ta propre playlist (ex. 8,15,17). 0 pour quitter.\n";

    while (true) {
        $r = demander('Ton choix');
        if ($r === '0') {
            return null;
        }
        if ($r === '') {
            continue;
        }
        $liste = [];
        $ok = true;
        foreach (preg_split('/[\s,;]+/', $r) as $num) {
            if (!preg_match('/^\d+$/', $num) || !isset($choix[(int) $num])) {
                $ok = false;
                break;
            }
            $liste = array_merge($liste, $choix[(int) $num]);
        }
        if ($ok) {
            break;
        }
        echo "Je n'ai pas compris, tape un ou plusieurs numéros de la liste.\n";
    }
    $liste = array_values(array_unique($liste));
    if (count($liste) > 16) {
        $liste = array_slice($liste, 0, 16);
        echo "Le sapin garde 16 effets au maximum : j'ai gardé les 16 premiers.\n";
    }
    echo 'Sélection : ' . implode(', ', $liste) . "\n";

    $plein = count($films) + count($liste) > 16;
    $remplacer = count($films) > 0 && oui(
        "Effacer d'abord les " . count($films) . ' effet(s) déjà dans le sapin ?'
        . ($plein ? ' (conseillé, sinon il manquera de place)' : ''),
        $plein
    );
    $lum = max(5, min(100, (int) demander('Luminosité en %', '90'))) / 100;
    $duree = count($liste) > 1 ? max(5, (int) demander('Secondes sur chaque effet de la playlist', '45')) : 45;
    return [$liste, $remplacer, $lum, $duree];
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
$interactif = !isset($pos[1]);
$ip = $pos[0] ?? ($interactif ? demander('Adresse IP du sapin', IP_DEFAUT) : null);
$mode = isset($pos[1]) ? (ALIAS[$pos[1]] ?? $pos[1]) : null;
$valides = array_merge(['layout', 'tous'], array_keys(GROUPES), array_keys(EFFETS));
if (!$interactif && !in_array($mode, $valides, true)) {
    fwrite(STDERR, "Usage : php twinkly-magie.php [ip] [" . implode('|', $valides) . "] [--inverser] [--luminosite=0.9] [--remplacer]\n"
        . "Sans effet indiqué, le script affiche un menu.\n");
    exit(1);
}
$lum = (float) ($opts['luminosite'] ?? 0.9);
$dryRun = isset($opts['dry-run']);

try {
    if ($dryRun) {
        $nbLed = (int) ($opts['leds'] ?? 250);
        $rgbw = true;
        $coords = sapinSimule($nbLed);
        $source = '3d';
    } else {
        echo "Connexion au sapin…\n";
        $tw = new Twinkly($ip);
        $g = $tw->call('GET', 'gestalt');
        $nbLed = (int) $g['number_of_led'];
        $rgbw = ($g['led_profile'] ?? 'RGB') === 'RGBW';
        $tw->login();
        $lay = $tw->call('GET', 'led/layout/full');
        $coords = $lay['coordinates'] ?? [];
        $source = strtolower((string) ($lay['source'] ?? 'linear'));
        if (count($coords) !== $nbLed) {
            $source = 'linear';
            $coords = array_fill(0, $nbLed, ['x' => 0, 'y' => 0, 'z' => 0]);
        }
    }
    [$leds, $enr] = positions($coords, $source, isset($opts['inverser']));

    if ($mode === 'layout') {
        printf("Mapping : %s, %d LED. LED n°1 à la hauteur %.2f, LED n°%d à %.2f (0 = pied, 1 = cime)\n",
            $source, count($leds), $leds[0]['h'], count($leds), end($leds)['h']);
        exit(0);
    }
    if ($source === 'linear') {
        echo "Attention : pas de mapping 3D, les effets supposent une spirale du pied vers la cime.\n";
    }

    if ($dryRun) {
        $liste = match (true) {
            $mode === 'tous'      => array_keys(EFFETS),
            isset(GROUPES[$mode]) => GROUPES[$mode],
            default               => [$mode],
        };
        foreach ($liste as $nom) {
            [$bin, $nbImg, $fps] = film($nom, $leds, $enr, $rgbw, $lum);
            file_put_contents("magie-$nom.bin", $bin);
            printf("%-10s %4d images à %2d i/s, %4d Ko -> magie-%s.bin\n", $nom, $nbImg, $fps, strlen($bin) / 1024, $nom);
        }
        exit(0);
    }

    if (!$interactif) {
        $liste = match (true) {
            $mode === 'tous'      => array_slice(array_keys(EFFETS), 0, 16),
            isset(GROUPES[$mode]) => GROUPES[$mode],
            default               => [$mode],
        };
        charger($tw, $liste, $leds, $enr, $rgbw, $nbLed, $lum, isset($opts['remplacer']), (int) ($opts['duree'] ?? 45));
        exit(0);
    }

    do {
        $rep = menu($tw);
        if ($rep === null) {
            break;
        }
        [$liste, $remplacer, $lumChoisie, $duree] = $rep;
        try {
            charger($tw, $liste, $leds, $enr, $rgbw, $nbLed, $lumChoisie, $remplacer, $duree);
        } catch (RuntimeException $e) {
            echo 'Oups : ' . $e->getMessage() . "\n";
        }
    } while (oui("\nCharger autre chose ?"));
    echo "À bientôt, et joyeux Noël !\n";
} catch (Throwable $e) {
    fwrite(STDERR, 'Erreur : ' . $e->getMessage() . "\n");
    exit(1);
}
