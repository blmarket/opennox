package opennox

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/noxnet/netxfer"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"
	crypt "github.com/opennox/noxcrypt"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func saveSaveGlobals(t *testing.T) {
	t.Helper()
	o1563044 := dword_5d4594_1563044
	o1563064 := dword_5d4594_1563064
	o1563048 := dword_5d4594_1563048
	o825756 := dword_5d4594_825756
	oClosing := nox_xxx_serverIsClosing_825764
	o1563080 := dword_5d4594_1563080
	o1563084 := dword_5d4594_1563084
	o825752 := dword_5d4594_825752
	o1563092 := dword_5d4594_1563092
	o825768 := dword_5d4594_825768
	o1563088 := dword_5d4594_1563088
	o1559960 := dword_5d4594_1559960
	oSaveName := saveName1557900
	oKey := saveCryptKey
	oOpen := openSaveBinfile
	oE2E := saveIsE2E
	oSub45D9B0 := saveSub45D9B0
	saveMemmapBytes(t, 0x5D4594, 527716, 4)
	saveMemmapBytes(t, 0x5D4594, 1556300, 4)
	saveMemmapBytes(t, 0x5D4594, 1563068, 12)
	saveMemmapBytes(t, 0x5D4594, 1556160, 4)
	t.Cleanup(func() {
		dword_5d4594_1563044 = o1563044
		dword_5d4594_1563064 = o1563064
		dword_5d4594_1563048 = o1563048
		dword_5d4594_825756 = o825756
		nox_xxx_serverIsClosing_825764 = oClosing
		dword_5d4594_1563080 = o1563080
		dword_5d4594_1563084 = o1563084
		dword_5d4594_825752 = o825752
		dword_5d4594_1563092 = o1563092
		dword_5d4594_825768 = o825768
		dword_5d4594_1563088 = o1563088
		dword_5d4594_1559960 = o1559960
		saveName1557900 = oSaveName
		saveCryptKey = oKey
		openSaveBinfile = oOpen
		saveIsE2E = oE2E
		saveSub45D9B0 = oSub45D9B0
	})
}

func TestDifferentialSaveDirsPlayerFilesAndState(t *testing.T) {
	s, _ := setupDiffServerClient(t)
	saveSaveGlobals(t)
	s.NetList.Init()
	t.Cleanup(func() { s.NetList.Free() })

	tmp := t.TempDir()
	datapath.SetData(tmp)

	// 1. nox_client_countPlayerFiles & nox_client_countPlayerFiles04_4DC7D0:
	// - Save dir missing -> 0, nil
	if cnt, err := nox_client_countPlayerFiles(0x4); err != nil || cnt != 0 {
		t.Fatalf("missing save dir = (%d, %v)", cnt, err)
	}
	// - Save path is a regular file -> ReadDir returns non-NotExist error!
	diffWriteFile(t, datapath.Save(), []byte("notadir"))
	if cnt := nox_client_countPlayerFiles04_4DC7D0(); cnt != 0 {
		t.Fatalf("regular file save dir count = %d, want 0", cnt)
	}
	_ = os.Remove(datapath.Save())

	// Create save dir with a subdir, a non-.plr file, and a valid .plr file with Flags |= 0x4!
	if err := os.MkdirAll(datapath.Save("subdir"), 0o755); err != nil {
		t.Fatal(err)
	}
	diffWriteFile(t, datapath.Save("ignore.txt"), []byte("x"))

	plHost, uHost := setupDiffPlayerWithUnit(t, s, int(server.HostPlayerIndex), "SaveHost", player.Warrior, types.Ptf(100, 100))
	plHost.PlayerInd = server.HostPlayerIndex
	plHost.NetCodeVal = 100
	uHost.NetCode = 100
	// Flag 0x2000 | GameModeQuest sets Flags |= 0x4 inside File Info Data!
	noxflags.SetGame(0x2000 | noxflags.GameModeQuest | noxflags.GameHost)

	// Write a valid .plr file using savePlayerData with Flags |= 0x4!
	curSave := clientCurSave()
	origFlags := curSave.Flags
	curSave.Flags = 0x4
	t.Cleanup(func() { curSave.Flags = origFlags })
	plrPath := datapath.Save("hero.plr")
	if !savePlayerData(plrPath, server.HostPlayerIndex) {
		t.Fatalf("savePlayerData(hero.plr) failed")
	}
	if cnt := nox_client_countPlayerFiles04_4DC7D0(); cnt != 1 {
		t.Fatalf("expected 1 player file with flag 0x4, got %d", cnt)
	}
	noxflags.SetGame(noxflags.GameModeCoop | noxflags.GameHost)

	// 2. makeSaveDir, deleteSaveDir, copySaveDir (all normal & error paths!):
	if err := deleteSaveDir("", true); err != nil {
		t.Fatalf("deleteSaveDir empty = %v", err)
	}
	if _, err := makeSaveDir("slot1"); err != nil {
		t.Fatalf("makeSaveDir(slot1): %v", err)
	}
	diffWriteFile(t, datapath.Save("slot1", "a.txt"), []byte("hello"))
	if err := copySaveDir("slot1", "slot2"); err != nil {
		t.Fatalf("copySaveDir: %v", err)
	}
	if err := deleteSaveDir("slot2", false); err != nil {
		t.Fatalf("deleteSaveDir(rmdir=false): %v", err)
	}
	// Error path for deleteSaveDir RemoveAll: chmod 0555 on save/locked with child file.
	lockedDir := datapath.Save("locked")
	diffWriteFile(t, filepath.Join(lockedDir, "sub", "f.txt"), []byte("x"))
	_ = os.Chmod(filepath.Join(lockedDir, "sub"), 0o555)
	_ = os.Chmod(lockedDir, 0o555)
	t.Cleanup(func() {
		_ = os.Chmod(lockedDir, 0o755)
		_ = os.Chmod(filepath.Join(lockedDir, "sub"), 0o755)
	})
	if err := deleteSaveDir("locked", true); err == nil {
		t.Fatalf("expected RemoveAll error on locked dir")
	}
	if err := copySaveDir("slot1", "locked"); err == nil {
		t.Fatalf("expected copySaveDir error when deleteSaveDir fails")
	}
	// Error path for deleteSaveDir(rmdir=false) Mkdir & copySaveDir makeSaveDir:
	// Make save/roparent chmod 0555 so deleting non-existent roparent/child succeeds, then Mkdir fails!
	roParent := datapath.Save("roparent")
	_ = os.MkdirAll(roParent, 0o555)
	t.Cleanup(func() { _ = os.Chmod(roParent, 0o755) })
	if err := deleteSaveDir(filepath.Join("roparent", "child"), false); err == nil {
		t.Fatalf("expected Mkdir error in deleteSaveDir(rmdir=false)")
	}
	if err := copySaveDir("slot1", filepath.Join("roparent", "child")); err == nil {
		t.Fatalf("expected makeSaveDir error in copySaveDir")
	}

	// 3. nox_client_checkSaveMapExistsTmp: missing, existing, with ":" suffix.
	if _, err := nox_client_checkSaveMapExistsTmp("con01a.map:entry"); err == nil {
		t.Fatalf("expected missing save map error")
	}
	diffWriteFile(t, datapath.Save(common.SaveTmp, "con01a", "con01a.map"), []byte("m"))
	if p, err := nox_client_checkSaveMapExistsTmp("con01a.map:entry"); err != nil || p == "" {
		t.Fatalf("expected existing save map, got (%q, %v)", p, err)
	}

	// 4. State helpers & getters/setters:
	sub_4DB100()
	if nox_xxx_gameGet_4DB1B0() || sub_4DCC90() != 0 || sub_4DB1C0() != nil {
		t.Fatalf("sub_4DB100 postconditions failed")
	}
	dword_5d4594_1563092 = 5
	if sub_4DCC90() != 1 {
		t.Fatalf("sub_4DCC90 with 1563092!=0 should be 1")
	}
	dword_5d4594_1563080 = true
	if !nox_xxx_gameGet_4DB1B0() || sub_4DCC90() != 1 {
		t.Fatalf("nox_xxx_gameGet_4DB1B0 failed")
	}
	dword_5d4594_1563080 = false
	sub_4DCBF0(1)
	if !dword_5d4594_1563064 {
		t.Fatalf("sub_4DCBF0 failed")
	}
	sub_4460A0(1)
	if !sub_4460B0() {
		t.Fatalf("sub_4460A0/B0 failed")
	}
	sub_4460A0(0)

	// serverQuitAck, netXferSendAborted, netXferSendDone, netXferLocal.
	dword_5d4594_825768 = 1
	dword_5d4594_825752 = 1
	netXferSendAborted(server.NetXferSavedata)
	if sub_446030() || !sub_446090() {
		t.Fatalf("netXferSendAborted(Savedata) state mismatch")
	}
	netXferSendAborted(server.NetXferSaveServer)

	dword_5d4594_825768 = 1
	dword_5d4594_825752 = 1
	netXferSendDone(server.NetXferSavedata)
	if sub_446030() {
		t.Fatalf("netXferSendDone should clear 825768")
	}
	netXferLocal(netxfer.Data{Action: server.NetXferMOTD, Data: []byte("welcome")})

	// serverIsClosing, sub_446140, sub_4DCE30, sub_419F00/EB0/EE0, sub_4DCE00.
	nox_xxx_serverIsClosing_825764 = false
	if nox_xxx_serverIsClosing_446180() != 0 || nox_xxx_serverIsClosing446180() {
		t.Fatalf("expected not closing")
	}
	noxflags.SetGame(noxflags.GameModeQuest | noxflags.GameHost)
	dword_5d4594_1563048 = false
	dword_5d4594_1563044 = true
	*memmap.PtrUint32(0x5D4594, 527716) = 0
	sub_4DCE00()
	if !nox_xxx_serverIsClosing446180() || dword_5d4594_1563044 {
		t.Fatalf("sub_4DCE00 failed")
	}
	sub_419EB0(2, 1)
	if !sub_419F00() || !sub_419EE0(2) {
		t.Fatalf("sub_419EB0(2,1) failed")
	}
	sub_419EB0(2, 0)
	if sub_419EE0(2) {
		t.Fatalf("sub_419EB0(2,0) failed")
	}

	// sub_4DCC10: cover all 5 false conditions + all-clear returning 1!
	s.SetFrame(10)
	dword_5d4594_1563092 = 5
	dword_5d4594_1563088 = 20 // 5+20 > 10 -> v=false
	uHost.UpdateDataPlayer().DialogWith = uHost
	uHost.ObjFlags = object.FlagNoUpdate | object.FlagDead
	if sub_4DCC10(uHost) != 0 {
		t.Fatalf("sub_4DCC10 expected 0")
	}
	// Sub_45D9B0 == 1 early return 0!
	saveSub45D9B0 = func() int { return 1 }
	if sub_4DCC10(uHost) != 0 {
		t.Fatalf("sub_4DCC10 with Sub_45D9B0==1 expected 0")
	}
	saveSub45D9B0 = legacy.Sub_45D9B0
	dword_5d4594_1563092 = 0
	uHost.UpdateDataPlayer().DialogWith = nil
	uHost.ObjFlags = 0
	if sub_4DCC10(uHost) != 1 {
		t.Fatalf("sub_4DCC10 all-clear expected 1")
	}

	// xferSet446520 & xferFree446580
	xferSet446520(1, []byte("motd text"))
	xferFree446580(1)
	xferFree446580(1) // already freed no-op

	// sub_450750, setSaveFileName, SaveCoop, SaveCoopX.
	_ = sub_450750()
	SaveCoop("autosave")
	if saveName1557900 != "autosave" {
		t.Fatalf("SaveCoop did not set saveName1557900")
	}
}

func TestDifferentialSaveXferAndPlayerData(t *testing.T) {
	s, _ := setupDiffServerClient(t)
	saveSaveGlobals(t)
	s.NetList.Init()
	s.Map.Init()
	t.Cleanup(func() { s.NetList.Free() })

	tmp := t.TempDir()
	datapath.SetData(tmp)
	if err := os.MkdirAll(datapath.Save(), 0o755); err != nil {
		t.Fatal(err)
	}

	plHost, uHost := setupDiffPlayerWithUnit(t, s, int(server.HostPlayerIndex), "XferHost", player.Warrior, types.Ptf(100, 100))
	plHost.PlayerInd = server.HostPlayerIndex
	plHost.NetCodeVal = 100
	uHost.NetCode = 100
	plRem, uRem := setupDiffPlayerWithUnit(t, s, 1, "XferRem", player.Wizard, types.Ptf(100, 100))
	plRem.PlayerInd = 1
	plRem.NetCodeVal = 101
	uRem.NetCode = 101
	plNilUnit := s.Players.ResetInd(2)
	plNilUnit.Active = 1
	plNilUnit.PlayerUnit = nil

	// 1. savePlayerData / savePlayerServerData / savePlayerClientData error paths:
	dirBlock := datapath.Save("dirblock")
	_ = os.MkdirAll(dirBlock, 0o755)
	if savePlayerData(dirBlock, server.HostPlayerIndex) {
		t.Fatalf("savePlayerData on dir should fail")
	}
	if savePlayerServerData(dirBlock, server.HostPlayerIndex) {
		t.Fatalf("savePlayerServerData on dir should fail")
	}
	if savePlayerClientData(dirBlock) {
		t.Fatalf("savePlayerClientData on dir should fail")
	}

	// pl == nil and u == nil in savePlayerServerDataTo:
	tmpPlr := datapath.Save("tmp.plr")
	if savePlayerServerData(tmpPlr, 9) { // pl == nil
		t.Fatalf("savePlayerServerData(nil pl) should fail")
	}
	if savePlayerServerData(tmpPlr, 2) { // u == nil
		t.Fatalf("savePlayerServerData(nil unit) should fail")
	}

	// Section failure in savePlayerServerDataTo (without GameModeCoop/Quest -> Inventory Data fails!)
	noxflags.UnsetGame(noxflags.GameModeCoop | noxflags.GameModeQuest)
	if savePlayerData(tmpPlr, server.HostPlayerIndex) {
		t.Fatalf("savePlayerData without Coop/Quest should fail at server sections")
	}

	// Test PAD_DATA alignment failure (ReadWriteAlign() == 0 when CryptFile is unkeyed / ReadOnly? Let's test PAD_DATA directly!).
	// Also test savePlayerClientDataTo failure (temporarily inject failing section in playerSaveCliSects) AND Sub_45D9B0 != 0!
	noxflags.SetGame(noxflags.GameModeCoop | noxflags.GameHost)
	origCliSects := append([]struct {
		name string
		ind  int
		fnc  func(cf *cryptfile.CryptFile) error
	}(nil), playerSaveCliSects...)
	t.Cleanup(func() { playerSaveCliSects = origCliSects })

	playerSaveCliSects = append(playerSaveCliSects, struct {
		name string
		ind  int
		fnc  func(cf *cryptfile.CryptFile) error
	}{"FailCli", 99, func(*cryptfile.CryptFile) error { return errors.New("cli err") }})
	// Also set Sub_45D9B0 != 0 so legacy.Sub_45D870() is called!
	saveSub45D9B0 = func() int { return 1 }
	if savePlayerData(tmpPlr, server.HostPlayerIndex) {
		t.Fatalf("savePlayerData with failing client section should return false")
	}
	saveSub45D9B0 = legacy.Sub_45D9B0
	playerSaveCliSects = origCliSects

	// PAD_DATA ReadWriteAlign() == 0: write u16(2), reopen ReadOnly -> ReadWriteAlign returns 0!
	padPath := datapath.Save("padtest.bin")
	if cf, err := cryptfile.OpenFile(padPath, cryptfile.WriteOnly, crypt.SaveKey); err == nil {
		cf.WriteU16(2)
		cf.Flush()
		cf.Close()
	}
	if cf, err := cryptfile.OpenFile(padPath, cryptfile.ReadOnly, crypt.SaveKey); err == nil {
		for _, sec := range playerSaveSects {
			if sec.name == "PAD_DATA" {
				if err := sec.fnc(cf, nil, nil); err == nil {
					cf.Close()
					t.Fatalf("expected PAD_DATA alignment error on version 2")
				}
			}
		}
		cf.Close()
	}

	// 2. Valid savePlayerServerData -> nox_xxx_computeServerPlayerDataBufferSize_41CC50 (all branches!):
	srvDat := datapath.Save("srvdata.dat")
	if !savePlayerServerData(srvDat, server.HostPlayerIndex) {
		t.Fatalf("savePlayerServerData failed")
	}
	if sz := nox_xxx_computeServerPlayerDataBufferSize_41CC50(srvDat); sz == 0 {
		t.Fatalf("expected non-zero server player data size")
	}
	// With client data appended (includes id == 0 terminator!).
	fullDat := datapath.Save("fulldata.dat")
	if !savePlayerData(fullDat, server.HostPlayerIndex) {
		t.Fatalf("savePlayerData failed")
	}
	if sz := nox_xxx_computeServerPlayerDataBufferSize_41CC50(fullDat); sz == 0 {
		t.Fatalf("expected non-zero full player data size")
	}
	// Missing file -> 0.
	if sz := nox_xxx_computeServerPlayerDataBufferSize_41CC50(datapath.Save("nope.dat")); sz != 0 {
		t.Fatalf("missing file size = %d, want 0", sz)
	}
	// Bad key -> SetKey err -> 0!
	saveCryptKey = 99999
	if sz := nox_xxx_computeServerPlayerDataBufferSize_41CC50(fullDat); sz != 0 {
		t.Fatalf("bad key size = %d, want 0", sz)
	}
	saveCryptKey = crypt.SaveKey

	// Truncated after section id (single 8-byte encrypted block -> io.ReadFull reads 4 bytes, ReadAligned skips to byte 8 -> EOF!).
	truncDat := datapath.Save("trunc.dat")
	if f, err := binfile.BinfileOpen(truncDat, binfile.WriteOnly); err == nil {
		_ = f.SetKey(crypt.SaveKey)
		f.Write([]byte{2, 0, 0, 0, 0, 0, 0, 0})
		f.Close()
	}
	_ = nox_xxx_computeServerPlayerDataBufferSize_41CC50(truncDat)

	// 3. clientSavePlayerChar: ALL branches!
	// - !GameHost && len(data) < 216 -> 0
	noxflags.UnsetGame(noxflags.GameHost)
	if clientSavePlayerChar(datapath.Save("small.plr"), []byte("short")) != 0 {
		t.Fatalf("small data non-host should return 0")
	}
	noxflags.SetGame(noxflags.GameHost)
	// - Open error (directory) -> 0
	if clientSavePlayerChar(dirBlock, make([]byte, 220)) != 0 {
		t.Fatalf("dir open should return 0")
	}
	// - SetKey error -> 0
	saveCryptKey = 99999
	if clientSavePlayerChar(datapath.Save("badkey.plr"), make([]byte, 220)) != 0 {
		t.Fatalf("bad key should return 0")
	}
	saveCryptKey = crypt.SaveKey
	// - savePlayerClientData fails -> 0
	playerSaveCliSects = append(playerSaveCliSects, struct {
		name string
		ind  int
		fnc  func(cf *cryptfile.CryptFile) error
	}{"FailCli", 99, func(*cryptfile.CryptFile) error { return errors.New("cli err") }})
	if clientSavePlayerChar(datapath.Save("failcli.plr"), make([]byte, 220)) != 0 {
		t.Fatalf("failing client data should return 0")
	}
	playerSaveCliSects = origCliSects
	// - Success in Quest mode AND non-Quest mode!
	noxflags.SetGame(noxflags.GameModeQuest)
	if clientSavePlayerChar(datapath.Save("ok_q.plr"), make([]byte, 220)) != 1 {
		t.Fatalf("quest clientSavePlayerChar failed")
	}
	noxflags.UnsetGame(noxflags.GameModeQuest)
	if clientSavePlayerChar(datapath.Save("ok_nq.plr"), make([]byte, 220)) != 1 {
		t.Fatalf("non-quest clientSavePlayerChar failed")
	}

	// 4. nox_xxx_SavePlayerDataFromClient_41CD70: open err, SetKey err, success with data!
	if nox_xxx_SavePlayerDataFromClient_41CD70(dirBlock, []byte("abc")) {
		t.Fatalf("SavePlayerDataFromClient on dir should fail")
	}
	saveCryptKey = 99999
	if nox_xxx_SavePlayerDataFromClient_41CD70(datapath.Save("badk.dat"), []byte("abc")) {
		t.Fatalf("SavePlayerDataFromClient bad key should fail")
	}
	saveCryptKey = crypt.SaveKey
	if !nox_xxx_SavePlayerDataFromClient_41CD70(datapath.Save("good.dat"), []byte("abc")) {
		t.Fatalf("SavePlayerDataFromClient valid failed")
	}

	// 5. sub41CFA0: ALL branches!
	sub_419EB0(1, 1)
	if sub41CFA0(srvDat, 1) { // already sending -> false
		t.Fatalf("sub41CFA0 with bit set should fail")
	}
	sub_419EB0(1, 0)
	if sub41CFA0(datapath.Save("nope.dat"), 1) { // sz == 0 -> false
		t.Fatalf("sub41CFA0 sz==0 should fail")
	}
	// openSaveBinfile error seam!
	openSaveBinfile = func(string, binfile.Mode) (*binfile.Binfile, error) {
		return nil, errors.New("injected open fail")
	}
	if sub41CFA0(srvDat, 1) {
		t.Fatalf("sub41CFA0 injected open err should fail")
	}
	openSaveBinfile = binfile.BinfileOpen
	// SetKey error on 2nd open (after computeServerPlayerDataBufferSize succeeds)!
	openSaveBinfile = func(p string, m binfile.Mode) (*binfile.Binfile, error) {
		saveCryptKey = 99999
		return binfile.BinfileOpen(p, m)
	}
	if sub41CFA0(srvDat, 1) {
		saveCryptKey = crypt.SaveKey
		t.Fatalf("sub41CFA0 injected SetKey err should fail")
	}
	saveCryptKey = crypt.SaveKey
	openSaveBinfile = binfile.BinfileOpen
	// Valid sub41CFA0 + trigger BOTH onDone and onAbort callbacks via s.NetXfer.Handle!
	noxflags.SetGame(noxflags.GameHost | noxflags.GameClient)
	s.NetXfer.Reset(8)
	conn1 := server.XferConn{Conn: s.NetStr.ConnByPlayerInd(1)}
	if !sub41CFA0(srvDat, 1) {
		t.Fatalf("sub41CFA0 valid failed")
	}
	s.NetXfer.Handle(conn1, 0, &netxfer.MsgAccept{RecvID: 1, SendID: 0})
	s.NetXfer.Handle(conn1, 0, &netxfer.MsgDone{RecvID: 1})
	sub_419EB0(1, 0)
	if !sub41CFA0(srvDat, 1) {
		t.Fatalf("sub41CFA0 valid #2 failed")
	}
	s.NetXfer.Handle(conn1, 0, &netxfer.MsgAccept{RecvID: 2, SendID: 0})
	s.NetXfer.Handle(conn1, 0, &netxfer.MsgAbort{RecvID: 2, Reason: netxfer.ErrClosed})
	sub_419EB0(1, 0)
	noxflags.UnsetGame(noxflags.GameClient)

	// 6. xferDataCallback & xferDataCallback40AF90: ALL branches!
	// - s.NetXferHandle returns true (NetXferExtOpenNox + NetXferExtCBORType)
	xferDataCallback(server.XferConn{Conn: s.NetStr.ByPlayer(plHost)}, netxfer.Data{
		Action: server.NetXferExtOpenNox,
		Type:   server.NetXferExtCBORType,
		Data:   []byte{0xA0}, // empty CBOR map
	})
	// - NetXferMOTD
	xferDataCallback40AF90(1, netxfer.Data{Action: server.NetXferMOTD, Data: []byte("hi")})
	xferFree446580(1)
	// - NetXferSavedata:
	//   a) Quest + sub_4460B0() == true -> sub_446140()
	curSave := clientCurSave()
	alloc.StrCopyZero(curSave.PathBuf[:], datapath.Save("xfer_sd.plr"))
	noxflags.SetGame(noxflags.GameModeQuest | noxflags.GameHost)
	sub_4460A0(1)
	xferDataCallback40AF90(server.HostPlayerIndex, netxfer.Data{Action: server.NetXferSavedata, Data: make([]byte, 220)})
	//   b) Quest + sub_4460B0() == false -> netSendGauntlet()
	sub_4460A0(0)
	xferDataCallback40AF90(server.HostPlayerIndex, netxfer.Data{Action: server.NetXferSavedata, Data: make([]byte, 220)})
	//   c) Non-Quest + sub_446030() && sub_446090() -> nox_game_exit_xxx2 + sub_446060
	noxflags.UnsetGame(noxflags.GameModeQuest)
	dword_5d4594_825768 = 1
	dword_5d4594_825752 = 0
	xferDataCallback40AF90(server.HostPlayerIndex, netxfer.Data{Action: server.NetXferSavedata, Data: make([]byte, 220)})

	// - NetXferSaveServer:
	//   a) isQuest_4D6F50() && HostPlayerIndex -> sub4DCEE0(path)
	*memmap.PtrUint32(0x5D4594, 1556160) = 1
	xferDataCallback40AF90(server.HostPlayerIndex, netxfer.Data{Action: server.NetXferSaveServer, Data: []byte("x")})
	*memmap.PtrUint32(0x5D4594, 1556160) = 0
	//   b) Quest + remote + valid save data -> res != 0 -> sets ud.Field138 = 0!
	rawPlr, err := os.ReadFile(fullDat)
	if err != nil {
		t.Fatal(err)
	}
	noxflags.SetGame(noxflags.GameModeQuest)
	plRem.Active = 1
	plRem.PlayerUnit = uRem
	uRem.UpdateDataPlayer().Field138 = 1
	// Note: SavePlayerDataFromClient writes raw decrypted bytes into encrypted file, whereas fullDat is already encrypted.
	// Read decrypted payload from fullDat so Nox_xxx_cliPlrInfoLoadFromFile_41A2E0 succeeds!
	var decPlr []byte
	if f, err := binfile.BinfileOpen(fullDat, binfile.ReadOnly); err == nil {
		_ = f.SetKey(crypt.SaveKey)
		buf := make([]byte, len(rawPlr)+64)
		n, _ := f.Read(buf)
		decPlr = buf[:n]
		f.Close()
	}
	xferDataCallback40AF90(1, netxfer.Data{Action: server.NetXferSaveServer, Data: decPlr})
	//   c) Quest + remote + invalid data -> res == 0 -> PlayerDisconnectByInd!
	plRem.Active = 1
	plRem.PlayerUnit = uRem
	xferDataCallback40AF90(1, netxfer.Data{Action: server.NetXferSaveServer, Data: []byte{0xFF, 0xFF, 0xFF, 0xFF}})
	//   d) SavePlayerDataFromClient fails (_temp_.dat is a directory) + Quest + non-host -> PlayerDisconnectByInd!
	plRem.Active = 1
	plRem.PlayerUnit = uRem
	tempDat := datapath.Save("_temp_.dat")
	_ = os.RemoveAll(tempDat)
	_ = os.MkdirAll(tempDat, 0o755)
	xferDataCallback40AF90(1, netxfer.Data{Action: server.NetXferSaveServer, Data: []byte("fail")})
	_ = os.RemoveAll(tempDat)

	// 7. sub_4DCD40, sub_4DCFB0, sub_4DD0B0, nox_xxx_player_4D7960/980:
	noxflags.SetGame(noxflags.GameModeCoop | noxflags.GameHost)
	plRem.Active = 1
	plRem.PlayerUnit = uRem
	plRem.Field4792 = 1
	uRem.UpdateDataPlayer().Field138 = 0
	sub_419EB0(1, 0)
	sub_4DCD40()
	sub_419EB0(1, 0)

	// sub_4DCFB0: nil u, host u, Field4792!=0 with sub_419EE0 true, Field4792!=0 with sub_419EE0 false, Field4792==0 disconnect!
	sub_4DCFB0(nil)
	sub_4DCFB0(uHost)
	sub_419EB0(1, 1)
	sub_4DCFB0(uRem) // sub_419EE0 true -> sets 1556300 bit
	sub_419EB0(1, 0)
	*memmap.PtrUint32(0x5D4594, 1556300) = 0
	sub_4DCFB0(uRem) // saves & sends -> sets 1556300 bit
	sub_419EB0(1, 0)
	plRem.Field4792 = 0
	sub_4DCFB0(uRem) // else -> PlayerDisconnect
	plRem.Active = 1
	plRem.PlayerUnit = uRem

	// sub_4DD0B0: nil, bit set (disconnect), bit clear (clear 419EB0 & sendGauntlet).
	sub_4DD0B0(nil)
	nox_xxx_player_4D7960(plRem.Index())
	if !nox_xxx_player_4D7980(plRem.Index()) {
		t.Fatalf("expected 4D7980 true")
	}
	sub_4DD0B0(uRem)
	plRem.Active = 1
	plRem.PlayerUnit = uRem
	*memmap.PtrUint32(0x5D4594, 1556300) = 0
	sub_4DD0B0(uRem)

	// 8. sub_4DB9C0 (deletes units with ClassMonster & SubClass&0x100, and Pixie missiles owned by player!):
	noxflags.UnsetGame(0x2000)
	noxflags.SetGame(noxflags.GameModeCoop)
	s.Types.Free()
	t.Cleanup(func() { s.Types.Free() })
	if err := s.Types.ReadObjectType(&things.Thing{Name: "Pixie"}); err != nil {
		t.Fatal(err)
	}
	*memmap.PtrUint32(0x5D4594, 1565592) = 0 // reset cached Pixie typeID
	tPixie := s.Types.ByID("Pixie")
	unitObj := diffNewServerObj(s)
	unitObj.ObjClass = object.ClassMonster
	unitObj.ObjSubClass = 0x100
	mud, freeMUD := alloc.New(server.MonsterUpdateData{})
	defer freeMUD()
	unitObj.UpdateData = unsafe.Pointer(mud)
	unitObj.ObjNext = nil
	s.Objs.List = unitObj
	misObj := s.Objs.NewObject(tPixie)
	misObj.ObjClass = object.ClassMissile
	misObj.SetOwner(uHost)
	misObj.ObjNext = nil
	s.Objs.MissileList = misObj
	s.sub_4DB9C0()
	nox_xxx_gameSetSoloSavePath_4DB270("solo.map")
}

func TestDifferentialSaveAndLoadCoopGame(t *testing.T) {
	s, _ := setupDiffServerClient(t)
	saveSaveGlobals(t)
	s.NetList.Init()
	s.Map.Init()
	s.Walls.Init()
	s.Walls.Reset()
	s.Walls.ResetDefs()
	s.MapGroups.Init()
	s.WPs.Sub_579A30()
	s.Types.Free()
	s.spells.duration.Init(s)
	legacy.Nox_xxx_tileAlloc_410F60_init()
	origTOC := objectTypeCode16ByInd
	origTOCLen := objectTypeCode16ByInd_len
	objectTypeCode16ByInd = make([]uint16, 64)
	objectTypeCode16ByInd_len = 0

	t.Cleanup(func() {
		objectTypeCode16ByInd = origTOC
		objectTypeCode16ByInd_len = origTOCLen
		s.Types.Free()
		s.MapGroups.Free()
		s.WPs.Sub_579A30()
		s.Walls.Reset()
		s.NetList.Free()
		legacy.Nox_xxx_tileFree_410FC0_free()
	})

	tmp := t.TempDir()
	datapath.SetData(tmp)
	noxflags.SetGame(noxflags.GameModeCoop | noxflags.GameHost | noxflags.GameClient)
	s.nox_xxx_gameSetMapPath_409D70("coopmap.map")

	// 1. nox_xxx_saveMakePlayerLocation_4DB600 error paths:
	// - pl == nil -> false
	s.Players.ResetInd(server.HostPlayerIndex).Active = 0
	if nox_xxx_saveMakePlayerLocation_4DB600(nil) {
		t.Fatalf("expected false when host pl nil")
	}
	// - saveCoopGame with pl == nil -> false
	if saveCoopGame("s1") {
		t.Fatalf("saveCoopGame(nil pl) should return false")
	}

	// - u == nil -> false
	plHost := s.Players.ResetInd(server.HostPlayerIndex)
	plHost.Active = 1
	plHost.PlayerUnit = nil
	if nox_xxx_saveMakePlayerLocation_4DB600(nil) {
		t.Fatalf("expected false when host unit nil")
	}
	if saveCoopGame("s1") {
		t.Fatalf("saveCoopGame(nil u) should return false")
	}

	// Setup full host player & unit.
	plHost, uHost := setupDiffPlayerWithUnit(t, s, int(server.HostPlayerIndex), "CoopHero", player.Warrior, types.Ptf(200, 200))
	plHost.PlayerInd = server.HostPlayerIndex
	plHost.NetCodeVal = 100
	uHost.NetCode = 100
	origCliNC := legacy.ClientPlayerNetCode()
	legacy.ClientSetPlayerNetCode(100)
	t.Cleanup(func() { legacy.ClientSetPlayerNetCode(origCliNC) })
	uHost.ScriptIDVal = 42

	// - saveCoopGame name == "" -> false
	if saveCoopGame("") {
		t.Fatalf("saveCoopGame(empty) should return false")
	}
	// - saveCoopGame FlagDead -> false
	uHost.ObjFlags |= object.FlagDead
	if saveCoopGame("s1") {
		t.Fatalf("saveCoopGame(dead) should return false")
	}
	uHost.ObjFlags &^= object.FlagDead

	// - saveCoopGame ifs.Mkdir(datapath.Save()) fails (data dir is read-only 0555 and save/ does not exist!)
	roRoot := filepath.Join(tmp, "roroot")
	_ = os.MkdirAll(roRoot, 0o555)
	t.Cleanup(func() { _ = os.Chmod(roRoot, 0o755) })
	datapath.SetData(roRoot)
	if saveCoopGame("s1") {
		t.Fatalf("saveCoopGame(roRoot) should return false")
	}
	datapath.SetData(tmp)

	// - saveCoopGame makeSaveDir(SaveTmp) fails (save/ exists as 0555 read-only dir without WORKING!)
	_ = os.MkdirAll(datapath.Save(), 0o755)
	_ = os.Chmod(datapath.Save(), 0o555)
	if saveCoopGame("s1") {
		_ = os.Chmod(datapath.Save(), 0o755)
		t.Fatalf("saveCoopGame(ro save dir) should return false")
	}
	_ = os.Chmod(datapath.Save(), 0o755)

	// - saveCoopGame Mkdir(save/WORKING/coopmap) fails (WORKING is 0555 read-only dir without coopmap!)
	_ = os.MkdirAll(datapath.Save(common.SaveTmp), 0o755)
	_ = os.Chmod(datapath.Save(common.SaveTmp), 0o555)
	if saveCoopGame("s1") {
		_ = os.Chmod(datapath.Save(common.SaveTmp), 0o755)
		t.Fatalf("saveCoopGame(ro WORKING dir) should return false")
	}
	_ = os.Chmod(datapath.Save(common.SaveTmp), 0o755)

	// - saveMakePlayerLocation fails when SaveGameLocation object type doesn't exist!
	if saveCoopGame("s1") {
		t.Fatalf("saveCoopGame without SaveGameLocation type should return false")
	}

	// Register SaveGameLocation object type + owned active child + exit object with CollideData!
	if err := s.Types.ReadObjectType(&things.Thing{Name: "SaveGameLocation"}); err != nil {
		t.Fatal(err)
	}
	if err := s.Types.ReadObjectType(&things.Thing{Name: "OwnedPet"}); err != nil {
		t.Fatal(err)
	}
	pet := s.NewObjectByTypeID("OwnedPet")
	pet.ObjFlags |= object.FlagActive
	pet.SetOwner(uHost)
	exitObj := diffNewServerObj(s)
	ecd, freeECD := alloc.New(server.ExitCollideData{})
	defer freeECD()
	ecd.Pos = types.Ptf(300, 300)
	exitObj.CollideData = unsafe.Pointer(ecd)
	dword_5d4594_1563084 = exitObj.CObj()

	// - Nox_xxx_mapSaveMap_51E010 fails when map file path is a directory!
	mapPathDir := datapath.Save(common.SaveTmp, "coopmap", "coopmap.map")
	_ = os.MkdirAll(mapPathDir, 0o755)
	if saveCoopGame("s1") {
		t.Fatalf("saveCoopGame with dir at .map path should fail")
	}
	_ = os.RemoveAll(mapPathDir)

	// - savePlayerData fails inside saveCoopGame (make player.plr a directory!)
	plrPathDir := datapath.Save(common.SaveTmp, common.PlayerFile)
	_ = os.MkdirAll(plrPathDir, 0o755)
	if saveCoopGame("s1") {
		t.Fatalf("saveCoopGame with dir at player.plr should fail")
	}
	_ = os.RemoveAll(plrPathDir)

	// - copySaveDir fails inside saveCoopGame (target inside read-only dir!)
	roDst := datapath.Save("ro_dst")
	_ = os.MkdirAll(roDst, 0o555)
	t.Cleanup(func() { _ = os.Chmod(roDst, 0o755) })
	if saveCoopGame(filepath.Join("ro_dst", "slot")) {
		t.Fatalf("saveCoopGame copySaveDir failure should return false")
	}

	// - Full saveCoopGame success WITH saveIsE2E() == true and memmap 1563076 != 0!
	saveIsE2E = func() bool { return true }
	*memmap.PtrUint32(0x5D4594, 1563076) = 1
	dword_5d4594_1563084 = nil // also exercise a1 == nil path of saveMakePlayerLocation
	if !saveCoopGame("mysave") {
		t.Fatalf("saveCoopGame(mysave) failed")
	}
	saveIsE2E = func() bool { return false }

	// 2. clientLoadCoopGame & loadCoopGame: ALL branches!
	// - name == "" -> false
	if clientLoadCoopGame("") {
		t.Fatalf("loadCoopGame empty should return false")
	}
	// - name != SaveTmp && copySaveDir fails -> false
	if loadCoopGame("no_such_slot") {
		t.Fatalf("loadCoopGame missing slot should return false")
	}
	// - PlayerFile missing in SaveTmp -> AutoSaveNotFound -> false
	_ = os.Remove(datapath.Save(common.SaveTmp, common.PlayerFile))
	if loadCoopGame(common.SaveTmp) {
		t.Fatalf("loadCoopGame missing player.plr should return false")
	}
	// - cliPlrInfoLoadFromFile fails (section 2 Attrib Data with bad version 99) -> false!
	badPlr := datapath.Save(common.SaveTmp, common.PlayerFile)
	if cf, err := cryptfile.OpenFile(badPlr, cryptfile.WriteOnly, crypt.SaveKey); err == nil {
		cf.WriteU32(2) // Attrib Data
		cf.SectionStart()
		cf.WriteU16(99) // invalid version
		cf.SectionEnd()
		cf.WriteU32(0)
		cf.Flush()
		cf.Close()
	}
	if loadCoopGame(common.SaveTmp) {
		t.Fatalf("loadCoopGame bad Attrib Data should return false")
	}

	// - cliPlrInfoLoadFromFile succeeds, but Nox_xxx_plrLoad_41A480 fails (section 1 File Info Data with bad version 99) -> false!
	if cf, err := cryptfile.OpenFile(badPlr, cryptfile.WriteOnly, crypt.SaveKey); err == nil {
		cf.WriteU32(1) // File Info Data (only read by plrLoad_41A480)
		cf.SectionStart()
		cf.WriteU16(99) // invalid version
		cf.SectionEnd()
		cf.WriteU32(0)
		cf.Flush()
		cf.Close()
	}
	if loadCoopGame(common.SaveTmp) {
		t.Fatalf("loadCoopGame bad File Info Data should return false")
	}

	// - Valid clientLoadCoopGame from "mysave" -> returns true!
	if !clientLoadCoopGame("mysave") {
		t.Fatalf("clientLoadCoopGame(mysave) failed")
	}
}
