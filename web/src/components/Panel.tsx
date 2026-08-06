import type { ReactNode } from "react";

// The frame every panel shares: a heading, an optional right-hand control or
// status, and an explanatory note.
//
// The note is not decoration. Nearly every number on this page is a measurement
// with a caveat attached — a ring time that is evidence only if it fell far
// enough, a term that means nothing below its gate, a fitted velocity that is a
// nuisance parameter — and a demo that shows the number without the caveat is
// teaching the wrong thing.

export interface PanelProps {
  title: string;
  /** Rendered at the right of the heading row: a control, a count, a spinner. */
  aside?: ReactNode;
  note?: ReactNode;
  /** Span the whole grid. */
  wide?: boolean;
  /** Span this many columns, where the grid has that many to give. */
  span?: number;
  children: ReactNode;
}

export default function Panel({
  title,
  aside,
  note,
  wide = false,
  span,
  children,
}: PanelProps) {
  const classes = [
    "panel",
    wide ? "grid-wide" : "",
    span && !wide ? `grid-span-${span}` : "",
  ]
    .filter(Boolean)
    .join(" ");

  return (
    // aria-label rather than a bare <section>: a section without an accessible
    // name is not exposed as a landmark at all, so screen-reader users would get
    // fifteen unlabelled div-equivalents.
    <section className={classes} aria-label={title}>
      <header>
        <h2>{title}</h2>
        {aside}
      </header>
      {note && <p className="panel-note">{note}</p>}
      {children}
    </section>
  );
}

/** Empty is what a panel shows before it has anything measured to show. */
export function Empty({ children }: { children: ReactNode }) {
  return <p className="panel-empty">{children}</p>;
}
