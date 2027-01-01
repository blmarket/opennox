//go:build linux && 386

package legacy

import (
	"fmt"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/interp"
	"github.com/opennox/opennox/v1/internal/difftest/golden"
)

func TestGoldenColors(t *testing.T) {
	golden.RequireData(t)
	type color struct {
		RGB      [4]byte
		Packed   uint16
		Sentinel uint16
	}
	cases := make([]color, 65536)
	for i := range cases {
		cases[i] = color{[4]byte{byte(i << 3), byte(i>>3) & 0xfc, byte(i>>8) & 0xf8, 0xee}, uint16(i), 0xaaaa}
	}
	args := []golden.Arg{golden.Ptr(0), golden.Ptr(4)}
	t.Run("Unpack565", func(t *testing.T) {
		in := append([]color(nil), cases...)
		for i := range in {
			in[i].RGB = [4]byte{0xee, 0xee, 0xee, 0xee}
		}
		golden.Compare(t, golden.Routine{VA: 0x480220, Size: 0x27, Args: args, Return: golden.Offset}, in, func(c *color) uint32 {
			p := sub_480220(&c.RGB[0], (*uint8)(unsafe.Pointer(&c.Packed)))
			return uint32(uintptr(unsafe.Pointer(p)) - uintptr(unsafe.Pointer(c)))
		})
	})
	t.Run("Pack565", func(t *testing.T) {
		for i := range cases {
			c := &cases[i]
			c.Packed = 0xaaaa
			c.RGB[0] |= byte(i & 7)
			c.RGB[1] |= byte(i & 3)
			c.RGB[2] |= byte(i>>5) & 7
		}
		golden.Compare(t, golden.Routine{VA: 0x480250, Size: 0x35, Args: args, Return: golden.Offset}, cases, func(c *color) uint32 {
			p := sub_480250(&c.RGB[0], &c.Packed)
			return uint32(uintptr(unsafe.Pointer(p)) - uintptr(unsafe.Pointer(c)))
		})
	})
}

func TestGoldenChatCharacters(t *testing.T) {
	golden.RequireData(t)
	// Type a Latin, accented or Korean message in multiplayer chat.
	cases := [][4]uint16{{'H', 'i', 0, 0}, {'c', 'a', 'é', 0}, {'안', '녕', 0, 0}, {'A', '한', 'B', 0}}
	golden.Compare(t, golden.Routine{VA: 0x4100f0, Size: 40, Args: []golden.Arg{golden.Ptr(0)}}, cases, func(p *[4]uint16) uint32 { return uint32(nox_xxx_cliCanTalkMB_4100F0((*int16)(unsafe.Pointer(p)))) })
}

func TestGoldenTrade(t *testing.T) {
	golden.RequireData(t)
	type entry struct {
		Data [34]uint32
		Item int32
	}
	var cases []entry
	for n := 0; n <= 32; n++ {
		for k := 1; k <= n+1; k++ {
			c := entry{Item: int32(k)}
			c.Data[1] = uint32(n)
			for j := 0; j < n; j++ {
				c.Data[j+2] = uint32(j + 1)
			}
			cases = append(cases, c)
		}
	}
	for _, tc := range []struct {
		va, size int
		fn       func(*shopGridSlot281, int32) int32
	}{
		{0x4794d0, 0x44, sub_4794D0}, {0x4c1710, 0x44, sub_4C1710}, {0x4c1760, 0x2a, sub_4C1760},
	} {
		t.Run(fmt.Sprintf("%X", tc.va), func(t *testing.T) {
			golden.Compare(t, golden.Routine{VA: tc.va, Size: tc.size, Args: []golden.Arg{golden.Ptr(0), golden.Word(136)}}, cases, func(e *entry) uint32 { return uint32(tc.fn((*shopGridSlot281)(unsafe.Pointer(e)), e.Item)) })
		})
	}
}

func TestGoldenAudio(t *testing.T) {
	golden.RequireData(t)
	// Sample rates, channel counts and playback pitch used for game audio.
	var formats []AudioFormat
	type pitch struct {
		Timers [16]uint32
		Rate   uint32
	}
	var cases []pitch
	for _, rate := range []uint32{11025, 22050, 44100} {
		for _, channels := range []uint32{1, 2} {
			for _, width := range []uint32{1, 2} {
				formats = append(formats, AudioFormat{SampleRate: rate, Channels: channels, BytesPerSample: width})
			}
		}
		for _, percent := range []uint32{75, 90, 100, 110, 125} {
			c := pitch{Rate: rate}
			c.Timers[9] = percent << 16
			cases = append(cases, c)
		}
	}
	t.Run("Format", func(t *testing.T) {
		golden.Compare(t, golden.Routine{VA: 0x487d00, Size: 33, Args: []golden.Arg{golden.Ptr(0)}}, formats, func(c *AudioFormat) uint32 { return uint32(sub_487D00(c)) })
	})
	t.Run("Pitch", func(t *testing.T) {
		golden.Compare(t, golden.Routine{VA: 0x486640, Size: 35, Args: []golden.Arg{golden.Ptr(0), golden.Word(64)}}, cases, func(c *pitch) uint32 {
			return uint32(sub_486640((*interp.TimerGroup)(unsafe.Pointer(&c.Timers)), int32(c.Rate)))
		})
	})
}
