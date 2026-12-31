package main

import (
	"flag"
	"fmt"
	"math"
)

// SearchInfo records enough to repeat the run.
type SearchInfo struct {
	Variant         string  `json:"variant"`
	Iterations      int     `json:"iterations"`
	Population      int     `json:"population"`
	Restarts        int     `json:"restarts"`
	Seed            int64   `json:"seed"`
	Evaluations     int     `json:"evaluations"`
	DurationSeconds float64 `json:"durationSeconds"`
	Quality         string  `json:"quality"`
	Contact         string  `json:"contact,omitempty"`
	MalletGrams     float64 `json:"malletGrams,omitempty"`
	// LossScale is 1 for every run that stays inside the shipped ranges, and
	// anything else marks a report whose bank the product cannot express.
	LossScale float64 `json:"lossScale,omitempty"`
	// CavityLossPerSecond is present only for an engineering override. The
	// pointer preserves the distinction between no override and the valid
	// lossless control at zero.
	CavityLossPerSecond *float64 `json:"cavityLossPerSecond,omitempty"`
	// SearchBlind marks a report whose search included the parameters the
	// objective is measured to be blind to. Such a run is evidence about the
	// objective and not a bank to ship, so a report carrying it should not be
	// read as a fit result. See blindParameters.
	SearchBlind bool `json:"searchBlind,omitempty"`
	// ProfiledVelocities is how many velocities each take was offered per
	// candidate, or 0 when the velocities were dimensions of the search. Totals
	// from the two are not alike: a profiled one is a minimum over the grid.
	ProfiledVelocities int `json:"profiledVelocities,omitempty"`
	// PitchAnchorHz is the measured pitch every candidate was tuned to, or 0 when the
	// batter tension was searched like any other parameter.
	PitchAnchorHz float64 `json:"pitchAnchorHz,omitempty"`
	// ModeCorrections records any -mode-correction overrides, for the same
	// reason LossScale is here: they describe a drum whose correction table the
	// product does not ship, so the bank in such a report is not one either.
	ModeCorrections string `json:"modeCorrections,omitempty"`
	// RescoredFrom names the report whose bank and velocities were held fixed;
	// references, renders, features and terms are all recomputed.
	RescoredFrom string `json:"rescoredFrom,omitempty"`
	// SeedErrorCents records what the analytic pre-solve achieved for each
	// seeded restart, best first. It is the honest caption for a seeded run: a
	// low number here says the starting point matched the reference's partial
	// frequencies, and nothing whatever about the fit that followed.
	SeedErrorCents []float64 `json:"seedErrorCents,omitempty"`
	SeedWidth      float64   `json:"seedWidth,omitempty"`
	// Interrupted marks a report the search did not finish producing. It also
	// qualifies Evaluations, which counts mayfly's calls rather than rendered
	// candidates: after an interrupt the objective refuses work without
	// measuring it, so the tail of that count is the search winding up.
	Interrupted bool               `json:"interrupted,omitempty"`
	FixedParams map[string]float64 `json:"fixedParams,omitempty"`
}

func resolveCavityLoss(flags *flag.FlagSet, value float64) (*float64, error) {
	if !flagWasSet(flags, "cavity-loss") {
		return nil, nil //nolint:nilnil // nil means keep the configured default.
	}

	if math.IsNaN(value) || value < 0 || value > 10_000 {
		return nil, fmt.Errorf("%w: cavity loss %v", errInvalidFitOption, value)
	}

	return &value, nil
}
