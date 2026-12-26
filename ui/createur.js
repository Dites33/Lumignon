'use strict';
// --- Créateur d'effets : des motifs en couches, dessinés par le moteur comme les autres effets ---
const MOTIFS = [['uni', 'Couleur qui change'], ['degrade', 'Dégradé'], ['bandes', 'Bandes'], ['vague', 'Vague'], ['comete', 'Comètes'], ['spirale', 'Spirale'], ['anneaux', 'Anneaux'], ['scintille', 'Scintillement'], ['flamme', 'Flammes'], ['plasma', 'Plasma'], ['pluie', 'Pluie'], ['image', 'Image ou GIF'], ['texte', 'Texte'], ['compteur', 'Heure ou compteur']];
const SENS = [['haut', 'Vers le haut'], ['bas', 'Vers le bas'], ['droite', 'Vers la droite'], ['gauche', 'Vers la gauche']];
const MELANGES = [['normal', 'Par-dessus'], ['ajout', 'Lumières ajoutées'], ['clair', 'Garder le plus clair'], ['filtre', 'Filtre de couleur']];
const PALETTES = [['#ff9632', '#ffd27a', '#ff5a1f'], ['#ff2a2a', '#1fbf4a', '#ffffff'], ['#2a5cff', '#8fd0ff', '#ffffff'], ['#ff2ad4', '#7a2aff', '#2ae0ff'], ['#ff0000', '#ffc800', '#00d060', '#0090ff', '#a000ff'], ['#ffb347', '#ff3b6b', '#5b2bff'], ['#00e5a0', '#0077ff', '#b0ff5a']];
const couche = (motif, couleurs, x = {}) => ({motif, couleurs, vitesse: 1, taille: 5, sens: 'haut', force: 100, melange: 'normal', ...x});
const neuve = () => ({id: '', nom: tr('Mon effet'), duree: 8, couches: [couche('degrade', ['#ff5a1f', '#ffb347', '#ff2a6b']), couche('scintille', ['#ffffff', '#ffd27a'], {vitesse: 3, taille: 4, force: 70, melange: 'ajout'})]});
let atelier = null, modifie = false, vueGenre = null, demandeAp = 0, tAp;
const auHasard = l => l[Math.floor(Math.random() * l.length)];

function surprise() {
  const p = auHasard(PALETTES), fonds = ['degrade', 'spirale', 'plasma', 'anneaux', 'vague', 'bandes'], dessus = ['scintille', 'comete', 'pluie', 'vague'], n = () => 1 + Math.floor(Math.random() * 3), t = () => 2 + Math.floor(Math.random() * 8);
  atelier.couches = [couche(auHasard(fonds), [...p], {vitesse: n(), taille: t(), sens: auHasard(SENS)[0], force: 60 + 10 * n()}),
    couche(auHasard(dessus), Math.random() < .5 ? ['#ffffff'] : auHasard(PALETTES).slice(0, 2), {vitesse: n() + 1, taille: t(), sens: auHasard(SENS)[0], melange: auHasard(['ajout', 'clair'])})];
}
function apercuAtelier(vite) {
  clearTimeout(tAp); mesure?.abort(); const n = ++demandeAp;
  if (atelier.couches.some(k => k.motif === 'image' && !k.image)) { $('#ap-err').textContent = tr('Choisir une image ou un GIF'); return; }
  tAp = setTimeout(async () => {
    try { const d = await api('apercu', {creation: atelier, genre: vueGenre}); if (n === demandeAp && $('#ap')) { Apercus.montrer($('#ap'), d); $('#ap-err').textContent = ''; mesurer(n); } }
    catch (e) { if (n === demandeAp && $('#ap-err')) $('#ap-err').textContent = e.message; }
  }, vite ? 0 : 160);
}
// mesurer prévient quand le brouillon clignote trop vite, et propose de le calmer.
let mesure; // une mesure à la fois : la suivante arrête celle en cours
async function mesurer(n) {
  mesure?.abort(); const m = mesure = new AbortController();
  const z = $('#ap-vif'); let r; try { r = await api('eclats', {creation: atelier}, m.signal); } catch { return; }
  if (n !== demandeAp || !z.isConnected) return;
  z.innerHTML = r.eclats <= r.max ? '' : `<span>${tr`Cet effet peut clignoter trop vite : jusqu’à ${r.eclats} éclats par seconde.`}</span><button class="btn p" id="ap-doux">${tr('Le calmer')}</button>`;
  if ($('#ap-doux')) $('#ap-doux').onclick = async () => {
    $('#ap-doux').disabled = true; let d; try { d = await api('eclats', {creation: atelier, adoucir: true}, m.signal); } catch (e) { if (!m.signal.aborted) { avis(e.message); $('#ap-doux').disabled = false; } return; }
    if (n !== demandeAp || !z.isConnected) return; // modifié pendant le calcul
    atelier.duree = d.creation.duree; atelier.couches.forEach((k, i) => k.vitesse = d.creation.couches[i].vitesse);
    modifie = true; const h = $('#page').scrollTop; dessinerAtelier(); $('#page').scrollTop = h;
    avis(d.eclats <= d.max ? tr('Effet ralenti : il reste sous trois éclats par seconde.') : tr('Effet ralenti, mais encore vif. Le mode doux, dans les réglages, l’adoucira.'));
  };
}
// Couche « Heure ou compteur » : la fin d'un compte à rebours est une date, ou « +600 » secondes à partir du lancement.
const champsCompteur = (k, i) => `<div class="rang" style="margin-top:14px"><select data-kc="${i}" aria-label="${tr('Afficher')}">${[['heure', tr('L’heure')], ['rebours', tr('Un compte à rebours')], ['chrono', tr('Un chronomètre')]].map(([v, n]) => `<option value="${v}" ${v === k.compteur ? 'selected' : ''}>${n}</option>`).join('')}</select>
  ${k.compteur !== 'rebours' ? '' : `<select data-kd="${i}" aria-label="${tr('Fin du compte à rebours')}"><option value="">${tr('Pendant')}</option><option value="1" ${k.but[0] === '+' ? '' : 'selected'}>${tr('Jusqu’au')}</option></select>${k.but[0] === '+' ? `<input type="number" data-km="${i}" min="1" max="5999" value="${Math.round(k.but.slice(1) / 60)}" style="width:100px" aria-label="${tr('Minutes')}"> min` : `<input type="datetime-local" data-kt="${i}" value="${esc(k.but)}" aria-label="${tr('Date et heure')}">`}`}</div>
  <p class="doux petit" style="margin-top:8px">${tr('Une couleur par chiffre. L’affichage se lit sur un rideau, et Lumignon doit rester ouvert. Un compteur part quand vous lancez l’effet.')}</p>`;
function lierCompteurs(c, ch) {
  $$('[data-kc]').forEach(x => x.onchange = () => { c.couches[x.dataset.kc].compteur = x.value; c.couches[x.dataset.kc].but ||= '+600'; ch(true); });
  $$('[data-kd]').forEach(x => x.onchange = () => { c.couches[x.dataset.kd].but = x.value ? versDate(new Date(Date.now() + 864e5)) + 'T00:00' : '+600'; ch(true); });
  $$('[data-km]').forEach(x => x.onchange = () => { x.value = Math.min(5999, Math.max(1, Math.round(+x.value || 10))); c.couches[x.dataset.km].but = '+' + x.value * 60; ch(); });
  $$('[data-kt]').forEach(x => x.onchange = () => { if (x.value) { c.couches[x.dataset.kt].but = x.value.slice(0, 16); ch(); } });
}
async function quitterAtelier() {
  if ((modifie || dessin?.modifie) && !await confirmer(tr('Abandonner les changements ?'), tr('Cet effet n’est pas enregistré.'), tr('Abandonner'))) return false;
  modifie = false; dessin = null; return true;
}
function vueCreateur() {
  const l = E.creations;
  if (!atelier) atelier = l.length ? copie(l[0]) : neuve();
  if (!modifie && atelier.id) { const x = l.find(c => c.id === atelier.id); atelier = x ? copie(x) : l.length ? copie(l[0]) : neuve(); }
  if (!vueGenre) vueGenre = E.appareils[0]?.genre || 'arbre';
  $('#panneau').innerHTML = `<div class="ptete"><h1>${tr('Mes effets')}</h1><button class="rond" id="k-imp" title="${tr('Ouvrir un effet reçu')}" aria-label="${tr('Ouvrir un effet reçu')}">${ico('dossier')}</button><button class="rond" id="plus" title="${tr('Nouvel effet')}" aria-label="${tr('Nouvel effet')}">${ico('plus')}</button></div>
    <div class="liste">${l.map(c => `<button class="ligne" data-k="${esc(c.id)}" ${c.id === atelier.id ? 'aria-current="true"' : ''}><canvas class="mini" data-ap="${esc(vueGenre + '/' + c.id)}" aria-hidden="true"></canvas><span class="t"><b>${esc(c.nom)}</b><small>${c.couches.length === 1 ? tr('1 couche') : tr`${c.couches.length} couches`}</small></span></button>`).join('')}</div>`;
  $$('[data-k]').forEach(b => b.onclick = async () => { if (await quitterAtelier()) { atelier = copie(l.find(c => c.id === b.dataset.k)); rendre(); } });
  $('#plus').onclick = async () => { if (await quitterAtelier()) { atelier = neuve(); rendre(); $('#k-nom').select(); } };
  $('#k-imp').onclick = importer;
  dessin ? dessinerDessin() : dessinerAtelier();
}
function dessinerAtelier() {
  const c = atelier, page = $('#page'), opt = (l, v) => l.map(([k, n]) => `<option value="${k}" ${k === v ? 'selected' : ''}>${tr(n)}</option>`).join('');
  const curseur = (i, k, n, min, max, v, aide = '') => `<label class="reglette" title="${aide}"><span>${n}</span><input type="range" data-n="${i},${k}" min="${min}" max="${max}" value="${v}"><span class="num">${v}</span></label>`;
  page.innerHTML = `<div class="dedans"><input class="titre-edit" type="text" id="k-nom" value="${esc(c.nom)}" maxlength="40" aria-label="${tr('Nom de l’effet')}">
    <div class="atelier"><canvas id="ap" aria-hidden="true"></canvas><div class="rang"><div class="seg">${C.genres.map(g => `<button data-vg="${g.id}" aria-pressed="${g.id === vueGenre}">${esc(g.nom)}</button>`).join('')}</div>
      <label class="reglette"><span>${tr('Durée')}</span><input type="range" id="k-dur" min="4" max="20" value="${c.duree}"><span class="num">${c.duree} s</span></label><button class="btn" id="k-hasard">${ico('melange')}${tr('Surprise')}</button></div><p class="doux petit" id="ap-err" role="alert"></p><div class="eclats" id="ap-vif" role="status"></div></div>
    ${c.couches.map((k, i) => `<div class="carte couche"><div class="rang" style="justify-content:space-between"><div class="rang"><b>${i ? tr`Couche ${i + 1}` : tr('Fond')}</b><select data-s="${i},motif" aria-label="${tr('Motif')}">${opt(MOTIFS, k.motif)}</select>${i ? `<select data-s="${i},melange" aria-label="${tr('Mélange')}">${opt(MELANGES, k.melange)}</select>` : ''}</div>
      <div class="rang"><button class="rond" data-mv="${i},-1" ${i ? '' : 'disabled'} aria-label="${tr('Monter')}">${ico('haut')}</button><button class="rond" data-mv="${i},1" ${i < c.couches.length - 1 ? '' : 'disabled'} aria-label="${tr('Descendre')}">${ico('bas')}</button><button class="rond" data-sup="${i}" ${c.couches.length > 1 ? '' : 'disabled'} aria-label="${tr('Retirer la couche')}">${ico('poubelle')}</button></div></div>
      ${k.motif === 'image' ? `<div class="rang" style="margin-top:14px"><button class="btn" data-img="${i}">${ico('dossier')}${k.image ? tr('Changer d’image') : tr('Choisir une image ou un GIF')}</button><button class="btn" data-des="${i}">${ico('pinceau')}${tr('Dessiner')}</button>${k.image ? `<button class="btn" data-rep="${i}">${tr('Modifier le dessin')}</button>` : ''}<select data-cadre aria-label="${tr('Cadrage')}">${opt([['remplir', 'Remplir'], ['entiere', 'Image entière']], memo.lire('cadre', 'remplir'))}</select><span class="doux petit">${tr('Le rendu est le plus net sur un rideau. Les images simples et contrastées passent le mieux.')}</span></div>`
        : `${k.motif === 'texte' ? `<div class="rang" style="margin-top:14px"><input type="text" data-tx="${i}" value="${esc(k.texte)}" maxlength="80" style="flex:1;min-width:240px" aria-label="${tr('Texte qui défile')}"></div><p class="doux petit" style="margin-top:8px">${tr('Une couleur par lettre. Le texte se lit sur un rideau ; ailleurs, seules ses couleurs passent.')}</p>` : ''}${k.motif === 'compteur' ? champsCompteur(k, i) : ''}<div class="groupe" style="margin-top:14px">${k.couleurs.map((x, j) => `<span class="teinte"><input type="color" data-cl="${i},${j}" value="${esc(x)}" aria-label="${tr`Couleur ${j + 1}`}">${k.couleurs.length > 1 ? `<button data-cs="${i},${j}" aria-label="${tr`Retirer la couleur ${j + 1}`}">×</button>` : ''}</span>`).join('')}${k.couleurs.length < 6 ? `<button class="rond" data-cp="${i}" title="${tr('Ajouter une couleur')}" aria-label="${tr('Ajouter une couleur')}">${ico('plus')}</button>` : ''}</div>`}
      <div class="reglettes">${k.motif === 'compteur' ? '' : curseur(i, 'vitesse', tr('Vitesse'), 0, 10, k.vitesse, tr('0 : immobile'))}${['uni', 'flamme', 'texte', 'compteur'].includes(k.motif) ? '' : curseur(i, 'taille', tr('Taille'), 1, 10, k.taille)}${curseur(i, 'force', tr('Force'), 5, 100, k.force)}
      ${['uni', 'scintille', 'flamme', 'plasma', 'texte', 'compteur'].includes(k.motif) ? '' : `<label class="reglette"><span>${tr('Sens')}</span><select data-s="${i},sens">${opt(SENS, k.sens)}</select></label>`}</div></div>`).join('')}
    <button class="btn" id="k-couche" ${c.couches.length >= 5 ? 'disabled' : ''}>${ico('plus')}${tr('Ajouter une couche')}</button>
    ${E.appareils.length ? `<div class="carte" style="margin-top:20px"><h2>${tr('Lancer sur')}</h2><div class="rang" style="margin-top:14px;justify-content:space-between"><div class="groupe">${E.appareils.map(a => `<button class="puce" data-c="${esc(a.id)}" aria-pressed="${a.id === choixApp || E.appareils.length === 1}">${esc(a.nom)}</button>`).join('')}</div><button class="btn fort" id="k-go">${ico('jouer')}${tr('Enregistrer et lancer')}</button></div></div>` : '<br><br>'}
    <div class="rang" style="justify-content:space-between"><div class="rang">${c.id ? `<button class="btn danger" id="k-sup">${ico('poubelle')}${tr('Supprimer')}</button><button class="btn" id="k-dup">${tr('Dupliquer')}</button><button class="btn" id="k-exp">${tr('Partager')}</button>` : ''}</div><button class="btn fort" id="k-ok">${tr('Enregistrer')}</button></div>
    <p class="doux petit" style="margin-top:18px">${tr('Vos effets apparaissent avec les autres, dans « Mes effets » : guirlandes, playlists, horaires, dates et téléphone.')}</p></div>`;
  $('#k-ok').disabled = !!c.id && !modifie;
  const ch = (redessin) => { modifie = true; $('#k-ok').disabled = false; if (redessin) { const h = page.scrollTop, f = document.activeElement, d = f && [...f.attributes].find(x => x.name.startsWith('data-')); dessinerAtelier(); page.scrollTop = h; if (d) $(`#page [${d.name}="${CSS.escape(d.value)}"]`)?.focus({preventScroll: true}); } else apercuAtelier(); };
  const ij = s => s.split(',');
  $('#k-nom').oninput = e => { c.nom = e.target.value; modifie = true; $('#k-ok').disabled = false; };
  $('#k-dur').oninput = e => { c.duree = +e.target.value; e.target.nextElementSibling.textContent = c.duree + ' s'; ch(); };
  $('#k-hasard').onclick = () => { surprise(); ch(true); };
  $$('[data-vg]').forEach(b => b.onclick = () => { vueGenre = b.dataset.vg; $$('[data-vg]').forEach(x => x.setAttribute('aria-pressed', x === b)); apercuAtelier(true); });
  $$('[data-n]').forEach(x => x.oninput = () => { const [i, k] = ij(x.dataset.n); c.couches[i][k] = +x.value; x.nextElementSibling.textContent = x.value; ch(); });
  $$('#page [data-s]').forEach(x => x.onchange = () => { const [i, k] = ij(x.dataset.s), l = c.couches[i]; l[k] = x.value; if (k === 'motif') { if (x.value === 'image') Object.assign(l, {taille: 10, vitesse: 1}); if (x.value === 'texte') { Object.assign(l, {texte: l.texte || tr('JOYEUX NOEL'), vitesse: 3, melange: 'normal', force: 100}); vueGenre = 'rideau'; } if (x.value === 'compteur') { Object.assign(l, {compteur: l.compteur || 'heure', but: l.but || '+600', melange: 'normal', force: 100}); vueGenre = 'rideau'; } } ch(k === 'motif'); });
  lierCompteurs(c, ch);
  $$('[data-tx]').forEach(x => x.oninput = () => { c.couches[x.dataset.tx].texte = x.value; ch(); });
  $$('[data-cl]').forEach(x => x.oninput = () => { const [i, j] = ij(x.dataset.cl); c.couches[i].couleurs[j] = x.value; ch(); });
  $$('[data-cs]').forEach(x => x.onclick = () => { const [i, j] = ij(x.dataset.cs); c.couches[i].couleurs.splice(j, 1); ch(true); });
  $$('[data-cp]').forEach(x => x.onclick = () => { c.couches[x.dataset.cp].couleurs.push(auHasard(auHasard(PALETTES))); ch(true); });
  $$('[data-mv]').forEach(x => x.onclick = () => { const [i, d] = ij(x.dataset.mv).map(Number), l = c.couches; [l[i], l[i + d]] = [l[i + d], l[i]]; ch(true); });
  $$('[data-sup]').forEach(x => x.onclick = () => { c.couches.splice(+x.dataset.sup, 1); ch(true); });
  $$('[data-cadre]').forEach(x => x.onchange = () => memo.ecrire('cadre', x.value));
  $$('[data-img]').forEach(x => x.onclick = async () => {
    const f = await fichier('image/*'); if (!f) return;
    x.disabled = true; $('#ap-err').textContent = tr('Conversion…');
    try { const r = await convertir(f, memo.lire('cadre', 'remplir')); Object.assign(c.couches[+x.dataset.img], {image: r.id, grille: false}, r.n > 1 ? {vitesse: r.tours} : {}); if (r.n > 1) c.duree = r.duree; ch(true); }
    catch { $('#ap-err').textContent = tr('Cette image est illisible.'); x.disabled = false; }
  });
  $$('[data-des]').forEach(x => x.onclick = () => nouveauDessin(+x.dataset.des)); $$('[data-rep]').forEach(x => x.onclick = () => reprendreDessin(+x.dataset.rep));
  $('#k-couche').onclick = () => { c.couches.push(couche('scintille', ['#ffffff'], {vitesse: 2, melange: 'ajout'})); ch(true); };
  $$('[data-c]').forEach(b => b.onclick = () => b.setAttribute('aria-pressed', b.getAttribute('aria-pressed') !== 'true'));
  const garder = async () => {
    const avant = new Set(E.creations.map(x => x.id));
    if (!await faire('creation', c, {tout: false})) return false;
    atelier = copie(E.creations.find(x => c.id ? x.id === c.id : !avant.has(x.id))); modifie = false; rendre(); return true;
  };
  $('#k-ok').onclick = async () => { if (await garder()) avis(tr('Effet enregistré.')); };
  if ($('#k-go')) $('#k-go').onclick = async () => {
    const ids = $$('[data-c][aria-pressed=true]').map(b => b.dataset.c); if (!ids.length) return avis(tr('Choisissez au moins une guirlande.'));
    if ((modifie || !c.id) && !await garder()) return;
    jouer({type: 'effet', id: 'arbre/' + atelier.id}, ids); avis(tr('Chargement dans les guirlandes : cela peut prendre une minute.'));
  };
  if (c.id) {
    $('#k-dup').onclick = () => { atelier = {...copie(c), id: '', nom: tr`${c.nom} (copie)`.slice(0, 40)}; modifie = true; rendre(); };
    $('#k-exp').onclick = () => partager(c);
    $('#k-sup').onclick = async () => { if (await confirmer(tr`Supprimer « ${c.nom} » ?`, tr('Il sera aussi retiré de vos playlists et de vos horaires.'), tr('Supprimer'))) { modifie = false; atelier = null; faire('oublier', {id: c.id}); } };
  }
  apercuAtelier(true);
}

// --- Fichiers ---
function fichier(accept) {
  return new Promise(ok => { const i = Object.assign(document.createElement('input'), {type: 'file', accept}); i.onchange = () => ok(i.files[0]); i.oncancel = () => ok(null); i.click(); });
}
async function partager(c) {
  if (modifie) return avis(tr('Enregistrez d’abord vos changements.'));
  try {
    const p = await api('exporter?id=' + encodeURIComponent(c.id)), u = URL.createObjectURL(new Blob([JSON.stringify(p)], {type: 'application/json'}));
    Object.assign(document.createElement('a'), {href: u, download: (sans(c.nom).replace(/[^a-z0-9]+/g, '-').replace(/^-|-$/g, '') || 'effet') + '.lumignon'}).click();
    setTimeout(() => URL.revokeObjectURL(u), 60000); avis(tr('Fichier enregistré dans vos téléchargements. Envoyez-le à qui vous voulez : il s’ouvre dans Lumignon, « Mes effets ».'));
  } catch (e) { avis(e.message); }
}
async function importer() {
  if (!await quitterAtelier()) return;
  const f = await fichier('.lumignon,.json'); if (!f) return;
  let p; try { if (f.size > 3e6) throw 0; p = JSON.parse(await f.text()); } catch { return avis(tr('Ce fichier n\'est pas un effet Lumignon.')); }
  const avant = new Set(E.creations.map(x => x.id));
  if (await faire('importer', p, {tout: false})) { atelier = copie(E.creations.find(x => !avant.has(x.id))); rendre(); avis(tr`Effet « ${atelier.nom} » ajouté.`); }
}
// decouper réduit une image, ou les dessins d'un GIF, à L × H points. ratio : largeur d'un point, pour garder les proportions.
async function decouper(f, cadre, L, H, ratio = 1) {
  const MAX = 60, z = new OffscreenCanvas(L, H), x = z.getContext('2d', {willReadFrequently: true}); x.imageSmoothingQuality = 'high';
  const poser = (s, l, h) => {
    x.clearRect(0, 0, L, H); x.imageSmoothingEnabled = l !== L * 16 || h !== H * 16; // un dessin exporté d'ici revient point pour point
    if (!x.imageSmoothingEnabled) { x.drawImage(s, 0, 0, L, H); return x.getImageData(0, 0, L, H).data; }
    const k = Math[cadre === 'entiere' ? 'min' : 'max'](L * ratio / l, H / h), w = l * k / ratio; x.drawImage(s, (L - w) / 2, (H - h * k) / 2, w, h * k); return x.getImageData(0, 0, L, H).data;
  };
  if (f.size > 40e6) throw 0;
  const l = []; let secondes = 0;
  if (window.ImageDecoder && await ImageDecoder.isTypeSupported(f.type)) {
    const d = new ImageDecoder({data: await f.arrayBuffer(), type: f.type}); await d.tracks.ready; await d.completed;
    const nb = d.tracks.selectedTrack.frameCount, pas = Math.max(1, nb / MAX); let suivant = 0;
    for (let i = 0; i < Math.min(nb, 1500); i++) {
      const {image} = await d.decode({frameIndex: i}); secondes += (image.duration || 1e5) / 1e6;
      if (i >= suivant && l.length < MAX) { l.push(poser(image, image.displayWidth, image.displayHeight)); suivant += pas; }
      image.close();
    }
    d.close();
  } else { const b = await createImageBitmap(f); l.push(poser(b, b.width, b.height)); b.close(); }
  return {images: l, secondes};
}
async function garderPoints(l, L, H) {
  const o = new Uint8Array(l.length * L * H * 4); l.forEach((p, i) => o.set(p, i * L * H * 4));
  let s = ''; for (let i = 0; i < o.length; i += 8192) s += String.fromCharCode(...o.subarray(i, i + 8192));
  return (await api('image', {l: L, h: H, n: l.length, points: btoa(s)})).id;
}
// rythme : une boucle dure de 4 à 20 s, l'animation y passe un nombre entier de fois.
const rythme = secondes => { const tours = Math.min(10, Math.max(1, Math.ceil(4 / (secondes || 4)))); return {tours, duree: Math.min(20, Math.max(4, Math.round((secondes || 4) * tours)))}; };
async function convertir(f, cadre) {
  const {images, secondes} = await decouper(f, cadre, 32, 32);
  return {id: await garderPoints(images, 32, 32), n: images.length, ...rythme(secondes)};
}
