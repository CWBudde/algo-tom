package main

import (
	"bytes"
	"math"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/cwbudde/algo-tom/physical"
	"github.com/cwbudde/algo-tom/physical/match"
)

// Every term there is has to be in the table, or its rows do not add up to its total.
func TestTheTermsOfTheTableAddUpToItsTotal(t *testing.T) {
	var terms match.Terms

	fields := reflect.ValueOf(&terms).Elem()
	sum := 0.0

	for index := range fields.NumField() {
		if fields.Type().Field(index).Name != "Total" && fields.Field(index).Kind() == reflect.Float64 {
			fields.Field(index).SetFloat(float64(index + 1))
			sum += float64(index + 1)
		}
	}

	terms.Total = sum

	var mean match.Terms
	addTerms(&mean, terms, 0.5)
	addTerms(&mean, terms, 0.5)

	var out bytes.Buffer
	writeTerms([][]scored{{{terms: mean}}}, []variant{{"the fit", func(*physical.PhysicalDrum) {}}}, &out)

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	columns := strings.Fields(lines[len(lines)-1])[2:]
	shown := make([]float64, len(columns))

	for index, text := range columns {
		value, err := strconv.ParseFloat(text, 64)
		if err != nil {
			t.Fatal(err)
		}

		shown[index] = value
	}

	rest := 0.0
	for _, value := range shown[1:] {
		rest += value
	}

	if math.Abs(shown[0]-sum) > 0.01 || math.Abs(rest-sum) > 0.01 {
		t.Errorf("total %v and terms that add up to %v, want %v for both:\n%s", shown[0], rest, sum, out.String())
	}
}
