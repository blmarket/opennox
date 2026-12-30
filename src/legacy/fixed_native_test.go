package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestReportNames(t *testing.T) {
	names := newReportNames(2)
	defer ctestFree(unsafe.Pointer(unsafe.SliceData(names)))
	for _, name := range names {
		defer ctestFree(unsafe.Pointer(name))
	}
	if unsafe.Sizeof(reportName{}) != 10 || names[0] == names[1] || *names[0] != (reportName{}) || *names[1] != (reportName{}) {
		t.Fatal("expected separate empty name buffers")
	}
	names[0][9] = 1
	if names[1][9] != 0 {
		t.Fatal("overlapping names")
	}
}

func TestAudioFormatLayout(t *testing.T) {
	f, free := alloc.New(AudioFormat{})
	defer free()
	if unsafe.Sizeof(*f) != 28 || unsafe.Offsetof(f.BytesPerSecond) != 20 {
		t.Fatal("format layout")
	}
	f.SampleRate, f.Channels, f.BytesPerSample = 22050, 2, 2
	Sub_487D00(f)
	if f.BytesPerSecond != 88200 {
		t.Fatal(f)
	}
	f.Compression = 1
	Sub_487D00(f)
	if f.BytesPerSecond != 22050 {
		t.Fatal(f)
	}
}

func TestBotStorage(t *testing.T) {
	ud, free := alloc.New(server.PlayerUpdateData{})
	defer free()
	data := resetBotData(ud)
	if data == nil {
		t.Fatal("bot allocation")
	}
	defer ctestFree(unsafe.Pointer(data))
	if unsafe.Sizeof(*data) != unsafe.Sizeof(*ud.Bot) || unsafe.Offsetof(ud.Bot) != 292 || unsafe.Offsetof(ud.Bot.BotPlayer) != 2180 {
		t.Fatal("bot layout")
	}
	ud.Bot.StatusFlags = 5
	if resetBotData(ud) != data || ud.Bot.StatusFlags != 0 || ud.Bot.BotPlayer != ud {
		t.Fatal("bot reset")
	}
	obj, release := alloc.New(server.Object{})
	defer release()
	obj.ObjClass = 4
	obj.UpdateData = unsafe.Pointer(ud)
	ctest_nox_xxx_mobMorphFromPlayer_4FAAC0(obj)
	if obj.UpdateData != unsafe.Pointer(ud.Bot) || obj.ObjClass != 2 {
		t.Fatal("monster state")
	}
	ctest_nox_xxx_mobMorphToPlayer_4FAAF0(obj)
	if obj.UpdateData != unsafe.Pointer(ud) || obj.ObjClass != 4 {
		t.Fatal("player state")
	}
}

func TestConditionalAnimationLimit(t *testing.T) {
	obj, attr, data := newCmem(t, 128), newCmem(t, 256), newCmem(t, 1)
	data[0] = 6
	f := ctestMemfileAt(data, 0)
	defer ctestMemfileDone(f)
	if ctest_nox_things_cond_animate_draw_parse((*nox_thing)(obj.ptr(0)), f, attr.ptr(0)) || obj.u32(92) != 0 {
		t.Fatal("accepted an animation outside the five slots")
	}
}

func TestStateDrawData(t *testing.T) {
	obj := newCmem(t, 128)
	var raw []byte
	for i, flag := range []byte{2, 4, 8} {
		raw = append(raw, 1, 0, 0, 0, flag, 0, 0, 0, 0, 0, 0, byte(7+i), 4, 'L', 'o', 'o', 'p')
	}
	raw = append(raw, ' ', 'D', 'N', 'E')
	buf := newCmem(t, len(raw))
	copy(buf, raw)
	f := ctestMemfileAt(buf, 0)
	defer ctestMemfileDone(f)
	if !nox_things_animate_state_draw_parse((*nox_thing)(obj.ptr(0)), f, nil) {
		t.Fatal("state parser")
	}
	data := (*client.AnimateStateDrawData)(u32Ptr(obj.u32(92)))
	defer ctestFree(unsafe.Pointer(data))
	if data.Size != 148 || unsafe.Offsetof(data.States) != 4 {
		t.Fatal("state layout")
	}
	for i, state := range data.States {
		defer ctestFree(unsafe.Pointer(state.Frames[0]))
		if state.Val42 != uint16(7+i) || state.Kind != client.AnimLoop {
			t.Errorf("state %d: %+v", i, state)
		}
	}
}

func TestLobbyEntryCopy(t *testing.T) {
	sortMode := cvar(ctestvar293_wolSort()).restored(t)
	sortMode.set32(0, 2)
	list := ctestvar293_wolList()
	ctest293_listClear((*nox_list_item_t)(list))
	defer func() { ctest293_listFreeAll((*nox_list_item_t)(list)); ctest293_listClear((*nox_list_item_t)(list)) }()
	src, release := alloc.New(Nox_gui_server_ent_t{})
	defer release()
	// The 169-byte C record excludes Go's tail padding.
	raw := unsafe.Slice((*byte)(unsafe.Pointer(src)), unsafe.Sizeof(*src))
	for i := 169; i < len(raw); i++ {
		raw[i] = 0xa5
	}
	src.PlayersVal = 11
	src.SetServerName("A")
	src.SetFlags(0x1234)
	src.SetPort(0x4567)
	src.SetQuestLevel(0x789a)
	src.Field_33_3[16] = 3
	src.Field_39_3[3] = 5
	src.Field_42 = 99
	ctest_nox_wol_servers_addResult_4A0030((*nox_gui_server_ent_t)(unsafe.Pointer(src)))
	src.SetServerName("B")
	dst := (*Nox_gui_server_ent_t)(ctest293_listFirst((*nox_list_item_t)(list)))
	if dst == nil || dst.ServerName() != "A" || dst.Sort_key != 11 || dst.Port() != 0x4567 || dst.Flags() != 0x1234 || dst.QuestLevel() != 0x789a || dst.spellMask(4) != 3 || dst.armorMask() != 5<<24 || dst.Field_42 != 99 {
		t.Fatal("lobby entry copy or field offsets")
	}
	copied := unsafe.Slice((*byte)(unsafe.Pointer(dst)), unsafe.Sizeof(*dst))
	for _, b := range copied[169:] {
		if b != 0 {
			t.Fatal("copied bytes beyond the packed entry")
		}
	}
}
