package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/audio/ail"
	"github.com/opennox/opennox/v1/common/interp"
	"github.com/opennox/opennox/v1/internal/funcptr"
)

type AudioFunc = funcptr.Callback[func(unsafe.Pointer) int32]
type FocusFunc = funcptr.Callback[func(int32)]

func CallAudioFunc(fn unsafe.Pointer, arg unsafe.Pointer) int32 {
	if fn == nil {
		return 0
	}
	return (*AudioFunc)(fn).Func()(arg)
}

var (
	audioFuncSub43EC30 = funcptr.New("sub_43EC30", func(p unsafe.Pointer) int32 { return int32(sub_43EC30(p)) })
	audioFuncSub43ECB0 = funcptr.New("sub_43ECB0", func(p unsafe.Pointer) int32 { return int32(sub_43ECB0(p)) })
	audioFuncSub43ED00 = funcptr.New("sub_43ED00", func(p unsafe.Pointer) int32 { return int32(sub_43ED00((*uint32)(p))) })
	audioFuncSub43EFD0 = funcptr.New("sub_43EFD0", func(p unsafe.Pointer) int32 { return int32(sub_43EFD0(p)) })
	audioFuncSub43F010 = funcptr.New("sub_43F010", func(p unsafe.Pointer) int32 { return int32(sub_43F010((*AudioVoice)(p))) })
	audioFuncSub43F030 = funcptr.New("sub_43F030", func(p unsafe.Pointer) int32 { return int32(sub_43F030(int(uintptr(p)))) })
	audioFuncSub43F050 = funcptr.New("sub_43F050", func(_ unsafe.Pointer) int32 { return int32(sub_43F050()) })
	audioFuncSub43F060 = funcptr.New("sub_43F060", func(p unsafe.Pointer) int32 { return int32(sub_43F060((*uint32)(p))) })
	audioFuncSub43F0D0 = funcptr.New("sub_43F0D0", func(_ unsafe.Pointer) int32 { return int32(sub_43F0D0()) })
	audioFuncSub43E940 = funcptr.New("sub_43E940", func(p unsafe.Pointer) int32 { return int32(sub_43E940(p)) })
	audioFuncSub43E9F0 = funcptr.New("sub_43E9F0", func(_ unsafe.Pointer) int32 { sub_43E9F0(); return 0 })
	audioFuncSub43EA20 = funcptr.New("sub_43EA20", func(p unsafe.Pointer) int32 { return int32(sub_43EA20(p)) })
	audioFuncSub43EC10 = funcptr.New("sub_43EC10", func(_ unsafe.Pointer) int32 { return int32(sub_43EC10()) })

	audioFuncSub4BD8C0 = funcptr.New("sub_4BD8C0", func(p unsafe.Pointer) int32 { return sub_4BD8C0(int32(uintptr(p))) })
	audioFuncSub4BD940 = funcptr.New("sub_4BD940", func(p unsafe.Pointer) int32 { return sub_4BD940(int32(uintptr(p))) })
	audioFuncSub4BD9B0 = funcptr.New("sub_4BD9B0", func(p unsafe.Pointer) int32 { return sub_4BD9B0((*nox_audio_voice_t)(p)) })
	audioFuncSub4873C0 = funcptr.New("sub_4873C0", func(p unsafe.Pointer) int32 { return sub_4873C0((*nox_audio_channel_t)(p)) })
	audioFuncSub452770 = funcptr.New("sub_452770", func(p unsafe.Pointer) int32 { return sub_452770((*nox_audio_voice_t)(p)) })
	audioFuncSub4526F0 = funcptr.New("sub_4526F0", func(p unsafe.Pointer) int32 { return sub_4526F0((*soundHolder139)(p)) })
	audioFuncSub4526D0 = funcptr.New("sub_4526D0", func(p unsafe.Pointer) int32 { return sub_4526D0((*nox_audio_voice_t)(p)) })

	focusFuncSub43E910 = funcptr.New("sub_43E910", func(a1 int32) { sub_43E910(int(a1)) })
	focusFuncSub43E8E0 = funcptr.New("sub_43E8E0", func(a1 int32) { sub_43E8E0(int(a1)) })
	focusFuncSub413900 = funcptr.New("sub_413900", func(a1 int32) { sub_413900(a1) })
	focusFuncSub4138E0 = funcptr.New("sub_4138E0", func(a1 int32) { sub_4138E0(a1) })
)

var (
	Sub_43EA20 func(a1 unsafe.Pointer) int
	Sub_43E9F0 func()
	Sub_43E940 func(a1 unsafe.Pointer) int
	Sub_43EFD0 func(a1 unsafe.Pointer) int
	Sub_43EC10 func() int
	Sub_43F130 func() ail.Driver
	Sub_43ED00 func(a1p unsafe.Pointer) int
	Sub_43D6A0 func()
	Sub_44D640 func()
	Sub_44D7E0 func(a1 int) int
	Sub_44D660 func(a1 string) bool
	Sub_43F060 func(a1p unsafe.Pointer) int
	Sub_43EC30 func(a1 unsafe.Pointer) int
	Sub_43ECB0 func(a1 unsafe.Pointer) int
)

var _ = [1]struct{}{}[32-unsafe.Sizeof(AudioSample{})]

type AudioSample struct {
	Dev    ail.Driver     // 0, 0
	Field1 unsafe.Pointer // 1, 4
	Smp    ail.Sample     // 2, 8
	Field3 uint32         // 3, 12
	Field4 unsafe.Pointer // 4, 16
	Data1  *byte          // 5, 20
	Data2  *byte          // 6, 24
	Flag7  uint32         // 7, 28
}

func sub_43E8E0(a1 int) {}

func sub_43E910(a1 int) {}

func sub_43F050() int {
	return 0
}

func sub_43F0D0() int {
	return 0
}

func sub_43F030(a1 int) int {
	panic("abort")
}

func AIL_set_stream_volume(s HSTREAM, volume int32) {
	ail.Stream(unsafe.Pointer(s)).SetVolume(int(volume))
}

func AIL_stream_position(s HSTREAM) int32 {
	return int32(ail.Stream(unsafe.Pointer(s)).Position())
}

func AIL_stream_status(s HSTREAM) int32 {
	return int32(ail.Stream(unsafe.Pointer(s)).Status())
}

func AIL_load_sample_buffer(s HSAMPLE, num uint32, buf unsafe.Pointer, sz uint32) {
	ail.Sample(unsafe.Pointer(s)).LoadBuffer(uint32(num), unsafe.Slice((*byte)(buf), int(sz)))
}

func AIL_sample_buffer_ready(s HSAMPLE) int32 {
	return int32(ail.Sample(unsafe.Pointer(s)).BufferReady())
}

func AIL_sample_user_data(s HSAMPLE) unsafe.Pointer {
	v := ail.Sample(unsafe.Pointer(s)).UserData()
	if v == nil {
		return nil
	}
	return unsafe.Pointer(v.(*AudioSample))
}

func sub_43F010(a1 *AudioVoice) int {
	p := a1.Sample()
	p.Smp.Stop()
	return 0
}

func sub_43EA20(a1 unsafe.Pointer) int {
	return Sub_43EA20(a1)
}

func sub_43E9F0() {
	Sub_43E9F0()
}

func sub_43E940(a1 unsafe.Pointer) int {
	return Sub_43E940(a1)
}

func sub_43EFD0(a1 unsafe.Pointer) int {
	return Sub_43EFD0(a1)
}

func sub_43EC10() int {
	return Sub_43EC10()
}

func sub_43F130() int {
	return int(Sub_43F130())
}

func sub_43ED00(a1p *uint32) int {
	return Sub_43ED00(unsafe.Pointer(a1p))
}

func sub_43D6A0() {
	Sub_43D6A0()
}

func sub_44D640() {
	Sub_44D640()
}

func sub_44D7E0(a1 int) int {
	return Sub_44D7E0(a1)
}

func sub_44D660(a1 *int8) int {
	return bool2int(Sub_44D660(GoString(a1)))
}

func sub_43F060(a1p *uint32) int {
	return Sub_43F060(unsafe.Pointer(a1p))
}

func sub_43EC30(a1p unsafe.Pointer) int {
	return Sub_43EC30(unsafe.Pointer(a1p))
}

func sub_43ECB0(a1p unsafe.Pointer) int {
	return Sub_43ECB0(unsafe.Pointer(a1p))
}

func sub_486620(v *interp.TimerGroup) {
	v.ClearUpdated()
}

func sub_486570(a1 *interp.TimerGroup, a2 *interp.TimerGroup) {
	a1.Mix(a2)
}

func sub_486550(a1 *interp.TimerGroup) int {
	return bool2int(a1.IsUpdated())
}

func sub_486520(a2 *interp.TimerGroup) int {
	a2.Update()
	return 0
}

func Sub_42EBB0(a1 int, a2 unsafe.Pointer, a3 int, a4 string) {
	sub_42EBB0(uint32(a1), a2, int32(a3), internCStr(a4))
}

func Get_sub_43E910() unsafe.Pointer {
	return unsafe.Pointer(focusFuncSub43E910)
}

func Get_sub_43E8E0() unsafe.Pointer {
	return unsafe.Pointer(focusFuncSub43E8E0)
}

func Get_dword_587000_127004() unsafe.Pointer {
	return dword_587000_127004
}

func Sub_43F0E0(v unsafe.Pointer) int {
	return int(sub_43F0E0((*uint32)(v)))
}

func Sub_43EE00(v *AudioSample) {
	sub_43EE00(v)
}

func Sub_43EDB0(v ail.Sample) {
	sub_43EDB0((HSAMPLE)(unsafe.Pointer(v)))
}

func Sub_413890() string {
	return GoString(sub_413890())
}

func Nox_xxx_parseSoundSetBin_424170(path string) int {
	return int(nox_xxx_parseSoundSetBin_424170(internCStr(path)))
}

func Sub_43DC00() {
	sub_43DC00()
}

func Sub_44D960() {
	sub_44D960()
}

func Sub_453050() {
	sub_453050()
}

func Get_dword_5d4594_816376() ail.Driver {
	return ail.Driver(dword_5d4594_816376)
}

func Set_dword_5d4594_816376(drv ail.Driver) {
	dword_5d4594_816376 = uint32(drv)
}

func sub_486320(a1 *interp.Timer, a2 int) unsafe.Pointer {
	a1.SetRaw(uint32(a2))
	return nil
}

func sub_486350(p *interp.Timer, a2 int) int {
	p.SetInterp(uint32(a2))
	return 0
}

func sub_4863B0(p *interp.Timer) int {
	return bool2int(p.Update())
}

func Sub_486640(a1 *interp.TimerGroup, a2 int) int {
	return int(sub_486640(a1, int32(a2)))
}

func Get_dword_5d4594_805984() unsafe.Pointer {
	return dword_5d4594_805984
}

func Set_dword_5d4594_805984(v unsafe.Pointer) {
	dword_5d4594_805984 = v
}

func Set_dword_587000_81128(v unsafe.Pointer) {
	dword_587000_81128 = v
}

func sub_4864A0(a3 *interp.TimerGroup) unsafe.Pointer {
	a3.Init()
	return nil
}

func sub_486380(a1 *interp.Timer, a2 uint32, a3 int32, a4 uint32) int {
	a1.SetParams(a2, a4)
	return 0
}

func sub_4862E0(a1 *interp.Timer, a2 int32) int {
	return bool2int(a1.Init(a2))
}

func Sub_451850(a1 unsafe.Pointer, a2 unsafe.Pointer) {
	sub_451850(int32(uintptr(a1)), a2)
}

func Sub_486FA0(a1 int) {
	sub_486FA0(int32(a1))
}

type AudioFormat struct {
	Format, Compression, SampleRate, Channels, BytesPerSample, BytesPerSecond, Field24 uint32
}

func Sub_487D00(a1 *AudioFormat) {
	sub_487D00(a1)
}

func Sub_487150(a1 int, a2 *AudioFormat) unsafe.Pointer {
	return unsafe.Pointer(sub_487150(int32(a1), unsafe.Pointer(a2)))
}

func Sub_487790(a1 unsafe.Pointer, a2 int) int {
	return int(sub_487790((*nox_audio_channel_t)(a1), int32(a2)))
}

func sub_44D8F0() { Dialogs.Sub_44D8F0() }

func sub_44D5C0(a1 int, a2 int) {
	Dialogs.Sub_44D5C0(ail.Stream(a1), a2)
}

func (v *AudioVoice) consume(n int) {
	v.field_296 += uint32(n)
	v.field_300 -= uint32(n)
	v.field_304 -= uint32(n)
}
