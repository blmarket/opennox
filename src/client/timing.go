package client

import (
	"os"

	"github.com/opennox/libs/env"
)

var (
	e2eFast = os.Getenv("NOX_E2E_FAST") != "false"
	isE2E   = env.IsE2E
)

// IsE2EFast reports whether E2E mode shortens fades, intros and GUI animations.
func IsE2EFast() bool {
	return isE2E() && e2eFast
}

// IntroScreenDuration is the number of frames for the intro fade.
func IntroScreenDuration() int {
	if IsE2EFast() {
		return 10
	}
	return 25
}

// BriefingDurationMS is the quest briefing timeout in milliseconds.
func BriefingDurationMS() int {
	if IsE2EFast() {
		return 10
	}
	if env.IsDevMode() {
		return 3000
	}
	return 15000
}
