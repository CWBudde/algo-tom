// Command glide-curve reads how far the fundamental of each take falls after the
// strike. It is the measurement of docs/physical-objective-validation.md,
// Results 17 and 23.
//
//	go run ./scripts/glide-curve reference/tt08x08/lp/hd/v*.wav
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/cwbudde/algo-tom/physical/match"
)

func main() {
	for _, path := range os.Args[1:] {
		take, err := match.LoadReference(path, match.ChannelMono)
		if err != nil {
			fail(path, err)
		}

		read, err := readGlide(take.Samples, take.SampleRateHz)
		if err != nil {
			fail(path, err)
		}

		fmt.Printf("%s  %.2f -> %.2f Hz  %+.1f cents\n", filepath.Base(path), read.EarlyHz, read.LateHz, read.Cents)
	}
}

func fail(path string, err error) {
	fmt.Fprintf(os.Stderr, "glide-curve: %s: %v\n", path, err)
	os.Exit(1)
}
