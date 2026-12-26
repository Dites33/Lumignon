'use strict';
// --- Aide : un texte par langue dans aide/, une capture par écran et par langue ---
// Format : « ## id | titre | écran », « !capture | légende », « ### titre », « 1. », « - », « > remarque ».
// [[Libellé]] est la clé française d'un bouton : l'aide montre donc toujours le mot affiché à l'écran.
let AIDE = null, choixAide = null, langueAide = '';
const PAGE_AIDE = {guirlandes: 'lampes', playlists: 'playlists', createur: 'creer', programme: 'horaires', boutons: 'boutons', produits: 'produits', reglages: 'reglages'};
const SECTION_AIDE = {telephone: 'telephone', confort: 'depannage', apropos: 'donnees', reseau: 'demarrer'};
function lireAide(t) {
  return t.split(/^## /m).slice(1).map(x => { const [tete, ...l] = x.trim().split('\n'), [id, titre, ecran] = tete.split(' | '); return {id, titre, ecran, l}; });
}
const ligneAide = s => esc(s).replace(/\[\[(.+?)\]\]/g, (_, k) => `<b>${esc(tr(k.replace(/&#39;/g, "'")))}</b>`).replace(/`(.+?)`/g, '<code>$1</code>');
function corpsAide(c) {
  let html = '', ouvert = '';
  const fermer = () => { if (ouvert) html += `</${ouvert}>`; ouvert = ''; }, puce = (b, t) => { if (ouvert !== b) { fermer(); html += `<${b}>`; ouvert = b; } html += `<li>${ligneAide(t)}</li>`; };
  for (const x of c.l) {
    let m;
    if (m = x.match(/^\d+\. (.*)/)) { puce('ol', m[1]); continue; }
    if (m = x.match(/^- (.*)/)) { puce('ul', m[1]); continue; }
    fermer();
    if (m = x.match(/^!(\w+) \| (.*)/)) html += `<figure><button data-vue="${m[1]}" title="${tr('Agrandir')}"><img src="aide/${langueAide}/${m[1]}.webp" alt="${esc(m[2])}" width="1320" height="860"></button><figcaption>${esc(m[2])}</figcaption></figure>`;
    else if (m = x.match(/^### (.*)/)) html += `<h2>${esc(m[1])}</h2>`;
    else if (m = x.match(/^> (.*)/)) html += `<div class="note"><span>${ligneAide(m[1])}</span></div>`;
    else if (x) html += `<p>${ligneAide(x)}</p>`;
  }
  fermer(); return html;
}
async function chargerAide() {
  const l = langue();
  try { const r = await fetch(`aide/${l}.md`); if (!r.ok) throw 0; AIDE = lireAide(await r.text()); langueAide = l; if (vue === 'aide') rendre(); }
  catch { avis(tr('L’aide n’a pas pu être ouverte.')); }
}
const texteAide = c => sans([c.titre, ...c.l].join(' ').replace(/\[\[(.+?)\]\]/g, (_, k) => tr(k)));
function vueAide() {
  const page = $('#page');
  if (!AIDE || langueAide !== langue()) { $('#panneau').innerHTML = `<div class="ptete"><h1>${tr('Aide')}</h1></div>`; page.innerHTML = ''; chargerAide(); return; }
  const mots = sans(filtre).split(/\s+/).filter(Boolean), l = AIDE.filter(c => { const t = texteAide(c); return mots.every(m => t.includes(m)); });
  if (!l.some(c => c.id === choixAide)) choixAide = l[0]?.id || null;
  $('#panneau').innerHTML = `<div class="ptete"><h1>${tr('Aide')}</h1></div><div class="liste">${l.map(c => `<button class="ligne" data-ai="${c.id}" ${c.id === choixAide ? 'aria-current="true"' : ''}><span class="t"><b>${esc(c.titre)}</b></span></button>`).join('')}</div>`;
  $$('[data-ai]').forEach(b => b.onclick = () => { choixAide = b.dataset.ai; const y = $('#panneau .liste').scrollTop; rendre(); $('#panneau .liste').scrollTop = y; page.scrollTop = 0; });
  const c = l.find(x => x.id === choixAide), suite = AIDE[AIDE.indexOf(c) + 1];
  if (!c) { page.innerHTML = `<div class="rien">${tr('Rien trouvé dans l’aide.')}</div>`; return; }
  page.innerHTML = `<article class="aide"><div class="rang" style="justify-content:space-between"><h1>${esc(c.titre)}</h1><button class="btn p" id="ai-va">${tr('Ouvrir cet écran')}</button></div>${corpsAide(c)}
    ${suite && !filtre ? `<button class="btn" id="ai-suite">${tr('Suite')} : ${esc(suite.titre)}</button>` : ''}</article>`;
  $('#ai-va').onclick = () => { const [v, s] = c.ecran.split(':'); if (s) section = s; aller(v); };
  if ($('#ai-suite')) $('#ai-suite').onclick = () => { choixAide = suite.id; rendre(); page.scrollTop = 0; $('#page').focus(); };
  $$('[data-vue]').forEach(b => b.onclick = () => dialogue(`<h2>${esc(c.titre)}</h2>${b.innerHTML.replace(/ width.*?>/, ' style="width:100%;border-radius:12px">')}<div class="actions"><button class="btn" data-fermer>${tr('Fermer')}</button></div>`, true));
}
// ouvrirAide montre la page qui parle de l'écran affiché.
function ouvrirAide() { choixAide = vue === 'createur' && dessin ? 'dessiner' : vue === 'reglages' && SECTION_AIDE[section] || PAGE_AIDE[vue] || 'demarrer'; if (vue === 'guirlandes' && !E.appareils.length) choixAide = 'demarrer'; aller('aide'); }
