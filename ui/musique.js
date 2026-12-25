'use strict';
// Transforme un son en huit niveaux, des graves aux aigus, vingt fois par seconde (mêmes calculs que
// musique.go). Le son n'est ni enregistré ni envoyé : seuls les niveaux passent au moteur, sur ce PC.
const Musique = (() => {
  let actuel = null; // {source, finir, depuis}
  async function suivre(source, ctx, noeud, finir) {
    arreter();
    const moi = actuel = {source, finir, depuis: Date.now()};
    await ctx.audioWorklet.addModule('tic.js');
    if (actuel !== moi) return;
    const a = ctx.createAnalyser(); a.fftSize = 2048; a.smoothingTimeConstant = .3;
    const tic = new AudioWorkletNode(ctx, 'tic');
    noeud.connect(a).connect(tic).connect(ctx.destination); // le tic ne produit que du silence
    moi.finir = () => { noeud.disconnect(a); a.disconnect(); tic.disconnect(); tic.port.onmessage = null; finir?.(); };
    const d = new Uint8Array(a.frequencyBinCount), pas = ctx.sampleRate / a.fftSize, haut = Array(8).fill(60);
    const bornes = Array.from({length: 9}, (_, i) => Math.max(1, Math.round(50 * 200 ** (i / 8) / pas))); // de 50 Hz à 10 kHz
    let occupe = false;
    tic.port.onmessage = async () => {
      if (occupe) return;
      a.getByteFrequencyData(d);
      const n = haut.map((h, i) => {
        let s = 0; const fin = Math.max(bornes[i + 1], bornes[i] + 1); for (let k = bornes[i]; k < fin; k++) s += d[k]; s /= fin - bornes[i];
        haut[i] = Math.max(60, s, h * .998); // le volume du moment sert de référence
        return Math.max(0, (s / haut[i] - .35) / .65) ** 1.5;
      });
      occupe = true; try { await fetch('/api/son', {method: 'POST', headers: {'X-Lumignon': '1'}, body: JSON.stringify(n)}); } catch {} occupe = false;
    };
  }
  async function micro() {
    if (actuel?.source === 'micro') return;
    const flux = await navigator.mediaDevices.getUserMedia({audio: {echoCancellation: false, noiseSuppression: false, autoGainControl: false}});
    const ctx = new AudioContext(), finir = () => { flux.getTracks().forEach(t => t.stop()); ctx.close(); };
    flux.getTracks()[0].onended = () => { if (actuel?.source === 'micro') arreter(); }; // micro débranché
    try { await suivre('micro', ctx, ctx.createMediaStreamSource(flux), finir); } catch (e) { arreter(); throw e; }
  }
  function arreter() { const x = actuel; actuel = null; x?.finir?.(); }
  return {micro, suivre, arreter, source: () => actuel?.source, age: () => Date.now() - (actuel?.depuis || 0)};
})();
