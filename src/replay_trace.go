package opennox

import (
	"encoding/gob"
	"math"
	"os"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
	"github.com/opennox/libs/wall"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	replaycodec "github.com/opennox/opennox/v1/internal/replay"
	"github.com/opennox/opennox/v1/server"
)

// replayTrace is nil during normal gameplay and non-traced tests, keeping
// passive E2E capture completely inactive outside instrumented test workers.
var replayTrace *replayTraceRecorder

// replayDispatchRecord logs one replay operation, packet dispatch, checkpoint
// or EOF observed inside the real OpenNox playback worker.
type replayDispatchRecord struct {
	Kind         string // "op", "packet", "checkpoint", "quest-shutdown", "eof"
	Frame        uint32
	Paused       bool
	PhaseA1      bool
	Op           replaycodec.Op
	Slot         byte
	MapName      string
	DataLen      int
	PacketOp     netmsg.Op
	PacketOffset int
	PacketLen    int
	PacketOK     bool
	Checkpoint   int
	Digest       [32]byte
	RNG          int
}

// playerTickSnap captures fixed-width player state at one simulation boundary
// using exact integer and float32 bit representations (no pointers).
type playerTickSnap struct {
	Valid           bool
	RNG             uint32
	NetCode         uint32
	TypeInd         uint16
	ObjClass        uint32
	ObjFlags        uint32
	Buffs           uint32
	PosX, PosY      uint32
	NewPosX, NewPosY uint32
	PrevPosX, PrevPosY uint32
	VelX, VelY      uint32
	ForceX, ForceY  uint32
	Pos24X, Pos24Y  uint32
	ZVal            uint32
	Field27         uint32
	Float28         uint32
	Field29         uint32
	Mass            uint32
	SpeedBase       uint32
	SpeedBonus      uint32
	SpeedCur        uint32
	Dir1, Dir2      uint16
	Field541        uint8
	Poison540       uint8
	Field542        uint16
	Field116        uint32
	ShapeKind       uint32
	CircleR         uint32
	PlayerState     uint32
	Field60         uint32
	Field34         uint32
	CursorX         int32
	CursorY         int32
	Field3656       uint32
	Field3680       uint32
	WeaponEquip     uint32
	ArmorEquip      uint32
	HP, MaxHP       int
	MP, MaxMP       int
	ActiveAbilities uint32
	HarpoonActive   bool
	NearbyObjects   int
}

// replayTickTrace captures passive observations for one server tick across
// input dispatch, control application, collision integration, commit and
// checkpoint boundaries.
type replayTickTrace struct {
	TickOrdinal int
	Frame       uint32
	MapGen      int
	MapName     string
	Paused      bool
	Pre         playerTickSnap
	PostControl playerTickSnap
	PostCollide playerTickSnap
	PostCommit  playerTickSnap
	PostTick    playerTickSnap
}

// replayWallSnap stores a solid wall grid cell captured once per map generation.
type replayWallSnap struct {
	X, Y   uint8
	Dir    uint8
	Flags  uint8
	Tile   uint8
}

// replayMapWalls stores all solid walls for one map generation.
type replayMapWalls struct {
	MapGen  int
	MapName string
	Walls   []replayWallSnap
}

// replayE2ETrace is the serialized passive trace emitted by the E2E playback worker.
type replayE2ETrace struct {
	Dispatches []replayDispatchRecord
	Ticks      []replayTickTrace
	Maps       []replayMapWalls
	ReachedEnd bool
	Checked    int
}

type replayTraceRecorder struct {
	trace      replayE2ETrace
	inMsg      bool
	mapGen     int
	capturedMG int
	curTick    *replayTickTrace
	tickSeq    int
}

func newReplayTraceRecorder() *replayTraceRecorder {
	return &replayTraceRecorder{capturedMG: -1}
}

func (r *replayTraceRecorder) onOp(s *Server, a1 bool, ev replaycodec.Event) {
	if ev.Op == replaycodec.OpInit || ev.Op == replaycodec.OpLoadSave {
		r.mapGen++
	}
	r.trace.Dispatches = append(r.trace.Dispatches, replayDispatchRecord{
		Kind:    "op",
		Frame:   s.Frame(),
		Paused:  noxflags.HasGame(noxflags.GamePause),
		PhaseA1: a1,
		Op:      ev.Op,
		Slot:    ev.PlayerInd,
		MapName: ev.MapName,
		DataLen: len(ev.Data),
		RNG:     s.Rand.Logic.Index(),
	})
}

func (r *replayTraceRecorder) onEOF(s *Server, a1 bool) {
	r.trace.Dispatches = append(r.trace.Dispatches, replayDispatchRecord{
		Kind:    "eof",
		Frame:   s.Frame(),
		Paused:  noxflags.HasGame(noxflags.GamePause),
		PhaseA1: a1,
		RNG:     s.Rand.Logic.Index(),
	})
}

func (r *replayTraceRecorder) onPacket(s *Server, slot ntype.PlayerInd, op netmsg.Op, off, n int, ok bool) {
	if !r.inMsg {
		return
	}
	r.trace.Dispatches = append(r.trace.Dispatches, replayDispatchRecord{
		Kind:         "packet",
		Frame:        s.Frame(),
		Paused:       noxflags.HasGame(noxflags.GamePause),
		Slot:         byte(slot),
		PacketOp:     op,
		PacketOffset: off,
		PacketLen:    n,
		PacketOK:     ok,
		RNG:          s.Rand.Logic.Index(),
	})
}

func (r *replayTraceRecorder) onCheckpoint(s *Server, ordinal int, digest [32]byte) {
	r.trace.Dispatches = append(r.trace.Dispatches, replayDispatchRecord{
		Kind:       "checkpoint",
		Frame:      s.Frame(),
		Paused:     noxflags.HasGame(noxflags.GamePause),
		Op:         replaycodec.OpCheckpoint,
		Checkpoint: ordinal,
		Digest:     digest,
		RNG:        s.Rand.Logic.Index(),
	})
	if r.curTick != nil {
		r.curTick.Paused = noxflags.HasGame(noxflags.GamePause)
		r.curTick.PostTick = capturePlayerSnap(s)
		r.trace.Ticks = append(r.trace.Ticks, *r.curTick)
		r.curTick = nil
	}
}

func (r *replayTraceRecorder) onQuestShutdown(s *Server) {
	r.trace.Dispatches = append(r.trace.Dispatches, replayDispatchRecord{
		Kind:   "quest-shutdown",
		Frame:  s.Frame(),
		Paused: noxflags.HasGame(noxflags.GamePause),
		Op:     replaycodec.OpQuestShutdown,
		RNG:    s.Rand.Logic.Index(),
	})
}

func (r *replayTraceRecorder) onBeforeDispatch(s *Server) {
	if r.curTick != nil {
		// Previous tick ended without an OpCheckpoint (e.g. legacy recording).
		r.trace.Ticks = append(r.trace.Ticks, *r.curTick)
		r.curTick = nil
	}
	if r.capturedMG != r.mapGen && s.nox_server_currentMapGetFilename_409B30() != "" {
		r.capturedMG = r.mapGen
		r.trace.Maps = append(r.trace.Maps, replayMapWalls{
			MapGen:  r.mapGen,
			MapName: s.nox_server_currentMapGetFilename_409B30(),
			Walls:   captureSolidWalls(s),
		})
	}
	r.curTick = &replayTickTrace{
		TickOrdinal: r.tickSeq,
		Frame:       s.Frame(),
		MapGen:      r.mapGen,
		MapName:     s.nox_server_currentMapGetFilename_409B30(),
		Paused:      noxflags.HasGame(noxflags.GamePause),
		Pre:         capturePlayerSnap(s),
	}
	r.tickSeq++
}

func (r *replayTraceRecorder) onAfterControl(s *Server) {
	if r.curTick != nil {
		r.curTick.PostControl = capturePlayerSnap(s)
	}
}

func (r *replayTraceRecorder) onAfterCollide(s *Server) {
	if r.curTick != nil {
		r.curTick.PostCollide = capturePlayerSnap(s)
	}
}

func (r *replayTraceRecorder) onAfterCommit(s *Server) {
	if r.curTick != nil {
		r.curTick.PostCommit = capturePlayerSnap(s)
	}
}

func (r *replayTraceRecorder) finish(reachedEnd bool, checked int) replayE2ETrace {
	if r.curTick != nil {
		r.trace.Ticks = append(r.trace.Ticks, *r.curTick)
		r.curTick = nil
	}
	r.trace.ReachedEnd = reachedEnd
	r.trace.Checked = checked
	return r.trace
}

func writeReplayE2ETrace(path string, tr replayE2ETrace) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	encErr := gob.NewEncoder(f).Encode(&tr)
	closeErr := f.Close()
	if encErr != nil {
		return encErr
	}
	return closeErr
}

func readReplayE2ETrace(path string) (replayE2ETrace, error) {
	f, err := os.Open(path)
	if err != nil {
		return replayE2ETrace{}, err
	}
	defer f.Close()
	var tr replayE2ETrace
	if err := gob.NewDecoder(f).Decode(&tr); err != nil {
		return replayE2ETrace{}, err
	}
	return tr, nil
}

func capturePlayerSnap(s *Server) playerTickSnap {
	sn := playerTickSnap{RNG: uint32(s.Rand.Logic.Index())}
	pl := s.Players.ByInd(server.HostPlayerIndex)
	if pl == nil || pl.PlayerUnit == nil {
		return sn
	}
	u := pl.PlayerUnit
	ud := u.UpdateDataPlayer()
	sn.Valid = true
	sn.NetCode = u.NetCode
	sn.TypeInd = u.TypeInd
	sn.ObjClass = uint32(u.ObjClass)
	sn.ObjFlags = uint32(u.ObjFlags)
	sn.Buffs = u.Buffs
	sn.PosX = math.Float32bits(u.PosVec.X)
	sn.PosY = math.Float32bits(u.PosVec.Y)
	sn.NewPosX = math.Float32bits(u.NewPos.X)
	sn.NewPosY = math.Float32bits(u.NewPos.Y)
	sn.PrevPosX = math.Float32bits(u.PrevPos.X)
	sn.PrevPosY = math.Float32bits(u.PrevPos.Y)
	sn.VelX = math.Float32bits(u.VelVec.X)
	sn.VelY = math.Float32bits(u.VelVec.Y)
	sn.ForceX = math.Float32bits(u.ForceVec.X)
	sn.ForceY = math.Float32bits(u.ForceVec.Y)
	sn.Pos24X = math.Float32bits(u.Pos24.X)
	sn.Pos24Y = math.Float32bits(u.Pos24.Y)
	sn.ZVal = math.Float32bits(u.ZVal)
	sn.Field27 = math.Float32bits(u.Field27)
	sn.Float28 = math.Float32bits(u.Float28)
	sn.Field29 = u.Field29
	sn.Mass = math.Float32bits(u.Mass)
	sn.SpeedBase = math.Float32bits(u.SpeedBase)
	sn.SpeedBonus = math.Float32bits(u.SpeedBonus)
	sn.SpeedCur = math.Float32bits(u.SpeedCur)
	sn.Dir1 = uint16(u.Direction1)
	sn.Dir2 = uint16(u.Direction2)
	sn.Field541 = u.Field541
	sn.Poison540 = u.Poison540
	sn.Field542 = u.Field542
	sn.Field116 = u.Field116
	sn.ShapeKind = uint32(u.Shape.Kind)
	sn.CircleR = math.Float32bits(u.Shape.Circle.R)
	sn.Field34 = u.Field34
	sn.CursorX = int32(pl.CursorVec.X)
	sn.CursorY = int32(pl.CursorVec.Y)
	sn.Field3656 = pl.Field3656
	sn.Field3680 = pl.Field3680
	sn.WeaponEquip = pl.WeaponEquip
	sn.ArmorEquip = pl.ArmorEquip
	sn.HP, sn.MaxHP = u.Health()
	sn.MP, sn.MaxMP = u.Mana()
	if ud != nil {
		sn.PlayerState = uint32(ud.State)
		sn.Field60 = ud.Field60
		sn.HarpoonActive = ud.HarpoonTarg != nil
	}
	for ab := server.Ability(1); ab < server.AbilityMax; ab++ {
		if s.Abils.IsActive(u, ab) {
			sn.ActiveAbilities |= 1 << uint(ab)
		}
	}
	// Count nearby solid/collidable objects passively without mutating map state.
	pos := u.Pos()
	rect := types.RectFromPointsf(pos.Sub(types.Pointf{X: 60, Y: 60}), pos.Add(types.Pointf{X: 60, Y: 60}))
	s.Map.EachObjInRect(rect, func(it *server.Object) bool {
		if it != u && !it.Flags().HasAny(object.FlagNoCollide|object.FlagDestroyed|object.FlagDead) {
			sn.NearbyObjects++
		}
		return true
	})
	return sn
}

func captureSolidWalls(s *Server) []replayWallSnap {
	var out []replayWallSnap
	s.Walls.EachWallRaw(func(wl *server.Wall) bool {
		if wl.Flags4.Has(wall.FlagBroken) {
			return true
		}
		if def := s.Walls.DefByInd(int(wl.Tile1)); def != nil && def.Flags32&0x2 != 0 {
			return true
		}
		out = append(out, replayWallSnap{
			X:     wl.X5,
			Y:     wl.Y6,
			Dir:   wl.Dir0,
			Flags: byte(wl.Flags4),
			Tile:  wl.Tile1,
		})
		return true
	})
	return out
}
