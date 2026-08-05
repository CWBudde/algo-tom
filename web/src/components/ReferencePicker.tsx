import { useCallback, useRef, useState } from "react";
import Panel from "./Panel";
import type { Engine } from "../model/engine";
import type { Reference } from "../model/useAnalysis";

// Where the recording comes from.
//
// The sixteen committed takes are `reference/tt08x08/lp/hd/v01…v16.wav` — one
// 8"×8" tom at low pitch, struck on the head, played by hand with velocity in
// mind. Their v01…v16 labelling is a *claim* about dynamics, not a measurement,
// and the repository is careful about the difference; the note below says so,
// because a demo that presents the ordering as ground truth teaches the mistake
// this project already made once.
//
// The channel choice is the other thing worth teaching. LoadReference refuses to
// guess, and the reason is in the note: summing a spaced pair combs the spectrum
// at every frequency where the two arrivals are half a wavelength apart, which
// looks exactly like a drum with notches in it.

const TAKES = Array.from({ length: 16 }, (_, index) =>
  String(index + 1).padStart(2, "0"),
);

const CHANNELS = [
  { value: "mono", label: "mono / left+right" },
  { value: "left", label: "left only" },
  { value: "right", label: "right only" },
] as const;

export interface ReferencePickerProps {
  engine: Engine | null;
  reference: Reference | null;
  onReference: (reference: Reference | null) => void;
}

export default function ReferencePicker({
  engine,
  reference,
  onReference,
}: ReferencePickerProps) {
  const [channel, setChannel] = useState<string>("mono");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const fileRef = useRef<HTMLInputElement>(null);

  const decode = useCallback(
    async (name: string, bytes: Uint8Array, chosen: string) => {
      if (!engine) return;

      setBusy(true);
      setError(null);

      try {
        const decoded = await engine.decodeReference(bytes, chosen);
        onReference({
          name,
          samples: decoded.samples,
          sampleRateHz: decoded.sampleRateHz,
          channels: decoded.channels,
          bitDepth: decoded.bitDepth,
          channelDelaySamples: decoded.channelDelaySamples,
          channelCorrelation: decoded.channelCorrelation,
        });
      } catch (failure) {
        setError(String(failure));
        onReference(null);
      } finally {
        setBusy(false);
      }
    },
    [engine, onReference],
  );

  const pickTake = useCallback(
    async (take: string, chosen: string) => {
      if (take === "") {
        onReference(null);
        setError(null);
        return;
      }

      const url = `${import.meta.env.BASE_URL}reference/tt08x08/lp/hd/v${take}.wav`;
      const response = await fetch(url);

      if (!response.ok) {
        setError(`${url}: ${response.status} ${response.statusText}`);
        return;
      }

      await decode(
        `tt08x08/lp/hd/v${take}.wav`,
        new Uint8Array(await response.arrayBuffer()),
        chosen,
      );
    },
    [decode, onReference],
  );

  const spaced = reference !== null && reference.channelDelaySamples !== 0;

  return (
    <Panel
      title="Reference recording"
      span={2}
      aside={busy ? <span className="busy">decoding…</span> : undefined}
      note={
        <>
          Decoded by <strong>match.DecodeReference</strong> — the same decoder
          the offline tools open a file with, exported for a browser that has no
          filesystem. Every reduction rule applies unchanged, including onset
          alignment and the stereo handling.
        </>
      }
    >
      <div className="row">
        <select
          aria-label="reference take"
          defaultValue=""
          disabled={!engine || busy}
          onChange={(event) => void pickTake(event.target.value, channel)}
        >
          <option value="">— choose a committed take —</option>
          {TAKES.map((take) => (
            <option key={take} value={take}>
              tt08x08 / lp / hd / v{take}
            </option>
          ))}
        </select>

        <select
          aria-label="which channel"
          value={channel}
          disabled={busy}
          onChange={(event) => setChannel(event.target.value)}
        >
          {CHANNELS.map((option) => (
            <option key={option.value} value={option.value}>
              {option.label}
            </option>
          ))}
        </select>

        <input
          ref={fileRef}
          type="file"
          accept=".wav,audio/wav"
          aria-label="load a WAV file"
          disabled={!engine || busy}
          onChange={(event) => {
            const file = event.target.files?.[0];
            if (!file) return;

            void file
              .arrayBuffer()
              .then((buffer) =>
                decode(file.name, new Uint8Array(buffer), channel),
              );
          }}
        />

        {reference && (
          <button
            onClick={() => {
              onReference(null);
              if (fileRef.current) fileRef.current.value = "";
            }}
          >
            CLEAR
          </button>
        )}
      </div>

      {error && <p className="banner banner-refused">{error}</p>}

      {reference && (
        <>
          <dl className="stat-row">
            <div className="stat" style={{ minWidth: 180 }}>
              <dt>File</dt>
              <dd style={{ fontSize: 11 }}>{reference.name}</dd>
            </div>
            <div className="stat">
              <dt>Rate</dt>
              <dd>
                {(reference.sampleRateHz / 1000).toFixed(1)} <small>kHz</small>
              </dd>
            </div>
            <div className="stat">
              <dt>Depth</dt>
              <dd>
                {reference.bitDepth} <small>bit</small>
              </dd>
            </div>
            <div className="stat">
              <dt>Channels</dt>
              <dd>{reference.channels}</dd>
            </div>
            <div className="stat">
              <dt>Length</dt>
              <dd>
                {(reference.samples.length / reference.sampleRateHz).toFixed(2)}{" "}
                <small>s</small>
              </dd>
            </div>
            {reference.channels > 1 && (
              <>
                <div className="stat">
                  <dt>Channel lag</dt>
                  <dd>
                    {reference.channelDelaySamples} <small>samples</small>
                  </dd>
                </div>
                <div className="stat">
                  <dt>Correlation</dt>
                  <dd>{reference.channelCorrelation.toFixed(3)}</dd>
                </div>
              </>
            )}
          </dl>

          {spaced && (
            <p className="banner banner-note">
              The two channels differ by {reference.channelDelaySamples}{" "}
              samples, so this is a <strong>spaced</strong> pair, not a
              coincident one. Summing it would comb the spectrum at every
              frequency where the two arrivals are half a wavelength apart —
              which reads as a drum with notches in it rather than as a
              microphone technique. Pick one channel explicitly.
            </p>
          )}

          <p className="panel-note" style={{ marginTop: 10, marginBottom: 0 }}>
            The <code>v01…v16</code> labelling is a claim about how hard each
            take was struck, not a measurement. What actually carries the ramp
            is the recordings themselves — crest factor over the first 50 ms
            runs ρ = +0.91 against the file index. A fit&apos;s per-take
            velocities do <em>not</em>: two searches over these same sixteen
            takes returned velocity vectors correlating ρ = +0.15 with each
            other. Velocity is a nuisance parameter this objective does not
            identify.
          </p>
        </>
      )}
    </Panel>
  );
}
