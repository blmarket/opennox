//go:build !server

package noxmovie

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/opennox/libs/client/seat"
	"github.com/opennox/libs/noximage"
	"github.com/opennox/vqa-decode/movies"
	"github.com/timshannon/go-openal/openal"
	"github.com/youpy/go-wav"

	"github.com/opennox/opennox/v1/client/audio/ail"
	"github.com/opennox/opennox/v1/client/render"
	"github.com/opennox/opennox/v1/internal/alloc/handles"
)

func init() {
	if os.Getenv("ALSOFT_DRIVERS") == "" {
		_ = os.Setenv("ALSOFT_DRIVERS", "null")
	}
	handles.Init()
}

type bytesReadSeekCloser struct {
	*bytes.Reader
	closed atomic.Bool
}

func (b *bytesReadSeekCloser) Close() error {
	b.closed.Store(true)
	return nil
}

type mockSurface struct {
	sz       image.Point
	updates  atomic.Int32
	draws    atomic.Int32
	destroys atomic.Int32
}

func (s *mockSurface) Size() image.Point             { return s.sz }
func (s *mockSurface) Update(data *noximage.Image16) { s.updates.Add(1) }
func (s *mockSurface) Draw(vp image.Rectangle)       { s.draws.Add(1) }
func (s *mockSurface) Destroy()                      { s.destroys.Add(1) }

type mockSeat struct {
	mu           sync.Mutex
	sz           image.Point
	inputs       seat.InputConfig
	replaceCalls int
	presents     atomic.Int32
	onInputTick  func()
}

func newMockSeat() *mockSeat {
	return &mockSeat{sz: image.Pt(16, 16)}
}

func (m *mockSeat) ScreenSize() image.Point          { return m.sz }
func (m *mockSeat) ScreenMaxSize() image.Point       { return m.sz }
func (m *mockSeat) ResizeScreen(sz image.Point)      { m.sz = sz }
func (m *mockSeat) SetScreenMode(seat.ScreenMode)    {}
func (m *mockSeat) SetGamma(float32)                 {}
func (m *mockSeat) OnScreenResize(func(image.Point)) {}
func (m *mockSeat) NewSurface(sz image.Point, filter bool) seat.Surface {
	return &mockSurface{sz: sz}
}
func (m *mockSeat) Clear()   {}
func (m *mockSeat) Present() { m.presents.Add(1) }
func (m *mockSeat) InputTick() {
	m.mu.Lock()
	fn := m.onInputTick
	m.mu.Unlock()
	if fn != nil {
		fn()
	}
}
func (m *mockSeat) ReplaceInputs(cfg seat.InputConfig) seat.InputConfig {
	m.mu.Lock()
	defer m.mu.Unlock()
	old := m.inputs
	m.inputs = cfg
	m.replaceCalls++
	return old
}
func (m *mockSeat) OnInput(fnc func(ev seat.InputEvent)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.inputs = append(m.inputs, fnc)
}
func (m *mockSeat) SetTextInput(bool) {}
func (m *mockSeat) Close() error      { return nil }

func (m *mockSeat) emit(ev seat.InputEvent) {
	m.mu.Lock()
	cbs := append([]func(seat.InputEvent){}, m.inputs...)
	m.mu.Unlock()
	for _, cb := range cbs {
		cb(ev)
	}
}

// buildSyntheticVQA constructs a minimal valid VQA stream in memory.
// Each frame contains an SND2 audio chunk and a VQFR video chunk (CBF0 + VPTR).
func buildSyntheticVQA(fps, sampleRate uint16, numFrames, sndBytesPerFrame int) []byte {
	var body bytes.Buffer

	writeChunk := func(dst *bytes.Buffer, id string, payload []byte) {
		if dst.Len()%2 == 1 {
			dst.WriteByte(0)
		}
		dst.WriteString(id)
		_ = binary.Write(dst, binary.BigEndian, uint32(len(payload)))
		dst.Write(payload)
	}

	hdr := movies.VqaHeader{
		Id:            [8]byte{'W', 'V', 'Q', 'A', 'V', 'Q', 'H', 'D'},
		StartPos:      42,
		Version:       2,
		FramesCount:   uint16(numFrames),
		SizeX:         4,
		SizeY:         4,
		BlockSizeX:    4,
		BlockSizeY:    4,
		Fps:           fps,
		ColorsCount:   256,
		MaxChunkSize:  4096,
		SampleRate:    sampleRate,
		ChannelsCount: 2,
		BitsPerSample: 16,
	}
	_ = binary.Write(&body, binary.LittleEndian, &hdr)

	// Build CBF0 (1 block of 4x4 RGB555 pixels = 32 bytes) + VPTR (cmd=3 block 0: 0x6000 LE).
	var vqfr bytes.Buffer
	cbf := make([]byte, 4*4*2)
	for i := 0; i < len(cbf); i += 2 {
		binary.LittleEndian.PutUint16(cbf[i:], 0x7C00) // bright red, alpha opaque
	}
	writeChunk(&vqfr, "CBF0", cbf)
	vptr := []byte{0x00, 0x60} // cmd=3 (draw block 0 ignoring alpha)
	writeChunk(&vqfr, "VPTR", vptr)

	snd := make([]byte, sndBytesPerFrame)
	for i := 0; i < numFrames; i++ {
		if sndBytesPerFrame > 0 {
			writeChunk(&body, "SND2", snd)
		}
		writeChunk(&body, "VQFR", vqfr.Bytes())
	}

	var out bytes.Buffer
	out.WriteString("FORM")
	_ = binary.Write(&out, binary.BigEndian, uint32(body.Len()))
	out.Write(body.Bytes())
	return out.Bytes()
}

func openTestAudioDriver(t *testing.T) ail.Driver {
	t.Helper()
	drv := ail.WaveOutOpen()
	if drv == 0 {
		t.Fatal("ail.WaveOutOpen() returned 0; OpenAL device unavailable")
	}
	t.Cleanup(func() {
		_ = drv.Close()
	})
	return drv
}

func makeStereoSamples(n int) [][2]int16 {
	s := make([][2]int16, n)
	for i := range s {
		v := int16((i % 32) * 16)
		s[i] = [2]int16{v, -v}
	}
	return s
}

func TestDifferentialConvertSampleToData(t *testing.T) {
	if got := convertSampleToData(nil, openal.FormatStereo16); len(got) != 0 {
		t.Fatalf("empty convertSampleToData len = %d, want 0", len(got))
	}

	samples := []wav.Sample{
		{Values: [2]int{0x1234, 0x5678}},
		{Values: [2]int{-1, 0x0102}},
	}

	stereo := convertSampleToData(samples, openal.FormatStereo16)
	wantStereo := []byte{
		0x34, 0x12, 0x78, 0x56,
		0xFF, 0xFF, 0x02, 0x01,
	}
	if !bytes.Equal(stereo, wantStereo) {
		t.Fatalf("stereo = %x, want %x", stereo, wantStereo)
	}

	mono := convertSampleToData(samples, openal.FormatMono16)
	// Legacy mono branch copies output[i*2], output[i*2+1] into right channel bytes.
	wantMono := []byte{
		0x34, 0x12, 0x34, 0x12,
		0xFF, 0xFF, 0x34, 0x12,
	}
	if !bytes.Equal(mono, wantMono) {
		t.Fatalf("mono = %x, want %x", mono, wantMono)
	}
}

func TestDifferentialNewPlayerErrorsAndInputHandlers(t *testing.T) {
	ms := newMockSeat()
	drv := openTestAudioDriver(t)

	// 1) NewPlayer on missing file fails.
	if _, err := NewPlayer(filepath.Join(t.TempDir(), "missing.vqa"), ms, drv); err == nil {
		t.Fatal("NewPlayer on missing file succeeded, want error")
	}

	// 2) NewPlayerWithHandle on corrupt VQA fails.
	badHandle := &bytesReadSeekCloser{Reader: bytes.NewReader([]byte("NOT_A_VQA"))}
	if _, err := NewPlayerWithHandle(badHandle, ms, drv); err == nil {
		t.Fatal("NewPlayerWithHandle on corrupt data succeeded, want error")
	}

	vqaBytes := buildSyntheticVQA(500, 22050, 2, 16)

	// 3) NewPlayerWithHandle when renderer creation fails.
	rendErr := errors.New("renderer init failed")
	origNewRenderer := newRenderer
	t.Cleanup(func() { newRenderer = origNewRenderer })
	newRenderer = func(sc seat.Screen) (*render.Renderer, error) {
		return nil, rendErr
	}
	if _, err := NewPlayerWithHandle(&bytesReadSeekCloser{Reader: bytes.NewReader(vqaBytes)}, ms, drv); !errors.Is(err, rendErr) {
		t.Fatalf("renderer error = %v, want %v", err, rendErr)
	}
	newRenderer = origNewRenderer

	// 4) NewPlayerWithHandle when audioDrv.AllocateSample() returns 0 (driver 0).
	if plr, _ := NewPlayerWithHandle(&bytesReadSeekCloser{Reader: bytes.NewReader(vqaBytes)}, ms, ail.Driver(0)); plr != nil {
		t.Fatalf("expected nil player when audioDrv == 0, got %+v", plr)
	}

	// 5) NewPlayer from a real temp file + SetAudioGain + input events + idempotent Close.
	vqaPath := filepath.Join(t.TempDir(), "test.vqa")
	if err := os.WriteFile(vqaPath, vqaBytes, 0o600); err != nil {
		t.Fatal(err)
	}

	testInputClose := func(name string, nonCloseEv, closeEv seat.InputEvent) {
		t.Helper()
		s := newMockSeat()
		origCalled := false
		s.OnInput(func(seat.InputEvent) { origCalled = true })

		plr, err := NewPlayer(vqaPath, s, drv)
		if err != nil {
			t.Fatalf("%s: NewPlayer: %v", name, err)
		}
		plr.SetAudioGain(0.5)
		if plr.audioGain != 0.5 {
			t.Fatalf("%s: audioGain = %v, want 0.5", name, plr.audioGain)
		}

		// Non-closing event must not close player.
		s.emit(nonCloseEv)
		select {
		case <-plr.stop:
			t.Fatalf("%s: non-close event closed player", name)
		default:
		}

		// Closing event must close player and restore original input config.
		s.emit(closeEv)
		select {
		case <-plr.stop:
		default:
			t.Fatalf("%s: close event did not close player", name)
		}

		// Second Close() hits early-return guard.
		plr.Close()

		// Restored original input handler should fire now.
		s.emit(seat.WindowFocused)
		if !origCalled {
			t.Fatalf("%s: original input config was not restored on Close", name)
		}
	}

	testInputClose("window", seat.WindowFocused, seat.WindowClosed)
	testInputClose("keyboard", &seat.KeyboardEvent{Pressed: false}, &seat.KeyboardEvent{Pressed: true})
	testInputClose("mouse", &seat.MouseButtonEvent{Pressed: false}, &seat.MouseButtonEvent{Pressed: true})

	// Optional sanity check against real game movie if available locally.
	realMovie := "/home/blmarket/proj/nox-data/MOVIES/WWLOGO.VQA"
	if _, err := os.Stat(realMovie); err == nil {
		s := newMockSeat()
		plr, err := NewPlayer(realMovie, s, drv)
		if err != nil {
			t.Fatalf("NewPlayer(WWLOGO.VQA): %v", err)
		}
		frame, samples, err := plr.movie.DecodeNextFrame()
		if err != nil || frame == nil || len(samples) == 0 {
			t.Fatalf("WWLOGO DecodeNextFrame: frame=%v samples=%d err=%v", frame != nil, len(samples), err)
		}
		plr.Close()
	}
}

func TestDifferentialDecodeBranches(t *testing.T) {
	drv := openTestAudioDriver(t)
	vqaBytes := buildSyntheticVQA(500, 22050, 2, 16)

	// 1) Normal Start() decodes all frames to EOF and closes queue.
	ms := newMockSeat()
	plr, err := NewPlayerWithHandle(&bytesReadSeekCloser{Reader: bytes.NewReader(vqaBytes)}, ms, drv)
	if err != nil {
		t.Fatal(err)
	}
	plr.Start()
	var frames []*Frame
	for fr := range plr.queue {
		frames = append(frames, fr)
	}
	if len(frames) != 2 {
		t.Fatalf("decoded %d frames, want 2", len(frames))
	}
	for i, fr := range frames {
		if fr.Image == nil || fr.Image.Rect != image.Rect(0, 0, 4, 4) {
			t.Fatalf("frame %d rect = %v, want 4x4", i, fr.Image)
		}
		if len(fr.Audio) == 0 {
			t.Fatalf("frame %d audio empty", i)
		}
	}
	plr.Close()

	// 2) decode() top select <-player.stop branch (already stopped).
	plr2, err := NewPlayerWithHandle(&bytesReadSeekCloser{Reader: bytes.NewReader(vqaBytes)}, newMockSeat(), drv)
	if err != nil {
		t.Fatal(err)
	}
	plr2.Close()
	plr2.decode() // returns immediately at top select

	// 3) decode() bottom select <-player.stop branch (queue blocked full).
	plr3, err := NewPlayerWithHandle(&bytesReadSeekCloser{Reader: bytes.NewReader(vqaBytes)}, newMockSeat(), drv)
	if err != nil {
		t.Fatal(err)
	}
	// Replace queue with unbuffered channel so send blocks until stop is closed.
	plr3.queue = make(chan *Frame)
	done := make(chan struct{})
	go func() {
		defer close(done)
		plr3.decode()
	}()
	time.Sleep(10 * time.Millisecond)
	plr3.Close()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("decode() did not exit on stop when queue blocked")
	}
}

func TestDifferentialPlayFullAndEdgeBranches(t *testing.T) {
	drv := openTestAudioDriver(t)
	vqaBytes := buildSyntheticVQA(500, 22050, 1, 16)

	newTestPlayer := func(t *testing.T, fps, sampleRate uint16) (*MoviePlayer, *mockSeat) {
		t.Helper()
		s := newMockSeat()
		data := buildSyntheticVQA(fps, sampleRate, 1, 16)
		plr, err := NewPlayerWithHandle(&bytesReadSeekCloser{Reader: bytes.NewReader(data)}, s, drv)
		if err != nil {
			t.Fatalf("NewPlayerWithHandle: %v", err)
		}
		return plr, s
	}

	// 1) Play() when audioSrc.GetSource() == nil -> closes player and returns immediately.
	//    Releasing the sample removes it from ail's map while keeping the handle valid.
	plrNilSrc, _ := newTestPlayer(t, 500, 22050)
	plrNilSrc.audioSrc.Release()
	plrNilSrc.Play()
	select {
	case <-plrNilSrc.stop:
	default:
		t.Fatal("Play() with nil audio source did not close player")
	}

	// 2) Play() stopped during initial delay select.
	plrInitStop, _ := newTestPlayer(t, 10, 22050) // initial delay = 1s / (10/5) = 500ms
	go func() {
		time.Sleep(15 * time.Millisecond)
		plrInitStop.Close()
	}()
	start := time.Now()
	plrInitStop.Play()
	if elapsed := time.Since(start); elapsed > 300*time.Millisecond {
		t.Fatalf("Play() initial stop took too long: %v", elapsed)
	}

	// 3) Play() audio goroutine exits on <-player.stop while waiting on queue,
	//    and main loop exits on <-player.stop while waiting on framesChan.
	plrIdleStop, _ := newTestPlayer(t, 500, 22050) // initial delay = 10ms
	go func() {
		time.Sleep(30 * time.Millisecond)
		plrIdleStop.Close()
	}()
	plrIdleStop.Play()

	// 3b) Close player directly from InputTick so main loop's select sees <-player.stop
	//     immediately while framesChan is still open and empty.
	plrTickStop, seatTickStop := newTestPlayer(t, 500, 22050)
	seatTickStop.onInputTick = func() {
		plrTickStop.Close()
	}
	plrTickStop.Play()

	// 4) Full playback covering:
	//    - invalid buffer format guard (bits==0 || chans==0 -> continue)
	//    - valid processed OpenAL buffer unqueuing + finishedSamples accounting
	//    - freeBuffers reuse (len(freeBuffers) > 0)
	//    - alSrc.State() != openal.Playing (frame 1) and == openal.Playing (frame 2)
	//    - frame pacing sleep <= 0 (frame 1) and sleep > 0 via time.After (frame 2)
	//    - end-of-stream !ok sleeping timeToSleepBeforeAudioEnd via time.After
	//    - Close() deleting non-empty player.audioBuffers
	plrFull, seatFull := newTestPlayer(t, 500, 22050)
	origBitsChans := bufferBitsAndChannels
	t.Cleanup(func() { bufferBitsAndChannels = origBitsChans })
	var badBufOnce atomic.Bool
	bufferBitsAndChannels = func(b openal.Buffer) (uint32, uint32) {
		if badBufOnce.CompareAndSwap(false, true) {
			return 0, 0
		}
		return origBitsChans(b)
	}

	img := noximage.NewImage16(image.Rect(0, 0, 4, 4))
	go func() {
		// Frame 1: ~20ms of audio (441 stereo samples at 22050 Hz).
		plrFull.queue <- &Frame{Image: img, Audio: makeStereoSamples(441)}
		// Frame 2 sent right away while source is playing: triggers sleep > 0 and alSrc.State()==Playing.
		plrFull.queue <- &Frame{Image: img, Audio: makeStereoSamples(441)}
		// Wait for Frame 1 + Frame 2 to finish playing (~40ms).
		time.Sleep(120 * time.Millisecond)
		// Frame 3: unqueues the two processed buffers (first hits invalid bits==0 guard,
		// second computes samples normally), then reuses a buffer from freeBuffers.
		plrFull.queue <- &Frame{Image: img, Audio: makeStereoSamples(220)}
		close(plrFull.queue)
	}()
	plrFull.Play()
	bufferBitsAndChannels = origBitsChans
	if got := seatFull.presents.Load(); got != 3 {
		t.Fatalf("full playback presented %d frames, want 3", got)
	}
	if len(plrFull.audioBuffers) == 0 {
		t.Fatal("expected audioBuffers to be allocated")
	}
	plrFull.Close()

	// 5) Audio goroutine blocked sending to full framesChan -> exits via <-player.stop.
	//    Use Fps=25 -> initial delay 200ms, cap(framesChan)=25.
	//    Wait: even faster with Fps=50 -> initial delay 100ms, cap(framesChan)=50.
	plrFullChan, seatFullChan := newTestPlayer(t, 50, 22050)
	inTick := make(chan struct{})
	releaseTick := make(chan struct{})
	var tickOnce sync.Once
	seatFullChan.onInputTick = func() {
		tickOnce.Do(func() {
			close(inTick)
			<-releaseTick
		})
	}
	go func() {
		<-inTick
		// Feed cap(framesChan)+2 frames so audio goroutine fills framesChan (50) and blocks on send #51.
		for i := 0; i < 52; i++ {
			select {
			case plrFullChan.queue <- &Frame{Image: img, Audio: makeStereoSamples(16)}:
			case <-plrFullChan.stop:
				return
			}
		}
		// Give audio goroutine a brief moment to block on framesChan <- newFrame.
		time.Sleep(25 * time.Millisecond)
		plrFullChan.Close()
		close(releaseTick)
	}()
	plrFullChan.Play()

	// 6) Main loop interrupted by <-player.stop during end-of-stream timeToSleepBeforeAudioEnd.
	plrEndStop, _ := newTestPlayer(t, 500, 22050)
	go func() {
		// 1 second of audio so timeToSleepBeforeAudioEnd is ~1s.
		plrEndStop.queue <- &Frame{Image: img, Audio: makeStereoSamples(22050)}
		close(plrEndStop.queue)
		time.Sleep(40 * time.Millisecond)
		plrEndStop.Close()
	}()
	start = time.Now()
	plrEndStop.Play()
	if elapsed := time.Since(start); elapsed > 400*time.Millisecond {
		t.Fatalf("end-of-stream stop took too long: %v", elapsed)
	}

	// 7) Main loop interrupted by <-player.stop during frame pacing sleep > 0.
	plrPaceStop, _ := newTestPlayer(t, 500, 22050)
	go func() {
		// Frame 1 has 1s of audio -> Frame 2 will sleep ~1s waiting for expectedPosition.
		plrPaceStop.queue <- &Frame{Image: img, Audio: makeStereoSamples(22050)}
		plrPaceStop.queue <- &Frame{Image: img, Audio: makeStereoSamples(22050)}
		time.Sleep(40 * time.Millisecond)
		plrPaceStop.Close()
	}()
	start = time.Now()
	plrPaceStop.Play()
	if elapsed := time.Since(start); elapsed > 400*time.Millisecond {
		t.Fatalf("frame-pacing stop took too long: %v", elapsed)
	}

	// Verify unused synthetic vqaBytes also opens cleanly with OpenMovieWithHandle.
	if vqa, err := movies.OpenMovieWithHandle(bytes.NewReader(vqaBytes)); err != nil || vqa.Header.Fps != 500 {
		t.Fatalf("OpenMovieWithHandle synthetic: vqa=%v err=%v", vqa, err)
	}
}

func TestMovieSkipNoOpenALInvalidName(t *testing.T) {
	drv := openTestAudioDriver(t)
	_ = openal.Err()

	vqaBytes := buildSyntheticVQA(500, 22050, 30, 512)

	// Start() and Play() after Close() must be safe no-ops.
	plrClosed, err := NewPlayerWithHandle(&bytesReadSeekCloser{Reader: bytes.NewReader(vqaBytes)}, newMockSeat(), drv)
	if err != nil {
		t.Fatalf("NewPlayerWithHandle: %v", err)
	}
	plrClosed.Close()
	plrClosed.Start()
	plrClosed.Play()

	// Write a minimal valid WAV file to verify OpenStream succeeds right after skipping a movie
	// (mirrors music/title.wav opening right after noxlogo.vqa is skipped).
	wavPath := filepath.Join(t.TempDir(), "title.wav")
	var wavBuf bytes.Buffer
	pcm := make([]byte, 2048)
	wavBuf.WriteString("RIFF")
	_ = binary.Write(&wavBuf, binary.LittleEndian, uint32(36+len(pcm)))
	wavBuf.WriteString("WAVEfmt ")
	_ = binary.Write(&wavBuf, binary.LittleEndian, uint32(16))
	_ = binary.Write(&wavBuf, binary.LittleEndian, uint16(1))     // PCM
	_ = binary.Write(&wavBuf, binary.LittleEndian, uint16(2))     // stereo
	_ = binary.Write(&wavBuf, binary.LittleEndian, uint32(22050)) // sample rate
	_ = binary.Write(&wavBuf, binary.LittleEndian, uint32(88200)) // byte rate
	_ = binary.Write(&wavBuf, binary.LittleEndian, uint16(4))     // block align
	_ = binary.Write(&wavBuf, binary.LittleEndian, uint16(16))    // bits per sample
	wavBuf.WriteString("data")
	_ = binary.Write(&wavBuf, binary.LittleEndian, uint32(len(pcm)))
	wavBuf.Write(pcm)
	if err := os.WriteFile(wavPath, wavBuf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 20; i++ {
		s := newMockSeat()
		plr, err := NewPlayerWithHandle(&bytesReadSeekCloser{Reader: bytes.NewReader(vqaBytes)}, s, drv)
		if err != nil {
			t.Fatalf("iter %d: NewPlayerWithHandle: %v", i, err)
		}
		var ticks int
		skipAt := (i % 2) + 1 // skip on 1st or 2nd InputTick (before/after first frame CopyBuffer)
		s.onInputTick = func() {
			ticks++
			if ticks == skipAt {
				// Simulate user pressing a key to skip the movie during playback.
				s.emit(&seat.KeyboardEvent{Pressed: true})
			}
		}
		plr.Start()
		plr.Play()
		plr.Close()

		if err := openal.Err(); err != nil {
			t.Fatalf("iter %d: dangling OpenAL error after skipping movie: %v", i, err)
		}
		st := drv.OpenStream(wavPath)
		if st == 0 {
			t.Fatalf("iter %d: OpenStream failed after skipping movie", i)
		}
		_ = st.Close()
	}
}
