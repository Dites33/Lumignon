'use strict';
// Page du téléphone : lancer, éteindre, régler la luminosité. Le français sert de clé, comme dans app.js.
let E = null, F = [], MOTS = {}, occupe = 0;
const $ = s => document.querySelector(s), $$ = s => [...document.querySelectorAll(s)];
const esc = s => String(s ?? '').replace(/[&<>"']/g, c => ({'&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;'}[c]));
const langue = () => E?.langue || (['fr', 'en', 'de', 'es'].find(l => navigator.language.startsWith(l)) || 'en');
function tr(s, ...v) { // comme dans app.js : tr('texte') ou tr`texte ${valeur}`
  const k = typeof s === 'string' ? s : s.reduce((a, x, i) => a + (i ? `{${i - 1}}` : '') + x, '');
  return (MOTS[k]?.[['en', 'de', 'es'].indexOf(langue())] ?? k).replace(/\{(\d)\}/g, (x, i) => v[i] ?? x);
}
function avis(t) { const d = document.createElement('div'); d.textContent = t; $('#avis').append(d); setTimeout(() => d.remove(), 4000); }

async function api(route, corps) {
  const r = await fetch('/api/' + route, corps === undefined ? {} : {method: 'POST', headers: {'X-Lumignon': '1'}, body: JSON.stringify(corps)});
  const j = await r.json().catch(() => ({}));
  if (r.status === 401) { E = null; associer(); throw new Error(''); }
  if (!r.ok) throw new Error(tr(j.erreur || 'Lumignon ne répond pas.'));
  return j;
}
async function faire(route, corps) {
  occupe++;
  try { E = await api(route, corps); } catch (e) { if (e.message) avis(e.message); }
  occupe--; if (E) dessiner();
}

function associer() {
  if ($('#code')) return;
  $('#page').innerHTML = `<form class="carte"><h2>${tr('Associer ce téléphone')}</h2><p class="doux">${tr('Sur le PC, ouvrez Réglages, Téléphone, puis « Associer un téléphone ». Tapez ici le code affiché.')}</p>
    <input type="text" id="code" inputmode="numeric" autocomplete="one-time-code" maxlength="6" aria-label="${tr('Code à six chiffres')}"><button class="fort">${tr('Associer')}</button></form>`;
  $('form').onsubmit = async e => {
    e.preventDefault();
    try { await api('associer', {code: $('#code').value.trim()}); $('#page').innerHTML = ''; await ouvrir(); } catch (x) { if (x.message) avis(x.message); }
  };
}

const effet = id => F.find(e => e.ID === id.replace(/[@=].*$/, '')); // un compteur porte son réglage
const nomEffet = e => e.ID.includes('/perso-') ? e.Nom : tr(e.Nom); // les noms choisis par l'utilisateur ne se traduisent pas
const nomPl = p => ['noel', 'doux', 'waouh', 'voyage'].includes(p.id) ? tr(p.nom) : p.nom;
function etat(a) {
  if (a.occupe) return tr('Chargement…');
  if (a.erreur) return tr('Problème');
  if (!a.enLigne) return tr('Hors ligne');
  if (!a.allume) return tr('Éteinte');
  const p = a.joue.type === 'playlist' && E.playlists.find(p => p.id === a.joue.id);
  return p ? nomPl(p) : a.joue.type === 'inventaire' ? tr('Inventaire') : a.joue.type === 'couleur' ? (a.joue.id === 'soleil' ? tr('Blanc qui suit le soleil') : a.joue.id[0] === 'k' ? tr`Blanc ${+a.joue.id.slice(1)} K` : tr('Couleur unie')) : a.joue.type === 'musique' ? tr('Musique') : effet(a.joue.id)?.Genre === a.genre ? nomEffet(effet(a.joue.id)) : tr('Allumée');
}
function choix(id, genre, nom) {
  const pl = E.playlists.filter(p => genre ? p.genres.includes(genre) : p.genres.length), l = genre ? F.filter(e => e.Genre === genre) : [];
  return `<select data-choix="${esc(id)}" aria-label="${tr('Choisir un effet')}${nom ? ', ' + esc(nom) : ''}"><option value="">${genre ? tr('Choisir un effet') : tr('Lancer une playlist partout')}</option>
    <optgroup label="${tr('Playlists')}">${pl.map(p => `<option value="playlist:${esc(p.id)}">${esc(nomPl(p))}</option>`).join('')}</optgroup>
    ${[...new Set(l.map(e => e.Categorie))].map(c => `<optgroup label="${esc(tr(c))}">${l.filter(e => e.Categorie === c).map(e => `<option value="effet:${esc(e.ID)}">${esc(nomEffet(e))}</option>`).join('')}</optgroup>`).join('')}</select>`;
}
function dessiner() {
  document.documentElement.lang = langue();
  const actif = document.activeElement?.dataset || {}, cle = actif.choix, bouton = actif.non || actif.oui;
  $('#page').innerHTML = (E.appareils.length ? `<section class="carte"><div class="tete"><h2>${tr('Toutes les guirlandes')}</h2><button data-non="*">${tr('Tout éteindre')}</button></div>${choix('*')}</section>` : `<p class="doux">${tr('Aucune guirlande pour l’instant.')}</p>`) +
    E.appareils.map(a => `<section class="carte"><div class="tete"><div><h2>${esc(a.nom)}</h2><div class="doux">${esc(etat(a))}</div></div>${a.allume ? `<button data-non="${esc(a.id)}">${tr('Éteindre')}</button>` : a.dernier.id ? `<button data-oui="${esc(a.id)}">${tr('Allumer')}</button>` : ''}</div>
      ${choix(a.id, a.genre, a.nom)}<label class="doux">${tr('Luminosité')}<input type="range" min="1" max="100" value="${a.lumiere}" data-lum="${esc(a.id)}"></label></section>`).join('');
  if (cle) $(`[data-choix="${CSS.escape(cle)}"]`)?.focus();
  if (bouton) $(`[data-non="${CSS.escape(bouton)}"],[data-oui="${CSS.escape(bouton)}"]`)?.focus();
  $$('[data-non]').forEach(b => b.onclick = () => faire('eteindre', {appareils: [b.dataset.non]}));
  $$('[data-oui]').forEach(b => b.onclick = () => faire('jouer', {appareils: [b.dataset.oui], contenu: {type: 'reprendre', id: ''}}));
  $$('[data-lum]').forEach(b => b.onchange = () => faire('lumiere', {appareil: b.dataset.lum, valeur: +b.value}));
  $$('[data-choix]').forEach(b => b.onchange = () => {
    const k = b.value.indexOf(':'); if (k < 0) return;
    const c = {type: b.value.slice(0, k), id: b.value.slice(k + 1)}, p = E.playlists.find(p => p.id === c.id);
    faire('jouer', {appareils: b.dataset.choix === '*' ? E.appareils.filter(a => p.genres.includes(a.genre)).map(a => a.id) : [b.dataset.choix], contenu: c});
  });
}
async function ouvrir() { E = await api('etat'); F = await api('effets'); dessiner(); }
setInterval(async () => {
  if (!E || occupe || document.hidden || document.activeElement?.matches('select,input')) return;
  try { const n = await api('etat'); if (!occupe && JSON.stringify(n) !== JSON.stringify(E)) { E = n; dessiner(); } } catch {}
}, 3000);
(async () => {
  try { MOTS = await (await fetch('langues.json')).json(); } catch {}
  try { await ouvrir(); } catch (e) { if (e.message) avis(e.message); }
})();
