package planning

import (
	"math"
	"testing"
)

func TestSoftmaxProbabilitiesValid(t *testing.T) {
	probabilities, err := softmaxProbabilities(map[string]float64{
		"a1": 1,
		"a2": 2,
	}, 1.0)
	if err != nil {
		t.Fatal(err)
	}

	total := 0.0
	for action, probability := range probabilities {
		if math.IsNaN(probability) || math.IsInf(probability, 0) {
			t.Fatalf("probability for %q is not finite: %v", action, probability)
		}
		total += probability
	}
	if math.Abs(total-1) > 1e-12 {
		t.Fatalf("probabilities sum to %v, want 1", total)
	}
	if probabilities["a2"] <= probabilities["a1"] {
		t.Fatalf("higher score action should have higher probability: %v", probabilities)
	}
}

func TestSoftmaxProbabilitiesLargeMagnitudeScores(t *testing.T) {
	probabilities, err := softmaxProbabilities(map[string]float64{
		"low":  -1e300,
		"high": 1e300,
	}, 1.0)
	if err != nil {
		t.Fatal(err)
	}

	if probabilities["high"] != 1 || probabilities["low"] != 0 {
		t.Fatalf("unexpected probabilities for extreme scores: %v", probabilities)
	}
}

func TestSoftmaxProbabilitiesRejectsInvalidInputs(t *testing.T) {
	cases := []struct {
		name   string
		scores map[string]float64
		temp   float64
	}{
		{name: "zero temperature", scores: map[string]float64{"a1": 1}, temp: 0},
		{name: "negative temperature", scores: map[string]float64{"a1": 1}, temp: -1},
		{name: "NaN temperature", scores: map[string]float64{"a1": 1}, temp: math.NaN()},
		{name: "infinite temperature", scores: map[string]float64{"a1": 1}, temp: math.Inf(1)},
		{name: "NaN score", scores: map[string]float64{"a1": math.NaN()}, temp: 1},
		{name: "infinite score", scores: map[string]float64{"a1": math.Inf(1)}, temp: 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := softmaxProbabilities(tc.scores, tc.temp); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}
