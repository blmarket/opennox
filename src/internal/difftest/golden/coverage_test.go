//go:build linux && 386

package golden

import (
	"strings"
	"testing"
)

// TestCoverageManifestAndZeroComparisons validates the versioned scenario
// manifest and confirms the coverage harness detects zero comparisons,
// missing transitions, unknown scenarios, and undeclared transitions without
// requiring game assets.
func TestCoverageManifestAndZeroComparisons(t *testing.T) {
	scen, err := Scenarios()
	if err != nil {
		t.Fatalf("Scenarios(): %v", err)
	}
	if len(scen) == 0 {
		t.Fatal("manifest contains no scenarios")
	}
	// Zero comparisons for a required scenario must show Compared == 0 and missing transitions.
	cov, err := Summarize(scen, nil)
	if err != nil {
		t.Fatalf("Summarize(nil): %v", err)
	}
	reqZero := 0
	for _, c := range cov {
		if c.Scenario.Required && c.Compared == 0 {
			reqZero++
			if len(c.Missing()) == 0 {
				t.Errorf("required scenario %s with zero comparisons has no missing transitions", c.Scenario.ID)
			}
		}
	}
	if reqZero == 0 {
		t.Fatal("expected required scenarios with zero comparisons when observations are empty")
	}
	// Unknown scenario must error.
	if _, err := Summarize(scen, []Observation{{Scenario: "no.such.scenario", Test: "T"}}); err == nil || !strings.Contains(err.Error(), "unknown scenario") {
		t.Fatalf("unknown scenario not rejected: %v", err)
	}
	// Undeclared transition must error.
	first := scen[0]
	if _, err := Summarize(scen, []Observation{{
		Scenario:    first.ID,
		Test:        "T",
		Transitions: []string{"bogus-transition"},
		Result:      Result{Status: "match", Calls: 1},
	}}); err == nil || !strings.Contains(err.Error(), "undeclared transition") {
		t.Fatalf("undeclared transition not rejected: %v", err)
	}
	// A matching digest alone earns no original gameplay coverage (ScopeDigest is distinct).
	if ScopeDigest == ScopeSequence || ScopeDigest == ScopeRoutine || ScopeDigest == ScopeProjected {
		t.Fatal("ScopeDigest must be distinct from original and projected scopes")
	}
}
