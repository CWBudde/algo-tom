// The main-thread bridge: two Go runtimes, one audio graph, one parameter bank.
//
// The binary is fetched and compiled *once* here and the resulting
// WebAssembly.Module is posted to both workers. Six megabytes of modal
// synthesis and FFT compiled twice would double the page's cold start for
// nothing; a Module is structured-cloneable precisely so this works.
//
// The bank is mirrored to both workers on every edit. That is not redundancy to
// be optimised away — the analysis runtime holds its own drum, and a sweep or an
// extraction is only about the drum the user can hear if the two agree.

import type { AudioCommand, AudioResponse } from "./audioWorker";
import type {
  AnalysisCommand,
  AnalysisMethod,
  AnalysisResponse,
} from "./analysisWorker";
import type { DecodedReference } from "./algoTom";

/** How far the model's own render is buffered before the worklet asks again. */
const AUDIO_LATENCY_HINT = "interactive" as const;

export interface EngineEvents {
  /** A parameter edit the model refused; the previous drum is still sounding. */
  onRefusal?: (name: string, reason: string) => void;
  /** Something unrecoverable in a worker. */
  onError?: (error: string) => void;
}

interface Pending {
  resolve: (value: unknown) => void;
  reject: (error: Error) => void;
}

export class Engine {
  private readonly audio: Worker;
  private readonly analysis: Worker;
  private readonly context: AudioContext;
  private readonly pending = new Map<number, Pending>();

  private nextCallId = 1;
  private disposed = false;

  readonly sampleRateHz: number;

  private constructor(
    audio: Worker,
    analysis: Worker,
    context: AudioContext,
    events: EngineEvents,
  ) {
    this.audio = audio;
    this.analysis = analysis;
    this.context = context;
    this.sampleRateHz = context.sampleRate;

    this.audio.onmessage = (event: MessageEvent<AudioResponse>) => {
      const message = event.data;
      if (message.type === "refused") {
        events.onRefusal?.(message.name, message.reason);
      } else if (message.type === "error") {
        events.onError?.(message.error);
      }
    };

    this.analysis.onmessage = (event: MessageEvent<AnalysisResponse>) => {
      const message = event.data;

      if (message.type === "error") {
        events.onError?.(message.error);
        return;
      }

      if (message.type !== "result" && message.type !== "failed") return;

      const waiting = this.pending.get(message.id);
      if (!waiting) return; // an abandoned request; see `cancel` below
      this.pending.delete(message.id);

      if (message.type === "failed") waiting.reject(new Error(message.error));
      else waiting.resolve(message.value);
    };
  }

  /**
   * start brings up both runtimes and the audio graph.
   *
   * Everything is awaited: the demo has no useful intermediate state, and a
   * half-loaded engine that answers `modesJSON` but cannot make a sound is a
   * worse thing to show than a spinner.
   */
  static async start(events: EngineEvents = {}): Promise<Engine> {
    const base = new URL(import.meta.env.BASE_URL, self.location.href);
    const wasmExecUrl = new URL("wasm_exec.js", base).toString();
    const wasmUrl = new URL("algo_tom.wasm", base).toString();

    const module = await compile(wasmUrl);

    const context = new AudioContext({ latencyHint: AUDIO_LATENCY_HINT });
    const sampleRateHz = context.sampleRate;

    const audio = new Worker(new URL("./audioWorker.ts", import.meta.url), {
      type: "module",
      name: "algo-tom-audio",
    });
    const analysis = new Worker(
      new URL("./analysisWorker.ts", import.meta.url),
      { type: "module", name: "algo-tom-analysis" },
    );

    await Promise.all([
      ready(audio, { type: "load", wasmExecUrl, module, sampleRateHz }),
      ready(analysis, { type: "load", wasmExecUrl, module, sampleRateHz }),
    ]);

    const engine = new Engine(audio, analysis, context, events);
    await engine.connectAudio();

    return engine;
  }

  private async connectAudio(): Promise<void> {
    await this.context.audioWorklet.addModule(
      import.meta.env.BASE_URL + "worklet.js",
    );

    const node = new AudioWorkletNode(this.context, "algo-tom", {
      numberOfInputs: 0,
      numberOfOutputs: 1,
      outputChannelCount: [1],
    });
    node.connect(this.context.destination);

    // A direct channel between the worklet and the worker, so rendered audio
    // never crosses the main thread and cannot be delayed by a React render.
    const channel = new MessageChannel();
    node.port.postMessage({ type: "workerPort", port: channel.port1 }, [
      channel.port1,
    ]);
    this.send({ type: "connect" }, [channel.port2]);
  }

  /** resume unblocks the AudioContext, which needs a user gesture on most browsers. */
  async resume(): Promise<void> {
    if (this.context.state === "suspended") await this.context.resume();
  }

  get audible(): boolean {
    return this.context.state === "running";
  }

  // --- the model ----------------------------------------------------------

  strike(velocity01: number): void {
    this.send({ type: "cmd", name: "trigger", args: [velocity01] });
  }

  silence(): void {
    this.send({ type: "cmd", name: "reset", args: [] });
  }

  /**
   * setParam moves one knob in *both* runtimes.
   *
   * The audio worker is told first and not awaited — a knob drag must not wait
   * on a message round trip. The analysis worker's copy is awaited by whatever
   * next asks it a question, which is the only place the agreement matters.
   */
  setParam(index: number, value01: number): Promise<unknown> {
    this.send({ type: "cmd", name: "setParam", args: [index, value01] });
    return this.call("setParam", [index, value01]);
  }

  setParams(values01: Float32Array): Promise<unknown> {
    this.send({ type: "cmd", name: "setParams", args: [values01] });
    return this.call("setParams", [values01]);
  }

  setDecay(amount01: number): Promise<unknown> {
    this.send({ type: "cmd", name: "setDecay", args: [amount01] });
    return this.call("setDecay", [amount01]);
  }

  /**
   * setConfig replaces the whole SI configuration.
   *
   * The refusal is read from the *analysis* runtime and returned, because this
   * is the one edit a user makes by typing: they need the parser's complaint,
   * not a console line. Both runtimes are still sent it, and both roll back
   * identically on refusal — the rollback lives in applyParams, in Go.
   */
  async setConfig(source: string): Promise<string | null> {
    this.send({ type: "cmd", name: "setConfigJSON", args: [source] });
    const refusal = await this.call("setConfigJSON", [source]);
    return typeof refusal === "string" ? refusal : null;
  }

  // --- questions for the analysis runtime ---------------------------------

  async json<T>(name: AnalysisMethod, args: unknown[] = []): Promise<T> {
    const source = await this.call(name, args);

    if (typeof source !== "string") {
      throw new Error(`AlgoTom.${name} returned no JSON`);
    }

    return JSON.parse(source) as T;
  }

  async renderOffline(
    seconds: number,
    velocity01: number,
  ): Promise<Float32Array> {
    const samples = await this.call("renderOffline", [seconds, velocity01]);

    if (!(samples instanceof Float32Array)) {
      throw new Error("renderOffline returned no audio");
    }

    return samples;
  }

  async decodeReference(
    encoded: Uint8Array,
    channel: string,
  ): Promise<DecodedReference> {
    const decoded = await this.call("decodeReference", [encoded, channel]);

    // Go signals a refusal with a string and a bad argument with null, so
    // anything that is not an object with samples is a failure to report.
    if (typeof decoded === "string") throw new Error(decoded);
    if (!decoded || typeof decoded !== "object") {
      throw new Error("decodeReference refused the file");
    }

    return decoded as DecodedReference;
  }

  /**
   * call sends one request to the analysis runtime.
   *
   * Public so a caller that already holds a JSON string (an extraction feeding
   * a scoring call) can pass it through without a parse/stringify round trip
   * the demo would only undo.
   */
  call(name: AnalysisMethod, args: unknown[]): Promise<unknown> {
    if (this.disposed) return Promise.reject(new Error("engine disposed"));

    const id = this.nextCallId++;

    return new Promise((resolve, reject) => {
      this.pending.set(id, { resolve, reject });
      const command: AnalysisCommand = { type: "call", id, name, args };
      this.analysis.postMessage(command);
    });
  }

  private send(command: AudioCommand, transfer?: Transferable[]): void {
    if (this.disposed) return;
    this.audio.postMessage(command, transfer ?? []);
  }

  dispose(): void {
    if (this.disposed) return;
    this.disposed = true;

    for (const waiting of this.pending.values()) {
      waiting.reject(new Error("engine disposed"));
    }
    this.pending.clear();

    this.audio.terminate();
    this.analysis.terminate();
    void this.context.close();
  }
}

async function compile(wasmUrl: string): Promise<WebAssembly.Module> {
  try {
    return await WebAssembly.compileStreaming(fetch(wasmUrl));
  } catch {
    // Fallback for servers that don't send application/wasm.
    const response = await fetch(wasmUrl);
    return WebAssembly.compile(await response.arrayBuffer());
  }
}

/** ready posts a load command and resolves when that worker says it is up. */
function ready(
  worker: Worker,
  command: AudioCommand | AnalysisCommand,
): Promise<void> {
  return new Promise((resolve, reject) => {
    worker.onmessage = (event: MessageEvent<AudioResponse>) => {
      if (event.data.type === "ready") resolve();
      else if (event.data.type === "error") reject(new Error(event.data.error));
    };
    worker.onerror = (event) => reject(new Error(event.message));
    worker.postMessage(command);
  });
}
