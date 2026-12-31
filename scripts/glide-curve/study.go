package main

import (
	"errors"
	"fmt"
	"math"
	"math/rand"
	"slices"
	"sync"

	timestats "github.com/cwbudde/algo-dsp/stats/time"
	"github.com/cwbudde/algo-tom/physical"
	"github.com/cwbudde/algo-tom/tomparams"
)

// The study of objective-validation Result 23. Its numbers are fixed there.
const (
	firstSeed, lastSeed = 101, 130

	headMetres     = 0.2032 // 8 inches, both ways
	renderRateHz   = 48_000
	renderSeconds  = 0.75
	velocitySteps  = 12
	crestSeconds   = 0.05
	matchVelocity  = 0.1
	matchHz        = 0.5
	matchDB        = 1.0
	productCents   = 30
	workers        = 4 // leaves most of the machine to whatever else runs
	lowestTension  = 1000
	highestTension = 2000
	highestTilt    = 0.5
)

var (
	settings = []float64{0.25, 0.5, 1, 2} // NLIN

	// drawnLabels are the parameters a matched drum takes from its seed. The
	// other searched three are B.TUNE, DAMP and NLIN, which the study sets.
	drawnLabels = []string{
		"R.TUNE", "HIT.R", "HIT.A", "HARD", "AIR", "MIC.R", "MIC.A", "AXIS", "D.TILT", "ATK.L", "ATK.T",
	}

	errUnmatched = errors.New("cannot be matched to the recordings")
)

// strike is one render of a drum: how hard, how far it bent, how sharp it began.
type strike struct{ velocity, cents, crest float64 }

// matched is a drum that shares the recordings' fundamental and its decay, with
// one curve of strikes per setting.
type matched struct {
	seed   int64
	bank   []float64
	curves [][]strike

	still   float64   // bend of a full strike with the nonlinearity off
	reaches []reach   // one per scale
	speeds  []float64 // bend at NLIN 1, one per strikeSpeeds
	bound   float64   // smallest NLIN that bends far enough, or infinity
}

// reach is the bend of a full strike in cents: from the early window, from the
// attack window, and the part of the early one that the nonlinearity adds.
type reach struct{ early, attack, added float64 }

// scales multiply the coefficients at the end of the NLIN knob, which is 2.
var scales = []float64{1, 2, 4, 8, 16, 32}

// strikeSpeeds are full strikes in m/s. The model's own is the first.
var strikeSpeeds = []float64{3, 6, 9, 12}

func index(label string) int {
	return slices.IndexFunc(tomparams.Specs(), func(spec tomparams.Spec) bool { return spec.Label == label })
}

func set(bank []float64, label string, value float64) {
	at := index(label)
	bank[at] = tomparams.Specs()[at].Unmap(value)
}

func drawBank(seed int64) []float64 {
	random := rand.New(rand.NewSource(seed))
	bank := tomparams.Defaults()

	// In table order and past the parameters that are not kept, so that these are
	// the drums known-drum calls random-N.
	for position, spec := range tomparams.Specs() {
		switch spec.Label {
		case "SIZE", "DEPTH":
			bank[position] = spec.Unmap(headMetres)
		case "QUAL":
			bank[position] = 0
		case "ASYM":
		default:
			value := 0.1 + 0.8*random.Float64()
			if slices.Contains(drawnLabels, spec.Label) {
				bank[position] = value
			}

			if spec.Label == "D.TILT" { // the amendment of Result 23b
				bank[position] = spec.Unmap(highestTilt * (value - 0.1) / 0.8)
			}
		}
	}

	return bank
}

func render(bank []float64, velocity float64) ([]float64, error) {
	return renderBeyond(bank, velocity, 1, strikeSpeeds[0])
}

// renderBeyond multiplies the tension coefficients by scale after the bank has
// set them, which reaches past the end of the NLIN knob, and sets how fast a
// full strike is.
func renderBeyond(bank []float64, velocity, scale, speed float64) ([]float64, error) {
	config, err := tomparams.Config(bank, tomparams.NeutralDecayAmount, renderRateHz)
	if err != nil {
		return nil, err
	}

	// Results 23 and 24 were measured before tomparams scaled the coefficients with
	// the head's area, so that factor comes out again.
	scale *= math.Pow(config.Batter.RadiusM/physical.DefaultPhysicalDrum().Batter.RadiusM, 2)
	config.Nonlinearity.BatterTensionCoefficientNPerM3 *= scale
	config.Nonlinearity.ResonantTensionCoefficientNPerM3 *= scale
	config.Strike.VelocityMPerS = speed

	model, err := physical.NewDoubleHead(config)
	if err != nil {
		return nil, err
	}

	if err := model.Trigger(velocity); err != nil {
		return nil, err
	}

	samples := make([]float64, int(renderSeconds*renderRateHz))
	model.Render(samples)

	return samples, nil
}

func strikeOf(samples []float64, rateHz, velocity float64) (strike, error) {
	read, err := readGlide(samples, rateHz)
	if err != nil {
		return strike{}, err
	}

	onset := onsetSample(samples)
	attack := samples[onset : onset+int(crestSeconds*rateHz)]

	return strike{velocity: velocity, cents: read.Cents, crest: timestats.CrestFactor(attack)}, nil
}

// matchDrum gives a drawn drum the recordings' fundamental and decay.
func matchDrum(bank []float64, lateHz, fallDB float64) error {
	read := func(tension, damping float64) (glide, error) {
		set(bank, "B.TUNE", tension)
		set(bank, "DAMP", damping)
		set(bank, "NLIN", 0)

		samples, err := render(bank, matchVelocity)
		if err != nil {
			return glide{}, err
		}

		return readGlide(samples, renderRateHz)
	}

	tension, damping := 1400.0, 0.5

	var got glide

	for range 3 { // the two hardly depend on each other
		best := math.Inf(1)
		centre, reach := (lowestTension+highestTension)/2.0, (highestTension-lowestTension)/2.0

		for range 4 { // each pass narrows the grid fivefold
			from := centre

			for step := -5; step <= 5; step++ {
				trial := from + reach*float64(step)/5
				if trial < lowestTension || trial > highestTension {
					continue
				}

				value, err := read(trial, damping)
				if err != nil {
					return err
				}

				if miss := math.Abs(value.LateHz - lateHz); miss < best {
					best, centre, tension = miss, trial, trial
				}
			}

			reach /= 5
		}

		low, high := math.Log(0.25), math.Log(4.0)

		for range 9 {
			middle := (low + high) / 2

			value, err := read(tension, math.Exp(middle))
			if err != nil {
				return err
			}

			if value.FallDB < fallDB {
				low = middle
			} else {
				high = middle
			}
		}

		damping = math.Exp((low + high) / 2)

		var err error
		if got, err = read(tension, damping); err != nil {
			return err
		}

		if math.Abs(got.LateHz-lateHz) <= matchHz && math.Abs(got.FallDB-fallDB) <= matchDB {
			return nil
		}
	}

	return fmt.Errorf("%w: %.2f Hz and %.1f dB at %.0f N/m, DAMP %.2f",
		errUnmatched, got.LateHz, got.FallDB, tension, damping)
}

func strikesAt(bank []float64, nonlinearity float64) ([]strike, error) {
	bank = slices.Clone(bank)
	set(bank, "NLIN", nonlinearity)

	curve := make([]strike, velocitySteps)

	for step := range curve {
		velocity := float64(step+1) / velocitySteps

		samples, err := render(bank, velocity)
		if err != nil {
			return nil, err
		}

		if curve[step], err = strikeOf(samples, renderRateHz, velocity); err != nil {
			return nil, err
		}
	}

	return curve, nil
}

// between interpolates the strike that bends by cents. It takes the softest one
// that does, and fails if no strike up to a full one bends that far.
func between(curve []strike, cents float64) (strike, bool) {
	previous := strike{}

	for at, next := range curve {
		if next.cents >= cents {
			if at == 0 {
				previous.crest = next.crest
			}

			share := (cents - previous.cents) / (next.cents - previous.cents)

			return strike{
				velocity: previous.velocity + share*(next.velocity-previous.velocity),
				cents:    cents,
				crest:    previous.crest + share*(next.crest-previous.crest),
			}, true
		}

		previous = next
	}

	return strike{}, false
}

func velocityFor(curve []strike, cents float64) (float64, bool) {
	found, ok := between(curve, cents)

	return found.velocity, ok
}

// crestsAt is the crest factor of each take once its velocity is chosen to give
// the right glide.
func crestsAt(curve []strike, glides []float64) ([]float64, bool) {
	crests := make([]float64, len(glides))

	for take, cents := range glides {
		found, ok := between(curve, cents)
		if !ok {
			return nil, false
		}

		crests[take] = found.crest
	}

	return crests, true
}

// closestSetting is the NLIN whose predicted crest factors come nearest.
func closestSetting(drum matched, glides, crests []float64) (float64, bool) {
	best, nearest := math.Inf(1), 0.0

	for setting, curve := range drum.curves {
		predicted, ok := crestsAt(curve, glides)
		if !ok {
			continue
		}

		sum := 0.0
		for take := range predicted {
			sum += (predicted[take] - crests[take]) * (predicted[take] - crests[take])
		}

		if sum < best {
			best, nearest = sum, settings[setting]
		}
	}

	return nearest, nearest > 0
}

func matchAll(lateHz, fallDB, cents float64) ([]matched, []error) {
	var (
		group   sync.WaitGroup
		lock    sync.Mutex
		drums   []matched
		dropped []error
		seeds   = make(chan int64)
	)

	one := func(seed int64) (matched, error) {
		drum := matched{seed: seed, bank: drawBank(seed)}
		if err := matchDrum(drum.bank, lateHz, fallDB); err != nil {
			return drum, err
		}

		for _, nonlinearity := range settings {
			curve, err := strikesAt(drum.bank, nonlinearity)
			if err != nil {
				return drum, err
			}

			drum.curves = append(drum.curves, curve)
		}

		return drum, measureReach(&drum, cents)
	}

	for range workers {
		group.Add(1)

		go func() {
			defer group.Done()

			for seed := range seeds {
				drum, err := one(seed)

				lock.Lock()
				if err != nil {
					dropped = append(dropped, fmt.Errorf("random-%d: %w", seed, err))
				} else {
					drums = append(drums, drum)
				}
				lock.Unlock()
			}
		}()
	}

	for seed := int64(firstSeed); seed <= lastSeed; seed++ {
		seeds <- seed
	}

	close(seeds)
	group.Wait()
	slices.SortFunc(drums, func(a, b matched) int { return int(a.seed - b.seed) })

	return drums, dropped
}

// attackWindow ends where Result 17's early window begins.
var attackWindow = window{0.02, 0.05}

func measureReach(drum *matched, cents float64) error {
	bank := slices.Clone(drum.bank)

	full := func(nonlinearity, scale, speed float64) (glide, float64, error) {
		set(bank, "NLIN", nonlinearity)

		samples, err := renderBeyond(bank, 1, scale, speed)
		if err != nil {
			return glide{}, 0, err
		}

		read, err := readGlide(samples, renderRateHz)
		if err != nil {
			return glide{}, 0, err
		}

		attackHz, _, err := readWindow(samples, renderRateHz, onsetSample(samples), attackWindow)

		return read, 1200 * math.Log2(attackHz/read.LateHz), err
	}

	still, _, err := full(0, 1, strikeSpeeds[0])
	if err != nil {
		return err
	}

	drum.still = still.Cents

	for _, scale := range scales {
		read, attack, err := full(2, scale, strikeSpeeds[0])
		if err != nil {
			return err
		}

		drum.reaches = append(drum.reaches, reach{
			early: read.Cents, attack: attack,
			added: 1200 * math.Log2(read.EarlyHz/still.EarlyHz),
		})
	}

	for _, speed := range strikeSpeeds {
		read, _, err := full(1, 1, speed)
		if err != nil {
			return err
		}

		drum.speeds = append(drum.speeds, read.Cents)
	}

	drum.bound = math.Inf(1)

	// Upwards in small steps rather than by bisection, because nothing promises
	// that the bend keeps growing.
	for step := 1; step <= 20; step++ {
		read, _, err := full(float64(step)/10, 1, strikeSpeeds[0])
		if err != nil {
			return err
		}

		if read.Cents >= cents {
			drum.bound = float64(step) / 10
			break
		}
	}

	return nil
}
