package ai

import "testing"

func TestDifferentialActionTypeStringAndCondition(t *testing.T) {
	if Log == nil {
		t.Fatalf("Log is nil")
	}

	// Every named action and dependency has a matching String() and expected IsCondition().
	for act, wantName := range actionNames {
		if got := act.String(); got != wantName {
			t.Errorf("ActionType(%d).String() = %q, want %q", act, got, wantName)
		}
		wantCond := act >= DEPENDENCY_OR && act <= DEPENDENCY_NOT_MOVED
		if got := act.IsCondition(); got != wantCond {
			t.Errorf("ActionType(%d).IsCondition() = %v, want %v", act, got, wantCond)
		}
	}

	// Explicit boundary checks around ACTION_INVALID (38), gap (39), DEPENDENCY_OR (40), DEPENDENCY_NOT_MOVED (71), 72.
	boundaries := []struct {
		act      ActionType
		wantStr  string
		wantCond bool
	}{
		{ACTION_IDLE, "ACTION_IDLE", false},
		{ACTION_INVALID, "ACTION_INVALID", false},
		{ActionType(39), "ai.Action(39)", false},
		{DEPENDENCY_OR, "DEPENDENCY_OR", true},
		{DEPENDENCY_CAN_SEE, "DEPENDENCY_CAN_SEE", true},
		{DEPENDENCY_NOT_MOVED, "DEPENDENCY_NOT_MOVED", true},
		{ActionType(72), "ai.Action(72)", false},
		{ActionType(999), "ai.Action(999)", false},
	}
	for _, tc := range boundaries {
		if got := tc.act.String(); got != tc.wantStr {
			t.Errorf("ActionType(%d).String() = %q, want %q", tc.act, got, tc.wantStr)
		}
		if got := tc.act.IsCondition(); got != tc.wantCond {
			t.Errorf("ActionType(%d).IsCondition() = %v, want %v", tc.act, got, tc.wantCond)
		}
	}
}
