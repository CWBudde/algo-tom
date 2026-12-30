// Command glide-curve reads how far the fundamental of each take falls after the
// strike, and with -study asks what that says about the tension nonlinearity. It
// is the measurement of docs/physical-objective-validation.md, Results 17 and 23.
//
//	go run ./scripts/glide-curve [-study] reference/tt08x08/lp/hd/v*.wav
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
	flag.Parse()

	if err := run(flag.Args(), *study); err != nil {
		fmt.Fprintf(os.Stderr, "glide-curve: %v\n", err)
		os.Exit(1)
	}
}

func run(paths []string, study bool) error {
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

	if !study || len(paths) == 0 {
		return nil
	}

	return report(glides, crests, mean(lates), mean(falls))
}

func report(glides, crests []float64, lateHz, fallDB float64) error {
	drums, dropped := matchAll(lateHz, fallDB)

	fmt.Printf("\ntarget %.2f Hz, %.1f dB: %d drums matched, %d dropped\n", lateHz, fallDB, len(drums), len(dropped))

	for _, reason := range dropped {
		fmt.Printf("  %v\n", reason)
	}

	if err := reportReach(drums, slices.Max(glides)); err != nil {
		return err
	}

	reportProduct(drums)
	reportControl(drums, glides)
	reportRecording(drums, glides, crests)

	return reportBound(drums, slices.Max(glides))
}

func reportReach(drums []matched, cents float64) error {
	fmt.Printf("\n0. bend of a full strike in cents, early window / 0.02-0.05 s; the recordings reach %.1f\n", cents)

	for _, scale := range []float64{1, 2, 4, 8, 16, 32} {
		var early, attack []float64

		reached := 0

		for _, drum := range drums {
			first, second, err := reachOf(drum.bank, scale)
			if err != nil {
				return err
			}

			early, attack = append(early, first), append(attack, second)

			if first >= cents {
				reached++
			}
		}

		fmt.Printf("  NLIN %3.0f: median %5.1f / %5.1f, largest %5.1f / %5.1f, %d of %d reach it\n", 2*scale,
			quantile(early, 0.5), quantile(attack, 0.5), slices.Max(early), slices.Max(attack), reached, len(drums))
	}

	return nil
}

func reportProduct(drums []matched) {
	fmt.Printf("\n1. NLIN x velocity^2 for %d cents, at NLIN %v\n", productCents, settings)

	var ratios []float64

	for _, drum := range drums {
		var products []float64

		fmt.Printf("  random-%d", drum.seed)

		for at, curve := range drum.curves {
			velocity, ok := velocityFor(curve, productCents)
			if !ok {
				fmt.Print("      -")
				continue
			}

			products = append(products, settings[at]*velocity*velocity)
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

	for at, truth := range settings {
		if truth != 0.5 && truth != 1 {
			continue
		}

		for target, drum := range drums {
			crests, ok := crestsAt(drum.curves[at], glides)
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

func reportBound(drums []matched, cents float64) error {
	fmt.Printf("\n3. smallest NLIN whose full strike bends by %.1f cents\n", cents)

	var bounds []float64

	for _, drum := range drums {
		value, ok, err := smallestSetting(drum.bank, cents)
		if err != nil {
			return err
		}

		if !ok {
			value = math.Inf(1)
		}

		bounds = append(bounds, value)
		fmt.Printf("  random-%d  %.2f\n", drum.seed, value)
	}

	fmt.Printf("  10 %%, 50 %%, 90 %% of drums: %.2f, %.2f, %.2f\n",
		quantile(bounds, 0.1), quantile(bounds, 0.5), quantile(bounds, 0.9))

	return nil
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
