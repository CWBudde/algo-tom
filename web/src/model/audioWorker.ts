// The audio worker: one Go runtime holding the live DoubleHead.
//
// It renders on demand for the AudioWorklet over a direct MessagePort, so no
// audio sample ever touches the main thread, and it accepts the short parameter
// commands. Everything expensive — extraction, decay fits, sweeps — belongs to
// analysisWorker.ts, in its own runtime, for the reason stated there.

import { loadAlgoTom, type AlgoTomApi } from "./algoTom";

/** Methods the main thread may send here. Strike, and reconfigure. */
export type AudioMethod =
  "trigger" | "reset" | "setParam" | "setParams" | "setDecay" | "setConfigJSON";

export type AudioCommand =
  | {
      type: "load";
      wasmExecUrl: string;
      module: WebAssembly.Module;
      sampleRateHz: number;
    }
  | { type: "connect" }
  | { type: "cmd"; name: AudioMethod; args: unknown[] };

export type AudioResponse =
  | { type: "ready" }
  | { type: "error"; error: string }
  // A refusal is not an error: the user moved a knob to a drum the model will
  // not accept, the previous configuration is still sounding, and the reason is
  // worth putting on screen rather than in the console.
  | { type: "refused"; name: AudioMethod; reason: string };

const scope = globalThis as unknown as {
  onmessage: ((event: MessageEvent) => void) | null;
  postMessage: (message: unknown) => void;
};

let api: AlgoTomApi | null = null;

function respond(message: AudioResponse): void {
  scope.postMessage(message);
}

function handleWorkletPort(port: MessagePort): void {
  port.onmessage = (event: MessageEvent<{ type: string; samples: number }>) => {
    if (event.data.type !== "need" || !api) return;

    const rendered = api.render(event.data.samples);

    // Copy out of the engine's reused buffer into a transferable chunk.
    const chunk = new Float32Array(rendered);
    port.postMessage({ buffer: chunk.buffer }, [chunk.buffer]);
  };
}

// invoke calls one API method. AlgoTom is a foreign object built by Go, so
// neither the method's existence nor its success is guaranteed at runtime; an
// uncaught throw here would escape the message handler as an unattributable
// worker error.
function invoke(name: AudioMethod, args: unknown[]): void {
  if (!api) return;

  const method: unknown = api[name];

  if (typeof method !== "function") {
    respond({ type: "error", error: `AlgoTom.${name} is not callable` });
    return;
  }

  try {
    const refusal: unknown = (method as (...a: unknown[]) => unknown)(...args);
    if (typeof refusal === "string") {
      respond({ type: "refused", name, reason: refusal });
    }
  } catch (error) {
    respond({
      type: "error",
      error: `AlgoTom.${name} threw: ${String(error)}`,
    });
  }
}

scope.onmessage = (event: MessageEvent<AudioCommand>) => {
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
    case "connect":
      if (event.ports[0]) handleWorkletPort(event.ports[0]);
      break;
    case "cmd":
      invoke(message.name, message.args);
      break;
  }
};
