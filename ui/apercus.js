'use strict';
// Aperçus animés : les mêmes calculs que ceux envoyés aux guirlandes, dessinés sur une forme simulée.
const Apercus = (() => {
  const donnees = new Map(), vues = new Set();
  const calme = matchMedia('(prefers-reduced-motion: reduce)');
  function charger(id, texte = '', leds = 0) {
    const k = id + '|' + texte + '|' + leds;
    if (!donnees.has(k)) donnees.set(k, fetch(`/api/apercu?id=${encodeURIComponent(id)}&texte=${encodeURIComponent(texte)}&leds=${leds}`)
      .then(r => { if (!r.ok) throw 0; return r.json(); }).then(lire).catch(() => { donnees.delete(k); return null; }));
    return donnees.get(k);
  }
  // Coordonnées en unités de hauteur : x centré sur 0, y de 0 (haut) à 1 (bas).
  function placer(d) {
    if (d.genre === 'arbre') return d.points.map(([x, y, z]) => [x * .92, .95 - y * .88, z > 0 ? .3 : 1]);
    if (d.genre === 'rideau') return d.points.map(([x, y]) => [(x - .5) * .9 * d.ratio, .95 - y * .9, 1]);
    return d.points.map((_, i, l) => { // trois boucles suspendues
      const u = i / (l.length - 1), v = (u * 3) % 1 || (u === 1 ? 1 : 0);
      return [(u - .5) * 1.24, .3 + 1.5 * v * (1 - v), 1];
    });
  }
  const oeil = new IntersectionObserver(l => l.forEach(e => { const v = e.target._vue; if (v) { v.visible = e.isIntersecting; if (v.visible) amorcer(v); } }), {rootMargin: '120px'});
  function amorcer(v) { if (!v.charge) { v.charge = true; charger(v.id, v.texte, v.leds).then(d => { v.d = d; v.derniere = -1; }); } }
  function poser(cv, id, {texte = '', leds = 0, centre = .5, taille = 1} = {}) {
    const a = cv._vue;
    if (a && a.id === id && a.texte === texte && a.leds === leds) return;
    if (a) vues.delete(a);
    cv._vue = {cv, id, texte, leds, centre, taille, ctx: cv.getContext('2d'), visible: false};
    vues.add(cv._vue); oeil.unobserve(cv); oeil.observe(cv);
  }
  // montrer affiche un brouillon déjà calculé ; oublier fait relire un effet modifié.
  function lire(d) { const b = atob(d.images), o = new Uint8Array(b.length); for (let i = 0; i < b.length; i++) o[i] = b.charCodeAt(i); return {...d, o, nb: o.length / (d.leds * 3), pts: placer(d)}; }
  function montrer(cv, d) { if (!cv._vue) { poser(cv, 'brouillon'); cv._vue.charge = true; } cv._vue.d = lire(d); cv._vue.derniere = -1; }
  function oublier(fin) { for (const k of donnees.keys()) if (k.split('|')[0].endsWith(fin)) donnees.delete(k); for (const v of vues) if (v.id.endsWith(fin)) { v.charge = false; if (v.visible) amorcer(v); } }
  function retirer(cv) { if (cv._vue) { vues.delete(cv._vue); cv._vue = null; const c = cv.getContext('2d'); c.clearRect(0, 0, cv.width, cv.height); } }
  function dessiner(now) {
    for (const v of vues) {
      if (!v.cv.isConnected) { vues.delete(v); oeil.unobserve(v.cv); continue; }
      if (!v.visible || !v.d) continue;
      const {cv, ctx, d} = v, f = calme.matches ? Math.floor(d.nb * .4) : Math.floor(now / 1000 * d.fps) % d.nb;
      const W = Math.round(cv.clientWidth * devicePixelRatio), H = Math.round(cv.clientHeight * devicePixelRatio);
      if (!W || !H) continue;
      if (f === v.derniere && cv.width === W && cv.height === H) continue;
      v.derniere = f;
      if (cv.width !== W || cv.height !== H) { cv.width = W; cv.height = H; }
      ctx.globalCompositeOperation = 'source-over'; ctx.clearRect(0, 0, W, H);
      ctx.globalCompositeOperation = 'lighter';
      const large = d.genre === 'guirlande' ? 1.3 : d.genre === 'rideau' ? .1 + .9 * d.ratio : .9, place = d.genre === 'rideau' ? 2 * Math.min(v.centre, 1 - v.centre) * W : W, S = Math.min(H, place / large) * v.taille;
      const ox = W * v.centre, oy = (H - S) / 2, p = Math.max(1.1, S / (d.genre === 'rideau' ? 60 : 92)), base = f * d.leds * 3;
      for (let i = 0; i < d.leds; i++) {
        const o = base + i * 3, R = d.o[o], G = d.o[o + 1], B = d.o[o + 2];
        if (R + G + B < 9) continue;
        const [x, y, a] = d.pts[i], X = ox + x * S, Y = oy + y * S;
        ctx.fillStyle = `rgba(${R},${G},${B},${.2 * a})`; ctx.beginPath(); ctx.arc(X, Y, p * 2.5, 0, 7); ctx.fill();
        ctx.fillStyle = `rgba(${R},${G},${B},${a})`; ctx.beginPath(); ctx.arc(X, Y, p, 0, 7); ctx.fill();
      }
    }
    requestAnimationFrame(dessiner);
  }
  requestAnimationFrame(dessiner);
  calme.addEventListener('change', () => vues.forEach(v => v.derniere = -1));
  return {poser, retirer, montrer, oublier};
})();
