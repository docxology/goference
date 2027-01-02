package main

import (
	"errors"
	"flag"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"active-goference/pkg/core"
)

func TestCLIReportsIncompleteOutputs(t *testing.T) {
	const childEnv = "GOFERENCE_TEST_INCOMPLETE_OUTPUTS"
	if os.Getenv(childEnv) == "1" {
		flag.CommandLine = flag.NewFlagSet("goference", flag.ExitOnError)
		os.Args = []string{"goference", "-steps", "0"}
		main()
		return
	}

	workDir := t.TempDir()
	outputDir := filepath.Join(workDir, "output")
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outputDir, "visualizations"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(executable, "-test.run=^TestCLIReportsIncompleteOutputs$")
	cmd.Dir = workDir
	cmd.Env = append(cmd.Environ(), childEnv+"=1")
	output, err := cmd.CombinedOutput()
	var exitError *exec.ExitError
	if !errors.As(err, &exitError) || exitError.ExitCode() != 1 {
		t.Fatalf("wanted exit code 1, got %v:\n%s", err, output)
	}
	if !strings.Contains(string(output), "Simulation completed with incomplete outputs.") ||
		strings.Contains(string(output), "All outputs saved") {
		t.Fatalf("wrong output status message:\n%s", output)
	}
	reports, err := filepath.Glob(filepath.Join(outputDir, "reports", "comprehensive_report_*.txt"))
	if err != nil || len(reports) != 1 {
		t.Fatalf("wanted one report after a visualization failure, got %v, %v", reports, err)
	}
}

func TestCLIRejectsPositionalArguments(t *testing.T) {
	const childEnv = "GOFERENCE_TEST_POSITIONAL_ARGUMENTS"
	if os.Getenv(childEnv) == "1" {
		flag.CommandLine = flag.NewFlagSet("goference", flag.ExitOnError)
		os.Args = []string{"goference", "basic", "-steps", "1", "-session", "probe"}
		main()
		return
	}

	workDir := t.TempDir()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(executable, "-test.run=^TestCLIRejectsPositionalArguments$")
	cmd.Dir = workDir
	cmd.Env = append(cmd.Environ(), childEnv+"=1")
	output, err := cmd.CombinedOutput()
	var exitError *exec.ExitError
	if !errors.As(err, &exitError) || exitError.ExitCode() != 2 {
		t.Fatalf("wanted exit code 2, got %v:\n%s", err, output)
	}
	if !strings.Contains(string(output), "unexpected positional arguments") {
		t.Fatalf("missing argument error:\n%s", output)
	}
	if _, err := os.Stat(filepath.Join(workDir, "output")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("wanted no output directory, got %v", err)
	}
}

func TestConfiguredPOMDPRenamesBuiltInSpaces(t *testing.T) {
	cases := []struct {
		name            string
		firstTransition float64
	}{
		{"basic", 0.3},
		{"navigation", 0.9},
		{"exploration", 0.8},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			defaults, err := configuredPOMDP(tc.name, "s1,s2", "a1,a2", "o1,o2")
			if err != nil {
				t.Fatal(err)
			}
			renamed, err := configuredPOMDP(tc.name, " left , right ", " move , wait ", " clear , cloudy ")
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(renamed.States, []string{"left", "right"}) ||
				!slices.Equal(renamed.Actions, []string{"move", "wait"}) ||
				!slices.Equal(renamed.Observations, []string{"clear", "cloudy"}) {
				t.Fatalf("configured spaces: %v, %v, %v", renamed.States, renamed.Actions, renamed.Observations)
			}
			if actual := renamed.Transitions["left"]["move"]["right"]; actual != tc.firstTransition {
				t.Errorf("first transition = %v, want %v", actual, tc.firstTransition)
			}

			for si, state := range defaults.States {
				alias := renamed.States[si]
				for ai, action := range defaults.Actions {
					aliasAction := renamed.Actions[ai]
					oldTransition := defaults.Transitions[state][action]
					newTransition := renamed.Transitions[alias][aliasAction]
					if len(oldTransition) == 0 || len(oldTransition) != len(newTransition) {
						t.Errorf("incomplete transition row for %s / %s", alias, aliasAction)
					}
					for di, dest := range defaults.States {
						p, hasP := oldTransition[dest]
						q, hasQ := newTransition[renamed.States[di]]
						if p != q || hasP != hasQ {
							t.Errorf("changed transition to %s for %s / %s", dest, alias, aliasAction)
						}
					}
					oldObs := defaults.ObservationsProb[state][action]
					newObs := renamed.ObservationsProb[alias][aliasAction]
					if len(oldObs) == 0 || len(oldObs) != len(newObs) {
						t.Errorf("incomplete observation row for %s / %s", alias, aliasAction)
					}
					for oi, obs := range defaults.Observations {
						p, hasP := oldObs[obs]
						q, hasQ := newObs[renamed.Observations[oi]]
						if p != q || hasP != hasQ {
							t.Errorf("changed observation %s for %s / %s", obs, alias, aliasAction)
						}
					}
					p, hasP := defaults.Rewards[state][action]
					q, hasQ := renamed.Rewards[alias][aliasAction]
					if !hasP || !hasQ || p != q {
						t.Errorf("changed reward for %s / %s", alias, aliasAction)
					}
				}
			}
		})
	}
}

func TestConfiguredBasicThreeStatePOMDP(t *testing.T) {
	model, err := configuredPOMDP("basic", "left,right,centre", "move,wait", "clear,cloudy")
	if err != nil {
		t.Fatal(err)
	}
	states := []string{"left", "right", "centre"}
	actions := []string{"move", "wait"}
	observations := []string{"clear", "cloudy"}
	if !slices.Equal(model.States, states) || !slices.Equal(model.Actions, actions) ||
		!slices.Equal(model.Observations, observations) {
		t.Fatalf("configured spaces: %v, %v, %v", model.States, model.Actions, model.Observations)
	}
	assertDistribution := func(row map[string]float64, labels []string) {
		t.Helper()
		if len(row) != len(labels) {
			t.Fatalf("incomplete row %v for %v", row, labels)
		}
		var total float64
		for _, label := range labels {
			value, exists := row[label]
			if !exists || !(value >= 0 && value <= 1) {
				t.Fatalf("invalid probability for %s in %v", label, row)
			}
			total += value
		}
		if math.Abs(total-1) > 1e-12 {
			t.Fatalf("probabilities sum to %v in %v", total, row)
		}
	}
	for _, state := range states {
		for _, action := range actions {
			t.Run(state+"/"+action, func(t *testing.T) {
				assertDistribution(model.Transitions[state][action], states)
				assertDistribution(model.ObservationsProb[state][action], observations)
				if _, exists := model.Rewards[state][action]; !exists {
					t.Error("missing reward")
				}
			})
		}
	}
	if model.Transitions["left"]["move"]["centre"] <= 0 ||
		model.Transitions["centre"]["wait"]["right"] <= 0 {
		t.Error("centre must be reachable and able to transition to another state")
	}
}

func TestConfiguredPOMDPRejectsIncompatibleInput(t *testing.T) {
	cases := []struct {
		name, example, states, actions, observations, want string
	}{
		{"unknown scenario", "missing", "s1,s2", "a1,a2", "o1,o2", "unknown example"},
		{"unsupported basic state count", "basic", "left,right,centre,other", "a1,a2", "o1,o2", "requires 2 or 3 states"},
		{"navigation third state", "navigation", "left,right,centre", "a1,a2", "o1,o2", "requires 2 states"},
		{"exploration third state", "exploration", "left,right,centre", "a1,a2", "o1,o2", "requires 2 states"},
		{"action count", "basic", "s1,s2", "a1", "o1,o2", "2 actions"},
		{"observation count", "basic", "s1,s2", "a1,a2", "o1", "2 observations"},
		{"empty field", "basic", "s1,s2", "a1,a2", "o1, ", "-observations contains an empty label"},
		{"duplicate after trimming", "basic", "s1, s1", "a1,a2", "o1,o2", "-states repeats label"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			model, err := configuredPOMDP(tc.example, tc.states, tc.actions, tc.observations)
			if model != nil || err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got model %v, error %v; want nil model and error containing %q", model, err, tc.want)
			}
		})
	}
}

func TestSimulatedObservationUsesConfiguredFirstAction(t *testing.T) {
	model := core.NewPOMDP([]string{"left", "right"}, []string{"move", "wait"}, []string{"fallback", "found"})
	if err := model.AddObservationProb("left", "move", "found", 1); err != nil {
		t.Fatal(err)
	}
	if got := simulateObservation(model, core.Belief{1, 0}, "move"); got != "found" {
		t.Fatalf("got observation %q, want found", got)
	}
}

func TestSimulatedObservationWeightsStatesAndUsesAppliedAction(t *testing.T) {
	model, err := configuredPOMDP("basic", "left,right", "move,wait", "z,a")
	if err != nil {
		t.Fatal(err)
	}
	prior := core.Belief{0.5, 0.5}
	if got := simulateObservation(model, prior, "move"); got != "z" {
		t.Fatalf("move observation = %q, want z", got)
	}
	if got := simulateObservation(model, prior, "wait"); got != "a" {
		t.Fatalf("wait observation = %q, want a", got)
	}
	// The most likely state alone favours z, but the weighted distribution favours a.
	model.ObservationsProb["left"]["move"] = map[string]float64{"z": 0.6, "a": 0.4}
	model.ObservationsProb["right"]["move"] = map[string]float64{"z": 0, "a": 1}
	if got := simulateObservation(model, core.Belief{0.6, 0.4}, "move"); got != "a" {
		t.Fatalf("weighted observation = %q, want a", got)
	}
	model.ObservationsProb["left"]["move"] = map[string]float64{"a": 0, "z": 1}
	if got := simulateObservation(model, prior, "move"); got != "z" {
		t.Fatalf("tie selected %q, want first configured label z", got)
	}
}
