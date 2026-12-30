package main

import (
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"sync"

	"github.com/cwbudde/algo-tom/physical"
	"github.com/cwbudde/algo-tom/physical/match"
	"github.com/cwbudde/wav"
)

// areaScale is what the 12 inch coefficient has to be multiplied by on an 8 inch
// head: Berger's coefficient goes with one over the area.
const areaScale = 2.25

// studyOutputGain is the gain that shipped when Result 24 was measured.
const studyOutputGain = 0.0048

var (
	fullStrikes  = []float64{3, 8, 10, 12, 14}
	coefficients = []float64{1, areaScale}

	errUnknownPart = errors.New("no such part of the study")
)

// reportStrikes is the study of objective-validation Result 24, or the parts of it
// that are named. Part D writes its listening examples to directory unless that is
// empty.
func reportStrikes(parts string, lateHz, fallDB, cents float64, directory string) error {
	for _, part := range parts {
		var err error

		switch part {
		case 'A':
			err = reportMass()
		case 'B':
			reportCoefficient()
		case 'C':
			err = reportBend(lateHz, fallDB, cents)
		case 'D':
			err = reportSound(directory)
		default:
			err = fmt.Errorf("%w: %q", errUnknownPart, part)
		}

		if err != nil {
			return err
		}
	}

	return nil
}

func reportMass() error {
	fmt.Println("\nA. stick mass: speed that gives the measured peak force, and the impulse then")

	for _, mass := range stickMasses {
		for _, hz := range rototomHz {
			drum := rototom(hz, mass)
			near, reached := 0, 0

			fmt.Printf("  %2.0f g at %.0f Hz:", 1000*mass, hz)

			for _, stroke := range measuredStrokes {
				speed, contact, err := speedForForce(drum, stroke.newtons)
				if errors.Is(err, errTooSlow) {
					fmt.Print("     -     ")
					continue
				}

				if err != nil {
					return err
				}

				reached++

				ratio := contact.ImpulseNS / stroke.newtonSeconds
				if math.Abs(ratio-1) <= impulseWithin {
					near++
				}

				fmt.Printf("  %4.1f m/s %.2f", speed, ratio)
			}

			fmt.Printf("  impulse within %.0f %%: %d of %d", 100*impulseWithin, near, len(measuredStrokes))

			if near >= impulsesToMatch {
				fmt.Print("  supported")
			}

			fmt.Printf(" (%d reached)\n", reached)
		}
	}

	fmt.Println("\n   contact time in ms at a given peak force; measured first")

	for _, point := range dwellAt {
		fmt.Printf("  %2.0f N: %.1f |", point.newtons, point.milliseconds)

		for _, mass := range stickMasses {
			for _, hz := range rototomHz {
				speed, contact, err := speedForForce(rototom(hz, mass), point.newtons)
				if errors.Is(err, errTooSlow) {
					fmt.Print("     -     ")
					continue
				}

				if err != nil {
					return err
				}

				fmt.Printf("  %.1f (%.1f m/s)", 1000*contact.DwellSeconds, speed)
			}
		}

		fmt.Println()
	}

	return nil
}

func reportCoefficient() {
	fmt.Println("\nB. frequency rise of an 82 cm bass drum at 6 mm, in per cent; measured about 10")

	const (
		radius    = 0.41
		thickness = 0.25e-3
		airOneWay = 0.85 * 1.204 * radius // the air one side of a baffled piston moves
	)

	for _, air := range []float64{0, airOneWay, 2 * airOneWay} {
		fmt.Printf("  %.2f kg/m2 of air with it:", air)

		for _, young := range []float64{3.5e9, 4.5e9, 5.5e9} {
			head := film{
				radiusM: radius, densityKgPerM2: densityPET*thickness + air,
				coefficientNPerM3: filmCoefficient(young, thickness, radius),
			}

			fmt.Printf("  E %.1f GPa:", young/1e9)

			for _, hz := range []float64{40, 50, 60} {
				fmt.Printf(" %4.1f", 100*head.riseAt(hz, 0.006))
			}
		}

		fmt.Println("  at 40, 50, 60 Hz")
	}

	drum := physical.DefaultPhysicalDrum()

	for _, head := range []struct {
		name          string
		film          physical.Head
		shippedNPerM3 float64
	}{
		{"batter", drum.Batter, drum.Nonlinearity.BatterTensionCoefficientNPerM3},
		{"resonant", drum.Resonant, drum.Nonlinearity.ResonantTensionCoefficientNPerM3},
	} {
		formula := filmCoefficient(4.5e9, head.film.SurfaceDensityKgPerM2/densityPET, head.film.RadiusM)
		fmt.Printf("  %s head: shipped %.3g, formula %.3g N/m3, ratio %.2f\n",
			head.name, head.shippedNPerM3, formula, head.shippedNPerM3/formula)
	}
}

// bends is one matched drum's full strikes, coefficient by coefficient.
type bends struct {
	seed  int64
	cents [][]float64
}

func bendsOf(seed int64, lateHz, fallDB float64) (bends, bool, error) {
	drum := bends{seed: seed}

	bank := drawBank(seed)
	if err := matchDrum(bank, lateHz, fallDB); err != nil {
		if errors.Is(err, errUnmatched) {
			return drum, false, nil
		}

		return drum, false, err
	}

	read := func(nonlinearity, scale, speed float64) (float64, error) {
		set(bank, "NLIN", nonlinearity)

		samples, err := renderBeyond(bank, 1, scale, speed)
		if err != nil {
			return 0, err
		}

		got, err := readGlide(samples, renderRateHz)

		return got.Cents, err
	}

	still, err := read(0, 1, fullStrikes[0])
	if err != nil || math.Abs(still) > stillCents {
		return drum, false, err
	}

	for _, scale := range coefficients {
		var row []float64

		for _, speed := range fullStrikes {
			value, err := read(1, scale, speed)
			if err != nil {
				return drum, false, err
			}

			row = append(row, value)
		}

		drum.cents = append(drum.cents, row)
	}

	return drum, true, nil
}

func reportBend(lateHz, fallDB, cents float64) error {
	var (
		group  sync.WaitGroup
		lock   sync.Mutex
		drums  []bends
		failed error
		seeds  = make(chan int64)
	)

	for range workers {
		group.Go(func() {
			for seed := range seeds {
				drum, usable, err := bendsOf(seed, lateHz, fallDB)

				lock.Lock()
				if err != nil {
					failed = errors.Join(failed, fmt.Errorf("random-%d: %w", seed, err))
				} else if usable {
					drums = append(drums, drum)
				}
				lock.Unlock()
			}
		})
	}

	for seed := int64(firstSeed); seed <= lastSeed; seed++ {
		seeds <- seed
	}

	close(seeds)
	group.Wait()

	if failed != nil {
		return failed
	}

	fmt.Printf("\nC. bend of a full strike in cents at NLIN 1, %d drums free of beating; the recordings reach %.1f\n",
		len(drums), cents)

	for row, scale := range coefficients {
		for column, speed := range fullStrikes {
			var values []float64

			reached := 0

			for _, drum := range drums {
				value := drum.cents[row][column]
				values = append(values, value)

				if value >= cents {
					reached++
				}
			}

			verdict := ""
			if 2*reached >= len(drums) {
				verdict = "  passes"
			}

			fmt.Printf("  coefficient x %.2f at %2.0f m/s: median %5.1f, range %5.1f to %5.1f, %2d of %d reach it%s\n",
				scale, speed, quantile(values, 0.5), slices.Min(values), slices.Max(values),
				reached, len(drums), verdict)
		}
	}

	return nil
}

// centroidHz is the magnitude-weighted mean frequency of a short, raw window.
func centroidHz(samples []float64, rateHz float64) float64 {
	weighted, total := 0.0, 0.0

	for bin := 1; bin < len(samples)/2; bin++ {
		var real, imaginary float64

		for index, sample := range samples {
			sin, cos := math.Sincos(2 * math.Pi * float64(bin*index%len(samples)) / float64(len(samples)))
			real += sample * cos
			imaginary -= sample * sin
		}

		magnitude := math.Hypot(real, imaginary)
		weighted += magnitude * float64(bin) * rateHz / float64(len(samples))
		total += magnitude
	}

	return weighted / total
}

func reportSound(directory string) error {
	fmt.Println("\nD. the default drum at a full strike")

	var renders [][]float64

	loudest := 0.0

	for _, speed := range fullStrikes {
		config := physical.DefaultPhysicalDrum()
		config.Strike.VelocityMPerS = speed
		config.Pickup.OutputGain = studyOutputGain

		model, err := physical.NewDoubleHead(config)
		if err != nil {
			return err
		}

		// A quarter, a half and a full strike, a second and a half apart.
		var (
			samples       []float64
			peak, tension float64
		)

		seconds := int(1.5 * config.SampleRateHz)

		for _, velocity := range []float64{0.25, 0.5, 1} {
			model.Reset()

			if err := model.Trigger(velocity); err != nil {
				return err
			}

			peak, tension = 0, 0

			for range seconds {
				output := model.Tick()
				samples = append(samples, output.Radiated)
				peak = max(peak, math.Abs(output.Radiated))
				tension = max(tension, output.BatterTensionIncreaseNPerM)
			}
		}

		full := samples[2*seconds:]

		features, err := match.Extract(full, config.SampleRateHz, match.DefaultOptions())
		if err != nil {
			return err
		}

		attack := full[onsetSample(full):]
		attack = attack[:int(crestSeconds*config.SampleRateHz)]

		bend := "    -"
		if features.GlideMeasured {
			bend = fmt.Sprintf("%5.1f", features.GlideCents)
		}

		fmt.Printf("  %2.0f m/s: peak %+5.1f dBFS, centroid of 50 ms %4.0f Hz, bend %s cents, "+
			"tension cap %3.0f %% used, %d samples without coupling\n",
			speed, 20*math.Log10(peak), centroidHz(attack, config.SampleRateHz), bend,
			100*tension/(config.Nonlinearity.MaximumTensionRatio*config.Batter.TensionNPerM),
			model.CouplingDivergedSteps())

		renders = append(renders, samples)
		loudest = max(loudest, peak)
	}

	if directory == "" {
		return nil
	}

	for index, samples := range renders {
		name := fmt.Sprintf("full-strike-%02.0f-m-per-s", fullStrikes[index])

		if err := writeExample(filepath.Join(directory, name+"-true-level.wav"), samples, loudest); err != nil {
			return err
		}

		own := 0.0
		for _, sample := range samples {
			own = max(own, math.Abs(sample))
		}

		if err := writeExample(filepath.Join(directory, name+"-same-peak.wav"), samples, own); err != nil {
			return err
		}
	}

	return nil
}

// writeExample puts peak at -1 dBFS.
func writeExample(path string, samples []float64, peak float64) (err error) {
	scaled := make([]float32, len(samples))
	for index, sample := range samples {
		scaled[index] = float32(sample / peak * math.Pow(10, -1.0/20))
	}

	file, err := os.Create(path)
	if err != nil {
		return err
	}

	defer func() { err = errors.Join(err, file.Close()) }()

	return wav.EncodeSamples(file, scaled, 48_000, 16, 1, 1)
}
