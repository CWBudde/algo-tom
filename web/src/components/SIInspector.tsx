import { useEffect, useState } from "react";
import Panel from "./Panel";
import type { Engine } from "../model/engine";

// The drum in its own units.
//
// The knobs are a *parameterisation*; this is the instrument. Every field here
// is an SI quantity the model solves with — a tension in newtons per metre, a
// surface density in kilograms per square metre, a cavity volume in cubic
// metres — and the point of showing it is that most of them have no knob at
// all. The bank reaches eighteen of them; the configuration has well over a
// hundred.
//
// Editing is deliberately one-way. Applying a document replaces the model
// wholesale, and the knob positions no longer describe it: there is no inverse
// of tomparams.Config, and inventing one would be a third spelling of a mapping
// this repository keeps insisting must have exactly one. So the panel says so
// instead, and the next knob move takes the drum back to the bank.

export interface SIInspectorProps {
  engine: Engine | null;
  /** Bumped whenever a knob moves, so the document is re-read from the model. */
  revision: number;
  /** Whether the drum came from a document rather than from the knobs. */
  detached: boolean;
  /** The engine accepted this document; it is the drum from here on. */
  onApplied: (source: string) => void;
  /** Go back to the drum the knobs describe. */
  onRevert: () => void;
}

export default function SIInspector({
  engine,
  revision,
  detached,
  onApplied,
  onRevert,
}: SIInspectorProps) {
  const [source, setSource] = useState("");
  const [edited, setEdited] = useState(false);
  const [status, setStatus] = useState<string | null>(null);

  // Re-read on every parameter edit, unless the user is mid-edit — clobbering
  // half-typed JSON would make the field unusable for its only purpose.
  useEffect(() => {
    if (!engine || edited) return;

    void engine
      .call("configJSON", [])
      .then((value) => {
        if (typeof value === "string") setSource(pretty(value));
      })
      .catch(() => {
        /* the panel simply stays on its last document */
      });
  }, [engine, revision, edited]);

  async function validate() {
    if (!engine) return;

    const refusal = await engine.call("validateJSON", [source]);
    setStatus(
      typeof refusal === "string"
        ? refusal
        : "Valid — every invariant the solve relies on holds.",
    );
  }

  async function apply() {
    if (!engine) return;

    const refusal = await engine.setConfig(source);

    if (refusal !== null) {
      setStatus(refusal);
      return;
    }

    setStatus("Applied.");
    setEdited(false);
    onApplied(source);
  }

  function revert() {
    setEdited(false);
    setStatus(null);
    onRevert();
  }

  return (
    <Panel
      title="The instrument, in SI"
      span={2}
      aside={
        <span className="row">
          <button onClick={() => void validate()} disabled={!engine}>
            VALIDATE
          </button>
          <button onClick={() => void apply()} disabled={!engine || !edited}>
            APPLY
          </button>
          <button onClick={revert} disabled={!edited && !detached}>
            REVERT
          </button>
        </span>
      }
      note={
        <>
          The configuration the model actually solves, in the units it is
          described in. VALIDATE runs <strong>Validate()</strong> — the same
          check the engine runs before it will sound a drum — and reports what
          it finds without changing anything.
        </>
      }
    >
      {detached && (
        <p className="banner banner-note">
          This drum came from an applied document, so the knobs above no longer
          describe it. There is no inverse of the knob mapping, and inventing
          one would be a second spelling of it. Move any knob to go back to the
          bank.
        </p>
      )}

      {status && (
        <p
          className={`banner ${status.startsWith("Valid") || status === "Applied." ? "banner-note" : "banner-refused"}`}
        >
          {status}
        </p>
      )}

      <textarea
        className="si-source"
        spellCheck={false}
        aria-label="physical drum configuration, JSON"
        value={source}
        onChange={(event) => {
          setSource(event.target.value);
          setEdited(true);
          setStatus(null);
        }}
      />
    </Panel>
  );
}

/** pretty re-indents the engine's compact document so it can be read and edited. */
function pretty(source: string): string {
  try {
    return JSON.stringify(JSON.parse(source), null, 2);
  } catch {
    return source;
  }
}
