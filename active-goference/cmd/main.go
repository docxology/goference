package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"active-goference/pkg/belief"
	"active-goference/pkg/core"
	"active-goference/pkg/inference"
	"active-goference/pkg/planning"
	"active-goference/pkg/utils"
)

func main() {
	// Command-line flags
	// The selected scenario defines the model rows. The flags name its ordered spaces.
	states := flag.String("states", "s1,s2", "Comma-separated list of state labels (the -example scenario defines the model)")
	actions := flag.String("actions", "a1,a2", "Comma-separated list of action labels (the -example scenario defines the model)")
	observations := flag.String("observations", "o1,o2", "Comma-separated list of observation labels (the -example scenario defines the model)")
	// Note: Active inference doesn't use discount factors
	steps := flag.Int("steps", 10, "Number of simulation steps")
	example := flag.String("example", "basic", "Example scenario to run (basic, navigation, exploration)")
	sessionName := flag.String("session", "default", "Session name for organized output")
	flag.Parse()
	if flag.NArg() != 0 {
		fmt.Fprintf(os.Stderr, "unexpected positional arguments: %q\n", flag.Args())
		os.Exit(2)
	}
	if *steps < 0 {
		fmt.Fprintln(os.Stderr, "-steps must be nonnegative")
		os.Exit(2)
	}

	pomdp, err := configuredPOMDP(*example, *states, *actions, *observations)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid scenario configuration: %v\n", err)
		os.Exit(2)
	}

	// Initialize logger and output manager
	logger, err := utils.NewLogger()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	output := utils.Output
	outputFailed := false
	checkOutput := func(message string, err error) {
		if err != nil {
			logger.Error(message, err)
			outputFailed = true
		}
	}

	logger.Info("🚀 Starting Active Goference simulation")
	logger.Info(fmt.Sprintf("Example: %s", *example))
	logger.Info(fmt.Sprintf("Session: %s", *sessionName))

	logger.Info(fmt.Sprintf("Created POMDP with %d states, %d actions, %d observations", len(pomdp.States), len(pomdp.Actions), len(pomdp.Observations)))

	// Save POMDP configuration
	checkOutput("Failed to save POMDP visualization:", output.SavePOMDPVisualization(pomdp, "pomdp_config"))

	// Create components with real implementations
	beliefUpdater := belief.NewBeliefUpdater()
	inferenceEngine := inference.NewInferenceEngine(1e-6, 100)
	policyPlanner := planning.NewPolicyPlanner(5, 1.0, inferenceEngine)

	// Create agent
	agent := core.NewActiveInferenceAgent(pomdp, beliefUpdater, inferenceEngine, policyPlanner)

	// Initialize belief
	currentBelief := core.NewBelief(pomdp.States)
	logger.Info("Initial Belief State:")
	logger.Info(utils.VisualizeBelief(currentBelief, pomdp.States))

	// Save initial belief visualization
	checkOutput("Failed to save initial belief visualization:", output.SaveBeliefVisualization(currentBelief, pomdp.States, "initial_belief"))

	// Simulation loop with comprehensive logging and visualization
	ctx := context.Background()
	var allBeliefs []core.Belief
	var sessionResults = make(map[string]interface{})

	logger.Info("=== Starting Active Inference Simulation ===")
	logger.Info(fmt.Sprintf("Running %d steps with example: %s", *steps, *example))

	action := policyPlanner.SelectBestAction(pomdp, currentBelief)
	for step := 0; step < *steps; step++ {
		logger.Info(fmt.Sprintf("🔄 Step %d/%d", step+1, *steps))

		// Predict and observe under the same action before choosing the next one.
		prior := policyPlanner.PredictNextBelief(pomdp, currentBelief, action)
		observation := simulateObservation(pomdp, prior, action)

		// Act with timing
		start := time.Now()
		nextAction, newBelief, policy := agent.ActWithAction(ctx, prior, observation, action)
		logger.Timing(fmt.Sprintf("Step %d inference", step+1), start)

		// Store belief for heatmap
		allBeliefs = append(allBeliefs, newBelief)

		// Log results with detailed information
		logger.Info(fmt.Sprintf("Action Applied: %s", action))
		logger.Info(fmt.Sprintf("📊 Observation: %s", observation))
		logger.Info(fmt.Sprintf("🎯 Action Selected: %s", nextAction))
		logger.Info("🧠 Updated Belief State:")
		logger.Info(utils.VisualizeBelief(newBelief, pomdp.States))

		// Compute and display free energies
		vfe := inferenceEngine.ComputeVariationalFreeEnergy(pomdp, newBelief, policy)
		efe := inferenceEngine.ComputeExpectedFreeEnergy(pomdp, newBelief, policy)
		logger.Info(utils.VisualizeFreeEnergy(vfe, efe))

		// Save detailed trace for this step
		checkOutput("Failed to save step trace:", output.SaveDetailedTrace(pomdp, newBelief, policy, vfe, efe, step+1, fmt.Sprintf("step_%d", step+1)))

		// Save step visualization
		checkOutput("Failed to save step belief visualization:", output.SaveBeliefVisualization(newBelief, pomdp.States, fmt.Sprintf("belief_step_%d", step+1)))

		// Update current belief
		currentBelief = newBelief
		action = nextAction

		// Brief delay for readability
		time.Sleep(50 * time.Millisecond)
	}

	// Generate comprehensive visualizations
	logger.Info("📈 Generating comprehensive visualizations...")

	// Save belief evolution heatmap
	checkOutput("Failed to save belief heatmap:", output.SaveBeliefHeatmap(allBeliefs, pomdp.States, "belief_evolution"))

	// Save final policy visualization
	finalPolicy := policyPlanner.PlanPolicy(pomdp, currentBelief)
	checkOutput("Failed to save final policy visualization:", output.SavePolicyVisualization(finalPolicy, pomdp, "final_policy"))

	// Save final belief visualization
	checkOutput("Failed to save final belief visualization:", output.SaveBeliefVisualization(currentBelief, pomdp.States, "final_belief"))

	// Compute and save final free energy analysis
	finalVFE := inferenceEngine.ComputeVariationalFreeEnergy(pomdp, currentBelief, finalPolicy)
	finalEFE := inferenceEngine.ComputeExpectedFreeEnergy(pomdp, currentBelief, finalPolicy)
	checkOutput("Failed to save final free energy visualization:", output.SaveFreeEnergyVisualization(finalVFE, finalEFE, "final_free_energy"))

	// Generate session summary
	sessionResults["total_steps"] = *steps
	sessionResults["example_scenario"] = *example
	sessionResults["final_belief"] = currentBelief
	sessionResults["final_vfe"] = finalVFE
	sessionResults["final_efe"] = finalEFE
	sessionResults["total_free_energy"] = finalVFE + finalEFE

	checkOutput("Failed to create comprehensive report:", output.CreateComprehensiveReport(*sessionName, sessionResults))

	if outputFailed {
		logger.Error("Simulation completed with incomplete outputs.")
	} else {
		logger.Info("✅ Simulation completed successfully!")
		logger.Info("📁 All outputs saved to organized directories:")
		logger.Info("   📊 Logs: output/logs/")
		logger.Info("   🖼️  Visualizations: output/visualizations/")
		logger.Info("   📋 Reports: output/reports/")
		logger.Info("   🔍 Traces: output/traces/")
		logger.Info("   📈 Benchmarks: output/benchmarks/")
	}

	// Close logger
	if err := logger.Close(); err != nil {
		fmt.Printf("Warning: failed to close logger: %v\n", err)
	}
	if outputFailed {
		os.Exit(1)
	}
}

// Helper functions

func parseList(flagName, value string) ([]string, error) {
	labels := strings.Split(value, ",")
	seen := make(map[string]bool, len(labels))
	for i, label := range labels {
		label = strings.TrimSpace(label)
		if label == "" {
			return nil, fmt.Errorf("-%s contains an empty label", flagName)
		}
		if seen[label] {
			return nil, fmt.Errorf("-%s repeats label %q", flagName, label)
		}
		labels[i] = label
		seen[label] = true
	}
	return labels, nil
}

func configuredPOMDP(example, states, actions, observations string) (*core.POMDP, error) {
	stateLabels, err := parseList("states", states)
	if err != nil {
		return nil, err
	}
	actionLabels, err := parseList("actions", actions)
	if err != nil {
		return nil, err
	}
	observationLabels, err := parseList("observations", observations)
	if err != nil {
		return nil, err
	}

	pomdp := core.NewPOMDP(stateLabels, actionLabels, observationLabels)
	if err := setupPOMDPByExample(pomdp, example); err != nil {
		return nil, err
	}
	return pomdp, nil
}

// setupPOMDPByExample populates every model row for the selected scenario.
func setupPOMDPByExample(pomdp *core.POMDP, example string) error {
	states, actions, observations := len(pomdp.States), len(pomdp.Actions), len(pomdp.Observations)
	threeStateBasic := example == "basic" && states == 3
	if (states != 2 && !threeStateBasic) || actions != 2 || observations != 2 {
		allowedStates := "2"
		if example == "basic" {
			allowedStates = "2 or 3"
		}
		return fmt.Errorf("%s requires %s states, 2 actions, and 2 observations (got %d, %d, %d)",
			example, allowedStates, states, actions, observations)
	}
	if threeStateBasic {
		return setupBasicThreeStatePOMDP(pomdp)
	}
	switch example {
	case "basic":
		return setupBasicPOMDP(pomdp)
	case "navigation":
		return setupNavigationPOMDP(pomdp)
	case "exploration":
		return setupExplorationPOMDP(pomdp)
	default:
		return fmt.Errorf("unknown example %q", example)
	}
}

// setupBasicPOMDP sets up a simple 2-state POMDP for basic active inference
func setupBasicPOMDP(pomdp *core.POMDP) error {
	s1, s2 := pomdp.States[0], pomdp.States[1]
	a1, a2 := pomdp.Actions[0], pomdp.Actions[1]
	o1, o2 := pomdp.Observations[0], pomdp.Observations[1]
	return errors.Join(
		// Add transitions
		pomdp.AddTransition(s1, a1, s1, 0.7),
		pomdp.AddTransition(s1, a1, s2, 0.3),
		pomdp.AddTransition(s1, a2, s2, 0.8),
		pomdp.AddTransition(s1, a2, s1, 0.2),
		pomdp.AddTransition(s2, a1, s2, 0.9),
		pomdp.AddTransition(s2, a1, s1, 0.1),
		pomdp.AddTransition(s2, a2, s1, 0.6),
		pomdp.AddTransition(s2, a2, s2, 0.4),

		// Add observation probabilities
		pomdp.AddObservationProb(s1, a1, o1, 0.8),
		pomdp.AddObservationProb(s1, a1, o2, 0.2),
		pomdp.AddObservationProb(s1, a2, o1, 0.3),
		pomdp.AddObservationProb(s1, a2, o2, 0.7),
		pomdp.AddObservationProb(s2, a1, o1, 0.9),
		pomdp.AddObservationProb(s2, a1, o2, 0.1),
		pomdp.AddObservationProb(s2, a2, o1, 0.4),
		pomdp.AddObservationProb(s2, a2, o2, 0.6),

		// Add rewards
		pomdp.AddReward(s1, a1, 1.0),
		pomdp.AddReward(s1, a2, 0.5),
		pomdp.AddReward(s2, a1, 2.0),
		pomdp.AddReward(s2, a2, 1.5),
	)
}

// setupBasicThreeStatePOMDP adds a reachable third state to the basic scenario.
// Each state and action has a complete transition, observation, and reward row.
func setupBasicThreeStatePOMDP(pomdp *core.POMDP) error {
	s1, s2, s3 := pomdp.States[0], pomdp.States[1], pomdp.States[2]
	a1, a2 := pomdp.Actions[0], pomdp.Actions[1]
	o1, o2 := pomdp.Observations[0], pomdp.Observations[1]
	return errors.Join(
		pomdp.AddTransition(s1, a1, s1, 0.6),
		pomdp.AddTransition(s1, a1, s2, 0.3),
		pomdp.AddTransition(s1, a1, s3, 0.1),
		pomdp.AddTransition(s1, a2, s1, 0.1),
		pomdp.AddTransition(s1, a2, s2, 0.7),
		pomdp.AddTransition(s1, a2, s3, 0.2),
		pomdp.AddTransition(s2, a1, s1, 0.1),
		pomdp.AddTransition(s2, a1, s2, 0.8),
		pomdp.AddTransition(s2, a1, s3, 0.1),
		pomdp.AddTransition(s2, a2, s1, 0.5),
		pomdp.AddTransition(s2, a2, s2, 0.3),
		pomdp.AddTransition(s2, a2, s3, 0.2),
		pomdp.AddTransition(s3, a1, s1, 0.2),
		pomdp.AddTransition(s3, a1, s2, 0.2),
		pomdp.AddTransition(s3, a1, s3, 0.6),
		pomdp.AddTransition(s3, a2, s1, 0.4),
		pomdp.AddTransition(s3, a2, s2, 0.4),
		pomdp.AddTransition(s3, a2, s3, 0.2),

		pomdp.AddObservationProb(s1, a1, o1, 0.8),
		pomdp.AddObservationProb(s1, a1, o2, 0.2),
		pomdp.AddObservationProb(s1, a2, o1, 0.3),
		pomdp.AddObservationProb(s1, a2, o2, 0.7),
		pomdp.AddObservationProb(s2, a1, o1, 0.9),
		pomdp.AddObservationProb(s2, a1, o2, 0.1),
		pomdp.AddObservationProb(s2, a2, o1, 0.4),
		pomdp.AddObservationProb(s2, a2, o2, 0.6),
		pomdp.AddObservationProb(s3, a1, o1, 0.5),
		pomdp.AddObservationProb(s3, a1, o2, 0.5),
		pomdp.AddObservationProb(s3, a2, o1, 0.6),
		pomdp.AddObservationProb(s3, a2, o2, 0.4),

		pomdp.AddReward(s1, a1, 1.0),
		pomdp.AddReward(s1, a2, 0.5),
		pomdp.AddReward(s2, a1, 2.0),
		pomdp.AddReward(s2, a2, 1.5),
		pomdp.AddReward(s3, a1, 1.5),
		pomdp.AddReward(s3, a2, 1.0),
	)
}

// setupNavigationPOMDP sets up a navigation scenario POMDP
func setupNavigationPOMDP(pomdp *core.POMDP) error {
	s1, s2 := pomdp.States[0], pomdp.States[1]
	a1, a2 := pomdp.Actions[0], pomdp.Actions[1]
	o1, o2 := pomdp.Observations[0], pomdp.Observations[1]
	return errors.Join(
		// Add transitions for navigation scenario
		pomdp.AddTransition(s1, a1, s2, 0.9), // Forward movement
		pomdp.AddTransition(s1, a1, s1, 0.1),
		pomdp.AddTransition(s1, a2, s1, 0.8), // Stay
		pomdp.AddTransition(s1, a2, s2, 0.2),
		pomdp.AddTransition(s2, a1, s1, 0.1), // Backward movement
		pomdp.AddTransition(s2, a1, s2, 0.9),
		pomdp.AddTransition(s2, a2, s2, 0.8), // Stay
		pomdp.AddTransition(s2, a2, s1, 0.2),

		// Add observation probabilities
		pomdp.AddObservationProb(s1, a1, o1, 0.9), // Clear view in s1
		pomdp.AddObservationProb(s1, a1, o2, 0.1),
		pomdp.AddObservationProb(s1, a2, o1, 0.7),
		pomdp.AddObservationProb(s1, a2, o2, 0.3),
		pomdp.AddObservationProb(s2, a1, o2, 0.8), // Obstructed view in s2
		pomdp.AddObservationProb(s2, a1, o1, 0.2),
		pomdp.AddObservationProb(s2, a2, o2, 0.9),
		pomdp.AddObservationProb(s2, a2, o1, 0.1),

		// Add navigation rewards
		pomdp.AddReward(s1, a1, 0.1),  // Small cost for moving
		pomdp.AddReward(s1, a2, 0.0),  // No cost for staying
		pomdp.AddReward(s2, a1, -0.1), // Penalty for moving in wrong direction
		pomdp.AddReward(s2, a2, 0.0),  // No cost for staying
	)
}

// setupExplorationPOMDP sets up an exploration scenario POMDP
func setupExplorationPOMDP(pomdp *core.POMDP) error {
	s1, s2 := pomdp.States[0], pomdp.States[1]
	a1, a2 := pomdp.Actions[0], pomdp.Actions[1]
	o1, o2 := pomdp.Observations[0], pomdp.Observations[1]
	return errors.Join(
		// Add transitions for exploration scenario
		pomdp.AddTransition(s1, a1, s2, 0.8), // Explore
		pomdp.AddTransition(s1, a1, s1, 0.2),
		pomdp.AddTransition(s1, a2, s1, 1.0), // Stay
		pomdp.AddTransition(s2, a1, s1, 0.3), // Return
		pomdp.AddTransition(s2, a1, s2, 0.7),
		pomdp.AddTransition(s2, a2, s2, 1.0), // Stay

		// Add observation probabilities with uncertainty
		pomdp.AddObservationProb(s1, a1, o1, 0.6), // Known state
		pomdp.AddObservationProb(s1, a1, o2, 0.4),
		pomdp.AddObservationProb(s1, a2, o1, 0.9),
		pomdp.AddObservationProb(s1, a2, o2, 0.1),
		pomdp.AddObservationProb(s2, a1, o2, 0.7), // Unknown state
		pomdp.AddObservationProb(s2, a1, o1, 0.3),
		pomdp.AddObservationProb(s2, a2, o2, 0.8),
		pomdp.AddObservationProb(s2, a2, o1, 0.2),

		// Add exploration rewards
		pomdp.AddReward(s1, a1, -0.1), // Cost of exploration
		pomdp.AddReward(s1, a2, 0.0),  // No cost for staying
		pomdp.AddReward(s2, a1, 1.0),  // Reward for discovering new state
		pomdp.AddReward(s2, a2, 0.0),  // No cost for staying in discovered state
	)
}

// simulateObservation chooses the most probable observation under the predicted
// state distribution. Equal probabilities retain the configured observation order.
func simulateObservation(pomdp *core.POMDP, prior core.Belief, action string) string {
	best, bestProbability := "", -1.0
	for _, observation := range pomdp.Observations {
		probability := 0.0
		for i, state := range pomdp.States {
			probability += prior[i] * pomdp.ObservationsProb[state][action][observation]
		}
		if probability > bestProbability {
			best, bestProbability = observation, probability
		}
	}
	return best
}
