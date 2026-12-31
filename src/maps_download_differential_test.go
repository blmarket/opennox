package opennox

import (
	"context"
	"errors"
	"image"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"unsafe"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"
	crypt "github.com/opennox/noxcrypt"
	"github.com/opennox/noxscript/ns/asm"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/internal/nxz"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/mapio"
)

func TestDifferentialClientMapDownload(t *testing.T) {
	_, c := setupDiffServerClient(t)
	tmp := t.TempDir()
	datapath.SetData(tmp)

	origWinW, origWinH := nox_win_width_game, nox_win_height_game
	origMax := videoGetMaxSize()
	t.Cleanup(func() {
		nox_win_width_game = origWinW
		nox_win_height_game = origWinH
		videoSetMaxSize(origMax)
		c.mapsend.CloseDialog()
	})

	// Init wires default callbacks.
	c.mapsend.Init(c)
	var (
		gotMapPath   string
		cancelCount  int
		receiveCount int
	)
	c.mapsend.iface.setMapPath = func(p string) { gotMapPath = p }
	c.mapsend.iface.sendCancelMap = func() int { cancelCount++; return 1 }
	c.mapsend.iface.sendReceivedMap = func() int { receiveCount++; return 1 }

	if c.mapsend.Downloading() {
		t.Fatalf("expected Downloading() == false initially")
	}
	c.mapsend.setDownloading(true)
	if !c.mapsend.Downloading() {
		t.Fatalf("expected Downloading() == true")
	}
	c.mapsend.setDownloading(false)

	// Attach a minimal window with child 1603 for setProgress.
	rootWin := c.GUI.NewWindowRaw(nil, 0, 0, 0, 300, 200, nil)
	child1603 := c.GUI.NewWindowRaw(rootWin, 0, 0, 0, 100, 20, func(w *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		return gui.RawEventResp(42)
	})
	child1603.SetID(1603)
	c.mapsend.win = rootWin

	// startNative validation errors:
	if err := c.mapsend.startNative("", 10); err == nil {
		t.Fatalf("expected error for empty name")
	}
	if err := c.mapsend.startNative("foo", 0); err == nil {
		t.Fatalf("expected error for zero size")
	}
	if err := c.mapsend.startNative("/foo.map", 10); err == nil {
		t.Fatalf("expected error for leading slash name")
	}

	// startNative ndl.Start failure: block maps/blocked by making it a regular file.
	diffWriteFile(t, filepath.Join(tmp, "maps", "blocked"), []byte("blocker"))
	if err := c.mapsend.startNative("blocked", 10); err == nil {
		t.Fatalf("expected error when target dir is a regular file")
	}

	// startNative with subdir backslash path -> normalizes and sets map path.
	if err := c.mapsend.startNative(`dir\submap.map`, 10); err != nil {
		t.Fatalf("startNative subdir failed: %v", err)
	}
	if gotMapPath != "submap.map" {
		t.Fatalf("gotMapPath = %q, want submap.map", gotMapPath)
	}
	c.mapsend.cancelNative()
	if cancelCount != 1 {
		t.Fatalf("expected cancelCount=1, got %d", cancelCount)
	}

	// onMapDownloadStart error path (sz == 0 -> cancels).
	c.mapsend.onMapDownloadStart("bad", 0)
	if cancelCount != 2 || c.mapsend.downloadOK {
		t.Fatalf("expected cancelCount=2 on failed start")
	}

	// onMapDownloadStart success (no slash, appends .map) + parts + completion.
	c.mapsend.onMapDownloadStart("GoodMap", 10)
	if gotMapPath != "goodmap.map" {
		t.Fatalf("gotMapPath = %q, want goodmap.map", gotMapPath)
	}
	c.mapsend.onMapDownloadPart(1, nil) // empty data early return
	c.mapsend.onMapDownloadPart(1, []byte("12345"))
	if receiveCount != 0 {
		t.Fatalf("expected incomplete after first part")
	}
	c.mapsend.onMapDownloadPart(2, []byte("67890"))
	if receiveCount != 1 || !c.mapsend.downloadOK || c.mapsend.Downloading() {
		t.Fatalf("expected complete after second part")
	}

	// onMapDownloadStart + onMapDownloadAbort.
	c.mapsend.onMapDownloadStart("abortmap", 10)
	c.mapsend.onMapDownloadAbort()
	if c.mapsend.Downloading() || c.mapsend.downloadOK {
		t.Fatalf("expected flags false after abort")
	}

	// Cancel: native path.
	c.mapsend.onMapDownloadStart("cancelmap", 10)
	c.mapsend.Cancel()
	if cancelCount != 3 {
		t.Fatalf("expected cancelCount=3 after native Cancel, got %d", cancelCount)
	}

	// Cancel: non-native HTTP cancel paths (context.Canceled and non-cancel error).
	c.mapsend.native = false
	ch1 := make(chan error, 1)
	ch1 <- context.Canceled
	canceled := false
	c.mapsend.cancel = func() { canceled = true }
	c.mapsend.done = ch1
	c.mapsend.Cancel()
	if !canceled || c.mapsend.cancel != nil || c.mapsend.done != nil {
		t.Fatalf("HTTP cancel (context.Canceled) failed")
	}

	ch2 := make(chan error, 1)
	ch2 <- errors.New("http error")
	c.mapsend.cancel = func() {}
	c.mapsend.done = ch2
	c.mapsend.Cancel()

	// Cancel when cancel == nil.
	c.mapsend.Cancel()

	// CloseDialog (non-nil then nil).
	c.mapsend.CloseDialog()
	c.mapsend.CloseDialog()

	// ShowMapDownload: use a minimal synthetic mapdnld.wnd (no font/image deps).
	minWnd := "WINDOW\n  1600 0 0 1024 768 USER;\n  STATUS = ENABLED+ABOVE;\nEND\n"
	diffWriteFile(t, filepath.Join(tmp, "window", "mapdnld.wnd"), []byte(minWnd))
	t.Chdir(tmp)
	videoSetMaxSize(image.Pt(800, 600))
	nox_win_width_game = 1024
	nox_win_height_game = 768
	c.ShowMapDownload()
	if c.mapsend.win == nil {
		t.Fatalf("ShowMapDownload left win nil")
	}
	c.mapsend.CloseDialog()

	// dialogEvents: non-key, non-Esc, Esc released, Esc pressed.
	if resp := c.dialogEvents(nil, gui.WindowEvent(nil)); resp != nil {
		t.Fatalf("expected nil for non-key event")
	}
	if resp := c.dialogEvents(nil, gui.WindowKeyPress{Key: keybind.KeySpace, Pressed: true}); resp != nil {
		t.Fatalf("expected nil for non-Esc key")
	}
	if resp := c.dialogEvents(nil, gui.WindowKeyPress{Key: keybind.KeyEsc, Pressed: false}); resp == nil {
		t.Fatalf("expected non-nil for Esc release")
	}
	noxflags.SetGame(noxflags.GameFlag21 | noxflags.GameFlag24)
	if resp := c.dialogEvents(nil, gui.WindowKeyPress{Key: keybind.KeyEsc, Pressed: true}); resp == nil {
		t.Fatalf("expected non-nil for Esc press")
	}
	if noxflags.HasGame(noxflags.GameFlag21 | noxflags.GameFlag24) {
		t.Fatalf("expected GameFlag21|GameFlag24 unset after Esc")
	}

	// dialogProc: non-0x4007, 0x4007 with ID != 1601, 0x4007 with ID == 1601.
	if resp := c.dialogProc(nil, gui.WindowEvent(nil)); resp != nil {
		t.Fatalf("expected nil for unknown event")
	}
	otherWin := c.GUI.NewWindowRaw(nil, 0, 0, 0, 10, 10, nil)
	otherWin.SetID(999)
	defer otherWin.Destroy()
	if resp := c.dialogProc(nil, &WindowEvent0x4007{Win: otherWin}); resp != nil {
		t.Fatalf("expected nil for ID != 1601")
	}
	cancelWin := c.GUI.NewWindowRaw(nil, 0, 0, 0, 10, 10, nil)
	cancelWin.SetID(1601)
	defer cancelWin.Destroy()
	noxflags.SetGame(noxflags.GameFlag21 | noxflags.GameFlag24)
	if resp := c.dialogProc(nil, &WindowEvent0x4007{Win: cancelWin}); resp == nil {
		t.Fatalf("expected non-nil for ID == 1601")
	}
	if noxflags.HasGame(noxflags.GameFlag21 | noxflags.GameFlag24) {
		t.Fatalf("expected flags unset after dialogProc cancel")
	}
}

func TestDifferentialMapsHeaderSectionsAndScriptObj(t *testing.T) {
	s, _ := setupDiffServerClient(t)
	tmp := t.TempDir()
	datapath.SetData(tmp)

	// CRC get/set (both changed and unchanged).
	saveMemmapBytes(t, 0x5D4594, 3604, 4)
	nox_xxx_mapSetCrcMB_409B10(0xAABBCCDD)
	if got := nox_xxx_mapCrcGetMB_409B00(); got != 0xAABBCCDD {
		t.Fatalf("map CRC = 0x%X, want 0xAABBCCDD", got)
	}
	nox_xxx_mapSetCrcMB_409B10(0xAABBCCDD) // unchanged branch

	// mapReadCryptHeader: EOF, 0xFADEBEEF, 0xFADEFACE, bad magic.
	emptyFile := filepath.Join(tmp, "empty.map")
	diffWriteFile(t, emptyFile, nil)
	if err := cryptfile.OpenGlobal(emptyFile, cryptfile.ReadOnly, crypt.MapKey); err != nil {
		t.Fatal(err)
	}
	if _, err := mapReadCryptHeader(cryptfile.Global()); err == nil {
		t.Fatalf("expected EOF error on empty header")
	}
	cryptfile.Close()

	faceFile := filepath.Join(tmp, "face.map")
	if err := cryptfile.OpenGlobal(faceFile, cryptfile.WriteOnly, crypt.MapKey); err != nil {
		t.Fatal(err)
	}
	cryptfile.Global().WriteU32(0xFADEFACE)
	cryptfile.Global().WriteU32(0) // 8-byte alignment pad
	cryptfile.Global().WriteU32(0x12345678)
	cryptfile.Close()
	if err := cryptfile.OpenGlobal(faceFile, cryptfile.ReadOnly, crypt.MapKey); err != nil {
		t.Fatal(err)
	}
	if v, err := mapReadCryptHeader(cryptfile.Global()); err != nil || v != 0x12345678 {
		t.Fatalf("FADEFACE header = (0x%X, %v)", v, err)
	}
	cryptfile.Close()

	badMagicFile := filepath.Join(tmp, "maps", "badmagic", "badmagic.map")
	diffWriteSyntheticMapHeader(t, badMagicFile, 0xDEADBEEF, true)
	if err := nox_common_checkMapFile("badmagic"); err == nil {
		t.Fatalf("expected error on bad magic")
	}

	// nox_server_mapRWScriptObject_505A40: ALL write & read branches!
	ncPath := datapath.Data(asm.NCobjName)
	soFile := filepath.Join(tmp, "scriptobj.bin")

	// Write 1: nc.obj missing -> writes u32(0).
	_ = os.RemoveAll(ncPath)
	cf, err := cryptfile.OpenFile(soFile, cryptfile.WriteOnly, crypt.MapKey)
	if err != nil {
		t.Fatal(err)
	}
	if err := nox_server_mapRWScriptObject_505A40(cf, nil); err != nil {
		t.Fatalf("write missing nc.obj failed: %v", err)
	}
	cf.Close()

	// Write 2: nc.obj exists with size 0.
	diffWriteFile(t, ncPath, nil)
	cf, err = cryptfile.OpenFile(soFile, cryptfile.WriteOnly, crypt.MapKey)
	if err != nil {
		t.Fatal(err)
	}
	if err := nox_server_mapRWScriptObject_505A40(cf, nil); err != nil {
		t.Fatalf("write empty nc.obj failed: %v", err)
	}
	cf.Close()

	// Write 3: nc.obj unreadable (0000) -> ifs.Open error (non-NotExist).
	if err := os.Chmod(ncPath, 0o000); err != nil {
		t.Fatal(err)
	}
	cf, err = cryptfile.OpenFile(soFile, cryptfile.WriteOnly, crypt.MapKey)
	if err != nil {
		t.Fatal(err)
	}
	if err := nox_server_mapRWScriptObject_505A40(cf, nil); err == nil {
		t.Fatalf("expected error opening chmod 0000 nc.obj")
	}
	cf.Close()
	_ = os.Chmod(ncPath, 0o644)
	_ = os.Remove(ncPath)

	// Write 4: nc.obj is a symlink to /etc -> Open succeeds, fi.Size() > 0, io.CopyN fails with EISDIR!
	if err := os.Symlink("/etc", ncPath); err != nil {
		t.Fatal(err)
	}
	cf, err = cryptfile.OpenFile(soFile, cryptfile.WriteOnly, crypt.MapKey)
	if err != nil {
		t.Fatal(err)
	}
	if err := nox_server_mapRWScriptObject_505A40(cf, nil); err == nil {
		t.Fatalf("expected io.CopyN error reading directory nc.obj")
	}
	cf.Close()
	_ = os.Remove(ncPath)

	// Write 5: nc.obj with valid minimal asm.Script object data.
	scriptBytes := []byte("SCRIPT03STRG\x00\x00\x00\x00CODE\x00\x00\x00\x00DONE")
	diffWriteFile(t, ncPath, scriptBytes)
	cf, err = cryptfile.OpenFile(soFile, cryptfile.WriteOnly, crypt.MapKey)
	if err != nil {
		t.Fatal(err)
	}
	if err := nox_server_mapRWScriptObject_505A40(cf, nil); err != nil {
		t.Fatalf("write valid nc.obj failed: %v", err)
	}
	cf.Flush()
	cf.Close()

	// Read 1: valid scriptBytes without GameFlag22|GameFlag23 -> reads and parses script!
	noxflags.UnsetGame(noxflags.GameFlag22 | noxflags.GameFlag23)
	cf, err = cryptfile.OpenFile(soFile, cryptfile.ReadOnly, crypt.MapKey)
	if err != nil {
		t.Fatal(err)
	}
	if err := nox_server_mapRWScriptObject_505A40(cf, nil); err != nil {
		t.Fatalf("read valid nc.obj failed: %v", err)
	}
	cf.Close()

	// Read 2: valid scriptBytes WITH GameFlag22 -> returns nil without parsing script.
	noxflags.SetGame(noxflags.GameFlag22)
	cf, err = cryptfile.OpenFile(soFile, cryptfile.ReadOnly, crypt.MapKey)
	if err != nil {
		t.Fatal(err)
	}
	if err := nox_server_mapRWScriptObject_505A40(cf, nil); err != nil {
		t.Fatalf("read with GameFlag22 failed: %v", err)
	}
	cf.Close()
	noxflags.UnsetGame(noxflags.GameFlag22)

	// Read 3: ifs.Create fails (nc.obj is a directory).
	_ = os.RemoveAll(ncPath)
	_ = os.MkdirAll(ncPath, 0o755)
	cf, err = cryptfile.OpenFile(soFile, cryptfile.ReadOnly, crypt.MapKey)
	if err != nil {
		t.Fatal(err)
	}
	if err := nox_server_mapRWScriptObject_505A40(cf, nil); err == nil {
		t.Fatalf("expected ifs.Create error when nc.obj is dir")
	}
	cf.Close()
	_ = os.RemoveAll(ncPath)

	// Read 4: f.Seek fails by placing a FIFO at nc.obj!
	if err := syscall.Mkfifo(ncPath, 0o644); err == nil {
		cf, err = cryptfile.OpenFile(soFile, cryptfile.ReadOnly, crypt.MapKey)
		if err != nil {
			t.Fatal(err)
		}
		if err := nox_server_mapRWScriptObject_505A40(cf, nil); err == nil {
			t.Fatalf("expected Seek error on FIFO nc.obj")
		}
		cf.Close()
		_ = os.Remove(ncPath)
	}

	// Read 5: !cf.ReadOnly() with File.Mode() == binfile.ReadOnly!
	bf, err := binfile.BinfileOpen(soFile, binfile.ReadOnly)
	if err != nil {
		t.Fatal(err)
	}
	_ = bf.SetKey(crypt.MapKey)
	fakeCF := &cryptfile.CryptFile{File: bf}
	if err := nox_server_mapRWScriptObject_505A40(fakeCF, nil); err == nil {
		t.Fatalf("expected unexpected crypt file state error")
	}
	bf.Close()

	// Read 6: unsupported version (0).
	badVerFile := filepath.Join(tmp, "so_badver.bin")
	cf, _ = cryptfile.OpenFile(badVerFile, cryptfile.WriteOnly, crypt.MapKey)
	cf.WriteU16(0)
	cf.Close()
	cf, _ = cryptfile.OpenFile(badVerFile, cryptfile.ReadOnly, crypt.MapKey)
	if err := nox_server_mapRWScriptObject_505A40(cf, nil); err == nil {
		t.Fatalf("expected unsupported version error")
	}
	cf.Close()

	// Read 7: EOF on ReadU32 (only 2 bytes in unkeyed binfile).
	shortFile := filepath.Join(tmp, "so_short.bin")
	cf, _ = cryptfile.OpenFile(shortFile, cryptfile.WriteOnly, -1)
	cf.WriteU16(1)
	cf.Close()
	cf, _ = cryptfile.OpenFile(shortFile, cryptfile.ReadOnly, -1)
	if err := nox_server_mapRWScriptObject_505A40(cf, nil); err == nil {
		t.Fatalf("expected EOF on ReadU32")
	}
	cf.Close()

	// Read 8: truncated body -> io.CopyN fails.
	truncFile := filepath.Join(tmp, "so_trunc.bin")
	cf, _ = cryptfile.OpenFile(truncFile, cryptfile.WriteOnly, -1)
	cf.WriteU16(1)
	cf.WriteU32(100) // claims 100 bytes, has 2
	cf.WriteU16(0)
	cf.Close()
	cf, _ = cryptfile.OpenFile(truncFile, cryptfile.ReadOnly, -1)
	if err := nox_server_mapRWScriptObject_505A40(cf, nil); err == nil {
		t.Fatalf("expected io.CopyN EOF error")
	}
	cf.Close()

	// Read 9: sz == 0 -> early nil return.
	zeroFile := filepath.Join(tmp, "so_zero.bin")
	cf, _ = cryptfile.OpenFile(zeroFile, cryptfile.WriteOnly, -1)
	cf.WriteU16(1)
	cf.WriteU32(0)
	cf.Close()
	cf, _ = cryptfile.OpenFile(zeroFile, cryptfile.ReadOnly, -1)
	if err := nox_server_mapRWScriptObject_505A40(cf, nil); err != nil {
		t.Fatalf("expected nil for sz==0, got %v", err)
	}
	cf.Close()

	// Read 10: invalid script bytes -> s.noxScript.ReadScript returns error.
	badScriptFile := filepath.Join(tmp, "so_badscript.bin")
	cf, _ = cryptfile.OpenFile(badScriptFile, cryptfile.WriteOnly, -1)
	cf.WriteU16(1)
	cf.WriteU32(8)
	cf.Write([]byte("NOTSCRPT"))
	cf.Close()
	cf, _ = cryptfile.OpenFile(badScriptFile, cryptfile.ReadOnly, -1)
	if err := nox_server_mapRWScriptObject_505A40(cf, nil); err == nil {
		t.Fatalf("expected ReadScript error for invalid script bytes")
	}
	cf.Close()

	// nox_xxx_mapReadSection & nox_xxx_mapReadSectionSpecial_426F40.
	if ok, err := nox_xxx_mapReadSection(nil, nil, "NoSuchSection"); ok || err != nil {
		t.Fatalf("unknown section = (%v, %v), want (false, nil)", ok, err)
	}
	if err := nox_xxx_mapReadSectionSpecial_426F40(nil, "ObjectData", nil); err == nil {
		t.Fatalf("expected error for nil fnc")
	}
	if err := nox_xxx_mapReadSectionSpecial_426F40(nil, "NoSuchSection", func(unsafe.Pointer) int { return 1 }); err != nil {
		t.Fatalf("expected nil for unknown special section, got %v", err)
	}
	if err := nox_xxx_mapReadSectionSpecial_426F40(nil, "ObjectData", func(unsafe.Pointer) int { return 0 }); err == nil {
		t.Fatalf("expected error when special fnc returns 0")
	}
	if err := nox_xxx_mapReadSectionSpecial_426F40(nil, "ObjectData", func(unsafe.Pointer) int { return 1 }); err != nil {
		t.Fatalf("expected nil when special fnc returns 1, got %v", err)
	}
	_ = s
}

func TestDifferentialMapsParseWriteClientAndCleanup(t *testing.T) {
	s, _ := setupDiffServerClient(t)
	s.Map.Init()
	s.Walls.Init()
	s.Walls.Reset()
	s.Walls.ResetDefs()
	s.MapGroups.Init()
	s.WPs.Sub_579A30()
	s.Types.Free()
	legacy.Nox_xxx_tileAlloc_410F60_init()

	origTOC := objectTypeCode16ByInd
	origTOCLen := objectTypeCode16ByInd_len
	t.Cleanup(func() {
		objectTypeCode16ByInd = origTOC
		objectTypeCode16ByInd_len = origTOCLen
		s.Types.Free()
		s.MapGroups.Free()
		s.WPs.Sub_579A30()
		s.Walls.Reset()
		legacy.Nox_xxx_tileFree_410FC0_free()
	})

	tmp := t.TempDir()
	datapath.SetData(tmp)

	// Register object types for map object read/write tests.
	for _, nm := range []string{"DiffMapObj", "DiffMapWeapon", "DiffMapAmmo"} {
		if err := s.Types.ReadObjectType(&things.Thing{Name: nm}); err != nil {
			t.Fatalf("ReadObjectType(%s): %v", nm, err)
		}
	}
	tObj := s.Types.ByID("DiffMapObj")
	tObj.SetAllowed(true)
	tObj.Icon = 1
	tWeap := s.Types.ByID("DiffMapWeapon")
	tWeap.SetAllowed(true)
	tWeap.Icon = 1
	tAmmo := s.Types.ByID("DiffMapAmmo")
	tAmmo.SetAllowed(true)
	tAmmo.Icon = 1

	okXfer := server.NewXfer("DiffMapOKXfer", func(obj *server.Object, a2 unsafe.Pointer) int {
		if err := nox_xxx_XFerDefault4F49A0(cryptfile.Global(), obj, a2); err != nil {
			return 0
		}
		return 1
	})
	failXfer := server.NewXfer("DiffMapFailXfer", func(obj *server.Object, a2 unsafe.Pointer) int { return 0 })
	tObj.Xfer = okXfer
	tWeap.Xfer = okXfer
	tAmmo.Xfer = okXfer

	// Load TOC for reading.
	objectTypeCode16ByInd = make([]uint16, 64)
	tocPath := filepath.Join(tmp, "toc.bin")
	_ = cryptfile.OpenGlobal(tocPath, cryptfile.WriteOnly, crypt.MapKey)
	cf := cryptfile.Global()
	cf.WriteU16(1)
	cf.WriteU16(2)
	cf.WriteU16(1)
	cf.WriteString8("DiffMapObj")
	cf.WriteU16(2)
	cf.WriteString8("DiffMapAmmo")
	cryptfile.Close()
	_ = cryptfile.OpenGlobal(tocPath, cryptfile.ReadOnly, crypt.MapKey)
	_ = legacy.Nox_server_mapRWObjectTOC_428B30(cryptfile.Global(), nil)
	cryptfile.Close()

	// 1. Test sub_4280E0 diamond bounds (all rejection branches + inside).
	// Diamond centered at (100, 100) with radius 50:
	// top=(100,50), left=(50,100), right=(150,100), bottom=(100,150).
	corners := [4]image.Point{
		{X: 100, Y: 50},
		{X: 50, Y: 100},
		{X: 150, Y: 100},
		{X: 100, Y: 150},
	}
	if sub_4280E0(image.Pt(10, 100), &corners[0]) { // X < left.X
		t.Fatalf("expected outside bbox")
	}
	if sub_4280E0(image.Pt(60, 130), &corners[0]) { // Y > left.Y && X < left.X + Y - left.Y (50+30=80)
		t.Fatalf("expected outside bottom-left")
	}
	if sub_4280E0(image.Pt(60, 70), &corners[0]) { // Y <= left.Y && X < top.X + top.Y - Y (100+50-70=80)
		t.Fatalf("expected outside top-left")
	}
	if sub_4280E0(image.Pt(140, 130), &corners[0]) { // Y > right.Y && X > right.X + right.Y - Y (150+100-130=120)
		t.Fatalf("expected outside bottom-right")
	}
	if sub_4280E0(image.Pt(140, 70), &corners[0]) { // Y <= right.Y && X > top.X + Y - top.Y (100+70-50=120)
		t.Fatalf("expected outside top-right")
	}
	if !sub_4280E0(image.Pt(100, 100), &corners[0]) {
		t.Fatalf("expected center inside diamond")
	}

	// 2. Test nox_server_mapRWObjectData_504CF0 (vers > 1, write errors, write success with missiles/weapons/a2, read errors, read success with FlagTransient & a2).
	odBadVer := filepath.Join(tmp, "od_badver.bin")
	cf, _ = cryptfile.OpenFile(odBadVer, cryptfile.WriteOnly, -1)
	cf.WriteU16(2)
	cf.Close()
	cf, _ = cryptfile.OpenFile(odBadVer, cryptfile.ReadOnly, -1)
	if err := nox_server_mapRWObjectData_504CF0(cf, nil); err == nil {
		t.Fatalf("expected wrong section version error")
	}
	cf.Close()

	// Write failure on Objs.First (unmapped TypeInd -> saveObj returns 0).
	objectTypeCode16ByInd = make([]uint16, 64)
	objectTypeCode16ByInd_len = 0
	o1 := s.Objs.NewObject(tObj)
	o1.PosVec = types.Ptf(100, 100)
	o1.ObjNext = s.Objs.List
	s.Objs.List = o1

	odFail1 := filepath.Join(tmp, "od_fail1.bin")
	_ = cryptfile.OpenGlobal(odFail1, cryptfile.WriteOnly, crypt.MapKey)
	if err := nox_server_mapRWObjectData_504CF0(cryptfile.Global(), nil); err == nil {
		t.Fatalf("expected write error for unmapped regular object")
	}
	cryptfile.Close()

	// Now map tObj, add missile that fails to save (unmapped tAmmo) + out-of-bounds missile + weapon missile with item.
	objectTypeCode16ByInd[tObj.Ind()] = 1
	mOut := s.Objs.NewObject(tObj)
	mOut.PosVec = types.Ptf(500, 500) // outside diamond
	mFail := s.Objs.NewObject(tAmmo)
	mFail.PosVec = types.Ptf(100, 100) // inside diamond, unmapped -> error
	mOut.ObjNext = mFail
	s.Objs.MissileList = mOut

	odFail2 := filepath.Join(tmp, "od_fail2.bin")
	_ = cryptfile.OpenGlobal(odFail2, cryptfile.WriteOnly, crypt.MapKey)
	if err := nox_server_mapRWObjectData_504CF0(cryptfile.Global(), unsafe.Pointer(&corners[0])); err == nil {
		t.Fatalf("expected write error for unmapped missile object")
	}
	cryptfile.Close()

	// Now map tAmmo, make a weapon missile with SubClass&0x40 and an InvFirstItem, and write cleanly!
	objectTypeCode16ByInd[tAmmo.Ind()] = 2
	mWeap := s.Objs.NewObject(tWeap)
	mWeap.ObjClass = object.ClassWeapon
	mWeap.ObjSubClass = 0x40
	mWeap.PosVec = types.Ptf(100, 100)
	mChild := s.Objs.NewObject(tAmmo)
	mChild.Xfer = okXfer
	mWeap.InvFirstItem = mChild
	mOut.ObjNext = mWeap
	mWeap.ObjNext = mFail
	mFail.ObjNext = nil

	o1.ObjFlags |= object.FlagTransient
	o1.Field32 = 50
	noxflags.SetGame(noxflags.GameHost)
	noxflags.UnsetGame(noxflags.GameFlag22 | noxflags.GameFlag23)

	odOK := filepath.Join(tmp, "od_ok.bin")
	_ = cryptfile.OpenGlobal(odOK, cryptfile.WriteOnly, crypt.MapKey)
	if err := nox_server_mapRWObjectData_504CF0(cryptfile.Global(), unsafe.Pointer(&corners[0])); err != nil {
		cryptfile.Close()
		t.Fatalf("write ObjectData failed: %v", err)
	}
	cryptfile.Close()
	s.Objs.List = nil
	s.Objs.MissileList = nil

	// Read back odOK with a2 != nil (hits FlagTransient + PlaceLoadedObject == 1 -> unitSetDecayTime).
	_ = cryptfile.OpenGlobal(odOK, cryptfile.ReadOnly, crypt.MapKey)
	if err := nox_server_mapRWObjectData_504CF0(cryptfile.Global(), unsafe.Pointer(&corners[0])); err != nil {
		cryptfile.Close()
		t.Fatalf("read ObjectData failed: %v", err)
	}
	cryptfile.Close()

	// Read empty ObjectData (v12 == 0).
	odEmpty := filepath.Join(tmp, "od_empty.bin")
	_ = cryptfile.OpenGlobal(odEmpty, cryptfile.WriteOnly, -1)
	cryptfile.Global().WriteU16(1)
	cryptfile.Global().WriteU16(0)
	cryptfile.Close()
	_ = cryptfile.OpenGlobal(odEmpty, cryptfile.ReadOnly, -1)
	if err := nox_server_mapRWObjectData_504CF0(cryptfile.Global(), nil); err != nil {
		cryptfile.Close()
		t.Fatalf("read empty ObjectData failed: %v", err)
	}
	cryptfile.Close()

	// Read ObjectData error 1: unknown TOC ID (typ == nil).
	odBadTyp := filepath.Join(tmp, "od_badtyp.bin")
	_ = cryptfile.OpenGlobal(odBadTyp, cryptfile.WriteOnly, -1)
	cf = cryptfile.Global()
	cf.WriteU16(1)
	cf.WriteU16(999)
	cf.WriteU32(0)
	cryptfile.Close()
	_ = cryptfile.OpenGlobal(odBadTyp, cryptfile.ReadOnly, -1)
	if err := nox_server_mapRWObjectData_504CF0(cryptfile.Global(), nil); err == nil {
		t.Fatalf("expected error for unknown TOC type")
	}
	cryptfile.Close()

	// Read ObjectData error 2: CallXfer fails.
	tObj.Xfer = failXfer
	odBadXfer := filepath.Join(tmp, "od_badxfer.bin")
	_ = cryptfile.OpenGlobal(odBadXfer, cryptfile.WriteOnly, -1)
	cf = cryptfile.Global()
	cf.WriteU16(1)
	cf.WriteU16(1) // DiffMapObj
	cf.WriteU32(0)
	cryptfile.Close()
	_ = cryptfile.OpenGlobal(odBadXfer, cryptfile.ReadOnly, -1)
	if err := nox_server_mapRWObjectData_504CF0(cryptfile.Global(), nil); err == nil {
		t.Fatalf("expected error for failing xfer decode")
	}
	cryptfile.Close()
	tObj.Xfer = okXfer

	// 3. Test nox_xxx_mapWriteSectionsMB_426E20 (both error path and success path).
	// Error path: make nc.obj a symlink to /etc so ScriptObject section fails during write!
	ncPath := datapath.Data(asm.NCobjName)
	_ = os.RemoveAll(ncPath)
	_ = os.Symlink("/etc", ncPath)
	wsFail := filepath.Join(tmp, "ws_fail.bin")
	_ = cryptfile.OpenGlobal(wsFail, cryptfile.WriteOnly, crypt.MapKey)
	if got := nox_xxx_mapWriteSectionsMB_426E20(nil); got != 0 {
		t.Fatalf("expected mapWriteSectionsMB == 0 when ScriptObject fails, got %d", got)
	}
	cryptfile.Close()
	_ = os.Remove(ncPath)

	// Success path: write all sections cleanly!
	wsOK := filepath.Join(tmp, "ws_ok.bin")
	_ = cryptfile.OpenGlobal(wsOK, cryptfile.WriteOnly, crypt.MapKey)
	if got := nox_xxx_mapWriteSectionsMB_426E20(nil); got != 1 {
		cryptfile.Close()
		t.Fatalf("expected mapWriteSectionsMB == 1, got %d", got)
	}
	cryptfile.Close()

	// 4. Test nox_xxx_serverParseEntireMap_4CFCE0:
	// 4a. EOF reading next section name.
	pmEOF := filepath.Join(tmp, "pm_eof.bin")
	_ = cryptfile.OpenGlobal(pmEOF, cryptfile.WriteOnly, -1)
	cryptfile.Global().WriteU32(1)
	cryptfile.Global().WriteU32(2)
	cryptfile.Close()
	_ = cryptfile.OpenGlobal(pmEOF, cryptfile.ReadOnly, -1)
	if err := s.nox_xxx_serverParseEntireMap_4CFCE0(cryptfile.Global()); err == nil {
		t.Fatalf("expected EOF error in serverParseEntireMap")
	}
	cryptfile.Close()

	// 4b. Known section returns error (ScriptData or ScriptObject version 0).
	pmSecErr := filepath.Join(tmp, "pm_secerr.bin")
	_ = cryptfile.OpenGlobal(pmSecErr, cryptfile.WriteOnly, -1)
	cf = cryptfile.Global()
	cf.WriteU32(0)
	cf.WriteU32(0)
	cf.WriteString8("ScriptObject")
	cf.WriteU32(0)
	cf.WriteU16(0) // invalid version
	cryptfile.Close()
	_ = cryptfile.OpenGlobal(pmSecErr, cryptfile.ReadOnly, -1)
	if err := s.nox_xxx_serverParseEntireMap_4CFCE0(cryptfile.Global()); err == nil {
		t.Fatalf("expected section error in serverParseEntireMap")
	}
	cryptfile.Close()

	// 4c. Unknown section name -> invalid object type.
	pmBadObj := filepath.Join(tmp, "pm_badobj.bin")
	_ = cryptfile.OpenGlobal(pmBadObj, cryptfile.WriteOnly, -1)
	cf = cryptfile.Global()
	cf.WriteU32(0)
	cf.WriteU32(0)
	cf.WriteString8("NoSuchObjType")
	cf.WriteU32(0)
	cryptfile.Close()
	_ = cryptfile.OpenGlobal(pmBadObj, cryptfile.ReadOnly, -1)
	if err := s.nox_xxx_serverParseEntireMap_4CFCE0(cryptfile.Global()); err == nil {
		t.Fatalf("expected invalid object type error")
	}
	cryptfile.Close()

	// 4d. Unknown section name matching valid object type whose CallXfer fails.
	tObj.Xfer = failXfer
	pmObjXferErr := filepath.Join(tmp, "pm_objxfererr.bin")
	_ = cryptfile.OpenGlobal(pmObjXferErr, cryptfile.WriteOnly, -1)
	cf = cryptfile.Global()
	cf.WriteU32(0)
	cf.WriteU32(0)
	cf.WriteString8("DiffMapObj")
	cf.WriteU32(0)
	cryptfile.Close()
	_ = cryptfile.OpenGlobal(pmObjXferErr, cryptfile.ReadOnly, -1)
	if err := s.nox_xxx_serverParseEntireMap_4CFCE0(cryptfile.Global()); err == nil {
		t.Fatalf("expected object CallXfer error")
	}
	cryptfile.Close()
	tObj.Xfer = okXfer

	// 4e. Valid object + ScriptData section + empty section -> Sub_579CA0() == 0 error!
	pmWPBad := filepath.Join(tmp, "pm_wpbad.bin")
	_ = cryptfile.OpenGlobal(pmWPBad, cryptfile.WriteOnly, crypt.MapKey)
	cf = cryptfile.Global()
	cf.WriteU32(0)
	cf.WriteU32(0)
	// ScriptData section (version 1, empty count 0)
	cf.WriteString8("ScriptData")
	cf.SectionStart()
	cf.WriteU16(1)
	cf.WriteU8(0)
	cf.SectionEnd()
	// Inline object of type DiffMapObj
	cf.WriteString8("DiffMapObj")
	cf.SectionStart()
	tmpObj := s.Objs.NewObject(tObj)
	_ = nox_xxx_XFerDefault4F49A0(cf, tmpObj, nil)
	cf.SectionEnd()
	// End sentinel
	cf.WriteString8("")
	cf.Flush()
	cryptfile.Close()

	badWP := s.WPs.Nox_xxx_waypointNewNotMap_579970(1, types.Ptf(10, 10))
	badWP.PointsCnt = 1
	badWP.Field348[0] = 99999 // unresolved -> Sub_579CA0() returns 0!
	_ = cryptfile.OpenGlobal(pmWPBad, cryptfile.ReadOnly, crypt.MapKey)
	if err := s.nox_xxx_serverParseEntireMap_4CFCE0(cryptfile.Global()); err == nil {
		t.Fatalf("expected sub_579CA0 error")
	}
	cryptfile.Close()

	// 4f. Fix waypoint and parse cleanly with GameHost set -> succeeds!
	badWP.PointsCnt = 0
	noxflags.SetGame(noxflags.GameHost)
	_ = cryptfile.OpenGlobal(pmWPBad, cryptfile.ReadOnly, crypt.MapKey)
	if err := s.nox_xxx_serverParseEntireMap_4CFCE0(cryptfile.Global()); err != nil {
		cryptfile.Close()
		t.Fatalf("serverParseEntireMap valid failed: %v", err)
	}
	cryptfile.Close()

	// 5. Test nox_xxx_mapCliReadAllA and nox_xxx_mapCliReadAll_4AC2B0!
	// 5a. mapCliReadAllA open error, bad header, EOF reading section.
	if err := nox_xxx_mapCliReadAllA(filepath.Join(tmp, "missing.map")); err == nil {
		t.Fatalf("expected open error")
	}
	if err := nox_xxx_mapCliReadAllA(emptyFileForMapTest(t, tmp)); err == nil {
		t.Fatalf("expected header error")
	}
	eofMap := filepath.Join(tmp, "cli_eof.map")
	_ = cryptfile.OpenGlobal(eofMap, cryptfile.WriteOnly, crypt.MapKey)
	cryptfile.Global().WriteU32(0xFADEBEEF)
	cryptfile.Global().WriteU32(0)
	cryptfile.Global().WriteU32(0)
	cryptfile.Global().WriteU8(20) // claims 20-byte section name, hits EOF!
	cryptfile.Global().Flush()
	cryptfile.Close()
	if err := nox_xxx_mapCliReadAllA(eofMap); err == nil {
		t.Fatalf("expected EOF error reading section")
	}

	// 5b. mapCliReadAllA with GameHost=false and failing section (berr != nil).
	badSecMap := filepath.Join(tmp, "cli_badsec.map")
	_ = cryptfile.OpenGlobal(badSecMap, cryptfile.WriteOnly, crypt.MapKey)
	cf = cryptfile.Global()
	cf.WriteU32(0xFADEBEEF)
	cf.WriteU32(0)
	cf.WriteU32(0)
	cf.WriteString8("ScriptObject")
	cf.SectionStart()
	cf.WriteU16(0) // invalid version
	cf.SectionEnd()
	cryptfile.Close()
	noxflags.UnsetGame(noxflags.GameHost)
	if err := nox_xxx_mapCliReadAllA(badSecMap); err == nil {
		t.Fatalf("expected section error in mapCliReadAllA")
	}

	// 5c. Build a valid minimal client map with ObjectData (empty), MapInfo, and "" terminator.
	validCliMap := filepath.Join(tmp, "maps", "clitest", "clitest.map")
	if err := os.MkdirAll(filepath.Dir(validCliMap), 0o755); err != nil {
		t.Fatal(err)
	}
	_ = cryptfile.OpenGlobal(validCliMap, cryptfile.WriteOnly, crypt.MapKey)
	cf = cryptfile.Global()
	cf.WriteU32(0xFADEBEEF)
	cf.WriteU32(0)
	cf.WriteU32(0)
	cf.WriteString8("MapInfo")
	cf.SectionStart()
	_ = legacy.Nox_server_mapRWMapInfo_42A6E0(cf, nil)
	cf.SectionEnd()
	cf.WriteString8("ObjectData")
	cf.SectionStart()
	cf.WriteU16(1)
	cf.WriteU16(0)
	cf.SectionEnd()
	cf.WriteString8("")
	cryptfile.Close()

	// Test mapCliReadAllA with GameHost=true (skips MapInfo via Seek, reads ObjectData via special).
	noxflags.SetGame(noxflags.GameHost)
	if err := nox_xxx_mapCliReadAllA(validCliMap); err != nil {
		t.Fatalf("mapCliReadAllA(GameHost=true) failed: %v", err)
	}

	// Test mapCliReadAll_4AC2B0 error paths:
	if err := nox_xxx_mapCliReadAll_4AC2B0(""); err == nil {
		t.Fatalf("expected error for empty map name")
	}
	if err := nox_xxx_mapCliReadAll_4AC2B0("nonexistent.map"); err == nil {
		t.Fatalf("expected error for missing map & nxz")
	}
	// Non-NotExist stat error on fpath: put a regular file where dir is expected.
	diffWriteFile(t, filepath.Join(tmp, "notadir"), []byte("x"))
	if err := nox_xxx_mapCliReadAll_4AC2B0(filepath.Join(tmp, "notadir", "foo", "foo.map")); err == nil {
		t.Fatalf("expected stat error on non-dir path")
	}
	// Invalid .nxz file (truncated header) -> nxz.DecompressFile error.
	badNxzDir := filepath.Join(tmp, "maps", "badnxz")
	diffWriteFile(t, filepath.Join(badNxzDir, "badnxz.nxz"), []byte{1})
	if err := nox_xxx_mapCliReadAll_4AC2B0(filepath.Join(badNxzDir, "badnxz.map")); err == nil {
		t.Fatalf("expected decompress error on bad nxz")
	}
	// Non-NotExist stat error on zname: create dir/sub/badstat.nxz inside unreadable dir?
	// Easier: create a file at maps/badstat/badstat.map? No, fpath must return IsNotExist, zname must return non-IsNotExist.
	// Put a symlink loop at zname! os.Stat on a symlink loop returns ELOOP (not IsNotExist)!
	loopDir := filepath.Join(tmp, "maps", "loopmap")
	_ = os.MkdirAll(loopDir, 0o755)
	_ = os.Symlink(filepath.Join(loopDir, "loopmap.nxz"), filepath.Join(loopDir, "loopmap.nxz"))
	if err := nox_xxx_mapCliReadAll_4AC2B0(filepath.Join(loopDir, "loopmap.map")); err == nil {
		t.Fatalf("expected ELOOP error on zname")
	}
	// mapCliReadAllA error inside mapCliReadAll_4AC2B0 (dir must end with map name!).
	eofMapDir := filepath.Join(tmp, "maps", "clieof", "clieof.map")
	if err := os.MkdirAll(filepath.Dir(eofMapDir), 0o755); err != nil {
		t.Fatal(err)
	}
	_ = cryptfile.OpenGlobal(eofMapDir, cryptfile.WriteOnly, crypt.MapKey)
	cryptfile.Global().WriteU32(0xDEADBEEF) // invalid magic -> mapCliReadAllA fails!
	cryptfile.Global().Flush()
	cryptfile.Close()
	if err := nox_xxx_mapCliReadAll_4AC2B0(eofMapDir); err == nil {
		t.Fatalf("expected mapCliReadAllA error")
	}

	// Valid .nxz decompression + full mapCliReadAll_4AC2B0 execution (including negative 3800 + Sub_461450 == 1)!
	nxzDir := filepath.Join(tmp, "maps", "nxzok")
	_ = os.MkdirAll(nxzDir, 0o755)
	nxzPath := filepath.Join(nxzDir, "nxzok.nxz")
	if err := nxz.CompressFile(validCliMap, nxzPath); err != nil {
		t.Fatalf("nxz.CompressFile: %v", err)
	}
	pl, _ := setupDiffPlayerWithUnit(t, s, 0, "CliMapPlr", player.Warrior, types.Ptf(100, 100))
	legacy.ClientSetPlayerNetCode(pl.NetCode())
	saveMemmapBytes(t, 0x973F18, 3800, 4)
	saveMemmapBytes(t, 0x5D4594, 1049688, 4)
	*memmap.PtrInt32(0x973F18, 3800) = -1
	*memmap.PtrUint32(0x5D4594, 1049688) = 1
	origGuiConRoot, origGuiConScroll, origGuiConInput := guiCon.root, guiCon.scrollbox, guiCon.input
	guiCon.root, guiCon.scrollbox, guiCon.input = nil, nil, nil
	t.Cleanup(func() {
		guiCon.root, guiCon.scrollbox, guiCon.input = origGuiConRoot, origGuiConScroll, origGuiConInput
	})
	if err := nox_xxx_mapCliReadAll_4AC2B0(filepath.Join(nxzDir, "nxzok.map")); err != nil {
		t.Fatalf("mapCliReadAll_4AC2B0(nxz) failed: %v", err)
	}

	// 6. Test Nox_xxx_free503F40 (all 5 linked lists) + Nox_xxx_mapReset5028E0.
	legacy.Set_dword_5d4594_1599476(0)
	// List 1: 1599540 (objects)
	freeObj := s.Objs.NewObject(tObj)
	n1, _ := alloc.New(mapDblListNode{})
	n1.Data = freeObj.CObj()
	legacy.Set_dword_5d4594_1599540(unsafe.Pointer(n1))
	// List 2: 1599548 (generic data)
	n2, _ := alloc.New(mapDblListNode{})
	n2.Data = unsafe.Pointer(n2)
	legacy.Set_dword_5d4594_1599548(unsafe.Pointer(n2))
	// List 3: 1599556 (tile list with nested Next)
	tileChild, _ := alloc.New(mapio.Tile{})
	tileHead := &mapTileNode{Next: (*mapTileNode)(unsafe.Pointer(tileChild))}
	n3, _ := alloc.New(mapTileListItem{})
	n3.Tile = tileHead
	legacy.Set_dword_5d4594_1599556(unsafe.Pointer(n3))
	// List 4: 1599532 (walls with Flags4 & 0x4 != 0)
	wlTmp := &server.Wall{Flags4: 0x4, Data: unsafe.Pointer(n1)}
	n4, _ := alloc.New(mapDblListNode{})
	n4.Data = unsafe.Pointer(wlTmp)
	legacy.Set_dword_5d4594_1599532(unsafe.Pointer(n4))
	// List 5: s.MapGroups.Refs with group + item
	s.MapGroups.Sub504600("FreeGrp", 77, byte(server.MapGroupObjects))
	s.MapGroups.Sub5046A0([]uint32{1}, 77)

	s.Nox_xxx_free503F40()
	if s.MapGroups.Refs != nil || wlTmp.Data != nil {
		t.Fatalf("Nox_xxx_free503F40 did not clean up refs/walls")
	}

	// 7. Test nox_xxx_mapSetDataDefault_416500.
	nox_xxx_mapSetDataDefault_416500()
	sst := getServerSettings()
	if sst.Field52 != 32 || sst.Field53 != 32 || *(*uint32)(unsafe.Pointer(&sst.AudioThreshold)) != 20 {
		t.Fatalf("unexpected default server settings: %+v", sst)
	}
}

func emptyFileForMapTest(t *testing.T, dir string) string {
	t.Helper()
	p := filepath.Join(dir, "empty_cli.map")
	diffWriteFile(t, p, nil)
	return p
}
