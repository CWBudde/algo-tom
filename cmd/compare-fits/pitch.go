package main

import (
	"fmt"
	"io"
	"math"
	"text/tabwriter"
)

// pitchSummary and takePitch are the pitch check cmd/fit-physical writes, or nil in
// a report that was written before there was one. The verdict is read and not
// recomputed, so the two tools cannot disagree about a fit. An older verdict went by
// the median alone; the count of takes beside it shows what that missed.
type pitchSummary struct {
	Measured       bool    `json:"measured"`
	ReferenceHz    float64 `json:"referenceHz"`
	FittedHz       float64 `json:"fittedHz"`
	Cents          float64 `json:"cents"`
	Off            bool    `json:"off"`
	Swap           string  `json:"swap"`
	ModelHz        float64 `json:"modelHz"`
	ToleranceCents float64 `json:"toleranceCents"`
}

type takePitch struct {
	Measured    bool    `json:"measured"`
	ReferenceHz float64 `json:"referenceHz"`
	FittedHz    float64 `json:"fittedHz"`
	Cents       float64 `json:"cents"`
}

// printPitch says for every fit whether it is tuned like the recording.
//
// It comes before the terms because it decides whether they are worth reading: two
// fits in different basins are two different drums, and a difference between their
// totals says which basin scores better and nothing about the seed or the setting
// that was meant to be compared.
func printPitch(out io.Writer, reports []*report) {
	_, _ = fmt.Fprintln(out, "\npitch, the lowest strong partial (median over the takes):")

	writer := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)

	_, _ = fmt.Fprintln(writer, "report\trecorded Hz\tfitted Hz\tcents\tfitted (0,1) Hz\tnote")

	recorded := false

	for _, item := range reports {
		pitch := item.Best.Pitch

		switch {
		case pitch == nil:
			_, _ = fmt.Fprintf(writer, "%s\t-\t-\t-\t-\tnot recorded\n", item.path)
		case !pitch.Measured:
			_, _ = fmt.Fprintf(writer, "%s\t-\t-\t-\t%.1f\tcould not be read\n",
				item.path, pitch.ModelHz)
		default:
			recorded = true
			off, measured := takesOff(item.Best)
			note := ""

			switch {
			case pitch.Off:
				note = fmt.Sprintf("OFF PITCH (tolerance %.0f cents)", pitch.ToleranceCents)
				if off > 0 {
					note += fmt.Sprintf(", %d of %d takes", off, measured)
				}

				if pitch.Swap != "" {
					note += ": " + pitch.Swap
				}
			case off > 0:
				note = fmt.Sprintf("%d of %d takes off pitch", off, measured)
			}

			_, _ = fmt.Fprintf(writer, "%s\t%.1f\t%.1f\t%+.0f\t%.1f\t%s\n",
				item.path, pitch.ReferenceHz, pitch.FittedHz, pitch.Cents, pitch.ModelHz, note)
		}
	}

	_ = writer.Flush()

	if recorded {
		printTakePitches(out, reports)
	}
}

// takesOff counts the takes further off than the tolerance, and those that were read.
func takesOff(fit *stage) (off, measured int) {
	for _, entry := range fit.Takes {
		if entry.Pitch == nil || !entry.Pitch.Measured {
			continue
		}

		measured++

		if math.Abs(entry.Pitch.Cents) > fit.Pitch.ToleranceCents {
			off++
		}
	}

	return off, measured
}

func printTakePitches(out io.Writer, reports []*report) {
	_, _ = fmt.Fprintln(out, "\npitch error per take, in cents:")

	writer := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)

	_, _ = fmt.Fprint(writer, "take")

	for i := range reports {
		_, _ = fmt.Fprintf(writer, "\tcents%d", i+1)
	}

	_, _ = fmt.Fprintln(writer)

	for _, first := range reports[0].Best.Takes {
		_, _ = fmt.Fprint(writer, first.Path)

		for _, item := range reports {
			cell := "-"

			for _, entry := range item.Best.Takes {
				if entry.Path == first.Path && entry.Pitch != nil && entry.Pitch.Measured {
					cell = fmt.Sprintf("%+.0f", entry.Pitch.Cents)
				}
			}

			_, _ = fmt.Fprintf(writer, "\t%s", cell)
		}

		_, _ = fmt.Fprintln(writer)
	}

	_ = writer.Flush()
}
