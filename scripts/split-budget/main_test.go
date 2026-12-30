package main

import (
	"math"
	"testing"
)

// TestExpectedRace checks the closed form against playing every race out.
func TestExpectedRace(t *testing.T) {
	t.Parallel()

	// The leader after the heat is deliberately not the best at the end.
	curves := make([][]float64, 0, 5)
	for _, points := range [][2]float64{{5, 9}, {3, 8}, {9, 1}, {7, 4}, {4, 6}} {
		curve := make([]float64, splits[0].iterations)
		curve[raceHeat-1], curve[raceEnd-1] = points[0], points[1]
		curves = append(curves, curve)
	}

	sum, races := 0.0, 0.0

	for first := range curves {
		for second := first + 1; second < len(curves); second++ {
			for third := second + 1; third < len(curves); third++ {
				leader := curves[first]
				for _, other := range [][]float64{curves[second], curves[third]} {
					if other[raceHeat-1] < leader[raceHeat-1] {
						leader = other
					}
				}

				sum += leader[raceEnd-1]
				races++
			}
		}
	}

	if got, want := expectedRace(curves), sum/races; math.Abs(got-want) > 1e-12 {
		t.Errorf("expected race total %v, playing them all out gives %v", got, want)
	}
}
