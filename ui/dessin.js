'use strict';
// --- Atelier de dessin : un point par LED, une ou plusieurs images, vers une couche du créateur, un PNG ou un GIF ---
const OUTILS = [['crayon', 'pinceau', 'Crayon'], ['gomme', 'gomme', 'Gomme'], ['seau', 'seau', 'Remplir'], ['trait', 'trait', 'Trait'], ['cadre', 'cadre', 'Rectangle'], ['plein', 'plein', 'Rectangle plein'], ['pipette', 'pipette', 'Prendre une couleur']];
const COULEURS_DESSIN = ['#ffffff', '#ff2020', '#ff7a00', '#ffc800', '#20d040', '#00d0d0', '#2060ff', '#a030ff', '#ff30b0', '#7a3c10'];
const POINTS_MAX = 1024, COTE_MAX = 250;
let dessin = null; // {i: couche, L, H, images, f: image affichée, outil, couleur, taille, ips, avant, apres, modifie, x, y}

// Twinkly espace les fils d'un rideau de 15 cm et leurs LED de 10 : l'aperçu garde ces proportions.
const largeurPoint = (L, H) => E.appareils.some(a => a.marque === 'twinkly' && a.genre === 'rideau' && ![480, 500].includes(a.leds) && a.grille[0] === L && a.grille[1] === H) ? 1.5 : 1;
function grillePour(n, ligne) { // la même règle que grilleSupposee, puis le plus carré possible
  if (ligne) return [Math.min(n, COTE_MAX), 1];
  if (n === 480) return [24, 20]; if (n === 500) return [10, 50];
  if (n >= 42 && n % 21 === 0 && n % 20) return [n / 21, 21]; if (n >= 200 && n % 20 === 0) return [20, n / 20];
  let h = Math.floor(Math.sqrt(n)); while (h > 1 && n % h) h--; return h > 1 ? [n / h, h] : [Math.ceil(Math.sqrt(n)), Math.ceil(Math.sqrt(n))];
}
function nouveauDessin(i) {
  const l = E.appareils.filter(a => a.leds > 1), taille = a => a.genre === 'rideau' ? a.grille : a.genre === 'arbre' ? [24, 24] : grillePour(a.leds, true), depart = l.find(a => a.genre === 'rideau') || l[0];
  const d = dialogue(`<h2>${tr('Nouveau dessin')}</h2><p>${tr('Un point du dessin donne une LED. Choisissez une guirlande, un nombre de LED ou une taille.')}</p><form>
    ${l.length ? `<div class="champ" style="border:0"><div>${tr('Pour')}</div><select id="z-a" class="long" aria-label="${tr('Pour')}">${l.map(a => `<option value="${esc(a.id)}" ${a === depart ? 'selected' : ''}>${esc(a.nom)}</option>`).join('')}<option value="">${tr('Autre taille')}</option></select></div>` : ''}
    <div class="champ"><div>${tr('Nombre de LED')}</div><div class="rang"><input type="number" id="z-n" min="1" max="${POINTS_MAX}" value="${depart?.leds || 400}" style="width:100px" aria-label="${tr('Nombre de LED')}"><select id="z-f" aria-label="${tr('Forme')}"><option value="">${tr('En rideau')}</option><option value="1" ${depart?.genre === 'guirlande' ? 'selected' : ''}>${tr('En ligne')}</option></select></div></div>
    <div class="champ"><div>${tr('Largeur × hauteur, en points')}</div><div class="rang"><input type="number" id="z-l" min="1" max="${COTE_MAX}" required style="width:84px" aria-label="${tr('Largeur')}"> × <input type="number" id="z-h" min="1" max="${COTE_MAX}" required style="width:84px" aria-label="${tr('Hauteur')}"></div></div>
    <p class="doux petit" id="z-e" role="alert" style="margin:8px 0 0"></p><div class="actions"><button type="button" class="btn" data-fermer>${tr('Annuler')}</button><button class="btn fort">${tr('Dessiner')}</button></div></form>`);
  const poser = ([L, H]) => { $('#z-l').value = L; $('#z-h').value = H; }, autre = () => { if ($('#z-a')) $('#z-a').value = ''; };
  const suivre = () => { const a = app($('#z-a')?.value); if (a) { $('#z-n').value = a.leds; $('#z-f').value = a.genre === 'guirlande' ? '1' : ''; poser(taille(a)); } };
  const nombre = () => { autre(); poser(grillePour(Math.min(POINTS_MAX, Math.max(1, +$('#z-n').value || 1)), !!$('#z-f').value)); };
  poser(depart ? taille(depart) : [20, 20]); if ($('#z-a')) $('#z-a').onchange = suivre; $('#z-n').oninput = $('#z-f').onchange = nombre; $('#z-l').oninput = $('#z-h').oninput = autre;
  $('form', d).onsubmit = e => {
    e.preventDefault(); const L = +$('#z-l').value, H = +$('#z-h').value;
    if (L * H > POINTS_MAX) return $('#z-e').textContent = tr`Un dessin a ${POINTS_MAX} points au plus.`;
    d.close(); ouvrirDessin(i, L, H, [new Uint8ClampedArray(L * H * 4)], 4); dessin.neuf = true;
  };
}
const ouvrirDessin = (i, L, H, images, ips) => { dessin = {i, L, H, images, f: 0, outil: 'crayon', couleur: memo.lire('crayon', '#ff2020'), taille: 1, ips, avant: [], apres: [], modifie: false, x: -1, y: -1}; rendre(); $('#page').scrollTop = 0; };
async function reprendreDessin(i) {
  const k = atelier.couches[i];
  try { const m = await api('image?id=' + k.image), b = atob(m.points), t = m.l * m.h * 4, o = Uint8ClampedArray.from(b, c => c.charCodeAt(0)); ouvrirDessin(i, m.l, m.h, Array.from({length: m.n}, (_, n) => o.slice(n * t, (n + 1) * t)), Math.min(15, Math.max(1, Math.round(m.n * Math.max(1, k.vitesse) / atelier.duree)))); }
  catch (e) { avis(e.message); }
}

// --- Outils ---
const rvb = c => [1, 3, 5].map(i => parseInt(c.slice(i, i + 2), 16));
function pointer(im, x, y, c) { // un point, à la taille du crayon ; c vide : effacer
  const D = dessin, t = D.taille, d = Math.floor((t - 1) / 2);
  for (let b = 0; b < t; b++) for (let a = 0; a < t; a++) { const X = x - d + a, Y = y - d + b; if (X >= 0 && Y >= 0 && X < D.L && Y < D.H) im.set(c ? [...rvb(c), 255] : [0, 0, 0, 0], (Y * D.L + X) * 4); }
}
function tirer(im, x, y, X, Y, c) { // Bresenham
  const dx = Math.abs(X - x), dy = -Math.abs(Y - y), sx = x < X ? 1 : -1, sy = y < Y ? 1 : -1; let e = dx + dy;
  for (;;) { pointer(im, x, y, c); if (x === X && y === Y) return; const f = 2 * e; if (f >= dy) { e += dy; x += sx; } if (f <= dx) { e += dx; y += sy; } }
}
function remplir(im, x, y, c) {
  const {L, H} = dessin, v = i => im[i * 4 + 3] ? im[i * 4] << 16 | im[i * 4 + 1] << 8 | im[i * 4 + 2] : -1, de = v(y * L + x), pile = [y * L + x], vus = new Uint8Array(L * H);
  while (pile.length) { const i = pile.pop(); if (vus[i] || v(i) !== de) continue; vus[i] = 1; const a = i % L; if (a) pile.push(i - 1); if (a < L - 1) pile.push(i + 1); if (i >= L) pile.push(i - L); if (i < L * (H - 1)) pile.push(i + L); }
  vus.forEach((q, i) => { if (q) im.set([...rvb(c), 255], i * 4); });
}
function rectangle(im, x, y, X, Y, c, plein) {
  [x, X] = [Math.min(x, X), Math.max(x, X)]; [y, Y] = [Math.min(y, Y), Math.max(y, Y)];
  if (plein) { for (let b = y; b <= Y; b++) for (let a = x; a <= X; a++) im.set([...rvb(c), 255], (b * dessin.L + a) * 4); return; }
  tirer(im, x, y, X, y, c); tirer(im, X, y, X, Y, c); tirer(im, X, Y, x, Y, c); tirer(im, x, Y, x, y, c);
}
const etatDessin = () => ({f: dessin.f, images: dessin.images.map(i => i.slice())});
function noter() { const D = dessin; D.avant.push(etatDessin()); if (D.avant.length > 60) D.avant.shift(); D.apres = []; D.modifie = true; }
function defaire(de, vers) { const D = dessin; if (!D[de].length) return; D[vers].push(etatDessin()); Object.assign(D, D[de].pop()); D.modifie = true; dessinerDessin(); }

// --- Écran ---
function tracerPoints(cv, im, L, H, k, ratio = 1, grille = true) { // k : hauteur d'un point à l'écran
  const w = k * ratio, r = grille ? devicePixelRatio : 1, x = cv.getContext('2d'); cv.width = Math.round(L * w * r); cv.height = Math.round(H * k * r); cv.style.width = L * w + 'px'; cv.style.height = H * k + 'px'; x.scale(cv.width / (L * w), cv.height / (H * k));
  const j = grille ? Math.min(2, k * .12) : 0;
  for (let b = 0; b < H; b++) for (let a = 0; a < L; a++) { const o = (b * L + a) * 4, on = im[o + 3]; if (!on && !grille) continue; x.fillStyle = on ? `rgba(${im[o]},${im[o + 1]},${im[o + 2]},${on / 255})` : '#1b2436'; x.fillRect(a * w + j / 2, b * k + j / 2, w - j, k - j); }
}
function toile() { const D = dessin, cv = $('#z-c'); if (!cv) return; const r = largeurPoint(D.L, D.H), k = Math.max(6, Math.min(40, (cv.parentElement.clientWidth - 24) / (D.L * r), Math.max(220, innerHeight * .55) / D.H)); D.k = k; D.r = r; tracerPoints(cv, D.images[D.f], D.L, D.H, k, r); if (D.x >= 0 && document.activeElement === cv) { const x = cv.getContext('2d'); x.strokeStyle = '#fff'; x.lineWidth = 2; x.strokeRect(D.x * k * r + 1, D.y * k + 1, k * r - 2, k - 2); } const v = $(`[data-zf="${D.f}"] canvas`); if (v) vignette(v, D.f); }
function vignette(cv, f) { const {L, H, images} = dessin; tracerPoints(cv, images[f], L, H, Math.min(48 / H, 72 / L), 1, false); }
function dessinerDessin() {
  const D = dessin, page = $('#page'), n = D.images.length, h = page.scrollTop, foyer = document.activeElement?.id;
  page.innerHTML = `<div class="dedans"><div class="rang" style="justify-content:space-between"><h1>${tr('Dessin')}</h1><span class="doux num">${D.L} × ${D.H}</span></div>
    <div class="outils"><div class="seg" role="group" aria-label="${tr('Outils')}">${OUTILS.map(([k, i, t]) => `<button data-zo="${k}" aria-pressed="${D.outil === k}" title="${tr(t)}" aria-label="${tr(t)}">${ico(i)}</button>`).join('')}</div>
      <div class="seg" role="group" aria-label="${tr('Épaisseur')}">${[1, 2, 3].map(t => `<button data-zt="${t}" aria-pressed="${D.taille === t}" title="${tr('Épaisseur')}" aria-label="${tr('Épaisseur')} ${t}"><i class="ep" style="width:${t * 5}px;height:${t * 5}px"></i></button>`).join('')}</div>
      <div class="rang"><button class="rond" id="z-u" ${D.avant.length ? '' : 'disabled'} title="${tr('Annuler le dernier trait')}" aria-label="${tr('Annuler le dernier trait')}">${ico('annuler')}</button><button class="rond" id="z-r" ${D.apres.length ? '' : 'disabled'} title="${tr('Rétablir')}" aria-label="${tr('Rétablir')}">${ico('refaire')}</button><button class="btn p" id="z-v">${tr('Tout effacer')}</button></div></div>
    <div class="groupe" style="margin-bottom:14px"><input type="color" id="z-co" value="${esc(D.couleur)}" aria-label="${tr('Couleur')}">${COULEURS_DESSIN.map(c => `<button class="godet" data-zc="${c}" aria-pressed="${c === D.couleur}" style="background:${c}" aria-label="${tr('Couleur')} ${c}"></button>`).join('')}</div>
    <div class="toile"><canvas id="z-c" tabindex="0" role="img" aria-label="${tr('Dessin : flèches pour se déplacer, Espace pour colorier')}"></canvas></div>
    <div class="carte" style="margin-top:20px"><div class="rang" style="justify-content:space-between"><h2>${tr('Animation')}</h2>${n > 1 ? `<label class="reglette"><span>${tr('Images par seconde')}</span><input type="range" id="z-i" min="1" max="15" value="${D.ips}"><span class="num">${D.ips}</span></label>` : ''}</div>
      <div class="vignettes">${D.images.map((_, i) => `<button data-zf="${i}" aria-pressed="${i === D.f}" aria-label="${tr`Image ${i + 1}`}"><canvas aria-hidden="true"></canvas><small class="num">${i + 1}</small></button>`).join('')}<button class="rond" id="z-p" ${n >= 60 ? 'disabled' : ''} title="${tr('Ajouter une copie de cette image')}" aria-label="${tr('Ajouter une copie de cette image')}">${ico('plus')}</button></div>
      ${n > 1 ? `<div class="rang"><button class="btn p" id="z-j">${ico('jouer')}${tr('Voir l’animation')}</button><button class="btn p" id="z-s">${ico('poubelle')}${tr('Retirer cette image')}</button></div>` : `<p class="doux petit" style="margin:0">${tr('Ajoutez une image, changez-la un peu, et le dessin s’anime.')}</p>`}</div>
    <div class="rang" style="justify-content:space-between"><div class="rang"><button class="btn" id="z-ouv">${ico('dossier')}${tr('Partir d’une image')}</button><button class="btn" id="z-png">${tr('Exporter en PNG')}</button><button class="btn" id="z-gif">${tr('Exporter en GIF')}</button></div><div class="rang"><button class="btn" id="z-non">${tr('Annuler')}</button><button class="btn fort" id="z-ok">${tr('Utiliser ce dessin')}</button></div></div>
    <p class="doux petit" style="margin-top:18px">${tr('Pour l’envoyer à quelqu’un comme effet, enregistrez-le puis choisissez « Partager ». Un PNG ou un GIF s’ouvre partout.')}</p></div>`;
  page.scrollTop = h; if (foyer) document.getElementById(foyer)?.focus({preventScroll: true});
  const moi = (f, ...x) => $$(f).forEach(b => b.onclick = () => { x[0](b); });
  moi('[data-zo]', b => { D.outil = b.dataset.zo; dessinerDessin(); $(`[data-zo="${D.outil}"]`).focus(); }); moi('[data-zt]', b => { D.taille = +b.dataset.zt; dessinerDessin(); $(`[data-zt="${D.taille}"]`).focus(); });
  const teinte = c => { D.couleur = c; memo.ecrire('crayon', c); if (['gomme', 'pipette'].includes(D.outil)) D.outil = 'crayon'; };
  moi('[data-zc]', b => { teinte(b.dataset.zc); dessinerDessin(); $(`[data-zc="${D.couleur}"]`).focus(); }); $('#z-co').onchange = e => { teinte(e.target.value); dessinerDessin(); };
  $('#z-u').onclick = () => defaire('avant', 'apres'); $('#z-r').onclick = () => defaire('apres', 'avant');
  $('#z-v').onclick = () => { noter(); D.images[D.f].fill(0); dessinerDessin(); };
  $$('[data-zf]').forEach(b => { vignette($('canvas', b), +b.dataset.zf); b.onclick = () => { D.f = +b.dataset.zf; dessinerDessin(); }; });
  $('#z-p').onclick = () => { noter(); D.images.splice(D.f + 1, 0, D.images[D.f].slice()); D.f++; dessinerDessin(); };
  if (n > 1) {
    $('#z-i').oninput = e => { D.ips = +e.target.value; D.modifie = true; e.target.nextElementSibling.textContent = D.ips; };
    $('#z-s').onclick = () => { noter(); D.images.splice(D.f, 1); D.f = Math.min(D.f, n - 2); dessinerDessin(); };
    $('#z-j').onclick = async e => { const cv = $('#z-c'), b = e.currentTarget; b.disabled = true; for (let i = 0, t = Math.max(n, 3 * D.ips); i < t && cv.isConnected; i++) { tracerPoints(cv, D.images[i % n], D.L, D.H, D.k, D.r); await new Promise(ok => setTimeout(ok, 1000 / D.ips)); } b.disabled = false; toile(); };
  }
  $('#z-ouv').onclick = async () => {
    const f = await fichier('image/*'); if (!f) return;
    try { const r = await decouper(f, memo.lire('cadre', 'remplir'), D.L, D.H, largeurPoint(D.L, D.H)); noter(); D.images = r.images; D.f = 0; if (r.images.length > 1) D.ips = Math.min(15, Math.max(1, Math.round(r.images.length / (r.secondes || 1)))); dessinerDessin(); } catch { avis(tr('Cette image est illisible.')); }
  };
  const nom = nomFichier(atelier.nom, 'dessin'), fini = () => avis(tr('Fichier enregistré dans vos téléchargements.'));
  $('#z-png').onclick = () => { const cv = document.createElement('canvas'); tracerPoints(cv, D.images[D.f], D.L, D.H, 16, 1, false); cv.toBlob(b => { telecharger(b, nom + '.png'); fini(); }); };
  $('#z-gif').onclick = () => { telecharger(new Blob([ecrireGIF(D.images, D.L, D.H, 16, D.ips)], {type: 'image/gif'}), nom + '.gif'); fini(); };
  $('#z-non').onclick = async () => { if (!D.modifie || await confirmer(tr('Abandonner les changements ?'), tr('Ce dessin sera perdu.'), tr('Abandonner'))) { dessin = null; rendre(); } };
  $('#z-ok').onclick = async () => {
    try { const id = await garderPoints(D.images, D.L, D.H), k = atelier.couches[D.i]; Object.assign(k, {image: id, vitesse: 0, taille: 10, grille: k.image && !D.neuf ? !!k.grille : true});
      if (n > 1) { const r = rythme(n / D.ips); k.vitesse = r.tours; atelier.duree = r.duree; } modifie = true; vueGenre = D.H === 1 ? 'guirlande' : 'rideau'; dessin = null; rendre(); } catch (e) { avis(e.message); }
  };
  lierToile(); toile();
}
function lierToile() {
  const D = dessin, cv = $('#z-c'); let depart = null, dernier, fond;
  const ou = e => { const r = cv.getBoundingClientRect(); return [Math.floor((e.clientX - r.left) / r.width * D.L), Math.floor((e.clientY - r.top) / r.height * D.H)]; };
  const borne = ([x, y]) => [Math.min(D.L - 1, Math.max(0, x)), Math.min(D.H - 1, Math.max(0, y))], im = () => D.images[D.f], c = () => D.outil === 'gomme' ? '' : D.couleur;
  const prendre = (x, y) => { const o = (y * D.L + x) * 4, p = im(); if (!p[o + 3]) return; D.couleur = '#' + [0, 1, 2].map(i => p[o + i].toString(16).padStart(2, '0')).join(''); D.outil = 'crayon'; memo.ecrire('crayon', D.couleur); dessinerDessin(); };
  const actif = () => { $('#z-u').disabled = !D.avant.length; $('#z-r').disabled = !D.apres.length; };
  cv.onpointerdown = e => {
    if (e.button) return; const [x, y] = borne(ou(e)); D.x = -1; if (D.outil === 'pipette') return prendre(x, y);
    noter(); actif(); cv.setPointerCapture(e.pointerId); depart = dernier = [x, y]; fond = im().slice();
    if (D.outil === 'seau') { remplir(im(), x, y, D.couleur); depart = null; } else if (D.outil === 'plein') rectangle(im(), x, y, x, y, D.couleur, true); else pointer(im(), x, y, c()); toile();
  };
  cv.onpointermove = e => {
    if (!depart) return; let [X, Y] = ou(e); const [x, y] = depart, libre = ['crayon', 'gomme'].includes(D.outil);
    if (libre) { tirer(im(), ...dernier, X, Y, c()); dernier = [X, Y]; return toile(); }
    if (e.shiftKey) { const t = Math.max(Math.abs(X - x), Math.abs(Y - y)); if (D.outil !== 'trait') { X = x + (X < x ? -t : t); Y = y + (Y < y ? -t : t); } else if (Math.abs(X - x) > 2 * Math.abs(Y - y)) Y = y; else if (Math.abs(Y - y) > 2 * Math.abs(X - x)) X = x; else { X = x + (X < x ? -t : t); Y = y + (Y < y ? -t : t); } }
    im().set(fond); if (D.outil === 'trait') tirer(im(), x, y, X, Y, D.couleur); else rectangle(im(), x, y, ...borne([X, Y]), D.couleur, D.outil === 'plein'); toile();
  };
  cv.onpointerup = cv.onpointercancel = () => depart = null; cv.onblur = toile;
  let coin = null; // au clavier, un rectangle ou un trait se pose en deux fois
  cv.onfocus = () => { if (cv.matches(':focus-visible') && D.x < 0) D.x = D.y = 0; toile(); };
  cv.onkeydown = e => {
    const m = {ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, -1], ArrowDown: [0, 1]}[e.key]; if (!m && e.key !== ' ' || e.ctrlKey) return; e.preventDefault();
    if (D.x < 0) D.x = D.y = 0; if (m) { [D.x, D.y] = borne([D.x + m[0], D.y + m[1]]); return toile(); }
    if (D.outil === 'pipette') return prendre(D.x, D.y);
    if (['trait', 'cadre', 'plein'].includes(D.outil) && !coin) { coin = [D.x, D.y]; return avis(tr('Allez à l’autre bout, puis appuyez sur Espace.')); }
    noter(); actif(); if (D.outil === 'seau') remplir(im(), D.x, D.y, D.couleur); else if (D.outil === 'trait') tirer(im(), ...coin, D.x, D.y, D.couleur); else if (coin) rectangle(im(), ...coin, D.x, D.y, D.couleur, D.outil === 'plein'); else pointer(im(), D.x, D.y, c()); coin = null; toile();
  };
}
addEventListener('keydown', e => { if (dessin && vue === 'createur' && !$('#dialogue').open && (e.ctrlKey || e.metaKey) && !e.target.matches?.('input[type=text]')) { const k = e.key.toLowerCase(); if (k === 'z' || k === 'y') { e.preventDefault(); k === 'y' || e.shiftKey ? defaire('apres', 'avant') : defaire('avant', 'apres'); } } });
addEventListener('resize', () => { if (dessin) toile(); });

// --- GIF 89a : une palette commune, la couleur 0 est transparente ---
function ecrireGIF(images, L, H, k, ips) {
  let palette, masque = 255; // trop de couleurs (une photo) : les plus proches sont confondues
  const cle = (im, i) => (im[i] & masque) << 16 | (im[i + 1] & masque) << 8 | im[i + 2] & masque;
  for (;; masque = masque << 1 & 255) { palette = new Map(); for (const im of images) for (let i = 0; i < im.length; i += 4) if (im[i + 3] > 127 && !palette.has(cle(im, i))) palette.set(cle(im, i), palette.size + 1); if (palette.size < 256) break; }
  let bits = 2; while (1 << bits < palette.size + 1) bits++;
  const o = [], mot = n => o.push(n & 255, n >> 8 & 255), W = L * k, T = H * k;
  o.push(...[...'GIF89a'].map(c => c.charCodeAt(0))); mot(W); mot(T); o.push(0xf0 | bits - 1, 0, 0, 0, 0, 0); for (const c of palette.keys()) o.push(c >> 16, c >> 8 & 255, c & 255); while (o.length < 13 + 3 * (1 << bits)) o.push(0);
  if (images.length > 1) { o.push(0x21, 0xff, 11, ...[...'NETSCAPE2.0'].map(c => c.charCodeAt(0)), 3, 1, 0, 0, 0); }
  for (const im of images) {
    o.push(0x21, 0xf9, 4, 9); mot(Math.round(100 / ips)); o.push(0, 0, 0x2c, 0, 0, 0, 0); mot(W); mot(T); o.push(0, bits);
    const ind = new Uint8Array(L * H); for (let i = 0; i < ind.length; i++) if (im[i * 4 + 3] > 127) ind[i] = palette.get(cle(im, i * 4));
    const fin = 1 << bits, dico = new Map(), sortie = []; let taille = bits + 1, suivant = fin + 2, tampon = 0, nb = 0, prefixe = -1;
    const emettre = c => { tampon |= c << nb; nb += taille; while (nb >= 8) { sortie.push(tampon & 255); tampon >>>= 8; nb -= 8; } };
    emettre(fin);
    for (let y = 0; y < T; y++) for (let x = 0; x < W; x++) {
      const p = ind[Math.floor(y / k) * L + Math.floor(x / k)]; if (prefixe < 0) { prefixe = p; continue; }
      const suite = prefixe << 8 | p, d = dico.get(suite); if (d !== undefined) { prefixe = d; continue; }
      emettre(prefixe); if (suivant < 4096) { if (suivant === 1 << taille) taille++; dico.set(suite, suivant++); } else { emettre(fin); dico.clear(); taille = bits + 1; suivant = fin + 2; } prefixe = p;
    }
    emettre(prefixe); if (suivant === 1 << taille && taille < 12) taille++; emettre(fin + 1); if (nb) sortie.push(tampon & 255);
    for (let i = 0; i < sortie.length; i += 255) { const b = sortie.slice(i, i + 255); o.push(b.length, ...b); } o.push(0);
  }
  o.push(0x3b); return new Uint8Array(o);
}
function telecharger(blob, nom) { const u = URL.createObjectURL(blob); Object.assign(document.createElement('a'), {href: u, download: nom}).click(); setTimeout(() => URL.revokeObjectURL(u), 60000); }
const nomFichier = (s, defaut) => sans(s).replace(/[^a-z0-9]+/g, '-').replace(/^-|-$/g, '') || defaut;
