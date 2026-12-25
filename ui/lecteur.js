'use strict';
// Lecteur de fichiers : lit un dossier choisi par l'utilisateur, dans la fenêtre. Les fichiers ne passent
// pas par le moteur ; Lumignon ne retient que l'accès au dossier, que le navigateur redemande.
const Lecteur = (() => {
  const FORMATS = /\.(mp3|flac|wav|ogg|oga|opus|m4a|aac)$/i, MAX = 5000;
  let pistes = [], ordre = [], rang = 0, dossier = '', ctx = null, noeud = null, volume = null, url = '', echecs = 0, sorties = [];
  const son = new Audio();
  const nom = p => p.nom.replace(/\.[^.]+$/, '');
  const actuelle = () => pistes[ordre[rang]];

  // --- Dossier ---
  const base = () => new Promise((ok, non) => { const r = indexedDB.open('lumignon', 1); r.onupgradeneeded = () => r.result.createObjectStore('acces'); r.onsuccess = () => ok(r.result); r.onerror = () => non(r.error); });
  async function acces(v) { // lit ou retient le dernier dossier
    const b = await base();
    return new Promise((ok, non) => { const t = b.transaction('acces', v ? 'readwrite' : 'readonly').objectStore('acces'), r = v ? t.put(v, 'dossier') : t.get('dossier'); r.onsuccess = () => ok(r.result); r.onerror = () => non(r.error); }).finally(() => b.close());
  }
  async function parcourir(d, chemin = '', l = []) {
    for await (const x of d.values()) {
      if (l.length >= MAX) break;
      if (x.kind === 'directory') await parcourir(x, chemin + x.name + '/', l);
      else if (FORMATS.test(x.name)) l.push({nom: x.name, chemin: chemin + x.name, fichier: () => x.getFile()});
    }
    return l;
  }
  function parChamp() { // sans accès direct aux dossiers : le champ habituel, à refaire à chaque fois
    return new Promise(ok => {
      const i = Object.assign(document.createElement('input'), {type: 'file', webkitdirectory: true, multiple: true});
      i.onchange = () => ok([...i.files]); i.oncancel = () => ok(null); i.click();
    });
  }
  // choisir ouvre un dossier ; ancien : celui de la dernière fois. Renvoie faux si l'utilisateur renonce.
  async function choisir(ancien) {
    let l, titre;
    if (window.showDirectoryPicker) {
      let d = ancien && await acces().catch(() => null);
      if (d && await d.requestPermission?.({mode: 'read'}) === 'denied') return false;
      if (!d) try { d = await showDirectoryPicker({id: 'musique', startIn: 'music', mode: 'read'}); } catch (e) { if (e.name === 'AbortError') return false; }
      if (d) { l = await parcourir(d); titre = d.name; if (l.length) await acces(d).then(() => memo.ecrire('dossier', titre)).catch(() => {}); }
    }
    if (!l) {
      const f = await parChamp(); if (!f) return false;
      titre = f[0]?.webkitRelativePath.split('/')[0] || '';
      l = f.filter(x => FORMATS.test(x.name)).slice(0, MAX).map(x => ({nom: x.name, chemin: x.webkitRelativePath, fichier: () => x}));
    }
    if (!l.length) { avis(tr('Aucun fichier de musique dans ce dossier.')); return false; }
    pistes = l.sort((a, b) => a.chemin.localeCompare(b.chemin, undefined, {numeric: true})); dossier = titre; echecs = 0;
    ranger(); rang = 0; await charger(false); return true;
  }
  function ranger() { // ordre de lecture : le dossier, ou mélangé
    const p = ordre[rang]; ordre = pistes.map((_, i) => i);
    if (memo.lire('melange', false)) for (let i = ordre.length - 1; i > 0; i--) { const j = Math.floor(Math.random() * (i + 1)); [ordre[i], ordre[j]] = [ordre[j], ordre[i]]; }
    rang = Math.max(0, ordre.indexOf(p));
  }

  // --- Lecture ---
  async function charger(jouer = true) {
    const p = actuelle(); if (!p) return;
    try {
      const f = await p.fichier(); if (p !== actuelle()) return;
      URL.revokeObjectURL(url); son.src = url = URL.createObjectURL(f);
      if (jouer) await lire();
    } catch (e) { if (e.name !== 'AbortError' && p === actuelle()) rate(); }
    dessiner();
  }
  async function preparer() {
    if (!ctx) {
      ctx = new AudioContext(); noeud = ctx.createMediaElementSource(son); volume = ctx.createGain();
      noeud.connect(volume).connect(ctx.destination); regler(memo.lire('volume', 80));
      await sortir(memo.lire('sortie', ''), true);
    }
    await ctx.resume();
  }
  async function lire() { await preparer(); await son.play(); echecs = 0; }
  const aller = async n => { if (ordre.length) { rang = (rang + n + ordre.length) % ordre.length; await charger(); } };
  function rate() { // fichier abîmé ou format refusé : au suivant, sans tourner en rond
    if (++echecs >= Math.min(5, pistes.length)) { echecs = 0; avis(tr('Ces fichiers ne peuvent pas être lus.')); return; }
    avis(tr`Lecture impossible : ${nom(actuelle())}`); aller(1);
  }
  function regler(v) { memo.ecrire('volume', v); if (volume) volume.gain.value = (v / 100) ** 2; }
  son.onended = () => aller(1);
  son.onerror = () => { if (son.src) rate(); };
  son.onplay = son.onpause = () => dessiner();
  son.ontimeupdate = son.onloadedmetadata = () => temps();
  const pause = () => { if (son.paused) lire().catch(e => { if (e.name !== 'AbortError') rate(); }); else son.pause(); };
  if (navigator.mediaSession) for (const [k, f] of [['play', pause], ['pause', pause], ['nexttrack', () => aller(1)], ['previoustrack', () => aller(-1)]]) navigator.mediaSession.setActionHandler(k, f);

  // --- Sortie du son ---
  async function lister(demander) { // les noms des sorties ne sont donnés qu'avec l'autorisation du micro
    if (demander) { avis(tr('Windows demande l’accès au micro pour donner le nom des sorties. Le micro n’est pas écouté.')); try { (await navigator.mediaDevices.getUserMedia({audio: true})).getTracks().forEach(t => t.stop()); } catch {} }
    const l = (await navigator.mediaDevices.enumerateDevices().catch(() => [])).filter(x => x.kind === 'audiooutput' && x.label);
    sorties = l.filter(x => !['default', 'communications', ''].includes(x.deviceId));
    if (demander && !sorties.length) avis(tr('Aucune autre sortie trouvée, ou accès refusé.'));
  }
  async function sortir(id, silence) {
    try { await ctx.setSinkId(id); memo.ecrire('sortie', id); return true; }
    catch { if (id) { memo.ecrire('sortie', ''); await ctx.setSinkId?.('').catch(() => {}); if (!silence) avis(tr('Cette sortie n’est plus disponible.')); } return false; }
  }

  // --- Barre en bas de la fenêtre ---
  const duree = s => isFinite(s) ? `${Math.floor(s / 60)}:${String(Math.floor(s % 60)).padStart(2, '0')}` : '–';
  function temps() { const b = $('#l-pos'); if (!b) return; if (!b.matches(':active')) b.value = son.duration ? son.currentTime / son.duration * 1000 : 0; $('#l-t').textContent = `${duree(son.currentTime)} / ${duree(son.duration)}`; }
  function dessiner() {
    const z = $('#lecteur'), p = actuelle(); z.hidden = !p; if (!p) return;
    const b = (id, i, t, plus = '') => `<button class="rond" id="${id}" title="${t}" aria-label="${t}" ${plus}>${ico(i)}</button>`, choix = memo.lire('sortie', '');
    const f = document.activeElement?.closest?.('#lecteur') && document.activeElement.id;
    z.innerHTML = `${b('l-av', 'precedent', tr('Précédent'))}${b('l-jp', son.paused ? 'jouer' : 'pause', son.paused ? tr('Lire') : tr('Pause'))}${b('l-ap', 'suivant', tr('Suivant'))}
      <button class="titre" id="l-liste" title="${tr('Voir la liste')}"><b>${esc(nom(p))}</b><small>${esc(dossier)} · ${rang + 1}/${pistes.length}</small></button>
      <input type="range" id="l-pos" min="0" max="1000" aria-label="${tr('Position dans le morceau')}"><span class="num petit doux" id="l-t"></span>
      ${b('l-mel', 'melange', tr('Lecture aléatoire'), `aria-pressed="${memo.lire('melange', false)}"`)}
      <label class="vol" title="${tr('Volume')}">${ico('volume')}<input type="range" id="l-vol" min="0" max="100" value="${memo.lire('volume', 80)}" aria-label="${tr('Volume')}"></label>
      <select id="l-sortie" aria-label="${tr('Sortie du son')}" title="${tr('Sortie du son')}"><option value="">${tr('Sortie de Windows')}</option>${sorties.map(s => `<option value="${esc(s.deviceId)}" ${s.deviceId === choix ? 'selected' : ''}>${esc(s.label)}</option>`).join('')}<option value="?">${tr('Autres sorties…')}</option></select>
      ${b('l-non', 'fermer', tr('Fermer le lecteur'))}`;
    $('#l-av').onclick = () => son.currentTime > 4 ? son.currentTime = 0 : aller(-1); $('#l-jp').onclick = pause; $('#l-ap').onclick = () => aller(1);
    $('#l-pos').onchange = e => { if (son.duration) son.currentTime = e.target.value / 1000 * son.duration; };
    $('#l-vol').oninput = e => regler(+e.target.value);
    $('#l-mel').onclick = () => { memo.ecrire('melange', !memo.lire('melange', false)); ranger(); dessiner(); };
    $('#l-liste').onclick = liste; $('#l-non').onclick = fermer;
    $('#l-sortie').onchange = async e => { const v = e.target.value; if (v === '?') await lister(true); else { await preparer(); await sortir(v); } dessiner(); };
    if (f) $('#' + f)?.focus();
    if (navigator.mediaSession && window.MediaMetadata) navigator.mediaSession.metadata = new MediaMetadata({title: nom(p), artist: 'Lumignon'});
    temps();
  }
  function liste() {
    const d = dialogue(`<h2>${esc(dossier)}</h2><div class="morceaux">${ordre.map((n, i) => `<button data-r="${i}" ${i === rang ? 'aria-current="true"' : ''}><b>${esc(nom(pistes[n]))}</b><small>${esc(pistes[n].chemin.split('/').slice(0, -1).join(' / '))}</small></button>`).join('')}</div>
      <div class="actions"><button class="btn" id="l-autre">${tr('Choisir un autre dossier')}</button><button class="btn" data-fermer>${tr('Fermer')}</button></div>`, true);
    $('[aria-current]', d)?.scrollIntoView({block: 'center'});
    $$('[data-r]', d).forEach(b => b.onclick = () => { rang = +b.dataset.r; d.close(); charger(); });
    $('#l-autre').onclick = async () => { d.close(); if (await choisir()) lire().catch(rate); };
  }
  function fermer() { son.pause(); if (Musique.source() === 'fichiers') arreterMusique(); pistes = []; ordre = []; rang = 0; URL.revokeObjectURL(url); url = ''; son.removeAttribute('src'); dessiner(); rendre(); }

  async function suivre() { // lit, et envoie les niveaux aux guirlandes
    if (son.paused) await lire();
    if (Musique.source() !== 'fichiers') await Musique.suivre('fichiers', ctx, noeud);
  }
  navigator.permissions?.query({name: 'microphone'}).then(p => p.state === 'granted' && lister()).catch(() => {});
  return {choisir, suivre, dessiner, pret: () => pistes.length > 0, dossier: () => dossier, ancien: () => window.showDirectoryPicker ? memo.lire('dossier', '') : ''};
})();
