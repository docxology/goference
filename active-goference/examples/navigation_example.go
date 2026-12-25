//go:build ignore

// Standalone example: run with `go run examples/navigation_example.go`.
package main

import (
	"context"
	"fmt"
	"math/rand/v2"
	"os"
	"time"

	"active-goference/pkg/belief"
	"active-goference/pkg/core"
	"active-goference/pkg/inference"
	"active-goference/pkg/planning"
	"active-goference/pkg/utils"
)

func main() {
	logger, err := utils.NewLogger()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer func() { _ = logger.Close() }()
	output := utils.Output

	logger.Info("🧭 Running Navigation Active Inference Example")
	logger.Info("This demonstrates goal-directed navigation behavior")

	// Create a navigation POMDP with 4 states representing positions (active inference doesn't use discount factors)
	pomdp := core.NewPOMDP(
		[]string{"position_1", "position_2", "position_3", "goal"},
		[]string{"move_forward", "move_backward", "stay"},
		[]string{"clear", "obstructed", "goal_visible"},
	)

	// Setup navigation scenario
	setupNavigationTransitions(pomdp)
	setupNavigationObservations(pomdp)
	setupNavigationRewards(pomdp)

	// Save configuration
	if err := output.SavePOMDPVisualization(pomdp, "navigation_config"); err != nil {
		logger.Error("Failed to save POMDP config:", err)
	}

	// Create agent with longer planning horizon for navigation
	beliefUpdater := belief.NewBeliefUpdater()
	inferenceEngine := inference.NewInferenceEngine(1e-8, 200)
	policyPlanner := planning.NewPolicyPlanner(8, 0.8, inferenceEngine) // Longer horizon, lower temperature
	agent := core.NewActiveInferenceAgent(pomdp, beliefUpdater, inferenceEngine, policyPlanner)

	// Initialize belief - start at position 1 with uncertainty
	currentBelief := core.Belief{0.7, 0.2, 0.05, 0.05} // Mostly at position 1
	logger.Info("Initial belief state (starting at position 1):")
	logger.Info(utils.VisualizeBelief(currentBelief, pomdp.States))

	// Save initial visualization
	if err := output.SaveBeliefVisualization(currentBelief, pomdp.States, "navigation_initial_belief"); err != nil {
		logger.Error("Failed to save initial belief:", err)
	}

	// Run navigation simulation
	logger.Info("Running navigation active inference simulation...")
	steps := 15
	trueState := 0 // position_1
	goalIndex := 3 // goal
	previousAction := "stay"
	goalReached := false

	for step := 0; step < steps; step++ {
		logger.Info(fmt.Sprintf("🔄 Navigation Step %d/%d", step+1, steps))

		// Generate an observation from the true state and previous action
		observation := sampleObservation(pomdp, trueState, previousAction)

		// Act with timing
		start := time.Now()
		action, newBelief, policy := agent.ActWithAction(context.Background(), currentBelief, observation, previousAction)
		logger.Timing(fmt.Sprintf("Navigation step %d", step+1), start)

		// Advance the simulated hidden state with the selected action
		trueState = sampleTransition(pomdp, trueState, action)
		previousAction = action
		currentBelief = newBelief

		// Log detailed results
		logger.Info(fmt.Sprintf("📍 Current Position: %s", pomdp.States[trueState]))
		logger.Info(fmt.Sprintf("👁️  Observation: %s", observation))
		logger.Info(fmt.Sprintf("🎯 Action Selected: %s", action))
		logger.Info("🧠 Updated Belief State:")
		logger.Info(utils.VisualizeBelief(newBelief, pomdp.States))

		// Compute and display free energies
		vfe := inferenceEngine.ComputeVariationalFreeEnergy(pomdp, newBelief, policy)
		efe := inferenceEngine.ComputeExpectedFreeEnergy(pomdp, newBelief, policy)
		logger.Info(utils.VisualizeFreeEnergy(vfe, efe))

		// Save detailed trace
		if err := output.SaveDetailedTrace(pomdp, newBelief, policy, vfe, efe, step+1, fmt.Sprintf("nav_step_%d", step+1)); err != nil {
			logger.Error("Failed to save step trace:", err)
		}

		// Save step visualization
		if err := output.SaveBeliefVisualization(newBelief, pomdp.States, fmt.Sprintf("nav_belief_step_%d", step+1)); err != nil {
			logger.Error("Failed to save step belief:", err)
		}

		// Check if goal reached
		if trueState == goalIndex || newBelief[3] > 0.8 {
			goalReached = true
			logger.Info("🎉 Goal reached! Active inference successfully navigated to the target.")
			break
		}
	}

	// Generate comprehensive visualizations
	finalPolicy := policyPlanner.PlanPolicy(pomdp, currentBelief)
	if err := output.SavePolicyVisualization(finalPolicy, pomdp, "navigation_final_policy"); err != nil {
		logger.Error("Failed to save policy:", err)
	}

	if err := output.SaveBeliefVisualization(currentBelief, pomdp.States, "navigation_final_belief"); err != nil {
		logger.Error("Failed to save final belief:", err)
	}

	// Save navigation summary
	navigationSummary := fmt.Sprintf("Navigation Summary:\n"+
		"Starting Position: position_1\n"+
		"Goal Position: goal\n"+
		"Final Position: %s\n"+
		"Goal Reached: %t\n"+
		"Active Inference demonstrated goal-directed behavior through free energy minimization",
		pomdp.States[trueState],
		goalReached)

	if err := output.SaveTextToFile(navigationSummary, "navigation_summary", "reports"); err != nil {
		logger.Error("Failed to save navigation summary:", err)
	}

	logger.Info("✅ Navigation example completed successfully!")
	logger.Info("📁 Navigation traces and visualizations saved to organized output directories")
}

func setupNavigationTransitions(pomdp *core.POMDP) {
	// Forward movement transitions
	pomdp.AddTransition("position_1", "move_forward", "position_2", 0.9)
	pomdp.AddTransition("position_1", "move_forward", "position_1", 0.1)
	pomdp.AddTransition("position_1", "move_backward", "position_1", 1.0)
	pomdp.AddTransition("position_1", "stay", "position_1", 1.0)

	pomdp.AddTransition("position_2", "move_forward", "position_3", 0.8)
	pomdp.AddTransition("position_2", "move_forward", "position_2", 0.2)
	pomdp.AddTransition("position_2", "stay", "position_2", 1.0)
	pomdp.AddTransition("position_2", "move_backward", "position_1", 0.9)
	pomdp.AddTransition("position_2", "move_backward", "position_2", 0.1)

	pomdp.AddTransition("position_3", "move_forward", "goal", 0.7)
	pomdp.AddTransition("position_3", "move_forward", "position_3", 0.3)
	pomdp.AddTransition("position_3", "stay", "position_3", 1.0)
	pomdp.AddTransition("position_3", "move_backward", "position_2", 0.8)
	pomdp.AddTransition("position_3", "move_backward", "position_3", 0.2)

	pomdp.AddTransition("goal", "stay", "goal", 1.0)
	pomdp.AddTransition("goal", "move_forward", "goal", 1.0)
	pomdp.AddTransition("goal", "move_backward", "position_3", 0.1)
	pomdp.AddTransition("goal", "move_backward", "goal", 0.9)
}

func setupNavigationObservations(pomdp *core.POMDP) {
	// Clear view in early positions
	pomdp.AddObservationProb("position_1", "move_forward", "clear", 0.9)
	pomdp.AddObservationProb("position_1", "move_forward", "obstructed", 0.1)
	pomdp.AddObservationProb("position_1", "move_backward", "clear", 0.9)
	pomdp.AddObservationProb("position_1", "move_backward", "obstructed", 0.1)
	pomdp.AddObservationProb("position_1", "stay", "clear", 0.95)
	pomdp.AddObservationProb("position_1", "stay", "obstructed", 0.05)

	// Some uncertainty in middle positions
	pomdp.AddObservationProb("position_2", "move_forward", "clear", 0.3)
	pomdp.AddObservationProb("position_2", "move_forward", "obstructed", 0.7)
	pomdp.AddObservationProb("position_2", "move_backward", "clear", 0.3)
	pomdp.AddObservationProb("position_2", "move_backward", "obstructed", 0.7)
	pomdp.AddObservationProb("position_2", "stay", "clear", 0.3)
	pomdp.AddObservationProb("position_2", "stay", "obstructed", 0.7)

	// Goal becomes visible as we approach
	pomdp.AddObservationProb("position_3", "move_forward", "goal_visible", 0.6)
	pomdp.AddObservationProb("position_3", "move_forward", "clear", 0.4)
	pomdp.AddObservationProb("position_3", "move_backward", "goal_visible", 0.4)
	pomdp.AddObservationProb("position_3", "move_backward", "clear", 0.6)
	pomdp.AddObservationProb("position_3", "stay", "goal_visible", 0.8)
	pomdp.AddObservationProb("position_3", "stay", "clear", 0.2)

	// Goal is clearly visible when reached
	pomdp.AddObservationProb("goal", "move_forward", "goal_visible", 1.0)
	pomdp.AddObservationProb("goal", "stay", "goal_visible", 1.0)
	pomdp.AddObservationProb("goal", "move_backward", "goal_visible", 1.0)
}

func setupNavigationRewards(pomdp *core.POMDP) {
	// Small cost for movement, reward for progress
	pomdp.AddReward("position_1", "move_forward", 0.1)
	pomdp.AddReward("position_1", "stay", 0.0)
	pomdp.AddReward("position_2", "move_forward", 0.2)
	pomdp.AddReward("position_2", "move_backward", -0.1)
	pomdp.AddReward("position_2", "stay", 0.0)
	pomdp.AddReward("position_3", "move_forward", 0.5)
	pomdp.AddReward("position_3", "move_backward", -0.2)
	pomdp.AddReward("position_3", "stay", 0.0)
	pomdp.AddReward("goal", "stay", 10.0) // High reward for reaching goal
}

func sampleObservation(pomdp *core.POMDP, stateIndex int, action string) string {
	row := pomdp.ObservationsProb[pomdp.States[stateIndex]][action]
	if len(row) == 0 {
		return pomdp.Observations[0]
	}

	r := rand.Float64()
	cumulative := 0.0
	last := pomdp.Observations[0]
	for _, observation := range pomdp.Observations {
		prob, ok := row[observation]
		if !ok || prob <= 0 {
			continue
		}
		last = observation
		cumulative += prob
		if r < cumulative {
			return observation
		}
	}
	return last
}

func sampleTransition(pomdp *core.POMDP, stateIndex int, action string) int {
	row := pomdp.Transitions[pomdp.States[stateIndex]][action]
	last := stateIndex
	cumulative := 0.0
	r := rand.Float64()
	for index, nextState := range pomdp.States {
		prob, ok := row[nextState]
		if !ok || prob <= 0 {
			continue
		}
		last = index
		cumulative += prob
		if r < cumulative {
			return index
		}
	}
	return last
}
