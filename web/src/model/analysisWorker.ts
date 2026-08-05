// The analysis worker: a second Go runtime, running everything slow.
//
// Extraction is a 65536-point FFT plus a heterodyned envelope per partial;
// a sweep is that, N times over. Go's js/wasm is single-threaded, so any of it
// sharing a runtime with the live model would stall the audio for as long as it
// ran. Two runtime instances of the same module is the concurrency, and the
// price is that this one holds its own copy of the drum — which is also why
// every parameter edit is mirrored here, not just to the audio worker.
//
// The protocol is request/reply with a caller-supplied id, because the demo
// fires overlapping requests (a sweep while the user drags a knob) and needs to
// match each answer to its question. Cancellation is by *ignoring* a reply, not
// by interrupting the runtime: there is no way to interrupt a synchronous WASM
// call, and pretending otherwise would leave the worker wedged.

import { loadAlgoTom, type AlgoTomApi } from "./algoTom";

/** Methods reachable from the main thread through this worker. */
export type AnalysisMethod =
  | "setParam"
  | "setParams"
  | "setDecay"
  | "setConfigJSON"
  | "configJSON"
  | "validateJSON"
  | "params"
  | "renderOffline"
  | "modesJSON"
  | "cavityJSON"
  | "couplingJSON"
  | "contactJSON"
  | "frequencyResponseJSON"
  | "defaultOptionsJSON"
  | "defaultWeightsJSON"
  | "adoptionGatesJSON"
  | "decodeReference"
  | "extract"
  | "distance"
  | "explain"
  | "overGates"
  | "decayTrace"
  | "spectrum";

export type AnalysisCommand =
  | {
      type: "load";
      wasmExecUrl: string;
      module: WebAssembly.Module;
      sampleRateHz: number;
    }
  | { type: "call"; id: number; name: AnalysisMethod; args: unknown[] };

export type AnalysisResponse =
  | { type: "ready" }
  | { type: "error"; error: string }
  | { type: "result"; id: number; value: unknown }
  | { type: "failed"; id: number; error: string };

const scope = globalThis as unknown as {
  onmessage: ((event: MessageEvent) => void) | null;
  postMessage: (message: unknown, transfer?: Transferable[]) => void;
};

let api: AlgoTomApi | null = null;

function respond(message: AnalysisResponse, transfer?: Transferable[]): void {
  scope.postMessage(message, transfer);
}

function call(id: number, name: AnalysisMethod, args: unknown[]): void {
  if (!api) {
    respond({ type: "failed", id, error: "analysis engine is not ready" });
    return;
  }

  const method: unknown = api[name];

  if (typeof method !== "function") {
    respond({ type: "failed", id, error: `AlgoTom.${name} is not callable` });
    return;
  }

  try {
    const value: unknown = (method as (...a: unknown[]) => unknown)(...args);

    // Go hands back a Float32Array over its own reused memory. Copying it is
    // not optional politeness: the next call would overwrite the buffer the
    // main thread is still holding, and the transfer below needs a buffer this
    // worker owns.
    if (value instanceof Float32Array) {
      const copy = new Float32Array(value);
      respond({ type: "result", id, value: copy }, [copy.buffer]);
      return;
    }

    respond({ type: "result", id, value });
  } catch (error) {
    respond({ type: "failed", id, error: `AlgoTom.${name}: ${String(error)}` });
  }
}

scope.onmessage = (event: MessageEvent<AnalysisCommand>) => {
  const message = event.data;

  switch (message.type) {
    case "load":
      loadAlgoTom(message.wasmExecUrl, message.module, message.sampleRateHz)
        .then((loaded) => {
          api = loaded;
          respond({ type: "ready" });
        })
        .catch((error: unknown) => {
          respond({ type: "error", error: String(error) });
        });
      break;
    case "call":
      call(message.id, message.name, message.args);
      break;
  }
};
