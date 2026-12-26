'use strict';
// --- Mur d'inventaire : un lecteur de codes-barres écrit comme un clavier, puis valide par Entrée ---
let INV = null, choixInv = null, dernierLu = null, fileLue = Promise.resolve(), filtreInv = 'tous';
const inventaire = id => INV?.find(v => v.id === id);
const vuLe = a => !a.vu.startsWith('0001');
const nbVus = v => v.articles.filter(vuLe).length;
async function actionInv(q) { // renvoie la réponse, et range la liste reçue
  const r = await api('inventaire', q), i = INV.findIndex(v => v.id === r.liste.id);
  if (q.action === 'oublier') INV.splice(i, 1); else if (i < 0) INV.push(r.liste); else INV[i] = r.liste;
  return r;
}
const tenterInv = async q => { try { return await actionInv(q); } catch (e) { avis(e.message); } };
let son;
function bip(ok) {
  if (!memo.lire('bip', true)) return;
  try { son ||= new AudioContext(); son.resume(); const o = son.createOscillator(), g = son.createGain(), t = son.currentTime; o.frequency.value = ok ? 1200 : 260; g.gain.setValueAtTime(.12, t); g.gain.exponentialRampToValueAtTime(.001, t + (ok ? .12 : .4)); o.connect(g).connect(son.destination); o.start(t); o.stop(t + .45); } catch {}
}
async function chargerInv() { try { INV = await api('inventaires'); if (vue === 'inventaire') rendre(); } catch (e) { avis(e.message); INV = []; } }

function vueInventaire() {
  if (!INV) { chargerInv(); $('#panneau').innerHTML = `<div class="ptete"><h1>${tr('Inventaire')}</h1></div>`; $('#page').innerHTML = ''; return; }
  if (!inventaire(choixInv)) choixInv = INV[0]?.id || null;
  $('#panneau').innerHTML = `<div class="ptete"><h1>${tr('Inventaire')}</h1><button class="rond" id="plus" title="${tr('Nouvelle liste')}" aria-label="${tr('Nouvelle liste')}">${ico('plus')}</button></div><div class="liste">${INV.map(v =>
    `<button class="ligne" data-i="${esc(v.id)}" ${v.id === choixInv ? 'aria-current="true"' : ''}><span class="t"><b>${esc(v.nom)}</b><small class="num" data-nb="${esc(v.id)}">${tr`${nbVus(v)} sur ${v.articles.length}`}</small></span></button>`).join('')}</div>`;
  $('#plus').onclick = () => editerInv(); $$('[data-i]').forEach(b => b.onclick = () => { choixInv = b.dataset.i; dernierLu = null; filtreInv = 'tous'; rendre(); });
  const v = inventaire(choixInv), page = $('#page');
  if (!v) {
    page.innerHTML = `<div class="rien"><h2>${tr('Votre stock sur le mur')}</h2><p style="max-width:58ch">${tr('Donnez la liste de ce qui doit être là. Chaque article prend sa place sur le rideau de LED : il passe au vert quand vous lisez son code-barres, et les manquants restent en orange.')}</p><button class="btn fort" id="n1">${ico('plus')}${tr('Créer une liste')}</button></div>`;
    $('#n1').onclick = () => editerInv(); return;
  }
  const rid = E.appareils.filter(a => a.marque !== 'ikea' && a.leds > 1 || a.genre === 'rideau');
  page.innerHTML = `<div class="dedans"><div class="rang" style="justify-content:space-between"><h1 class="num">${esc(v.nom)}</h1><b class="num inv-nb" id="v-nb" role="status"></b></div><div class="jauge"><i id="v-ja"></i></div>
    <form class="rang" id="v-f" style="margin:20px 0 10px"><input type="text" id="v-code" maxlength="64" autocomplete="off" spellcheck="false" placeholder="${tr('Lisez un code-barres, ou tapez-le')}" aria-label="${tr('Code à cocher')}" style="flex:1;min-width:220px;height:56px;font-size:19px"><button class="btn fort" style="min-height:56px">${tr('Cocher')}</button></form>
    <p id="v-lu" class="lu" role="status" aria-live="assertive"></p>
    <div class="mur" id="v-mur" aria-hidden="true"></div>
    ${rid.length ? `<div class="carte" style="margin-top:20px"><h2>${tr('Montrer sur')}</h2><div class="rang" style="margin-top:14px;justify-content:space-between"><div class="groupe">${rid.map(a => `<button class="puce" data-c="${esc(a.id)}" aria-pressed="${a === (rid.find(x => x.joue.id === v.id) || rid.find(x => x.genre === 'rideau'))}">${esc(a.nom)}</button>`).join('')}</div><button class="btn fort" id="v-go">${ico('jouer')}${tr('Afficher l’inventaire')}</button></div>
      <div class="champ" style="margin-top:14px"><div>${tr('Faire ressortir les manquants')}<small>${tr('Ils battent doucement en orange, le reste baisse.')}</small></div>${inter('v-mo', v.montrer, tr('Faire ressortir les manquants'))}</div>
      <p class="doux petit">${tr('L’affichage est envoyé en direct : Lumignon doit rester ouvert.')}</p></div>` : ''}
    <div class="carte"><div class="rang" style="justify-content:space-between;margin-bottom:10px"><div class="seg">${[['tous', tr('Tous')], ['manquants', tr('Manquants')], ['inconnus', tr('Inconnus')]].map(([k, n]) => `<button data-fi="${k}" aria-pressed="${k === filtreInv}">${n}</button>`).join('')}</div><label class="rang">${tr('Son à la lecture')}${inter('v-bip', memo.lire('bip', true), tr('Son à la lecture'))}</label></div><div id="v-l" class="articles"></div></div>
    <div class="rang" style="justify-content:space-between"><button class="btn danger" id="v-sup">${ico('poubelle')}${tr('Supprimer')}</button><div class="rang"><button class="btn" id="v-zero">${ico('tour')}${tr('Recommencer')}</button><button class="btn" id="v-ed">${tr('Modifier la liste')}</button><button class="btn" id="v-csv">${tr('Exporter en CSV')}</button></div></div></div>`;
  dessinerInv();
  $('#v-f').onsubmit = e => { e.preventDefault(); const code = $('#v-code').value.trim(); $('#v-code').value = ''; if (code) fileLue = fileLue.then(() => lireArticle(v.id, code)); $('#v-code').focus(); };
  if (!$('#dialogue').open) $('#v-code').focus({preventScroll: true});
  $$('[data-fi]').forEach(b => b.onclick = () => { filtreInv = b.dataset.fi; $$('[data-fi]').forEach(x => x.setAttribute('aria-pressed', x === b)); dessinerInv(); });
  $$('[data-c]').forEach(b => b.onclick = () => b.setAttribute('aria-pressed', b.getAttribute('aria-pressed') !== 'true'));
  if ($('#v-go')) $('#v-go').onclick = () => { const ids = $$('[data-c][aria-pressed=true]').map(b => b.dataset.c); ids.length ? jouer({type: 'inventaire', id: v.id}, ids) : avis(tr('Choisissez au moins une guirlande.')); };
  if ($('#v-mo')) $('#v-mo').onchange = e => tenterInv({action: 'montrer', liste: {id: v.id}, oui: e.target.checked});
  $('#v-bip').onchange = e => { memo.ecrire('bip', e.target.checked); bip(true); };
  $('#v-ed').onclick = () => editerInv(inventaire(v.id)); $('#v-csv').onclick = () => exporterInv(inventaire(v.id));
  $('#v-zero').onclick = async () => { if (await confirmer(tr('Recommencer l’inventaire ?'), tr('Tous les articles redeviennent manquants et les codes inconnus sont effacés. Exportez d’abord si vous voulez garder ce résultat.'), tr('Recommencer'))) { dernierLu = null; await tenterInv({action: 'zero', liste: {id: v.id}}); rendre(); } };
  $('#v-sup').onclick = async () => { if (await confirmer(tr`Supprimer « ${v.nom} » ?`, tr('La liste et ses lectures seront perdues.'), tr('Supprimer'))) { await tenterInv({action: 'oublier', liste: {id: v.id}}); rendre(); } };
}
async function lireArticle(id, code) {
  let r; try { r = await actionInv({action: 'lire', liste: {id}, code}); } catch (e) { bip(false); return avis(e.message); }
  dernierLu = {id, code, ...r}; delete dernierLu.liste; bip(r.resultat !== 'inconnu');
  if (vue === 'inventaire' && choixInv === id) dessinerInv();
}
// dessinerInv redessine ce qui change à chaque lecture, sans toucher au champ de saisie.
function dessinerInv() {
  const v = inventaire(choixInv), z = $('#v-l'); if (!v || !z) return;
  const n = v.articles.length, vus = nbVus(v), nom = a => a.nom || a.code;
  $('#v-nb').textContent = tr`${vus} sur ${n}`; $('#v-ja').style.width = vus / n * 100 + '%';
  const nb = $(`[data-nb="${CSS.escape(v.id)}"]`); if (nb) nb.textContent = tr`${vus} sur ${n}`;
  const lu = dernierLu?.id === v.id ? dernierLu : null, a = lu && v.articles[lu.rang], p = $('#v-lu');
  p.className = 'lu ' + (lu?.resultat || '');
  p.textContent = !lu ? (vus === n ? tr('Tout est là.') : '') : lu.resultat === 'inconnu' ? tr`${lu.code} n’est pas dans la liste.` : lu.resultat === 'deja' ? tr`${nom(a)} : déjà coché.` : vus === n ? tr`${nom(a)} : coché. Tout est là.` : a.lieu ? tr`${nom(a)} : coché. Emplacement : ${a.lieu}.` : tr`${nom(a)} : coché.`;
  $('#v-mur').innerHTML = v.articles.map((x, i) => `<i class="${vuLe(x) ? 'vu' : ''}${lu && lu.rang === i ? ' ici' : ''}"></i>`).join('');
  if (filtreInv === 'inconnus') { z.innerHTML = v.inconnus.length ? [...v.inconnus].reverse().map(x => `<div class="article"><span><b>${esc(x.code)}</b><small>${esc(new Date(x.vu).toLocaleString(regional(), {dateStyle: 'short', timeStyle: 'short'}))}</small></span></div>`).join('') : `<p class="doux">${tr('Aucun code inconnu.')}</p>`; return; }
  const l = v.articles.map((x, i) => [x, i]).filter(([x]) => filtreInv === 'tous' || !vuLe(x));
  z.innerHTML = l.map(([x, i]) => `<label class="article"><input type="checkbox" data-ra="${i}" ${vuLe(x) ? 'checked' : ''}><span><b>${esc(nom(x))}</b><small>${esc([x.nom ? x.code : '', x.lieu].filter(Boolean).join(' · '))}</small></span>${vuLe(x) ? `<span class="doux petit num">${esc(new Date(x.vu).toLocaleString(regional(), {dateStyle: 'short', timeStyle: 'short'}))}</span>` : ''}</label>`).join('') || `<p class="doux">${tr('Rien ne manque.')}</p>`;
  $$('[data-ra]', z).forEach(c => c.onchange = async () => { dernierLu = null; await tenterInv({action: 'cocher', liste: {id: v.id}, rang: +c.dataset.ra, oui: c.checked}); dessinerInv(); $(`[data-ra="${c.dataset.ra}"]`)?.focus({preventScroll: true}); });
}
// Le lecteur écrit où qu'on soit dans la page : la frappe part vers le champ.
addEventListener('keydown', e => { if (vue === 'inventaire' && e.key.length === 1 && e.key !== ' ' && !e.ctrlKey && !e.metaKey && !e.altKey && !$('#dialogue').open && !document.activeElement?.matches?.('input[type=text],input[type=search],select')) $('#v-code')?.focus(); }, true);

// --- Listes : texte collé ou fichier CSV ---
function lireCSV(t) {
  t = t.replace(/^\ufeff/, ''); const tete = t.split(/\r?\n/, 1)[0], sep = ['\t', ';', ','].map(s => [tete.split(s).length, s]).sort((a, b) => b[0] - a[0])[0]; const s = sep[0] > 1 ? sep[1] : '\t';
  const lignes = []; let l = [], c = '', q = false;
  for (let i = 0; i < t.length; i++) {
    const x = t[i];
    if (q) { if (x !== '"') c += x; else if (t[i + 1] === '"') { c += '"'; i++; } else q = false; }
    else if (x === '"' && !c) q = true; else if (x === s) { l.push(c); c = ''; }
    else if (x === '\n') { l.push(c); lignes.push(l); l = []; c = ''; } else if (x !== '\r') c += x;
  }
  l.push(c); lignes.push(l);
  const NOMS = {code: /^(code|code.?barres?|ean|ean13|s\/?n|serial|serie|n. ?(de )?serie|numero.*|reference|ref|sku|barcode|id|seriennummer|codigo)$/, nom: /^(nom|name|designation|libelle|modele|model|description|article|produit|item|bezeichnung|nombre)$/, lieu: /^(lieu|place|emplacement|location|rayon|site|zone|ort|ubicacion)$/};
  const cles = lignes[0].map(x => Object.keys(NOMS).find(k => NOMS[k].test(sans(x.trim())))), entete = cles.includes('code'), k = entete ? {code: cles.indexOf('code'), nom: cles.indexOf('nom'), lieu: cles.indexOf('lieu')} : {code: 0, nom: 1, lieu: 2};
  return lignes.slice(entete ? 1 : 0).map(x => ({code: (x[k.code] || '').trim(), nom: (x[k.nom] || '').trim(), lieu: (x[k.lieu] || '').trim()})).filter(x => x.code);
}
const champCSV = s => { s = String(s); if (/^[=+\-@\t\r]/.test(s)) s = "'" + s; return /[";\n\r]/.test(s) ? '"' + s.replace(/"/g, '""') + '"' : s; }; // une apostrophe : le tableur n'y voit plus une formule
function editerInv(v) {
  const texte = v ? v.articles.map(a => [a.code, a.nom, a.lieu].map(x => /[";\n]/.test(x) ? '"' + x.replace(/"/g, '""') + '"' : x).join(';').replace(/;+$/, '')).join('\n') : '';
  const d = dialogue(`<h2>${v ? tr('Modifier la liste') : tr('Nouvelle liste')}</h2><p>${tr('Une ligne par article : code, nom, emplacement. Collez-la depuis un tableur, ou ouvrez un fichier CSV. Seul le code est obligatoire.')}</p><form><input type="text" id="i-nom" maxlength="60" required value="${esc(v?.nom || '')}" placeholder="${tr('Nom de la liste')}" aria-label="${tr('Nom de la liste')}" style="width:100%">
    <textarea id="i-t" rows="11" spellcheck="false" aria-label="${tr('Articles')}" placeholder="SN-0001;${tr('Terminal de lecture')};A1">${esc(texte)}</textarea><div class="rang" style="justify-content:space-between"><button type="button" class="btn" id="i-f">${ico('dossier')}${tr('Ouvrir un CSV')}</button><span class="doux num" id="i-n" role="status"></span></div>
    <div class="actions"><button type="button" class="btn" data-fermer>${tr('Annuler')}</button><button class="btn fort">${tr('Enregistrer')}</button></div></form>`, true);
  const t = $('#i-t'); let l = []; const compter = () => { l = lireCSV(t.value); $('#i-n').textContent = l.length > 2000 ? tr('Une liste a 2000 articles au plus.') : tr`Articles : ${l.length}`; $('.fort', d).disabled = !l.length || l.length > 2000; }; t.oninput = compter; compter();
  $('#i-f').onclick = async () => {
    const f = await fichier('.csv,.txt,text/csv'); if (!f) return; if (f.size > 2e6) return avis(tr('Ce fichier est trop gros.'));
    const b = await f.arrayBuffer(); try { t.value = new TextDecoder('utf-8', {fatal: true}).decode(b); } catch { t.value = new TextDecoder('windows-1252').decode(b); } // Excel enregistre souvent ainsi
    if (!$('#i-nom').value) $('#i-nom').value = f.name.replace(/\.\w+$/, '').slice(0, 60); compter();
  };
  $('form', d).onsubmit = async e => { e.preventDefault(); const r = await tenterInv({action: 'garder', liste: {id: v?.id || '', nom: $('#i-nom').value, articles: l}}); if (r) { choixInv = r.liste.id; dernierLu = null; d.close(); rendre(); } };
}
function telecharger(blob, nom) { const u = URL.createObjectURL(blob); Object.assign(document.createElement('a'), {href: u, download: nom}).click(); setTimeout(() => URL.revokeObjectURL(u), 60000); }
const nomFichier = (s, defaut) => sans(s).replace(/[^a-z0-9]+/g, '-').replace(/^-|-$/g, '') || defaut;
function exporterInv(v) {
  const q = d => { const x = new Date(d), n = k => String(k).padStart(2, '0'); return `${versDate(x)} ${n(x.getHours())}:${n(x.getMinutes())}:${n(x.getSeconds())}`; };
  const l = [[tr('Code'), tr('Nom'), tr('Emplacement'), tr('État'), tr('Date')], ...v.articles.map(a => [a.code, a.nom, a.lieu, vuLe(a) ? tr('Présent') : tr('Manquant'), vuLe(a) ? q(a.vu) : '']), ...v.inconnus.map(x => [x.code, '', '', tr('Inconnu'), q(x.vu)])];
  telecharger(new Blob(['\ufeff' + l.map(x => x.map(champCSV).join(';')).join('\r\n') + '\r\n'], {type: 'text/csv'}), `${nomFichier(v.nom, 'inventaire')}-${versDate(new Date())}.csv`); avis(tr('Fichier enregistré dans vos téléchargements.'));
}
