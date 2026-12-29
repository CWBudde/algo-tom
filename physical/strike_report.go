package physical

// strikeReportSeconds is how much of the note MeasureStrike renders. The contact
// is over within ten milliseconds; the rest is for the coupling guard, which
// fires while the head is still moving at its largest.
const strikeReportSeconds = 0.1

// StrikeReport is what one strike did to one drum, as opposed to what its
// configuration asks for.
type StrikeReport struct {
	Contact ContactMetrics
	// PulseSamples is the window the contact was allowed to act in.
	PulseSamples int
	// CouplingDivergedSteps counts the samples solved without the nonlinear mode
	// coupling. See DoubleHead.CouplingDivergedSteps.
	CouplingDivergedSteps uint64
}

// MeasureStrike strikes a fresh drum once and reports what happened.
//
// It exists for callers that hold a configuration and no played voice, and it
// answers for both contact models. LastContact cannot: it is an output of the
// Hertzian integration, and the prescribed pulse, which is what ships, never
// fills it in. Here that pulse is read off the force the head received.
func MeasureStrike(config PhysicalDrum, velocity01 float64) (StrikeReport, error) {
	model, err := NewDoubleHead(config)
	if err != nil {
		return StrikeReport{}, err
	}

	if err := model.Trigger(velocity01); err != nil {
		return StrikeReport{}, err
	}

	var (
		pulse        ContactMetrics
		touchSamples int
	)

	sampleCount := int(strikeReportSeconds * config.SampleRateHz)
	for index := 0; index < sampleCount || model.contact.isActive(); index++ {
		forceN := model.Tick().ContactForceN
		if forceN <= 0 {
			continue
		}

		touchSamples++
		pulse.PeakForceN = max(pulse.PeakForceN, forceN)
		pulse.ImpulseNS += forceN / config.SampleRateHz
	}

	report := StrikeReport{
		Contact:               model.LastContact(),
		PulseSamples:          model.PulseSamples(),
		CouplingDivergedSteps: model.CouplingDivergedSteps(),
	}

	if config.Strike.Contact.Model == ContactPrescribed && touchSamples > 0 {
		// One uninterrupted half sine, so the first touch is the whole of it.
		pulse.TouchCount = 1
		pulse.FirstLobeSeconds = float64(touchSamples) / config.SampleRateHz
		pulse.DwellSeconds = pulse.FirstLobeSeconds
		report.Contact = pulse
	}

	return report, nil
}
