'use strict';
let E = null, C = null, vue = 'guirlandes', onglet = 'effets', section = 'apparence';
let choixApp = null, choixPl = null, choixRegle = null, brouillon = null, filtre = '';
const $ = (s, r = document) => r.querySelector(s), $$ = (s, r = document) => [...r.querySelectorAll(s)];
const esc = s => String(s ?? '').replace(/[&<>"']/g, c => ({'&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;'}[c]));
const sans = s => s.normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLowerCase();
// --- Langues : le français est la clé, langues.json donne l'anglais, l'allemand et l'espagnol ---
let MOTS = {}, MODELES_MOTS = [], C0 = null;
const LANGUES = [['fr', 'Français', 'fr-FR'], ['en', 'English', 'en-GB'], ['de', 'Deutsch', 'de-DE'], ['es', 'Español', 'es-ES']];
const langue = () => E?.langue || (LANGUES.find(l => navigator.language.startsWith(l[0])) || LANGUES[1])[0];
const regional = () => LANGUES.find(l => l[0] === langue())[2];
function tr(s, ...v) { // tr('texte') ou tr`texte ${valeur}`
  const k = typeof s === 'string' ? s : s.reduce((a, x, i) => a + (i ? `{${i - 1}}` : '') + x, '');
  return (MOTS[k]?.[LANGUES.findIndex(l => l[0] === langue()) - 1] ?? k.replace(/ ([?!:;»])/g, '\u00a0$1').replace(/« /g, '«\u00a0')).replace(/\{(\d)\}/g, (x, i) => v[i] ?? x);
}
function trs(s) { // message du moteur, toujours écrit en français
  if (!s || MOTS[s]) return s ? tr(s) : '';
  const p = s.match(/^(.+)( \(\d+\/\d+\))$/); if (p && MOTS[p[1]]) return tr(p[1]) + p[2];
  for (const [k, re] of MODELES_MOTS) { const m = s.match(re); if (m) return tr(k).replace(/\{(\d)\}/g, (_, i) => trs(m[+i + 1])); }
  return s;
}
async function chargerMots() {
  MOTS = await (await fetch('langues.json')).json();
  MODELES_MOTS = Object.keys(MOTS).filter(k => k.includes('{0}') && !k.startsWith('{0}')).sort((a, b) => b.length - a.length).map(k => [k, new RegExp('^' + k.replace(/[.*+?^$()|[\]\\]/g, '\\$&').replace(/\{\d\}/g, '(.*)') + '$', 's')]);
}
function traduireCatalogue() {
  document.documentElement.lang = langue();
  C = {...C0, genres: C0.genres.map(g => ({...g, nom: tr(g.nom)})), categories: C0.categories.map(c => tr(c)),
    effets: C0.effets.map(e => ({...e, nom: tr(e.nom), description: tr(e.description), categorie: tr(e.categorie)}))};
  if (!E?.creations.length) return;
  // Les effets de l'utilisateur rejoignent le catalogue, pour chaque type de guirlande.
  C.categories = [tr('Mes effets'), ...C.categories]; C.accords = {...C.accords};
  for (const c of E.creations) { const l = Object.fromEntries(C.genres.map(g => [g.id, g.id + '/' + c.id])); for (const [g, id] of Object.entries(l)) { C.effets.push({id, genre: g, nom: c.nom, description: '', categorie: tr('Mes effets'), duree: c.duree}); C.accords[id] = l; } }
}
// Les playlists fournies suivent la langue tant qu'on ne les a pas renommées.
const nomPl = p => !p ? '' : ['noel', 'doux', 'waouh', 'voyage'].includes(p.id) && MOTS[p.nom] ? tr(p.nom) : p.nom;
const memo = {lire(k, d) { try { return JSON.parse(localStorage.getItem(k)) ?? d; } catch { return d; } }, ecrire(k, v) { try { localStorage.setItem(k, JSON.stringify(v)); } catch {} }};
let avec = new Set(memo.lire('avec', []));

const I = {
  guirlande: '<path d="M12 3v3.500M9.500 6.500h5v2.500h-5zM9.500 9c-2.600 2-3.300 5-2 7.800C8.500 19 10.300 20.300 12 21.500c1.700-1.200 3.500-2.500 4.500-4.700 1.300-2.800.6-5.800-2-7.800"/>',
  playlists: '<path d="M4 6h11M4 11h11M4 16h6"/><path d="M15 14.500v6l5-3z"/>', horloge: '<circle cx="12" cy="12" r="8.500"/><path d="M12 7v5l3.500 2"/>',
  reglages: '<path d="M4 7h9M18 7h2M4 17h2M11 17h9"/><circle cx="15.500" cy="7" r="2.500"/><circle cx="8.500" cy="17" r="2.500"/>',
  plus: '<path d="M12 5v14M5 12h14"/>', tour: '<path d="M20 12a8 8 0 1 1-2.500-5.800L20 8.500"/><path d="M20 4v4.500h-4.500"/>', loupe: '<circle cx="11" cy="11" r="6.500"/><path d="m16 16 4 4"/>',
  marche: '<path d="M12 3v8"/><path d="M17.700 6.300a8 8 0 1 1-11.400 0"/>', lune: '<path d="M20 14.500A8.500 8.500 0 1 1 9.500 4a7 7 0 0 0 10.500 10.500z"/>',
  gomme: '<path d="m8.500 19-5-5 9.500-9.500 7 7L12.500 19zM8 9.500l7 7M8.500 19H20"/>', seau: '<path d="m11 4 8 8-7.500 7.500a1.500 1.500 0 0 1-2 0l-6-6a1.500 1.500 0 0 1 0-2z"/><path d="M3.500 12.500H18M20.500 16c1 1.500 1 3 0 3s-1-1.500 0-3z"/>', trait: '<path d="M5 19 19 5"/>', cadre: '<rect x="4.500" y="6" width="15" height="12"/>', plein: '<rect x="4.500" y="6" width="15" height="12" fill="currentColor"/>', pipette: '<path d="m13 7 4 4M4.500 19.500l1-4L14 7l3 3-8.500 8.500zM15.500 5.500l1-1a2 2 0 0 1 3 3l-1 1"/>', annuler: '<path d="M8.500 5 4 9.500 8.500 14"/><path d="M4 9.500h10a5.500 5.500 0 0 1 0 11h-3"/>', refaire: '<path d="M15.500 5 20 9.500 15.500 14"/><path d="M20 9.500H10a5.500 5.500 0 0 0 0 11h3"/>', croix: '<path d="M12 4v16M4 12h16"/>',
  soleil: '<circle cx="12" cy="12" r="4"/><path d="M12 3v2M12 19v2M3 12h2M19 12h2M5.600 5.600 7 7M17 17l1.400 1.400M5.600 18.400 7 17M17 7l1.400-1.400"/>',
  ecran: '<rect x="3.500" y="5" width="17" height="11" rx="2"/><path d="M9 20h6M12 16v4"/>', poubelle: '<path d="M5 7h14M10 7V4.500h4V7M7 7l.8 12.500h8.400L17 7"/>',
  haut: '<path d="m7 14 5-5 5 5"/>', bas: '<path d="m7 10 5 5 5-5"/>', jouer: '<path d="M8 5.500v13l10.500-6.500z"/>', lieu: '<path d="M12 21c5-5 7-8 7-11a7 7 0 1 0-14 0c0 3 2 6 7 11z"/><circle cx="12" cy="10" r="2.500"/>',
  pinceau: '<path d="M19.500 4.500c-4 1.500-8 5-9.500 8l1.500 1.500c3-1.500 6.500-5.500 8-9.500z"/><path d="M9 13.500c-2 0-3.300 1.300-3.300 3.200 0 1.300-.7 2.300-1.700 2.800 3.500.8 7-.5 7-3.500 0-1.300-.8-2.300-2-2.500z"/>',
  pause: '<path d="M8.500 6v12M15.500 6v12"/>', precedent: '<path d="M18 6v12l-9-6zM6 6v12"/>', suivant: '<path d="M6 6v12l9-6zM18 6v12"/>', fermer: '<path d="m7 7 10 10M17 7 7 17"/>',
  melange: '<path d="M4 7h3.500l8 10H20M4 17h3.500l2.200-2.800M13.300 9.800 15.500 7H20"/><path d="m17.500 4.500 2.500 2.500-2.500 2.500M17.500 14.500 20 17l-2.500 2.500"/>', volume: '<path d="M5 10v4h3l4 3.500v-11L8 10zM15.500 9.500a4 4 0 0 1 0 5M18 7a7.500 7.500 0 0 1 0 10"/>',
  dossier: '<path d="M3.500 18V6.500h6l2 2.500h9v9z"/>',
  ok: '<path d="m5 12.500 4.500 4.500L19 7.500"/>', soin: '<path d="M12 20s-7.500-4.500-7.500-10A4.300 4.300 0 0 1 12 7.300 4.300 4.300 0 0 1 19.500 10c0 5.500-7.500 10-7.500 10z"/><path d="M12 10.500v4M10 12.500h4"/>',
  aide: '<circle cx="12" cy="12" r="8.500"/><path d="M9.500 9.700a2.500 2.500 0 1 1 3.600 2.200c-.8.4-1.100.9-1.100 1.800M12 16.700h.01"/>',
  info: '<circle cx="12" cy="12" r="8.500"/><path d="M12 11v5.500M12 7.800h.01"/>',
  liste: '<path d="M9 7h11M9 12h11M9 17h11"/><path d="m3.500 7 1.200 1.200L7 5.800M3.500 12l1.200 1.200L7 10.800M3.500 17l1.200 1.200L7 15.800"/>',
  langue: '<circle cx="12" cy="12" r="8.500"/><path d="M3.500 12h17M12 3.500c5 5 5 12 0 17M12 3.500c-5 5-5 12 0 17"/>',
  telephone: '<rect x="7" y="3" width="10" height="18" rx="2.500"/><path d="M11 18h2"/>',
  palette: '<path d="M12 3.500a8.500 8.500 0 1 0 0 17c1.500 0 1.800-1 1.300-2-.8-1.700.2-3 2-3h2c2 0 3.200-1.300 3.200-3.500 0-5-4-8.500-8.500-8.500z"/><path d="M8 11h.01M11 7.500h.01M15.500 8.500h.01"/>',
  reseau: '<path d="M4 10a11.500 11.500 0 0 1 16 0M7 13.500a7 7 0 0 1 10 0"/><path d="M12 17.500h.01"/>', fenetre: '<rect x="3.500" y="5" width="17" height="14" rx="2.500"/><path d="M3.500 9.500h17"/>',
};
const ico = n => `<svg class="i" viewBox="0 0 24 24" aria-hidden="true">${I[n]}</svg>`;

// --- Échanges avec le moteur ---
async function api(route, corps, signal) {
  const r = await fetch('/api/' + route, corps === undefined ? {} : {method: 'POST', signal, headers: {'X-Lumignon': '1'}, body: JSON.stringify(corps)});
  const j = await r.json().catch(() => ({}));
  if (!r.ok) throw new Error(j.erreur ? trs(j.erreur) : tr('Lumignon ne répond pas.'));
  return j;
}
// Remplace l'état reçu sans changer les objets déjà affichés : un écran ouvert garde ses références.
let enregistrement = 0;
function recevoir(n, sondage) {
  if (E) {
    const garder = (k, fige) => { n[k] = n[k].map(x => { const v = E[k].find(o => o.id === x.id); return v ? (fige ? v : Object.assign(v, x)) : x; }); };
    garder('appareils'); garder('regles');
    if (enregistrement) n.playlists = E.playlists; else garder('playlists');
    if (sondage) n.reglages = E.reglages;
  }
  const avant = E && langue(), vieux = E?.creations || []; E = n;
  const change = JSON.stringify(vieux) !== JSON.stringify(n.creations);
  if (change) n.creations.forEach(c => { const v = vieux.find(x => x.id === c.id); if (v && JSON.stringify(v) !== JSON.stringify(c)) Apercus.oublier('/' + c.id); });
  if (C0 && (change || avant !== langue())) traduireCatalogue();
}
async function faire(route, corps, {tout = true} = {}) {
  try { recevoir(await api(route, corps)); tout ? rendre() : vivant(); relancer(); return true; }
  catch (e) { avis(e.message); return false; }
}
function avis(t) { const d = document.createElement('div'); d.textContent = t; const z = $('#avis'); z.append(d); if (z.matches(':popover-open')) z.hidePopover(); z.showPopover(); setTimeout(() => { d.remove(); if (!z.children.length) z.hidePopover(); }, 5200); } // au premier plan, même devant un dialogue
let minuterie;
function relancer() {
  clearTimeout(minuterie);
  const vif = E && (E.recherche || E.appareils.some(a => a.etape));
  minuterie = setTimeout(async () => {
    try {
      const avant = structure(); recevoir(await api('etat'), true);
      if (structure() !== avant && !$('#dialogue').open && !document.activeElement?.closest?.('#page input,#page select')) rendre(); else vivant();
    } catch {}
    relancer();
  }, vif ? 700 : 4000);
}
const structure = () => JSON.stringify([E.appareils.map(a => [a.id, a.nom, a.genre, a.ip, a.code, a.erreur, a.leds, a.enLigne || E.recherche || !!a.etape]), E.playlists.map(p => p.id), E.regles.map(r => [r.id, r.active]), E.dates.map(d => [d.regle, d.debut]), E.pause, E.soleil.lever, E.reglages, E.telephone, E.creations, E.declencheurs, E.commandes, E.ecoute]);

// --- Petits outils ---
const proposes = f => C.effets.filter(e => !e.id.endsWith('/decompte') && f(e)); // le compte à rebours ne sert qu'aux dates
const base = id => (id || '').replace(/[@=].*$/, ''); // un compteur porte son réglage : « rideau/chrono@… »
const effet = id => C.effets.find(e => e.id === base(id));
// Un effet qui suit l'horloge ne peut pas être une étape de playlist.
const enDirect = id => C.directs.includes(id) || E.creations.some(c => id === 'rideau/' + c.id && c.couches.some(k => k.motif === 'compteur'));
const nomGenre = g => C.genres.find(x => x.id === g)?.nom || g;
const app = id => E.appareils.find(a => a.id === id);
const heure = d => new Date(d).toLocaleTimeString(regional(), {hour: '2-digit', minute: '2-digit'});
function effetsDe(contenu, a) { // ce que joue réellement cette guirlande
  if (!contenu?.id) return [];
  if (contenu.type === 'effet') return [C.accords[base(contenu.id)]?.[a.genre]].filter(Boolean);
  return (E.playlists.find(p => p.id === contenu.id)?.etapes || []).map(e => e[a.genre]).filter(Boolean);
}
function nomContenu(c, a) {
  if (!c?.id && c?.type !== 'musique') return '';
  if (c.type === 'couleur') return c.id === 'soleil' ? tr('Blanc qui suit le soleil') : c.id[0] === 'k' ? tr`Blanc ${+c.id.slice(1)} K` : tr('Couleur unie');
  if (c.type === 'musique') return tr('Musique');
  if (c.type === 'playlist') { const p = E.playlists.find(p => p.id === c.id); return p ? nomPl(p) : tr('Playlist supprimée'); }
  return effet(a ? effetsDe(c, a)[0] : c.id)?.nom || '';
}
function etatTexte(a) {
  if (a.etape) return trs(a.etape);
  if (a.erreur) return a.code === 'memoire' ? tr('Mémoire pleine') : tr('Problème');
  if (!a.enLigne) return E.recherche ? tr('Recherche…') : tr('Hors ligne');
  if (!a.allume) return tr('Éteinte');
  return nomContenu(a.joue, a) || tr('Allumée');
}
const classePt = a => a.etape ? 'occ' : a.erreur ? 'err' : a.enLigne && a.allume ? 'on' : '';
const inter = (id, on, nom) => `<span class="inter"><input type="checkbox" id="${id}" ${on ? 'checked' : ''} aria-label="${esc(nom)}"><i></i></span>`;
const ecran = id => { // couleur d'écran d'un contenu « couleur », blancs compris
  if (id === 'soleil') id = 'k' + (E.soleil.blanc || 2700);
  if (id[0] !== 'k') return id; const t = +id.slice(1) / 100, v = x => Math.round(Math.min(255, Math.max(0, x)));
  return `rgb(255,${v(99.4708 * Math.log(t) - 161.1196)},${t > 19 ? v(138.5177 * Math.log(t - 10) - 305.0448) : 0})`;
};
const tailleRideau = a => a && a.genre === 'rideau' && a.leds || 0; // l’aperçu prend la grille du vrai rideau
const canvas = (id, a) => `<canvas data-ap="${esc(id)}" data-texte="${esc(a ? a.texte : '')}" data-leds="${tailleRideau(a)}" aria-hidden="true"></canvas>`;
function animer(r = document) { $$('canvas[data-ap]', r).forEach(c => c.dataset.ap ? Apercus.poser(c, c.dataset.ap, {texte: c.dataset.texte, leds: +c.dataset.leds || 0, centre: +c.dataset.centre || .5}) : Apercus.retirer(c)); }

function dialogue(html, large) {
  const d = $('#dialogue'), ouvert = d.open; d.className = large ? 'large' : ''; d.innerHTML = html;
  const t = $('h2', d); if (t) { t.id = 'd-titre'; t.tabIndex = -1; d.setAttribute('aria-labelledby', 'd-titre'); }
  if (!ouvert) d.showModal(); else t?.focus(); // le contenu a changé : le clavier et la lecture repartent du titre
  $$('[data-fermer]', d).forEach(b => b.onclick = () => d.close()); animer(d); return d;
}
$('#dialogue').addEventListener('click', e => { if (e.target.id === 'dialogue') e.target.close(); });
function confirmer(titre, texte, bouton) {
  return new Promise(ok => {
    const d = dialogue(`<h2>${esc(titre)}</h2><p>${esc(texte)}</p><div class="actions"><button class="btn" data-fermer>${tr('Annuler')}</button><button class="btn danger" id="oui">${esc(bouton)}</button></div>`);
    let r = false; $('#oui').onclick = () => { r = true; d.close(); }; d.addEventListener('close', () => ok(r), {once: true});
  });
}

// --- Cadre ---
function rendre() {
  const page = $('#page'), haut = page.scrollTop, liste = $('#panneau .liste')?.scrollTop, cle = [vue, onglet, section, choixApp, choixPl, choixRegle, choixBouton, choixProduit].join();
  const f = document.activeElement, m = f?.closest?.('#page,#panneau,#rail') && [...f.attributes].find(x => x.name === 'id' || x.name.startsWith('data-'));
  appliquerTheme(E.reglages.apparence); decor();
  $('#rail').innerHTML = `<img class="logo" src="logo.svg" alt="Lumignon">` +
    [['guirlandes', 'guirlande', tr('Guirlandes')], ['playlists', 'playlists', tr('Playlists')], ['createur', 'pinceau', tr('Créer')], ['programme', 'horloge', tr('Horaires')], ['produits', 'liste', tr('Produits')]].map(([v, i, n]) =>
      `<button data-v="${v}" ${vue === v || v === 'programme' && vue === 'boutons' ? 'aria-current="page"' : ''} title="${n}">${ico(i)}${n}</button>`).join('') +
    `<span class="vide"></span><button data-v="aide" ${vue === 'aide' ? 'aria-current="page"' : ''} title="${tr('Aide')}">${ico('aide')}${tr('Aide')}</button><button data-v="reglages" ${vue === 'reglages' ? 'aria-current="page"' : ''} title="${tr('Réglages')}">${ico('reglages')}${tr('Réglages')}</button>`;
  $$('#rail [data-v]').forEach(b => b.onclick = () => aller(b.dataset.v));
  ({guirlandes: vueGuirlandes, playlists: vuePlaylists, createur: vueCreateur, programme: vueProgramme, boutons: vueBoutons, produits: vueProduits, aide: vueAide, reglages: vueReglages})[vue]();
  barre(); animer(); vivant(); Lecteur.dessiner();
  if (E.illisible) page.insertAdjacentHTML('afterbegin', `<div class="note err" style="margin:0 0 20px">${tr('Le fichier des réglages existe mais Windows refuse sa lecture. Rien ne sera enregistré. Quittez Lumignon puis relancez-le.')}</div>`);
  if (m) $(`[${m.name}="${CSS.escape(m.value)}"]`)?.focus({preventScroll: true}); // la page est redessinée : le clavier reste au même endroit
  page.scrollTop = rendre.cle === cle ? haut : 0; rendre.cle = cle;
  if (rendre.vue === vue && liste) $('#panneau .liste').scrollTop = liste;
  rendre.vue = vue;
}
async function aller(v) {
  if (brouillon?.modifie && v !== 'programme' && !await confirmer(tr('Quitter sans enregistrer ?'), tr('Les changements de cet horaire seront perdus.'), tr('Quitter'))) return;
  if (v !== 'boutons' && !await quitterBouton()) return;
  if (v !== 'programme') brouillon = null;
  if (v === vue && v === 'produits') choixProduit = null; // un second clic ramène au sommaire
  vue = v; filtre = ''; rendre();
}
function barre() {
  const fil = {guirlandes: [tr('Guirlandes'), app(choixApp)?.nom], playlists: [tr('Playlists'), nomPl(E.playlists.find(p => p.id === choixPl))],
    createur: [tr('Mes effets'), atelier?.nom], programme: [tr('Horaires'), brouillon?.nom], boutons: [tr('Boutons'), bouton && (bouton.nom || nomCommande(bouton.source))], produits: [tr('Produits supportés'), tr(C.produits.find(p => idProduit(p) === choixProduit)?.nom || '')], aide: [tr('Aide'), AIDE?.find(c => c.id === choixAide)?.titre], reglages: [tr('Réglages'), tr(SECTIONS.find(s => s[0] === section)[1])]}[vue];
  const now = Date.now(), suite = E.agenda.filter(e => new Date(e.fin) > now)[0];
  const p = E.pause ? tr('Horaires en pause') : !suite ? '' : new Date(suite.debut) <= now ? tr`${suite.nom} jusqu’à ${heure(suite.fin)}` : `${suite.nom}, ${quand(suite.debut)}`;
  const cherche = ['produits', 'aide'].includes(vue) || vue === 'guirlandes' && choixApp && onglet === 'effets', quoi = vue === 'produits' ? tr('Rechercher un produit') : vue === 'aide' ? tr('Rechercher dans l’aide') : tr('Rechercher un effet');
  $('#barre').innerHTML = `<div class="fil">${fil[0]}${fil[1] ? ` / <b>${esc(fil[1])}</b>` : ''}</div>` +
    (p ? `<button class="pastille vers" id="vers">${ico('horloge')}${esc(p)}</button>` : '') +
    (E.essai ? `<button class="pastille" id="e-non">${ico('fermer')}${tr('Arrêter l’essai')}</button>` : '') +
    (suitMusique() ? `<button class="pastille" id="m-non">${ico('fermer')}${tr('Ne plus suivre la musique')}</button>` : '') +
    (cherche ? `<label class="recherche">${ico('loupe')}<input type="search" id="q" placeholder="${quoi}" aria-label="${quoi}" value="${esc(filtre)}"></label>` : '') +
    (vue === 'aide' ? '' : `<button class="rond" id="b-aide" title="${tr('Aide sur cet écran')}" aria-label="${tr('Aide sur cet écran')}">${ico('aide')}</button>`);
  if ($('#b-aide')) $('#b-aide').onclick = ouvrirAide;
  $('#barre').classList.toggle('vide', !E.essai && !suitMusique() && !cherche);
  if ($('#m-non')) $('#m-non').onclick = arreterMusique;
  if ($('#e-non')) $('#e-non').onclick = () => faire('essayer', {cibles: []}, {tout: false});
  if ($('#vers')) $('#vers').onclick = () => aller('programme');
  if (cherche) $('#q').oninput = e => { filtre = e.target.value; if (vue === 'produits') { vueProduits(); return animer(); } if (vue === 'aide') return vueAide(); contenuOnglet(app(choixApp)); animer(); vivant(); };
}
function quand(d) {
  const x = new Date(d), n = new Date(), j = Math.round((new Date(x).setHours(0, 0, 0, 0) - new Date(n).setHours(0, 0, 0, 0)) / 864e5);
  return j <= 0 ? heure(d) : j === 1 ? tr`demain à ${heure(d)}` : tr`${x.toLocaleDateString(regional(), {weekday: 'long'})} à ${heure(d)}`;
}
addEventListener('keydown', e => { if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k' && $('#q')) { e.preventDefault(); $('#q').focus(); } });

// --- Guirlandes ---
function vueGuirlandes() {
  if (!app(choixApp)) choixApp = (E.appareils.find(a => a.genre === 'arbre') || E.appareils[0])?.id || null;
  const pan = $('#panneau');
  pan.innerHTML = `<div class="ptete"><h1>${tr('Guirlandes')}</h1><button class="rond" id="plus" title="${tr('Ajouter par adresse')}" aria-label="${tr('Ajouter par adresse')}">${ico('plus')}</button>
    <button class="rond" id="cher" title="${tr('Chercher sur le réseau')}" aria-label="${tr('Chercher sur le réseau')}">${ico('tour')}</button></div><div class="liste">` +
    C.genres.map(g => { const l = E.appareils.filter(a => a.genre === g.id); return !l.length ? '' : `<h2>${esc(g.nom)}</h2>` + l.map(a =>
      `<button class="ligne" data-id="${esc(a.id)}" ${a.id === choixApp ? 'aria-current="true"' : ''}><canvas class="mini" data-ap="" data-mini aria-hidden="true"></canvas><span class="t"><b>${esc(a.nom)}</b><small data-etat></small></span><span class="pt" data-pt></span></button>`).join(''); }).join('') + (E.appareils.length ? aAssocier() : '') + '</div>';
  lierAssocier(); $('#plus').onclick = () => ajouter(); $('#cher').onclick = chercher;
  $$('.ligne[data-id]', pan).forEach(b => b.onclick = () => { choixApp = b.dataset.id; rendre(); });
  const a = app(choixApp), page = $('#page');
  if (!a) {
    page.innerHTML = `<div class="rien"><h2>${E.recherche ? tr('Recherche des guirlandes…') : tr('Aucune guirlande trouvée')}</h2><p style="max-width:52ch">${tr('Le PC doit être sur le même réseau que les guirlandes. Pour une lampe Govee ou Yeelight, activez « Contrôle LAN » dans l’appli de la marque.')}</p>${aAssocier()}
      <div class="rang"><button class="btn fort" id="c2">${ico('tour')}${tr('Chercher')}</button><button class="btn" id="p2">${ico('plus')}${tr('Ajouter par adresse')}</button><button class="btn" id="doc2">${ico('soin')}${tr('Trouver la cause')}</button></div></div>`;
    $('#c2').onclick = chercher; $('#p2').onclick = () => ajouter(); $('#doc2').onclick = () => docteur(); lierAssocier(); return;
  }
  const autres = E.appareils.filter(x => x.id !== a.id);
  page.innerHTML = `<div class="dedans"><section class="hero" data-hero="${esc(a.id)}"><canvas data-ap="" data-grand data-centre=".77" aria-hidden="true"></canvas><div class="txt">
      <span class="etat"><span class="pt" data-pt></span><span data-etat></span></span><h1>${esc(a.nom)}</h1>
      <div class="meta">${MARQUES[a.marque]} · ${esc(a.modele)}${a.leds ? ` · ${a.leds} LED` : ''} · ${esc(a.ip)}</div>
      <div class="rang"><button class="btn fort" id="rallumer">${ico('jouer')}<span></span></button><button class="btn" id="eteindre">${ico('marche')}${tr('Éteindre')}</button></div>
      <label class="lum">${ico('soleil')}<input type="range" min="1" max="100" value="${a.lumiere}" id="lum" aria-label="${tr('Luminosité')}"><span class="num" id="lumv">${a.lumiere} %</span></label></div></section>
    <div id="compteur"></div><div id="alerte"></div>
    ${autres.length ? `<div class="avec"><span class="doux">${tr('Accorder aussi')}</span><div class="groupe">${autres.map(x => `<button class="puce" data-avec="${esc(x.id)}" aria-pressed="${avec.has(x.id)}">${esc(x.nom)}</button>`).join('')}</div></div>` : ''}
    <div class="onglets" role="tablist">${[['effets', tr('Effets')], ['playlists', tr('Playlists')], ['reglages', tr('Réglages')]].map(([k, n]) => `<button role="tab" id="o-${k}" data-o="${k}" aria-selected="${onglet === k}" tabindex="${onglet === k ? 0 : -1}">${n}</button>`).join('')}</div>
    <div id="onglet" role="tabpanel" aria-labelledby="o-${onglet}"></div></div>`;
  $('#rallumer').onclick = () => a.dernier.id ? jouer(a.dernier) : (onglet = 'effets', rendre());
  $('#eteindre').onclick = () => faire('eteindre', {appareils: [a.id]}, {tout: false});
  $('#lum').oninput = e => $('#lumv').textContent = e.target.value + ' %';
  $('#lum').onchange = e => faire('lumiere', {appareil: a.id, valeur: +e.target.value}, {tout: false});
  $$('[data-avec]').forEach(b => b.onclick = () => { const i = b.dataset.avec; avec.has(i) ? avec.delete(i) : avec.add(i); memo.ecrire('avec', [...avec]); b.setAttribute('aria-pressed', avec.has(i)); });
  $$('[data-o]').forEach((b, i, l) => { b.onclick = () => { onglet = b.dataset.o; rendre(); }; b.onkeydown = e => { const n = {ArrowRight: 1, ArrowLeft: l.length - 1}[e.key]; if (n) { const s = l[(i + n) % l.length].dataset.o; onglet = s; rendre(); $('#o-' + s).focus(); } }; });
  const al = $('#alerte');
  if (a.code === 'memoire') {
    al.innerHTML = `<div class="note"><span>${esc(tr`${trs(a.erreur)} Il faut tous les effacer pour charger celui-ci.`)}</span><button class="btn p" id="forcer">${tr('Effacer et charger')}</button></div>`;
    $('#forcer').onclick = () => faire('jouer', {appareils: [a.id], contenu: demande[a.id] || a.dernier, forcer: true});
  } else if (a.erreur) al.innerHTML = `<div class="note err"><span>${esc(trs(a.erreur))}</span><button class="btn p" id="doc">${ico('soin')}${tr('Trouver la cause')}</button></div>`;
  else if (!a.enLigne && !E.recherche && !a.etape) al.innerHTML = `<div class="note"><span>${tr('Cette lampe ne répond pas.')}</span><button class="btn p" id="doc">${ico('soin')}${tr('Trouver la cause')}</button></div>`;
  else if (a.marque !== 'twinkly') al.innerHTML = `<div class="note"><span>${a.marque === 'wled' ? tr('Lumignon anime ces LED en direct. Si vous le quittez, WLED reprend son propre effet. Fermer la fenêtre n’arrête rien : Lumignon continue près de l’horloge.') : a.marque === 'ikea' ? (a.blanc ? tr('Cette lampe ne fait que du blanc. Un effet y devient un blanc fixe, plus chaud ou plus froid selon ses couleurs, si la lampe sait le régler. La luminosité, les horaires et les fondus fonctionnent.') : tr('Cette lampe suit les couleurs de l’effet lentement, en fondu, car la Dirigera relaie chaque ordre par radio. Pour animer la pièce, Lumignon doit rester ouvert.')) : ['yeelight', 'wiz'].includes(a.marque) ? tr('Lumignon anime cette lampe en direct. Éteignez-la d’ici : si vous l’éteignez avec une autre appli, l’animation la rallume. Fermer la fenêtre ne l’arrête pas.') : tr('Lumignon anime cette lampe en direct. Si vous le quittez, elle reste allumée sur sa dernière couleur, sans animation. Fermer la fenêtre ne l’arrête pas : il continue près de l’horloge.')}</span></div>`;
  if ($('#doc')) $('#doc').onclick = () => docteur(a.id);
  contenuOnglet(a);
}
const demande = {}; // dernier contenu demandé, pour le relancer après accord
function jouer(contenu, ids) {
  ids = ids || [choixApp, ...[...avec].filter(i => i !== choixApp && app(i))];
  const ok = ids.filter(i => ['couleur', 'musique'].includes(contenu.type) || effetsDe(contenu, app(i)).length);
  if (!ok.length) return avis(tr('Aucun effet prévu pour ces guirlandes.'));
  if (ok.length < ids.length) avis(tr('Une guirlande n’a pas d’effet prévu ici : elle ne change pas.'));
  ok.forEach(i => demande[i] = contenu);
  faire('jouer', {appareils: ok, contenu}, {tout: false});
}
// Le message se choisit au moment de lancer l'effet « Texte ».
function ecrireTexte(a) {
  const d = dialogue(`<h2>${tr('Texte qui défile')}</h2><p>${tr('Lettres, chiffres et ponctuation courante, ainsi que ♥. Les accents sont retirés.')}</p><form>
    <input type="text" id="t-texte" value="${esc(a.texte)}" maxlength="80" required style="width:100%" aria-label="${tr('Texte qui défile')}">
    <canvas id="t-ap" style="display:block;width:100%;height:230px;margin-top:16px;border-radius:14px;background:var(--nuit)" aria-hidden="true"></canvas>
    <div class="actions"><button type="button" class="btn" data-fermer>${tr('Annuler')}</button><button class="btn fort">${ico('jouer')}${tr('Afficher ce texte')}</button></div></form>`);
  const t = $('#t-texte', d), voir = () => { const c = $('#t-ap'); if (c) Apercus.poser(c, 'rideau/texte', {texte: t.value.trim(), leds: tailleRideau(a)}); };
  let attente; t.oninput = () => { clearTimeout(attente); attente = setTimeout(voir, 350); }; voir(); t.select();
  $('form', d).onsubmit = async e => {
    e.preventDefault(); const texte = t.value.trim(); if (!texte) return;
    d.close(); const x = app(a.id);
    if (x && (texte === x.texte || await faire('texte', {id: x.id, texte}))) jouer({type: 'effet', id: 'rideau/texte'});
  };
}
// --- Compte à rebours et chronomètre : le réglage suit l'identifiant de l'effet ---
const duree2 = s => [s / 3600, s / 60 % 60, s % 60].map(x => String(Math.floor(x)).padStart(2, '0')).slice(s < 3600 ? 1 : 0).join(':');
function reglerRebours(ids) {
  const j = new Date(Date.now() + 36e5), local = `${versDate(j)}T${String(j.getHours()).padStart(2, '0')}:${String(j.getMinutes()).padStart(2, '0')}`; let date = false;
  const d = dialogue(`<h2>${tr('Compte à rebours')}</h2><p>${tr('Il finit par un bouquet. Lumignon l’envoie en direct : il doit rester ouvert, même réduit près de l’horloge.')}</p><form><div class="seg">${[['', tr('Durée')], ['1', tr('Date et heure')]].map(([k, n]) => `<button type="button" data-q="${k}" aria-pressed="${!k}">${n}</button>`).join('')}</div>
    <div id="q-d" style="margin-top:18px"><div class="rang"><input type="number" id="q-m" min="0" max="5999" value="${memo.lire('rebours', 600) / 60 | 0}" style="width:110px" aria-label="${tr('Minutes')}"> min <input type="number" id="q-s" min="0" max="59" value="${memo.lire('rebours', 600) % 60}" style="width:84px" aria-label="${tr('Secondes')}"> s</div><div class="groupe" style="margin-top:14px">${[1, 5, 10, 15, 30, 60].map(m => `<button type="button" class="puce" data-qm="${m}">${m} min</button>`).join('')}</div></div>
    <div id="q-h" style="margin-top:18px" hidden><input type="datetime-local" id="q-t" value="${local}" aria-label="${tr('Date et heure')}"></div>
    <div class="actions"><button type="button" class="btn" data-fermer>${tr('Annuler')}</button><button class="btn fort">${ico('jouer')}${tr('Lancer')}</button></div></form>`);
  $$('[data-q]', d).forEach(b => b.onclick = () => { date = !!b.dataset.q; $$('[data-q]', d).forEach(x => x.setAttribute('aria-pressed', x === b)); $('#q-d').hidden = date; $('#q-h').hidden = !date; });
  $$('[data-qm]', d).forEach(b => b.onclick = () => { $('#q-m').value = b.dataset.qm; $('#q-s').value = 0; });
  $('form', d).onsubmit = e => {
    e.preventDefault(); const s = Math.round(+$('#q-m').value * 60 + +$('#q-s').value), fin = date ? new Date($('#q-t').value).getTime() : Date.now() + s * 1000;
    if (!(fin > Date.now())) return avis(date ? tr('Cette date est passée.') : tr('Choisissez une durée.'));
    if (!date) memo.ecrire('rebours', s); d.close(); jouer({type: 'effet', id: 'rideau/rebours@' + fin}, ids);
  };
}
function commandesCompteur(a) {
  const z = $('#compteur'), id = a.allume && a.joue.type === 'effet' ? a.joue.id : '', b = base(id), k = id + '|' + !!a.etape; if (!z || z.dataset.k === k) return;
  z.dataset.k = k; z.innerHTML = ''; if (!['rideau/chrono', 'rideau/rebours'].includes(b)) return;
  const chrono = b === 'rideau/chrono', r = id.slice(b.length), v = +r.slice(1), pause = r[0] === '=', ids = E.appareils.filter(x => x.allume && x.joue.id === id).map(x => x.id), va = s => jouer({type: 'effet', id: b + s}, ids);
  z.innerHTML = `<div class="note"><span>${pause ? (v ? tr`En pause à ${duree2(v)}` : tr('Prêt à partir')) : chrono ? tr('Le chronomètre tourne.') : r ? tr`Fin le ${new Date(v).toLocaleString(regional(), {dateStyle: 'medium', timeStyle: 'short'})}` : tr('Compte à rebours')}</span><div class="rang">${r ? `<button class="btn p" id="k-p">${ico(pause ? 'jouer' : 'pause')}${pause ? (v ? tr('Reprendre') : tr('Démarrer')) : tr('Pause')}</button>` : ''}<button class="btn p" id="k-z">${chrono ? tr('Remettre à zéro') : tr('Changer la durée')}</button></div></div>`;
  $$('button', z).forEach(x => x.disabled = !!a.etape);
  if ($('#k-p')) $('#k-p').onclick = () => { const s = Math.round((chrono ? Date.now() - v : v - Date.now()) / 1000); pause ? va('@' + (Date.now() + (chrono ? -v : v) * 1000)) : s > 0 ? va('=' + s) : avis(tr('Il est déjà terminé.')); };
  $('#k-z').onclick = () => chrono ? va('=0') : reglerRebours(ids);
}
function contenuOnglet(a) {
  const z = $('#onglet');
  if (onglet === 'effets') {
    const f = sans(filtre), l = proposes(e => e.genre === a.genre && (!f || sans(e.nom + ' ' + e.description).includes(f)));
    z.innerHTML = C.categories.map(c => { const m = l.filter(e => e.categorie === c); return !m.length ? '' : `<h2 class="cat">${esc(c)}</h2><div class="tuiles">${m.map(e => tuile(e, a)).join('')}</div>`; }).join('') || `<div class="rien">${tr('Aucun effet ne correspond.')}</div>`;
    if (!f && a.blanc) z.insertAdjacentHTML('beforeend', `<h2 class="cat">${tr('Blanc réglable')}</h2>`);
    if (!f && !a.blanc) z.insertAdjacentHTML('beforeend', `<h2 class="cat">${tr('Couleur unie')}</h2><div class="rang"><input type="color" id="c-uni" value="${esc(memo.lire('couleur', '#ff9632'))}" aria-label="${tr('Couleur unie')}"><button class="btn" id="c-ok">${ico('jouer')}${tr('Afficher cette couleur')}</button></div>`);
    if (!f) z.insertAdjacentHTML('beforeend', `<div class="rang" style="margin-top:14px"><input type="range" id="c-k" min="2000" max="6500" step="100" value="${memo.lire('kelvins', 2700)}" style="width:260px" aria-label="${tr('Blanc réglable')}"><span class="pastille" id="c-kv" style="color:#10131a"></span><button class="btn" id="c-ko">${ico('jouer')}${tr('Afficher ce blanc')}</button><button class="btn" id="c-so">${ico('soleil')}${tr('Suivre le soleil')}</button></div><p class="doux petit" style="margin-top:10px;max-width:70ch">${tr('Suivre le soleil : blanc chaud le matin et le soir, plus froid à midi. Lumignon le change peu à peu, tant qu’il reste ouvert.')}</p>`);
    if ($('#c-so')) $('#c-so').onclick = () => jouer({type: 'couleur', id: 'soleil'});
    if ($('#c-k')) { const v = () => { $('#c-kv').textContent = $('#c-k').value + ' K'; $('#c-kv').style.background = ecran('k' + $('#c-k').value); }; v(); $('#c-k').oninput = v; $('#c-ko').onclick = () => { memo.ecrire('kelvins', +$('#c-k').value); jouer({type: 'couleur', id: 'k' + $('#c-k').value}); }; }
    if (!f && a.marque !== 'ikea') { z.insertAdjacentHTML('beforeend', `<h2 class="cat">${tr('Musique')}</h2><div id="musique"></div>`); blocMusique(); }
    if ($('#c-ok')) $('#c-ok').onclick = () => { const id = $('#c-uni').value; memo.ecrire('couleur', id); jouer({type: 'couleur', id}); };
    $$('[data-e]', z).forEach(b => b.onclick = () => b.dataset.e === 'rideau/texte' ? ecrireTexte(a) : b.dataset.e === 'rideau/rebours' ? reglerRebours() : b.dataset.e === 'rideau/chrono' ? jouer({type: 'effet', id: 'rideau/chrono@' + Date.now()}) : jouer({type: 'effet', id: b.dataset.e}));
  } else if (onglet === 'playlists') {
    const l = E.playlists.filter(p => p.etapes.some(e => e[a.genre]));
    z.innerHTML = l.length ? `<div class="tuiles">${l.map(p => { const ef = p.etapes.map(e => e[a.genre]).filter(Boolean);
      return `<button class="tuile" data-p="${esc(p.id)}"><div class="duo">${ef.slice(0, 2).map(i => canvas(i, a)).join('')}</div><span><b>${esc(nomPl(p))}</b><small>${ef.length > 1 ? tr`${ef.length} effets, ${p.secondes} s chacun` : tr`1 effet, ${p.secondes} s`}</small></span></button>`; }).join('')}</div>` : `<div class="rien">${tr('Aucune playlist ne contient d’effet pour ce type de guirlande.')}</div>`;
    $$('[data-p]', z).forEach(b => b.onclick = () => jouer({type: 'playlist', id: b.dataset.p}));
  } else reglagesAppareil(z, a);
}
// --- Musique : trois sources au choix ---
const suitMusique = () => E.appareils.some(a => a.allume && a.joue.type === 'musique');
function blocMusique() {
  const z = $('#musique'), src = memo.lire('source', 'pc'), ancien = Lecteur.ancien();
  const [texte, actions] = {
    pc: [tr('Les guirlandes suivent ce que joue le PC : Spotify, Deezer, YouTube, un film… Choisissez la sortie du son dans Windows. Si une enceinte lit la musique toute seule, sans passer par le PC, prenez le micro.'), `<button class="btn" id="m-ok">${ico('jouer')}${tr('Suivre la musique')}</button>`],
    fichiers: [tr('Lumignon lit la musique d’un dossier : MP3, FLAC, WAV, OGG, Opus, M4A ou AAC. Laissez cette fenêtre ouverte, même réduite.'), Lecteur.pret() ? `<button class="btn" id="m-ok">${ico('jouer')}${tr('Suivre la musique')}</button><button class="btn" id="m-dos">${ico('dossier')}${tr('Choisir un autre dossier')}</button>`
      : (ancien ? `<button class="btn" id="m-anc">${ico('jouer')}${esc(tr`Reprendre « ${ancien} »`)}</button>` : '') + `<button class="btn" id="m-dos">${ico('dossier')}${tr('Choisir un dossier')}</button>`],
    micro: [tr('Les guirlandes suivent le son capté par le micro du PC. Le son n’est ni enregistré ni envoyé. Laissez cette fenêtre ouverte, même réduite.'), `<button class="btn" id="m-ok">${ico('jouer')}${tr('Suivre la musique')}</button>`],
  }[src];
  z.innerHTML = `<div class="groupe" style="margin-bottom:14px">${[['pc', tr('Son du PC')], ['fichiers', tr('Un dossier de musique')], ['micro', tr('Micro')]].map(([k, n]) => `<button class="puce" data-src="${k}" aria-pressed="${k === src}">${n}</button>`).join('')}</div>
    <p class="doux" style="max-width:70ch;margin-bottom:14px">${texte}</p><div class="rang">${actions}</div>
    ${src === 'micro' ? '' : `<label class="retard"><span>${tr('Retarder les lumières')}<small>${tr('Pour une enceinte Bluetooth, qui joue en retard : montez jusqu’à ce que la lumière tombe avec le son.')}</small></span><input type="range" id="m-ret" min="0" max="1000" step="20" value="${E.retardSon}"><span class="num" id="m-retv">${E.retardSon} ms</span></label>`}`;
  $$('[data-src]', z).forEach(b => b.onclick = () => { memo.ecrire('source', b.dataset.src); blocMusique(); $(`[data-src=${b.dataset.src}]`).focus(); });
  if ($('#m-ok')) $('#m-ok').onclick = () => suivreMusique(src);
  if ($('#m-dos')) $('#m-dos').onclick = async () => { if (await Lecteur.choisir()) { await suivreMusique('fichiers'); if ($('#musique')) blocMusique(); } };
  if ($('#m-anc')) $('#m-anc').onclick = async () => { if (await Lecteur.choisir(true)) { await suivreMusique('fichiers'); if ($('#musique')) blocMusique(); } };
  if ($('#m-ret')) { $('#m-ret').oninput = e => $('#m-retv').textContent = e.target.value + ' ms'; $('#m-ret').onchange = e => faire('retard', {valeur: +e.target.value}, {tout: false}); }
}
async function suivreMusique(src) {
  if (src === 'micro') try { await Musique.micro(); } catch { return avis(tr('Le micro est introuvable ou refusé. Vérifiez les autorisations de Windows.')); }
  else if (src === 'fichiers') try { await Lecteur.suivre(); } catch { return avis(tr('Ces fichiers ne peuvent pas être lus.')); }
  else Musique.arreter();
  jouer({type: 'musique', id: src === 'micro' ? '' : src});
}
function arreterMusique() {
  Musique.arreter(); const l = E.appareils.filter(a => a.joue.type === 'musique' && a.allume), re = l.filter(a => a.dernier.id), non = l.filter(a => !a.dernier.id);
  if (re.length) faire('jouer', {appareils: re.map(a => a.id), contenu: {type: 'reprendre', id: ''}}, {tout: false});
  if (non.length) faire('eteindre', {appareils: non.map(a => a.id)}, {tout: false});
}
const tuile = (e, a) => `<button class="tuile" data-e="${e.id}">${canvas(e.id, a)}<span><b>${esc(e.nom)}</b><small>${esc(e.description)}</small></span></button>`;

function reglagesAppareil(z, a) {
  const tw = a.marque === 'twinkly', r = a.genre === 'rideau', conseil = C.segments[a.modele];
  z.innerHTML = `<div class="carte"><h2>${tr('Cette guirlande')}</h2><p>${tr('Le type choisit les effets proposés.')}</p>
    <div class="champ"><div>${tr('Nom')}</div><input class="long" type="text" id="a-nom" value="${esc(a.nom)}" maxlength="40" aria-label="${tr('Nom')}"></div>
    <div class="champ"><div>${tr('Type')}</div><select class="long" id="a-genre" aria-label="${tr('Type')}">${C.genres.map(g => `<option value="${g.id}" ${g.id === a.genre ? 'selected' : ''}>${esc(g.nom)}</option>`).join('')}</select></div>
    ${r ? `<div class="champ"><div>${tr('Texte qui défile')}<small>${tr('Utilisé par l’effet « Texte ».')}</small></div><input class="long" type="text" id="a-texte" value="${esc(a.texte)}" maxlength="80" aria-label="${tr('Texte qui défile')}"></div>` : ''}
    <div class="champ"><div>${tr('Inverser le sens')}<small>${r ? tr('Si l’image est tête en bas.') : a.genre === 'arbre' ? tr('Si les effets partent de la cime.') : tr('Si les effets partent du mauvais bout.')}</small></div>${inter('a-inv', a.inverser, tr('Inverser le sens'))}</div>
    ${r ? `<div class="champ"><div>${tr('Effet miroir')}<small>${tr('Si le texte se lit à l’envers.')}</small></div>${inter('a-mir', a.miroir, tr('Effet miroir'))}</div>` : ''}
    ${tw ? `<div class="champ"><div>${tr('Libérer la mémoire sans demander')}<small>${tr('Une guirlande garde 16 effets au plus. S’il manque de la place, tous sont effacés, même ceux créés avec l’appli Twinkly.')}</small></div>${inter('a-place', a.faireDePlace, tr('Libérer la mémoire sans demander'))}</div>`
      : `${a.marque !== 'govee' ? '' : `<div class="champ"><div>${tr('Nombre de segments (expérimental)')}<small>${tr('Une couleur par segment, avec un mode que Govee ne documente pas. Mettez 0 si la lampe réagit mal : elle change alors de couleur en entier, et les effets ne défilent plus.')}${conseil ? ' ' + tr`Valeur conseillée pour ce modèle : ${conseil}.` : ''}</small></div><input type="number" id="a-seg" data-relance min="0" max="60" value="${a.segments}" style="width:96px" aria-label="${tr('Nombre de segments')}"></div>`}
        <div class="champ"><div>${tr('Teinte')}<small>${tr('À gauche plus froide, à droite plus chaude. Le changement se voit tout de suite sur l’effet en cours.')}</small></div><input type="range" id="a-teinte" min="-100" max="100" step="10" value="${a.teinte}" style="width:192px" aria-label="${tr('Teinte, de froide à chaude')}"></div>`}
    <div class="champ"><div>${tr('Vitesse des effets')}<small>${tr('L’effet en cours est relancé avec ce réglage. L’aperçu ne change pas.')}</small></div><label class="reglette"><input type="range" id="a-vit" data-relance min="50" max="200" step="10" value="${a.vitesse || 100}" aria-label="${tr('Vitesse des effets')}"><span class="num">${a.vitesse || 100} %</span></label></div>
    <div class="champ"><div>${tr('Intensité des couleurs')}<small>${tr('À gauche plus pastel, à droite plus vives.')}</small></div><label class="reglette"><input type="range" id="a-sat" data-relance min="50" max="150" step="10" value="${a.saturation || 100}" aria-label="${tr('Intensité des couleurs')}"><span class="num">${a.saturation || 100} %</span></label></div>
    <div class="champ"><div>${tr('Repérer cette guirlande')}<small>${tr('Sa lumière baisse et remonte trois fois.')}</small></div><button class="btn" id="a-rep">${tr('Repérer')}</button></div>
    </div><div class="rang"><button class="btn" id="a-doc">${ico('soin')}${tr('Vérifier cette lampe')}</button><button class="btn danger" id="a-ret">${ico('poubelle')}${tr('Retirer de Lumignon')}</button></div>`;
  const sauver = () => { const v = i => $('#' + i, z); return faire('appareil', {id: a.id, nom: v('a-nom').value, genre: v('a-genre').value, texte: v('a-texte')?.value ?? a.texte, inverser: v('a-inv').checked,
    miroir: v('a-mir')?.checked ?? a.miroir, faireDePlace: v('a-place')?.checked ?? a.faireDePlace, segments: +(v('a-seg')?.value ?? a.segments), teinte: +(v('a-teinte')?.value ?? a.teinte), vitesse: +v('a-vit').value, saturation: +v('a-sat').value}); };
  $$('input,select', z).forEach(i => i.onchange = sauver);
  $$('[data-relance]', z).forEach(i => { i.oninput = () => { if (i.type === 'range') i.nextElementSibling.textContent = i.value + ' %'; }; i.onchange = async () => { const j = {...a.joue}; if (await sauver() && a.allume && ['effet', 'playlist'].includes(j.type)) jouer(j, [a.id]); }; });
  $('#a-rep').onclick = async e => { const b = e.currentTarget; b.disabled = true; await faire('reperer', {id: a.id}, {tout: false}); b.disabled = false; };
  $('#a-doc').onclick = () => docteur(a.id);
  $('#a-ret').onclick = async () => { if (await confirmer(tr`Retirer « ${a.nom} » ?`, tr('Elle disparaît de la liste et des horaires. Une recherche la retrouvera si elle est allumée.'), tr('Retirer'))) faire('retirer', {id: a.id}); };
}
const aideMarque = m => ({
  twinkly: tr('Fermez l’appli Twinkly pendant l’ajout.'),
  govee: tr('Dans l’appli Govee Home, ouvrez les réglages de chaque lampe et activez « Contrôle LAN ». Si l’option n’apparaît pas, ce modèle ne se pilote pas par le réseau local.'),
  wled: tr('Rien à activer : tout contrôleur WLED du réseau est trouvé.'),
  lifx: tr('Rien à activer : les lampes LIFX en couleurs du réseau sont trouvées.'),
  nanoleaf: tr('Maintenez le bouton marche du contrôleur 5 à 7 secondes, jusqu’à ce que ses voyants clignotent, puis cliquez sur Associer. Les ampoules et rubans Essentials ne se pilotent pas.'),
  yeelight: tr('Dans l’appli Yeelight, ouvrez les réglages de la lampe et activez « Contrôle LAN ». Si Windows le demande, autorisez Lumignon sur le réseau privé : la lampe s’y connecte pour une animation fluide.'),
  ikea: tr('Il faut le boîtier Dirigera. Cliquez sur Associer, puis appuyez une fois sur le bouton placé sous le boîtier, dans la minute. Toutes ses lampes sont ajoutées.'),
  wiz: tr('Dans l’appli WiZ, laissez activée la communication locale. Seules les lampes en couleurs sont prises en charge.'),
})[m];
const aAssocier = () => !E.associer.length ? '' : `<h2>${tr('À associer')}</h2>${E.associer.map(x => `<button class="ligne" data-associer="${esc(x.ip)}" data-marque="${esc(x.marque)}"><span class="t"><b>${x.marque === 'ikea' ? 'IKEA Dirigera' : esc(MARQUES[x.marque])}</b><small>${esc(x.ip)}</small></span>${ico('plus')}</button>`).join('')}`;
const lierAssocier = () => $$('[data-associer]').forEach(b => b.onclick = () => ajouter(b.dataset.marque, b.dataset.associer));
async function chercher() {
  E.recherche = true; rendre(); relancer();
  const n = E.appareils.length; if (await faire('recherche', {})) avis(E.appareils.length > n ? tr('Nouvelle guirlande trouvée.') : E.appareils.length ? tr('Aucune nouvelle guirlande.') : tr('Aucune guirlande trouvée.'));
}
function ajouter(marque = 'twinkly', ip = '') {
  const d = dialogue(`<h2>${tr('Ajouter par adresse')}</h2><p>${tr('L’adresse se trouve dans l’appli de la marque ou dans la liste des appareils de votre box.')}</p><form><div class="rang">
    <select id="n-m" aria-label="${tr('Marque')}">${Object.entries(MARQUES).map(([k, n]) => `<option value="${k}" ${k === marque ? 'selected' : ''}>${n}</option>`).join('')}</select>
    <input type="text" id="n-ip" value="${esc(ip)}" placeholder="192.168.1.20" aria-label="${tr('Adresse IP')}" required pattern="\\d{1,3}(\\.\\d{1,3}){3}" title="${tr('Quatre nombres séparés par des points')}" style="flex:1"></div>
    <p id="n-aide" style="margin:14px 0 0"></p><div id="n-err" class="doux" style="margin-top:14px" role="alert"></div>
    <div class="actions"><button type="button" class="btn" data-fermer>${tr('Annuler')}</button><button class="btn fort">${tr('Ajouter')}</button></div></form>`);
  const aide = () => { const m = $('#n-m').value; $('#n-aide').textContent = aideMarque(m); $('.fort', d).textContent = ['nanoleaf', 'ikea'].includes(m) ? tr('Associer') : tr('Ajouter'); };
  $('#n-m').onchange = aide; aide();
  $('form', d).onsubmit = async e => {
    e.preventDefault(); const b = $('.fort', d); b.disabled = true; $('#n-err').textContent = $('#n-m').value === 'ikea' ? tr('Appuyez maintenant sur le bouton placé sous la Dirigera…') : tr('Connexion…');
    try { const avant = new Set(E.appareils.map(a => a.id)); recevoir(await api('ajouter', {marque: $('#n-m').value, ip: $('#n-ip').value})); choixApp = E.appareils.find(a => !avant.has(a.id))?.id || choixApp; d.close(); rendre(); }
    catch (x) { $('#n-err').textContent = x.message; b.disabled = false; }
  };
}
// Docteur : sans lampe, il demande d'abord laquelle.
function docteur(id) {
  if (!id) {
    const d = dialogue(`<h2>${tr('Quelle lampe pose problème ?')}</h2><form><div class="champ" style="border:0"><div>${tr('Lampe')}</div><select id="d-a" class="long" aria-label="${tr('Lampe')}">${E.appareils.map(a => `<option value="${esc(a.id)}">${esc(a.nom)}</option>`).join('')}<option value="">${tr('Elle n’est pas dans la liste')}</option></select></div>
      <div class="champ" id="d-l"><div>${tr('Marque')}</div><select id="d-m" class="long" aria-label="${tr('Marque')}">${Object.entries(MARQUES).map(([k, n]) => `<option value="${k}">${n}</option>`).join('')}</select></div>
      <div class="actions"><button type="button" class="btn" data-fermer>${tr('Annuler')}</button><button class="btn fort">${tr('Commencer')}</button></div></form>`);
    const v = () => $('#d-l').hidden = !!$('#d-a').value; $('#d-a').onchange = v; v();
    $('form', d).onsubmit = e => { e.preventDefault(); $('#d-a').value ? docteur($('#d-a').value) : examiner({marque: $('#d-m').value}); };
    return;
  }
  examiner({id});
}
async function examiner(q) {
  const a = q.id && app(q.id), marque = a ? a.marque : q.marque, tour = {};
  const d = dialogue(`<h2>${tr('Vérification en cours…')}</h2><p role="status">${tr('Lumignon interroge la lampe, puis le réseau si elle ne répond pas. Cela prend moins d’une minute.')}</p><div class="actions"><button class="btn" data-fermer>${tr('Annuler')}</button></div>`);
  d._tour = tour; d.addEventListener('close', () => { if (d._tour === tour) d._tour = null; rendre(); }, {once: true});
  let r, erreur; try { r = await api('docteur', q); } catch (e) { erreur = e.message; }
  if (d._tour !== tour) return; // fenêtre fermée entre-temps
  if (!r) { dialogue(`<h2>${tr('Vérification impossible')}</h2><p>${esc(erreur)}</p><div class="actions"><button class="btn" data-fermer>${tr('Fermer')}</button></div>`); return; }
  const signe = {ok: ['ok', tr('Bon')], attention: ['info', tr('À noter')], probleme: ['fermer', tr('Problème')]};
  dialogue(`${r.etat === 'ok' ? '' : `<p class="petit" style="margin:0 0 4px">${tr('Cause probable')}</p>`}<h2>${esc(trs(r.cause))}</h2><p><b>${tr('À essayer')}</b><br>${esc(trs(r.geste))}</p>${r.aide ? `<p>${aideMarque(marque)}</p>` : ''}
    <h3 class="doux petit">${tr('Ce qui a été vérifié')}</h3><ul class="constats">${r.etapes.map(x => `<li class="${x.etat}"><span role="img" aria-label="${signe[x.etat][1]}">${ico(signe[x.etat][0])}</span>${esc(trs(x.texte))}</li>`).join('')}</ul>
    <div class="actions"><button class="btn" id="d-copier">${tr('Copier le rapport')}</button><button class="btn" id="d-encore">${ico('tour')}${tr('Recommencer')}</button><button class="btn fort" data-fermer>${tr('Fermer')}</button></div><p class="doux petit" style="margin:12px 0 0">${tr('Le rapport ne contient ni adresse, ni nom de lampe, ni clé.')}</p>`);
  $('#d-encore').onclick = () => examiner(q);
  $('#d-copier').onclick = async () => {
    const l = ['Lumignon ' + C.version, [MARQUES[marque], a && a.modele, a && a.leds ? a.leds + ' LED' : '', a && a.segments ? tr`${a.segments} segments` : ''].filter(Boolean).join(', '), '',
      ...r.etapes.map(x => `- ${signe[x.etat][1]} : ${trs(x.texte)}`), '', `${tr('Cause probable')} : ${trs(r.cause)}`, `${tr('À essayer')} : ${trs(r.geste)}`];
    try { await navigator.clipboard.writeText(l.join('\n')); avis(tr('Rapport copié.')); } catch { avis(tr('La copie a échoué.')); }
  };
}
// Met à jour ce qui bouge, sans reconstruire la page.
function vivant() {
  if (!E) return;
  $('#cher')?.classList.toggle('tourne', E.recherche);
  if (Musique.source() && Musique.age() > 15000 && !E.appareils.some(a => a.etape || a.allume && a.joue.type === 'musique')) Musique.arreter(); // plus personne n'écoute : le micro s'éteint
  if ((!!$('#m-non') !== suitMusique() || !!$('#e-non') !== E.essai) && document.activeElement?.id !== 'q') barre();
  const poser = (r, a) => {
    $$('[data-etat]', r).forEach(x => x.textContent = etatTexte(a)); $$('[data-pt]', r).forEach(x => x.className = 'pt ' + classePt(a));
    const l = a.allume || a.etape ? effetsDe(a.joue, a) : [], id = l.length ? l[Math.floor(Date.now() / 12000) % l.length] : '';
    $$('[data-mini],[data-grand]', r).forEach(c => { c.dataset.ap = id; c.dataset.texte = a.texte; c.dataset.leds = tailleRideau(a); c.style.background = a.allume && a.joue.type === 'couleur' ? ecran(a.joue.id) : ''; }); animer(r);
  };
  $$('.ligne[data-id]').forEach(l => { const a = app(l.dataset.id); if (a) poser(l, a); });
  const h = $('[data-hero]'), a = h && app(h.dataset.hero);
  if (!a) return;
  poser(h, a);
  $('#rallumer span').textContent = !a.dernier.id ? tr('Choisir un effet') : a.allume ? tr('Relancer') : tr('Allumer'); $('#rallumer').disabled = !!a.etape; $('#eteindre').disabled = !a.allume || !!a.etape;
  if (document.activeElement !== $('#lum')) { $('#lum').value = a.lumiere; $('#lumv').textContent = a.lumiere + ' %'; }
  commandesCompteur(a);
  const ef = a.joue.type === 'effet' && a.allume ? effetsDe(a.joue, a)[0] : '';
  $$('#onglet [data-e]').forEach(b => b.setAttribute('aria-pressed', b.dataset.e === ef));
  $$('#onglet [data-p]').forEach(b => b.setAttribute('aria-pressed', a.allume && a.joue.type === 'playlist' && b.dataset.p === a.joue.id));
}
setInterval(vivant, 3000);

// --- Playlists ---
let attente;
function garderPlaylists() {
  if (!enregistrement) enregistrement = 1;
  clearTimeout(attente); attente = setTimeout(async () => { const n = ++enregistrement; try { await api('playlists', E.playlists); } catch (e) { avis(e.message); } if (n === enregistrement) enregistrement = 0; }, 350);
}
const finirPlaylists = async () => { clearTimeout(attente); const n = await api('playlists', E.playlists); enregistrement = 0; recevoir(n); };
function vuePlaylists() {
  if (!E.playlists.some(p => p.id === choixPl)) choixPl = E.playlists[0]?.id || null;
  $('#panneau').innerHTML = `<div class="ptete"><h1>${tr('Playlists')}</h1><button class="rond" id="plus" title="${tr('Nouvelle playlist')}" aria-label="${tr('Nouvelle playlist')}">${ico('plus')}</button></div><div class="liste">${E.playlists.map(p =>
    `<button class="ligne" data-p="${esc(p.id)}" ${p.id === choixPl ? 'aria-current="true"' : ''}><canvas class="mini" data-ap="${esc(Object.values(p.etapes[0] || {}).find(Boolean) || '')}" aria-hidden="true"></canvas><span class="t"><b>${esc(nomPl(p))}</b><small>${p.etapes.length === 1 ? tr('1 étape') : tr`${p.etapes.length} étapes`}</small></span></button>`).join('')}</div>`;
  const nouvelle = async () => {
    clearTimeout(attente); enregistrement = 0; const avant = new Set(E.playlists.map(p => p.id));
    if (await faire('playlists', [...E.playlists, {id: '', nom: tr('Nouvelle playlist'), secondes: 45, etapes: []}], {tout: false})) { choixPl = E.playlists.find(p => !avant.has(p.id)).id; rendre(); $('#p-nom')?.select(); }
  };
  $('#plus').onclick = nouvelle; $$('#panneau [data-p]').forEach(b => b.onclick = () => { choixPl = b.dataset.p; rendre(); });
  const p = E.playlists.find(x => x.id === choixPl), page = $('#page');
  if (!p) { page.innerHTML = `<div class="rien"><h2>${tr('Aucune playlist')}</h2><button class="btn fort" id="n1">${tr('Créer une playlist')}</button></div>`; $('#n1').onclick = nouvelle; return; }
  const utiles = C.genres.filter(g => E.appareils.some(a => a.genre === g.id) || p.etapes.some(e => e[g.id])), lie = memo.lire('lie', true);
  const cibles = E.appareils.filter(a => p.etapes.some(e => e[a.genre]));
  page.innerHTML = `<div class="dedans"><input class="titre-edit" type="text" id="p-nom" value="${esc(nomPl(p))}" maxlength="40" aria-label="${tr('Nom de la playlist')}">
    <p class="doux" style="margin:6px 0 20px;max-width:70ch">${tr('À chaque étape, toutes les guirlandes changent d’effet en même temps.')}</p>
    <div class="carte"><div class="rang" style="justify-content:space-between"><label class="rang">${tr('Durée d’une étape')} <input type="number" id="p-sec" min="5" max="3600" value="${p.secondes}" style="width:92px"> ${tr('secondes')}</label>
      <label class="rang">${tr('Accorder les effets entre eux')} ${inter('p-lie', lie, tr('Accorder les effets entre eux'))}</label></div>
    ${p.etapes.length ? `<table class="etapes" style="margin-top:18px"><thead><tr><th class="n"></th>${utiles.map(g => `<th>${esc(g.nom)}</th>`).join('')}<th class="fin"></th></tr></thead><tbody>${p.etapes.map((e, i) => `<tr><td class="n num">${i + 1}</td>${utiles.map(g => {
      const x = effet(e[g.id]); return `<td><button class="case ${x ? '' : 'sans'}" title="${x ? esc(x.nom) : ''}" data-case="${i},${g.id}">${x ? canvas(x.id) + `<span>${esc(x.nom)}</span>` : tr('Garder le précédent')}</button></td>`; }).join('')}
      <td class="fin"><button class="rond" style="display:inline-grid" data-haut="${i}" ${i ? '' : 'disabled'} aria-label="${tr('Monter')}">${ico('haut')}</button><button class="rond" style="display:inline-grid" data-bas="${i}" ${i < p.etapes.length - 1 ? '' : 'disabled'} aria-label="${tr('Descendre')}">${ico('bas')}</button><button class="rond" style="display:inline-grid" data-oter="${i}" aria-label="${tr('Retirer l’étape')}">${ico('poubelle')}</button></td></tr>`).join('')}</tbody></table>` : `<div class="rien">${tr('Ajoutez une première étape.')}</div>`}
    <button class="btn" id="p-plus" style="margin-top:10px" ${p.etapes.length >= 16 ? 'disabled' : ''}>${ico('plus')}${tr('Ajouter une étape')}</button></div>
    ${cibles.length ? `<div class="carte"><h2>${tr('Lancer sur')}</h2><div class="rang" style="margin-top:14px;justify-content:space-between"><div class="groupe">${cibles.map(a => `<button class="puce" data-c="${esc(a.id)}" aria-pressed="true">${esc(a.nom)}</button>`).join('')}</div><button class="btn fort" id="p-go">${ico('jouer')}${tr('Lancer')}</button></div></div>` : ''}
    <button class="btn danger" id="p-sup">${ico('poubelle')}${tr('Supprimer la playlist')}</button></div>`;
  $('#p-nom').onchange = e => { p.nom = e.target.value.trim() || 'Playlist'; garderPlaylists(); rendre(); };
  $('#p-sec').onchange = e => { p.secondes = Math.min(3600, Math.max(5, +e.target.value || 45)); e.target.value = p.secondes; garderPlaylists(); };
  $('#p-lie').onchange = e => memo.ecrire('lie', e.target.checked);
  const bouger = (i, j) => { [p.etapes[i], p.etapes[j]] = [p.etapes[j], p.etapes[i]]; garderPlaylists(); rendre(); };
  $$('[data-haut]').forEach(b => b.onclick = () => bouger(+b.dataset.haut, +b.dataset.haut - 1)); $$('[data-bas]').forEach(b => b.onclick = () => bouger(+b.dataset.bas, +b.dataset.bas + 1));
  $$('[data-oter]').forEach(b => b.onclick = () => { p.etapes.splice(+b.dataset.oter, 1); garderPlaylists(); rendre(); });
  $$('[data-case]').forEach(b => b.onclick = async () => {
    const [i, g] = b.dataset.case.split(','), r = await choisirEffet([g], p.etapes[i][g], true); if (r === undefined) return;
    if (r && memo.lire('lie', true)) p.etapes[i] = {...C.accords[r]}; else p.etapes[i][g] = r;
    garderPlaylists(); rendre();
  });
  $('#p-plus').onclick = async () => {
    const r = await choisirEffet(utiles.length ? utiles.map(g => g.id) : ['arbre']); if (!r) return;
    p.etapes.push(memo.lire('lie', true) ? {...C.accords[r]} : {[effet(r).genre]: r}); garderPlaylists(); rendre();
  };
  $$('[data-c]').forEach(b => b.onclick = () => b.setAttribute('aria-pressed', b.getAttribute('aria-pressed') !== 'true'));
  if ($('#p-go')) $('#p-go').onclick = async () => {
    const ids = $$('[data-c][aria-pressed=true]').map(b => b.dataset.c); if (!ids.length) return avis(tr('Choisissez au moins une guirlande.'));
    try { await finirPlaylists(); jouer({type: 'playlist', id: p.id}, ids); avis(tr('Chargement dans les guirlandes : cela peut prendre une minute.')); } catch (e) { avis(e.message); }
  };
  $('#p-sup').onclick = async () => { if (await confirmer(tr`Supprimer « ${nomPl(p)} » ?`, tr('Les horaires qui l’utilisent ne joueront plus rien.'), tr('Supprimer'))) { clearTimeout(attente); enregistrement = 0; faire('playlists', E.playlists.filter(x => x !== p)); } };
}
function choisirEffet(genres, actuel, vide) {
  return new Promise(ok => {
    let g = genres[0], r;
    const d = $('#dialogue'), dessin = () => {
      dialogue(`<div class="rang" style="justify-content:space-between;margin-bottom:18px"><h2 style="margin:0">${tr('Choisir un effet')}</h2>${genres.length > 1 ? `<div class="seg">${genres.map(x => `<button data-g="${x}" aria-pressed="${x === g}">${esc(nomGenre(x))}</button>`).join('')}</div>` : ''}</div>
        <div class="tuiles">${proposes(e => e.genre === g && !enDirect(e.id)).map(e => tuile(e)).join('')}</div><div class="actions">${vide ? `<button class="btn" id="sans">${tr('Garder l’effet précédent')}</button>` : ''}<button class="btn" data-fermer>${tr('Annuler')}</button></div>`, true);
      $$('[data-e]', d).forEach(b => { b.setAttribute('aria-pressed', b.dataset.e === actuel); b.onclick = () => { r = b.dataset.e; d.close(); }; });
      $$('[data-g]', d).forEach(b => b.onclick = () => { g = b.dataset.g; dessin(); });
      if ($('#sans')) $('#sans').onclick = () => { r = ''; d.close(); };
    };
    dessin(); d.addEventListener('close', () => ok(r), {once: true});
  });
}

// --- Lampes et contenus d'un horaire ou d'un bouton ---
function optionsContenu(a, c, bouton) {
  const v = c.type + ':' + (c.type === 'couleur' ? (c.id === 'soleil' ? c.id : c.id[0] === 'k' ? 'k' : '') : c.id), o = (val, n) => `<option value="${esc(val)}" ${val === v ? 'selected' : ''}>${esc(n)}</option>`;
  return o('reprendre:', tr('Reprendre le dernier effet')) + o('couleur:', tr('Couleur unie')) + o('couleur:k', tr('Blanc réglable')) + o('couleur:soleil', tr('Blanc qui suit le soleil')) + `<optgroup label="${tr('Playlists')}">${E.playlists.filter(p => p.etapes.some(e => e[a.genre])).map(p => o('playlist:' + p.id, nomPl(p))).join('')}</optgroup><optgroup label="${tr('Effets')}">${proposes(e => e.genre === a.genre && (bouton || e.id !== 'rideau/rebours')).map(e => o('effet:' + e.id, e.nom)).join('')}</optgroup>`;
}
const champsCibles = (b, contenus = true, bouton) => E.appareils.map(a => { const c = b.cibles.find(x => x.appareil === a.id); return `<div class="champ"><label class="rang">${inter('ci-' + a.id.replace(/\W/g, '_'), !!c, a.nom)}${esc(a.nom)}</label>${!contenus ? '<span></span>' : c ? `<div class="rang"><select class="long" data-ct="${esc(a.id)}" aria-label="${esc(tr`Effet pour ${a.nom}`)}">${optionsContenu(a, c.contenu, bouton)}</select>${c.contenu.type !== 'couleur' || c.contenu.id === 'soleil' ? '' : c.contenu.id[0] === 'k' ? `<input type="number" data-ck="${esc(a.id)}" min="2000" max="6500" step="100" value="${+c.contenu.id.slice(1)}" style="width:92px" aria-label="${tr('Blanc réglable')}"> K` : `<input type="color" data-cc="${esc(a.id)}" value="${esc(c.contenu.id)}" aria-label="${tr('Couleur unie')}">`}</div>` : `<span class="doux">${tr('Ne change pas')}</span>`}</div>`; }).join('') || `<p style="margin-top:10px">${tr('Aucune guirlande pour l’instant.')}</p>`;
const champLumiere = b => `<div class="champ"><div>${tr('Luminosité')}</div><div class="rang"><select id="r-lt" aria-label="${tr('Luminosité')}"><option value="0" ${b.lumiere ? '' : 'selected'}>${tr('Inchangée')}</option><option value="1" ${b.lumiere ? 'selected' : ''}>${tr('Fixée à')}</option></select>${b.lumiere ? `<input type="number" id="r-l" min="1" max="100" value="${b.lumiere}" style="width:84px" aria-label="${tr('Luminosité en pour cent')}"> %` : ''}</div></div>`;
function lierCibles(b, ch) {
  const cible = id => b.cibles.find(c => c.appareil === id);
  $$('[data-cc]').forEach(x => x.onchange = () => { cible(x.dataset.cc).contenu.id = x.value; ch(false); });
  $$('[data-ck]').forEach(x => x.onchange = () => { x.value = Math.min(6500, Math.max(2000, Math.round(+x.value || 2700))); cible(x.dataset.ck).contenu.id = 'k' + x.value; ch(false); });
  E.appareils.forEach(a => $('#ci-' + a.id.replace(/\W/g, '_')).onchange = e => { b.cibles = b.cibles.filter(c => c.appareil !== a.id); if (e.target.checked) b.cibles.push({appareil: a.id, contenu: {type: 'reprendre', id: ''}}); ch(); });
  $$('[data-ct]').forEach(x => x.onchange = () => { const k = x.value.indexOf(':'); cible(x.dataset.ct).contenu = {type: x.value.slice(0, k), id: x.value === 'couleur:k' ? 'k2700' : x.value.slice(k + 1) || (x.value === 'couleur:' ? '#ff9632' : '')}; ch(); });
  if ($('#r-lt')) $('#r-lt').onchange = e => { b.lumiere = +e.target.value ? 80 : 0; ch(); };
  if ($('#r-l')) $('#r-l').onchange = e => { b.lumiere = Math.max(1, Math.min(100, +e.target.value || 80)); ch(false); };
}

// --- Horaires ---
const JOURS = ['Lun', 'Mar', 'Mer', 'Jeu', 'Ven', 'Sam', 'Dim'], H = (heure) => ({type: 'heure', heure, decalage: 0}), S = (type, decalage = 0) => ({type, heure: '18:00', decalage});
const MODELES = [['Soirée', () => ({debut: S('coucher'), fin: H('23:00')})], ['Toute la nuit', () => ({debut: S('coucher'), fin: S('lever')})], ['Matin', () => ({debut: H('06:30'), fin: S('lever', 15)})], ['Journée', () => ({debut: S('lever'), fin: S('coucher')})]];
const jourCourt = d => new Date(d).toLocaleDateString(regional(), {day: 'numeric', month: 'short'});
const deDate = s => new Date(s + 'T12:00'), versDate = d => `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
const fois = r => E.dates.find(d => d.regle === r.id); // prochaine fois d'une date
const heures = r => r.plages.map(p => moment(p.debut) + ' – ' + moment(p.fin)).join(', ');
const resume = r => { if (r.date) return !fois(r) && r.active ? tr('Terminé') + ' · ' + jourCourt(deDate(r.date)) : jourCourt(fois(r)?.debut || deDate(r.date)) + ' · ' + heures(r); const j = r.jours.map((x, i) => x ? i : -1).filter(i => i >= 0).join(); return ({'0,1,2,3,4,5,6': tr('Tous les jours'), '0,1,2,3,4': tr('En semaine'), '5,6': tr('Le week-end'), '': tr('Aucun jour')}[j] || r.jours.map((x, i) => x ? tr(JOURS[i]) : '').filter(Boolean).join(', ')) + ' · ' + heures(r); };
const moment = m => m.type === 'heure' ? m.heure : tr(m.type) + (m.decalage ? ` ${m.decalage > 0 ? '+' : '−'}${Math.abs(m.decalage)} min` : '');
// Raccourcis : tout reste modifiable ensuite.
const prochainJour = (mois, jour) => { const n = new Date(), d = new Date(n.getFullYear(), mois - 1, jour, 12); if (versDate(d) < versDate(n)) d.setFullYear(d.getFullYear() + 1); return versDate(d); };
const surTous = (id, rideau) => E.appareils.map(a => ({appareil: a.id, contenu: {type: 'effet', id: rideau && a.genre === 'rideau' ? rideau : C.accords[id][a.genre] || id}}));
const FETES = [
  ['Nouvel An', () => ({date: prochainJour(1, 1), plages: [{debut: H('00:00'), fin: H('00:30')}], decompte: true, texte: tr('BONNE ANNEE'), cibles: surTous('arbre/feu', 'rideau/texte')})],
  ['Noël', () => ({date: prochainJour(12, 24), plages: [{debut: H('18:00'), fin: H('01:00')}], decompte: false, texte: '', cibles: E.playlists.some(p => p.id === 'noel') ? E.appareils.map(a => ({appareil: a.id, contenu: {type: 'playlist', id: 'noel'}})) : surTous('arbre/neige')})],
  ['Anniversaire', () => ({date: versDate(new Date()), plages: [{debut: H('18:00'), fin: H('23:00')}], decompte: false, texte: tr('JOYEUX ANNIVERSAIRE'), cibles: surTous('arbre/confettis', 'rideau/texte')})],
];
function duree(b) { // « du … au … », tant que les heures sont fixes
  const p = b.plages[0], q = b.plages[b.plages.length - 1]; if (!b.date || p.debut.type !== 'heure' || q.fin.type !== 'heure') return null;
  const de = new Date(b.date + 'T' + p.debut.heure), a = new Date(b.date + 'T' + q.fin.heure); if (a <= de) a.setDate(a.getDate() + 1);
  return [de, a];
}
const copie = x => JSON.parse(JSON.stringify(x));
function regleNeuve() {
  return {id: '', nom: tr('Nouvel horaire'), active: true, jours: Array(7).fill(true), plages: [E.soleil.connu ? MODELES[0][1]() : {debut: H('18:00'), fin: H('23:00')}],
    cibles: E.appareils.map(a => ({appareil: a.id, contenu: E.playlists[0] ? {type: 'playlist', id: E.playlists[0].id} : {type: 'reprendre', id: ''}})), lumiere: 0, laisser: false, date: '', annuel: false, texte: '', decompte: false, monte: 0, baisse: 0, modifie: true};
}
async function ouvrirRegle(id) {
  if (brouillon?.modifie && !await confirmer(tr('Abandonner les changements ?'), tr('Cet horaire n’est pas enregistré.'), tr('Abandonner'))) return;
  choixRegle = id; brouillon = id === '' ? regleNeuve() : null; rendre();
}
function frise() {
  const de = new Date().setHours(0, 0, 0, 0), a = new Date(de); a.setDate(a.getDate() + 1);
  const pc = d => Math.min(100, Math.max(0, (new Date(d) - de) / (a - de) * 100)), l = E.agenda.filter(e => new Date(e.debut) < a && new Date(e.fin) > de);
  const venir = E.dates.filter(e => new Date(e.debut) >= a && E.regles.some(r => r.id === e.regle && r.active)).sort((x, y) => new Date(x.debut) - new Date(y.debut)).slice(0, 3);
  const s = E.soleil, rangs = []; const place = e => { let k = rangs.findIndex(f => f <= new Date(e.debut)); if (k < 0) k = rangs.length; rangs[k] = new Date(e.fin); return k; };
  return `<div class="carte"><div class="rang" style="justify-content:space-between"><h2>${tr('Aujourd’hui')}</h2><span class="doux petit">${s.connu ? tr`Lever ${heure(s.lever)}, coucher ${heure(s.coucher)}` : ''}</span></div>
    <div class="frise">${s.connu ? `<div class="jourc" style="left:${pc(s.lever)}%;width:${pc(s.coucher) - pc(s.lever)}%"></div>` : ''}${l.map(e => `<div class="ev" title="${esc(e.nom)}, ${heure(e.debut)} – ${heure(e.fin)}" style="left:${pc(e.debut)}%;width:${pc(e.fin) - pc(e.debut)}%;top:${12 + Math.min(2, place(e)) * 36}px">${e.date ? '★ ' : ''}${esc(e.nom)}</div>`).join('')}<div class="now" style="left:${pc(new Date())}%"></div></div>
    <div class="heures num">${[0, 3, 6, 9, 12, 15, 18, 21, 24].map(h => `<span>${h} h</span>`).join('')}</div>
    ${venir.length ? `<div class="groupe" style="margin-top:16px"><span class="doux petit">${tr('À venir')}</span>${venir.map(e => `<button class="puce" data-r="${esc(e.regle)}">${jourCourt(e.debut)} · ${esc(e.nom)}</button>`).join('')}</div>` : ''}</div>`;
}
function vueProgramme() {
  if (!brouillon) {
    if (!E.regles.some(r => r.id === choixRegle)) choixRegle = E.regles[0]?.id ?? null;
    const r = E.regles.find(x => x.id === choixRegle); brouillon = r ? copie(r) : null;
  }
  $('#panneau').innerHTML = `<div class="ptete"><h1>${tr('Horaires')}</h1><button class="rond" id="plus" title="${tr('Nouvel horaire')}" aria-label="${tr('Nouvel horaire')}">${ico('plus')}</button></div>${segHoraires()}<div class="liste">${[[tr('Dates'), E.regles.filter(r => r.date).sort((x, y) => new Date(fois(x)?.debut || '9999') - new Date(fois(y)?.debut || '9999'))], [tr('Chaque semaine'), E.regles.filter(r => !r.date)]].map(([t, l], i, g) => !l.length ? '' : (g[0][1].length ? `<h2>${t}</h2>` : '') + l.map(r =>
    `<div class="ligne" ${r.id === choixRegle ? 'aria-current="true"' : ''}><button class="t" style="text-align:left" data-r="${esc(r.id)}"><b>${esc(r.nom)}</b><small>${esc(resume(r))}</small></button>${inter('on-' + r.id, r.active, tr`Activer ${r.nom}`)}</div>`).join('')).join('')}
    ${E.regles.length ? `<h2></h2><div class="ligne"><span class="t"><b>${tr('Tout mettre en pause')}</b><small>${tr('Les guirlandes ne changent plus seules')}</small></span>${inter('pause', E.pause, tr('Tout mettre en pause'))}</div>` : ''}</div>`;
  $('#plus').onclick = () => ouvrirRegle(''); lierSegHoraires();
  E.regles.forEach(r => $('#on-' + r.id).onchange = e => { r.active = e.target.checked; if (brouillon?.id === r.id) brouillon.active = r.active; faire('regles', {regles: E.regles, pause: E.pause}); });
  if ($('#pause')) $('#pause').onchange = e => faire('regles', {regles: E.regles, pause: e.target.checked});
  const page = $('#page'), b = brouillon;
  if (!b) { page.innerHTML = `<div class="rien"><h2>${tr('Vos guirlandes s’allument toutes seules')}</h2><p style="max-width:52ch">${tr('Choisissez les jours et les heures, ou suivez le coucher et le lever du soleil.')}</p><button class="btn fort" id="n1">${tr('Créer un horaire')}</button></div>`; $('#n1').onclick = () => ouvrirRegle(''); return; }
  const solaire = b.plages.some(p => p.debut.type !== 'heure' || p.fin.type !== 'heure');
  const mom = (p, k, i) => { const m = p[k]; return `<span class="m"><select data-mt="${i},${k}" aria-label="${k === 'debut' ? tr('Début') : tr('Fin')}"><option value="heure" ${m.type === 'heure' ? 'selected' : ''}>${tr('Heure fixe')}</option><option value="coucher" ${m.type === 'coucher' ? 'selected' : ''}>${tr('Coucher du soleil')}</option><option value="lever" ${m.type === 'lever' ? 'selected' : ''}>${tr('Lever du soleil')}</option></select>${m.type === 'heure' ? `<input type="time" data-mh="${i},${k}" value="${esc(m.heure)}" aria-label="${tr('Heure')}">` : `<input type="number" data-md="${i},${k}" value="${m.decalage}" min="-240" max="240" step="5" aria-label="${tr('Décalage en minutes')}"><span class="doux petit">min</span>`}</span>`; };
  const fondu = (k, n, aide) => `<div class="champ"><div>${n}<small>${aide}</small></div><select data-fo="${k}" aria-label="${n}">${[...new Set([0, 5, 10, 15, 30, 60, b[k] || 0])].sort((x, y) => x - y).map(m => `<option value="${m}" ${m === (b[k] || 0) ? 'selected' : ''}>${m ? m + ' min' : tr('Non')}</option>`).join('')}</select></div>`;
  page.innerHTML = `<div class="dedans">${E.regles.length ? frise() : ''}
    ${solaire && !E.reglages.position.connue ? `<div class="note" style="margin:0 0 20px"><span>${tr('Indiquez où se trouvent les guirlandes pour suivre le soleil.')}</span><button class="btn p" id="ou">${ico('lieu')}${tr('Indiquer le lieu')}</button></div>` : ''}
    <input class="titre-edit" type="text" id="r-nom" value="${esc(b.nom)}" maxlength="40" aria-label="${tr('Nom de l’horaire')}" style="margin-bottom:14px">
    <div class="carte"><h2>${tr('Quand')}</h2><div class="rang" style="margin-top:14px"><div class="seg" role="group" aria-label="${tr('Quand')}"><button data-md0="" aria-pressed="${!b.date}">${tr('Jours')}</button><button data-md0="1" aria-pressed="${!!b.date}">${tr('Date')}</button></div></div>
      ${b.date ? `<div class="rang" style="margin:14px 0 8px;justify-content:space-between"><div class="rang"><input type="date" id="r-date" value="${esc(b.date)}" min="1900-01-01" max="2100-12-31" aria-label="${tr('Date')}"><label class="rang">${inter('r-an', b.annuel, tr('Chaque année'))}${tr('Chaque année')}</label></div><div class="groupe">${FETES.map(([n], i) => `<button class="puce" data-fe="${i}">${tr(n)}</button>`).join('')}</div></div>` : `<div class="rang" style="margin:14px 0 8px;justify-content:space-between"><div class="jours">${JOURS.map((j, i) => `<button data-j="${i}" aria-pressed="${b.jours[i]}">${tr(j)}</button>`).join('')}</div><div class="groupe">${[[tr('Tous les jours'), '1111111'], [tr('Semaine'), '1111100'], [tr('Week-end'), '0000011']].map(([n, m]) => `<button class="puce" data-js="${m}">${n}</button>`).join('')}</div></div>`}
      ${b.plages.map((p, i) => `<div class="plage"><span class="doux">${tr('De')}</span>${mom(p, 'debut', i)}<span class="doux">${tr('à')}</span>${mom(p, 'fin', i)}${b.plages.length > 1 ? `<button class="rond" data-op="${i}" aria-label="${tr('Retirer cette plage')}">${ico('poubelle')}</button>` : ''}</div>`).join('')}
      ${b.date ? `<p class="doux petit" id="r-du" role="status"></p>` : ''}
      ${b.date && b.plages[0].debut.type === 'heure' ? `<div class="champ" style="margin-top:12px"><div>${tr('Compte à rebours')}<small>${tr('Il commence dix secondes avant l’heure de début, sur toutes les guirlandes choisies, et finit par un bouquet.')}</small></div>${inter('r-de', b.decompte, tr('Compte à rebours'))}</div>` : ''}
      <div class="groupe" style="margin-top:10px"><span class="doux petit">${tr('Ajouter une reprise')}</span>${MODELES.map(([n], i) => `<button class="puce" data-mo="${i}">${ico('plus')}${tr(n)}</button>`).join('')}</div></div>
    <div class="carte"><h2>${tr('Quoi')}</h2>${champsCibles(b)}
      ${b.date && b.cibles.some(c => app(c.appareil)?.genre === 'rideau') ? `<div class="champ"><div>${tr('Texte qui défile')}<small>${tr('Pour cette date seulement, avec l’effet « Texte ».')}</small></div><input class="long" type="text" id="r-tx" value="${esc(b.texte)}" maxlength="80" aria-label="${tr('Texte qui défile')}"></div>` : ''}
      ${champLumiere(b)}
      ${b.date && b.decompte && b.plages[0].debut.type === 'heure' && b.plages.length === 1 ? '' : fondu('monte', tr('Allumage progressif'), tr('La lumière monte doucement au début.'))}
      ${b.laisser ? '' : fondu('baisse', tr('Extinction progressive'), tr('La lumière baisse doucement avant la fin.'))}
      <div class="champ"><div>${tr('Laisser allumé à la fin')}</div>${inter('r-la', b.laisser, tr('Laisser allumé à la fin'))}</div></div>
    <div class="rang" style="justify-content:space-between">${b.id ? `<button class="btn danger" id="r-sup">${ico('poubelle')}${tr('Supprimer')}</button>` : `<button class="btn" id="r-ann">${tr('Annuler')}</button>`}<div class="rang"><button class="btn" id="r-essai" title="${tr('Les effets jouent une minute, sans compte à rebours, puis les guirlandes reprennent.')}">${ico('jouer')}${tr('Essayer')}</button><button class="btn fort" id="r-ok" ${b.modifie ? '' : 'disabled'}>${tr('Enregistrer')}</button></div></div>
    <p class="doux petit" style="margin-top:18px">${tr('Lumignon doit rester ouvert, même réduit près de l’horloge, et le PC allumé, sans mise en veille. Une date passe avant les jours de la semaine. Entre deux dates, la dernière commencée l’emporte ; entre deux horaires, le premier de la liste.')}</p></div>`;
  $$('[data-r]').forEach(x => x.onclick = () => ouvrirRegle(x.dataset.r));
  const ch = (redessin = true) => { b.modifie = true; if (redessin) rendre(); else $('#r-ok').disabled = false; };
  const du = () => { const d = duree(b), f = x => x.toLocaleString(regional(), {weekday: 'short', day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit'}); if ($('#r-du')) $('#r-du').textContent = !d ? '' : (b.annuel ? tr('Première fois :') + ' ' : '') + f(d[0]) + ' – ' + f(d[1]); };
  du();
  $$('[data-md0]').forEach(x => x.onclick = () => { if (!!x.dataset.md0 === !!b.date) return; b.date = x.dataset.md0 ? versDate(new Date()) : ''; if (!b.date && !b.jours.some(Boolean)) b.jours = Array(7).fill(true); ch(); });
  if ($('#r-date')) {
    $('#r-date').onchange = e => { if (e.target.value) { b.date = e.target.value; ch(false); du(); } };
    $('#r-an').onchange = e => { b.annuel = e.target.checked; ch(false); du(); };
  }
  $$('[data-fe]').forEach(x => x.onclick = () => { const [n, f] = FETES[+x.dataset.fe]; if ([tr('Nouvel horaire'), ...FETES.map(k => tr(k[0]))].includes(b.nom.trim())) b.nom = tr(n); Object.assign(b, f(), {annuel: true}); ch(); });
  if ($('#r-de')) $('#r-de').onchange = e => { b.decompte = e.target.checked; ch(); };
  if ($('#r-tx')) $('#r-tx').oninput = e => { b.texte = e.target.value; ch(false); };
  $('#r-nom').oninput = e => { b.nom = e.target.value; ch(false); };
  if ($('#ou')) $('#ou').onclick = () => demanderLieu();
  $$('[data-j]').forEach(x => x.onclick = () => { b.jours[+x.dataset.j] = !b.jours[+x.dataset.j]; ch(); }); $$('[data-js]').forEach(x => x.onclick = () => { b.jours = [...x.dataset.js].map(c => c === '1'); ch(); });
  const mm = s => { const [i, k] = s.split(','); return b.plages[i][k]; };
  $$('[data-mt]').forEach(x => x.onchange = () => { const m = mm(x.dataset.mt); m.type = x.value; if (!m.heure) m.heure = '18:00'; ch(); });
  $$('[data-mh]').forEach(x => x.onchange = () => { if (x.value) mm(x.dataset.mh).heure = x.value; ch(false); du(); }); $$('[data-md]').forEach(x => x.onchange = () => { mm(x.dataset.md).decalage = Math.max(-240, Math.min(240, Math.round(+x.value || 0))); ch(false); });
  $$('[data-op]').forEach(x => x.onclick = () => { b.plages.splice(+x.dataset.op, 1); ch(); }); $$('[data-mo]').forEach(x => x.onclick = () => { b.plages.push(MODELES[+x.dataset.mo][1]()); ch(); });
  lierCibles(b, ch);
  $('#r-la').onchange = e => { b.laisser = e.target.checked; ch(); };
  $$('[data-fo]').forEach(x => x.onchange = () => { b[x.dataset.fo] = +x.value; ch(false); });
  $('#r-essai').onclick = async () => {
    if (!b.cibles.length) return avis(tr('Choisissez au moins une guirlande.'));
    const r = copie(b); delete r.modifie; if (!r.jours.some(Boolean)) r.jours[0] = true;
    if (await faire('essayer', r, {tout: false})) avis(tr('Les effets jouent une minute, sans compte à rebours, puis les guirlandes reprennent.'));
  };
  $('#r-ok').onclick = async () => {
    if (!b.date && !b.jours.some(Boolean)) return avis(tr('Choisissez au moins un jour.'));
    if (b.date && !b.annuel && (duree(b)?.[1] || new Date(b.date + 'T23:59')) < new Date()) { avis(tr('Cette date est passée.')); return $('#r-date').focus(); }
    if (!b.cibles.length) return avis(tr('Choisissez au moins une guirlande.'));
    const r = copie(b), avant = new Set(E.regles.map(x => x.id)); delete r.modifie; r.nom = r.nom.trim() || tr('Horaire');
    if (await faire('regles', {regles: r.id ? E.regles.map(x => x.id === r.id ? r : x) : [...E.regles, r], pause: E.pause}, {tout: false})) { choixRegle = r.id || E.regles.find(x => !avant.has(x.id)).id; brouillon = null; rendre(); avis(tr('Horaire enregistré.')); }
  };
  if ($('#r-ann')) $('#r-ann').onclick = () => { brouillon = null; choixRegle = null; rendre(); };
  if ($('#r-sup')) $('#r-sup').onclick = async () => { if (await confirmer(tr`Supprimer « ${b.nom} » ?`, tr('Si cet horaire est en cours, les guirlandes s’éteindront.'), tr('Supprimer'))) { brouillon = null; faire('regles', {regles: E.regles.filter(x => x.id !== b.id), pause: E.pause}); } };
}

// --- Réglages ---
const SECTIONS = [['apparence', 'Apparence', 'palette'], ['langue', 'Langue', 'langue'], ['soleil', 'Lieu et soleil', 'lieu'], ['reseau', 'Réseau', 'reseau'], ['telephone', 'Téléphone', 'telephone'], ['confort', 'Confort et dépannage', 'soin'], ['application', 'Application', 'fenetre'], ['apropos', 'À propos', 'info']];
const regler = (x, q = '') => faire('reglages' + q, {...copie(E.reglages), ...x});
function vueReglages() {
  $('#panneau').innerHTML = `<div class="ptete"><h1>${tr('Réglages')}</h1></div><div class="liste">${SECTIONS.map(([k, n, i]) => `<button class="ligne" data-s="${k}" ${section === k ? 'aria-current="true"' : ''}>${ico(i)}<span class="t"><b>${tr(n)}</b></span></button>`).join('')}</div>`;
  $$('[data-s]').forEach(b => b.onclick = () => { section = b.dataset.s; rendre(); });
  const page = $('#page'), R = E.reglages, ap = R.apparence;
  if (section === 'telephone') {
    const T = E.telephone;
    page.innerHTML = `<div class="dedans"><div class="carte"><h2>${tr('Piloter depuis un téléphone')}</h2><p>${tr('Lancez un effet, éteignez ou réglez la luminosité depuis le Wi-Fi de la maison. Rien ne passe par Internet.')}</p>
      <div class="champ"><div>${tr('Accès depuis un téléphone')}<small>${tr('Windows peut demander une autorisation : acceptez pour les réseaux privés seulement.')}</small></div>${inter('t-on', T.actif, tr('Accès depuis un téléphone'))}</div>
      ${T.erreur ? `<div class="note err">${esc(trs(T.erreur))}</div>` : ''}
      ${T.actif ? `<div class="champ"><div>${tr('Adresse à ouvrir sur le téléphone')}<small>${tr('Le téléphone doit être sur le même Wi-Fi.')}</small></div><div>${T.adresses.map(a => `<b class="num" style="user-select:text;display:block">${esc(a)}</b>`).join('') || tr('Aucun réseau local.')}</div></div>
      <div class="champ"><div>${T.code ? tr('Code à taper sur le téléphone') : tr('Associer un téléphone')}<small>${T.code ? tr`Valable jusqu’à ${heure(T.fin)}, une seule fois.` : tr('Un code s’affiche ici pendant cinq minutes.')}</small></div>${T.code ? `<b class="num" style="font-size:30px;letter-spacing:.2em">${esc(T.code)}</b>` : `<button class="btn fort" id="t-as">${tr('Associer un téléphone')}</button>`}</div>` : ''}</div>
      ${T.telephones.length ? `<div class="carte"><h2>${tr('Téléphones associés')}</h2>${T.telephones.map(t => `<div class="champ"><div>${esc(t.nom)}<small>${jourCourt(t.date)}, ${heure(t.date)}</small></div><button class="btn danger" data-ou="${esc(t.id)}">${tr('Retirer')}</button></div>`).join('')}</div>` : ''}
      <p class="doux petit">${tr('La connexion n’est pas chiffrée : évitez de l’activer sur un Wi-Fi partagé avec des inconnus.')}</p></div>`;
    $('#t-on').onchange = e => faire('telephone', {actif: e.target.checked}).then(ok => ok || rendre());
    if ($('#t-as')) $('#t-as').onclick = () => faire('telephone', {associer: true});
    $$('[data-ou]').forEach(b => b.onclick = () => faire('telephone', {oublier: b.dataset.ou}));
    return;
  }
  if (section === 'langue') {
    page.innerHTML = `<div class="dedans"><div class="carte"><h2>${tr('Langue de l’application')}</h2><p>${tr('La langue de l’application change tout de suite.')}</p><div class="seg">${[['', tr('Comme le système')], ...LANGUES].map(([k, n]) => `<button data-lg="${k}" ${k ? `lang="${k}"` : ''} aria-pressed="${R.langue === k}">${n}</button>`).join('')}</div></div></div>`;
    $$('[data-lg]').forEach(b => b.onclick = () => regler({langue: b.dataset.lg}));
  } else if (section === 'apparence') {
    const t = themeParId(ap.theme), perso = (ap.themes || []).some(x => x.id === t.id), so = estSombre(ap.mode);
    const vignette = x => { const c = so ? x.sombre : x.clair; return `<button class="theme" data-t="${esc(x.id)}" aria-pressed="${x.id === t.id}"><div style="background:${c.fond}"><i style="background:${c.rail}"></i><i style="background:${c.panneau}"></i><i><em style="background:linear-gradient(90deg,${c.accent},${c.accent2})"></em></i></div><span>${esc(THEMES.includes(x) ? tr(x.nom) : x.nom)}</span></button>`; };
    page.innerHTML = `<div class="dedans"><div class="carte"><h2>${tr('Mode')}</h2><div class="seg" style="margin-top:14px">${[['systeme', tr('Comme le système')], ['clair', tr('Clair')], ['sombre', tr('Sombre')]].map(([k, n]) => `<button data-m="${k}" aria-pressed="${ap.mode === k}">${n}</button>`).join('')}</div></div>
      <div class="carte"><div class="rang" style="justify-content:space-between;margin-bottom:16px"><h2 style="margin:0">${tr('Thème')}</h2><button class="btn p" id="t-neuf">${ico('plus')}${tr('Créer à partir de celui-ci')}</button></div><div class="themes">${tousThemes().map(vignette).join('')}</div>
      ${perso ? `<div style="margin-top:26px"><div class="champ"><div>${tr('Nom du thème')}</div><input class="long" type="text" id="t-nom" value="${esc(t.nom)}" maxlength="30" aria-label="${tr('Nom du thème')}"></div>
        <div class="pal">${[['sombre', tr('Mode sombre')], ['clair', tr('Mode clair')]].map(([k, n]) => `<div><h3 style="margin:14px 0 8px;font-size:16px">${n}</h3>${COULEURS.map(([c, l]) => `<label><input type="color" data-co="${k},${c}" value="${t[k][c]}">${tr(l)}</label>`).join('')}<div class="doux petit" data-lis="${k}" style="margin-top:8px"></div></div>`).join('')}</div>
        <button class="btn danger" id="t-sup" style="margin-top:16px">${ico('poubelle')}${tr('Supprimer ce thème')}</button></div>` : ''}</div>
      <div class="carte"><div class="champ" style="border:0;padding:0"><div>${tr('Décor de Noël')}<small>${tr('Une guirlande en haut de la fenêtre et quelques flocons.')}</small></div>${inter('decor-on', ap.decor, tr('Décor de Noël'))}</div></div></div>`;
    const garder = x => regler({apparence: {...copie(ap), ...x}});
    $$('[data-m]').forEach(b => b.onclick = () => garder({mode: b.dataset.m})); $$('[data-t]').forEach(b => b.onclick = () => garder({theme: b.dataset.t})); $('#decor-on').onchange = e => garder({decor: e.target.checked});
    $('#t-neuf').onclick = () => { const n = {...copie(t), id: 'p' + Date.now().toString(36), nom: tr('Mon thème')}; garder({themes: [...(ap.themes || []), n], theme: n.id}); };
    if (perso) {
      const lis = () => ['sombre', 'clair'].forEach(k => { const c = t[k], f = Math.min(contraste(c.texte, c.fond), contraste(c.texte, c.carte), contraste(c.doux, c.fond), contraste(c.doux, c.carte)); $(`[data-lis=${k}]`).textContent = f < 4.5 ? tr('Texte difficile à lire : augmentez l’écart avec le fond et les cartes.') : ''; });
      lis();
      $$('[data-co]').forEach(i => { i.oninput = () => { const [k, c] = i.dataset.co.split(','); t[k][c] = i.value; appliquerTheme(ap); lis(); }; i.onchange = () => garder({}); });
      $('#t-nom').onchange = e => { t.nom = e.target.value.trim() || tr('Mon thème'); garder({}); };
      $('#t-sup').onclick = async () => { if (await confirmer(tr`Supprimer « ${t.nom} » ?`, tr('Lumignon reviendra au thème Nuit de fête.'), tr('Supprimer'))) garder({themes: ap.themes.filter(x => x.id !== t.id), theme: 'fete'}); };
    }
  } else if (section === 'soleil') {
    const p = R.position, s = E.soleil, src = {libre: 'Sunrise-Sunset.org', cle: 'ipgeolocation.io', calcul: tr('calcul sur ce PC')}[s.source];
    page.innerHTML = `<div class="dedans"><div class="carte"><h2>${tr('Lieu')}</h2><p>${tr('Sert à suivre le lever et le coucher du soleil. Il reste sur ce PC et n’est transmis qu’au service choisi ci-dessous.')}</p>
      <div class="champ"><div>${p.connue ? `<b>${esc(nomPl(p))}</b><small class="num">${p.lat.toFixed(3)}, ${p.lon.toFixed(3)}</small>` : tr('Aucun lieu enregistré')}</div><button class="btn" id="l-ch">${ico('lieu')}${p.connue ? tr('Changer') : tr('Indiquer le lieu')}</button></div>
      ${s.connu ? `<div class="champ"><div>${tr('Aujourd’hui')}<small>${esc(tr`Source : ${src}`)}</small></div><span class="num">${tr`Lever ${heure(s.lever)}, coucher ${heure(s.coucher)}`}</span></div>` : p.connue ? `<div class="champ"><div>${tr('Le soleil ne se lève ou ne se couche pas aujourd’hui à cet endroit.')}</div></div>` : ''}</div>
      <div class="carte"><h2>${tr('Blanc qui suit le soleil')}</h2><p>${tr('Lancez-le depuis une lampe, avec « Suivre le soleil ». Il est au plus chaud la nuit, au plus froid à mi-journée.')}</p>
      ${[['soleilChaud', tr('La nuit'), 2000, 4000], ['soleilFroid', tr('À mi-journée'), 3000, 6500]].map(([k, n, min, max]) => `<div class="champ"><div>${n}</div><label class="reglette"><input type="range" data-so="${k}" min="${min}" max="${max}" step="100" value="${R[k]}" aria-label="${n}"><span class="num">${R[k]} K</span></label></div>`).join('')}
      <div class="champ"><div>${tr('En ce moment')}</div><span class="num">${s.blanc} K</span></div></div>
      <div class="carte"><h2>${tr('Source des heures')}</h2><p>${tr('Si le service ne répond pas, Lumignon calcule les heures lui-même : les horaires continuent de marcher.')}</p>
      <div class="seg">${[['libre', tr('Gratuit, sans compte')], ['cle', tr('Avec une clé API')], ['calcul', tr('Calcul sur ce PC')]].map(([k, n]) => `<button data-src="${k}" aria-pressed="${R.sourceSoleil === k}">${n}</button>`).join('')}</div>
      ${R.sourceSoleil === 'cle' ? `<div class="champ" style="margin-top:16px"><div>${tr('Clé ipgeolocation.io')}<small>${tr`Un compte gratuit sur ${'<a href="https://ipgeolocation.io/" data-lien style="color:var(--accent2)">ipgeolocation.io</a>'} donne une clé.`}</small></div><div class="rang"><input type="password" id="l-cle" value="${esc(R.cleSoleil)}" autocomplete="off" aria-label="${tr('Clé API')}" style="width:230px"><button class="btn" id="l-test">${tr('Vérifier')}</button></div></div>` : ''}
      ${s.erreur ? `<div class="note err">${esc(trs(s.erreur))} ${tr('Les heures affichées sont calculées sur ce PC.')}</div>` : ''}
      ${R.sourceSoleil === 'libre' ? `<p style="margin:16px 0 0">${tr`Données solaires : ${'<a href="https://sunrise-sunset.org/" data-lien style="color:var(--accent2)">Sunrise-Sunset.org</a>'}`}</p>` : ''}</div></div>`;
    $$('[data-so]').forEach(x => { x.oninput = () => x.nextElementSibling.textContent = x.value + ' K'; x.onchange = () => regler({[x.dataset.so]: +x.value}); });
    $('#l-ch').onclick = () => demanderLieu(); $$('[data-src]').forEach(b => b.onclick = () => regler({sourceSoleil: b.dataset.src}, '?soleil=1'));
    if ($('#l-test')) $('#l-test').onclick = async () => { if (await regler({cleSoleil: $('#l-cle').value}, '?soleil=1')) avis(trs(E.soleil.erreur) || (E.reglages.position.connue ? tr('La clé fonctionne.') : tr('Clé enregistrée. Indiquez le lieu pour la vérifier.'))); };
  } else if (section === 'confort') {
    page.innerHTML = `<div class="dedans"><div class="carte"><h2>${tr('Mode doux')}</h2><p>${tr('Lumignon mesure chaque effet. Ceux qui dépassent trois éclats par seconde sont ralentis ou adoucis, la musique aussi. Les autres ne changent pas.')}</p>
      <div class="champ"><div>${tr('Réduire les éclats')}<small>${tr('Les Twinkly allumées rechargent leur effet s’il change : cela peut prendre une minute.')}</small></div>${inter('c-doux', R.modeDoux, tr('Réduire les éclats'))}</div>
      <p class="petit" style="margin:14px 0 0">${tr('Ce réglage rend les lumières plus calmes. Ce n’est pas une protection médicale : une personne photosensible doit suivre l’avis de son médecin.')}</p></div>
      <div class="carte"><h2>${tr('Une lampe ne répond pas ?')}</h2><p>${tr('Lumignon vérifie le réseau, la lampe et sa marque, puis donne la cause probable et le geste à essayer.')}</p><button class="btn fort" id="c-doc">${ico('soin')}${tr('Trouver la cause')}</button></div></div>`;
    $('#c-doux').onchange = async e => { const v = e.target.checked; if (await regler({modeDoux: v})) { Apercus.oublier(''); avis(v ? tr('Mode doux activé.') : tr('Mode doux désactivé.')); } };
    $('#c-doc').onclick = () => docteur();
  } else if (section === 'reseau') {
    const l = R.reseaux || [], masques = [[24, '255.255.255.0'], [23, '255.255.254.0'], [22, '255.255.252.0'], [25, '255.255.255.128'], [26, '255.255.255.192'], [27, '255.255.255.224'], [28, '255.255.255.240']];
    page.innerHTML = `<div class="dedans"><div class="carte"><h2>${tr('Réseaux explorés')}</h2><p>${tr('Lumignon cherche les guirlandes sur le réseau de ce PC. Si elles sont sur un autre réseau, ajoutez-le : votre box ou votre routeur doit laisser passer les échanges entre les deux.')}</p>
      <div class="champ"><div>${tr('Réseau de ce PC')}<small>${tr('Détecté automatiquement')}</small></div><span class="num" id="n-pc">…</span></div>
      ${l.map((x, i) => { const [a, b] = x.split('/'), m = masques.find(y => y[0] === +b); return `<div class="champ"><div class="num">${esc(a)}<small>${esc(tr`Masque ${m ? m[1] : '/' + b}`)}</small></div><button class="btn" data-nx="${i}" aria-label="${esc(tr`Retirer le réseau ${x}`)}">${ico('poubelle')}${tr('Retirer')}</button></div>`; }).join('')}
      <form class="champ" id="n-f"><div>${tr('Ajouter un réseau')}<small>${tr('Adresse du réseau et masque de sous-réseau')}</small></div><div class="rang"><input type="text" id="n-r" placeholder="192.168.2.0" required aria-label="${tr('Adresse du réseau')}" style="width:150px"><select id="n-ma" aria-label="${tr('Masque de sous-réseau')}">${masques.map(([b, t]) => `<option value="${b}">${t}</option>`).join('')}</select><button class="btn">${ico('plus')}${tr('Ajouter')}</button></div></form></div>
      <div class="carte"><h2>${tr('Recherche')}</h2><div class="champ" style="margin-top:10px"><div>${tr('Chercher maintenant')}</div><button class="btn" id="n-c">${ico('tour')}${tr('Chercher')}</button></div><div class="champ"><div>${tr('Ajouter une guirlande par son adresse')}</div><button class="btn" id="n-a">${ico('plus')}${tr('Ajouter')}</button></div>
      ${E.erreurGovee ? `<div class="note err">${esc(trs(E.erreurGovee))}</div>` : ''}</div>
      <div class="carte"><h2>${tr('Autoriser le pilotage local')}</h2>${['govee', 'yeelight', 'wiz', 'ikea', 'nanoleaf', 'wled', 'lifx'].map(m => `<div class="champ"><div>${MARQUES[m]}<small>${aideMarque(m)}</small></div></div>`).join('')}</div></div>`;
    api('reseaux').then(r => { const z = $('#n-pc'); if (z) z.textContent = r.join(', ') || tr('Aucun'); }).catch(() => {});
    $$('[data-nx]').forEach(b => b.onclick = () => regler({reseaux: l.filter((_, i) => i !== +b.dataset.nx)}));
    $('#n-f').onsubmit = async e => { e.preventDefault(); const v = $('#n-r').value.trim(); if (await regler({reseaux: [...l, v.includes('/') ? v : v + '/' + $('#n-ma').value]})) avis(tr('Réseau enregistré. Lancez une recherche pour l’explorer.')); };
    $('#n-c').onclick = chercher; $('#n-a').onclick = () => ajouter();
  } else if (section === 'apropos') {
    const lien = (u, t) => `<a href="${u}" data-lien style="color:var(--accent2)">${t}</a>`, l = (n, v) => `<div class="champ"><div>${n}</div><span class="num">${v}</span></div>`;
    page.innerHTML = `<div class="dedans"><div class="carte"><div class="rang" style="gap:18px;margin-bottom:14px"><img src="logo.svg" alt="" width="64" height="64"><div><h2 style="margin:0">Lumignon</h2><p style="margin:0">${tr`Réalisée par ${lien('https://github.com/Dites33', 'Dites33')}`}</p></div></div>
      ${l(tr('Version'), esc(C.version))}${l(tr('Go version'), esc(C.go.replace(/^go/, '')))}${l(tr('Claude Code version'), esc(C.claudeCode))}${l(tr('Code source'), lien('https://github.com/Dites33/Lumignon', 'github.com/Dites33/Lumignon'))}</div>
      <div class="carte"><h2>${tr('Projet indépendant')}</h2><p style="margin:0">${tr('Lumignon n’a aucun lien avec les marques qu’il pilote. Il pilote vos guirlandes par le réseau local, sans compte.')}</p></div>
      <div class="carte"><h2>${tr('Bibliothèques utilisées')}</h2><p>${tr('Lumignon s’appuie sur des logiciels libres. Merci à leurs auteurs.')}</p><button class="btn" id="x-lic">${tr('Lire les licences')}</button></div></div>`;
    $('#x-lic').onclick = async () => { const t = await (await fetch('licences.txt')).text(); dialogue(`<h2>${tr('Bibliothèques utilisées')}</h2><pre class="licences">${esc(t)}</pre><div class="actions"><button class="btn" data-fermer>${tr('Fermer')}</button></div>`, true); };
  } else {
    page.innerHTML = `<div class="dedans"><div class="carte"><h2>${tr('Démarrage')}</h2><div class="champ" style="margin-top:10px"><div>${tr('Lancer avec Windows')}<small>${tr('Lumignon démarre sans fenêtre, près de l’horloge.')}</small></div>${inter('x-auto', R.demarrageAuto, tr('Lancer avec Windows'))}</div>
      <div class="champ"><div>${tr('Continuer quand la fenêtre est fermée')}<small>${tr('Nécessaire pour les horaires et pour animer les lampes en direct.')}</small></div>${inter('x-fond', R.arrierePlan, tr('Continuer quand la fenêtre est fermée'))}</div></div></div>`;
    $('#x-auto').onchange = e => regler({demarrageAuto: e.target.checked}); $('#x-fond').onchange = e => regler({arrierePlan: e.target.checked});
  }
}
document.addEventListener('click', e => { const a = e.target.closest?.('[data-lien]'); if (a) { e.preventDefault(); window.ouvrirLien ? window.ouvrirLien(a.href) : open(a.href, '_blank', 'noopener'); } });

function demanderLieu(accueil) {
  const d = dialogue(`<h2>${tr('Où sont vos guirlandes ?')}</h2><p>${tr('Lumignon peut les allumer au coucher du soleil et les éteindre au lever.')}</p><button class="btn fort" id="g-ici" style="width:100%">${ico('lieu')}${tr('Utiliser ma position')}</button>
    <form style="margin-top:14px"><div class="rang"><input type="text" id="g-q" placeholder="${tr('Ou cherchez une ville')}" aria-label="${tr('Ville')}" style="flex:1"><button class="btn">${tr('Chercher')}</button></div></form><div id="g-l" class="liste" style="padding:10px 0 0" role="status"></div>
    <details style="margin-top:12px"><summary class="doux">${tr('Saisir les coordonnées')}</summary><div class="rang" style="margin-top:12px"><input type="text" id="g-lat" placeholder="${tr('Latitude')}" aria-label="${tr('Latitude')}" style="width:140px"><input type="text" id="g-lon" placeholder="${tr('Longitude')}" aria-label="${tr('Longitude')}" style="width:140px"><button class="btn" id="g-co">${tr('Valider')}</button></div></details>
    <div class="actions"><button class="btn discret" data-fermer>${accueil ? tr('Plus tard') : tr('Annuler')}</button></div>`);
  const prendre = async (lat, lon, nom) => { if (await regler({position: {lat, lon, nom, connue: true}})) { d.close(); avis(E.soleil.connu ? tr`Coucher du soleil à ${heure(E.soleil.coucher)}.` : tr('Lieu enregistré.')); } };
  $('#g-ici').onclick = () => {
    const l = $('#g-l'); if (!navigator.geolocation) return l.textContent = tr('La position n’est pas disponible. Cherchez votre ville.');
    l.textContent = tr('Recherche de la position…');
    navigator.geolocation.getCurrentPosition(p => prendre(+p.coords.latitude.toFixed(3), +p.coords.longitude.toFixed(3), tr('Position de ce PC')), e => l.textContent = e.code === 1 ? tr('La position a été refusée. Cherchez votre ville, ou autorisez-la dans les paramètres de confidentialité de Windows.') : tr('Position introuvable. Cherchez votre ville.'), {timeout: 15000, maximumAge: 6e5});
  };
  $('form', d).onsubmit = async e => {
    e.preventDefault(); const l = $('#g-l'), q = $('#g-q').value.trim(); if (!q) return; l.textContent = tr('Recherche…');
    try { const r = await api('lieux?q=' + encodeURIComponent(q)); l.innerHTML = r.map((x, i) => `<button class="ligne" data-l="${i}">${ico('lieu')}<span class="t"><b>${esc(x.nom)}</b></span></button>`).join('') || tr('Aucune ville trouvée.'); $$('[data-l]', l).forEach(b => b.onclick = () => { const x = r[+b.dataset.l]; prendre(x.lat, x.lon, x.nom); }); }
    catch (x) { l.textContent = tr`${x.message} Saisissez les coordonnées ci-dessous.`; }
  };
  $('#g-co').onclick = () => { const f = i => parseFloat($(i).value.replace(',', '.')), a = f('#g-lat'), o = f('#g-lon'); if (!(Math.abs(a) <= 90 && Math.abs(o) <= 180)) return $('#g-l').textContent = tr('Coordonnées invalides.'); prendre(a, o, tr('Coordonnées saisies')); };
}

function decor() {
  const z = $('#decor'), on = E.reglages.apparence.decor; if (!!z.firstChild === on) return; if (!on) return z.innerHTML = '';
  const c = ['#ff5f57', '#ffc95e', '#3fc98a', '#5aa2ff'];
  z.innerHTML = '<div class="fil">' + Array.from({length: 22}, (_, i) => `<b style="left:${2 + i * 4.5}%;background:${c[i % 4]};animation-delay:${-(i % 4) * .7}s"></b>`).join('') + '</div>' +
    Array.from({length: 16}, (_, i) => { const s = 2 + (i * 7 % 4); return `<i style="left:${(i * 37 + 9) % 100}%;width:${s}px;height:${s}px;opacity:${.2 + (i % 4) * .1};--dx:${(i * 53 % 90) - 45}px;animation-duration:${16 + (i * 11 % 15)}s;animation-delay:${-(i * 13 % 30)}s"></i>`; }).join('');
}

(async () => {
  try { await chargerMots(); [C0, E] = await Promise.all([api('catalogue'), api('etat')]); traduireCatalogue(); } catch { $('#page').innerHTML = `<div class="rien"><h2>${tr('Lumignon ne répond pas')}</h2><p>${tr('Fermez puis rouvrez l’application.')}</p></div>`; return; }
  rendre(); relancer();
  if (!E.reglages.position.connue && !memo.lire('lieuDemande', false)) { memo.ecrire('lieuDemande', true); demanderLieu(true); }
})();
