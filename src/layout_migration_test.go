package opennox

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/noxnet"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestMigratedStructLayouts(t *testing.T) {
	var mi mapInfoHeader
	if unsafe.Offsetof(mi.Summary) != 0 ||
		unsafe.Offsetof(mi.Description) != 64 ||
		unsafe.Offsetof(mi.Version) != 576 ||
		unsafe.Offsetof(mi.Field592) != 592 ||
		unsafe.Offsetof(mi.Author) != 656 ||
		unsafe.Offsetof(mi.Email) != 720 ||
		unsafe.Offsetof(mi.URL) != 848 ||
		unsafe.Offsetof(mi.Field976) != 976 ||
		unsafe.Offsetof(mi.Copyright) != 1232 ||
		unsafe.Offsetof(mi.Date) != 1360 ||
		unsafe.Offsetof(mi.Flags) != 1392 {
		t.Fatalf("unexpected mapInfoHeader layout")
	}

	var dbl mapDblListNode
	if unsafe.Offsetof(dbl.Data) != 0 || unsafe.Offsetof(dbl.Next) != 4 || unsafe.Offsetof(dbl.Prev) != 8 {
		t.Fatalf("unexpected mapDblListNode layout")
	}

	var tn mapTileNode
	var tli mapTileListItem
	if unsafe.Offsetof(tn.Next) != 16 || unsafe.Offsetof(tli.Tile) != 0 || unsafe.Offsetof(tli.Next) != 16 {
		t.Fatalf("unexpected mapTileNode/mapTileListItem layout")
	}

	var item shopItemXfer
	if unsafe.Offsetof(item.TypeInd) != 0 ||
		unsafe.Offsetof(item.Field4) != 4 ||
		unsafe.Offsetof(item.Field8) != 8 ||
		unsafe.Offsetof(item.Mods) != 12 ||
		unsafe.Sizeof(item) != 28 {
		t.Fatalf("unexpected shopItemXfer layout: size=%d", unsafe.Sizeof(item))
	}

	var srv serverBrowserEntry
	if unsafe.Offsetof(srv.Addr) != 12 || unsafe.Offsetof(srv.ResFlags) != 102 {
		t.Fatalf("unexpected serverBrowserEntry layout")
	}

	var bg mainBgAnimEntry
	if unsafe.Offsetof(bg.Name) != 0 || unsafe.Offsetof(bg.Image) != 4 || unsafe.Sizeof(bg) != 48 {
		t.Fatalf("unexpected mainBgAnimEntry layout: size=%d", unsafe.Sizeof(bg))
	}

	var ah drawableAudioHandle
	if unsafe.Offsetof(ah.Field36) != 36 || unsafe.Offsetof(ah.Field280) != 280 {
		t.Fatalf("unexpected drawableAudioHandle layout")
	}

	var pix pixieUpdateData
	if unsafe.Offsetof(pix.Field4) != 4 {
		t.Fatalf("unexpected pixieUpdateData layout")
	}

	var exit server.ExitCollideData
	if unsafe.Offsetof(exit.MapName) != 0 || unsafe.Offsetof(exit.Pos) != 80 || unsafe.Sizeof(exit) != 88 {
		t.Fatalf("unexpected ExitCollideData layout: size=%d", unsafe.Sizeof(exit))
	}

	var lb gui.ScrollListBoxData
	if unsafe.Offsetof(lb.Field_3) != 12 || unsafe.Offsetof(lb.Field_9) != 36 || unsafe.Offsetof(lb.Field_11_1) != 46 || unsafe.Offsetof(lb.Field_12) != 48 {
		t.Fatalf("unexpected ScrollListBoxData layout")
	}

	var ef gui.EntryFieldData
	if unsafe.Offsetof(ef.Field_1042) != 1042 {
		t.Fatalf("unexpected EntryFieldData layout")
	}

	var win gui.Window
	if unsafe.Offsetof(win.Flags) != 4 || unsafe.Offsetof(win.Off) != 16 || unsafe.Offsetof(win.Off)+unsafe.Offsetof(win.Off.Y) != 20 {
		t.Fatalf("unexpected gui.Window layout")
	}
}

func TestMapGenMakeInfoAndModes(t *testing.T) {
	var info mapInfoHeader
	nox_xxx_mapGenMakeInfo_4D5DB0(unsafe.Pointer(&info))

	if got := alloc.GoStringS(info.Summary[:]); got != "Generated Map" {
		t.Fatalf("Summary = %q", got)
	}
	if got := alloc.GoStringS(info.Description[:]); got != "Generated Map" {
		t.Fatalf("Description = %q", got)
	}
	if got := alloc.GoStringS(info.Author[:]); got != "http://www.westwood.com" {
		t.Fatalf("Author = %q", got)
	}
	if got := alloc.GoStringS(info.Copyright[:]); got != "Westwood Studios" {
		t.Fatalf("Copyright = %q", got)
	}
	if info.Flags != 3 {
		t.Fatalf("Flags = %d, want 3", info.Flags)
	}
	if got := nox_gameModeFromMapPtr(unsafe.Pointer(&info)); got != noxflags.GameModeQuest {
		t.Fatalf("nox_gameModeFromMapPtr(3) = %v, want GameModeQuest", got)
	}

	info.Flags = 0x8 | 0x4
	if got := nox_gameModeFromMapPtr(unsafe.Pointer(&info)); got != noxflags.GameModeArena {
		t.Fatalf("nox_gameModeFromMapPtr(0xc) = %v, want GameModeArena", got)
	}
	if got := nox_xxx_mapGetTypeMB_4CFFA0(unsafe.Pointer(&info)); got != noxflags.GameModeArena|noxflags.GameModeCTF {
		t.Fatalf("nox_xxx_mapGetTypeMB_4CFFA0(0xc) = %v, want Arena|CTF", got)
	}
}

func TestSub452EB0AudioHandleValidation(t *testing.T) {
	h := drawableAudioHandle{Field36: 11, Field280: 22}
	ptr := unsafe.Pointer(&h)
	a1, a2 := uint32(22), uint32(11)

	if got := sub_452EB0(&ptr, &a1, &a2); got != unsafe.Pointer(&h) || ptr == nil {
		t.Fatalf("expected handle to remain valid on matching fields")
	}

	a2 = 99
	if got := sub_452EB0(&ptr, &a1, &a2); got != nil || ptr != nil {
		t.Fatalf("expected nil handle on mismatch")
	}
}

func TestNoxnetCheckPassword(t *testing.T) {
	sst := getServerSettings()
	oldPass := sst.ServerPass78
	oldMin := sst.RestrictedPingMind105
	oldMax := sst.RestrictedPingMax107
	defer func() {
		sst.ServerPass78 = oldPass
		sst.RestrictedPingMind105 = oldMin
		sst.RestrictedPingMax107 = oldMax
	}()

	alloc.StrCopyZero16(sst.ServerPass78[:], "secret")
	*(*int16)(unsafe.Pointer(&sst.RestrictedPingMind105)) = -1
	*(*int16)(unsafe.Pointer(&sst.RestrictedPingMax107)) = -1

	if msg := noxnetCheckPassword(&noxnet.MsgServerPass{Pass: "wrong"}); msg == nil {
		t.Fatalf("expected error for wrong password")
	} else if errMsg, ok := msg.(*noxnet.MsgServerError); !ok || errMsg.Err != noxnet.ErrWrongPassword {
		t.Fatalf("unexpected error response: %#v", msg)
	}

	if msg := noxnetCheckPassword(&noxnet.MsgServerPass{Pass: "secret"}); msg == nil {
		t.Fatalf("expected JoinOK for matching password")
	} else if _, ok := msg.(*noxnet.MsgJoinOK); !ok {
		t.Fatalf("expected *noxnet.MsgJoinOK, got %T", msg)
	}
}
