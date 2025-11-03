package example_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/mickamy/gochaos/chaos"
)

// Test demonstrates basic fault injection at an arbitrary boundary.
func TestExample(t *testing.T) {
	eng := chaos.New(
		chaos.WithSeed(42),
		chaos.WithEnabled(true), // typically: os.Getenv("GOCHAOS")=="1"
	)

	eng.Add(chaos.Rule().Tag("db").Probability(0.10).Action(chaos.Err(chaos.ErrTimeout)))
	eng.Add(chaos.Rule().Tag("db").Probability(0.05).Action(chaos.Sleep(250 * time.Millisecond)))

	ctx := context.Background()
	if err := eng.Maybe(ctx, "db"); err != nil {
		// handle injected error (e.g., exercise retry logic)
		t.Logf("chaos injected: %s", err)
	}
}

// Example for gating by environment variable in local/dev only.
func TestEnabledByEnv(t *testing.T) {
	eng := chaos.New(
		chaos.WithSeed(7),
		chaos.WithEnabled(os.Getenv("GOCHAOS") == "1"),
	)
	if err := eng.Maybe(context.Background(), "any"); err != nil {
		t.Logf("chaos injected: %s", err)
	}
}
