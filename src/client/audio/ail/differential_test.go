//go:build !server

package ail

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestMain(m *testing.M) {
	if os.Getenv("ALSOFT_DRIVERS") == "" {
		_ = os.Setenv("ALSOFT_DRIVERS", "null")
	}
	os.Exit(m.Run())
}

// memReadSeekCloser wraps a bytes.Reader with io.Closer and optional Seek failure.
type memReadSeekCloser struct {
	*bytes.Reader
	closed  bool
	seekErr error
}

func newMemRSC(data []byte) *memReadSeekCloser {
	return &memReadSeekCloser{Reader: bytes.NewReader(data)}
}

func (m *memReadSeekCloser) Close() error {
	m.closed = true
	return nil
}

func (m *memReadSeekCloser) Seek(offset int64, whence int) (int64, error) {
	if m.seekErr != nil {
		return 0, m.seekErr
	}
	return m.Reader.Seek(offset, whence)
}

func buildWAV(fmtBody []byte, extraAfterFmt []byte, chunks ...struct {
	id   string
	data []byte
}) []byte {
	var body bytes.Buffer
	body.WriteString("WAVE")
	body.WriteString("fmt ")
	_ = binary.Write(&body, binary.LittleEndian, uint32(len(fmtBody)))
	body.Write(fmtBody)
	body.Write(extraAfterFmt)
	for _, c := range chunks {
		body.WriteString(c.id)
		_ = binary.Write(&body, binary.LittleEndian, uint32(len(c.data)))
		body.Write(c.data)
	}
	var out bytes.Buffer
	out.WriteString("RIFF")
	_ = binary.Write(&out, binary.LittleEndian, uint32(body.Len()))
	out.Write(body.Bytes())
	return out.Bytes()
}

func makePCMFmt(channels uint16, rate uint32) []byte {
	var b bytes.Buffer
	_ = binary.Write(&b, binary.LittleEndian, uint16(0x01))            // PCM
	_ = binary.Write(&b, binary.LittleEndian, channels)                // channels
	_ = binary.Write(&b, binary.LittleEndian, rate)                    // sample rate
	_ = binary.Write(&b, binary.LittleEndian, rate*uint32(channels)*2) // avgBytesPerSec
	_ = binary.Write(&b, binary.LittleEndian, channels*2)              // blockAlign
	_ = binary.Write(&b, binary.LittleEndian, uint16(16))              // bitsPerSample
	return b.Bytes()
}

func makeADPCMFmt(channels uint16, rate uint32, blockAlign uint16) []byte {
	var b bytes.Buffer
	_ = binary.Write(&b, binary.LittleEndian, uint16(0x11)) // IMA ADPCM
	_ = binary.Write(&b, binary.LittleEndian, channels)
	_ = binary.Write(&b, binary.LittleEndian, rate)
	_ = binary.Write(&b, binary.LittleEndian, rate*uint32(channels)/2)
	_ = binary.Write(&b, binary.LittleEndian, blockAlign)
	_ = binary.Write(&b, binary.LittleEndian, uint16(4))
	return b.Bytes()
}

func makeADPCMFact(samples uint32) []byte {
	var b bytes.Buffer
	b.WriteString("fact")
	_ = binary.Write(&b, binary.LittleEndian, uint32(4))
	_ = binary.Write(&b, binary.LittleEndian, samples)
	return b.Bytes()
}

func makeMP3Fmt(channels uint16, rate uint32) []byte {
	var b bytes.Buffer
	_ = binary.Write(&b, binary.LittleEndian, uint16(0x55)) // MP3
	_ = binary.Write(&b, binary.LittleEndian, channels)
	_ = binary.Write(&b, binary.LittleEndian, rate)
	_ = binary.Write(&b, binary.LittleEndian, uint32(16000))
	_ = binary.Write(&b, binary.LittleEndian, uint16(1))
	_ = binary.Write(&b, binary.LittleEndian, uint16(0))   // bitsPerSample
	_ = binary.Write(&b, binary.LittleEndian, uint16(12))  // size
	_ = binary.Write(&b, binary.LittleEndian, uint16(1))   // id
	_ = binary.Write(&b, binary.LittleEndian, uint32(2))   // flags
	_ = binary.Write(&b, binary.LittleEndian, uint16(417)) // blockSize
	_ = binary.Write(&b, binary.LittleEndian, uint16(1))   // framesPerBlock
	_ = binary.Write(&b, binary.LittleEndian, uint16(0))   // codecDelay
	return b.Bytes()
}

func TestDifferentialWAVAndPCM(t *testing.T) {
	t.Run("openWav_nonexistent", func(t *testing.T) {
		_, err := openWav(filepath.Join(t.TempDir(), "missing.wav"))
		if err == nil {
			t.Fatal("expected error for missing wav file")
		}
	})

	t.Run("header_validation_errors", func(t *testing.T) {
		cases := []struct {
			name string
			data []byte
		}{
			{"short_header", []byte("RIFF1234")},
			{"bad_magic", []byte("XXXX\x24\x00\x00\x00WAVEfmt \x10\x00\x00\x00")},
			{"bad_wave", []byte("RIFF\x24\x00\x00\x00NOPEfmt \x10\x00\x00\x00")},
			{"bad_fmt", []byte("RIFF\x24\x00\x00\x00WAVExxxx\x10\x00\x00\x00")},
			{"fmt_too_small", []byte("RIFF\x24\x00\x00\x00WAVEfmt \x08\x00\x00\x00")},
			{"fmt_too_large", []byte("RIFF\x24\x00\x00\x00WAVEfmt \x01\x01\x00\x00")},
			{"fmt_truncated", []byte("RIFF\x24\x00\x00\x00WAVEfmt \x10\x00\x00\x00\x01\x00")},
			{"unsupported_format", buildWAV(func() []byte {
				b := makePCMFmt(1, 22050)
				binary.LittleEndian.PutUint16(b[0:2], 0x99)
				return b
			}(), nil)},
			{"mp3_short_fmt", buildWAV(func() []byte {
				b := makePCMFmt(1, 22050)
				binary.LittleEndian.PutUint16(b[0:2], 0x55)
				return b
			}(), nil)},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				rsc := newMemRSC(tc.data)
				_, err := newWavReader(rsc, tc.name)
				if err == nil {
					t.Fatalf("%s: expected error", tc.name)
				}
				if !rsc.closed {
					t.Fatalf("%s: expected underlying reader to be closed on error", tc.name)
				}
			})
		}
	})

	t.Run("pcm_multi_chunk_roundtrip_and_helpers", func(t *testing.T) {
		samples := []int16{0, 1234, -5678, 32767, -32768, 42}
		var pcm1, pcm2 bytes.Buffer
		for _, s := range samples[:4] {
			_ = binary.Write(&pcm1, binary.LittleEndian, s)
		}
		for _, s := range samples[4:] {
			_ = binary.Write(&pcm2, binary.LittleEndian, s)
		}

		wavData := buildWAV(
			makePCMFmt(2, 22050),
			nil,
			struct {
				id   string
				data []byte
			}{"JUNK", []byte{1, 2, 3, 4}},
			struct {
				id   string
				data []byte
			}{"data", pcm1.Bytes()},
			struct {
				id   string
				data []byte
			}{"LIST", []byte{5, 6}},
			struct {
				id   string
				data []byte
			}{"data", pcm2.Bytes()},
		)

		tmpPath := filepath.Join(t.TempDir(), "test_pcm.wav")
		if err := os.WriteFile(tmpPath, wavData, 0o644); err != nil {
			t.Fatal(err)
		}

		r, err := openWav(tmpPath)
		if err != nil {
			t.Fatalf("openWav: %v", err)
		}
		defer r.Close()

		if r.Name() != tmpPath {
			t.Fatalf("Name=%q want %q", r.Name(), tmpPath)
		}
		if r.Format() != "WAV+PCM" {
			t.Fatalf("Format=%q want WAV+PCM", r.Format())
		}
		if r.Channels() != 2 || r.SampleRate() != 22050 {
			t.Fatalf("channels=%d rate=%d", r.Channels(), r.SampleRate())
		}
		if r.Position() != 0 {
			t.Fatalf("initial Position=%d", r.Position())
		}

		// Decode first chunk in two small calls to exercise cap(d.buf) >= n reuse.
		out := make([]int16, 2)
		n, ok := r.Decode(out)
		if !ok || n != 2 || out[0] != 0 || out[1] != 1234 {
			t.Fatalf("decode 1: n=%d ok=%v out=%v", n, ok, out)
		}
		n, ok = r.Decode(out)
		if !ok || n != 2 || out[0] != -5678 || out[1] != 32767 {
			t.Fatalf("decode 2: n=%d ok=%v out=%v", n, ok, out)
		}
		if r.Position() != 2 {
			t.Fatalf("Position=%d want 2", r.Position())
		}

		// Decode second data chunk with larger buffer so len(data) > sz trims data.
		bigOut := make([]int16, 16)
		n, ok = r.Decode(bigOut)
		if !ok || n != 2 || bigOut[0] != -32768 || bigOut[1] != 42 {
			t.Fatalf("decode 3: n=%d ok=%v out=%v", n, ok, bigOut[:n])
		}
		if r.Position() != 3 {
			t.Fatalf("Position=%d want 3", r.Position())
		}

		// Next decode hits EOF.
		n, ok = r.Decode(bigOut)
		if ok || n != 0 {
			t.Fatalf("expected EOF, got n=%d ok=%v", n, ok)
		}

		// Seek resets back to beginning and allows decoding again.
		r.Seek(0)
		if r.Position() != 0 {
			t.Fatalf("Position after Seek=%d", r.Position())
		}
		n, ok = r.Decode(out)
		if !ok || n != 2 || out[0] != 0 || out[1] != 1234 {
			t.Fatalf("decode after Seek: n=%d ok=%v out=%v", n, ok, out)
		}

		// Skip <= 0 is a no-op; Skip past remaining makes Remaining() clamp to 0.
		rem := r.Remaining()
		r.Skip(0)
		r.Skip(-5)
		if r.Remaining() != rem {
			t.Fatalf("Skip(<=0) changed Remaining from %d to %d", rem, r.Remaining())
		}
		r.Skip(rem + 10)
		if r.Remaining() != 0 {
			t.Fatalf("expected Remaining=0 after overskip, got %d", r.Remaining())
		}
	})

	t.Run("chunk_edge_cases_and_errors", func(t *testing.T) {
		// 1. Zero-size data chunk returns io.EOF on Read.
		wavZero := buildWAV(makePCMFmt(1, 8000), nil, struct {
			id   string
			data []byte
		}{"data", nil})
		r, err := newWavReader(newMemRSC(wavZero), "zero.wav")
		if err != nil {
			t.Fatal(err)
		}
		var b [4]byte
		n, err := r.Read(b[:])
		if n != 0 || err != io.EOF {
			t.Fatalf("zero data chunk Read: n=%d err=%v", n, err)
		}
		r.Close()

		// 2. Trailing partial chunk header (< 8 bytes) returns non-EOF error in NextChunk.
		wavTrunc := append(buildWAV(makePCMFmt(1, 8000), nil), 'd', 'a', 't')
		r2, err := newWavReader(newMemRSC(wavTrunc), "trunc.wav")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := r2.NextChunk(); !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Fatalf("expected ErrUnexpectedEOF, got %v", err)
		}
		r2.Close()

		// 3. Seek error while skipping non-data chunk.
		wavSkip := buildWAV(makePCMFmt(1, 8000), nil, struct {
			id   string
			data []byte
		}{"JUNK", []byte{1, 2, 3, 4}})
		rsc := newMemRSC(wavSkip)
		r3, err := newWavReader(rsc, "seekerr.wav")
		if err != nil {
			t.Fatal(err)
		}
		rsc.seekErr = errors.New("boom seek")
		if _, err := r3.NextChunk(); err == nil {
			t.Fatal("expected seek error from NextChunk")
		}
		r3.Close()
	})
}

func makeMonoADPCMBlock(predictor int16, index byte, nibbles []byte) []byte {
	block := make([]byte, 4+len(nibbles))
	binary.LittleEndian.PutUint16(block[0:2], uint16(predictor))
	block[2] = index
	block[3] = 0
	copy(block[4:], nibbles)
	return block
}

func makeStereoADPCMBlock(lpred int16, lidx byte, rpred int16, ridx byte, groups int) []byte {
	block := make([]byte, 8+groups*8)
	binary.LittleEndian.PutUint16(block[0:2], uint16(lpred))
	block[2] = lidx
	binary.LittleEndian.PutUint16(block[4:6], uint16(rpred))
	block[6] = ridx
	for g := 0; g < groups; g++ {
		off := 8 + g*8
		for j := 0; j < 4; j++ {
			block[off+j] = byte((g*4+j)&0x0F) | byte(((g*4+j+8)&0x0F)<<4)
			block[off+4+j] = byte((g*4+j+4)&0x0F) | byte(((g*4+j+12)&0x0F)<<4)
		}
	}
	return block
}

func TestDifferentialADPCM(t *testing.T) {
	t.Run("header_errors", func(t *testing.T) {
		// Truncated fact chunk
		w1 := buildWAV(makeADPCMFmt(1, 22050, 16), []byte("fact"))
		if _, err := newWavReader(newMemRSC(w1), "trunc_fact.wav"); err == nil {
			t.Fatal("expected error for truncated fact")
		}
		// Wrong section name instead of fact
		w2 := buildWAV(makeADPCMFmt(1, 22050, 16), []byte("xxxx\x04\x00\x00\x00\x10\x00\x00\x00"))
		if _, err := newWavReader(newMemRSC(w2), "bad_fact.wav"); err == nil {
			t.Fatal("expected error for bad fact tag")
		}
		// Wrong fact size (!= 4)
		w3 := buildWAV(makeADPCMFmt(1, 22050, 16), []byte("fact\x08\x00\x00\x00\x10\x00\x00\x00"))
		if _, err := newWavReader(newMemRSC(w3), "bad_fact_sz.wav"); err == nil {
			t.Fatal("expected error for bad fact size")
		}
	})

	t.Run("primitives_saturation_and_nibbles", func(t *testing.T) {
		if sat16(-40000) != -32768 || sat16(40000) != 32767 || sat16(123) != 123 {
			t.Fatal("sat16 mismatch")
		}
		if satindex(-5) != 0 || satindex(100) != 88 || satindex(42) != 42 {
			t.Fatal("satindex mismatch")
		}
		// Positive and negative saturation via decodeNibble across all bit flags (1,2,4,8).
		if got := decodeNibble(32000, 0x07, 88); got != 32767 {
			t.Fatalf("expected positive clamp 32767, got %d", got)
		}
		if got := decodeNibble(-32000, 0x0F, 88); got != -32768 {
			t.Fatalf("expected negative clamp -32768, got %d", got)
		}
		// Verify mono decode hits index clamping at 0 and 88 and all nibble values.
		mono := makeMonoADPCMBlock(0, 0, []byte{0x00, 0x77, 0x77, 0xFF, 0x8F, 0x12, 0x34, 0x56})
		out := decodeADPCMMono(nil, mono)
		if len(out) != 1+2*8 {
			t.Fatalf("mono decoded len=%d want 17", len(out))
		}
		// Stereo decode.
		stereo := makeStereoADPCMBlock(100, 10, -100, 80, 2)
		sout := decodeADPCMStereo(nil, stereo)
		if len(sout) != 2+2*16 {
			t.Fatalf("stereo decoded len=%d want 34", len(sout))
		}
	})

	t.Run("mono_stream_decode_seek_and_buffer_shift", func(t *testing.T) {
		// Block size = 12 bytes -> 4 header + 8 data bytes -> 17 samples per block (samplesPerBlock formula in Seek = (12/1 - 4)*2 = 16).
		b1 := makeMonoADPCMBlock(100, 5, []byte{0x12, 0x34, 0x56, 0x78, 0x9A, 0xBC, 0xDE, 0xF0})
		b2 := makeMonoADPCMBlock(-200, 20, []byte{0x01, 0x23, 0x45, 0x67, 0x89, 0xAB, 0xCD, 0xEF})
		b3 := makeMonoADPCMBlock(300, 15, []byte{0x11, 0x22, 0x33, 0x44, 0x55, 0x66, 0x77, 0x88})

		// Put 2 blocks in chunk 1, 1 block in chunk 2; total fact samples = 40 (clamping last block).
		chunk1 := append(append([]byte(nil), b1...), b2...)
		wavData := buildWAV(
			makeADPCMFmt(1, 22050, 12),
			makeADPCMFact(40),
			struct {
				id   string
				data []byte
			}{"data", chunk1},
			struct {
				id   string
				data []byte
			}{"data", b3},
		)

		r, err := newWavReader(newMemRSC(wavData), "mono_adpcm.wav")
		if err != nil {
			t.Fatalf("newWavReader: %v", err)
		}
		defer r.Close()

		if r.Format() != "WAV+ADPCM" || r.Channels() != 1 || r.SampleRate() != 22050 {
			t.Fatalf("unexpected metadata: %s ch=%d rate=%d", r.Format(), r.Channels(), r.SampleRate())
		}

		out := make([]int16, 64)
		total := 0
		for {
			n, ok := r.Decode(out)
			if !ok {
				break
			}
			total += n
		}
		if total != 40 || r.Position() != 40 {
			t.Fatalf("decoded total=%d pos=%d want 40", total, r.Position())
		}

		// Decoding again when position >= samples returns (0, false).
		if n, ok := r.Decode(out); ok || n != 0 {
			t.Fatalf("expected (0,false) at end, got (%d,%v)", n, ok)
		}

		// Seek into chunk 1 (blocks < chunkBlocks).
		r.Seek(16)
		if r.Position() != 16 {
			t.Fatalf("Seek(16) pos=%d want 16", r.Position())
		}
		// Seek across chunk 1 into chunk 2 (hits else branch skipping whole chunk 1) and beyond EOF (csz == 0).
		r.Seek(1000)
		if r.Position() != 48 {
			t.Fatalf("Seek(1000) pos=%d want 48", r.Position())
		}

		// Exercise pre-buffered shift branch (d.buffered > blockSize).
		d := r.dec.(*adpcmDecoder)
		d.position = 0
		copy(d.buffer[:12], b1)
		copy(d.buffer[12:16], b2[:4])
		d.buffered = 16
		n, ok := d.Decode(out)
		if !ok || n != 17 || d.buffered != 4 {
			t.Fatalf("pre-buffered decode: n=%d ok=%v buffered=%d", n, ok, d.buffered)
		}
	})

	t.Run("stereo_and_empty_data_eof", func(t *testing.T) {
		sb := makeStereoADPCMBlock(50, 2, -50, 4, 1) // 16 bytes
		wavData := buildWAV(
			makeADPCMFmt(2, 22050, uint16(len(sb))),
			makeADPCMFact(100), // more than available data so ChunkSize hits 0
			struct {
				id   string
				data []byte
			}{"data", sb},
		)
		r, err := newWavReader(newMemRSC(wavData), "stereo_adpcm.wav")
		if err != nil {
			t.Fatal(err)
		}
		defer r.Close()

		out := make([]int16, 64)
		n, ok := r.Decode(out)
		if !ok || n != 18 {
			t.Fatalf("stereo decode 1: n=%d ok=%v want 18", n, ok)
		}
		// Second decode sees remaining == 0 and returns (0, false).
		n, ok = r.Decode(out)
		if ok || n != 0 {
			t.Fatalf("stereo decode 2: expected EOF, got n=%d ok=%v", n, ok)
		}
	})
}

func TestDifferentialMP3DecoderWrapper(t *testing.T) {
	// Build a WAV+MP3 containing multiple valid synthetic MPEG-1 Layer 3 frames so that
	// buffer compaction (bufOff >= len(buf)/2), looping past a non-Layer-3 frame, Seek, and EOF are all exercised.
	frame := buildMinimalL3Frame(l3FrameSpec{
		mpeg1:       true,
		sampleRate:  0, // 44100 Hz
		bitrateIdx:  9, // 128 kbps -> 417 bytes
		mono:        true,
		bigValues:   0,
		count1Table: 0,
	})
	// Repeat enough frames to exceed len(mp3Decoder.buf) = 49152 bytes (130 frames ~ 54KB)
	// plus a short non-MP3 prefix so mp3dFindFrame skips leading junk.
	var payload bytes.Buffer
	payload.Write([]byte("JUNK"))
	for i := 0; i < 130; i++ {
		payload.Write(frame)
	}

	wavData := buildWAV(
		makeMP3Fmt(1, 44100),
		nil,
		struct {
			id   string
			data []byte
		}{"data", payload.Bytes()},
	)

	r, err := newWavReader(newMemRSC(wavData), "synth_mp3.wav")
	if err != nil {
		t.Fatalf("newWavReader MP3: %v", err)
	}
	defer r.Close()

	if r.Format() != "WAV+MP3" || r.Channels() != 1 || r.SampleRate() != 44100 || r.Position() != 0 {
		t.Fatalf("unexpected MP3 metadata: %s ch=%d rate=%d pos=%d", r.Format(), r.Channels(), r.SampleRate(), r.Position())
	}

	out := make([]int16, 2304)
	framesDecoded := 0
	for {
		n, ok := r.Decode(out)
		if !ok {
			break
		}
		if n != 1152 {
			t.Fatalf("expected 1152 samples per MPEG-1 frame, got %d", n)
		}
		framesDecoded++
	}
	if framesDecoded != 130 {
		t.Fatalf("expected 130 frames decoded, got %d", framesDecoded)
	}

	// Decoding again on already-empty stream hits err != nil && bufSz == 0.
	if n, ok := r.Decode(out); ok || n != 0 {
		t.Fatalf("expected EOF on empty MP3 stream, got n=%d ok=%v", n, ok)
	}

	// Seek resets decoder state and allows decoding from start again.
	r.Seek(0)
	n, ok := r.Decode(out)
	if !ok || n != 1152 {
		t.Fatalf("decode after Seek: n=%d ok=%v", n, ok)
	}

	// Test a WAV+MP3 with a Layer 2 frame only: decodeFrame consumes full frameBytes,
	// returns samples==0, and bufSz hits 0 inside the loop -> returns (0, false).
	l2Frame := buildMinimalL3Frame(l3FrameSpec{
		mpeg1:      true,
		layer:      2,
		sampleRate: 0,
		bitrateIdx: 9,
		mono:       true,
	})
	wavL2 := buildWAV(
		makeMP3Fmt(1, 44100),
		nil,
		struct {
			id   string
			data []byte
		}{"data", l2Frame},
	)
	rL2, err := newWavReader(newMemRSC(wavL2), "l2_only.wav")
	if err != nil {
		t.Fatal(err)
	}
	defer rL2.Close()
	if n, ok := rL2.Decode(out); ok || n != 0 {
		t.Fatalf("expected (0, false) for Layer 2 only stream, got n=%d ok=%v", n, ok)
	}
}
