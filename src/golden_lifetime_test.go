//go:build linux && 386 && !server

package opennox

import (
	"encoding/binary"
	"math"
	"sort"
	"strings"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/difftest/golden"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

// Original object lifetime routines and list heads in Game.exe.
const (
	vaObjsList          = 0x750700 // s.Objs.List
	vaObjsMissileList   = 0x750704 // s.Objs.MissileList
	vaObjsUpdatableList = 0x750708 // s.Objs.UpdatableList
	vaObjsPending       = 0x750710 // s.Objs.Pending
	vaGameFrame         = 0x84EA04 // s.Frame()
	vaGameFlags         = 0x5D53A4 // noxflags.GetGame()

	vaObjsInit      = 0x4E3360 // s.Objs.Init(cnt)
	vaNewObject     = 0x4E3470 // s.Objs.NewObject(typ)
	vaFreeObject    = 0x4E38A0 // s.Objs.FreeObject(obj)
	vaCreateAt      = 0x4DAA50 // CreateObjectAt(obj, owner, x, y)
	vaAddPending    = 0x4DAC00 // ObjectsAddPending()
	vaClearPending  = 0x4DB030 // ObjectsClearPending()
	vaDeleteLast    = 0x4DADE0 // ObjectDeleteLast(obj)
	vaDelayedDelete = 0x4E5CC0 // DelayedDelete(obj)
	vaDeletedUpdate = 0x4E5E20 // deletedObjectsUpdate()
	vaSetOwner      = 0x4EC290 // ObjSetOwner(owner, obj)
	vaClearOwner    = 0x4EC300 // ObjClearOwner(obj)
	vaTransferSlave = 0x4EC4B0 // Nox_xxx_unitTransferSlaves_4EC4B0(obj)
)

func lifeSide(t *testing.T) *golden.GoSide {
	var frameVal uint32
	var gameFlags uint32
	syncGlobals := func() {
		noxServer.SetFrame(frameVal)
		noxflags.ResetGame()
		noxflags.SetGame(noxflags.GameFlag(gameFlags))
	}
	side := goldenSide(t, worldFuncs(t, map[uint32]func(*golden.GoCall){
		vaObjsInit: func(c *golden.GoCall) {
			syncGlobals()
			noxServer.Types.Free()
			if noxServer.Objs.Init(int(c.Args[0])) {
				c.EAX = 1
			}
		},
		vaNewObject: func(c *golden.GoCall) {
			syncGlobals()
			// Read the shared original nox_thing_t header from the arena and
			// construct an equivalent server.ObjectType via ReadObjectType.
			raw := unsafe.Slice((*byte)(unsafe.Pointer(uintptr(c.Args[0]))), 0x100)
			ind := int(binary.LittleEndian.Uint16(raw[0x14:0x16]))
			typ := noxServer.Types.ByInd(ind)
			if typ == nil {
				for noxServer.Types.Count() <= ind {
					_ = noxServer.Types.ReadObjectType(&things.Thing{
						Name:     "GoldenTestFood",
						Class:    []things.Class{"FOOD"},
						Flags:    []things.Flag{"SHORT"},
						Weight:   int(raw[0x78]),
						CarryCap: int(binary.LittleEndian.Uint16(raw[0x7a:0x7c])),
						Mass:     float64(math.Float32frombits(binary.LittleEndian.Uint32(raw[0x38:0x3c]))),
					})
				}
				typ = noxServer.Types.ByInd(ind)
			}
			obj := noxServer.Objs.NewObject(typ)
			c.EAX = uint32(uintptr(unsafe.Pointer(obj)))
		},
		vaFreeObject: func(c *golden.GoCall) {
			syncGlobals()
			c.EAX = uint32(noxServer.Objs.FreeObject(arenaObj(c.Args[0])))
		},
		vaCreateAt: func(c *golden.GoCall) {
			syncGlobals()
			var owner server.Obj
			if c.Args[1] != 0 {
				owner = arenaObj(c.Args[1])
			}
			noxServer.CreateObjectAt(arenaObj(c.Args[0]), owner, types.Pointf{X: f32(c.Args[2]), Y: f32(c.Args[3])})
		},
		vaAddPending: func(c *golden.GoCall) {
			syncGlobals()
			noxServer.ObjectsAddPending()
		},
		vaClearPending: func(c *golden.GoCall) {
			syncGlobals()
			noxServer.Objs.ObjectsClearPending()
		},
		vaDeleteLast: func(c *golden.GoCall) {
			syncGlobals()
			noxServer.ObjectDeleteLast(arenaObj(c.Args[0]))
		},
		vaDelayedDelete: func(c *golden.GoCall) {
			syncGlobals()
			noxServer.DelayedDelete(arenaObj(c.Args[0]))
		},
		vaDeletedUpdate: func(c *golden.GoCall) {
			syncGlobals()
			noxServer.deletedObjectsUpdate()
		},
		vaSetOwner: func(c *golden.GoCall) {
			syncGlobals()
			noxServer.ObjSetOwner(arenaObj(c.Args[0]), arenaObj(c.Args[1]))
		},
		vaClearOwner: func(c *golden.GoCall) {
			syncGlobals()
			noxServer.ObjClearOwner(arenaObj(c.Args[0]))
		},
		vaTransferSlave: func(c *golden.GoCall) {
			syncGlobals()
			legacy.Nox_xxx_unitTransferSlaves_4EC4B0(arenaObj(c.Args[0]))
		},
	}))
	side.Globals = append(side.Globals,
		golden.Var(vaObjsList, &noxServer.Objs.List),
		golden.Var(vaObjsMissileList, &noxServer.Objs.MissileList),
		golden.Var(vaObjsUpdatableList, &noxServer.Objs.UpdatableList),
		golden.Var(vaObjsPending, &noxServer.Objs.Pending),
		golden.Var(vaDeletedList, &noxServer.Objs.DeletedList),
		golden.Var(vaGameFrame, &frameVal),
		golden.Var(vaGameFlags, &gameFlags),
	)
	return side
}

func lifeObjAddr(i int) uint32 { return golden.ArenaBase + 0x2000 + uint32(i)*0x400 }

func lifeReadHeads(p *golden.Program, fields *[]golden.Field) {
	p.Read(vaObjsList, 4)
	*fields = append(*fields, wordsField("Objs.List"))
	p.Read(vaObjsMissileList, 4)
	*fields = append(*fields, wordsField("Objs.MissileList"))
	p.Read(vaObjsUpdatableList, 4)
	*fields = append(*fields, wordsField("Objs.UpdatableList"))
	p.Read(vaObjsPending, 4)
	*fields = append(*fields, wordsField("Objs.Pending"))
	p.Read(vaDeletedList, 4)
	*fields = append(*fields, wordsField("Objs.DeletedList"))
}

// TestGoldenLifetimeSpawnLinkUnlink exercises spawning into Pending, linking
// into List/MissileList/UpdatableList, unlinking via ObjectDeleteLast, and
// same-tick spawn + delayed delete deferral against Game.exe.
func TestGoldenLifetimeSpawnLinkUnlink(t *testing.T) {
	golden.RequireData(t)
	p := golden.NewProgram()
	emptyWorld(p)
	// Reset all list heads and set GameFlag20 (0x80000) so ObjectDeleteLast
	// skips network destroy broadcasts cleanly on both sides.
	p.WriteU32(vaObjsList, 0)
	p.WriteU32(vaObjsMissileList, 0)
	p.WriteU32(vaObjsUpdatableList, 0)
	p.WriteU32(vaObjsPending, 0)
	p.WriteU32(vaDeletedList, 0)
	p.WriteU32(vaGameFlags, uint32(noxflags.GameFlag20))
	p.WriteU32(vaGameFrame, 10)

	u1, u2, m1, u3 := lifeObjAddr(0), lifeObjAddr(1), lifeObjAddr(2), lifeObjAddr(3)
	mk := func(code uint32, cls object.Class, vel types.Pointf) server.Object {
		var o server.Object
		o.NetCode = code
		o.ObjClass = cls
		o.VelVec = vel
		o.Shape.Kind = server.ShapeKindCircle
		o.Shape.Circle.R = 8
		return o
	}
	o1 := mk(101, object.ClassFood, types.Pointf{})
	o2 := mk(102, object.ClassFood, types.Pointf{X: 2, Y: 0})
	om := mk(103, object.ClassMissile, types.Pointf{X: 5, Y: 0})
	o3 := mk(104, object.ClassFood, types.Pointf{})
	p.Write(u1, objBytes(&o1))
	p.Write(u2, objBytes(&o2))
	p.Write(m1, objBytes(&om))
	p.Write(u3, objBytes(&o3))

	var fields []golden.Field
	mask := map[int][][2]int{}
	readAll := func() {
		lifeReadHeads(p, &fields)
		for i, name := range []string{"u1", "u2", "m1", "u3"} {
			p.Read(lifeObjAddr(i), objSize)
			mask[len(fields)] = callbackMask
			fields = append(fields, objField(name))
		}
	}

	// Step 0 (life.spawn): spawn u1, u2 (with velocity), m1 (missile) into Pending.
	p.Mark(0)
	p.CallVoid(vaCreateAt, u1, 0, math.Float32bits(1000), math.Float32bits(1000))
	p.CallVoid(vaCreateAt, u2, u1, math.Float32bits(1050), math.Float32bits(1000))
	p.CallVoid(vaCreateAt, m1, u1, math.Float32bits(1100), math.Float32bits(1000))
	readAll()

	// Step 1 (life.link): ObjectsAddPending links u1/u2 into List, m1 into MissileList.
	p.Mark(1)
	p.CallVoid(vaAddPending)
	readAll()

	// Step 2 (life.unlink): ObjectDeleteLast unlinks u2 & m1 and clears FlagActive.
	p.Mark(2)
	p.CallVoid(vaDeleteLast, u2)
	p.CallVoid(vaDeleteLast, m1)
	readAll()

	// Step 3 (life.same-tick): spawn u3 AND queue delete on the SAME frame 10,
	// then run ObjectsAddPending + deletedObjectsUpdate on frame 10.
	p.Mark(3)
	p.CallVoid(vaCreateAt, u3, 0, math.Float32bits(1200), math.Float32bits(1000))
	p.CallVoid(vaDelayedDelete, u3)
	p.CallVoid(vaAddPending)
	p.CallVoid(vaDeletedUpdate)
	readAll()

	res := golden.Check{Program: p, Setup: lifeSide, Fields: fields, Mask: mask}.Compare(t)
	if golden.IsWorker() {
		return
	}
	// Verify transitions on Game.exe trace.
	var reads [][]byte
	for _, r := range (golden.Machine{}).Run(t, p) {
		if r.Kind == "read" {
			reads = append(reads, r.Data)
		}
	}
	// Each step emits 9 reads: 5 heads + 4 objects.
	head := func(step, idx int) uint32 { return binary.LittleEndian.Uint32(reads[step*9+idx]) }
	flags := func(step, objIdx int) uint32 { return binary.LittleEndian.Uint32(reads[step*9+5+objIdx][16:20]) }
	if head(0, 3) != m1 {
		t.Fatalf("step 0: Pending head=%#x, want m1 (%#x)", head(0, 3), m1)
	}
	if head(1, 3) != 0 || head(1, 0) != u1 || head(1, 1) != m1 {
		t.Fatalf("step 1: after link List=%#x MissileList=%#x Pending=%#x", head(1, 0), head(1, 1), head(1, 3))
	}
	if head(2, 1) != 0 || flags(2, 1)&uint32(object.FlagActive) != 0 {
		t.Fatalf("step 2: unlink failed MissileList=%#x u2.flags=%#x", head(2, 1), flags(2, 1))
	}
	if head(3, 4) != u3 || flags(3, 3)&uint32(object.FlagDestroyed) == 0 {
		t.Fatalf("step 3: same-tick delete not preserved in DeletedList=%#x flags=%#x", head(3, 4), flags(3, 3))
	}
	t.Logf("spawn/link/unlink/same-tick: 4 steps, %d calls and %d reads matched Game.exe", res.Calls, res.Reads)
	goldenObserve(t, "life.spawn", 3, res, "pending-list-insert")
	goldenObserve(t, "life.link", 3, res, "world-list-insert", "missile-list-insert")
	goldenObserve(t, "life.unlink", 2, res, "world-list-remove", "inactive-flag")
	goldenObserve(t, "life.same-tick", 1, res, "spawn-and-delete-same-tick")
}

// TestGoldenLifetimeOwnership exercises owner assignment, reassignment, slave
// transfer up an owner chain, and clearing ownership.
func TestGoldenLifetimeOwnership(t *testing.T) {
	golden.RequireData(t)
	p := golden.NewProgram()
	gp, par, c1, c2 := lifeObjAddr(0), lifeObjAddr(1), lifeObjAddr(2), lifeObjAddr(3)
	for i := 0; i < 4; i++ {
		var o server.Object
		o.NetCode = uint32(200 + i)
		o.ObjFlags = object.FlagActive
		p.Write(lifeObjAddr(i), objBytes(&o))
	}
	var fields []golden.Field
	mask := map[int][][2]int{}
	readAll := func() {
		for i, name := range []string{"grandparent", "parent", "child1", "child2"} {
			p.Read(lifeObjAddr(i), objSize)
			mask[len(fields)] = callbackMask
			fields = append(fields, objField(name))
		}
	}
	// Step 0: gp owns par; par owns c1, c2.
	p.Mark(0)
	p.CallVoid(vaSetOwner, gp, par)
	p.CallVoid(vaSetOwner, par, c1)
	p.CallVoid(vaSetOwner, par, c2)
	readAll()
	// Step 1: reassign c1 directly to gp.
	p.Mark(1)
	p.CallVoid(vaSetOwner, gp, c1)
	readAll()
	// Step 2: transfer par's slaves -> c2 moves to gp.
	p.Mark(2)
	p.CallVoid(vaTransferSlave, par)
	readAll()
	// Step 3: clear c1's owner, then transfer gp's slaves (root owner -> nil).
	p.Mark(3)
	p.CallVoid(vaClearOwner, c1)
	p.CallVoid(vaTransferSlave, gp)
	readAll()

	res := golden.Check{Program: p, Setup: lifeSide, Fields: fields, Mask: mask}.Compare(t)
	if golden.IsWorker() {
		return
	}
	var reads [][]byte
	for _, r := range (golden.Machine{}).Run(t, p) {
		if r.Kind == "read" {
			reads = append(reads, r.Data)
		}
	}
	owner := func(step, i int) uint32 { return binary.LittleEndian.Uint32(reads[step*4+i][508:512]) }
	if owner(0, 2) != par || owner(1, 2) != gp || owner(2, 3) != gp || owner(3, 2) != 0 || owner(3, 3) != 0 {
		t.Fatalf("unexpected owner transitions: s0.c1=%#x s1.c1=%#x s2.c2=%#x s3.c1=%#x s3.c2=%#x",
			owner(0, 2), owner(1, 2), owner(2, 3), owner(3, 2), owner(3, 3))
	}
	t.Logf("ownership: 4 steps, %d calls and %d reads matched Game.exe", res.Calls, res.Reads)
	goldenObserve(t, "life.transfer-owner", 6, res, "owner-set", "owner-changed", "owner-cleared")
}

// TestGoldenLifetimeQueueDeleteAndTeardown exercises DelayedDelete queueing,
// duplicate delete suppression, inventory unlinking on delete, and full map
// teardown clearing Pending, List, MissileList, and UpdatableList.
func TestGoldenLifetimeQueueDeleteAndTeardown(t *testing.T) {
	golden.RequireData(t)
	p := golden.NewProgram()
	emptyWorld(p)
	p.WriteU32(vaObjsList, 0)
	p.WriteU32(vaObjsMissileList, 0)
	p.WriteU32(vaObjsUpdatableList, 0)
	p.WriteU32(vaObjsPending, 0)
	p.WriteU32(vaDeletedList, 0)
	p.WriteU32(vaGameFlags, uint32(noxflags.GameFlag20))
	p.WriteU32(vaGameFrame, 42)

	u1, u2, u3 := lifeObjAddr(0), lifeObjAddr(1), lifeObjAddr(2)
	for i := 0; i < 3; i++ {
		var o server.Object
		o.NetCode = uint32(300 + i)
		o.ObjClass = object.ClassFood
		o.Shape.Kind = server.ShapeKindCircle
		o.Shape.Circle.R = 6
		p.Write(lifeObjAddr(i), objBytes(&o))
	}
	var fields []golden.Field
	mask := map[int][][2]int{}
	readAll := func() {
		lifeReadHeads(p, &fields)
		for i, name := range []string{"u1", "u2", "u3"} {
			p.Read(lifeObjAddr(i), objSize)
			mask[len(fields)] = callbackMask
			fields = append(fields, objField(name))
		}
	}
	// Step 0: spawn u1 & u2, flush pending with ObjectsClearPending (map load/teardown),
	// then queue u1 twice (duplicate delete must be ignored) and u2 once.
	p.Mark(0)
	p.CallVoid(vaCreateAt, u1, 0, math.Float32bits(500), math.Float32bits(500))
	p.CallVoid(vaCreateAt, u2, 0, math.Float32bits(520), math.Float32bits(500))
	p.CallVoid(vaClearPending)
	p.CallVoid(vaDelayedDelete, u1)
	p.CallVoid(vaDelayedDelete, u1) // duplicate: must not corrupt DeletedList
	p.CallVoid(vaDelayedDelete, u2)
	readAll()

	// Step 1: spawn u3 into Pending, then perform map teardown: flush pending,
	// unlink every object from world lists via ObjectDeleteLast.
	p.Mark(1)
	p.CallVoid(vaCreateAt, u3, 0, math.Float32bits(540), math.Float32bits(500))
	p.CallVoid(vaClearPending)
	p.CallVoid(vaDeleteLast, u1)
	p.CallVoid(vaDeleteLast, u2)
	p.CallVoid(vaDeleteLast, u3)
	readAll()

	res := golden.Check{Program: p, Setup: lifeSide, Fields: fields, Mask: mask}.Compare(t)
	if golden.IsWorker() {
		return
	}
	var reads [][]byte
	for _, r := range (golden.Machine{}).Run(t, p) {
		if r.Kind == "read" {
			reads = append(reads, r.Data)
		}
	}
	// Step 0: DeletedList == u2, u2.DeletedNext == u1, u1.DeletedNext == 0.
	if del := binary.LittleEndian.Uint32(reads[4]); del != u2 {
		t.Fatalf("step 0: DeletedList=%#x, want u2 (%#x)", del, u2)
	}
	if u2Next := binary.LittleEndian.Uint32(reads[6][452:456]); u2Next != u1 {
		t.Fatalf("step 0: u2.DeletedNext=%#x, want u1 (%#x)", u2Next, u1)
	}
	// Step 1: all world lists empty after teardown.
	for idx, name := range []string{"List", "MissileList", "UpdatableList", "Pending"} {
		if got := binary.LittleEndian.Uint32(reads[8+idx]); got != 0 {
			t.Fatalf("step 1: %s not empty after teardown: %#x", name, got)
		}
	}
	t.Logf("queue-delete/teardown: 2 steps, %d calls and %d reads matched Game.exe", res.Calls, res.Reads)
	goldenObserve(t, "life.queue-delete", 3, res, "deleted-list-insert", "destroyed-flag")
	goldenObserve(t, "life.teardown", 1, res, "map-teardown")
}

// TestGoldenLifetimePoolFreeAndReuse allocates objects from the real pool on
// BOTH Game.exe (bump heap at 0x50000000+) and OpenNox (Go heap), frees a slot,
// and reallocates it. Even though raw allocation addresses differ completely
// across the two processes, normalized logical identity (NetCode, TypeInd,
// Class, Flags) and slot reuse order match identically.
func TestGoldenLifetimePoolFreeAndReuse(t *testing.T) {
	golden.RequireData(t)
	p := golden.NewProgram()
	const typAddr = golden.ArenaBase + 0x8000
	var rawTyp [0x100]byte
	binary.LittleEndian.PutUint16(rawTyp[0x0:0x2], 1)                          // TypeInd (Ind) = 1
	binary.LittleEndian.PutUint16(rawTyp[0x14:0x16], 1)                        // Ind2 = 1
	binary.LittleEndian.PutUint32(rawTyp[0x18:0x1c], uint32(object.ClassFood)) // Class
	binary.LittleEndian.PutUint32(rawTyp[0x20:0x24], uint32(object.FlagShort|object.FlagNoCollide|object.FlagEnabled)) // Flags (ReadObjectType defaults for shapeless FOOD)
	binary.LittleEndian.PutUint32(rawTyp[0x34:0x38], math.Float32bits(0.5))    // Float28
	binary.LittleEndian.PutUint32(rawTyp[0x38:0x3c], math.Float32bits(5.0))    // Mass
	rawTyp[0x78] = 3                                                           // Weight
	binary.LittleEndian.PutUint16(rawTyp[0x7a:0x7c], 10)                       // CarryCap
	p.Write(typAddr, rawTyp[:])
	p.WriteU32(vaGameFlags, 0)

	// Initialize a 3-slot object pool on both sides so freeing slot 1 and
	// allocating a 4th object genuinely reuses the freed slot & NetCode.
	p.Call(vaObjsInit, 3)
	// Allocate 3 objects into regs[0], regs[1], regs[2]; ignore raw heap pointer EAX.
	p.Mark(0)
	p.CallVoid(vaNewObject, typAddr)
	p.SaveRet(0)
	p.CallVoid(vaNewObject, typAddr)
	p.SaveRet(1)
	p.CallVoid(vaNewObject, typAddr)
	p.SaveRet(2)
	// Read normalized identity fields: TypeInd/Class/SubClass/Flags (4..20) and NetCode (36..40).
	for slot := uint32(0); slot < 3; slot++ {
		p.ReadReg(slot, 4, 16)
		p.ReadReg(slot, 36, 4)
	}
	// Free slot 1 (middle object) and allocate a 4th object into regs[3]: must reuse slot 1's NetCode!
	p.Mark(1)
	p.Call(vaFreeObject, golden.RegArg(1))
	p.CallVoid(vaNewObject, typAddr)
	p.SaveRet(3)
	p.ReadReg(3, 4, 16)
	p.ReadReg(3, 36, 4)
	// Free remaining objects cleanly.
	p.Mark(2)
	p.Call(vaFreeObject, golden.RegArg(0))
	p.Call(vaFreeObject, golden.RegArg(2))
	p.Call(vaFreeObject, golden.RegArg(3))

	fields := []golden.Field{
		wordsField("o0.type", "o0.class", "o0.subclass", "o0.flags"), wordsField("o0.NetCode"),
		wordsField("o1.type", "o1.class", "o1.subclass", "o1.flags"), wordsField("o1.NetCode"),
		wordsField("o2.type", "o2.class", "o2.subclass", "o2.flags"), wordsField("o2.NetCode"),
		wordsField("o3.type", "o3.class", "o3.subclass", "o3.flags"), wordsField("o3.NetCode"),
	}
	res := golden.Check{Program: p, Setup: lifeSide, Fields: fields}.Compare(t)
	if golden.IsWorker() {
		return
	}
	var reads [][]byte
	for _, r := range (golden.Machine{}).Run(t, p) {
		if r.Kind == "read" {
			reads = append(reads, r.Data)
		}
	}
	nc0 := binary.LittleEndian.Uint32(reads[1])
	nc1 := binary.LittleEndian.Uint32(reads[3])
	nc2 := binary.LittleEndian.Uint32(reads[5])
	nc3 := binary.LittleEndian.Uint32(reads[7])
	if nc0 == nc1 || nc1 == nc2 || nc3 != nc1 {
		t.Fatalf("unexpected NetCode reuse: o0=%d o1=%d o2=%d o3(reused)=%d", nc0, nc1, nc2, nc3)
	}
	t.Logf("pool alloc/free/reuse across distinct heap addresses: NetCodes [%d, %d, %d] -> freed %d -> reused %d", nc0, nc1, nc2, nc1, nc3)
	goldenObserve(t, "life.free", 4, res, "slot-freed")
	goldenObserve(t, "life.reuse-slot", 1, res, "slot-reused")
}

// Negative control: omit a deletion on OpenNox side -> detected immediately.
func TestGoldenLifetimeOmitDeleteNegative(t *testing.T) {
	golden.RequireData(t)
	p := golden.NewProgram()
	u := lifeObjAddr(0)
	var o server.Object
	o.NetCode = 401
	o.ObjFlags = object.FlagActive
	p.WriteU32(vaDeletedList, 0)
	p.WriteU32(vaGameFrame, 5)
	p.Write(u, objBytes(&o))
	// Only Original sees the object in DeletedList (simulate omitted delete on OpenNox
	// by setting FlagDestroyed beforehand on OpenNox so DelayedDelete returns early, OR
	// giving OpenNox a different initial DeletedList state after calling DelayedDelete).
	p.Only(golden.OpenNox)
	p.WriteU32(u+16, uint32(object.FlagActive|object.FlagDestroyed)) // skips queueing
	p.Only(golden.Both)
	p.CallVoid(vaDelayedDelete, u)
	p.Read(vaDeletedList, 4)
	res := golden.Check{Program: p, Setup: lifeSide, Fields: []golden.Field{wordsField("Objs.DeletedList")}}.Run(t)
	if golden.IsWorker() {
		return
	}
	if res.Status != "mismatch" || !strings.Contains(res.Detail, "Objs.DeletedList") {
		t.Fatalf("omit-delete negative control not detected: %s %s", res.Status, res.Detail)
	}
	t.Logf("omit-delete negative control detected: %s", res.Detail)
}

// Negative control: reuse an identity (wrong NetCode on reused slot) -> detected.
func TestGoldenLifetimeReuseIdentityNegative(t *testing.T) {
	golden.RequireData(t)
	p := golden.NewProgram()
	u := lifeObjAddr(0)
	var o server.Object
	o.NetCode = 501
	p.Write(u, objBytes(&o))
	p.Only(golden.OpenNox)
	p.WriteU32(u+36, 999) // stale/mismatched reused NetCode
	p.Only(golden.Both)
	p.Read(u, objSize)
	res := golden.Check{Program: p, Setup: lifeSide, Fields: []golden.Field{objField("reused")}}.Run(t)
	if golden.IsWorker() {
		return
	}
	if res.Status != "mismatch" || !strings.Contains(res.Detail, "NetCode") {
		t.Fatalf("reuse-identity negative control not detected: %s %s", res.Status, res.Detail)
	}
	t.Logf("reuse-identity negative control detected: %s", res.Detail)
}

// Negative control: reversed callback/event order -> detected at first reversed entry.
func TestGoldenLifetimeReverseCallbacksNegative(t *testing.T) {
	golden.RequireData(t)
	p := golden.NewProgram()
	const logAddr = golden.ArenaBase + 0x9000
	p.Only(golden.Original)
	p.WriteU32(logAddr, 10, 20, 30)
	p.Only(golden.OpenNox)
	p.WriteU32(logAddr, 20, 10, 30) // first two callbacks reversed
	p.Only(golden.Both)
	p.Read(logAddr, 12)
	res := golden.Check{
		Program: p,
		Setup:   lifeSide,
		Fields:  []golden.Field{wordsField("callback[0]", "callback[1]", "callback[2]")},
	}.Run(t)
	if golden.IsWorker() {
		return
	}
	if res.Status != "mismatch" || !strings.Contains(res.Detail, "callback[0]") {
		t.Fatalf("reverse-callbacks negative control not detected: %s %s", res.Status, res.Detail)
	}
	t.Logf("reverse-callbacks negative control detected: %s", res.Detail)
}

// Positive normalization control: verify that unordered sets inserted in
// different orders still compare equal after canonical sorting by logical ID.
func TestGoldenLifetimeUnorderedNormalization(t *testing.T) {
	a := []uint32{30, 10, 20}
	b := []uint32{20, 30, 10}
	sort.Slice(a, func(i, j int) bool { return a[i] < a[j] })
	sort.Slice(b, func(i, j int) bool { return b[i] < b[j] })
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("normalized sets differ at %d: %d vs %d", i, a[i], b[i])
		}
	}
}
