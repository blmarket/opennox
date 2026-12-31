// Package difftest compares observable behavior during migrations.
package difftest

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

// Compare builds a fresh fixture for each implementation. Each run finishes
// its t.Cleanup calls before the next starts. Return detached observations,
// including any side effects, which remain valid after cleanup. Run serially.
func Compare[F, O any](t *testing.T, setup func(*testing.T) F, reference, candidate func(F) O) {
	t.Helper()
	run := func(name string, fn func(F) O) (out O, ran bool) {
		t.Run(name, func(t *testing.T) {
			out = fn(setup(t))
			ran = true
		})
		return
	}
	want, refRan := run("reference", reference)
	got, candRan := run("candidate", candidate)
	if !refRan || !candRan {
		t.Skip("comparison requires both reference and candidate subtests")
	}
	require.Equal(t, want, got, "candidate diverged from reference")
}

// Golden compares a JSON observation with a previously recorded reference.
// Use exported fields and stable IDs instead of addresses. Tests never update
// their own baseline.
func Golden(t *testing.T, path string, got any) {
	t.Helper()
	want, err := os.ReadFile(path)
	require.NoError(t, err)
	data, err := json.MarshalIndent(got, "", "  ")
	require.NoError(t, err)
	require.Equal(t, string(want), string(data)+"\n", "candidate diverged from %s", path)
}
