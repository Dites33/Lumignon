// Un battement toutes les 50 ms environ, même fenêtre réduite : les minuteries ordinaires y sont ralenties.
registerProcessor('tic', class extends AudioWorkletProcessor {
  process() { this.n = (this.n || 0) + 128; if (this.n >= sampleRate / 20) { this.n = 0; this.port.postMessage(0); } return true; }
});
