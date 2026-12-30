package legacy

import (
	"bytes"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/internal/funcptr"
)

func TestAudioRecordLayout(t *testing.T) {
	var bag audioBag
	var e audioBagEntry
	var q audioQueue
	var n audioQueueNode
	var lists audioLists
	var def AudioDriverDef
	if unsafe.Sizeof(bag) != 288 || unsafe.Offsetof(bag.Path) != 8 || unsafe.Offsetof(bag.File) != 268 || unsafe.Offsetof(bag.External) != 272 || unsafe.Offsetof(bag.UseExternal) != 276 || unsafe.Offsetof(bag.Current) != 280 || unsafe.Offsetof(bag.Size) != 284 {
		t.Fatal("audio bag layout changed")
	}
	if unsafe.Sizeof(e) != 36 || unsafe.Offsetof(e.Offset) != 16 || unsafe.Offsetof(e.Size) != 20 || unsafe.Offsetof(e.Rate) != 24 || unsafe.Offsetof(e.Format) != 28 {
		t.Fatal("sample layout changed")
	}
	if unsafe.Offsetof(q.Head) != 8 || unsafe.Offsetof(q.Size) != 4 || unsafe.Offsetof(n.Size) != 16 || unsafe.Offsetof(n.Queue) != 20 || unsafe.Offsetof(lists.Channels) != 12 || unsafe.Offsetof(lists.Depth) != 24 || unsafe.Offsetof(def.Mode) != 8 || unsafe.Offsetof(def.Flags) != 12 {
		t.Fatal("audio list layout changed")
	}
	var v nativeAudioVoice
	var c nativeAudioChannel
	if unsafe.Offsetof(v.field_16) != 16 || unsafe.Offsetof(v.field_112) != 112 || unsafe.Offsetof(v.field_116) != 116 || unsafe.Offsetof(v.field_124) != 124 || unsafe.Offsetof(v.field_172) != 172 || unsafe.Offsetof(v.field_288) != 288 {
		t.Fatal("audio voice layout changed")
	}
	if unsafe.Offsetof(c.field_88) != 88 || unsafe.Offsetof(c.field_184) != 184 || unsafe.Offsetof(c.field_200) != 200 || unsafe.Offsetof(c.field_212) != 212 || unsafe.Offsetof(c.field_224) != 224 || unsafe.Offsetof(c.field_232) != 232 || unsafe.Offsetof(c.field_240) != 240 || unsafe.Offsetof(c.field_248) != 248 {
		t.Fatal("audio channel layout changed")
	}
}

func TestSpriteLightLayout(t *testing.T) {
	var s spriteLight
	if unsafe.Offsetof(s.Intensity) != 4 || unsafe.Offsetof(s.Radius) != 8 || unsafe.Offsetof(s.FixedIntensity) != 12 || unsafe.Offsetof(s.Direction) != 28 || unsafe.Offsetof(s.Size) != 30 || unsafe.Offsetof(s.Field32) != 32 {
		t.Fatal("sprite light layout changed")
	}
}

func TestEntryWindowLayout(t *testing.T) {
	var w nox_window
	d := w.draw_data
	if unsafe.Offsetof(w.flags) != 4 || unsafe.Offsetof(w.width) != 8 || unsafe.Offsetof(w.height) != 12 || unsafe.Offsetof(w.widget_data) != 32 || unsafe.Offsetof(w.draw_data) != 36 || unsafe.Offsetof(d.style) != 8 || unsafe.Offsetof(d.win) != 16 {
		t.Fatal("entry window layout changed")
	}
	if unsafe.Offsetof(d.bg_color) != 20 || unsafe.Offsetof(d.bg_image) != 24 || unsafe.Offsetof(d.en_color) != 28 || unsafe.Offsetof(d.hl_color) != 36 || unsafe.Offsetof(d.dis_color) != 44 || unsafe.Offsetof(d.dis_image) != 48 || unsafe.Offsetof(d.text_color) != 68 || unsafe.Offsetof(d.text) != 72 || unsafe.Offsetof(d.font) != 200 {
		t.Fatal("entry style layout changed")
	}
}

func TestAudioVoiceFields(t *testing.T) {
	var v AudioVoice
	var c AudioChannel
	var s AudioSample
	var l audioLists
	if unsafe.Offsetof(v.field_272) != 272 || unsafe.Offsetof(v.field_176) != 176 || unsafe.Offsetof(v.field_284) != 284 || unsafe.Offsetof(v.field_132) != 132 || unsafe.Offsetof(c.field_60) != 60 || unsafe.Offsetof(c.field_196) != 196 || unsafe.Offsetof(c.field_216) != 216 || unsafe.Offsetof(l.Timers) != 32 {
		t.Fatal("voice, channel or timer offset")
	}
	v.SetSample(&s)
	v.field_132 = (*nativeAudioChannel)(&c)
	c.Format().SampleRate = 44100
	c.InitVoices()
	if v.Sample() != &s || v.Format().SampleRate != 44100 || c.field_196 != 24 {
		t.Fatal("channel defaults")
	}
	src := voiceSource{Format: &AudioFormat{SampleRate: 22050}}
	*(*unsafe.Pointer)(unsafe.Pointer(&v.field_288)) = unsafe.Pointer(&src)
	if v.Format() != src.Format || unsafe.Offsetof(src.Format) != 20 {
		t.Fatal("source format")
	}
	src.Format = nil
	if v.Format() != c.Format() {
		t.Fatal("fallback")
	}
	v.Timers().Timers[2].Current = 123
	if v.field_176[17] != 123 {
		t.Fatal("pan")
	}
}
func TestAudioUpdateChannels(t *testing.T) {
	var l audioLists
	var a, b, c AudioChannel
	l.Channels[0] = unsafe.Pointer(&a)
	a.list[0] = unsafe.Pointer(&b)
	b.list[0] = unsafe.Pointer(&c)
	c.list[0] = unsafe.Pointer(&l.Channels)
	b.field_12 = 2
	var seen []unsafe.Pointer
	call := funcptr.New("test_channel_update", func(p unsafe.Pointer) int32 {
		seen = append(seen, p)
		return 0
	})
	a.field_216, b.field_216, c.field_216 = call, call, call
	l.Depth = 1
	l.UpdateChannels()
	l.Depth = 0
	l.UpdateChannels()
	if len(seen) != 2 || seen[0] != unsafe.Pointer(&a) || seen[1] != unsafe.Pointer(&c) {
		t.Fatal(seen)
	}
}

func TestAudioSampleBlocks(t *testing.T) {
	voice := newCmem(t, 312)
	a, b := newCmem(t, sampleBlockSize), newCmem(t, sampleBlockSize)
	s := AudioSample{Field1: voice.ptr(0), Data1: &a[0], Data2: &b[0]}
	src := newCmem(t, sampleBlockSize+8)
	for i := range src {
		src[i] = byte(i)
	}
	voice.setPtr(296, src)
	voice.set32(300, uint32(len(src)))
	voice.set32(304, uint32(len(src)))
	done := func(*AudioVoice) { t.Fatal("unexpected refill") }
	block := s.nextBlock(0, done)
	if len(block) != len(src) || &block[0] != &src[0] || voice.u32(300) != 0 || voice.u32(304) != 0 || voice.u32(296) != uint32(src.addr(0))+uint32(len(src)) {
		t.Fatal("direct sample")
	}
	voice.setPtr(296, src)
	voice.set32(300, 3)
	voice.set32(304, uint32(len(src)))
	count := 0
	block = s.nextBlock(1, func(v *AudioVoice) {
		count++
		voice.setPtr(296, src[3:])
		voice.set32(300, uint32(len(src)-3))
	})
	if count != 1 || len(block) != sampleBlockSize || &block[0] != &b[0] || !bytes.Equal(block, src[:sampleBlockSize]) || voice.u32(300) != 8 || voice.u32(304) != 8 {
		t.Fatal("fragmented sample")
	}
	block = s.nextBlock(0, func(*AudioVoice) { count++ })
	if count != 2 || !bytes.Equal(block, src[sampleBlockSize:]) || s.Field3 != 1 || s.nextBlock(0, done) != nil {
		t.Fatal("final partial sample")
	}
}
func TestBoltRecord(t *testing.T) {
	var bolt boltData
	if unsafe.Sizeof(bolt) != 13 || unsafe.Offsetof(bolt.Lifetime) != 1 || unsafe.Offsetof(bolt.Endpoints) != 5 {
		t.Fatal("packed bolt")
	}
}

func TestAudioCallbackLayout(t *testing.T) {
	var d AudioDriverDef
	var v audioVoiceVtable
	if unsafe.Sizeof(d) != 40 || unsafe.Offsetof(d.Init) != 20 || unsafe.Offsetof(d.Destroy) != 24 ||
		unsafe.Offsetof(d.ChanInit) != 28 || unsafe.Offsetof(d.Free) != 32 || unsafe.Offsetof(d.VoiceVtable) != 36 {
		t.Fatal("audio driver callbacks no longer match the driver definition at 0x587000 + 93992")
	}
	if unsafe.Sizeof(v) != 40 || unsafe.Offsetof(v.Init) != 4 || unsafe.Offsetof(v.Free) != 8 ||
		unsafe.Offsetof(v.Start) != 12 || unsafe.Offsetof(v.Stop) != 16 ||
		unsafe.Offsetof(v.Update) != 32 || unsafe.Offsetof(v.OnEnd) != 36 {
		t.Fatal("audio voice callbacks no longer match the voice table at 0x587000 + 93952")
	}
}
