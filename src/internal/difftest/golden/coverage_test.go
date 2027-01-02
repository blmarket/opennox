//go:build linux && 386

package golden

import (
	"strings"
	"testing"
)

// TestCoverageManifestAndZeroComparisons validates the versioned scenario
// manifest and confirms the coverage harness detects zero comparisons (even
// when observations are completely empty), missing transitions, unknown
// scenarios, undeclared transitions, dependency-capped scopes, missing
// fixtures, and deduplicated per-opcode accounting without game assets.
func TestCoverageManifestAndZeroComparisons(t *testing.T) {
	scen, err := Scenarios()
	if err != nil {
		t.Fatalf("Scenarios(): %v", err)
	}
	if len(scen) == 0 {
		t.Fatal("manifest contains no scenarios")
	}
	// Zero comparisons for a required scenario must fail ValidateRequired even
	// when the whole observation list is empty.
	cov, err := Summarize(scen, nil)
	if err != nil {
		t.Fatalf("Summarize(nil): %v", err)
	}
	errs := ValidateRequired(cov, true)
	if len(errs) == 0 {
		t.Fatal("ValidateRequired(empty, hasRecordings=true) returned no errors")
	}
	// Without recordings, scripted required scenarios must still fail.
	errsNoRec := ValidateRequired(cov, false)
	if len(errsNoRec) == 0 {
		t.Fatal("ValidateRequired(empty, hasRecordings=false) returned no errors for scripted scenarios")
	}
	if len(errsNoRec) >= len(errs) {
		t.Fatalf("expected fewer errors without recordings (%d) than with recordings (%d)", len(errsNoRec), len(errs))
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
		Scope:       ScopeRoutine,
		Transitions: []string{"bogus-transition"},
		Result:      Result{Status: "match", Calls: 1},
	}}); err == nil || !strings.Contains(err.Error(), "undeclared transition") {
		t.Fatalf("undeclared transition not rejected: %v", err)
	}
	// Claiming sequence or world-tick scope when OpenNox/harness supplied a
	// dependency must be rejected.
	if _, err := Summarize(scen, []Observation{{
		Scenario:     first.ID,
		Test:         "T",
		Scope:        ScopeSequence,
		Dependencies: []string{"opennox-force"},
		Result:       Result{Status: "match", Calls: 1},
	}}); err == nil || !strings.Contains(err.Error(), "dependencies") {
		t.Fatalf("sequence scope with supplied dependency not rejected: %v", err)
	}
	// Missing fixture status must be tracked explicitly without inflating Compared or Failed.
	covMiss, err := Summarize(scen, []Observation{{
		Scenario: first.ID,
		Test:     "T",
		Fixture:  "corpus",
		Result:   Result{Status: "missing", Detail: "0 recorded loads"},
	}})
	if err != nil {
		t.Fatalf("Summarize(missing): %v", err)
	}
	if covMiss[0].Compared != 0 || covMiss[0].Failed != 0 || covMiss[0].MissingFixtures != 1 {
		t.Fatalf("unexpected missing fixture summary: %+v", covMiss[0])
	}
	if !strings.Contains(FormatCoverage(covMiss), "missing fixture: 0 recorded loads") {
		t.Fatalf("missing fixture not shown in FormatCoverage:\n%s", FormatCoverage(covMiss))
	}
	// All scopes and sources must be distinct.
	scopes := map[string]bool{
		ScopeWorldTick: true, ScopeSequence: true, ScopeRoutine: true, ScopeProjected: true, ScopeDigest: true,
	}
	if len(scopes) != 5 {
		t.Fatalf("expected 5 distinct scopes, got %d", len(scopes))
	}
	sources := map[string]bool{
		SourceRecordedE2E: true, SourceGeneratedE2E: true, SourceRecording: true, SourceScripted: true,
	}
	if len(sources) != 4 {
		t.Fatalf("expected 4 distinct sources, got %d", len(sources))
	}
}

func TestOpcodeTrackerDeduplicationAndProtocolSeparation(t *testing.T) {
	tr := NewOpcodeTracker("sample.rep", SourceRecordedE2E)
	tr.AddRecordedDecoded("MSG_MOUSE", false, []byte{0x3f, 1, 0, 2, 0})
	tr.AddRecordedDecoded("MSG_MOUSE", false, []byte{0x3f, 1, 0, 2, 0}) // duplicate payload
	tr.AddRecordedDecoded("MSG_MOUSE", false, []byte{0x3f, 3, 0, 4, 0})
	tr.AddDispatched("MSG_MOUSE", false)
	tr.AddDispatched("MSG_MOUSE", false)
	tr.AddDispatched("MSG_MOUSE", false)
	// Multiple assertions on the same packet within one scope count once.
	tr.MarkPacketScope("MSG_MOUSE", false, ScopeProjected, "e1:p0", "match")
	tr.MarkPacketScope("MSG_MOUSE", false, ScopeProjected, "e1:p0", "match")
	// Same packet in a different scope is tracked separately (never summed).
	tr.MarkPacketScope("MSG_MOUSE", false, ScopeRoutine, "e1:p0", "match")
	tr.MarkPacketScope("MSG_MOUSE", false, ScopeRoutine, "e1:p0", "fail") // escalates match -> fail
	// Protocol acknowledgement stays outside gameplay totals.
	tr.AddRecordedDecoded("MSG_IMPORTANT_ACK", true, []byte{0x37, 1, 0, 0, 0})
	tr.AddDispatched("MSG_IMPORTANT_ACK", true)
	tr.MarkPacketScope("MSG_IMPORTANT_ACK", true, ScopeDigest, "e2:p0", "match")

	rep := tr.Report()
	if len(rep.Gameplay) != 1 || len(rep.Protocol) != 1 {
		t.Fatalf("expected 1 gameplay and 1 protocol row, got %d and %d", len(rep.Gameplay), len(rep.Protocol))
	}
	m := rep.Gameplay[0]
	if m.Recorded != 3 || m.Decoded != 3 || m.Dispatched != 3 || m.UniquePayloads != 2 {
		t.Fatalf("unexpected mouse counts: %+v", m)
	}
	if st := m.ByScope[ScopeProjected]; st.Compared != 1 || st.Matched != 1 || st.Failed != 0 {
		t.Fatalf("projected scope not deduplicated: %+v", st)
	}
	if st := m.ByScope[ScopeRoutine]; st.Compared != 1 || st.Matched != 0 || st.Failed != 1 {
		t.Fatalf("routine scope did not escalate to fail: %+v", st)
	}
	txt := FormatOpcodeReport([]SessionOpcodeReport{rep})
	if !strings.Contains(txt, "Protocol events (excluded from gameplay totals)") {
		t.Fatalf("missing protocol section in report:\n%s", txt)
	}
}
