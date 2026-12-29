package client

import (
	"os"
	"testing"

	"github.com/opennox/libs/env"
)

func TestScreenTiming(t *testing.T) {
	// E2E mode is cached at startup. Run with NOX_E2E_FAST=false to
	// exercise normal timing during E2E playback.
	fast := env.IsE2E() && os.Getenv("NOX_E2E_FAST") != "false"
	intro, brief, devBrief := 25, 15000, 3000
	if fast {
		intro, brief, devBrief = 10, 10, 10
	}
	for dev, want := range map[string]int{"false": brief, "true": devBrief} {
		t.Setenv("NOX_DEV", dev)
		if got := IntroScreenDuration(); got != intro {
			t.Errorf("NOX_DEV=%s: intro = %d, want %d", dev, got, intro)
		}
		if got := BriefingDurationMS(); got != want {
			t.Errorf("NOX_DEV=%s: briefing = %d, want %d", dev, got, want)
		}
	}
}
