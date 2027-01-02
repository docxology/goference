package tests

import (
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"active-goference/pkg/core"
	"active-goference/pkg/utils"
)

func newTestLogger(t *testing.T) *utils.Logger {
	t.Helper()
	logger, err := utils.NewLoggerAt(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := logger.Close(); err != nil {
			t.Error(err)
		}
	})
	return logger
}

func TestNewLogger(t *testing.T) {
	logger := newTestLogger(t)

	if logger == nil {
		t.Error("Expected non-nil logger")
	}
}

func TestLoggerInitializationFailure(t *testing.T) {
	dir := t.TempDir()
	blockedPath := filepath.Join(dir, "not-a-directory")
	if err := os.WriteFile(blockedPath, []byte("block"), 0600); err != nil {
		t.Fatal(err)
	}

	if logger, err := utils.NewLoggerAt(blockedPath); err == nil {
		_ = logger.Close()
		t.Fatal("expected logger initialization to fail")
	}
}

func TestImportHasNoFilesystemSideEffects(t *testing.T) {
	if os.Getenv("GOFERENCE_IMPORT_CHECK") == "1" {
		entries, err := os.ReadDir(".")
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) != 0 {
			t.Fatalf("import created filesystem entries: %v", entries)
		}
		return
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestImportHasNoFilesystemSideEffects$")
	cmd.Dir = t.TempDir()
	cmd.Env = append(os.Environ(), "GOFERENCE_IMPORT_CHECK=1")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("import subprocess failed: %v\n%s", err, output)
	}
}

func TestLoggerInfo(t *testing.T) {
	logger := newTestLogger(t)

	logger.Info("Test info message")

	// Cannot easily test log output, but ensure no panic
}

func TestLoggerError(t *testing.T) {
	logger := newTestLogger(t)

	logger.Error("Test error message")

	// Cannot easily test log output, but ensure no panic
}

func TestLoggerDebug(t *testing.T) {
	logger := newTestLogger(t)

	logger.Debug("Test debug message")

	// Cannot easily test log output, but ensure no panic
}

func TestLoggerWarn(t *testing.T) {
	logger := newTestLogger(t)

	logger.Warn("Test warning message")

	// Cannot easily test log output, but ensure no panic
}

func TestGenerateBeliefEvolutionPNG(t *testing.T) {
	const width, height = 320, 240
	for _, tt := range []struct {
		name    string
		beliefs []core.Belief
	}{
		{name: "single sample", beliefs: []core.Belief{{0.4, 0.6}}},
		{name: "multiple samples", beliefs: []core.Belief{{0.4, 0.6}, {0.2, 0.8}}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			visualizer := utils.NewSimplePNGVisualizer(dir, width, height)
			const name = "belief"
			if err := visualizer.GenerateBeliefEvolution(tt.beliefs, []string{"left", "right"}, name); err != nil {
				t.Fatal(err)
			}
			files, err := filepath.Glob(filepath.Join(dir, name+"_*.png"))
			if err != nil {
				t.Fatal(err)
			}
			if len(files) != 1 {
				t.Fatalf("PNG paths = %v, want one render", files)
			}
			file, err := os.Open(files[0])
			if err != nil {
				t.Fatal(err)
			}
			defer file.Close()
			image, err := png.Decode(file)
			if err != nil {
				t.Fatal(err)
			}
			if got := image.Bounds().Size(); got.X != width || got.Y != height {
				t.Fatalf("PNG size = %v, want (%d,%d)", got, width, height)
			}
		})
	}
}

func TestVisualizeBelief(t *testing.T) {
	belief := core.Belief{0.6, 0.4}
	states := []string{"s1", "s2"}

	visualization := utils.VisualizeBelief(belief, states)

	if len(visualization) == 0 {
		t.Error("Expected non-empty visualization")
	}

	if !containsString(visualization, "Belief State") {
		t.Error("Expected 'Belief State' in visualization")
	}

	if got := beliefBarLength(t, visualization, "s1"); got != 50 {
		t.Errorf("Expected 50 bar blocks for the maximum-probability state, got %d", got)
	}
	if got := beliefBarLength(t, visualization, "s2"); got != 33 {
		t.Errorf("Expected 33 bar blocks for the smaller state, got %d", got)
	}
}

func beliefBarLength(t *testing.T, visualization, state string) int {
	t.Helper()
	for _, line := range strings.Split(visualization, "\n") {
		if strings.HasPrefix(line, state+" ") {
			return strings.Count(line, "█")
		}
	}
	t.Fatalf("state %q not found in %q", state, visualization)
	return 0
}

func TestVisualizeBeliefZeroTotal(t *testing.T) {
	visualization := utils.VisualizeBelief(core.Belief{0, 0}, []string{"s1", "s2"})

	if !containsString(visualization, "s1") || !containsString(visualization, "s2") {
		t.Errorf("Expected both state labels, got %q", visualization)
	}
	if containsString(visualization, "NaN") {
		t.Errorf("Expected no NaN in zero-total visualization, got %q", visualization)
	}
}

func TestVisualizeBeliefEmpty(t *testing.T) {
	visualization := utils.VisualizeBelief(core.Belief{}, []string{"s1", "s2"})

	if !containsString(visualization, "s1") || !containsString(visualization, "s2") {
		t.Errorf("Expected both state labels, got %q", visualization)
	}
}

func TestVisualizeBeliefShorterThanStates(t *testing.T) {
	visualization := utils.VisualizeBelief(core.Belief{0.6}, []string{"s1", "s2"})

	if got := beliefBarLength(t, visualization, "s1"); got != 50 {
		t.Errorf("Expected full bar for the first state, got %d", got)
	}
	if got := beliefBarLength(t, visualization, "s2"); got != 0 {
		t.Errorf("Expected an empty bar for the missing state, got %d", got)
	}
	if !containsString(visualization, "s2             : 0.0000") {
		t.Errorf("Expected zero probability for the missing state, got %q", visualization)
	}
}

func TestVisualizePolicy(t *testing.T) {
	policy := core.NewPolicy()
	policy.SetAction(core.Belief{0.5, 0.5}, "a1")
	pomdp := core.NewPOMDP([]string{"s1", "s2"}, []string{"a1"}, []string{"o1"})

	visualization := utils.VisualizePolicy(policy, pomdp)

	if len(visualization) == 0 {
		t.Error("Expected non-empty visualization")
	}

	if !containsString(visualization, "Policy") {
		t.Error("Expected 'Policy' in visualization")
	}

	if !containsString(visualization, "Belief 0.500,0.500 -> Action: a1") {
		t.Errorf("Expected stable belief display, got %q", visualization)
	}
}

func TestVisualizePOMDP(t *testing.T) {
	pomdp := core.NewPOMDP([]string{"s1", "s2"}, []string{"a1"}, []string{"o1"})

	visualization := utils.VisualizePOMDP(pomdp)

	if len(visualization) == 0 {
		t.Error("Expected non-empty visualization")
	}

	if !containsString(visualization, "POMDP Overview") {
		t.Error("Expected 'POMDP Overview' in visualization")
	}
}

func TestCreateBeliefHeatmap(t *testing.T) {
	beliefs := []core.Belief{
		{0.8, 0.2},
		{0.5, 0.5},
		{0.3, 0.7},
	}
	states := []string{"s1", "s2"}

	heatmap := utils.CreateBeliefHeatmap(beliefs, states)

	if len(heatmap) == 0 {
		t.Error("Expected non-empty heatmap")
	}

	if !containsString(heatmap, "Belief Evolution") {
		t.Error("Expected 'Belief Evolution' in heatmap")
	}
}

func TestVisualizeFreeEnergy(t *testing.T) {
	vfe := 0.5
	efe := 0.3

	visualization := utils.VisualizeFreeEnergy(vfe, efe)

	if len(visualization) == 0 {
		t.Error("Expected non-empty visualization")
	}

	if !containsString(visualization, "Free Energy") {
		t.Error("Expected 'Free Energy' in visualization")
	}
}

// Helper function to check if a string contains a substring
func containsString(s, substr string) bool {
	return len(s) >= len(substr) && s[:len(substr)] == substr ||
		len(s) > len(substr) && containsStringHelper(s, substr)
}

func containsStringHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
