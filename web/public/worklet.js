// AudioWorkletProcessor for algo-tom.
//
// Audio is rendered by the Go WASM model inside a Web Worker; this processor
// only consumes pre-rendered chunks from a queue. The worker talks to us
// directly over a MessagePort handed over at setup, so no audio data ever
// touches the main thread.
//
// There is no sequencer here and so, unlike algo-drum's, no step reporting: a
// chunk is just samples. The drum is struck by a message to the worker, and
// what comes back is whatever the model is doing at that moment — usually
// silence, since a physical model at rest renders zeros.

const CHUNK_SAMPLES = 512; // must match the worker's render request size
const TARGET_QUEUE_SAMPLES = 2048; // ~43 ms of buffer at 48 kHz

class AlgoTomProcessor extends AudioWorkletProcessor {
  constructor() {
    super();
    this.chunks = [];
    this.readOffset = 0;
    this.pendingRequests = 0;
    this.workerPort = null;

    this.port.onmessage = (event) => {
      if (event.data?.type === "workerPort" && event.ports[0]) {
        this.workerPort = event.ports[0];
        this.workerPort.onmessage = (msg) => {
          this.pendingRequests = Math.max(0, this.pendingRequests - 1);
          this.chunks.push(new Float32Array(msg.data.buffer));
        };
        this.requestChunks();
      }
    };
  }

  queuedSamples() {
    let total = -this.readOffset;
    for (const chunk of this.chunks) total += chunk.length;
    return total;
  }

  requestChunks() {
    if (!this.workerPort) return;
    while (
      this.queuedSamples() + this.pendingRequests * CHUNK_SAMPLES <
      TARGET_QUEUE_SAMPLES
    ) {
      this.pendingRequests++;
      this.workerPort.postMessage({ type: "need", samples: CHUNK_SAMPLES });
    }
  }

  process(_inputs, outputs) {
    const out = outputs[0][0];
    let written = 0;

    while (written < out.length && this.chunks.length > 0) {
      const chunk = this.chunks[0];
      const available = chunk.length - this.readOffset;
      const n = Math.min(out.length - written, available);
      out.set(chunk.subarray(this.readOffset, this.readOffset + n), written);
      written += n;
      this.readOffset += n;

      if (this.readOffset >= chunk.length) {
        this.chunks.shift();
        this.readOffset = 0;
      }
    }

    // Underrun leaves the tail at silence (output buffers arrive zeroed).
    this.requestChunks();
    return true;
  }
}

registerProcessor("algo-tom", AlgoTomProcessor);
