// Command glide-curve reads how far the fundamental of each take falls after the
// strike, and with -study asks what that says about the tension nonlinearity. It
// is the measurement of docs/physical-objective-validation.md, Results 17, 23 and 24.
//
//	go run ./scripts/glide-curve [-study] [-strikes ABCD [-listen DIR]] reference/tt08x08/lp/hd/v*.wav
package main

import (
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"

	"github.com/cwbudde/algo-tom/physical/match"
)

func main() {
	study := flag.Bool("study", false, "run the study of Result 23 on the takes given")

	strikes := flag.String("strikes", "", "run these parts of the study of Result 24 on the takes given, such as ABCD")
	listen := flag.String("listen", "", "with -strikes, write listening examples to this directory")

	flag.Parse()

	if err := run(flag.Args(), *study, *strikes, *listen); err != nil {
		fmt.Fprintf(os.Stderr, "glide-curve: %v\n", err)
		os.Exit(1)
	}
}

func run(paths []string, study bool, strikes, listen string) error {
	var glides, crests, lates, falls []float64

	for _, path := range paths {
		take, err := match.LoadReference(path, match.ChannelMono)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}

		read, err := readGlide(take.Samples, take.SampleRateHz)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}

		hit, err := strikeOf(take.Samples, take.SampleRateHz, 0)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}

		fmt.Printf("%s  %.2f -> %.2f Hz  %+.1f cents  fell %.1f dB  crest %.2f\n",
			filepath.Base(path), read.EarlyHz, read.LateHz, read.Cents, read.FallDB, hit.crest)

		glides = append(glides, read.Cents)
		crests = append(crests, hit.crest)
		lates = append(lates, read.LateHz)
		falls = append(falls, read.FallDB)
	}

	if len(paths) == 0 {
		return nil
	}

	if study {
		report(glides, crests, mean(lates), mean(falls))
	}

	if strikes != "" {
		return reportStrikes(strikes, mean(lates), mean(falls), slices.Max(glides), listen)
	}

	return nil
}

func report(glides, crests []float64, lateHz, fallDB float64) {
	drums, dropped := matchAll(lateHz, fallDB, slices.Max(glides))

	fmt.Printf("\ntarget %.2f Hz, %.1f dB: %d drums matched, %d dropped\n", lateHz, fallDB, len(drums), len(dropped))

	for _, reason := range dropped {
		fmt.Printf("  %v\n", reason)
	}

	reportReach(drums, slices.Max(glides))

	reportProduct(drums)
	reportControl(drums, glides)
	reportRecording(drums, glides, crests)

	reportBound(drums, slices.Max(glides))
}

// stillCents is how little a drum may bend without the nonlinearity to count as
// free of beating between neighbouring modes, which reads like a bend.
const stillCents = 3

func reportReach(drums []matched, cents float64) {
	fmt.Printf("\n0. bend of a full strike in cents; the recordings reach %.1f\n", cents)

	pick := func(drums []matched, at int, of func(reach) float64) []float64 {
		values := make([]float64, len(drums))
		for index, drum := range drums {
			values[index] = of(drum.reaches[at])
		}

		return values
	}

	table := func(drums []matched) {
		for at, scale := range scales {
			early := pick(drums, at, func(r reach) float64 { return r.early })
			attack := pick(drums, at, func(r reach) float64 { return r.attack })
			added := pick(drums, at, func(r reach) float64 { return r.added })
			reached := 0

			for _, value := range early {
				if value >= cents {
					reached++
				}
			}

			fmt.Printf("  NLIN %3.0f: median %5.1f, largest %5.1f, %2d of %d reach it; "+
				"added median %5.1f, largest %5.1f; 0.02-0.05 s median %5.1f, largest %5.1f\n",
				2*scale, quantile(early, 0.5), slices.Max(early), reached, len(drums),
				quantile(added, 0.5), slices.Max(added), quantile(attack, 0.5), slices.Max(attack))
		}
	}

	speeds := func(drums []matched) {
		for position, speed := range strikeSpeeds {
			var bends []float64

			reached := 0

			for _, drum := range drums {
				bends = append(bends, drum.speeds[position])

				if drum.speeds[position] >= cents {
					reached++
				}
			}

			fmt.Printf("  NLIN 1 struck at %2.0f m/s: median %5.1f, largest %5.1f, %2d of %d reach it\n",
				speed, quantile(bends, 0.5), slices.Max(bends), reached, len(drums))
		}
	}

	table(drums)
	speeds(drums)

	var clean []matched

	for _, drum := range drums {
		if math.Abs(drum.still) <= stillCents {
			clean = append(clean, drum)
		}
	}

	if len(clean) > 0 {
		fmt.Printf("  the %d that bend by at most %d cents with NLIN at 0\n", len(clean), stillCents)
		table(clean)
		speeds(clean)
	}
}

func reportProduct(drums []matched) {
	fmt.Printf("\n1. NLIN x velocity^2 for %d cents, at NLIN %v\n", productCents, settings)

	var ratios []float64

	for _, drum := range drums {
		var products []float64

		fmt.Printf("  random-%d", drum.seed)

		for setting, curve := range drum.curves {
			velocity, ok := velocityFor(curve, productCents)
			if !ok {
				fmt.Print("      -")
				continue
			}

			products = append(products, settings[setting]*velocity*velocity)
			fmt.Printf("  %.3f", products[len(products)-1])
		}

		if len(products) > 1 {
			ratios = append(ratios, slices.Max(products)/slices.Min(products))
			fmt.Printf("  ratio %.2f", ratios[len(ratios)-1])
		}

		fmt.Println()
	}

	fmt.Printf("  median ratio %.2f over %d drums\n", quantile(ratios, 0.5), len(ratios))
}

func reportControl(drums []matched, glides []float64) {
	fmt.Println("\n2. control: each drum as the recording, estimated from the others")

	hits, cases, pairHits, pairs := 0, 0, 0, 0

	for setting, truth := range settings {
		if truth != 0.5 && truth != 1 {
			continue
		}

		for target, drum := range drums {
			crests, ok := crestsAt(drum.curves[setting], glides)
			if !ok {
				continue // this drum cannot bend like the recording at this setting
			}

			var estimates []float64

			for other := range drums {
				if other == target {
					continue
				}

				if value, ok := closestSetting(drums[other], glides, crests); ok {
					estimates = append(estimates, value)
					pairs++

					if within(value, truth) {
						pairHits++
					}
				}
			}

			estimate := quantile(estimates, 0.5)
			cases++

			if within(estimate, truth) {
				hits++
			}

			fmt.Printf("  random-%d at NLIN %.1f: estimate %.2f\n", drum.seed, truth, estimate)
		}
	}

	fmt.Printf("  within a factor of 1.5: %d of %d cases; single drums %d of %d\n", hits, cases, pairHits, pairs)
}

func reportRecording(drums []matched, glides, crests []float64) {
	fmt.Println("\n   the recording itself")

	lowest, highest := math.Inf(1), math.Inf(-1)
	counts := make([]int, len(settings))

	for _, drum := range drums {
		for _, curve := range drum.curves {
			if predicted, ok := crestsAt(curve, glides); ok {
				lowest = min(lowest, slices.Min(predicted))
				highest = max(highest, slices.Max(predicted))
			}
		}

		if value, ok := closestSetting(drum, glides, crests); ok {
			counts[slices.Index(settings, value)]++
		}
	}

	fmt.Printf("  crest factors recorded %.2f to %.2f, rendered %.2f to %.2f\n",
		slices.Min(crests), slices.Max(crests), lowest, highest)
	fmt.Printf("  closest NLIN %v: %v drums\n", settings, counts)
}

func reportBound(drums []matched, cents float64) {
	fmt.Printf("\n3. smallest NLIN whose full strike bends by %.1f cents\n", cents)

	bounds := make([]float64, len(drums))
	for at, drum := range drums {
		bounds[at] = drum.bound
		fmt.Printf("  random-%d  %.2f  (bends by %.1f with NLIN at 0)\n", drum.seed, drum.bound, drum.still)
	}

	fmt.Printf("  10 %%, 50 %%, 90 %% of drums: %.2f, %.2f, %.2f\n",
		quantile(bounds, 0.1), quantile(bounds, 0.5), quantile(bounds, 0.9))
}

func within(estimate, truth float64) bool {
	return estimate <= 1.5*truth && estimate >= truth/1.5
}

func mean(values []float64) float64 {
	sum := 0.0
	for _, value := range values {
		sum += value
	}

	return sum / float64(len(values))
}

// quantile is the nearest-rank one, so it is always a value that was measured.
func quantile(values []float64, share float64) float64 {
	if len(values) == 0 {
		return math.NaN()
	}

	sorted := slices.Sorted(slices.Values(values))

	return sorted[int(math.Round(share*float64(len(sorted)-1)))]
}
