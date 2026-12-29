// Package demo shares the hidden-state update and reports of the standalone simulations.
package demo

import (
	"fmt"
	"math/rand/v2"

	"active-goference/pkg/core"
	"active-goference/pkg/planning"
)

// Advance samples the next hidden state and predicts the next prior under the
// same action. The posterior and its policy still describe the observed step.
func Advance(model *core.POMDP, planner *planning.PolicyPlannerImpl, state int, posterior core.Belief, action string) (int, core.Belief) {
	prior := planner.PredictNextBelief(model, posterior, action)
	row := model.Transitions[model.States[state]][action]
	next, cumulative, draw := state, 0.0, rand.Float64()
	for index, label := range model.States {
		probability := row[label]
		if probability <= 0 {
			continue
		}
		next = index
		cumulative += probability
		if draw < cumulative {
			break
		}
	}
	return next, prior
}

// NavigationSummary reports arrival from the simulated position alone.
func NavigationSummary(states []string, final, goal int) string {
	return fmt.Sprintf("Navigation Summary:\nStarting Position: %s\nGoal Position: %s\nFinal Position: %s\nGoal Reached: %t\n",
		states[0], states[goal], states[final], final == goal)
}

// ExplorationSummary counts distinct visited states including the initial state.
func ExplorationSummary(states []string, final, visited int) string {
	return fmt.Sprintf("Exploration Summary:\nStarting State: %s\nStates Visited: %d/%d\nFinal Position: %s\n",
		states[0], visited, len(states), states[final])
}
