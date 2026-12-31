//go:build !server

package opennox

import (
	"encoding/binary"
	"image"
	"net"
	"net/netip"
	"path/filepath"
	"testing"
	"time"
	"unsafe"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"
	"github.com/spf13/viper"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/gamenet"
	"github.com/opennox/opennox/v1/internal/netstr"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestDifferentialLegacyExportsClosures(t *testing.T) {
	s, c := setupDiffServerClient(t)
	setupDiffRenderBuf(t, c, 128, 128)
	origDoDamageWalls := doDamageWalls
	t.Cleanup(func() {
		doDamageWalls = origDoDamageWalls
		s.spells.Free()
		s.Walls.Free()
		legacy.Nox_xxx_tileFree_410FC0_free()
		s.Players.ResetAll()
		s.Objs.FreeObjects()
	})

	// 1. GetDoDamageWalls
	doDamageWalls = true
	if !legacy.GetDoDamageWalls() {
		t.Fatal("expected GetDoDamageWalls == true")
	}
	doDamageWalls = false
	if legacy.GetDoDamageWalls() {
		t.Fatal("expected GetDoDamageWalls == false")
	}

	// 2. Nox_xxx_moveUpdateSpecial_517970
	u := diffNewServerObj(s)
	u.PosVec = types.Ptf(100, 100)
	legacy.Nox_xxx_moveUpdateSpecial_517970(u)

	// 3. Spell wall Create/Update/Destroy closures
	s.Walls.Init()
	legacy.Nox_xxx_tileAlloc_410F60_init()
	s.spells.Init(s)
	spl, freeSpl := alloc.New(server.DurSpell{})
	defer freeSpl()
	spl.Spell = uint32(spell.SPELL_WALL)
	spl.Caster16 = u
	spl.Level = 1
	_ = legacy.Nox_xxx_spellWallCreate_4FFA90(spl)
	if got := legacy.Nox_xxx_spellWallUpdate_500070(spl); got != 0 {
		t.Fatalf("Nox_xxx_spellWallUpdate_500070 = %d, want 0", got)
	}
	legacy.Nox_xxx_spellWallDestroy_500080(spl)

	// 4. Nox_setImaginaryCaster
	_ = legacy.Nox_setImaginaryCaster()

	// 5. Nox_xxx_playerDisconnByPlrID_4DEB00
	legacy.Nox_xxx_playerDisconnByPlrID_4DEB00(1)

	// 6. Nox_xxx_mapSwitchLevel_4D12E0
	legacy.Nox_xxx_mapSwitchLevel_4D12E0(false)

	// 7. Client drawable draw closures
	vp := &noxrender.Viewport{Screen: image.Rect(0, 0, 128, 128), Size: image.Pt(128, 128)}
	dr, freeDr := alloc.New(client.Drawable{})
	defer freeDr()

	mdd, freeMdd := alloc.New(client.MonsterDrawData{})
	defer freeMdd()
	dr.DrawData = unsafe.Pointer(mdd)
	if got := legacy.Nox_thing_monster_draw(vp, dr); got != 1 {
		t.Fatalf("Nox_thing_monster_draw = %d, want 1", got)
	}

	av, freeAv := alloc.New(client.AnimationVector{})
	defer freeAv()
	dr.DrawData = unsafe.Pointer(av)
	if got := legacy.Nox_thing_vector_animate_draw(vp, dr); got != 0 {
		t.Fatalf("Nox_thing_vector_animate_draw = %d, want 0", got)
	}

	asdd, freeAsdd := alloc.New(client.AnimateStateDrawData{})
	defer freeAsdd()
	dr.DrawData = unsafe.Pointer(asdd)
	if got := legacy.Nox_thing_animate_state_draw(vp, dr); got != 1 {
		t.Fatalf("Nox_thing_animate_state_draw = %d, want 1", got)
	}

	dr.NetCode32 = 9999
	if got := legacy.Nox_thing_player_draw(vp, dr); got != 1 {
		t.Fatalf("Nox_thing_player_draw = %d, want 1", got)
	}

	cliUnit, freeCliUnit := alloc.New(client.Drawable{})
	defer freeCliUnit()
	c.setClientPlayerUnit(cliUnit)
	t.Cleanup(func() { c.setClientPlayerUnit(nil) })
	if got := legacy.Nox_thing_npc_draw(vp, dr); got != 1 {
		t.Fatalf("Nox_thing_npc_draw = %d, want 1", got)
	}
}

func TestDifferentialGameExConfig(t *testing.T) {
	_, _ = setupDiffServerClient(t)
	origFlags := legacy.Get_gameex_flags()
	origCfgPath := gameex.configPath
	t.Cleanup(func() {
		*legacy.Get_gameex_flags_ptr() = origFlags
		gameex.configPath = origCfgPath
		viper.Reset()
	})

	tmp := t.TempDir()
	datapath.SetData(tmp)

	// 1. Missing config file -> returns nil and applies defaults.
	viper.Reset()
	*legacy.Get_gameex_flags_ptr() = 0
	if err := gameexReadConfig("missing.cfg"); err != nil {
		t.Fatalf("missing config err: %v", err)
	}
	if legacy.Get_gameex_flags()&0x2 == 0 || legacy.Get_gameex_flags()&0x8 == 0 {
		t.Fatalf("expected default auto_shield & weapon_scroll bits set, got 0x%x", legacy.Get_gameex_flags())
	}
	if legacy.Get_gameex_flags()&0x4 != 0 || legacy.Get_gameex_flags()&0x10 != 0 {
		t.Fatalf("expected default greatsword & berserk bits clear, got 0x%x", legacy.Get_gameex_flags())
	}

	// 2. Non-NotExist open error (regular file used as parent directory -> ENOTDIR).
	blocker := filepath.Join(tmp, "notadir")
	diffWriteFile(t, blocker, []byte("x"))
	if err := gameexReadConfig(filepath.Join("notadir", "game_ex.cfg")); err == nil {
		t.Fatal("expected ENOTDIR error from gameexReadConfig")
	}

	// 3. Full valid config with comments, blank lines, malformed lines, known & unknown keys.
	viper.Reset()
	cfgContent := `
# comment line
- dash comment
malformed_without_equals
AUTO_SHIELD = false
GREAT_SWORD_BLOCKING_WALK = true
MOUSE_KEYBOARD_ROLL = false
BERSERKER_SHIELD_BLOCK = true
EXTENSION_MESSAGES = true
PANEL1 = 1
PANEL2 = 2
PANEL3 = 3
PANEL4 = 4
PANEL5 = 5
TRAPKEY = T
UNKNOWN_OPTION = 123
`
	diffWriteFile(t, filepath.Join(tmp, "game_ex.cfg"), []byte(cfgContent))
	if err := gameexReadConfig("game_ex.cfg"); err != nil {
		t.Fatalf("valid gameexReadConfig err: %v", err)
	}
	got := legacy.Get_gameex_flags()
	if got&0x2 != 0 || got&0x4 == 0 || got&0x8 != 0 || got&0x10 == 0 || got&0x20 == 0 {
		t.Fatalf("unexpected flags after valid config: 0x%x", got)
	}

	// 4. EXTENSION_MESSAGES = false and alias names when viper keys already set (no overwrite).
	diffWriteFile(t, filepath.Join(tmp, "game_ex2.cfg"), []byte(`
AUTO_SHIELD = true
GREAT_SWORD_BLOKING_WALK = false
MOUSE_KEYBOARD_ROLL = true
BERSERKER_SHIED_BLOCK = false
EXTENSION_MESSAGES = false
`))
	if err := gameexReadConfig("game_ex2.cfg"); err != nil {
		t.Fatalf("game_ex2 err: %v", err)
	}
	if legacy.Get_gameex_flags()&0x20 != 0 {
		t.Fatalf("expected extension messages bit cleared, got 0x%x", legacy.Get_gameex_flags())
	}
	if viper.GetBool(configKeyGameExAutoShield) {
		t.Fatal("viper already-set AUTO_SHIELD should not be overwritten")
	}

	// 5. ParseBool error paths for each boolean key.
	for _, tc := range []struct {
		name string
		line string
	}{
		{"auto_shield", "AUTO_SHIELD = badbool\n"},
		{"greatsword", "GREAT_SWORD_BLOKING_WALK = badbool\n"},
		{"weapon_scroll", "MOUSE_KEYBOARD_ROLL = badbool\n"},
		{"berserk", "BERSERKER_SHIED_BLOCK = badbool\n"},
		{"ext_msg", "EXTENSION_MESSAGES = badbool\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			viper.Reset()
			fname := "err_" + tc.name + ".cfg"
			diffWriteFile(t, filepath.Join(tmp, fname), []byte(tc.line))
			if err := gameexReadConfig(fname); err == nil {
				t.Fatalf("expected ParseBool error for %s", tc.name)
			}
		})
	}
}

func diffSetupWeaponRollPlayer(t *testing.T, s *Server, netCode uint32, pclass player.Class, name string) (*server.Player, *server.Object, *server.Object) {
	t.Helper()
	pl, u := setupDiffPlayerWithUnit(t, s, int(server.HostPlayerIndex), name, pclass, types.Ptf(100, 100))
	pl.NetCodeVal = netCode
	pl.Field3680 = 0
	u.NetCode = netCode
	s.Players.SetHost(pl, u)

	// Register a Longsword type and equipable weapon item.
	weapName := "Longsword"
	wt := s.Types.ByID(weapName)
	if wt == nil {
		if err := s.Types.ReadObjectType(&things.Thing{Name: weapName}); err != nil {
			t.Fatalf("ReadObjectType: %v", err)
		}
		wt = s.Types.ByID(weapName)
	}
	w := s.Objs.NewObject(wt)
	w.ObjClass = object.ClassWeapon
	w.TypeInd = uint16(wt.Ind())
	w.ObjFlags = 0
	initData, freeInit := alloc.New([8]uint32{})
	t.Cleanup(freeInit)
	w.InitData = unsafe.Pointer(initData)
	u.InvFirstItem = w
	w.InvHolder = u
	return pl, u, w
}

func TestDifferentialGameExPacketAndInput(t *testing.T) {
	s, c := setupDiffServerClient(t)
	setupDiffRenderBuf(t, c, 256, 256)
	origFlags := legacy.Get_gameex_flags()
	origCheat := cheatAllowAll
	origCliNetCode := legacy.ClientPlayerNetCode()
	origData := datapath.Data()

	t.Cleanup(func() {
		*legacy.Get_gameex_flags_ptr() = origFlags
		cheatAllowAll = origCheat
		legacy.CheatEquipAll(origCheat)
		legacy.ClientSetPlayerNetCode(origCliNetCode)
		if modifyWndPntr != nil {
			destroyGameExWindow()
		}
		if w := legacy.Get_dword_5d4594_1316972(); w != nil {
			w.Destroy()
		}
		if capW := c.GUI.Captured(); capW != nil {
			capW.Capture(false)
		}
		c.GUI.DestroyAll()
		c.Conn = nil
		s.Players.SetHost(nil, nil)
		s.Players.ResetAll()
		s.Types.Free()
		s.Objs.FreeObjects()
		s.NetList.Free()
		datapath.SetData(origData)
	})

	s.NetList.Init()
	cheatAllowAll = true
	legacy.CheatEquipAll(true)
	s.Types.Free()
	// Ensure a Warrior player + weapon exist in server objects.
	noxflags.SetGame(noxflags.GameHost)
	pl, u, _ := diffSetupWeaponRollPlayer(t, s, 42, player.Warrior, "Hero")
	s.Nox_xxx_equipWeapon_4157C0()
	s.Objs.List = u
	pl.PlayerInd = server.HostPlayerIndex

	// Setup a pair of loopback UDP sockets for MixRecvFromReplacer and client Conn.
	pc1, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen pc1: %v", err)
	}
	defer pc1.Close()
	pc2, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen pc2: %v", err)
	}
	defer pc2.Close()
	peerAddr := netip.MustParseAddrPort(pc2.LocalAddr().String())

	// 1. MixRecvFromReplacer: invalid packet -> no-op.
	MixRecvFromReplacer(pc1, []byte{0, 1}, peerAddr)

	// 2. MixRecvFromReplacer: WeaponRoll -> equips weapon and replies with WeaponSound.
	*legacy.Get_gameex_flags_ptr() = 0x28 // bit 3 (weapon roll) | bit 5 (ext messages)
	var pkt []byte
	gamenet.SendRaw(func(b []byte) int { pkt = append([]byte(nil), b...); return len(b) }).WeaponRoll(42, 0, true)
	MixRecvFromReplacer(pc1, pkt, peerAddr)
	var recvBuf [64]byte
	_ = pc2.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
	n, _, err := pc2.ReadFrom(recvBuf[:])
	if err != nil {
		t.Fatalf("expected WeaponSound reply: %v", err)
	}
	if dec, ok := gamenet.DecodeExtension(recvBuf[:n]); !ok || dec.Op != gamenet.WeaponSound {
		t.Fatalf("unexpected reply: ok=%v dec=%+v", ok, dec)
	}

	// 3. MixRecvFromReplacer: WeaponSound, Notification, Message.
	gamenet.SendRaw(func(b []byte) int { pkt = append([]byte(nil), b...); return len(b) }).WeaponSound()
	MixRecvFromReplacer(pc1, pkt, peerAddr)

	mkTextPkt := func(op gamenet.ExtensionOp, text string) []byte {
		b := make([]byte, 4+len(text)+1)
		binary.LittleEndian.PutUint16(b[0:], 0xf13a)
		binary.LittleEndian.PutUint16(b[2:], uint16(op))
		copy(b[4:], text)
		return b
	}
	MixRecvFromReplacer(pc1, mkTextPkt(gamenet.Notification, "hello notify"), peerAddr)
	MixRecvFromReplacer(pc1, mkTextPkt(gamenet.Message, "hello msg"), peerAddr)

	// 4. MixRecvFromReplacer: PlayerInfo and PlayerInfoUpdate (with matching player name).
	noxflags.SetGame(noxflags.GameHost)
	// Ensure team slot exists for netcode lookup (non-zero TeamID doesn't panic).
	MixRecvFromReplacer(pc1, mkTextPkt(gamenet.PlayerInfo, "Hero"), peerAddr)
	_ = pc2.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
	n, _, err = pc2.ReadFrom(recvBuf[:])
	if err != nil {
		t.Fatalf("expected ServerName reply for PlayerInfo: %v", err)
	}
	if dec, ok := gamenet.DecodeExtension(recvBuf[:n]); !ok || dec.Op != gamenet.ServerName {
		t.Fatalf("unexpected PlayerInfo reply: ok=%v dec=%+v", ok, dec)
	}

	MixRecvFromReplacer(pc1, mkTextPkt(gamenet.PlayerInfoUpdate, "Hero"), peerAddr)

	// 5. MixRecvFromReplacer: DropTrap.
	gamenet.SendRaw(func(b []byte) int { pkt = append([]byte(nil), b...); return len(b) }).DropTrap(42)
	MixRecvFromReplacer(pc1, pkt, peerAddr)

	// 6. gameexDropTrap: host path, captured/blocked path, client (non-host) path.
	noxflags.SetGame(noxflags.GameFlag3 | noxflags.GameHost)
	legacy.ClientSetPlayerNetCode(42)
	capWin := c.GUI.NewWindowRaw(nil, 0, 0, 0, 10, 10, nil)
	capWin.Capture(true)
	gameexDropTrap() // early return because GUI.Captured() != nil
	capWin.Capture(false)
	gameexDropTrap() // host path

	// Client path with mock Conn.
	cliConn, err := s.NetStr.NewClient(&netstr.Options{BufferSize: 2048})
	if err != nil {
		t.Fatalf("NewClient netstr: %v", err)
	}
	defer cliConn.Close()
	c.Conn = cliConn
	noxflags.UnsetGame(noxflags.GameHost)
	gameexDropTrap()

	// 7. call_OnLibraryNotice_265:
	// (a) GameexCheck false (ActiveXXX != nil)
	c.GUI.ActiveXXX = capWin
	call_OnLibraryNotice_265(1)
	c.GUI.ActiveXXX = nil

	// (b) flag bit 3 unset -> early return
	*legacy.Get_gameex_flags_ptr() = 0
	call_OnLibraryNotice_265(1)

	// (c) GameFlag3|GameModeCoopTeam unset -> early return
	*legacy.Get_gameex_flags_ptr() = 0x8
	noxflags.UnsetGame(noxflags.GameFlag3 | noxflags.GameModeCoopTeam)
	call_OnLibraryNotice_265(1)

	// (d) non-host client path
	noxflags.SetGame(noxflags.GameFlag3)
	noxflags.UnsetGame(noxflags.GameHost)
	call_OnLibraryNotice_265(1)

	// (e) host path with weapon roll succeeding (reset Field26 so item can be equipped)
	noxflags.SetGame(noxflags.GameFlag3 | noxflags.GameHost)
	(*server.PlayerUpdateData)(u.UpdateData).Field26 = 0
	u.InvFirstItem.ObjFlags = 0
	call_OnLibraryNotice_265(-1)

	// 8. gameexOnKeyboardPress: LBracket / RBracket
	// (a) blocked by GUI.Captured()
	capWin.Capture(true)
	gameexOnKeyboardPress(keybind.KeyLBracket)
	capWin.Capture(false)
	capWin.Destroy()
	// (b) host weapon roll succeeding
	(*server.PlayerUpdateData)(u.UpdateData).Field26 = 0
	u.InvFirstItem.ObjFlags = 0
	gameexOnKeyboardPress(keybind.KeyLBracket)
	// (c) non-host weapon roll
	noxflags.UnsetGame(noxflags.GameHost)
	gameexOnKeyboardPress(keybind.KeyRBracket)

	// 9. gameexOnKeyboardPress: KeyF8
	// (a) non-host -> prints centered error
	gameexOnKeyboardPress(keybind.KeyF8)

	// (b) host without GameFlag3|GameModeCoopTeam -> early return
	noxflags.SetGame(noxflags.GameHost)
	noxflags.UnsetGame(noxflags.GameFlag3 | noxflags.GameModeCoopTeam)
	gameexOnKeyboardPress(keybind.KeyF8)

	// (c) host before fonts are loaded -> newWindowFromString returns nil -> early return
	noxflags.SetGame(noxflags.GameHost | noxflags.GameFlag3)
	gameexOnKeyboardPress(keybind.KeyF8)
	if modifyWndPntr != nil {
		t.Fatal("expected nil modifyWndPntr when default font not loaded")
	}

	// Load fonts & strings from nox-data so gameexModifWnd and advopts load cleanly.
	dataDir := diffDataPath(t)
	datapath.SetData(dataDir)
	t.Chdir(dataDir)
	_ = s.Strings().ReadFile("nox.str")
	if err := c.r.Fonts.Load(0); err != nil {
		t.Fatalf("Fonts.Load: %v", err)
	}
	t.Cleanup(func() { c.r.Fonts.Free() })

	// (d) host in GameModeCoopTeam with mixed flags (some set, some clear) -> opens window, then KeyF8 closes it
	noxflags.SetGame(noxflags.GameHost | noxflags.GameModeCoopTeam)
	*legacy.Get_gameex_flags_ptr() = 0x2 | 0x8 | 0x20
	gameexOnKeyboardPress(keybind.KeyF8)
	if modifyWndPntr == nil {
		t.Fatal("expected non-nil modifyWndPntr")
	}
	// Toggle every checkbox 1520..1524 twice (both set->clear and clear->set branches)
	for _, id := range []uint{1520, 1521, 1522, 1523, 1524} {
		child := modifyWndPntr.ChildByID(id)
		if child == nil {
			t.Fatalf("missing child %d", id)
		}
		before := legacy.Get_gameex_flags()
		modifyWndInputHandler(modifyWndPntr, &WindowEvent0x4007{Win: child})
		after1 := legacy.Get_gameex_flags()
		if after1 == before {
			t.Fatalf("child %d did not toggle flag", id)
		}
		modifyWndInputHandler(modifyWndPntr, &WindowEvent0x4007{Win: child})
		after2 := legacy.Get_gameex_flags()
		if after2 != before {
			t.Fatalf("child %d did not toggle back: 0x%x != 0x%x", id, after2, before)
		}
	}
	// Non-0x4007 event -> returns nil
	modifyWndInputHandler(modifyWndPntr, gui.WindowDestroy{})

	// Close via KeyF8
	gameexOnKeyboardPress(keybind.KeyF8)
	if modifyWndPntr != nil {
		t.Fatal("expected modifyWndPntr == nil after second KeyF8")
	}

	// (e) Re-open in non-CoopTeam mode and test buttons 1938 (advanced opts) and 1937 (done).
	noxflags.UnsetGame(noxflags.GameModeCoopTeam)
	noxflags.SetGame(noxflags.GameHost | noxflags.GameFlag3)
	gameexOnKeyboardPress(keybind.KeyF8)
	if modifyWndPntr == nil {
		t.Fatal("expected modifyWndPntr re-opened")
	}
	// Prepare parent window 10100 for legacy.Sub_4BDFD0().
	srvRoot := c.GUI.NewWindowRaw(nil, 0, 0, 0, 640, 480, nil)
	srvRoot.SetID(10100)
	// Trigger button 1938
	btn1938 := modifyWndPntr.ChildByID(1938)
	modifyWndInputHandler(modifyWndPntr, &WindowEvent0x4007{Win: btn1938})
	if w := legacy.Get_dword_5d4594_1316972(); w == nil || w.Offs() != (image.Point{X: 200, Y: 100}) {
		t.Fatalf("expected advanced opts window at (200,100), got %v", w)
	}
	// Trigger button 1937 (Done) -> destroys modifyWndPntr
	btn1937 := modifyWndPntr.ChildByID(1937)
	modifyWndInputHandler(modifyWndPntr, &WindowEvent0x4007{Win: btn1937})
	if modifyWndPntr != nil {
		t.Fatal("expected modifyWndPntr destroyed by 1937 button")
	}
	srvRoot.Destroy()
}
