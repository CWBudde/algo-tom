package physical

// solveStart guesses where the next step's solve will end.
//
// Without it the solve starts from the tensions at the beginning of the step and has to
// find the whole change. The tensions of the last three steps lie on a smooth curve, and
// the parabola through them is most of the way there. How finely a step is solved does not
// depend on the guess, only how many iterations that takes. See
// docs/physical-objective-validation.md, Result 33.
type solveStart struct {
	// steps counts the solved steps in a row the history holds, up to startSteps.
	steps int
	// coupled is whether those steps were solved with the mode coupling. Without it the
	// channels carry no tension, so the two kinds do not continue each other.
	coupled bool

	batter, resonant [startSteps]float64
	// channels are the three latest sets of channel tensions, newest first. The slices
	// change places instead of being copied.
	channels [startSteps][]float64

	// disabled starts every step from its own state. For tests.
	disabled bool
}

const startSteps = 3

// newSolveStart makes the history of a drum with that many channels. The buffers are made
// here because the steps that fill them are played.
func newSolveStart(channelCount int) solveStart {
	var start solveStart

	for index := range start.channels {
		start.channels[index] = make([]float64, channelCount)
	}

	return start
}

// next returns the two head tensions to start from and writes the channels' into
// channelTension. It reports false, and writes nothing, while there is too little to go on.
func (s *solveStart) next(
	channelTension []float64, coupled bool,
) (batter, resonant float64, known bool) {
	if s.disabled || s.steps < startSteps || s.coupled != coupled {
		return 0, 0, false
	}

	if coupled {
		newest, middle, oldest := s.channels[0], s.channels[1], s.channels[2]
		for index := range channelTension {
			channelTension[index] = 3*(newest[index]-middle[index]) + oldest[index]
		}
	}

	// A head is never slacker than it was tuned, but a parabola may be.
	return max(0, 3*(s.batter[0]-s.batter[1])+s.batter[2]),
		max(0, 3*(s.resonant[0]-s.resonant[1])+s.resonant[2]), true
}

// keep remembers a solved step.
func (s *solveStart) keep(batter, resonant float64, channelTension []float64, coupled bool) {
	if s.disabled {
		return
	}

	if s.coupled != coupled {
		s.steps = 0
		s.coupled = coupled
	}

	s.steps = min(s.steps+1, startSteps)
	s.batter[2], s.batter[1], s.batter[0] = s.batter[1], s.batter[0], batter
	s.resonant[2], s.resonant[1], s.resonant[0] = s.resonant[1], s.resonant[0], resonant
	s.channels[2], s.channels[1], s.channels[0] = s.channels[1], s.channels[0], s.channels[2]

	copy(s.channels[0], channelTension)
}

// forget drops the history. The buffers stay.
func (s *solveStart) forget() { s.steps = 0 }
