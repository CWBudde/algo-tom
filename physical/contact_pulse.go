package physical

import "math"

// The measured pulse, ContactPulseMeasured. The numbers are Wagner's (MSc thesis, KTH
// 2006), read off the vector paths of his figures; docs/physical-contact.md has the
// tables and the fits.
const (
	// forteContactSeconds is the contact time of a forte stroke 0.31 of the radius
	// from the centre (Fig. 4.7).
	forteContactSeconds = 0.00425
	// forteSpeedMPerS is the stick speed of that stroke. Wagner reports the impulse,
	// 0.228 to 0.238 Ns, and not the speed: this is that impulse over a quarter of his
	// 53 g stick and a rebound of 0.8 to 0.85. An error of 15 % in it moves the
	// contact time by 2 %.
	forteSpeedMPerS = 9.5
	// contactSpeedExponent makes the contact time fall steeply between soft strokes
	// and slowly between loud ones. 0.152 fits the eight contact times of the
	// crescendo at 0.31 R, and 0.146 the peak over impulse of the one at the centre.
	contactSpeedExponent = 0.15
	// pianoSpeedRatio is the softest stroke of the crescendo, 1/20 of the forte
	// speed. Below it the contact time is held: the power law would diverge and
	// nothing softer was measured.
	pianoSpeedRatio = 0.05
)

// contactRadiusPoints is the duration factor against the strike radius, linear
// between the points and constant outside them.
//
// Each value is the middle of two readings of the same forte strokes that disagree:
// the contact time (Fig. 4.7) and the width implied by the force's peak over impulse
// (Fig. 4.6). They give 1.08 and 0.92 at the centre, 0.90 to 0.94 and 0.89 at two
// thirds, 0.68 to 0.71 and 0.82 at the rim. At the centre the head comes back to the
// stick, which lengthens the contact without widening the force.
var contactRadiusPoints = [...]struct{ radius01, factor float64 }{
	{0.31, 1},
	{0.62, 0.92},
	{0.93, 0.75},
}

// contactPulse is the prescribed force's law: how long it lasts and what shape it has.
//
// It does not ask how the drum is tuned. The contact time does shorten with tension,
// 4.67 to 3.89 ms from 138 to 188 Hz (Fig. 4.10), but the force does not: its peak over
// impulse stays at 428, 427 and 434 per second over the same three strokes (Fig. 4.9).
type contactPulse struct {
	shape          ContactPulse
	sampleRateHz   float64
	fullSpeedMPerS float64
	hardness01     float64
	radiusFactor   float64
}

// newContactPulse resolves the pulse of a configuration. The Hertzian contact writes no
// pulse, but the mode coupling ranks its pumps by one under either model, so there it
// keeps the half-sine and Contact.Pulse has no effect.
func newContactPulse(config PhysicalDrum) contactPulse {
	shape := config.Strike.Contact.Pulse
	if config.Strike.Contact.Model == ContactHertzian {
		shape = ContactPulseHalfSine
	}

	return contactPulse{
		shape:          shape,
		sampleRateHz:   config.SampleRateHz,
		fullSpeedMPerS: config.Strike.VelocityMPerS,
		hardness01:     config.Strike.Hardness01,
		radiusFactor:   contactRadiusFactor(config.Strike.Radius01),
	}
}

// sampleCount is the contact time of a strike in samples. It is longest at velocity 0.
func (p contactPulse) sampleCount(velocity01 float64) int {
	if p.shape != ContactPulseMeasured {
		return contactSampleCount(p.sampleRateHz, p.hardness01, velocity01)
	}

	speedRatio := max(p.fullSpeedMPerS*velocity01/forteSpeedMPerS, pianoSpeedRatio)
	seconds := forteContactSeconds * p.radiusFactor *
		math.Pow(speedRatio, -contactSpeedExponent) *
		math.Exp2(referenceStickHardness-p.hardness01)

	return max(2, int(math.Round(seconds*p.sampleRateHz)))
}

// add superposes a pulse of sampleCount samples summing to scale onto the ring
// buffer.
func (p contactPulse) add(pending []float64, start, sampleCount int, scale float64) {
	if p.shape != ContactPulseMeasured {
		addContactPulse(pending, start, sampleCount, scale)

		return
	}

	step := 1 / float64(sampleCount)
	sum := 0.0

	for index := range sampleCount {
		sum += measuredPulseShape((float64(index) + 0.5) * step)
	}

	for index := range sampleCount {
		pending[(start+index)%len(pending)] += scale / sum *
			measuredPulseShape((float64(index)+0.5)*step)
	}
}

// fullStrikeTransform is |F(omega)|/F(0) of the pulse a strike at velocity 1 writes,
// up to sign.
func (p contactPulse) fullStrikeTransform(angularFrequency float64) float64 {
	argument := angularFrequency * (float64(p.sampleCount(1)) / p.sampleRateHz)
	if p.shape != ContactPulseMeasured {
		return halfSineTransform(argument)
	}

	// Only runs when a model is built. Over a 4.2 ms pulse, 128 points are 15 per
	// cycle at 2 kHz, far above the modes this ranks.
	const points = 128

	var real, imaginary, sum float64

	for index := range points {
		position := (float64(index) + 0.5) / points
		sine, cosine := math.Sincos(argument * position)
		force := measuredPulseShape(position)
		real += force * cosine
		imaginary += force * sine
		sum += force
	}

	return math.Hypot(real, imaginary) / sum
}

// measuredPulseShape is x*(1-x)^(3/2) for x in (0, 1): a rise of finite slope, the
// peak at 0.4, and a release that ends the way a Hertzian contact does.
//
// Spread over the measured contact time it has the measured peak, 1.627/tau per unit
// impulse. It is 3 dB rms from Wagner's forte force up to 1.5 kHz, against 7 dB for a
// half-sine and 10 for a raised cosine of the same width, and being asymmetric it has
// dips where a half-sine has zeros. Sqrt is exactly rounded, so the browser writes the
// same samples as the offline tools.
func measuredPulseShape(position float64) float64 {
	remaining := 1 - position

	return position * remaining * math.Sqrt(remaining)
}

func contactRadiusFactor(radius01 float64) float64 {
	previous := contactRadiusPoints[0]
	for _, next := range contactRadiusPoints {
		if radius01 <= next.radius01 {
			if next == previous {
				return next.factor
			}

			fraction := (radius01 - previous.radius01) / (next.radius01 - previous.radius01)

			return previous.factor + fraction*(next.factor-previous.factor)
		}

		previous = next
	}

	return previous.factor
}
