package difftest

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCompareIsolatesRuns(t *testing.T) {
	var active bool
	var fixtures []*int
	setup := func(t *testing.T) *int {
		require.False(t, active, "previous fixture has not been cleaned up")
		active = true
		t.Cleanup(func() { active = false })
		p := new(int)
		fixtures = append(fixtures, p)
		return p
	}
	increment := func(p *int) int {
		*p++
		return *p
	}
	Compare(t, setup, increment, increment)
	require.False(t, active)
	require.Len(t, fixtures, 2)
	require.NotSame(t, fixtures[0], fixtures[1])
}
