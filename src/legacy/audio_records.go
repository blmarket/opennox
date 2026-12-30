package legacy

import (
	"github.com/opennox/opennox/v1/common/interp"
	"unsafe"
)

type spriteLight struct {
	Flags                  uint32
	Intensity              float32
	Radius, FixedIntensity uint32
	_                      [12]byte
	Direction, Size        uint16
	Field32                uint32
}

type audioBagEntry struct {
	Name                                [16]byte
	Offset, Size, Rate, Format, Field32 uint32
}
type audioBag struct {
	Entries        *audioBagEntry
	Count          uint32
	Path           [260]byte
	File, External *FILE
	UseExternal    uint32
	Current        *FILE
	Size           uint32
}

type AudioDriverDef struct {
	_              [8]byte
	Mode, Flags    uint32
	_              uint32
	Init, Destroy  *AudioFunc
	ChanInit, Free *AudioFunc
	VoiceVtable    *audioVoiceVtable
}
type audioLists struct {
	Drivers, Channels [3]unsafe.Pointer
	Depth             int32
	_                 uint32
	Timers            interp.TimerGroup
}
type audioQueue struct {
	_    uint32
	Size uint32
	Head [3]unsafe.Pointer
}
type audioQueueNode struct {
	_     [16]byte
	Size  uint32
	Queue *audioQueue
}

type AudioLists = audioLists
type AudioVoice nativeAudioVoice
type AudioChannel nativeAudioChannel

func (v *AudioVoice) Sample() *AudioSample     { return (*AudioSample)(v.field_272) }
func (v *AudioVoice) SetSample(s *AudioSample) { v.field_272 = unsafe.Pointer(s) }
func (v *AudioVoice) OnEnd() *AudioFunc        { return v.field_284 }
func (v *AudioVoice) Timers() *interp.TimerGroup {
	return (*interp.TimerGroup)(unsafe.Pointer(&v.field_176))
}

type voiceSource struct {
	_      [20]byte
	Format *AudioFormat
}

func (v *AudioVoice) Format() *AudioFormat {
	src := (*voiceSource)(unsafe.Pointer(v.field_288))
	if src != nil && src.Format != nil {
		return src.Format
	}
	return (*AudioChannel)(v.field_132).Format()
}
func (c *AudioChannel) Format() *AudioFormat { return (*AudioFormat)(unsafe.Pointer(&c.field_60)) }
func (c *AudioChannel) Timers() *interp.TimerGroup {
	return (*interp.TimerGroup)(unsafe.Pointer(&c.field_88))
}
func (c *AudioChannel) InitVoices() { c.field_196 = 24 }
func (l *audioLists) UpdateChannels() {
	if l.Depth != 0 {
		return
	}
	for ptr := l.Channels[0]; ptr != unsafe.Pointer(&l.Channels); {
		c := (*AudioChannel)(ptr)
		if c.field_12&2 == 0 {
			CallAudioFunc(c.field_216, ptr)
		}
		ptr = c.list[0]
	}
}

const sampleBlockSize = 16384

// Preserve the direct buffer for a single chunk. Only fragmented samples need
// to be copied into the voice's alternating scratch buffers.
func (s *AudioSample) nextBlock(index int, refill func(*AudioVoice)) []byte {
	if s.Field3 != 0 {
		return nil
	}
	voice := (*AudioVoice)(s.Field1)
	var block []byte
	var scratch []byte
	for len(block) < sampleBlockSize {
		if voice.field_300 == 0 {
			refill(voice)
		}
		if int32(voice.field_300) <= 0 {
			s.Field3 = 1
			break
		}
		n := int(voice.field_300)
		if len(block) > 0 {
			n = min(n, sampleBlockSize-len(block))
		}
		chunk := unsafe.Slice((*byte)(unsafe.Pointer(uintptr(voice.field_296))), n)
		if len(block) == 0 {
			block = chunk
		} else {
			if scratch == nil {
				buf := s.Data1
				if index == 1 {
					buf = s.Data2
				}
				scratch = unsafe.Slice(buf, sampleBlockSize)
				copy(scratch, block)
			}
			copy(scratch[len(block):], chunk)
			block = scratch[:len(block)+n]
		}
		// The native callbacks expect the cursor immediately after the last byte,
		// including the one-past-end address when the chunk is exhausted.
		voice.consume(n)
		if s.Field3 != 0 {
			break
		}
	}
	return block
}
