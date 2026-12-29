//go:build server

package ail

import (
	"testing"

	"github.com/opennox/opennox/v1/internal/alloc/handles"
)

func TestNullDeviceLifecycle(t *testing.T) {
	handles.Init()
	defer handles.Release()

	if Startup() != -1 {
		t.Fatal("expected null Startup to return -1")
	}
	defer Shutdown()

	drv := WaveOutOpen()
	if drv != 0 {
		t.Fatalf("expected null WaveOutOpen to return 0, got %v", drv)
	}
	defer drv.Close()

	smp := drv.AllocateSample()
	if smp == 0 {
		t.Fatal("expected non-zero sample handle")
	}
	smp.Init()
	smp.SetVolume(100)
	smp.SetPan(64)
	smp.End()
	smp.Release()

	st := drv.OpenStream("empty.wav")
	if st == 0 {
		t.Fatal("expected non-zero stream handle")
	}
	st.Pause(true)
	st.Pause(false)
	if st.Status() != 2 {
		t.Fatalf("expected null stream status 2, got %d", st.Status())
	}
	if err := st.Close(); err != nil {
		t.Fatalf("close stream: %v", err)
	}

	tm := RegisterTimer(func(uint32) {})
	if tm == 0 {
		t.Fatal("expected non-zero timer handle")
	}
	tm.SetFrequency(60)
	tm.Release()
}
