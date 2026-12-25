package planning

import (
	"errors"
	"math"
	"math/rand/v2"

	"active-goference/pkg/core"
	"active-goference/pkg/inference"
)

// PolicyPlannerImpl implements the PolicyPlanner interface
type PolicyPlannerImpl struct {
	Horizon         int
	Temperature     float64
	InferenceEngine *inference.InferenceEngineImpl
}

// NewPolicyPlanner creates a new policy planner
func NewPolicyPlanner(horizon int, temperature float64, engine *inference.InferenceEngineImpl) *PolicyPlannerImpl {
	return &PolicyPlannerImpl{
		Horizon:         horizon,
		Temperature:     temperature,
		InferenceEngine: engine,
	}
}

// PlanPolicy plans a policy based on current belief
func (pp *PolicyPlannerImpl) PlanPolicy(pomdp *core.POMDP, belief core.Belief) core.Policy {
	policy := core.NewPolicy()

	// Multi-step planning
	for step := 0; step < pp.Horizon; step++ {
		// Evaluate each possible action
		bestAction := pp.selectBestAction(pomdp, belief)
		policy.SetAction(belief, bestAction)

		// Update belief for next step (simplified)
		belief = pp.predictNextBelief(pomdp, belief, bestAction)
	}

	return policy
}

// selectBestAction selects the best action using expected free energy
// Public methods for testing
func (pp *PolicyPlannerImpl) SelectBestAction(pomdp *core.POMDP, belief core.Belief) string {
	return pp.selectBestAction(pomdp, belief)
}

func (pp *PolicyPlannerImpl) PredictNextBelief(pomdp *core.POMDP, currentBelief core.Belief, action string) core.Belief {
	return pp.predictNextBelief(pomdp, currentBelief, action)
}

func (pp *PolicyPlannerImpl) MergePolicies(policy1, policy2 core.Policy) core.Policy {
	return pp.mergePolicies(policy1, policy2)
}

// Private helper methods
func (pp *PolicyPlannerImpl) selectBestAction(pomdp *core.POMDP, belief core.Belief) string {
	bestAction := ""
	minEFE := math.Inf(1)

	for _, action := range pomdp.Actions {
		// Create policy for this action
		actionPolicy := core.NewPolicy()
		actionPolicy.SetAction(belief, action)

		// Compute expected free energy
		efe := pp.InferenceEngine.ComputeExpectedFreeEnergy(pomdp, belief, actionPolicy)

		if efe < minEFE {
			minEFE = efe
			bestAction = action
		}
	}

	return bestAction
}

// predictNextBelief predicts the next belief state
func (pp *PolicyPlannerImpl) predictNextBelief(pomdp *core.POMDP, currentBelief core.Belief, action string) core.Belief {
	predicted := make(core.Belief, len(currentBelief))

	// Simple prediction based on transitions
	for i, fromState := range pomdp.States {
		if pomdp.Transitions[fromState] != nil && pomdp.Transitions[fromState][action] != nil {
			for j, toState := range pomdp.States {
				if prob, exists := pomdp.Transitions[fromState][action][toState]; exists {
					predicted[j] += currentBelief[i] * prob
				}
			}
		}
	}

	return predicted
}

// SoftmaxActionSelection performs softmax action selection
func (pp *PolicyPlannerImpl) SoftmaxActionSelection(pomdp *core.POMDP, belief core.Belief) string {
	if len(pomdp.Actions) == 0 {
		return ""
	}

	actionScores := make(map[string]float64, len(pomdp.Actions))

	// Compute scores for each action
	for _, action := range pomdp.Actions {
		actionPolicy := core.NewPolicy()
		actionPolicy.SetAction(belief, action)
		efe := pp.InferenceEngine.ComputeExpectedFreeEnergy(pomdp, belief, actionPolicy)
		// Lower EFE is better, so negate for softmax
		actionScores[action] = -efe
	}

	// An invalid temperature or non-finite score falls back to deterministic
	// lowest-EFE selection instead of producing NaN probabilities.
	probabilities, err := softmaxProbabilities(actionScores, pp.Temperature)
	if err != nil {
		return bestActionFromScores(pomdp.Actions, actionScores)
	}

	// Select action based on probabilities
	r := rand.Float64()
	cumulative := 0.0
	fallback := pomdp.Actions[0]
	fallbackProb := -1.0
	for _, action := range pomdp.Actions {
		prob := probabilities[action]
		if prob > fallbackProb {
			fallbackProb = prob
			fallback = action
		}
		if prob <= 0 {
			continue
		}
		cumulative += prob
		if r < cumulative {
			return action
		}
	}

	// Floating-point rounding can leave r above the cumulative sum.
	return fallback
}

// softmaxProbabilities converts action scores into a normalized distribution,
// shifting by the maximum score so every exponential remains finite.
func softmaxProbabilities(scores map[string]float64, temperature float64) (map[string]float64, error) {
	if math.IsNaN(temperature) || math.IsInf(temperature, 0) || temperature <= 0 {
		return nil, errors.New("temperature must be finite and positive")
	}
	if len(scores) == 0 {
		return map[string]float64{}, nil
	}

	maxScore := math.Inf(-1)
	for _, score := range scores {
		if math.IsNaN(score) || math.IsInf(score, 0) {
			return nil, errors.New("action scores must be finite")
		}
		if score > maxScore {
			maxScore = score
		}
	}

	probabilities := make(map[string]float64, len(scores))
	total := 0.0
	for action, score := range scores {
		weight := math.Exp((score - maxScore) / temperature)
		probabilities[action] = weight
		total += weight
	}
	for action, weight := range probabilities {
		probabilities[action] = weight / total
	}

	return probabilities, nil
}

// bestActionFromScores returns the action with the highest score, preserving
// the supplied action order on ties.
func bestActionFromScores(actions []string, scores map[string]float64) string {
	best := actions[0]
	bestScore := math.Inf(-1)
	for _, action := range actions {
		if scores[action] > bestScore {
			bestScore = scores[action]
			best = action
		}
	}
	return best
}

// HierarchicalPlanning performs hierarchical planning
func (pp *PolicyPlannerImpl) HierarchicalPlanning(pomdp *core.POMDP, belief core.Belief, levels int) core.Policy {
	policy := core.NewPolicy()

	for level := 0; level < levels; level++ {
		// Plan at this level
		levelPolicy := pp.PlanPolicy(pomdp, belief)
		policy = pp.mergePolicies(policy, levelPolicy)
	}

	return policy
}

// mergePolicies merges two policies
func (pp *PolicyPlannerImpl) mergePolicies(policy1, policy2 core.Policy) core.Policy {
	merged := core.NewPolicy()

	// Simple merge: prioritize policy2
	for _, entry := range policy1.Entries() {
		merged.SetAction(entry.Belief, entry.Action)
	}
	for _, entry := range policy2.Entries() {
		merged.SetAction(entry.Belief, entry.Action)
	}

	return merged
}
