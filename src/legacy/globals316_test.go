package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/common/interp"
)

func TestVoiceUpdateCallback(t *testing.T) {
	oldTicks, oldTimerTicks := PlatformTicks, interp.PlatformTicks
	t.Cleanup(func() { PlatformTicks, interp.PlatformTicks = oldTicks, oldTimerTicks })
	PlatformTicks = func() uint64 { return 1 }
	interp.PlatformTicks = PlatformTicks

	channel, voice, table := newCmem(t, 320), newCmem(t, 312), newCmem(t, 40)
	channel.setPtr(200, voice)
	voice.setPtr(0, channel[200:])
	voice.set32(16, 2) // timer updated, cleared by sub_4BD840 before the callback
	voice.set32(124, 1)
	voice.setPtr(132, channel)
	voice.setPtr(172, table)
	voice.setPtr(288, newCmem(t, 4))
	table.set32(32, uint32(uintptr(testVoiceUpdatePtr())))
	ctest_4873C0((*nox_audio_channel_t)(intPtr(channel.addr(0))))
	if got := voice.u32(124); got != 42 {
		t.Fatalf("voice update marker = %d, want 42", got)
	}
}
