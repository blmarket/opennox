//go:build !server

package ail

import (
	"errors"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/timshannon/go-openal/openal"

	"github.com/opennox/opennox/v1/internal/alloc/handles"
)

func setupAILTest(t *testing.T) {
	t.Helper()
	handles.Init()
	origDebug := audioDebug
	origE2E := isE2E
	origErr := openalErr
	origOpen := openalOpenDevice
	origCtx := openalCreateContext

	t.Cleanup(func() {
		Shutdown()
		audioDebug = origDebug
		isE2E = origE2E
		openalErr = origErr
		openalOpenDevice = origOpen
		openalCreateContext = origCtx

		audioDrivers.Lock()
		for k, d := range audioDrivers.byHandle {
			if d.t != nil {
				d.t.Stop()
			}
			delete(audioDrivers.byHandle, k)
		}
		audioDrivers.Unlock()

		audioSamples.Lock()
		for k, s := range audioSamples.byHandle {
			if s.source != 0 {
				s.source.Delete()
			}
			if len(s.hwbuf) > 0 {
				s.hwbuf.Delete()
			}
			delete(audioSamples.byHandle, k)
		}
		audioSamples.Unlock()

		audioStreams.Lock()
		for k, s := range audioStreams.byHandle {
			if s.dec != nil {
				s.dec.Close()
			}
			if s.source != 0 {
				s.source.Delete()
			}
			if len(s.hwbuf) > 0 {
				s.hwbuf.Delete()
			}
			delete(audioStreams.byHandle, k)
		}
		audioStreams.Unlock()

		audioTimers.Lock()
		for k, tm := range audioTimers.byHandle {
			if tm.t != nil {
				tm.t.Stop()
			}
			delete(audioTimers.byHandle, k)
		}
		audioTimers.Unlock()

		handles.Release()
	})
}

func TestDifferentialOpenALE2EAndZeroHandles(t *testing.T) {
	setupAILTest(t)

	// Enable debug logging to cover all audioDebug branches.
	audioDebug = true

	if Startup() != -1 {
		t.Fatal("Startup should return -1")
	}
	if LastError() != "" {
		t.Fatal("LastError should return empty string")
	}

	// 1. Exercise all E2E branches.
	isE2E = func() bool { return true }

	if drv := WaveOutOpen(); drv != 0 {
		t.Fatalf("E2E WaveOutOpen=%v want 0", drv)
	}
	var zeroDrv Driver
	if err := zeroDrv.Close(); err != nil {
		t.Fatalf("E2E Driver.Close: %v", err)
	}

	smp := zeroDrv.AllocateSample()
	if smp == 0 {
		t.Fatal("E2E AllocateSample returned 0")
	}
	if smp.GetSource() != nil {
		t.Fatal("E2E GetSource should be nil")
	}
	smp.Init()
	smp.LoadBuffer(0, []byte{1, 2, 3, 4})
	smp.RegisterEOBCallback(func() {})
	smp.RegisterEOSCallback(func() {})
	if smp.BufferReady() != -1 {
		t.Fatal("E2E BufferReady should be -1")
	}
	if smp.UserData() != nil {
		t.Fatal("E2E UserData should be nil")
	}
	smp.SetADPCMBlockSize(64)
	smp.SetPan(64)
	smp.SetPlaybackRate(22050)
	smp.SetType(4, 0)
	smp.SetUserData("abc")
	smp.SetVolume(100)
	smp.End()
	smp.Stop()
	smp.Release()

	st := zeroDrv.OpenStream("ignored.wav")
	if st == 0 {
		t.Fatal("E2E OpenStream returned 0")
	}
	st.Start()
	st.Pause(true)
	st.SetPosition(10)
	st.SetVolume(80)
	if st.Position() != -1 {
		t.Fatal("E2E Stream.Position should be -1")
	}
	if st.Status() != 2 {
		t.Fatal("E2E Stream.Status should be 2")
	}
	if err := st.Close(); err != nil {
		t.Fatalf("E2E Stream.Close: %v", err)
	}

	tm := RegisterTimer(func(uint32) {})
	if tm == 0 {
		t.Fatal("E2E RegisterTimer returned 0")
	}
	tm.SetFrequency(60)
	tm.Start()
	tm.Stop()
	tm.Release()
	Shutdown()

	// 2. Exercise non-E2E nil-handle (0) paths for every method.
	isE2E = func() bool { return false }

	var zDrv Driver
	var zSmp Sample
	var zSt Stream
	var zTm Timer

	if zDrv.AllocateSample() != 0 {
		t.Fatal("zero Driver.AllocateSample should return 0")
	}
	if zDrv.OpenStream("foo.wav") != 0 {
		t.Fatal("zero Driver.OpenStream should return 0")
	}
	if err := zDrv.Close(); err != nil {
		t.Fatalf("zero Driver.Close: %v", err)
	}

	if zSmp.GetSource() != nil || zSmp.BufferReady() != -1 || zSmp.UserData() != nil {
		t.Fatal("zero Sample getters mismatch")
	}
	zSmp.End()
	zSmp.Init()
	zSmp.LoadBuffer(0, nil)
	zSmp.RegisterEOBCallback(nil)
	zSmp.RegisterEOSCallback(nil)
	zSmp.SetADPCMBlockSize(16)
	zSmp.SetPan(63)
	zSmp.SetPlaybackRate(22050)
	zSmp.SetType(0, 0)
	zSmp.SetUserData(nil)
	zSmp.SetVolume(64)
	zSmp.Stop()

	if err := zSt.Close(); err != nil {
		t.Fatalf("zero Stream.Close: %v", err)
	}
	zSt.Pause(true)
	zSt.SetPosition(0)
	zSt.SetVolume(64)
	zSt.Start()
	if zSt.Position() != -1 || zSt.Status() != 2 {
		t.Fatal("zero Stream getters mismatch")
	}

	zTm.SetFrequency(30)
	zTm.Start()
	zTm.Stop()
}

func TestDifferentialOpenALWaveOutErrors(t *testing.T) {
	setupAILTest(t)
	isE2E = func() bool { return false }

	// 1. OpenDevice returns nil with openalErr == nil.
	openalOpenDevice = func(string) *openal.Device { return nil }
	openalErr = func() error { return nil }
	if d := WaveOutOpen(); d != 0 {
		t.Fatalf("expected 0 when OpenDevice=nil, got %v", d)
	}

	// 2. OpenDevice returns nil with openalErr != nil.
	openalErr = func() error { return errors.New("dev fail") }
	if d := WaveOutOpen(); d != 0 {
		t.Fatalf("expected 0 when OpenDevice=nil with err, got %v", d)
	}

	// 3. CreateContext returns nil with openalErr == nil.
	openalOpenDevice = openal.OpenDevice
	openalCreateContext = func(*openal.Device) *openal.Context { return nil }
	openalErr = func() error { return nil }
	if d := WaveOutOpen(); d != 0 {
		t.Fatalf("expected 0 when CreateContext=nil, got %v", d)
	}

	// 4. CreateContext returns nil with openalErr != nil.
	openalErr = func() error { return errors.New("ctx fail") }
	if d := WaveOutOpen(); d != 0 {
		t.Fatalf("expected 0 when CreateContext=nil with err, got %v", d)
	}

	// 5. Context Activate reports openalErr != nil.
	openalCreateContext = func(dev *openal.Device) *openal.Context { return dev.CreateContext() }
	openalErr = func() error { return errors.New("activate fail") }
	if d := WaveOutOpen(); d != 0 {
		t.Fatalf("expected 0 when Activate errs, got %v", d)
	}
}

func failOnCallN(n int) func() error {
	var calls int32
	return func() error {
		if int(atomic.AddInt32(&calls, 1)) == n {
			return errors.New("injected openal error")
		}
		return openal.Err()
	}
}

func TestDifferentialOpenALLifecycleAndPlayback(t *testing.T) {
	setupAILTest(t)
	isE2E = func() bool { return false }
	audioDebug = true

	drv := WaveOutOpen()
	if drv == 0 {
		t.Fatal("WaveOutOpen failed with null driver")
	}

	// Clear any initial error state.
	_ = openal.Err()

	// --- AllocateSample error paths ---
	openalErr = failOnCallN(1)
	if s := drv.AllocateSample(); s != 0 {
		t.Fatalf("expected AllocateSample failure on call 1, got %v", s)
	}
	openalErr = failOnCallN(2)
	if s := drv.AllocateSample(); s != 0 {
		t.Fatalf("expected AllocateSample failure on call 2, got %v", s)
	}
	openalErr = openal.Err

	// --- Sample lifecycle & callbacks ---
	smp := drv.AllocateSample()
	if smp == 0 {
		t.Fatal("AllocateSample failed")
	}
	if src := smp.GetSource(); src == nil || *src == 0 {
		t.Fatalf("expected valid OpenAL source, got %v", src)
	}

	smp.Init()
	// BufferReady state machine: ready starts at 2, current at 0.
	if idx := smp.BufferReady(); idx != 0 {
		t.Fatalf("BufferReady 1 = %d want 0", idx)
	}
	if idx := smp.BufferReady(); idx != 1 {
		t.Fatalf("BufferReady 2 = %d want 1", idx)
	}
	if idx := smp.BufferReady(); idx != -1 {
		t.Fatalf("BufferReady 3 = %d want -1", idx)
	}

	// Verify BufferReady returns 0 when ready==1 and current==1.
	as := smp.get()
	as.bmu.Lock()
	as.current = 1
	as.ready = 1
	as.bmu.Unlock()
	if idx := smp.BufferReady(); idx != 0 {
		t.Fatalf("BufferReady (ready=1,current=1) = %d want 0", idx)
	}

	smp.SetUserData("payload")
	if smp.UserData() != "payload" {
		t.Fatalf("UserData = %v", smp.UserData())
	}
	smp.SetVolume(100)
	smp.SetPan(32)
	smp.SetPlaybackRate(22050)
	smp.SetADPCMBlockSize(12)

	// SetType panic on non-zero flags.
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("expected panic on SetType with flags != 0")
			}
		}()
		smp.SetType(4, 1)
	}()

	// playADPCM panic when adpcm is false.
	smp.SetType(0, 0)
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("expected panic in playADPCM when !s.adpcm")
			}
		}()
		as.playADPCM(makeMonoADPCMBlock(0, 0, []byte{0, 0, 0, 0}))
	}()

	// Test End() when not playing (no callbacks) and when playing (triggers EOB + EOS).
	var eobCount, eosCount int
	smp.RegisterEOBCallback(func() { eobCount++ })
	smp.RegisterEOSCallback(func() { eosCount++ })
	smp.End()
	if eobCount != 0 || eosCount != 0 {
		t.Fatalf("End while stopped fired callbacks: eob=%d eos=%d", eobCount, eosCount)
	}
	as.Play()
	smp.End()
	if eobCount != 1 || eosCount != 1 {
		t.Fatalf("End while playing: eob=%d eos=%d want 1,1", eobCount, eosCount)
	}

	// Test EOB toggling current from 0 back to 1 (End toggled 1 -> 0).
	if as.current != 0 {
		t.Fatalf("expected current=0 after End EOB, got %d", as.current)
	}
	as.d.mu.Lock()
	as.EOB()
	as.d.mu.Unlock()
	if as.current != 1 {
		t.Fatalf("expected current=1 after second EOB, got %d", as.current)
	}

	// Test sample.work() branches:
	// (a) not playing -> returns immediately
	as.d.mu.Lock()
	as.work()
	// (b) playing with ready==2 -> EOS()
	as.bmu.Lock()
	as.ready = 2
	as.bmu.Unlock()
	as.Play()
	as.work()
	if as.IsPlaying() {
		t.Fatal("expected EOS to stop sample when ready==2")
	}
	// (c) playing with ready < 2 and empty current buffer -> EOB() + EOS()
	as.bmu.Lock()
	as.ready = 0
	as.current = 0
	as.buffers[0].buf = nil
	as.buffers[1].buf = nil
	as.bmu.Unlock()
	as.Play()
	as.work()
	if as.IsPlaying() {
		t.Fatal("expected EOS to stop sample on empty buffer")
	}
	as.d.mu.Unlock()

	// (d) playADPCM OpenAL error branches (SetDataInt16 error & QueueBuffer error).
	smp.SetType(4, 0) // mono ADPCM
	monoBlock := makeMonoADPCMBlock(0, 0, []byte{0x12, 0x34, 0x56, 0x78, 0x9A, 0xBC, 0xDE, 0xF0})
	openalErr = failOnCallN(1)
	as.playADPCM(monoBlock)
	openalErr = failOnCallN(2)
	as.playADPCM(monoBlock)
	openalErr = openal.Err
	// Detach any buffer queued during the injected error test so subsequent SetDataInt16 calls succeed.
	as.source.Stop()
	as.source.SetBuffer(0)
	_ = openal.Err()

	// (e) Real mono + stereo ADPCM playback through sample.work(), buffer switching, and unqueueBuffers.
	smp.Init()
	smp.SetType(4|2, 0) // stereo ADPCM
	stereoBlock := makeStereoADPCMBlock(10, 1, -10, 2, 1) // 16 bytes -> 18 stereo samples (9 frames)
	smp.SetADPCMBlockSize(uint32(len(stereoBlock)))
	smp.SetPlaybackRate(44100)
	smp.RegisterEOBCallback(func() {
		eobCount++
		// Clear finished buffer so switching back breaks out of work() cleanly.
		if idx := smp.BufferReady(); idx >= 0 {
			as.bmu.Lock()
			as.buffers[idx].buf = nil
			as.bmu.Unlock()
		}
	})
	smp.RegisterEOSCallback(func() {
		eosCount++
	})
	// Load both buffers so work() switches from buf 0 to non-empty buf 1, then hits empty buf 0 and breaks!
	smp.BufferReady()
	smp.LoadBuffer(0, stereoBlock)
	smp.BufferReady()
	smp.LoadBuffer(1, stereoBlock)
	as.d.mu.Lock()
	as.work()
	as.d.mu.Unlock()

	// Wait briefly for the tiny 9-frame buffer to finish playing in OpenAL Soft null backend
	// so AlBuffersProcessed > 0 and unqueueBuffers exercises the processed != 0 path.
	deadline := time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) {
		if as.source.Geti(openal.AlBuffersProcessed) > 0 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if processed := as.source.Geti(openal.AlBuffersProcessed); processed > 0 {
		// Hit error on 1st check (Geti)
		openalErr = failOnCallN(1)
		as.unqueueBuffers()
		// Hit error on 2nd check (UnqueueBuffers)
		openalErr = failOnCallN(2)
		as.unqueueBuffers()
		// Normal unqueue
		openalErr = openal.Err
		as.unqueueBuffers()
	} else {
		// Fallback: ensure unqueueBuffers error branches still run
		openalErr = failOnCallN(1)
		as.unqueueBuffers()
		openalErr = openal.Err
	}

	// Also queue a mono ADPCM block and wait so mono path in playADPCM runs cleanly.
	smp.Init()
	smp.SetType(4, 0) // mono ADPCM
	smp.SetADPCMBlockSize(uint32(len(monoBlock)))
	smp.SetPlaybackRate(44100)
	smp.BufferReady()
	smp.LoadBuffer(0, monoBlock)
	as.buffers[1].buf = nil
	as.d.mu.Lock()
	as.work()
	as.d.mu.Unlock()

	smp.Stop()

	// --- OpenStream & Stream playback ---
	// Unsupported extension
	if s := drv.OpenStream(filepath.Join(t.TempDir(), "test.ogg")); s != 0 {
		t.Fatalf("expected 0 for unsupported ext, got %v", s)
	}
	// Missing .wav
	if s := drv.OpenStream(filepath.Join(t.TempDir(), "missing.wav")); s != 0 {
		t.Fatalf("expected 0 for missing wav, got %v", s)
	}

	// Write a tiny mono PCM WAV and a tiny stereo PCM WAV.
	monoWAVPath := filepath.Join(t.TempDir(), "mono.wav")
	monoSamples := make([]byte, 200) // 100 samples at 44100 Hz (~2.3ms)
	if err := os.WriteFile(monoWAVPath, buildWAV(makePCMFmt(1, 44100), nil, struct {
		id   string
		data []byte
	}{"data", monoSamples}), 0o644); err != nil {
		t.Fatal(err)
	}

	stereoWAVPath := filepath.Join(t.TempDir(), "stereo.wav")
	// 0.3s of stereo at 8000 Hz = 2400 frames = 4800 int16 = 9600 bytes (enough for multiple 100ms buffers)
	stereoSamples := make([]byte, 9600)
	if err := os.WriteFile(stereoWAVPath, buildWAV(makePCMFmt(2, 8000), nil, struct {
		id   string
		data []byte
	}{"data", stereoSamples}), 0o644); err != nil {
		t.Fatal(err)
	}

	// OpenStream OpenAL error paths
	openalErr = failOnCallN(1)
	if s := drv.OpenStream(monoWAVPath); s != 0 {
		t.Fatalf("expected OpenStream fail on call 1, got %v", s)
	}
	openalErr = failOnCallN(2)
	if s := drv.OpenStream(monoWAVPath); s != 0 {
		t.Fatalf("expected OpenStream fail on call 2, got %v", s)
	}
	openalErr = openal.Err

	stMono := drv.OpenStream(monoWAVPath)
	if stMono == 0 {
		t.Fatal("OpenStream mono failed")
	}
	stStereo := drv.OpenStream(stereoWAVPath)
	if stStereo == 0 {
		t.Fatal("OpenStream stereo failed")
	}

	if stMono.Status() != 2 {
		t.Fatalf("initial stream status=%d want 2", stMono.Status())
	}
	// Pause on a non-playing stream leaves status as SMP_DONE (2).
	stMono.Pause(true)
	if stMono.Status() != 2 {
		t.Fatalf("paused done stream status=%d want 2", stMono.Status())
	}
	stMono.SetVolume(90)
	stMono.Start()
	if stMono.Status() != 4 {
		t.Fatalf("playing stream status=%d want 4", stMono.Status())
	}
	stMono.Pause(true)
	if stMono.Status() != 8 {
		t.Fatalf("paused stream status=%d want 8 (SMP_STOPPED)", stMono.Status())
	}
	stMono.Pause(false)
	if stMono.Status() != 4 {
		t.Fatalf("unpaused stream status=%d want 4 (SMP_PLAYING)", stMono.Status())
	}

	// Exercise stream.work() OpenAL error branches (SetDataInt16 & QueueBuffer).
	asm := stMono.get()
	openalErr = failOnCallN(2) // 1=Geti in unqueueBuffers, 2=SetDataInt16
	asm.d.mu.Lock()
	asm.work()
	asm.d.mu.Unlock()

	stMono.SetPosition(0)
	stMono.Start()
	openalErr = failOnCallN(3) // 1=Geti, 2=SetDataInt16, 3=QueueBuffer
	asm.d.mu.Lock()
	asm.work()
	asm.d.mu.Unlock()
	openalErr = openal.Err
	// Detach buffer queued during injected QueueBuffer error test.
	asm.source.Stop()
	asm.source.SetBuffer(0)
	_ = openal.Err()

	// Now play mono stream to EOF cleanly (also hits offset==0 break on next loop iteration).
	stMono.SetPosition(0)
	stMono.Start()
	asm.d.mu.Lock()
	asm.work()
	asm.d.mu.Unlock()
	// Calling work() when already at EOF and playing hits offset==0 break immediately.
	stMono.Start()
	asm.d.mu.Lock()
	asm.work()
	asm.d.mu.Unlock()
	if stMono.Position() <= 0 {
		t.Fatalf("expected positive stream position, got %d", stMono.Position())
	}

	// Play stereo stream so channels != 1 (FormatStereo16) and s.playing && state != openal.Playing -> Play().
	stStereo.Start()
	ass := stStereo.get()
	ass.d.mu.Lock()
	ass.work()
	ass.d.mu.Unlock()

	// Pause and resume while the OpenAL source is actively playing (covers openal.Paused -> Play()).
	stStereo.Pause(true)
	if stStereo.Status() != 8 {
		t.Fatalf("paused playing stereo stream status=%d want 8", stStereo.Status())
	}
	stStereo.Pause(false)
	if stStereo.Status() != 4 {
		t.Fatalf("resumed stereo stream status=%d want 4", stStereo.Status())
	}

	// Wait for stereo stream's first 100ms buffer to finish playing and test audioStream.unqueueBuffers!
	deadline = time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) {
		if ass.source.Geti(openal.AlBuffersProcessed) > 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if processed := ass.source.Geti(openal.AlBuffersProcessed); processed == 0 {
		t.Fatal("expected stereo stream to have at least 1 processed OpenAL buffer")
	}
	openalErr = failOnCallN(1)
	ass.unqueueBuffers()
	openalErr = failOnCallN(2)
	ass.unqueueBuffers()
	openalErr = openal.Err
	ass.unqueueBuffers()

	// --- Timers & Serve ---
	var timerTicks int32
	tm := RegisterTimer(func(u uint32) {
		atomic.AddInt32(&timerTicks, 1)
	})
	if tm == 0 {
		t.Fatal("RegisterTimer failed")
	}
	tm.SetFrequency(200) // 5ms period
	tm.Start()
	tm.Start() // restart covers if t.t != nil branch

	// Serve immediately (likely default branch on freshly started tickers).
	Serve()
	// Wait > 60ms so both driver ticker (50ms) and timer ticker (5ms) fire!
	time.Sleep(65 * time.Millisecond)
	Serve()
	if atomic.LoadInt32(&timerTicks) == 0 {
		t.Fatal("expected timer callback to fire via Serve()")
	}

	// Keep tm alive across Shutdown() so Shutdown stops active timers too.
	Shutdown()

	// Timer Stop and Release.
	tm.Stop()
	tm.Release()
	// Timer with nil ticker Stop & Release.
	tm2 := RegisterTimer(func(uint32) {})
	tm2.Stop()
	tm2.Release()

	// Stream Close & Sample Release.
	if err := stMono.Close(); err != nil {
		t.Fatalf("Close mono stream: %v", err)
	}
	// Closing an already-closed stream is a safe no-op.
	if err := stMono.Close(); err != nil {
		t.Fatalf("second Close mono stream: %v", err)
	}
	if err := stStereo.Close(); err != nil {
		t.Fatalf("Close stereo stream: %v", err)
	}
	smp.Release()
	// Release again (not in map) exercises v == nil path safely.
	smp.Release()

	if err := drv.Close(); err != nil {
		t.Fatalf("Driver.Close: %v", err)
	}
}

func TestOpenALStreamAndSampleCleanupNoSourceLeak(t *testing.T) {
	setupAILTest(t)
	isE2E = func() bool { return false }

	drv := WaveOutOpen()
	if drv == 0 {
		t.Fatal("WaveOutOpen failed")
	}
	defer drv.Close()

	wavPath := filepath.Join(t.TempDir(), "loop.wav")
	pcmData := make([]byte, 4096)
	if err := os.WriteFile(wavPath, buildWAV(makePCMFmt(2, 22050), nil, struct {
		id   string
		data []byte
	}{"data", pcmData}), 0o644); err != nil {
		t.Fatal(err)
	}

	// Open, queue audio, and close more streams than OpenAL Soft's default 256-source cap.
	for i := 0; i < 300; i++ {
		st := drv.OpenStream(wavPath)
		if st == 0 {
			t.Fatalf("OpenStream failed at iteration %d (OpenAL source leak?)", i)
		}
		st.Start()
		as := st.get()
		as.d.mu.Lock()
		as.work()
		as.d.mu.Unlock()
		if err := st.Close(); err != nil {
			t.Fatalf("Close failed at iteration %d: %v", i, err)
		}
		if err := openal.Err(); err != nil {
			t.Fatalf("OpenAL error after stream Close at iteration %d: %v", i, err)
		}
	}

	d := drv.get()
	if d.streamHead != nil {
		t.Fatal("expected streamHead to be empty after closing all streams")
	}
	audioStreams.RLock()
	nStreams := len(audioStreams.byHandle)
	audioStreams.RUnlock()
	if nStreams != 0 {
		t.Fatalf("expected 0 streams in byHandle, got %d", nStreams)
	}

	// Also verify Sample.Release frees OpenAL sources/buffers and unlinks from sampleHead
	// (including non-head entries).
	s1 := drv.AllocateSample()
	s2 := drv.AllocateSample()
	if s1 == 0 || s2 == 0 {
		t.Fatal("AllocateSample failed")
	}
	s1.Release() // non-head unlink
	s2.Release() // head unlink
	for i := 0; i < 300; i++ {
		s := drv.AllocateSample()
		if s == 0 {
			t.Fatalf("AllocateSample failed at iteration %d", i)
		}
		s.Release()
		if err := openal.Err(); err != nil {
			t.Fatalf("OpenAL error after sample Release at iteration %d: %v", i, err)
		}
	}
	if d.sampleHead != nil {
		t.Fatal("expected sampleHead to be empty after releasing all samples")
	}
	audioSamples.RLock()
	nSamples := len(audioSamples.byHandle)
	audioSamples.RUnlock()
	if nSamples != 0 {
		t.Fatalf("expected 0 samples in byHandle, got %d", nSamples)
	}
}
