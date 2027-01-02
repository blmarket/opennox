//go:build linux && 386 && !server

package opennox

import (
	"flag"
	"testing"

	"github.com/opennox/opennox/v1/internal/difftest/golden"
	"github.com/opennox/opennox/v1/internal/replay/timeline"
)

// TestGoldenZCoverage runs after the other golden tests of this package and
// prints measured coverage against the manifest. When the whole golden
// suite runs, a required scenario without any comparison fails.
func TestGoldenZCoverage(t *testing.T) {
	golden.RequireData(t)
	if golden.IsWorker() {
		t.Skip("worker")
	}
	scen, err := golden.Scenarios()
	if err != nil {
		t.Fatal(err)
	}
	obs := golden.Observations()
	if len(obs) == 0 {
		t.Skip("no comparisons ran in this process")
	}
	cov, err := golden.Summarize(scen, obs)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("coverage (manifest v%d, %d comparisons):\n%s", golden.ManifestVersion, len(obs), golden.FormatCoverage(cov))
	run := flag.Lookup("test.run").Value.String()
	full := run == "" || run == "^TestGolden" || run == "TestGolden"
	hasRecordings := len(timeline.Recordings(t)) > 0
	for _, c := range cov {
		if c.Failed > 0 {
			t.Errorf("%s: %s", c.Scenario.ID, c.FirstIssue)
		}
		if !full || !c.Scenario.Required || c.Scenario.Blocked != "" || c.Scenario.Scope == golden.ScopeDigest {
			continue
		}
		if !hasRecordings && c.Scenario.Source == "recording" {
			continue
		}
		if c.Compared == 0 {
			t.Errorf("required scenario %s: zero comparisons", c.Scenario.ID)
		} else if m := c.Missing(); len(m) > 0 {
			t.Errorf("required scenario %s: transitions not reached: %v", c.Scenario.ID, m)
		}
	}
}
