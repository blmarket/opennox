package opennox

import (
	"github.com/opennox/opennox/v1/legacy"
	"testing"
	"unsafe"
)

func TestAudioDeviceFormat(t *testing.T) {
	f := legacy.AudioFormat{Channels: 0x10002, SampleRate: 44100, BytesPerSample: 0x20002, BytesPerSecond: 176400}
	if got := *sub_43EA90(&f); got != (audioStruct1{1, 2, 44100, 176400, 4, 16}) {
		t.Fatal(got)
	}
	if unsafe.Offsetof(audioDriverState{}.MaxChannels) != 20 || audioLevel(0) != 0 || audioLevel(0x2000ffff) != 63 || audioLevel(0x40000000) != 127 {
		t.Fatal("driver layout or volume")
	}
}
