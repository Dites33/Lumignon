'use strict';
// Écran « Produits supportés » : ce que Lumignon sait faire de chaque produit, et les effets conseillés.
let choixProduit = null, marqueProduit = '', autresEffets = false;
const MARQUES = {twinkly: 'Twinkly', govee: 'Govee', wled: 'WLED', lifx: 'LIFX', nanoleaf: 'Nanoleaf', yeelight: 'Yeelight', wiz: 'WiZ', ikea: 'IKEA'};
const etatProduit = p => ({
  essaye: ['on', tr('Essayé'), tr('Une vraie guirlande de ce modèle a servi à mettre Lumignon au point.')],
  documente: ['doc', tr('Documenté, pas essayé'), p.marque === 'govee' ? tr('Ce modèle figure dans la liste officielle Govee des lampes à contrôle LAN. Nous ne l’avons pas eu entre les mains.') : p.marque === 'twinkly' ? tr('Ce modèle est décrit dans la documentation libre de l’API Twinkly. Nous ne l’avons pas eu entre les mains.') : tr('Ce modèle est cité dans la documentation de l’API locale de la marque, officielle ou libre. Nous ne l’avons pas eu entre les mains.')],
  communaute: ['doc', tr('Selon la communauté'), p.marque === 'ikea' ? (p.couleur === 'blanc' ? tr('Il faut le boîtier Dirigera. Cette lampe ne fait que du blanc : un effet y devient un blanc fixe, plus chaud ou plus froid si elle sait le régler.') : tr('Il faut le boîtier Dirigera. IKEA ne documente pas son pilotage, décrit par des projets libres. La lampe suit les couleurs lentement, en fondu.')) : p.marque === 'wiz' ? tr('Commandes locales non documentées par la marque, mais décrites par le projet libre pywizlight. Nous n’avons pas eu cette lampe entre les mains.') : tr('Absent de la liste officielle Govee, mais piloté par le projet libre govee-local-api. À vérifier : l’option « Contrôle LAN » doit apparaître dans l’appli Govee Home.')],
  probable: ['doc', tr('Probable, pas essayé'), tr('Ce produit devrait répondre à la même API locale que les autres Twinkly. Aucun document ne cite ce modèle.')],
  limite: ['lim', tr('Couleurs limitées'), tr('Ces LED ne font que du blanc et de l’ambre. Lumignon peut lancer un effet, mais les couleurs ne seront pas celles de l’aperçu.')],
  non: ['', tr('Non pilotable'), tr('Nous n’avons trouvé aucune commande par le réseau local pour ce modèle. Lumignon ne peut pas l’animer.')],
}[p.etat]);
const uneCouleur = p => ['yeelight', 'wiz', 'ikea'].includes(p.marque) || p.marque === 'lifx' && ['Ampoules Color', 'Downlight'].includes(p.nom);
const nombreLocal = s => langue() === 'en' ? s.replace(/(\d),(\d)/g, '$1.$2') : s;
const idProduit = p => p.marque + '/' + p.modeles[0];
const possede = p => E.appareils.filter(a => a.marque === p.marque && (p.marque === 'wled' || p.marque === 'ikea' && /^ampoules/i.test(p.nom) && /^(tradfri ?bulb|kajplats)/i.test(a.modele) && !!a.blanc === (p.couleur === 'blanc') || p.modeles.some(m => a.modele.toUpperCase().startsWith(m.toUpperCase()))));
const couleurProduit = p => ({rgb: tr('Multicolore'), rgbw: tr('Multicolore et blanc'), blancs: tr('Blancs et ambre'), blanc: tr('Blanc')})[p.couleur];

function vueProduits() {
  const f = sans(filtre), l = C.produits.filter(p => (!marqueProduit || p.marque === marqueProduit) && (!f || sans([MARQUES[p.marque], p.nom, tr(p.nom), tr(p.famille), etatProduit(p)[1], ...p.modeles].join(' ')).includes(f)));
  const ligne = p => { const [pt, nom] = etatProduit(p), id = idProduit(p); return `<button class="ligne" data-pr="${esc(id)}" ${id === choixProduit ? 'aria-current="true"' : ''}><span class="t"><b>${esc(tr(p.nom))}</b><small>${esc(MARQUES[p.marque])} · ${esc(nom)}</small></span><span class="pt ${pt}"></span></button>`; };
  const miens = l.filter(p => possede(p).length), familles = [...new Set(l.map(p => p.famille))];
  $('#panneau').innerHTML = `<div class="ptete"><h1>${tr('Produits supportés')}</h1></div><div class="groupe" style="padding:0 24px 8px">${[['', tr('Tous')], ...Object.entries(MARQUES)].map(([k, n]) => `<button class="puce" data-ma="${k}" aria-pressed="${k === marqueProduit}">${n}</button>`).join('')}</div>
    <div class="liste">${miens.length ? `<h2>${tr('Vos guirlandes')}</h2>${miens.map(ligne).join('')}` : ''}${familles.map(x => `<h2>${esc(tr(x))}</h2>${l.filter(p => p.famille === x).map(ligne).join('')}`).join('') || `<div class="rien">${tr('Aucun produit ne correspond.')}</div>`}</div>`;
  $$('[data-ma]').forEach(b => b.onclick = () => { marqueProduit = b.dataset.ma; rendre(); });
  $$('[data-pr]').forEach(b => b.onclick = () => { choixProduit = b.dataset.pr; autresEffets = false; const y = $('#panneau .liste').scrollTop; rendre(); $('#panneau .liste').scrollTop = y; });
  const p = C.produits.find(x => idProduit(x) === choixProduit);
  p ? ficheProduit(p) : sommaireProduits();
}

function sommaireProduits() {
  const etats = ['essaye', 'documente', 'communaute', 'probable', 'limite', 'non'], lien = (u, t) => `<a href="${u}" data-lien style="color:var(--accent2)">${t}</a>`;
  $('#page').innerHTML = `<div class="dedans"><div class="carte"><h2>${tr('Votre guirlande est-elle prise en charge ?')}</h2><p>${tr`${C.produits.length} produits de huit marques, relevés en décembre 2026. Choisissez-en un pour voir ses caractéristiques et les effets qui lui vont.`}</p>
    ${etats.map(e => { const l = C.produits.filter(p => p.etat === e), [pt, nom, texte] = etatProduit(l[0]); return `<div class="champ"><div><span class="pt ${pt}" style="display:inline-block;margin-right:10px"></span>${nom}<small>${e === 'communaute' ? tr('Piloté par un projet libre, sans documentation de la marque. À vérifier sur votre lampe.') : e === 'documente' ? tr('Le modèle est cité dans une documentation de l’API locale. Nous ne l’avons pas eu entre les mains.') : texte}</small></div><b class="num">${l.length}</b></div>`; }).join('')}</div>
    <div class="carte"><h2>${tr('Sources')}</h2><p>${tr('Les caractéristiques Twinkly et Govee viennent des fiches des boutiques, celles des autres marques de la documentation de leur API. Les accessoires et les appareils sans lumière sont laissés de côté. Un modèle absent peut quand même marcher : lancez une recherche.')}</p>
      <div class="champ"><div>Twinkly</div><div class="rang">${lien('https://twinkly.com/fr-fr/collections/all?view=ldc-shop', tr('Boutique'))}${lien('https://xled-docs.readthedocs.io/en/latest/', tr('Documentation de l’API'))}</div></div>
      <div class="champ"><div>Govee</div><div class="rang">${lien('https://eu.govee.com/fr-fr/collections/all-products', tr('Boutique'))}${lien('https://app-h5.govee.com/user-manual/wlan-guide', tr('Liste officielle LAN'))}${lien('https://github.com/Galorhallen/govee-local-api', 'govee-local-api')}</div></div>
      ${[['WLED', 'https://kno.wled.ge/'], ['LIFX', 'https://github.com/LIFX/products'], ['Nanoleaf', 'https://www.openhab.org/addons/bindings/nanoleaf'], ['Yeelight', 'https://github.com/skorokithakis/python-yeelight'], ['WiZ', 'https://github.com/sbidy/pywizlight'], ['IKEA', 'https://github.com/lpgera/dirigera']].map(([n, u]) => `<div class="champ"><div>${n}</div><div class="rang">${lien(u, tr('Documentation'))}</div></div>`).join('')}</div></div>`;
}

function ficheProduit(p) {
  const [pt, etat, texte] = etatProduit(p), a = possede(p)[0], page = $('#page');
  const forme = a || {genre: p.genre, leds: [210, 480, 500].includes(+p.leds) ? +p.leds : 0, texte: ''}, genre = forme.genre;
  const l = p.etat === 'non' ? [] : proposes(e => e.genre === genre), neufs = l.filter(e => C.nouveaux.includes(e.id)), autres = l.filter(e => !C.nouveaux.includes(e.id));
  const carre = e => { const html = tuile(e, forme); return a ? html : html.replace('<button', '<div').replace('</button>', '</div>'); };
  const groupes = x => C.categories.map(c => { const m = x.filter(e => e.categorie === c); return !m.length ? '' : `<h2 class="cat">${esc(c)}</h2><div class="tuiles">${m.map(carre).join('')}</div>`; }).join('');
  const champ = (n, v) => v ? `<div class="champ"><div>${n}</div><span class="num">${esc(nombreLocal(v))}</span></div>` : '';
  const seg = p.marque !== 'govee' || p.etat === 'non' ? '' : p.segments > 1 ? tr`Les effets avancent sur ${p.segments} segments, un nombre à régler ou à vérifier dans les réglages de la lampe.` : tr('Sans nombre de segments, toute la lampe change de couleur à la fois. Les douze effets ci-dessous sont prévus pour cela.');
  page.innerHTML = `<div class="dedans"><section class="hero" style="min-height:240px">${neufs.length ? `<canvas data-ap="${esc((neufs.find(e => e.id.endsWith('/galaxie') || e.id.endsWith('/supernova')) || neufs[0]).id)}" data-leds="${genre === 'rideau' ? forme.leds : 0}" data-centre=".77" aria-hidden="true"></canvas>` : ''}<div class="txt">
      <span class="etat"><span class="pt ${pt}"></span>${etat}</span><h1>${esc(tr(p.nom))}</h1><div class="meta">${esc(MARQUES[p.marque])} · ${p.modeles.map(esc).join(', ')}</div>
      <div class="rang">${a ? `<button class="btn fort" id="pr-ouvrir">${ico('guirlande')}${esc(tr`Ouvrir ${a.nom}`)}</button>` : ''}${p.page ? `<a class="btn" style="text-decoration:none" data-lien href="${p.marque === 'govee' ? 'https://eu.govee.com' : 'https://twinkly.com'}/fr-fr/products/${esc(p.page)}">${tr('Voir la fiche en boutique')}</a>` : ''}</div></div></section>
    <div class="note ${p.etat === 'non' ? 'err' : ''}"><span>${texte} ${seg}</span></div>
    <div class="carte" style="margin-top:20px"><h2>${tr('Caractéristiques')}</h2><p>${['twinkly', 'govee'].includes(p.marque) ? tr('D’après la boutique. Une valeur absente n’est pas indiquée sur la fiche.') : tr('D’après la documentation de l’API locale. Une valeur absente n’y est pas indiquée.')}</p>
      ${champ(tr('Références'), p.modeles.join(', '))}${champ(tr('Nombre de LED ou de lampes'), p.leds)}${champ(tr('Dimensions'), p.taille)}${champ(tr('Couleurs'), couleurProduit(p))}${champ(tr('Indice de protection'), p.pose)}${champ(tr('Puissance'), p.puissance)}${p.segments > 1 ? champ(tr('Segments connus'), String(p.segments)) : ''}</div>
    ${l.length ? `<h2 style="font-size:24px;margin:30px 0 4px">${tr`${neufs.length} effets choisis pour ce produit`}</h2><p class="doux">${a ? tr('Cliquez sur un effet pour le lancer.') : (p.marque === 'govee' && p.segments < 2 || uneCouleur(p)) ? tr('Aperçu sur une guirlande. Une lampe d’une seule couleur montre les mêmes teintes l’une après l’autre.') : tr('Aperçu calculé comme sur la vraie guirlande.')}</p>
      <div style="margin-top:18px">${groupes(neufs)}</div>${autres.length ? autresEffets ? groupes(autres) : `<button class="btn" id="pr-autres" style="margin-top:24px">${tr`Voir les ${autres.length} autres effets`}</button>` : ''}` : ''}</div>`;
  if (a) {
    $('#pr-ouvrir').onclick = () => { choixApp = a.id; aller('guirlandes'); };
    $$('[data-e]', page).forEach(b => b.onclick = () => { choixApp = a.id; b.dataset.e === 'rideau/texte' ? ecrireTexte(a) : jouer({type: 'effet', id: b.dataset.e}, [a.id]); });
  }
  if ($('#pr-autres')) $('#pr-autres').onclick = () => { autresEffets = true; rendre(); };
}
