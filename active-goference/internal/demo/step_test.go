package demo

import (
	"slices"
	"strings"
	"testing"

	"active-goference/pkg/belief"
	"active-goference/pkg/core"
	"active-goference/pkg/inference"
	"active-goference/pkg/planning"
)

func TestAdvancePredictsPriorBeforeTheNextObservation(t *testing.T) {
	model := core.NewPOMDP([]string{"start", "goal"}, []string{"stay", "swap"}, []string{"seen"})
	for i, state := range model.States {
		if err := model.AddTransition(state, "stay", state, 1); err != nil {
			t.Fatal(err)
		}
		if err := model.AddTransition(state, "swap", model.States[1-i], 1); err != nil {
			t.Fatal(err)
		}
		if err := model.AddObservationProb(state, "swap", "seen", 1); err != nil {
			t.Fatal(err)
		}
	}
	planner := planning.NewPolicyPlanner(1, 1, inference.NewInferenceEngine(1e-6, 100))
	posterior := core.Belief{0.75, 0.25}
	state, prior := Advance(model, planner, 0, posterior, "swap")
	updated := belief.NewBeliefUpdater().UpdateBelief(prior, "seen", "swap", model)
	if state != 1 || !slices.Equal(updated, core.Belief{0.25, 0.75}) {
		t.Fatalf("state = %d, belief after uninformative observation = %v", state, updated)
	}
	if !slices.Equal(posterior, core.Belief{0.75, 0.25}) {
		t.Fatalf("previous posterior was mutated: %v", posterior)
	}
}

func TestReportsUseSimulatedOutcomes(t *testing.T) {
	states := []string{"start", "goal"}
	miss := NavigationSummary(states, 0, 1)
	if !strings.Contains(miss, "Goal Reached: false") || strings.Contains(miss, "goal-directed") {
		t.Fatalf("unexpected missed-goal report: %s", miss)
	}
	if hit := NavigationSummary(states, 1, 1); !strings.Contains(hit, "Goal Reached: true") {
		t.Fatalf("unexpected arrival report: %s", hit)
	}
	report := ExplorationSummary(states, 0, 1)
	if report != "Exploration Summary:\nStarting State: start\nStates Visited: 1/2\nFinal Position: start\n" {
		t.Fatalf("unexpected single-state report: %s", report)
	}
}
