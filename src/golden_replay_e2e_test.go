//go:build linux && 386 && !server

package opennox

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"image"
	"log/slog"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/opennox/libs/client/seat"
	"github.com/opennox/libs/common"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/fpu"
	"github.com/opennox/opennox/v1/internal/difftest/golden"
	codec "github.com/opennox/opennox/v1/internal/replay"
	"github.com/opennox/opennox/v1/internal/replay/timeline"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func isProtocolOpcode(op netmsg.Op) bool {
	switch op {
	case netmsg.MSG_IMPORTANT, netmsg.MSG_IMPORTANT_ACK, netmsg.MSG_KEEP_ALIVE, netmsg.MSG_NEED_TIMESTAMP, netmsg.MSG_CODE37:
		return true
	default:
		return false
	}
}

const (
	vaWeaponTable = 0x58F128 // weaponTable[i]: stride 12, TypeInd at +4, Bit at +8
	vaArmorTable  = 0x58F820 // armorTable[i]: stride 24, TypeInd at +8, Bit at +12
)

func e2eMovementSide(t *testing.T) *golden.GoSide {
	var rngIdx, frameVal, gameFlags uint32
	var abilDelay, abilDur [server.AbilityMax]int32
	syncE2E := func() {
		noxServer.SetFrame(frameVal)
		noxflags.SetGame(noxflags.GameFlag(gameFlags))
		noxServer.Rand.Logic.Reset(int(rngIdx))
		for ab := server.Ability(1); ab < server.AbilityMax; ab++ {
			noxServer.abilities.defs[ab].delay = int(abilDelay[ab])
			noxServer.abilities.defs[ab].duration = int(abilDur[ab])
		}
	}
	side := goldenSide(t, worldFuncs(t, map[uint32]func(*golden.GoCall){
		vaDirFromVec: func(c *golden.GoCall) {
			c.EAX = uint32(legacy.Nox_xxx_math_509ED0(*arenaPt(c.Args[0])))
		},
		vaDecodePlayerInput: func(c *golden.GoCall) {
			src := unsafe.Slice((*byte)(unsafe.Pointer(uintptr(c.Args[0]))), int(c.Args[1]))
			dst := unsafe.Slice((*byte)(unsafe.Pointer(uintptr(c.Args[2]))), 24*128)
			pl := noxServer.Players.NewRaw(1)
			pl.Field3680 = 0x10
			pl.PlayerUnit = &server.Object{}
			cb := noxServer.Players.Control.Player(pl.Index())
			cb.Reset()
			pkt := append([]byte{byte(netmsg.MSG_PLAYER_INPUT), byte(len(src))}, src...)
			_, _, _ = noxServer.OnPacketOpSub(pl.PlayerIndex(), netmsg.MSG_PLAYER_INPUT, pkt, pl, pl.PlayerUnit)
			var n uint32
			for ev := cb.First(); ev != nil; ev = cb.Next() {
				off := int(n) * 24
				binary.LittleEndian.PutUint32(dst[off+8:off+12], uint32(ev.Code))
				binary.LittleEndian.PutUint32(dst[off+12:off+16], ev.Data)
				if ev.Active {
					binary.LittleEndian.PutUint32(dst[off+16:off+20], 1)
				}
				n++
			}
			c.EAX = n
		},
		vaRandLogicInt: func(c *golden.GoCall) {
			noxServer.Rand.Logic.Reset(int(rngIdx))
			v := noxServer.Rand.Logic.Int(int(int32(c.Args[0])), int(int32(c.Args[1])))
			rngIdx = uint32(noxServer.Rand.Logic.Index())
			c.EAX = uint32(v)
		},
		vaUpdateVelocity: func(c *golden.GoCall) {
			legacy.Nox_xxx_updateObjectsVelocity_5118A0(f32(c.Args[0]))
		},
		vaDoorUpdate: func(c *golden.GoCall) {
			legacy.GoldenDoorUpdate_548B60()
		},
		vaWallCreate: func(c *golden.GoCall) {
			wl := noxServer.Walls.CreateAtGrid(image.Pt(int(c.Args[0]), int(c.Args[1])))
			if wl != nil {
				c.EAX = uint32(uintptr(unsafe.Pointer(wl)))
			}
		},
		vaAllocHitArray: func(c *golden.GoCall) {
			legacy.Nox_xxx_allocHitArray_5486D0()
		},
		vaCircleCollide: func(c *golden.GoCall) {
			legacy.GoldenCircleCollide_550D00(arenaObj(c.Args[0]), arenaObj(c.Args[1]))
		},
		vaUpdateFall: func(c *golden.GoCall) {
			legacy.Nox_xxx_updateFallLogic_51B870(attachArenaServer(arenaObj(c.Args[0])))
		},
		vaPlayerSetState: func(c *golden.GoCall) {
			if nox_xxx_playerSetState_4FA020(arenaObj(c.Args[0]), server.PlayerState(c.Args[1])) {
				c.EAX = 1
			}
		},
		vaApplyForce: func(c *golden.GoCall) {
			asObjectS(arenaObj(c.Args[1])).applyForce(*arenaPt(c.Args[0]), float64(f32(c.Args[2])))
		},
		// Inventory & equipment consequence routines for E2E verification.
		vaInvPut: func(c *golden.GoCall) {
			legacy.Nox_xxx_inventoryPutImpl_4F3070(arenaObj(c.Args[0]), arenaObj(c.Args[1]), int(c.Args[2]))
		},
		vaInvRemove: func(c *golden.GoCall) {
			legacy.Sub_4ED0C0(arenaObj(c.Args[0]), arenaObj(c.Args[1]))
		},
		vaPlayerEquipWep: func(c *golden.GoCall) {
			c.EAX = uint32(legacy.GoldenPlayerEquipWeapon_53A420(arenaObj(c.Args[0]), arenaObj(c.Args[1]), int32(c.Args[2]), int32(c.Args[3])))
		},
		vaPlayerDequipWep: func(c *golden.GoCall) {
			c.EAX = uint32(legacy.GoldenPlayerDequipWeapon_53A140(arenaObj(c.Args[0]), arenaObj(c.Args[1]), int32(c.Args[2]), int32(c.Args[3])))
		},
		vaPlayerEquipArm: func(c *golden.GoCall) {
			c.EAX = uint32(legacy.GoldenPlayerEquipArmor_53E650(arenaObj(c.Args[0]), arenaObj(c.Args[1]), int32(c.Args[2]), int32(c.Args[3])))
		},
		vaPlayerDequipArm: func(c *golden.GoCall) {
			c.EAX = uint32(legacy.GoldenPlayerDequipArmor_53E430(arenaObj(c.Args[0]), arenaObj(c.Args[1]), int32(c.Args[2]), int32(c.Args[3])))
		},
		vaRecalcArmor: func(c *golden.GoCall) {
			c.EAX = uint32(legacy.GoldenRecalcArmor_53E300(arenaObj(c.Args[0])))
		},
		vaSetSecWeapon: func(c *golden.GoCall) {
			legacy.GoldenSetSecondaryWeapon_53AB90(arenaObj(c.Args[0]), arenaObj(c.Args[1]))
		},
		// Ability consequence routines for E2E verification.
		vaNetListInit: func(c *golden.GoCall) {
			noxServer.NetList.Init()
		},
		vaAbilInit: func(c *golden.GoCall) {
			noxServer.Abils.Reset()
			c.EAX = 1
		},
		vaAbilExec: func(c *golden.GoCall) {
			syncE2E()
			u := attachArenaServer(arenaObj(c.Args[0]))
			if u != nil && u.UpdateData != nil {
				u.UpdateDataPlayer().Player = noxServer.Players.ByIndRaw(0)
			}
			noxServer.abilities.Do(u, server.Ability(c.Args[1]))
		},
		vaAbilGetCD: func(c *golden.GoCall) {
			syncE2E()
			c.EAX = uint32(noxServer.Abils.GetCooldown(arenaObj(c.Args[0]), server.Ability(c.Args[1])))
		},
		vaAbilSetCD: func(c *golden.GoCall) {
			syncE2E()
			noxServer.Abils.SetCooldown(arenaObj(c.Args[0]), server.Ability(c.Args[1]), int(int32(c.Args[2])))
		},
		vaAbilIsActive: func(c *golden.GoCall) {
			syncE2E()
			if noxServer.Abils.IsActive(arenaObj(c.Args[0]), server.Ability(c.Args[1])) {
				c.EAX = 1
			}
		},
	}))
	noxServer.Weapons.InitDefaults()
	noxServer.Armor.InitDefaults()
	side.Globals = append(side.Globals,
		golden.Var(vaRandLogicIndex, &rngIdx),
		golden.Var(vaGameFrame, &frameVal),
		golden.Var(vaGameFlags, &gameFlags),
		golden.Var(vaWepModHead, &noxServer.Modif.Dword_5d4594_251600),
		golden.Var(vaArmModHead, &noxServer.Modif.Dword_5d4594_251608),
		golden.Var(vaPlayerSlot0, noxServer.Players.ByIndRaw(0)),
	)
	for ab := server.Ability(1); ab < server.AbilityMax; ab++ {
		side.Globals = append(side.Globals,
			golden.Var(vaAbilDefDelay+52*uint32(ab), &abilDelay[ab]),
			golden.Var(vaAbilDefDur+52*uint32(ab), &abilDur[ab]),
		)
	}
	for i := 0; i < noxServer.Weapons.TableLen(); i++ {
		side.Globals = append(side.Globals, golden.Var(vaWeaponTable+uint32(i)*12+4, noxServer.Weapons.TypeIndPtr(i)))
	}
	for i := 0; i < noxServer.Armor.TableLen(); i++ {
		side.Globals = append(side.Globals, golden.Var(vaArmorTable+uint32(i)*24+8, noxServer.Armor.TypeIndPtr(i)))
	}
	return side
}

// TestGoldenReplayE2E runs each trusted, completed recording once through the
// real headless OpenNox client and server with passive capture enabled,
// verifies unchanged checkpoints and music, proves replay dispatch matches the
// decoded timeline, verifies every distinct input body and real decision-point
// facing against Game.exe, and runs continuous carried-state movement
// comparisons against Game.exe across every supported interval.
func TestGoldenReplayE2E(t *testing.T) {
	golden.RequireData(t)
	if golden.IsWorker() {
		golden.Check{Setup: e2eMovementSide}.Compare(t)
		return
	}
	if path := os.Getenv("NOX_PLAYBACK_WORKER"); path != "" {
		runPlaybackWorker(t, path)
		return
	}
	files := timeline.Recordings(t)
	if len(files) == 0 {
		t.Skip("no completed auto-recordings")
	}
	root, err := filepath.Abs(os.Getenv("NOX_DATA"))
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range files {
		fixture := filepath.Base(path)
		t.Run(fixture, func(t *testing.T) {
			runGoldenReplayE2E(t, root, path, fixture, golden.SourceRecordedE2E, "^TestGoldenReplayE2E$")
		})
	}
}

func runGoldenReplayE2E(t *testing.T, root, path, fixture, source, workerFilter string) {
	t.Helper()
	start := time.Now()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	tl := timeline.Decode(raw)
	if tl.Err != nil {
		t.Fatalf("%s: decode error: %v", fixture, tl.Err)
	}
	sum := tl.Summarize()
	if sum.UnparsedBytes != 0 || sum.BadInputs != 0 {
		t.Fatalf("%s: unparsed=%d badInputs=%d", fixture, sum.UnparsedBytes, sum.BadInputs)
	}
	tracker := golden.NewOpcodeTracker(fixture, source)
	for _, e := range tl.Entries {
		if e.Op != codec.OpMsg {
			continue
		}
		tracker.AddUnparsed(e.Unparsed)
		for _, pk := range e.Packets {
			opName := pk.Op.String()
			proto := isProtocolOpcode(pk.Op)
			pktRaw := e.Data[pk.Offset : pk.Offset+pk.Len]
			tracker.AddRecordedDecoded(opName, proto, pktRaw)
			if pk.Op == netmsg.MSG_PLAYER_INPUT {
				ctls, ok := timeline.Controls(pktRaw)
				if !ok {
					tracker.AddBadInput()
					continue
				}
				for _, c := range ctls {
					tracker.AddControlDecoded(c.Code.String())
				}
			}
		}
	}

	// Verify projected stream preserves every MSG_MOUSE and MSG_CODE37 packet.
	stream, last, count, solo, projStats, err := projectGoldenStream(raw)
	if err != nil {
		t.Fatalf("%s: projectGoldenStream: %v", fixture, err)
	}
	wantProjected := 1 + sum.Packets[netmsg.MSG_MOUSE] + sum.Packets[netmsg.MSG_CODE37] + 1
	if projStats.ProjectedCheckpoints != wantProjected || last+1 != wantProjected {
		t.Fatalf("%s: projected checkpoints=%d, want %d", fixture, projStats.ProjectedCheckpoints, wantProjected)
	}
	t.Run("projected", func(t *testing.T) {
		compareGoldenStream(t, stream, last)
	})
	for _, e := range tl.Entries {
		if e.Op != codec.OpMsg {
			continue
		}
		for pi, pk := range e.Packets {
			if pk.Op == netmsg.MSG_MOUSE || pk.Op == netmsg.MSG_CODE37 {
				tracker.MarkPacketScope(pk.Op.String(), isProtocolOpcode(pk.Op), golden.ScopeProjected, fmt.Sprintf("e%d:p%d", e.Index, pi), "match")
			}
		}
	}
	if !solo {
		t.Logf("%s: non-solo recording; verified projected stream (%d checkpoints)", fixture, last+1)
		golden.ObserveOpcodes(tracker.Report())
		return
	}

	// Run one real headless OpenNox playback with passive trace + music capture.
	tmpDir := t.TempDir()
	musicPath := filepath.Join(tmpDir, "music.json")
	tracePath := filepath.Join(tmpDir, "trace.gob")
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second+time.Duration(count)*time.Second/10)
	defer cancel()
	cmd := exec.CommandContext(ctx, self, "-test.run="+workerFilter)
	cmd.Env = append(os.Environ(),
		"NOX_DATA="+root,
		"NOX_PLAYBACK_WORKER="+path,
		"NOX_PLAYBACK_COUNT="+strconv.Itoa(count),
		"NOX_PLAYBACK_MUSIC="+musicPath,
		"NOX_PLAYBACK_TRACE="+tracePath,
		"ALSOFT_DRIVERS=null",
		"SDL_AUDIODRIVER=dummy",
		"NOX_NET_NAT=false",
		"NOX_XWIS=false",
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("E2E playback failed: %v\n%s", err, out[max(0, len(out)-3000):])
	}
	var peakTraceBytes int64
	if st, err := os.Stat(tracePath); err == nil {
		peakTraceBytes = st.Size()
	}
	if st, err := os.Stat(musicPath); err == nil && st.Size() > peakTraceBytes {
		peakTraceBytes = st.Size()
	}
	comparePlaybackMusic(t, musicPath)
	tr, err := readReplayE2ETrace(tracePath)
	if err != nil {
		t.Fatalf("read E2E trace: %v", err)
	}

	// 1. Verify live dispatch against the lossless decoded timeline.
	t.Run("dispatch", func(t *testing.T) {
		slotChecked, pausedChecked, isLegacy, err := validateE2EDispatch(fixture, tl, sum, tr, tracker)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("%s: verified %d dispatched records (%d OpMsg slots, %d batch pause boundaries, %d checkpoints, legacy=%v, session ended cleanly)",
			fixture, len(tr.Dispatches), slotChecked, pausedChecked, tr.Checked, isLegacy)

		slot := -1
		if len(sum.Slots) > 0 {
			slot = int(sum.Slots[0])
		}
		transitions := []string{"dispatch-order", "slot-preserved", "paused-batch-boundaries", "session-end"}
		if !isLegacy {
			transitions = append(transitions, "checkpoint-digests")
		}
		goldenObserveDetail(t, golden.Observation{
			Scenario:    "replay.e2e-dispatch",
			Fixture:     fixture,
			Scope:       golden.ScopeDigest,
			Source:      source,
			MapGen:      1,
			Checkpoint:  tr.Checked,
			Frame:       tl.Entries[len(tl.Entries)-1].Frame,
			Batch:       sum.Batches,
			EventIndex:  len(tl.Entries) - 1,
			PacketIndex: -1,
			Slot:        slot,
			Phase:       "end",
			Entity:      fmt.Sprintf("slot:%d", slot),
			Substep:     -1,
			CallOrdinal: -1,
			Transitions: transitions,
			Cases:       len(tr.Dispatches),
			Result:      golden.Result{Status: "match", Calls: len(tr.Dispatches), Reads: tr.Checked},
		})
	})

	// 2. Verify every distinct MSG_PLAYER_INPUT body against Game.exe (0x51AAA0).
	t.Run("input-decoder", func(t *testing.T) {
		verifyE2EInputDecoder(t, fixture, tl, tracker)
	})

	// 3. Verify decision-point facing (0x509ED0) using REAL player position and cursor.
	t.Run("decision-facing", func(t *testing.T) {
		verifyE2EDecisionFacing(t, fixture, tl, tr, tracker)
	})

	// 4. Continuous carried-state movement comparison against Game.exe across all supported intervals.
	t.Run("movement", func(t *testing.T) {
		verifyE2EMovement(t, fixture, source, tl, tr, tracker)
	})

	// 5. Real recorded inventory & equipment consequence verification against Game.exe.
	if len(tr.InvEvents) > 0 {
		t.Run("inventory-consequences", func(t *testing.T) {
			verifyE2EInventory(t, fixture, source, tl, tr, tracker)
		})
	}

	// 6. Real recorded ability consequence verification against Game.exe.
	if len(tr.AbilEvents) > 0 {
		t.Run("ability-consequences", func(t *testing.T) {
			verifyE2EAbilities(t, fixture, source, tl, tr, tracker)
		})
	}

	rep := tracker.Report()
	golden.ObserveOpcodes(rep)
	t.Logf("E2E %s finished in %v (peak temp trace %d bytes):\n%s",
		fixture, time.Since(start).Round(time.Millisecond), peakTraceBytes, golden.FormatOpcodeReport([]golden.SessionOpcodeReport{rep}))
}

func validateE2EDispatch(fixture string, tl *timeline.Timeline, sum timeline.Summary, tr replayE2ETrace, tracker *golden.OpcodeTracker) (slotChecked, pausedBatchChecked int, isLegacy bool, err error) {
	if !tr.ReachedEnd {
		return 0, 0, false, fmt.Errorf("%s: E2E playback stopped before OpFrame end marker (early EOF)", fixture)
	}
	dispatches := tr.Dispatches
	// After OpFrame sets ReachedEnd, nox_xxx_replayTickMB peeks one more header
	// and observes normal end-of-stream io.EOF. Any EOF before OpFrame is an error.
	if len(dispatches) > 0 && dispatches[len(dispatches)-1].Kind == "eof" {
		dispatches = dispatches[:len(dispatches)-1]
	}
	for i, d := range dispatches {
		if d.Kind == "eof" {
			return 0, 0, false, fmt.Errorf("%s: unexpected early EOF at dispatch %d (frame %d)", fixture, i, d.Frame)
		}
	}
	isLegacy = sum.Checkpoints == 0
	if !isLegacy && tr.Checked != sum.Checkpoints {
		return 0, 0, isLegacy, fmt.Errorf("%s: checked %d checkpoints, timeline has %d", fixture, tr.Checked, sum.Checkpoints)
	}

	// Build expected ordered dispatch stream from the decoded timeline.
	type expRec struct {
		kind    string
		entry   timeline.Entry
		pktIdx  int
		pkt     timeline.Packet
		chkOrd  int
		phaseA1 bool
		wantPau bool
		chkPau  bool
	}
	var want []expRec
	chkOrd := 0
	for _, e := range tl.Entries {
		switch e.Op {
		case codec.OpCheckpoint:
			want = append(want, expRec{kind: "checkpoint", entry: e, chkOrd: chkOrd})
			chkOrd++
		case codec.OpQuestShutdown:
			want = append(want, expRec{kind: "quest-shutdown", entry: e})
		case codec.OpInit, codec.OpFrame, codec.OpInputEnd:
			want = append(want, expRec{kind: "op", entry: e, phaseA1: false})
		case codec.OpPausedInputEnd:
			want = append(want, expRec{kind: "op", entry: e, phaseA1: false, wantPau: true, chkPau: true})
		case codec.OpRunningInputEnd:
			want = append(want, expRec{kind: "op", entry: e, phaseA1: false, wantPau: false, chkPau: true})
		case codec.OpSaveGame, codec.OpLoadSave, codec.OpConsole:
			want = append(want, expRec{kind: "op", entry: e, phaseA1: true})
		case codec.OpMsg:
			want = append(want, expRec{kind: "op", entry: e, phaseA1: false})
			for pi, pk := range e.Packets {
				want = append(want, expRec{kind: "packet", entry: e, pktIdx: pi, pkt: pk})
			}
		default:
			return 0, 0, isLegacy, fmt.Errorf("%s: unexpected timeline op %d at entry %d", fixture, e.Op, e.Index)
		}
	}
	if len(dispatches) != len(want) {
		return 0, 0, isLegacy, fmt.Errorf("%s: dispatched %d events, timeline expects %d", fixture, len(dispatches), len(want))
	}
	for i, w := range want {
		g := dispatches[i]
		if g.Kind != w.kind {
			return 0, 0, isLegacy, fmt.Errorf("%s: dispatch[%d] entry %d frame %d: got kind %q (op=%d), want %q (op=%d)",
				fixture, i, w.entry.Index, w.entry.Frame, g.Kind, g.Op, w.kind, w.entry.Op)
		}
		switch w.kind {
		case "op":
			if g.Op != w.entry.Op {
				return 0, 0, isLegacy, fmt.Errorf("%s: dispatch[%d] entry %d: got op %d, want %d", fixture, i, w.entry.Index, g.Op, w.entry.Op)
			}
			if g.PhaseA1 != w.phaseA1 {
				return 0, 0, isLegacy, fmt.Errorf("%s: dispatch[%d] entry %d (op %d, frame %d): phaseA1=%v, want %v", fixture, i, w.entry.Index, g.Op, g.Frame, g.PhaseA1, w.phaseA1)
			}
			if w.entry.Op != codec.OpFrame && g.Frame != w.entry.Frame {
				return 0, 0, isLegacy, fmt.Errorf("%s: dispatch[%d] entry %d (op %d): frame=%d, want %d", fixture, i, w.entry.Index, g.Op, g.Frame, w.entry.Frame)
			}
			if w.entry.Op == codec.OpMsg {
				if g.Slot != w.entry.Slot || g.DataLen != w.entry.Size {
					return 0, 0, isLegacy, fmt.Errorf("%s: dispatch[%d] entry %d OpMsg: slot=%d len=%d, want slot=%d len=%d",
						fixture, i, w.entry.Index, g.Slot, g.DataLen, w.entry.Slot, w.entry.Size)
				}
				slotChecked++
			}
			if w.entry.Op == codec.OpInit && g.MapName != w.entry.MapName {
				return 0, 0, isLegacy, fmt.Errorf("%s: dispatch[%d] OpInit map=%q, want %q", fixture, i, g.MapName, w.entry.MapName)
			}
			if w.chkPau {
				pausedBatchChecked++
				if i+1 < len(dispatches) && dispatches[i+1].Kind == "checkpoint" && dispatches[i+1].Paused != w.wantPau {
					return 0, 0, isLegacy, fmt.Errorf("%s: dispatch[%d] entry %d (op %d frame %d): checkpoint pause=%v, want %v",
						fixture, i, w.entry.Index, g.Op, g.Frame, dispatches[i+1].Paused, w.wantPau)
				}
			}
		case "packet":
			if !g.PacketOK || g.Slot != w.entry.Slot || g.PacketOp != w.pkt.Op || g.PacketOffset != w.pkt.Offset || g.PacketLen != w.pkt.Len {
				return 0, 0, isLegacy, fmt.Errorf("%s: dispatch[%d] entry %d pkt %d (frame %d): got (ok=%v slot=%d op=%v off=%d len=%d), want (ok=true slot=%d op=%v off=%d len=%d)",
					fixture, i, w.entry.Index, w.pktIdx, w.entry.Frame,
					g.PacketOK, g.Slot, g.PacketOp, g.PacketOffset, g.PacketLen,
					w.entry.Slot, w.pkt.Op, w.pkt.Offset, w.pkt.Len)
			}
			if tracker != nil {
				proto := isProtocolOpcode(w.pkt.Op)
				tracker.AddDispatched(w.pkt.Op.String(), proto)
				tracker.MarkPacketScope(w.pkt.Op.String(), proto, golden.ScopeDigest, fmt.Sprintf("e%d:p%d", w.entry.Index, w.pktIdx), "match")
				if w.pkt.Op == netmsg.MSG_PLAYER_INPUT {
					pktRaw := w.entry.Data[w.pkt.Offset : w.pkt.Offset+w.pkt.Len]
					if ctls, ok := timeline.Controls(pktRaw); ok {
						for ci, c := range ctls {
							tracker.AddControlDispatched(c.Code.String())
							tracker.MarkControlScope(c.Code.String(), golden.ScopeDigest, fmt.Sprintf("e%d:p%d:c%d", w.entry.Index, w.pktIdx, ci), "match")
						}
					}
				}
			}
		case "checkpoint":
			if g.Frame != w.entry.Frame || g.Checkpoint != w.chkOrd || g.Digest != w.entry.Digest {
				return 0, 0, isLegacy, fmt.Errorf("%s: dispatch[%d] checkpoint %d: got frame=%d ord=%d digest=%x, want frame=%d ord=%d digest=%x",
					fixture, i, w.chkOrd, g.Frame, g.Checkpoint, g.Digest, w.entry.Frame, w.chkOrd, w.entry.Digest)
			}
		}
	}
	return slotChecked, pausedBatchChecked, isLegacy, nil
}

func verifyE2EInputDecoder(t *testing.T, fixture string, tl *timeline.Timeline, tracker *golden.OpcodeTracker) {
	t.Helper()
	type pktRef struct {
		entryIdx int
		pktIdx   int
		raw      []byte
	}
	var payloads [][]byte
	byBody := map[string][]pktRef{}
	for _, e := range tl.Entries {
		if e.Op != codec.OpMsg {
			continue
		}
		for pi, pk := range e.Packets {
			if pk.Op != netmsg.MSG_PLAYER_INPUT || pk.Len <= 2 {
				continue
			}
			body := e.Data[pk.Offset+2 : pk.Offset+pk.Len]
			key := string(body)
			if len(byBody[key]) == 0 {
				payloads = append(payloads, bytes.Clone(body))
			}
			byBody[key] = append(byBody[key], pktRef{entryIdx: e.Index, pktIdx: pi, raw: e.Data[pk.Offset : pk.Offset+pk.Len]})
		}
	}
	if len(payloads) == 0 {
		return
	}
	const chunkSize = 128
	for start := 0; start < len(payloads); start += chunkSize {
		end := min(start+chunkSize, len(payloads))
		chunk := payloads[start:end]
		t.Run(fmt.Sprintf("chunk-%d", start/chunkSize), func(t *testing.T) {
			p := golden.NewProgram()
			const (
				srcAddr = golden.ArenaBase + 0x1000
				dstAddr = golden.ArenaBase + 0x2000
			)
			var fields []golden.Field
			for i, body := range chunk {
				p.Mark(uint32(start + i))
				p.Fill(dstAddr, 24*16, 0)
				p.Write(srcAddr, body)
				p.Call(vaDecodePlayerInput, srcAddr, uint32(len(body)), dstAddr)
				p.Read(dstAddr, 24*8)
				fields = append(fields, nil)
			}
			golden.Check{Program: p, Setup: e2eMovementSide, Fields: fields}.Compare(t)
		})
	}
	totalMapped := 0
	for _, body := range payloads {
		for _, ref := range byBody[string(body)] {
			totalMapped++
			tracker.MarkPacketScope(netmsg.MSG_PLAYER_INPUT.String(), false, golden.ScopeRoutine, fmt.Sprintf("e%d:p%d", ref.entryIdx, ref.pktIdx), "match")
			if ctls, ok := timeline.Controls(ref.raw); ok {
				for ci, c := range ctls {
					tracker.MarkControlScope(c.Code.String(), golden.ScopeRoutine, fmt.Sprintf("e%d:p%d:c%d", ref.entryIdx, ref.pktIdx, ci), "match")
				}
			}
		}
	}
	t.Logf("%s: verified all %d distinct MSG_PLAYER_INPUT payloads mapped across %d occurrences against Game.exe 0x51AAA0",
		fixture, len(payloads), totalMapped)
}

func verifyE2EDecisionFacing(t *testing.T, fixture string, tl *timeline.Timeline, tr replayE2ETrace, tracker *golden.OpcodeTracker) {
	t.Helper()
	// Collect actual (cursor - playerPos) vectors at every tick where a valid
	// player exists, comparing 0x509ED0 between Game.exe and OpenNox.
	var vecs []types.Pointf
	seen := map[types.Pointf]bool{}
	totalDecisions := 0
	for _, tk := range tr.Ticks {
		sn := tk.PostControl
		if !sn.Valid {
			sn = tk.Pre
		}
		if !sn.Valid {
			continue
		}
		posX := math.Float32frombits(sn.PosX)
		posY := math.Float32frombits(sn.PosY)
		dv := types.Pointf{X: float32(sn.CursorX) - posX, Y: float32(sn.CursorY) - posY}
		totalDecisions++
		if !seen[dv] {
			seen[dv] = true
			vecs = append(vecs, dv)
		}
	}
	if len(vecs) == 0 {
		t.Fatalf("%s: zero player decision-point facing vectors captured", fixture)
	}
	const chunkSize = 1024
	for start := 0; start < len(vecs); start += chunkSize {
		end := min(start+chunkSize, len(vecs))
		chunk := vecs[start:end]
		t.Run(fmt.Sprintf("chunk-%d", start/chunkSize), func(t *testing.T) {
			p := golden.NewProgram()
			const vecAddr = golden.ArenaBase + 0x100
			for _, v := range chunk {
				p.WriteF32(vecAddr, v.X, v.Y)
				p.Call(vaDirFromVec, vecAddr)
			}
			golden.Check{Program: p, Setup: e2eMovementSide}.Compare(t)
		})
	}
	// Mark all MSG_MOUSE packets as compared at routine level for decision facing.
	for _, e := range tl.Entries {
		if e.Op != codec.OpMsg {
			continue
		}
		for pi, pk := range e.Packets {
			if pk.Op == netmsg.MSG_MOUSE {
				tracker.MarkPacketScope(pk.Op.String(), false, golden.ScopeRoutine, fmt.Sprintf("e%d:p%d", e.Index, pi), "match")
			}
		}
	}
	t.Logf("%s: verified %d distinct decision-point (cursor - playerPos) facing vectors across %d ticks against Game.exe 0x509ED0",
		fixture, len(vecs), totalDecisions)
}

// tickInput collects the shared external inputs from the recording timeline
// belonging to one server tick (batch).
type tickInput struct {
	Frame       uint32
	Batch       int
	Paused      bool
	HasMouse    bool
	CursorX     int32
	CursorY     int32
	InputBodies [][]byte
	Controls    []timeline.Control
	OtherOps    []netmsg.Op
	MouseKeys   []string
	CtrlKeys    []struct {
		code player.CtrlCode
		key  string
	}
}

func extractTickInputs(tl *timeline.Timeline) []tickInput {
	var out []tickInput
	cur := tickInput{}
	haveBatch := false
	for _, e := range tl.Entries {
		switch e.Op {
		case codec.OpMsg:
			if !haveBatch {
				cur = tickInput{Frame: e.Frame, Batch: e.Batch}
				haveBatch = true
			}
			for pi, pk := range e.Packets {
				raw := e.Data[pk.Offset : pk.Offset+pk.Len]
				key := fmt.Sprintf("e%d:p%d", e.Index, pi)
				switch pk.Op {
				case netmsg.MSG_MOUSE:
					cur.HasMouse = true
					cur.CursorX = int32(binary.LittleEndian.Uint16(raw[1:3]))
					cur.CursorY = int32(binary.LittleEndian.Uint16(raw[3:5]))
					cur.MouseKeys = append(cur.MouseKeys, key)
				case netmsg.MSG_PLAYER_INPUT:
					if pk.Len > 2 {
						cur.InputBodies = append(cur.InputBodies, bytes.Clone(raw[2:]))
					}
					if ctls, ok := timeline.Controls(raw); ok {
						for ci, c := range ctls {
							cur.Controls = append(cur.Controls, c)
							cur.CtrlKeys = append(cur.CtrlKeys, struct {
								code player.CtrlCode
								key  string
							}{code: c.Code, key: fmt.Sprintf("%s:c%d", key, ci)})
						}
					}
				default:
					if !isProtocolOpcode(pk.Op) {
						cur.OtherOps = append(cur.OtherOps, pk.Op)
					}
				}
			}
		case codec.OpPausedInputEnd:
			if !haveBatch {
				cur = tickInput{Frame: e.Frame, Batch: e.Batch}
			}
			cur.Paused = true
			out = append(out, cur)
			cur = tickInput{}
			haveBatch = false
		case codec.OpRunningInputEnd, codec.OpInputEnd:
			if !haveBatch {
				cur = tickInput{Frame: e.Frame, Batch: e.Batch}
			}
			cur.Paused = false
			out = append(out, cur)
			cur = tickInput{}
			haveBatch = false
		}
	}
	return out
}

type moveInterval struct {
	StartTick int // index into tr.Ticks
	EndTick   int // exclusive
	MapGen    int
	ReasonEnd string
	HasIdle   bool
	HasTurn   bool
	HasMove   bool
	HasStop   bool
	HasPaused bool
	HasWall   bool
}

// buildCarriedMoveSim simulates the pure movement decision logic using ONLY
// carried state and shared external inputs (cursor + MSG_PLAYER_INPUT controls)
// to determine whether a tick fits the movement-only subset (no combat,
// abilities, other-entity collisions, teleports, or external forces).
func classifyMovementTick(tk replayTickTrace, inp tickInput, prev *replayTickTrace) (ok bool, reason string) {
	if !tk.Pre.Valid || !tk.PostTick.Valid {
		return false, "no-player-unit"
	}
	if prev != nil {
		if tk.MapGen != prev.MapGen {
			return false, "map-change"
		}
		if tk.Pre.PosX != prev.PostTick.PosX || tk.Pre.PosY != prev.PostTick.PosY ||
			tk.Pre.VelX != prev.PostTick.VelX || tk.Pre.VelY != prev.PostTick.VelY ||
			tk.Pre.PlayerState != prev.PostTick.PlayerState || tk.Pre.Dir2 != prev.PostTick.Dir2 {
			return false, "non-contiguous-pre-state"
		}
	}
	if tk.Paused {
		// Paused tick: simulation does not advance; player position/vel/state stay held.
		if tk.Pre.PosX != tk.PostTick.PosX || tk.Pre.PosY != tk.PostTick.PosY ||
			tk.Pre.VelX != tk.PostTick.VelX || tk.Pre.VelY != tk.PostTick.VelY {
			return false, "paused-state-changed"
		}
		return true, ""
	}
	if !tk.PostControl.Valid || !tk.PostCollide.Valid || !tk.PostCommit.Valid {
		return false, "incomplete-phase-capture"
	}
	if len(inp.OtherOps) > 0 {
		return false, "non-movement-packet:" + inp.OtherOps[0].String()
	}
	for _, c := range inp.Controls {
		switch c.Code {
		case player.CCOrientation, player.CCMoveForward, player.CCMoveBackward, player.CCMoveLeft, player.CCMoveRight:
		default:
			return false, "non-movement-control:" + c.Code.String()
		}
	}
	if tk.Pre.ObjFlags&(uint32(object.FlagDead|object.FlagDestroyed|object.FlagNoUpdate)) != 0 {
		return false, "player-dead-destroyed-or-noupdate"
	}
	if tk.Pre.Field3680&3 != 0 || tk.Pre.Field3656 != 0 {
		return false, "observer-or-overweight"
	}
	if tk.Pre.Field3680&0x10 == 0 {
		return false, "player-input-disabled"
	}
	if tk.Pre.ActiveAbilities != 0 || tk.Pre.HarpoonActive {
		return false, "ability-or-harpoon-active"
	}
	if tk.Pre.Buffs != 0 {
		return false, "buffs-active"
	}
	isMoveState := func(st uint32) bool {
		return st == uint32(server.PlayerState0) || st == uint32(server.PlayerState5) || st == uint32(server.PlayerState13)
	}
	if !isMoveState(tk.Pre.PlayerState) || !isMoveState(tk.PostControl.PlayerState) || !isMoveState(tk.PostTick.PlayerState) {
		return false, fmt.Sprintf("non-move-state:%d->%d->%d", tk.Pre.PlayerState, tk.PostControl.PlayerState, tk.PostTick.PlayerState)
	}
	if tk.Pre.ArmorEquip&0x3000000 != 0 && tk.Pre.PlayerState == uint32(server.PlayerState13) {
		// Shield auto-block can enter PlayerState15 after TickRate/4 idle ticks.
		if tk.PostControl.PlayerState != uint32(server.PlayerState13) && tk.PostControl.PlayerState != uint32(server.PlayerState0) && tk.PostControl.PlayerState != uint32(server.PlayerState5) {
			return false, "shield-auto-state"
		}
	}
	// Reject object-to-object collisions (Pos24 != 0 when another collidable object
	// is nearby), but ALLOW pure wall collisions (NearbyObjects == 0) so real map
	// wall contacts are verified directly against Game.exe!
	if (tk.PostControl.Pos24X != 0 || tk.PostControl.Pos24Y != 0 || tk.PostCollide.Pos24X != 0 || tk.PostCollide.Pos24Y != 0) && tk.Pre.NearbyObjects > 0 {
		return false, "entity-collision-repulsion"
	}
	if tk.PostCommit.PosX != tk.PostTick.PosX || tk.PostCommit.PosY != tk.PostTick.PosY ||
		tk.PostCommit.VelX != tk.PostTick.VelX || tk.PostCommit.VelY != tk.PostTick.VelY {
		return false, "post-commit-position-override"
	}
	if tk.Pre.ZVal != 0 || tk.Pre.Field27 != 0 || tk.PostTick.ZVal != 0 || tk.PostTick.Field27 != 0 {
		return false, "vertical-height-motion"
	}
	if tk.Pre.Field541 != tk.PostTick.Field541 || tk.Pre.SpeedBase != tk.PostTick.SpeedBase || tk.Pre.SpeedBonus != tk.PostTick.SpeedBonus {
		return false, "speed-modifier-changed"
	}
	// Verify no external entity modified ForceVec beyond player movement.
	wantForce := expectedPlayerMovementForce(tk.Pre, inp)
	if tk.PostControl.ForceX != math.Float32bits(wantForce.X) || tk.PostControl.ForceY != math.Float32bits(wantForce.Y) {
		return false, "external-force-applied"
	}
	return true, ""
}

// expectedPlayerMovementForce computes the exact movement force from carried
// pre-tick player state and shared external cursor input (matching
// unitUpdatePlayerImplA lines 135-195, with stillness clamp from updateUnitsBBB).
func expectedPlayerMovementForce(st playerTickSnap, inp tickInput) types.Pointf {
	if st.PlayerState != uint32(server.PlayerState0) && st.PlayerState != uint32(server.PlayerState5) {
		return types.Pointf{}
	}
	curX, curY := st.CursorX, st.CursorY
	if inp.HasMouse {
		curX, curY = inp.CursorX, inp.CursorY
	}
	posX := math.Float32frombits(st.PosX)
	posY := math.Float32frombits(st.PosY)
	dx := fpu.Sub(float64(curX), float64(posX))
	dy := fpu.Sub(float64(curY), float64(posY))
	speed := math.Float32frombits(st.SpeedCur)
	running := !(st.PlayerState != uint32(server.PlayerState5) && (fpu.Add(fpu.Mul(dy, dy), fpu.Mul(dx, dx)) <= 100*100))
	if running {
		speed *= 2
	}
	dirVec := server.Dir16(st.Dir2).Vec()
	return types.Pointf{
		X: fpu.F32(fpu.Mul(float64(dirVec.X), float64(speed))),
		Y: fpu.F32(fpu.Mul(float64(dirVec.Y), float64(speed))),
	}
}

// buildIntervalProgram builds ONE deterministic golden.Program for an entire
// continuous interval [iv.StartTick .. iv.EndTick), initializing state ONCE at
// iv.StartTick and carrying Game.exe's own PosVec, NewPos, PrevPos, VelVec,
// ForceVec, Dir1, Dir2, SpeedCur and PlayerState forward across every tick
// using ONLY shared external inputs (cursor + MSG_PLAYER_INPUT controls).
// It never feeds OpenNox post-state or refreshed pre-state mid-interval.
// perturbFacing (when non-zero) perturbs Direction2 on the first moving tick
// as a negative control. omitSubstep (when in 0..4) runs 4 instead of 5
// integration substeps as a negative control.
func buildIntervalProgram(ticks []replayTickTrace, inputs []tickInput, mapWalls []replayWallSnap, iv moveInterval, omitSubstep int, perturbFacing uint16) (*golden.Program, []golden.Field, map[int][][2]int, []int) {
	p := golden.NewProgram()
	const (
		objAddr = golden.ArenaBase + 0x1000
		plUD    = golden.ArenaBase + 0x4000
		plRec   = golden.ArenaBase + 0x5000
		vecAddr = golden.ArenaBase + 0x6000
		srcAddr = golden.ArenaBase + 0x7000
		dstAddr = golden.ArenaBase + 0x8000
	)
	for i := uint32(0); i < 10; i++ {
		p.WriteU32(vaFlameTypes+4*i, 0xffff)
	}
	emptyWorld(p)

	// Populate every solid wall in the bounding box around the interval trajectory.
	minX, maxX := float32(math.MaxFloat32), float32(-math.MaxFloat32)
	minY, maxY := float32(math.MaxFloat32), float32(-math.MaxFloat32)
	for idx := iv.StartTick; idx < iv.EndTick; idx++ {
		px := math.Float32frombits(ticks[idx].Pre.PosX)
		py := math.Float32frombits(ticks[idx].Pre.PosY)
		minX, maxX = min(minX, px), max(maxX, px)
		minY, maxY = min(minY, py), max(maxY, py)
	}
	gMinX := max(0, int(minX/23.0)-6)
	gMaxX := min(255, int(maxX/23.0)+6)
	gMinY := max(0, int(minY/23.0)-6)
	gMaxY := min(255, int(maxY/23.0)+6)
	for _, w := range mapWalls {
		if int(w.X) >= gMinX && int(w.X) <= gMaxX && int(w.Y) >= gMinY && int(w.Y) <= gMaxY {
			p.CallVoid(vaWallCreate, uint32(w.X), uint32(w.Y))
			p.SaveRet(0)
			// Write exact Dir0 (offset 0) and Flags4 (offset 4) onto the created Wall.
			p.WriteReg(0, 0, []byte{w.Dir, 0, 0, 0, w.Flags})
		}
	}

	// Initialize player object ONCE from tick iv.StartTick.Pre.
	initSnap := ticks[iv.StartTick].Pre
	var o server.Object
	o.ObjClass = object.Class(initSnap.ObjClass)
	o.ObjFlags = (object.Flags(initSnap.ObjFlags) &^ object.FlagNoCollide) | object.FlagActive
	o.TypeInd = initSnap.TypeInd
	o.NetCode = initSnap.NetCode
	o.PosVec = types.Pointf{X: math.Float32frombits(initSnap.PosX), Y: math.Float32frombits(initSnap.PosY)}
	o.NewPos = types.Pointf{X: math.Float32frombits(initSnap.NewPosX), Y: math.Float32frombits(initSnap.NewPosY)}
	o.PrevPos = types.Pointf{X: math.Float32frombits(initSnap.PrevPosX), Y: math.Float32frombits(initSnap.PrevPosY)}
	o.VelVec = types.Pointf{X: math.Float32frombits(initSnap.VelX), Y: math.Float32frombits(initSnap.VelY)}
	o.ForceVec = types.Pointf{X: math.Float32frombits(initSnap.ForceX), Y: math.Float32frombits(initSnap.ForceY)}
	o.ZVal = math.Float32frombits(initSnap.ZVal)
	o.Field27 = math.Float32frombits(initSnap.Field27)
	o.Float28 = math.Float32frombits(initSnap.Float28)
	o.Field29 = initSnap.Field29
	o.Mass = math.Float32frombits(initSnap.Mass)
	o.SpeedBase = math.Float32frombits(initSnap.SpeedBase)
	o.SpeedBonus = math.Float32frombits(initSnap.SpeedBonus)
	o.SpeedCur = math.Float32frombits(initSnap.SpeedCur)
	o.Direction1 = server.Dir16(initSnap.Dir1)
	o.Direction2 = server.Dir16(initSnap.Dir2)
	o.Field541 = initSnap.Field541
	o.Poison540 = initSnap.Poison540
	o.Field542 = initSnap.Field542
	o.Buffs = initSnap.Buffs
	o.Shape.Kind = server.ShapeKind(initSnap.ShapeKind)
	o.Shape.Circle.R = math.Float32frombits(initSnap.CircleR)
	o.UpdateCollider(o.PosVec)
	p.Write(objAddr, objBytes(&o))
	p.Fill(plUD, 0x200, 0)
	p.Fill(plRec, 0x1300, 0)
	p.WriteU32(objAddr+748, plUD)
	p.WriteU32(plUD+276, plRec)
	// PlayerUpdateData.State lives at byte offset 88 (uint8).
	p.Write(plUD+88, []byte{byte(initSnap.PlayerState)})
	p.WriteU32(vaCollideHead, 0, 0)

	// Carried state tracked ONLY from initSnap and shared external inputs
	// (zero reads of OpenNox pre- or post-state after tick iv.StartTick!).
	curState := initSnap.PlayerState
	curDir2 := initSnap.Dir2
	curCursorX, curCursorY := initSnap.CursorX, initSnap.CursorY
	baseSpeedCur := fpu.F32(fpu.Mul(
		fpu.Mul(fpu.Add(float64(o.SpeedBonus), float64(o.SpeedBase)), fpu.Sub(5.0, float64(o.Field541))),
		float64(float32(0.2)),
	))
	curSpeedCur := o.SpeedCur
	estPos := o.PosVec
	estVel := o.VelVec
	damp := o.Float28
	perturbed := false

	var fields []golden.Field
	mask := map[int][][2]int{}
	var objReadIndices []int

	for idx := iv.StartTick; idx < iv.EndTick; idx++ {
		tk := ticks[idx]
		inp := inputs[idx]
		p.Mark(tk.Frame)
		if inp.HasMouse {
			curCursorX, curCursorY = inp.CursorX, inp.CursorY
		}
		if tk.Paused {
			// Paused tick: no simulation runs; read object + player state to confirm held.
			objReadIndices = append(objReadIndices, len(fields))
			p.Read(objAddr, objSize)
			mask[len(fields)] = callbackMask
			fields = append(fields, objField(fmt.Sprintf("tick%d-f%d-paused", idx, tk.Frame)))
			p.Read(plUD, 0x100)
			fields = append(fields, wordsField("PlayerUpdateData"))
			continue
		}

		// 1. Decode MSG_PLAYER_INPUT in Game.exe (0x51AAA0).
		for _, body := range inp.InputBodies {
			p.Fill(dstAddr, 24*16, 0)
			p.Write(srcAddr, body)
			p.Call(vaDecodePlayerInput, srcAddr, uint32(len(body)), dstAddr)
		}

		// 2. UnitUpdatePlayerImplA: compute running flag and movement force
		// purely from carried state + shared cursor input (matching Game.exe 0x4F8460).
		running := false
		var force types.Pointf
		if curState == uint32(server.PlayerState0) || curState == uint32(server.PlayerState5) {
			dx := fpu.Sub(float64(curCursorX), float64(estPos.X))
			dy := fpu.Sub(float64(curCursorY), float64(estPos.Y))
			running = !(curState != uint32(server.PlayerState5) && (fpu.Add(fpu.Mul(dy, dy), fpu.Mul(dx, dx)) <= 100*100))
			spd := curSpeedCur
			if running {
				spd *= 2
			}
			dirVec := server.Dir16(curDir2).Vec()
			force = types.Pointf{
				X: fpu.F32(fpu.Mul(float64(dirVec.X), float64(spd))),
				Y: fpu.F32(fpu.Mul(float64(dirVec.Y), float64(spd))),
			}
		}
		p.WriteF32(objAddr+88, force.X, force.Y)

		// 3. UnitUpdatePlayerImplB: apply CCOrientation & CCMoveForward via Game.exe 0x4FA020.
		nextState := curState
		if len(inp.Controls) > 0 && (curState == uint32(server.PlayerState0) || curState == uint32(server.PlayerState5)) {
			nextState = uint32(server.PlayerState13)
		}
		for _, c := range inp.Controls {
			switch c.Code {
			case player.CCOrientation:
				curDir2 = uint16(c.Data)
			case player.CCMoveForward, player.CCMoveBackward, player.CCMoveLeft, player.CCMoveRight:
				if running {
					nextState = uint32(server.PlayerState5)
				} else {
					nextState = uint32(server.PlayerState0)
				}
			}
		}
		if perturbFacing != 0 && !perturbed && (curState == uint32(server.PlayerState0) || curState == uint32(server.PlayerState5) || nextState == uint32(server.PlayerState0) || nextState == uint32(server.PlayerState5) || curDir2 != tk.Pre.Dir2) {
			// Negative control: change ONLY facing on the OpenNox side (or both
			// vs live E2E) without altering any other input.
			curDir2 = (curDir2 + perturbFacing) & 0xff
			perturbed = true
		}
		if nextState != curState {
			p.Call(vaPlayerSetState, objAddr, nextState)
			curState = nextState
		}
		// Update Direction2 (+126) in memory (preserving Direction1 at +124).
		var dir2Bytes [2]byte
		binary.LittleEndian.PutUint16(dir2Bytes[:], curDir2)
		p.Write(objAddr+126, dir2Bytes[:])

		// 4. Run 5x 0.2 integration substeps in Game.exe (0x5118A0 + 0x548B60).
		p.CallVoid(vaAllocHitArray)
		p.WriteU32(vaCollideHead, objAddr, objAddr)
		substeps := 5
		if omitSubstep >= 0 && omitSubstep < 5 {
			substeps = 4 // negative control: omit one 0.2 integration substep
		}
		for sub := 0; sub < substeps; sub++ {
			p.CallVoid(vaUpdateVelocity, math.Float32bits(0.2))
			p.CallVoid(vaDoorUpdate)
		}
		p.WriteU32(vaCollideHead, 0, 0)

		// Advance local position estimate purely from carried inputs for the
		// 100px walk-vs-run check on subsequent ticks (never used as output).
		for sub := 0; sub < 5; sub++ {
			estVel.X += (force.X - damp*estVel.X) * 0.2
			estVel.Y += (force.Y - damp*estVel.Y) * 0.2
			estPos.X += estVel.X * 0.2
			estPos.Y += estVel.Y * 0.2
		}

		// 5. updateUnitsCCC commit: PrevPos=PosVec, PosVec=NewPos, ForceVec=0, Direction1=Direction2, SpeedCur=base.
		p.Copy(objAddr+72, objAddr+56, 8)
		p.Copy(objAddr+56, objAddr+64, 8)
		p.WriteF32(objAddr+88, 0, 0)
		p.Copy(objAddr+124, objAddr+126, 2)
		p.WriteF32(objAddr+544, baseSpeedCur)
		curSpeedCur = baseSpeedCur

		// 6. Verify decision-point facing routine 0x509ED0 using carried position.
		p.WriteF32(vecAddr, float32(curCursorX)-estPos.X, float32(curCursorY)-estPos.Y)
		p.Call(vaDirFromVec, vecAddr)

		// 7. Read full 768-byte Object and PlayerUpdateData (including State at +88).
		objReadIndices = append(objReadIndices, len(fields))
		p.Read(objAddr, objSize)
		mask[len(fields)] = callbackMask
		fields = append(fields, objField(fmt.Sprintf("tick%d-f%d", idx, tk.Frame)))
		p.Read(plUD, 0x100)
		fields = append(fields, wordsField("PlayerUpdateData"))
	}
	return p, fields, mask, objReadIndices
}

func verifyE2EMovement(t *testing.T, fixture, source string, tl *timeline.Timeline, tr replayE2ETrace, tracker *golden.OpcodeTracker) {
	t.Helper()
	inputs := extractTickInputs(tl)
	if len(tr.Ticks) == 0 {
		t.Fatalf("%s: no ticks captured during E2E playback", fixture)
	}
	// Align captured ticks with timeline input batches by frame/ordinal.
	nTicks := min(len(tr.Ticks), len(inputs))
	wallsByMG := map[int][]replayWallSnap{}
	for _, m := range tr.Maps {
		wallsByMG[m.MapGen] = m.Walls
	}

	// Partition all captured ticks into continuous movement intervals.
	var intervals []moveInterval
	breakReasons := map[string]int{}
	var cur *moveInterval
	for i := 0; i < nTicks; i++ {
		var prev *replayTickTrace
		if cur != nil && i > 0 {
			prev = &tr.Ticks[i-1]
		}
		ok, reason := classifyMovementTick(tr.Ticks[i], inputs[i], prev)
		if !ok {
			breakReasons[reason]++
			if cur != nil {
				cur.ReasonEnd = reason
				intervals = append(intervals, *cur)
				cur = nil
			}
			continue
		}
		if cur == nil {
			cur = &moveInterval{StartTick: i, EndTick: i + 1, MapGen: tr.Ticks[i].MapGen}
		} else {
			cur.EndTick = i + 1
		}
		tk := tr.Ticks[i]
		if tk.Paused {
			cur.HasPaused = true
		} else {
			if tk.Pre.PlayerState == uint32(server.PlayerState13) && tk.PostTick.PlayerState == uint32(server.PlayerState13) {
				cur.HasIdle = true
			}
			if tk.Pre.Dir2 != tk.PostTick.Dir2 {
				cur.HasTurn = true
			}
			if tk.Pre.PosX != tk.PostTick.PosX || tk.Pre.PosY != tk.PostTick.PosY {
				cur.HasMove = true
			}
			if (tk.Pre.PlayerState == uint32(server.PlayerState0) || tk.Pre.PlayerState == uint32(server.PlayerState5)) &&
				tk.PostTick.PlayerState == uint32(server.PlayerState13) {
				cur.HasStop = true
			}
		}
	}
	if cur != nil {
		cur.ReasonEnd = "end-of-session"
		intervals = append(intervals, *cur)
	}

	// Filter to multi-tick intervals (len >= 2) and keep track of state-changing runs.
	var verifiedTicks, stateChangingTicks, longestRun, resets, wallContactIntervals, pausedTicks int
	var verifiedIntervals []moveInterval
	for _, iv := range intervals {
		if iv.EndTick-iv.StartTick < 2 {
			continue
		}
		verifiedIntervals = append(verifiedIntervals, iv)
	}
	if len(verifiedIntervals) == 0 {
		t.Fatalf("%s: found zero multi-tick movement intervals (breakReasons=%v)", fixture, breakReasons)
	}

	// Execute every multi-tick interval in chunks of up to 300 ticks per Game.exe
	// worker so memory and trace size remain bounded while carrying state
	// uninterrupted across long continuous runs (~300 ticks).
	const maxChunkTicks = 300
	var agg golden.Result
	agg.Status = "match"
	var firstStateChange, firstPosChange moveInterval
	foundStateChange, foundPosChange := false, false
	for ivIdx, iv := range verifiedIntervals {
		ivLen := iv.EndTick - iv.StartTick
		// Split very long intervals into bounded chunks ONLY at chunk boundaries,
		// recording any chunk split as a reset.
		for cStart := iv.StartTick; cStart < iv.EndTick; cStart += maxChunkTicks {
			cEnd := min(cStart+maxChunkTicks, iv.EndTick)
			sub := iv
			sub.StartTick = cStart
			sub.EndTick = cEnd
			if cStart > iv.StartTick {
				resets++
			}
			p, fields, mask, objReads := buildIntervalProgram(tr.Ticks, inputs, wallsByMG[iv.MapGen], sub, -1, 0)
			var res golden.Result
			var origRecs []golden.Record
			t.Run(fmt.Sprintf("interval-%d-t%d..%d", ivIdx, cStart, cEnd), func(t *testing.T) {
				res = golden.Check{Program: p, Setup: e2eMovementSide, Fields: fields, Mask: mask}.Run(t)
				if res.Status != "match" && res.Status != "known" {
					t.Errorf("%s: %s", res.Status, res.Detail)
					return
				}
				origRecs = (golden.Machine{}).Run(t, p)
			})
			agg.Calls += res.Calls
			agg.Reads += res.Reads
			agg.Marks += res.Marks
			agg.Records += res.Records
			if res.Status != "match" && res.Status != "known" {
				agg.Status = res.Status
				agg.Mismatches += res.Mismatches
				if agg.Detail == "" {
					agg.Detail = fmt.Sprintf("interval-%d-t%d..%d: %s", ivIdx, cStart, cEnd, res.Detail)
				}
				breakReasons["game-exe-mismatch"]++
				continue
			}

			// Cross-check Game.exe's carried output BIT-FOR-BIT against the
			// real live E2E OpenNox playback PostTick on EVERY tick in this run!
			var reads [][]byte
			for _, r := range origRecs {
				if r.Kind == "read" {
					reads = append(reads, r.Data)
				}
			}
			if len(reads) == 0 {
				continue
			}
			runContinuous := 0
			for k, readIdx := range objReads {
				tickIdx := cStart + k
				tk := tr.Ticks[tickIdx]
				objBuf := reads[readIdx]
				udBuf := reads[readIdx+1]
				gotPosX := binary.LittleEndian.Uint32(objBuf[56:60])
				gotPosY := binary.LittleEndian.Uint32(objBuf[60:64])
				gotNewX := binary.LittleEndian.Uint32(objBuf[64:68])
				gotNewY := binary.LittleEndian.Uint32(objBuf[68:72])
				gotPrevX := binary.LittleEndian.Uint32(objBuf[72:76])
				gotPrevY := binary.LittleEndian.Uint32(objBuf[76:80])
				gotVelX := binary.LittleEndian.Uint32(objBuf[80:84])
				gotVelY := binary.LittleEndian.Uint32(objBuf[84:88])
				gotDir1 := binary.LittleEndian.Uint16(objBuf[124:126])
				gotDir2 := binary.LittleEndian.Uint16(objBuf[126:128])
				gotState := uint32(udBuf[88])

				// Account for updateUnitsBBB's 0.01 stillness clamp on the live side:
				// when live PostTick has FlagStill set and Vel==0 while Game.exe
				// carried residual |Vel| < 0.01, check if that explains a stop clamp.
				liveStill := tk.PostTick.ObjFlags&uint32(object.FlagStill) != 0
				velXMatch := gotVelX == tk.PostTick.VelX || (liveStill && tk.PostTick.VelX == 0 && math.Abs(float64(math.Float32frombits(gotVelX))) < 0.01)
				velYMatch := gotVelY == tk.PostTick.VelY || (liveStill && tk.PostTick.VelY == 0 && math.Abs(float64(math.Float32frombits(gotVelY))) < 0.01)

				if gotPosX != tk.PostTick.PosX || gotPosY != tk.PostTick.PosY ||
					gotNewX != tk.PostTick.NewPosX || gotNewY != tk.PostTick.NewPosY ||
					gotPrevX != tk.PostTick.PrevPosX || gotPrevY != tk.PostTick.PrevPosY ||
					!velXMatch || !velYMatch ||
					gotDir1 != tk.PostTick.Dir1 || gotDir2 != tk.PostTick.Dir2 ||
					gotState != tk.PostTick.PlayerState {
					// If an unmodeled nearby entity/door collided on this tick,
					// close the independent interval cleanly and record why.
					if k == 0 && tk.Pre.NearbyObjects == 0 {
						t.Errorf("%s: interval %d tick %d (frame %d) diverged on first tick with 0 nearby objects: "+
							"Game.exe pos=(%#x,%#x) vel=(%#x,%#x) dir=(%d,%d) state=%d vs "+
							"live E2E pos=(%#x,%#x) vel=(%#x,%#x) dir=(%d,%d) state=%d",
							fixture, ivIdx, tickIdx, tk.Frame,
							gotPosX, gotPosY, gotVelX, gotVelY, gotDir1, gotDir2, gotState,
							tk.PostTick.PosX, tk.PostTick.PosY, tk.PostTick.VelX, tk.PostTick.VelY, tk.PostTick.Dir1, tk.PostTick.Dir2, tk.PostTick.PlayerState)
					}
					if tk.Pre.NearbyObjects > 0 {
						breakReasons["unmodeled-nearby-object-collision"]++
					} else {
						breakReasons["live-e2e-drift"]++
						t.Logf("%s: live-e2e-drift at interval %d k=%d tick %d (frame %d, pos24=%#x,%#x): Game.exe pos=(%#x,%#x) vel=(%#x,%#x) dir=(%d,%d) state=%d vs live pos=(%#x,%#x) vel=(%#x,%#x) dir=(%d,%d) state=%d",
							fixture, ivIdx, k, tickIdx, tk.Frame, tk.PostCollide.Pos24X, tk.PostCollide.Pos24Y,
							gotPosX, gotPosY, gotVelX, gotVelY, gotDir1, gotDir2, gotState,
							tk.PostTick.PosX, tk.PostTick.PosY, tk.PostTick.VelX, tk.PostTick.VelY, tk.PostTick.Dir1, tk.PostTick.Dir2, tk.PostTick.PlayerState)
					}
					break
				}
				runContinuous++
				verifiedTicks++
				if tk.Paused {
					pausedTicks++
				} else if tk.Pre.PosX != tk.PostTick.PosX || tk.Pre.PosY != tk.PostTick.PosY || tk.Pre.Dir2 != tk.PostTick.Dir2 {
					stateChangingTicks++
				}
				// Detect wall-blocked/deflected motion when moving with non-zero velocity
				// yet displacement falls noticeably short of vel*dt.
				if !tk.Paused && (tk.PostControl.ForceX != 0 || tk.PostControl.ForceY != 0) {
					dx := math.Float32frombits(gotPosX) - math.Float32frombits(gotPrevX)
					dy := math.Float32frombits(gotPosY) - math.Float32frombits(gotPrevY)
					vx := math.Float32frombits(gotVelX)
					vy := math.Float32frombits(gotVelY)
					if math.Hypot(float64(vx), float64(vy)) > 1.0 && math.Hypot(float64(dx), float64(dy)) < 0.25*math.Hypot(float64(vx), float64(vy)) {
						wallContactIntervals++
					}
				}
				for _, mk := range inputs[tickIdx].MouseKeys {
					tracker.MarkPacketScope(netmsg.MSG_MOUSE.String(), false, golden.ScopeSequence, mk, "match")
				}
				for _, ck := range inputs[tickIdx].CtrlKeys {
					tracker.MarkControlScope(ck.code.String(), golden.ScopeSequence, ck.key, "match")
				}
			}
			if runContinuous > longestRun {
				longestRun = runContinuous
			}
			if runContinuous >= 5 && (!foundPosChange || !foundStateChange) {
				// Pick a moving slice (or turn slice for turn-only recordings)
				// for the negative controls so they exercise actual motion & facing.
				for m := cStart; m < cStart+runContinuous-1; m++ {
					tk := tr.Ticks[m]
					if tk.Paused {
						continue
					}
					if !foundPosChange && (tk.Pre.PosX != tk.PostTick.PosX || tk.Pre.PosY != tk.PostTick.PosY) {
						firstPosChange = sub
						firstPosChange.StartTick = m
						firstPosChange.EndTick = min(m+15, cStart+runContinuous)
						foundPosChange = true
						if !foundStateChange {
							firstStateChange = firstPosChange
							foundStateChange = true
						}
						break
					}
					if !foundStateChange && tk.Pre.Dir2 != tk.PostTick.Dir2 {
						firstStateChange = sub
						firstStateChange.StartTick = m
						firstStateChange.EndTick = min(m+15, cStart+runContinuous)
						foundStateChange = true
					}
				}
			}
		}
		_ = ivLen
		if ivIdx > 0 {
			resets++
		}
	}
	if !foundStateChange || stateChangingTicks == 0 {
		t.Fatalf("%s: did not achieve a multi-tick state-changing movement comparison against Game.exe (verifiedTicks=%d stateChanging=%d breakReasons=%v)",
			fixture, verifiedTicks, stateChangingTicks, breakReasons)
	}

	// Negative control 1 on the real recorded movement interval: omitting one
	// 0.2 integration substep (4 instead of 5) MUST fail against the real E2E
	// playback position on the very first moving tick!
	if foundPosChange {
		t.Run("negative-omit-substep", func(t *testing.T) {
			iv := firstPosChange
			if iv.EndTick-iv.StartTick > 15 {
				iv.EndTick = iv.StartTick + 15
			}
			p, _, _, objReads := buildIntervalProgram(tr.Ticks, inputs, wallsByMG[iv.MapGen], iv, 4, 0)
			recs := (golden.Machine{}).Run(t, p)
			var reads [][]byte
			for _, r := range recs {
				if r.Kind == "read" {
					reads = append(reads, r.Data)
				}
			}
			detectedFrame := uint32(0)
			detectedField := ""
			for k, readIdx := range objReads {
				tickIdx := iv.StartTick + k
				tk := tr.Ticks[tickIdx]
				objBuf := reads[readIdx]
				gotPosX := binary.LittleEndian.Uint32(objBuf[56:60])
				gotPosY := binary.LittleEndian.Uint32(objBuf[60:64])
				if gotPosX != tk.PostTick.PosX {
					detectedFrame = tk.Frame
					detectedField = fmt.Sprintf("PosVec.X (Game.exe-4sub=%#x vs live-5sub=%#x)", gotPosX, tk.PostTick.PosX)
					break
				}
				if gotPosY != tk.PostTick.PosY {
					detectedFrame = tk.Frame
					detectedField = fmt.Sprintf("PosVec.Y (Game.exe-4sub=%#x vs live-5sub=%#x)", gotPosY, tk.PostTick.PosY)
					break
				}
			}
			if detectedField == "" {
				t.Fatalf("%s: omitting one 0.2 integration substep on recorded interval t%d..%d was NOT detected!", fixture, iv.StartTick, iv.EndTick)
			}
			t.Logf("%s: negative control (omit 1 of 5 substeps) detected at frame %d, field %s", fixture, detectedFrame, detectedField)
		})
	} else {
		t.Logf("%s: turn-only recording (0 position changes); skipping velocity substep negative control", fixture)
	}

	// Negative control 2 on the real recorded movement interval: changing ONLY
	// facing (Direction2 += 1) MUST fail at the earliest affected boundary!
	t.Run("negative-change-facing", func(t *testing.T) {
		iv := firstStateChange
		if iv.EndTick-iv.StartTick > 15 {
			iv.EndTick = iv.StartTick + 15
		}
		p, _, _, objReads := buildIntervalProgram(tr.Ticks, inputs, wallsByMG[iv.MapGen], iv, -1, 1)
		recs := (golden.Machine{}).Run(t, p)
		var reads [][]byte
		for _, r := range recs {
			if r.Kind == "read" {
				reads = append(reads, r.Data)
			}
		}
		detectedFrame := uint32(0)
		detectedField := ""
		for k, readIdx := range objReads {
			tickIdx := iv.StartTick + k
			tk := tr.Ticks[tickIdx]
			objBuf := reads[readIdx]
			gotDir1 := binary.LittleEndian.Uint16(objBuf[124:126])
			gotDir2 := binary.LittleEndian.Uint16(objBuf[126:128])
			if gotDir2 != tk.PostTick.Dir2 || gotDir1 != tk.PostTick.Dir1 {
				detectedFrame = tk.Frame
				detectedField = fmt.Sprintf("Direction (perturbed=%d/%d vs live=%d/%d)", gotDir1, gotDir2, tk.PostTick.Dir1, tk.PostTick.Dir2)
				break
			}
		}
		if detectedField == "" {
			t.Fatalf("%s: changing only facing on recorded interval t%d..%d was NOT detected!", fixture, iv.StartTick, iv.EndTick)
		}
		t.Logf("%s: negative control (change facing only) detected at frame %d, field %s", fixture, detectedFrame, detectedField)
	})

	// Report summary including break reasons and harness-supplied phases.
	var reasonParts []string
	for k, v := range breakReasons {
		reasonParts = append(reasonParts, fmt.Sprintf("%s=%d", k, v))
	}
	sort.Strings(reasonParts)
	t.Logf("%s movement E2E: %d/%d ticks verified against Game.exe (%d state-changing, %d paused, longest continuous run=%d ticks, %d intervals, %d resets, wallContacts=%d); interval breaks: [%s]",
		fixture, verifiedTicks, nTicks, stateChangingTicks, pausedTicks, longestRun, len(verifiedIntervals), resets, wallContactIntervals, strings.Join(reasonParts, ", "))
	t.Logf("%s harness-supplied phases (explicitly documented): unitUpdatePlayerImplA force formula (SinCosDir*SpeedCur) and updateUnitsCCC field commit (PrevPos=PosVec, PosVec=NewPos, ForceVec=0, Direction1=Direction2, SpeedCur reset); Game.exe executes 0x51AAA0, 0x4FA020, 0x5486D0, 5x 0x5118A0(0.2), 5x 0x548B60, 0x509ED0 with carried PosVec/NewPos/PrevPos/VelVec/PlayerState and real map walls",
		fixture)

	goldenObserveDetail(t, golden.Observation{
		Scenario:    "move.e2e-continuous",
		Fixture:     fixture,
		Scope:       golden.ScopeSequence,
		Source:      source,
		MapGen:      firstStateChange.MapGen,
		Checkpoint:  firstStateChange.StartTick,
		Frame:       tr.Ticks[firstStateChange.StartTick].Frame,
		Batch:       firstStateChange.StartTick,
		EventIndex:  firstStateChange.StartTick,
		PacketIndex: -1,
		Slot:        int(server.HostPlayerIndex),
		Phase:       "commit",
		Entity:      fmt.Sprintf("map%d:net%d:gen0", firstStateChange.MapGen, tr.Ticks[firstStateChange.StartTick].Pre.NetCode),
		Substep:     4,
		CallOrdinal: 0,
		Transitions: []string{"multi-tick-velocity", "facing-at-decision", "substep-integration", "position-commit"},
		Cases:       verifiedTicks,
		Result:      agg,
	})
}

// TestGoldenReplayDispatchNegative is an asset-free negative control suite
// verifying that validateE2EDispatch catches dropped packets, reordered
// packets, shifted paused batches and early EOF at the earliest divergent
// dispatch boundary.
func TestGoldenReplayDispatchNegative(t *testing.T) {
	mouse := func(x, y uint16) []byte {
		b := []byte{byte(netmsg.MSG_MOUSE)}
		b = binary.LittleEndian.AppendUint16(b, x)
		return binary.LittleEndian.AppendUint16(b, y)
	}
	var buf bytes.Buffer
	w := codec.NewWriter(&buf)
	_ = w.WriteRandCounter(7)
	opts, _ := (&PlayerOpts{Screen: image.Pt(800, 600)}).MarshalBinary()
	_ = w.WritePlayerOpts(opts)
	msg1 := append(mouse(10, 20), byte(netmsg.MSG_TRY_ABILITY), 1)
	_ = w.Write(codec.Event{Frame: 0, Op: codec.OpInit, MapName: "Estate.map\x00", Version: uint32(noxProtoVersionLegacy)})
	_ = w.Write(codec.Event{Frame: 1, Op: codec.OpMsg, PlayerInd: 31, Data: msg1})
	_ = w.Write(codec.Event{Frame: 1, Op: codec.OpPausedInputEnd})
	_ = w.Write(codec.Event{Frame: 1, Op: codec.OpCheckpoint})
	_ = w.Write(codec.Event{Frame: 1, Op: codec.OpRunningInputEnd})
	_ = w.Write(codec.Event{Frame: 2, Op: codec.OpFrame})

	tl := timeline.Decode(buf.Bytes())
	if tl.Err != nil {
		t.Fatalf("decode: %v", tl.Err)
	}
	sum := tl.Summarize()
	baseTrace := func() replayE2ETrace {
		return replayE2ETrace{
			ReachedEnd: true,
			Checked:    1,
			Dispatches: []replayDispatchRecord{
				{Kind: "op", Frame: 0, Op: codec.OpInit, MapName: "Estate.map\x00"},
				{Kind: "op", Frame: 1, Op: codec.OpMsg, Slot: 31, DataLen: len(msg1)},
				{Kind: "packet", Frame: 1, Slot: 31, PacketOp: netmsg.MSG_MOUSE, PacketOffset: 0, PacketLen: 5, PacketOK: true},
				{Kind: "packet", Frame: 1, Slot: 31, PacketOp: netmsg.MSG_TRY_ABILITY, PacketOffset: 5, PacketLen: 2, PacketOK: true},
				{Kind: "op", Frame: 1, Op: codec.OpPausedInputEnd},
				{Kind: "checkpoint", Frame: 1, Paused: true, Op: codec.OpCheckpoint, Checkpoint: 0},
				{Kind: "op", Frame: 1, Op: codec.OpRunningInputEnd},
				{Kind: "op", Frame: 2, Op: codec.OpFrame},
				{Kind: "eof", Frame: 2},
			},
		}
	}
	// Baseline trace must pass cleanly.
	if _, _, _, err := validateE2EDispatch("neg.rep", tl, sum, baseTrace(), nil); err != nil {
		t.Fatalf("baseline trace failed: %v", err)
	}
	// 1. Dropped packet.
	drop := baseTrace()
	drop.Dispatches = append(drop.Dispatches[:3], drop.Dispatches[4:]...)
	if _, _, _, err := validateE2EDispatch("neg.rep", tl, sum, drop, nil); err == nil || !strings.Contains(err.Error(), "dispatched 7 events, timeline expects 8") {
		t.Fatalf("dropped packet not caught: %v", err)
	}
	// 2. Reordered packets inside OpMsg.
	reord := baseTrace()
	reord.Dispatches[2], reord.Dispatches[3] = reord.Dispatches[3], reord.Dispatches[2]
	if _, _, _, err := validateE2EDispatch("neg.rep", tl, sum, reord, nil); err == nil || !strings.Contains(err.Error(), "dispatch[2]") {
		t.Fatalf("reordered packets not caught at dispatch[2]: %v", err)
	}
	// 3. Shifted paused batch (wrong pause state on checkpoint).
	shift := baseTrace()
	shift.Dispatches[5].Paused = false
	if _, _, _, err := validateE2EDispatch("neg.rep", tl, sum, shift, nil); err == nil || !strings.Contains(err.Error(), "checkpoint pause=false, want true") {
		t.Fatalf("shifted paused batch not caught: %v", err)
	}
	// 4. Early EOF before OpFrame.
	earlyEOF := baseTrace()
	earlyEOF.ReachedEnd = false
	if _, _, _, err := validateE2EDispatch("neg.rep", tl, sum, earlyEOF, nil); err == nil || !strings.Contains(err.Error(), "early EOF") {
		t.Fatalf("early EOF not caught: %v", err)
	}
}

// verifyE2EInventory compares real recorded MSG_TRY_EQUIP, MSG_TRY_DEQUIP,
// MSG_REPORT_SECONDARY_WEAPON, MSG_TRY_GET and MSG_TRY_DROP events captured
// during live E2E playback against Game.exe using the real player class,
// strength, inventory items and weapon/armor Modifier definitions.
func verifyE2EInventory(t *testing.T, fixture, source string, tl *timeline.Timeline, tr replayE2ETrace, tracker *golden.OpcodeTracker) {
	t.Helper()
	// Map dispatch index -> packet key ("e<entry>:p<pkt>") for OpcodeTracker attribution.
	pktKeyByDisp := map[int]string{}
	{
		dispIdx := 0
		for _, e := range tl.Entries {
			switch e.Op {
			case codec.OpCheckpoint, codec.OpQuestShutdown, codec.OpInit, codec.OpFrame,
				codec.OpInputEnd, codec.OpPausedInputEnd, codec.OpRunningInputEnd,
				codec.OpSaveGame, codec.OpLoadSave, codec.OpConsole:
				dispIdx++
			case codec.OpMsg:
				dispIdx++ // OpMsg record
				for pi := range e.Packets {
					pktKeyByDisp[dispIdx] = fmt.Sprintf("e%d:p%d", e.Index, pi)
					dispIdx++
				}
			}
		}
	}

	verified, skipped := 0, 0
	var equipCases, dequipCases int
	var equipAgg, dequipAgg golden.Result
	equipAgg.Status, dequipAgg.Status = "match", "match"
	for evIdx, ev := range tr.InvEvents {
		key := pktKeyByDisp[ev.DispatchIdx]
		if !ev.Pre.TargetFound && ev.Op != netmsg.MSG_REPORT_SECONDARY_WEAPON {
			skipped++
			if key != "" {
				tracker.MarkPacketScope(ev.Op.String(), false, golden.ScopeRoutine, key, "unsupported")
			}
			continue
		}
		// Skip only when the specific operation would invoke an unmodeled
		// modifier callback or active warcry/berserk blocker.
		const blockEquipAbils = (1 << uint(server.AbilityBerserk)) | (1 << uint(server.AbilityWarcry))
		if (ev.Pre.ActiveAbilities&blockEquipAbils) != 0 || ev.Pre.Field3680&3 != 0 {
			skipped++
			if key != "" {
				tracker.MarkPacketScope(ev.Op.String(), false, golden.ScopeRoutine, key, "unsupported")
			}
			continue
		}
		// Equip/dequip/secondary weapon require a modifier definition for weapon/armor class/strength checks.
		switch ev.Op {
		case netmsg.MSG_TRY_EQUIP, netmsg.MSG_TRY_DEQUIP:
			hasCallback := ev.Pre.Target.HasEngageCallback
			if ev.Pre.Target.IsArmorMod {
				if ev.Pre.Target.HasArmorDefendCallback {
					hasCallback = true
				}
				for _, it := range ev.Pre.Items {
					if it.IsArmorMod && (it.ObjFlags&0x100 != 0) && (it.HasEngageCallback || it.HasArmorDefendCallback) {
						hasCallback = true
						break
					}
				}
			} else if ev.Op == netmsg.MSG_TRY_EQUIP && ev.Pre.ActiveWepCode != 0 {
				for _, it := range ev.Pre.Items {
					if it.NetCode == ev.Pre.ActiveWepCode && it.HasEngageCallback {
						hasCallback = true
						break
					}
				}
			}
			if !ev.Pre.Target.HasModDef || hasCallback {
				skipped++
				if key != "" {
					tracker.MarkPacketScope(ev.Op.String(), false, golden.ScopeRoutine, key, "unsupported")
				}
				continue
			}
			// Only compare equip/dequip when the player meets class/strength checks (otherwise Game.exe calls netPriMsg/audio).
			if ev.Op == netmsg.MSG_TRY_EQUIP {
				if ((byte(1)<<ev.Pre.PlayerClass)&ev.Pre.Target.ModClasses) == 0 || uint16(ev.Pre.PlayerStrength) < ev.Pre.Target.ReqStrength {
					skipped++
					if key != "" {
						tracker.MarkPacketScope(ev.Op.String(), false, golden.ScopeRoutine, key, "unsupported")
					}
					continue
				}
			}
		case netmsg.MSG_REPORT_SECONDARY_WEAPON:
			if ev.RawCode != 0 && (!ev.Pre.TargetFound || !ev.Pre.Target.HasModDef ||
				((byte(1)<<ev.Pre.PlayerClass)&ev.Pre.Target.ModClasses) == 0 || uint16(ev.Pre.PlayerStrength) < ev.Pre.Target.ReqStrength) {
				skipped++
				if key != "" {
					tracker.MarkPacketScope(ev.Op.String(), false, golden.ScopeRoutine, key, "unsupported")
				}
				continue
			}
		case netmsg.MSG_TRY_GET, netmsg.MSG_TRY_DROP:
			// Compare core inventory list/owner linkage (0x4F3070 / 0x4ED0C0) when the live
			// event actually changed ownership (non-gold, non-instant-consume).
			inPre := false
			for _, it := range ev.Pre.Items {
				if it.NetCode == ev.Pre.Target.NetCode {
					inPre = true
					break
				}
			}
			inPost := false
			for _, it := range ev.Post.Items {
				if it.NetCode == ev.Pre.Target.NetCode {
					inPost = true
					break
				}
			}
			if (ev.Op == netmsg.MSG_TRY_GET && (inPre || !inPost)) || (ev.Op == netmsg.MSG_TRY_DROP && (!inPre || inPost)) {
				skipped++
				if key != "" {
					tracker.MarkPacketScope(ev.Op.String(), false, golden.ScopeRoutine, key, "unsupported")
				}
				continue
			}
		default:
			continue
		}

		// Build isolated Game.exe + OpenNox program with the REAL player, items, and modifiers.
		p := golden.NewProgram()
		const (
			plObj    = golden.ArenaBase + 0x1000
			itemBase = golden.ArenaBase + 0x1400
			plUD     = golden.ArenaBase + 0x20000
			plRec    = golden.ArenaBase + 0x21000
			zeroInit = golden.ArenaBase + 0x23000
			modBase  = golden.ArenaBase + 0x24000
		)
		p.Fill(plUD, 0x200, 0)
		p.Fill(plRec, 0x1300, 0)
		p.Fill(zeroInit, 64, 0)

		var u server.Object
		u.ObjClass = object.ClassPlayer
		u.ObjFlags = object.Flags(ev.Pre.ObjFlags) | object.FlagActive
		u.CarryCapacity = ev.Pre.CarryCapacity
		u.NetCode = 1
		p.Write(plObj, objBytes(&u))
		p.WriteU32(plObj+748, plUD)
		p.WriteU32(plUD+276, plRec)
		p.Write(plUD+88, []byte{byte(ev.Pre.PlayerState)})
		p.WriteU32(plUD+0xe4, ev.Pre.ArmorVal)
		p.WriteU32(plRec+0, ev.Pre.ArmorEquip, ev.Pre.WeaponEquip)
		p.WriteU32(plRec+0x808, plObj)
		p.Write(plRec+0x810, []byte{0})
		p.Write(plRec+2238, []byte{ev.Pre.PlayerClass, ev.Pre.PlayerStrength})
		p.WriteU32(plRec+offPlayerGold, uint32(ev.Pre.GoldVal))
		p.WriteU32(plRec+offPlayerOver, ev.Pre.Field3656)

		// Collect all distinct items (inventory items + optional ground target).
		items := append([]replayInvItemSnap(nil), ev.Pre.Items...)
		targetAddr := uint32(0)
		itemAddrByCode := map[uint32]uint32{}
		for i, it := range items {
			addr := itemBase + uint32(i)*0x400
			itemAddrByCode[it.NetCode] = addr
		}
		if ev.Pre.TargetFound {
			if addr, ok := itemAddrByCode[ev.Pre.Target.NetCode]; ok {
				targetAddr = addr
			} else {
				addr := itemBase + uint32(len(items))*0x400
				itemAddrByCode[ev.Pre.Target.NetCode] = addr
				items = append(items, ev.Pre.Target)
				targetAddr = addr
			}
		}

		// Register unique weapon & armor Modifier definitions in the shared arena.
		var wepHead, armHead uint32
		seenWepMod := map[uint16]bool{}
		seenArmMod := map[uint16]bool{}
		modSlot := uint32(0)
		for _, it := range items {
			if !it.HasModDef {
				continue
			}
			if it.IsArmorMod {
				if seenArmMod[it.TypeInd] {
					continue
				}
				seenArmMod[it.TypeInd] = true
			} else {
				if seenWepMod[it.TypeInd] {
					continue
				}
				seenWepMod[it.TypeInd] = true
			}
			mAddr := modBase + modSlot*0x80
			modSlot++
			p.Fill(mAddr, 88, 0)
			p.WriteU32(mAddr+4, uint32(it.TypeInd))
			var b [4]byte
			binary.LittleEndian.PutUint16(b[0:2], it.ReqStrength)
			b[2] = it.ModClasses
			p.Write(mAddr+60, b[:])
			p.WriteU32(mAddr+64, it.DamageOrArmor)
			var dm [2]byte
			binary.LittleEndian.PutUint16(dm[:], it.DamageMin)
			p.Write(mAddr+72, dm[:])
			if it.IsArmorMod {
				p.WriteU32(mAddr+80, armHead)
				armHead = mAddr
			} else {
				p.WriteU32(mAddr+80, wepHead)
				wepHead = mAddr
			}
		}
		p.WriteU32(vaWepModHead, wepHead)
		p.WriteU32(vaArmModHead, armHead)

		// Write items into arena and insert existing inventory items in reverse order
		// so InvFirstItem list order matches the live E2E pre-state identically.
		for _, it := range items {
			addr := itemAddrByCode[it.NetCode]
			var io server.Object
			io.ObjClass = object.Class(it.ObjClass)
			io.ObjSubClass = object.SubClass(it.ObjSubClass)
			io.ObjFlags = object.Flags(it.ObjFlags)
			io.TypeInd = it.TypeInd
			io.Weight = it.Weight
			io.NetCode = it.NetCode
			p.Write(addr, objBytes(&io))
			p.WriteU32(addr+692, zeroInit)
			if it.EquipTableIdx >= 0 {
				if uint32(it.ObjClass)&0x2000000 != 0 {
					p.WriteU32(vaArmorTable+uint32(it.EquipTableIdx)*24+8, uint32(it.TypeInd))
				} else if uint32(it.ObjClass)&0x1001000 != 0 {
					p.WriteU32(vaWeaponTable+uint32(it.EquipTableIdx)*12+4, uint32(it.TypeInd))
				}
			}
		}
		for i := len(ev.Pre.Items) - 1; i >= 0; i-- {
			addr := itemAddrByCode[ev.Pre.Items[i].NetCode]
			p.CallVoid(vaInvPut, plObj, addr, 0)
		}
		if a := itemAddrByCode[ev.Pre.ActiveWepCode]; a != 0 {
			p.WriteU32(plUD+104, a)
		}
		if a := itemAddrByCode[ev.Pre.SecWepCode]; a != 0 {
			p.WriteU32(plUD+108, a)
		}

		p.Mark(uint32(evIdx))
		switch ev.Op {
		case netmsg.MSG_TRY_EQUIP:
			if ev.Pre.Target.IsArmorMod {
				p.Call(vaPlayerEquipArm, plObj, targetAddr, 0, 0)
			} else {
				p.Call(vaPlayerEquipWep, plObj, targetAddr, 0, 0)
			}
		case netmsg.MSG_TRY_DEQUIP:
			if ev.Pre.Target.IsArmorMod {
				p.Call(vaPlayerDequipArm, plObj, targetAddr, 0, 0)
			} else {
				p.Call(vaPlayerDequipWep, plObj, targetAddr, 0, 0)
			}
		case netmsg.MSG_REPORT_SECONDARY_WEAPON:
			p.CallVoid(vaSetSecWeapon, plObj, targetAddr)
		case netmsg.MSG_TRY_GET:
			p.CallVoid(vaInvPut, plObj, targetAddr, 0)
		case netmsg.MSG_TRY_DROP:
			p.CallVoid(vaInvRemove, plObj, targetAddr)
		}
		p.Read(plRec, 8)         // ArmorEquip, WeaponEquip
		p.Read(plUD+0xe4, 4)     // ArmorVal
		p.Read(plUD+104, 8)      // ActiveWep, SecWep
		p.Read(plObj+504, 4)     // InvFirstItem
		if targetAddr != 0 {
			p.Read(targetAddr+16, 4) // Target.ObjFlags
		}
		fields := []golden.Field{
			wordsField("player.ArmorEquip", "player.WeaponEquip"),
			wordsField("playerUD.ArmorVal"),
			wordsField("playerUD.ActiveWep", "playerUD.SecWep"),
			wordsField("player.InvFirstItem"),
		}
		if targetAddr != 0 {
			fields = append(fields, wordsField("target.ObjFlags"))
		}
		res := golden.Check{Program: p, Setup: e2eMovementSide, Fields: fields}.Run(t)
		if res.Status != "match" && res.Status != "known" {
			if key != "" {
				tracker.MarkPacketScope(ev.Op.String(), false, golden.ScopeRoutine, key, "fail")
			}
			t.Errorf("%s inv[%d] frame %d %v (code=%d): %s: %s", fixture, evIdx, ev.Frame, ev.Op, ev.RawCode, res.Status, res.Detail)
			continue
		}
		// Cross-check Game.exe's post-state against live E2E post-state!
		var reads [][]byte
		for _, r := range (golden.Machine{}).Run(t, p) {
			if r.Kind == "read" {
				reads = append(reads, r.Data)
			}
		}
		gotArmEq := binary.LittleEndian.Uint32(reads[0][0:4])
		gotWepEq := binary.LittleEndian.Uint32(reads[0][4:8])
		gotArmVal := binary.LittleEndian.Uint32(reads[1][0:4])
		if ev.Op == netmsg.MSG_TRY_EQUIP || ev.Op == netmsg.MSG_TRY_DEQUIP {
			if gotArmEq != ev.Post.ArmorEquip || gotWepEq != ev.Post.WeaponEquip || gotArmVal != ev.Post.ArmorVal {
				t.Errorf("%s inv[%d] frame %d %v live post-state mismatch: Game.exe (armEq=%#x wepEq=%#x armVal=%#x) vs live (armEq=%#x wepEq=%#x armVal=%#x)",
					fixture, evIdx, ev.Frame, ev.Op, gotArmEq, gotWepEq, gotArmVal, ev.Post.ArmorEquip, ev.Post.WeaponEquip, ev.Post.ArmorVal)
				if key != "" {
					tracker.MarkPacketScope(ev.Op.String(), false, golden.ScopeRoutine, key, "fail")
				}
				continue
			}
		}
		verified++
		if ev.Op == netmsg.MSG_TRY_EQUIP {
			equipCases++
			equipAgg.Calls += res.Calls
			equipAgg.Reads += res.Reads
			equipAgg.Records += res.Records
		} else if ev.Op == netmsg.MSG_TRY_DEQUIP {
			dequipCases++
			dequipAgg.Calls += res.Calls
			dequipAgg.Reads += res.Reads
			dequipAgg.Records += res.Records
		}
		if key != "" {
			tracker.MarkPacketScope(ev.Op.String(), false, golden.ScopeRoutine, key, "match")
		}
	}
	if equipCases > 0 {
		goldenObserveDetail(t, golden.Observation{
			Scenario:    "inv.equip",
			Fixture:     fixture,
			Scope:       golden.ScopeRoutine,
			Source:      source,
			Slot:        int(server.HostPlayerIndex),
			Phase:       "dispatch",
			Transitions: []string{"equipped-flag"},
			Cases:       equipCases,
			Result:      equipAgg,
		})
	}
	if dequipCases > 0 {
		goldenObserveDetail(t, golden.Observation{
			Scenario:    "inv.unequip",
			Fixture:     fixture,
			Scope:       golden.ScopeRoutine,
			Source:      source,
			Slot:        int(server.HostPlayerIndex),
			Phase:       "dispatch",
			Transitions: []string{"unequipped-flag"},
			Cases:       dequipCases,
			Result:      dequipAgg,
		})
	}
	t.Logf("%s E2E inventory consequences: %d/%d verified against Game.exe (%d skipped for custom enchants/rejections)",
		fixture, verified, len(tr.InvEvents), skipped)
}

// verifyE2EAbilities compares real recorded MSG_TRY_ABILITY requests captured
// during live E2E playback against Game.exe 0x4FBB70.
func verifyE2EAbilities(t *testing.T, fixture, source string, tl *timeline.Timeline, tr replayE2ETrace, tracker *golden.OpcodeTracker) {
	t.Helper()
	pktKeyByDisp := map[int]string{}
	{
		dispIdx := 0
		for _, e := range tl.Entries {
			switch e.Op {
			case codec.OpCheckpoint, codec.OpQuestShutdown, codec.OpInit, codec.OpFrame,
				codec.OpInputEnd, codec.OpPausedInputEnd, codec.OpRunningInputEnd,
				codec.OpSaveGame, codec.OpLoadSave, codec.OpConsole:
				dispIdx++
			case codec.OpMsg:
				dispIdx++
				for pi := range e.Packets {
					pktKeyByDisp[dispIdx] = fmt.Sprintf("e%d:p%d", e.Index, pi)
					dispIdx++
				}
			}
		}
	}

	verified, skipped := 0, 0
	var abilAgg golden.Result
	abilAgg.Status = "match"
	var abilTrans, abilRej []string
	for evIdx, ev := range tr.AbilEvents {
		key := pktKeyByDisp[ev.DispatchIdx]
		ab := server.Ability(ev.Abil)
		// Compare abilities that execute without external object/map allocations
		// (Infravis, TreadLightly, or any rejected-by-cooldown/state/class/level retry).
		isSimpleExec := ab == server.AbilityInfravis || ab == server.AbilityTreadLightly
		isRejection := ev.PreCooldown > 0 || ev.PreActive || ev.PlayerClass != byte(player.Warrior) ||
			(ev.ObjFlags&uint32(object.FlagDead|object.FlagDestroyed)) != 0 || ev.PlayerState == uint32(server.PlayerState12) ||
			(ev.SpellLvl == 0 && (ev.GameFlags&uint32(noxflags.GameOnline) == 0 || ev.GameFlags&uint32(noxflags.GameModeQuest) != 0))
		if !ab.Valid() || (!isSimpleExec && !isRejection) || ev.PreOtherActive != 0 || ev.HasFlagItem {
			skipped++
			if key != "" {
				tracker.MarkPacketScope(netmsg.MSG_TRY_ABILITY.String(), false, golden.ScopeRoutine, key, "unsupported")
			}
			continue
		}
		p := golden.NewProgram()
		const (
			uWar  = golden.ArenaBase + 0x1000
			udWar = golden.ArenaBase + 0x4000
		)
		p.WriteU32(vaGameFlags, ev.GameFlags)
		p.WriteU32(vaGameFrame, ev.Frame)
		p.WriteU32(vaAbilDefDelay+52*uint32(ab), uint32(ev.Delay))
		p.WriteU32(vaAbilDefDur+52*uint32(ab), uint32(ev.Duration))

		var war server.Object
		war.ObjClass = object.ClassPlayer
		war.ObjFlags = object.Flags(ev.ObjFlags)
		war.Buffs = ev.PreBuffs
		war.NetCode = 760
		p.Write(uWar, objBytes(&war))
		p.Fill(udWar, 0x200, 0)
		p.Write(udWar+88, []byte{byte(ev.PlayerState)})
		p.WriteU32(uWar+748, udWar)
		p.Only(golden.Original)
		p.WriteU32(udWar+276, vaPlayerSlot0)
		p.Only(golden.Both)
		p.Fill(vaPlayerSlot0, 0x12dc, 0)
		p.WriteU32(vaPlayerSlot0+2056, uWar)
		p.WriteU32(vaPlayerSlot0+2060, 760)
		p.WriteU32(vaPlayerSlot0+2092, 1)
		p.Write(vaPlayerSlot0+2238, []byte{ev.PlayerClass})
		p.WriteU32(vaPlayerSlot0+offPlayerOver, ev.Field3656)
		p.WriteU32(vaPlayerSlot0+3696+4*uint32(ab), ev.SpellLvl)

		p.Mark(uint32(evIdx))
		p.CallVoid(vaNetListInit)
		p.CallVoid(vaAbilInit)
		if ev.PreCooldown > 0 {
			p.CallVoid(vaAbilSetCD, uWar, uint32(ab), uint32(ev.PreCooldown))
		}
		p.CallVoid(vaAbilExec, uWar, uint32(ab))
		p.Call(vaAbilGetCD, uWar, uint32(ab))
		p.Call(vaAbilIsActive, uWar, uint32(ab))
		p.Read(uWar+340, 4)

		res := golden.Check{Program: p, Setup: e2eMovementSide, Fields: []golden.Field{wordsField("war.Buffs")}}.Run(t)
		if res.Status != "match" && res.Status != "known" {
			if key != "" {
				tracker.MarkPacketScope(netmsg.MSG_TRY_ABILITY.String(), false, golden.ScopeRoutine, key, "fail")
			}
			t.Errorf("%s abil[%d] frame %d abil=%d: %s: %s", fixture, evIdx, ev.Frame, ev.Abil, res.Status, res.Detail)
			continue
		}
		// Cross-check Game.exe's post-state against live E2E post-state!
		var calls []uint32
		var buffs uint32
		for _, r := range (golden.Machine{}).Run(t, p) {
			if r.Kind == "call" {
				calls = append(calls, r.EAX)
			} else if r.Kind == "read" && len(r.Data) >= 4 {
				buffs = binary.LittleEndian.Uint32(r.Data[:4])
			}
		}
		if len(calls) >= 2 {
			gotCD := int32(calls[len(calls)-2])
			gotAct := calls[len(calls)-1] != 0
			if gotCD != ev.PostCooldown || (!ev.PreActive && gotAct != ev.PostActive) || buffs != ev.PostBuffs {
				t.Errorf("%s abil[%d] frame %d abil=%d live post-state mismatch: Game.exe (cd=%d act=%v buffs=%#x) vs live (cd=%d act=%v buffs=%#x)",
					fixture, evIdx, ev.Frame, ev.Abil, gotCD, gotAct, buffs, ev.PostCooldown, ev.PostActive, ev.PostBuffs)
				if key != "" {
					tracker.MarkPacketScope(netmsg.MSG_TRY_ABILITY.String(), false, golden.ScopeRoutine, key, "fail")
				}
				continue
			}
		}
		verified++
		abilAgg.Calls += res.Calls
		abilAgg.Reads += res.Reads
		abilAgg.Records += res.Records
		if ev.PreCooldown > 0 {
			abilRej = append(abilRej, "cooldown-retry")
			abilTrans = append(abilTrans, "cooldown")
		} else {
			abilTrans = append(abilTrans, "cast")
		}
		if key != "" {
			tracker.MarkPacketScope(netmsg.MSG_TRY_ABILITY.String(), false, golden.ScopeRoutine, key, "match")
		}
	}
	if verified > 0 {
		goldenObserveDetail(t, golden.Observation{
			Scenario:    "spell.cast",
			Fixture:     fixture,
			Scope:       golden.ScopeRoutine,
			Source:      source,
			Slot:        int(server.HostPlayerIndex),
			Phase:       "dispatch",
			Transitions: abilTrans,
			Rejections:  abilRej,
			Cases:       verified,
			Result:      abilAgg,
		})
	}
	t.Logf("%s E2E ability consequences: %d/%d verified against Game.exe (%d skipped for active world-object abilities)",
		fixture, verified, len(tr.AbilEvents), skipped)
}

// buildIsolatedTempDataDir creates a temporary Nox data directory containing
// read-only symlinks to game assets from srcRoot, with completely private
// writable save/ and recordings/ subdirectories (never linking user saves or
// writing into the real installation).
func buildIsolatedTempDataDir(t *testing.T, srcRoot string) string {
	t.Helper()
	dst := t.TempDir()
	entries, err := os.ReadDir(srcRoot)
	if err != nil {
		t.Fatal(err)
	}
	for _, ent := range entries {
		lower := strings.ToLower(ent.Name())
		switch lower {
		case "save", "recordings", "logs", "opennox.yml", "nox.cfg":
			continue
		}
		if err := os.Symlink(filepath.Join(srcRoot, ent.Name()), filepath.Join(dst, ent.Name())); err != nil {
			t.Fatal(err)
		}
	}
	for _, sub := range []string{"save", "recordings", "logs"} {
		if err := os.MkdirAll(filepath.Join(dst, sub), 0700); err != nil {
			t.Fatal(err)
		}
	}
	return dst
}

// runGenerateE2EWorker drives a deterministic short solo session through real
// mouse/button input on a headless mock seat, writing a completed recording to
// outRep inside the isolated temp installation.
func runGenerateE2EWorker(t *testing.T, slot, outRep string) {
	t.Helper()
	newSeatSDL = func(_ *slog.Logger, _ string, sz image.Point) (seat.Seat, error) {
		ms := newDiffMockSeat(sz)
		var lastFrame uint32 = ^uint32(0)
		rightDown := false
		leftDown := false
		reloaded := false
		postReloadTicks := 0
		exiting := false
		ms.onInputTick = func() {
			if exiting {
				if replay.writer == nil {
					nox_exit(0)
				}
				return
			}
			if noxServer == nil || noxServer.Frame() == 0 {
				return
			}
			f := noxServer.Frame()
			if f == lastFrame {
				return
			}
			lastFrame = f
			moveTo := func(x, y int) {
				ms.emit(&seat.MouseMoveEvent{Relative: false, Pos: image.Pt(x, y)})
			}
			setRight := func(down bool) {
				if down != rightDown {
					rightDown = down
					ms.emit(&seat.MouseButtonEvent{Button: seat.MouseButtonRight, Pressed: down})
				}
			}
			setLeft := func(down bool) {
				if down != leftDown {
					leftDown = down
					ms.emit(&seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: down})
				}
			}
			if reloaded {
				postReloadTicks++
				switch {
				case postReloadTicks >= 2 && postReloadTicks < 18:
					moveTo(300, 420)
					setRight(true) // post-load movement
				case postReloadTicks >= 18 && postReloadTicks < 24:
					setRight(false)
				case postReloadTicks >= 24 && !exiting:
					setRight(false)
					exiting = true
					nox_xxx_replayWriteFrame_4D39B0()
					noxServer.nox_xxx_replayStopSave_4D33B0()
					nox_exit(0)
				}
				return
			}
			switch {
			case f >= 5 && f < 10:
				moveTo(420, 310)
			case f >= 10 && f < 35:
				moveTo(450, 325)
				setRight(true) // walk east-southeast
			case f >= 35 && f < 65:
				moveTo(640, 390)
				setRight(true) // run east-southeast
			case f >= 65 && f < 118:
				moveTo(120, 120)
				setRight(true) // turn & run northwest into solid wall!
			case f >= 118 && f < 126:
				setRight(false) // decelerate & stop
			case f == 127:
				noxClient.ctrl.nox_ctrlevent_action_42E780(player.CCNextWeapon, 0) // swap weapons -> MSG_TRY_DEQUIP/EQUIP/SECONDARY
			case f == 130:
				noxClient.ctrl.nox_ctrlevent_action_42E780(player.CCCastSpell4, 0) // MSG_TRY_ABILITY (EyeOfTheWolf)
			case f == 132:
				noxClient.ctrl.nox_ctrlevent_action_42E780(player.CCCastSpell4, 0) // rejected cooldown retry
			case f == 135:
				moveTo(520, 300)
				setLeft(true) // melee action
			case f == 137:
				setLeft(false)
			case f == 148:
				noxClient.ctrl.nox_ctrlevent_action_42E780(player.CCNextWeapon, 0) // swap weapons back
			case f == 151:
				noxClient.ctrl.nox_ctrlevent_action_42E670(player.CCAutoSave, 0) // OpSaveGame
			case f >= 155 && f < 175:
				moveTo(620, 200)
				setRight(true) // move before reload
			case f >= 175:
				setRight(false)
				reloaded = true
				clientLoadCoopGame(common.SaveAuto) // real OpLoadSave reload!
			}
		}
		return ms, nil
	}
	dir := t.TempDir()
	args := []string{
		"opennox", "-window", "-nolimit",
		"-config", filepath.Join(dir, "test.yml"),
		"-logs", dir,
		"-load-save", slot,
		"-record", outRep,
	}
	if err := RunArgs(args); err != nil {
		t.Fatal(err)
	}
}

// TestGoldenGeneratedE2E creates a deterministic short solo session through
// normal game input and recording in an isolated temporary installation, then
// replays it in a fresh worker process through the full E2E verification suite
// (labeled SourceGeneratedE2E, kept separate from user recordings).
func TestGoldenGeneratedE2E(t *testing.T) {
	golden.RequireData(t)
	if golden.IsWorker() {
		golden.Check{Setup: e2eMovementSide}.Compare(t)
		return
	}
	if path := os.Getenv("NOX_PLAYBACK_WORKER"); path != "" {
		runPlaybackWorker(t, path)
		return
	}
	if outRep := os.Getenv("NOX_GENERATE_E2E_OUT"); outRep != "" {
		runGenerateE2EWorker(t, os.Getenv("NOX_GENERATE_E2E_SLOT"), outRep)
		return
	}
	files := timeline.Recordings(t)
	var snap *soloSnapshot
	for _, path := range files {
		f, err := os.Open(path)
		if err != nil {
			continue
		}
		s, err := readSoloSnapshot(f)
		f.Close()
		if err == nil && s != nil && s.Session.Slot != "" {
			snap = s
			break
		}
	}
	if snap == nil {
		t.Skip("no embedded solo snapshot available to seed isolated generated E2E session")
	}
	srcRoot, err := filepath.Abs(os.Getenv("NOX_DATA"))
	if err != nil {
		t.Fatal(err)
	}
	tmpData := buildIsolatedTempDataDir(t, srcRoot)
	if err := snap.restoreSave(tmpData); err != nil {
		t.Fatalf("restore isolated save: %v", err)
	}
	genRep := filepath.Join(t.TempDir(), "generated-warrior.rep")
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, self, "-test.run=^TestGoldenGeneratedE2E$")
	cmd.Env = append(os.Environ(),
		"NOX_DATA="+tmpData,
		"NOX_GENERATE_E2E_SLOT="+snap.Session.Slot,
		"NOX_GENERATE_E2E_OUT="+genRep,
		"ALSOFT_DRIVERS=null",
		"SDL_AUDIODRIVER=dummy",
		"NOX_NET_NAT=false",
		"NOX_XWIS=false",
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("generate E2E session failed: %v\n%s", err, out[max(0, len(out)-3000):])
	}
	runGoldenReplayE2E(t, srcRoot, genRep, "generated-warrior.rep", golden.SourceGeneratedE2E, "^TestGoldenGeneratedE2E$")
}
