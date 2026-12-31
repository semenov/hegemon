// The microphone's sound, out of the audio thread into the page (src/net/mic.ts), some 40 ms at a time.
registerProcessor("mic", class extends AudioWorkletProcessor {
  constructor() { super(); this.all = new Float32Array(2048); this.n = 0 }
  process([input]) {
    const s = input[0]
    if (s) for (const x of s) {
      this.all[this.n++] = x
      if (this.n === this.all.length) { this.port.postMessage(this.all, [this.all.buffer]); this.all = new Float32Array(2048); this.n = 0 }
    }
    return true
  }
})
