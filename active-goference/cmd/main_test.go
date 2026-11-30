package main

import (
	"slices"
	"strings"
	"testing"

	"active-goference/pkg/core"
)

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

func TestConfiguredPOMDPRejectsIncompatibleInput(t *testing.T) {
	cases := []struct {
		name, example, states, actions, observations, want string
	}{
		{"unknown scenario", "missing", "s1,s2", "a1,a2", "o1,o2", "unknown example"},
		{"unconfigured third state", "basic", "left,right,centre", "a1,a2", "o1,o2", "requires 2 states"},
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
	if got := simulateObservation(model, core.Belief{1, 0}); got != "found" {
		t.Fatalf("got observation %q, want found", got)
	}
}
