'use strict';
// Écoute le micro et en tire huit niveaux, des graves aux aigus. Le son n'est ni enregistré ni envoyé.
const Musique = (() => {
  let ctx = null, flux = null, depuis = 0;
  async function demarrer() {
    if (ctx) return;
    flux = await navigator.mediaDevices.getUserMedia({audio: {echoCancellation: false, noiseSuppression: false, autoGainControl: false}});
    ctx = new AudioContext(); depuis = Date.now();
    try { await ctx.audioWorklet.addModule('tic.js'); } catch (e) { arreter(); throw e; }
    const a = ctx.createAnalyser(); a.fftSize = 2048; a.smoothingTimeConstant = .3;
    const tic = new AudioWorkletNode(ctx, 'tic');
    ctx.createMediaStreamSource(flux).connect(a).connect(tic).connect(ctx.destination);
    flux.getTracks()[0].onended = arreter; // micro débranché
    const d = new Uint8Array(a.frequencyBinCount), pas = ctx.sampleRate / a.fftSize, haut = Array(8).fill(60);
    const bornes = Array.from({length: 9}, (_, i) => Math.max(1, Math.round(50 * 200 ** (i / 8) / pas))); // de 50 Hz à 10 kHz
    let occupe = false;
    tic.port.onmessage = async () => {
      if (occupe || !ctx) return;
      a.getByteFrequencyData(d);
      const n = haut.map((h, i) => {
        let s = 0; const fin = Math.max(bornes[i + 1], bornes[i] + 1); for (let k = bornes[i]; k < fin; k++) s += d[k]; s /= fin - bornes[i];
        haut[i] = Math.max(60, s, h * .998); // le volume du moment sert de référence
        return Math.max(0, (s / haut[i] - .35) / .65) ** 1.5;
      });
      occupe = true; try { await fetch('/api/son', {method: 'POST', headers: {'X-Lumignon': '1'}, body: JSON.stringify(n)}); } catch {} occupe = false;
    };
  }
  function arreter() { flux?.getTracks().forEach(t => t.stop()); ctx?.close(); ctx = flux = null; }
  return {demarrer, arreter, actif: () => !!ctx, age: () => Date.now() - depuis};
})();
