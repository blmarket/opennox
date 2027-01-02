//go:build linux && 386 && !server

package opennox

import (
	"flag"
	"testing"

	"github.com/opennox/opennox/v1/internal/difftest/golden"
	"github.com/opennox/opennox/v1/internal/replay/timeline"
)

// TestGoldenZCoverage runs after the other golden tests of this package and
// prints measured coverage against the manifest. When the whole golden suite
// runs, every required supported scenario with zero comparisons or missing
// transitions fails—even if the whole observation list is empty.
func TestGoldenZCoverage(t *testing.T) {
	golden.RequireData(t)
	if golden.IsWorker() {
		t.Skip("worker")
	}
	scen, err := golden.Scenarios()
	if err != nil {
		t.Fatal(err)
	}
	run := flag.Lookup("test.run").Value.String()
	full := run == "" || run == "^TestGolden" || run == "TestGolden"
	obs := golden.Observations()
	if !full && len(obs) == 0 {
		t.Skip("no comparisons ran for narrow test filter")
	}
	cov, err := golden.Summarize(scen, obs)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("coverage (manifest v%d, %d comparisons):\n%s", golden.ManifestVersion, len(obs), golden.FormatCoverage(cov))
	if reps := golden.OpcodeReports(); len(reps) > 0 {
		t.Logf("\n%s", golden.FormatOpcodeReport(reps))
	}
	if !full {
		for _, c := range cov {
			if c.Failed > 0 {
				t.Errorf("%s: %s", c.Scenario.ID, c.FirstIssue)
			}
		}
		return
	}
	hasRecordings := len(timeline.Recordings(t)) > 0
	for _, msg := range golden.ValidateRequired(cov, hasRecordings) {
		t.Error(msg)
	}
}
