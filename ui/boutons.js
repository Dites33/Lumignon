'use strict';
// --- Boutons et capteurs IKEA : chaque geste lance un effet ---
const GESTES = {simple: 'Appui court', double: 'Double appui', long: 'Appui long', allume: 'Touche « allumer »', eteint: 'Touche « éteindre »', mouvement: 'Mouvement détecté', calme: 'Plus de mouvement', ouvert: 'Ouverture', ferme: 'Fermeture', fuite: 'Fuite d’eau détectée', sec: 'Plus de fuite'};
const TYPES_IKEA = {bouton: 'Bouton', mouvement: 'Détecteur de mouvement', ouverture: 'Détecteur d’ouverture', eau: 'Détecteur de fuite'};
let choixBouton = null, bouton = null; // bouton : brouillon du réglage ouvert
const commande = id => E.commandes.find(c => c.id === id);
const nomCommande = id => commande(id)?.nom || tr('Appareil introuvable');
const aIkea = () => E.appareils.some(a => a.marque === 'ikea');
const boutonNeuf = () => ({id: '', nom: '', active: true, source: '', geste: '', action: 'jouer', cibles: E.appareils.filter(a => a.id === choixApp).map(a => ({appareil: a.id, contenu: {type: 'reprendre', id: ''}})), lumiere: 0, duree: 0, nuit: false, modifie: true});
async function quitterBouton() {
  if (bouton?.modifie && !await confirmer(tr('Abandonner les changements ?'), tr('Ce bouton n’est pas enregistré.'), tr('Abandonner'))) return false;
  bouton = null; return true;
}
const segHoraires = () => `<div class="seg" style="margin:0 24px 6px">${[['programme', tr('Horaires')], ['boutons', tr('Boutons')]].map(([v, n]) => `<button data-vh="${v}" aria-pressed="${vue === v}" style="flex:1">${n}</button>`).join('')}</div>`;
const lierSegHoraires = () => $$('[data-vh]').forEach(b => b.onclick = () => b.dataset.vh !== vue && aller(b.dataset.vh));

function vueBoutons() {
  const l = E.declencheurs;
  if (!bouton) { if (!l.some(d => d.id === choixBouton)) choixBouton = l[0]?.id ?? null; const d = l.find(x => x.id === choixBouton); bouton = d ? copie(d) : null; }
  $('#panneau').innerHTML = `<div class="ptete"><h1>${tr('Boutons')}</h1><button class="rond" id="plus" ${aIkea() ? '' : 'disabled'} title="${tr('Nouveau bouton')}" aria-label="${tr('Nouveau bouton')}">${ico('plus')}</button></div>${segHoraires()}<div class="liste">${l.map(d =>
    `<div class="ligne" ${d.id === choixBouton ? 'aria-current="true"' : ''}><button class="t" style="text-align:left" data-r="${esc(d.id)}"><b>${esc(d.nom || nomCommande(d.source))}</b><small>${esc(tr(GESTES[d.geste]))}</small></button>${inter('bo-' + d.id, d.active, tr`Activer ${d.nom || nomCommande(d.source)}`)}</div>`).join('')}</div>`;
  lierSegHoraires();
  const nouveau = async () => { if (!await quitterBouton()) return; choixBouton = ''; bouton = boutonNeuf(); rendre(); };
  $('#plus').onclick = nouveau;
  $$('#panneau [data-r]').forEach(b => b.onclick = async () => { if (await quitterBouton()) { choixBouton = b.dataset.r; rendre(); } });
  l.forEach(d => $('#bo-' + d.id).onchange = e => { const v = e.target.checked; if (bouton?.id === d.id) bouton.active = v; faire('declencheurs', l.map(x => x.id === d.id ? {...x, active: v} : x)); });
  const b = bouton, page = $('#page');
  if (!b) {
    page.innerHTML = `<div class="rien"><h2>${tr('Un bouton IKEA peut tout lancer')}</h2><p style="max-width:56ch">${tr('Un appui, une porte qui s’ouvre ou un passage dans le couloir, et vos lampes jouent l’effet choisi, quelle que soit leur marque.')}</p>${aIkea() ? `<button class="btn fort" id="n1">${tr('Programmer un bouton')}</button>` : `<p>${tr('Il faut une Dirigera associée à Lumignon.')}</p><button class="btn fort" id="n2">${ico('plus')}${tr('Associer la Dirigera')}</button>`}</div>`;
    if ($('#n1')) $('#n1').onclick = nouveau; if ($('#n2')) $('#n2').onclick = () => ajouter('ikea', E.associer.find(x => x.marque === 'ikea')?.ip || ''); return;
  }
  const c = commande(b.source), jouerQ = b.action !== 'eteindre';
  page.innerHTML = `<div class="dedans"><input class="titre-edit" type="text" id="b-nom" value="${esc(b.nom)}" maxlength="40" placeholder="${esc(c ? c.nom : tr('Nouveau bouton'))}" aria-label="${tr('Nom')}" style="margin-bottom:14px">
    ${E.ecoute ? '' : `<div class="note" style="margin:0 0 20px"><span>${tr('Connexion à la Dirigera… Vérifiez qu’elle est allumée si ce message reste.')}</span></div>`}
    <div class="carte"><h2>${tr('Quand')}</h2>
      <div class="champ" style="border:0"><div>${tr('Bouton ou capteur')}<small>${c ? esc([tr(TYPES_IKEA[c.type]), c.piece, c.pile >= 0 ? tr`pile ${c.pile} %` : '', c.joignable ? '' : tr('Hors ligne')].filter(Boolean).join(' · ')) : tr('Appuyez dessus pour le trouver tout de suite.')}</small></div>
        <div class="rang"><select id="b-src" class="long" aria-label="${tr('Bouton ou capteur')}"><option value="">${tr('Choisir')}</option>${b.source && !c ? `<option value="${esc(b.source)}" selected>${tr('Appareil introuvable')}</option>` : ''}${E.commandes.map(x => `<option value="${esc(x.id)}" ${x.id === b.source ? 'selected' : ''}>${esc(x.nom + (x.piece ? ' (' + x.piece + ')' : ''))}</option>`).join('')}</select><button class="btn" id="b-cap">${tr('Le trouver')}</button></div></div>
      ${c ? `<div class="champ"><div>${tr('Geste')}<small>${c.type === 'bouton' ? tr('Tous les boutons ne connaissent pas tous les gestes : « Le trouver » donne le bon.') : ''}</small></div><select id="b-ge" class="long" aria-label="${tr('Geste')}">${c.gestes.map(g => `<option value="${g}" ${g === b.geste ? 'selected' : ''}>${tr(GESTES[g])}</option>`).join('')}</select></div>` : ''}
      <div class="champ"><div>${tr('Seulement la nuit')}<small>${E.soleil.connu ? tr`Du coucher au lever du soleil : aujourd’hui, ${heure(E.soleil.coucher)} et ${heure(E.soleil.lever)}.` : tr('De 20 h à 7 h, tant que le lieu n’est pas indiqué.')}</small></div>${inter('b-nuit', b.nuit, tr('Seulement la nuit'))}</div></div>
    <div class="carte"><h2>${tr('Quoi')}</h2>
      <div class="champ" style="border:0"><div>${tr('Action')}<small>${b.action === 'basculer' ? tr('Le premier appui lance, le suivant éteint.') : ''}</small></div><select id="b-ac" class="long" aria-label="${tr('Action')}">${[['jouer', tr('Lancer')], ['basculer', tr('Lancer, puis éteindre')], ['eteindre', tr('Éteindre')]].map(([k, n]) => `<option value="${k}" ${k === b.action ? 'selected' : ''}>${n}</option>`).join('')}</select></div>
      ${champsCibles(b, jouerQ, true)}
      ${jouerQ ? champLumiere(b) : ''}
      ${b.action === 'jouer' ? `<div class="champ"><div>${tr('Remettre comme avant')}<small>${tr('Une nouvelle détection prolonge la durée. Si vous changez la lampe entre-temps, elle garde votre choix.')}</small></div><select id="b-du" aria-label="${tr('Remettre comme avant')}">${[...new Set([0, 1, 2, 5, 10, 30, 60, 120, b.duree])].sort((x, y) => x - y).map(m => `<option value="${m}" ${m === b.duree ? 'selected' : ''}>${m ? tr`Après ${m} min` : tr('Non')}</option>`).join('')}</select></div>` : ''}</div>
    <div class="rang" style="justify-content:space-between">${b.id ? `<button class="btn danger" id="b-sup">${ico('poubelle')}${tr('Supprimer')}</button>` : `<button class="btn" id="b-ann">${tr('Annuler')}</button>`}<div class="rang"><button class="btn" id="b-ess">${ico('jouer')}${tr('Essayer')}</button><button class="btn fort" id="b-ok" ${b.modifie ? '' : 'disabled'}>${tr('Enregistrer')}</button></div></div>
    <p class="doux petit" style="margin-top:18px">${tr('Ces réglages s’ajoutent à ceux de l’appli IKEA : si le bouton y commande déjà une lampe, les deux se feront. Lumignon doit rester ouvert, même réduit près de l’horloge.')}</p></div>`;
  const ch = (redessin = true) => { b.modifie = true; if (redessin) rendre(); else $('#b-ok').disabled = false; };
  const prendre = (id, g) => { b.source = id; const x = commande(id); b.geste = x?.gestes.includes(g) ? g : x?.gestes[0] || ''; ch(); };
  $('#b-nom').oninput = e => { b.nom = e.target.value; ch(false); };
  $('#b-src').onchange = e => prendre(e.target.value, b.geste);
  if ($('#b-ge')) $('#b-ge').onchange = e => { b.geste = e.target.value; ch(false); };
  $('#b-nuit').onchange = e => { b.nuit = e.target.checked; ch(false); };
  $('#b-ac').onchange = e => { b.action = e.target.value; ch(); };
  if ($('#b-du')) $('#b-du').onchange = e => { b.duree = +e.target.value; ch(false); };
  lierCibles(b, ch);
  $('#b-cap').onclick = () => trouverBouton(prendre);
  const pret = () => !b.source || !b.geste ? avis(tr('Choisissez un bouton ou un capteur, et ce qui le déclenche.')) : !b.cibles.length ? avis(tr('Choisissez au moins une guirlande.')) : true;
  const propre = () => { const d = copie(b); delete d.modifie; return d; };
  $('#b-ess').onclick = () => { if (pret()) faire('declencher', propre(), {tout: false}); };
  $('#b-ok').onclick = async () => {
    if (!pret()) return; const d = propre(), avant = new Set(E.declencheurs.map(x => x.id));
    if (await faire('declencheurs', d.id ? E.declencheurs.map(x => x.id === d.id ? d : x) : [...E.declencheurs, d], {tout: false})) { choixBouton = d.id || E.declencheurs.find(x => !avant.has(x.id))?.id; bouton = null; rendre(); avis(tr('Bouton enregistré.')); }
  };
  if ($('#b-ann')) $('#b-ann').onclick = () => { bouton = null; choixBouton = null; rendre(); };
  if ($('#b-sup')) $('#b-sup').onclick = async () => { if (await confirmer(tr`Supprimer « ${b.nom || nomCommande(b.source)} » ?`, tr('Le bouton ne lancera plus rien dans Lumignon. L’appli IKEA ne change pas.'), tr('Supprimer'))) { bouton = null; faire('declencheurs', E.declencheurs.filter(x => x.id !== b.id)); } };
}
// trouverBouton attend le prochain appui reçu par la Dirigera.
async function trouverBouton(prendre) {
  const d = dialogue(`<h2>${tr('Appuyez sur le bouton')}</h2><p role="status">${tr('Faites le geste voulu : appui court, double ou long. Pour un capteur, passez devant ou ouvrez la porte.')}</p><div class="actions"><button class="btn" data-fermer>${tr('Annuler')}</button></div>`), marque = d._geste = {};
  let avant; try { avant = (await api('geste')).quand; } catch { return; }
  while (d.open && d._geste === marque) {
    await new Promise(ok => setTimeout(ok, 500));
    let g; try { g = await api('geste'); } catch { continue; }
    if (g.quand === avant || !d.open || d._geste !== marque) continue;
    if (!commande(g.id)) try { recevoir(await api('etat'), true); } catch {}
    d.close(); prendre(g.id, g.geste); return avis(tr`${nomCommande(g.id)} : ${tr(GESTES[g.geste])}`);
  }
}
