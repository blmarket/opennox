//go:build linux && 386 && !server

package opennox

import (
	"encoding/binary"
	"image"
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/internal/difftest/golden"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

// Velocity integration: nox_xxx_updateObjectsVelocity_5118A0 walks the
// collide list and integrates force into velocity and pending position,
// then traces the move against walls and tiles and resyncs moved objects.
// Each side carries its own object state across ticks; the program only
// supplies the per-tick input force and commits the pending position the
// way nox_xxx_updateUnits_51B100 does (PrevPos=PosVec, PosVec=NewPos,
// ForceVec=0), identically on both sides.
const (
	vaUpdateVelocity = 0x5118A0
	vaFlameTypes     = 0x5D4594 + 2386580 // 10 cached object type indices
	vaWallCreate     = 0x410250           // nox_xxx_wallCreateAt_410250
	vaAllocHitArray  = 0x5486D0           // nox_xxx_allocHitArray_5486D0
	vaCircleCollide        = 0x550D00           // nox_xxx_collisionCheckCircleCircle_550D00
	vaElevatorCollide      = 0x551AE0           // sub_551AE0 (support platform / elevator)
	vaElevatorShaftCollide = 0x551C40           // sub_551C40 (elevator shaft support / pit fall)
	vaElevTypesInit        = 0x5D4594 + 2491792 // 4 excluded type IDs + init flag at +2491808
	vaUpdateFall           = 0x51B870           // nox_xxx_updateFallLogic_51B870
	vaPlayerSetState       = 0x4FA020           // nox_xxx_playerSetState_4FA020
	vaCircleBoxCollide     = 0x54AD50           // sub_54AD50 (circle vs box)
	vaBoxBoxCollide        = 0x550F80           // sub_550F80 (box vs box)
	vaCircleDoorCollide    = 0x5488B0           // sub_5488B0 (circle vs door)
	vaBoxWallCollide       = 0x5504B0           // sub_5504B0 (box vs wall)
	vaPlayerUpdateImpl     = 0x4F8460           // unitUpdatePlayerImplA + unitUpdatePlayerImplB
	vaSetPlayerAnimFrames  = 0x4F9FB0           // nox_xxx_animPlayerSetFrameRange_4F9FB0
)

type velocityStep struct {
	force types.Pointf
	ticks int
}

type velocityCase struct {
	name  string
	pos   types.Pointf
	damp  float32 // Float28
	flags object.Flags
	buffs uint32
	steps []velocityStep
	trans []string
	scene string
}

func velocityCases() []velocityCase {
	active := object.FlagActive | object.FlagNoCollide
	return []velocityCase{
		{name: "idle", pos: types.Pointf{X: 2300, Y: 2300}, damp: 0.5, flags: active,
			steps: []velocityStep{{ticks: 4}}, scene: "move.idle", trans: []string{"idle-no-force", "idle-position-kept"}},
		{name: "start east", pos: types.Pointf{X: 2300, Y: 2300}, damp: 0.5, flags: active,
			steps: []velocityStep{{force: types.Pointf{X: 3}, ticks: 6}}, scene: "move.start", trans: []string{"velocity-from-force", "position-advances"}},
		{name: "start and stop", pos: types.Pointf{X: 2000, Y: 2100}, damp: 0.5, flags: active,
			steps: []velocityStep{{force: types.Pointf{Y: -3}, ticks: 4}, {ticks: 8}}, scene: "move.stop", trans: []string{"velocity-decays", "position-settles"}},
		{name: "diagonal", pos: types.Pointf{X: 2500, Y: 2500}, damp: 0.5, flags: active,
			steps: []velocityStep{{force: types.Pointf{X: 2.1213203, Y: 2.1213203}, ticks: 6}, {force: types.Pointf{X: -2.1213203, Y: 2.1213203}, ticks: 3}}, scene: "move.diagonal", trans: []string{"diagonal-velocity", "diagonal-position"}},
		{name: "slow damping", pos: types.Pointf{X: 1800, Y: 2600}, damp: 0.1, flags: active,
			steps: []velocityStep{{force: types.Pointf{X: -1.5, Y: 0.7}, ticks: 3}, {ticks: 5}}, scene: "move.stop", trans: []string{"velocity-decays", "position-settles"}},
		// Buff 25 (held) ignores the input force: velocity only decays.
		{name: "held", pos: types.Pointf{X: 2300, Y: 2300}, damp: 0.5, flags: active, buffs: 1 << 25,
			steps: []velocityStep{{force: types.Pointf{X: 3}, ticks: 3}}, scene: "move.blocked", trans: nil},
		// Flag 0x2 freezes velocity entirely.
		{name: "frozen flag", pos: types.Pointf{X: 2300, Y: 2300}, damp: 0.5, flags: active | 0x2,
			steps: []velocityStep{{force: types.Pointf{X: 3}, ticks: 2}}, scene: "move.blocked", trans: nil},
	}
}

func velocityProgram(c velocityCase) *golden.Program {
	p := golden.NewProgram()
	obj := uint32(golden.ArenaBase + 0x1000)
	// Cached flame type indices: any value that is not 0 skips the lookup by
	// name, and no fixture uses these types.
	for i := uint32(0); i < 10; i++ {
		p.WriteU32(vaFlameTypes+4*i, 0xffff)
	}
	var o server.Object
	o.ObjFlags = c.flags
	o.PosVec, o.NewPos, o.PrevPos = c.pos, c.pos, c.pos
	o.Float28 = c.damp
	o.Mass = 10
	o.Buffs = c.buffs
	o.NetCode = 7
	o.TypeInd = 1
	p.Write(obj, objBytes(&o))
	p.WriteU32(vaCollideHead, obj, obj)
	emptyWorld(p)
	tick := uint32(0)
	for _, st := range c.steps {
		for i := 0; i < st.ticks; i++ {
			p.Mark(tick)
			p.WriteF32(obj+88, st.force.X, st.force.Y) // ForceVec input
			for j := 0; j < 5; j++ {
				p.CallVoid(vaUpdateVelocity, math.Float32bits(0.2))
			}
			p.Read(obj, objSize)
			// Commit as in nox_xxx_updateUnits_51B100.
			p.Copy(obj+72, obj+56, 8) // PrevPos = PosVec
			p.Copy(obj+56, obj+64, 8) // PosVec = NewPos
			tick++
		}
	}
	return p
}

// Original world initializers and their OpenNox counterparts.
const (
	vaWallsInit    = 0x4101D0 // wall hash table and free list
	vaMapIndexInit = 0x517AE0 // object partition grid (70x70 buckets)
)

// emptyWorld initializes an empty map on both sides with the original
// initializers and OpenNox's equivalents: no walls, an empty partition grid.
func emptyWorld(p *golden.Program) {
	p.Call(vaWallsInit)
	p.Call(vaMapIndexInit)
}

func velocitySide(t *testing.T) *golden.GoSide {
	var frameVal, tickRateVal, rngIdx uint32
	tickRateVal = 30
	side := goldenSide(t, worldFuncs(t, map[uint32]func(*golden.GoCall){
		vaUpdateVelocity: func(c *golden.GoCall) { legacy.Nox_xxx_updateObjectsVelocity_5118A0(f32(c.Args[0])) },
		vaWallCreate: func(c *golden.GoCall) {
			wl := noxServer.Walls.CreateAtGrid(image.Pt(int(c.Args[0]), int(c.Args[1])))
			if wl != nil {
				c.EAX = uint32(uintptr(unsafe.Pointer(wl)))
			}
		},
		vaAllocHitArray: func(c *golden.GoCall) { legacy.Nox_xxx_allocHitArray_5486D0() },
		vaCircleCollide: func(c *golden.GoCall) {
			legacy.GoldenCircleCollide_550D00(arenaObj(c.Args[0]), arenaObj(c.Args[1]))
		},
		vaElevatorCollide: func(c *golden.GoCall) {
			legacy.GoldenElevatorCollide_551AE0(arenaObj(c.Args[0]), arenaObj(c.Args[1]), int32(c.Args[2]))
		},
		vaElevatorShaftCollide: func(c *golden.GoCall) {
			legacy.GoldenElevatorShaftCollide_551C40(arenaObj(c.Args[0]), arenaObj(c.Args[1]))
		},
		vaUpdateFall: func(c *golden.GoCall) {
			legacy.Nox_xxx_updateFallLogic_51B870(attachArenaServer(arenaObj(c.Args[0])))
		},
		vaPlayerSetState: func(c *golden.GoCall) {
			if nox_xxx_playerSetState_4FA020(arenaObj(c.Args[0]), server.PlayerState(c.Args[1])) {
				c.EAX = 1
			}
		},
		vaCircleBoxCollide: func(c *golden.GoCall) {
			legacy.GoldenCircleBoxCollide_54AD50(arenaObj(c.Args[0]), arenaObj(c.Args[1]), int32(c.Args[2]))
		},
		vaBoxBoxCollide: func(c *golden.GoCall) {
			legacy.GoldenBoxBoxCollide_550F80(arenaObj(c.Args[0]), arenaObj(c.Args[1]))
		},
		vaCircleDoorCollide: func(c *golden.GoCall) {
			legacy.GoldenCircleDoorCollide_5488B0(arenaObj(c.Args[0]), arenaObj(c.Args[1]), int32(c.Args[2]))
		},
		vaBoxWallCollide: func(c *golden.GoCall) {
			legacy.GoldenBoxWallCollide_5504B0(arenaObj(c.Args[0]))
		},
		vaPlayerUpdateImpl: func(c *golden.GoCall) {
			noxServer.SetFrame(frameVal)
			noxServer.SetTickRate(tickRateVal)
			noxServer.Rand.Logic.Reset(int(rngIdx))
			u := arenaObj(c.Args[0])
			if oa1, ov68, ok := noxServer.unitUpdatePlayerImplA(u); ok {
				noxServer.unitUpdatePlayerImplB(u, oa1, ov68)
			}
			rngIdx = uint32(noxServer.Rand.Logic.Index())
		},
		vaSetPlayerAnimFrames: func(c *golden.GoCall) {
			noxServer.SetPlayerAnimFrames(int(c.Args[0]), int(c.Args[1]), int(c.Args[2]))
		},
	}))
	side.Globals = append(side.Globals,
		golden.Var(0x84EA04, &frameVal),
		golden.Var(0x85B3FC, &tickRateVal),
		golden.Var(0x62EFD0, &rngIdx),
	)
	return side
}

// worldFuncs adds the OpenNox world initializers to a function table.
func worldFuncs(t *testing.T, m map[uint32]func(*golden.GoCall)) map[uint32]func(*golden.GoCall) {
	m[vaWallsInit] = func(c *golden.GoCall) {
		noxServer.Walls.ResetDefs()
		diffRegisterWallDef(t, noxServer, "SolidWall", 0)
		c.EAX = uint32(noxServer.Walls.Init())
	}
	m[vaMapIndexInit] = func(c *golden.GoCall) { noxServer.Map.Init(); c.EAX = 1 }
	return m
}

func TestGoldenMovementVelocity(t *testing.T) {
	golden.RequireData(t)
	for _, c := range velocityCases() {
		t.Run(c.name, func(t *testing.T) {
			p := velocityProgram(c)
			n := 0
			for _, s := range c.steps {
				n += s.ticks
			}
			fields := make([]golden.Field, n)
			mask := map[int][][2]int{}
			for i := range fields {
				fields[i] = objField(c.name)
				mask[i] = callbackMask
			}
			res := golden.Check{Program: p, Setup: velocitySide, Fields: fields, Mask: mask}.Compare(t)
			t.Logf("%s: %d ticks, %d calls, %d states compared, %d differ", c.name, n, res.Calls, res.Reads, res.Mismatches)
			if golden.IsWorker() {
				return
			}
			// Verify the intended gameplay transition occurred on Game.exe.
			var reads [][]byte
			for _, r := range (golden.Machine{}).Run(t, p) {
				if r.Kind == "read" {
					reads = append(reads, r.Data)
				}
			}
			readF := func(idx, off int) float32 {
				return math.Float32frombits(binary.LittleEndian.Uint32(reads[idx][off : off+4]))
			}
			last := len(reads) - 1
			switch c.name {
			case "idle", "held", "frozen flag":
				if readF(last, 64) != c.pos.X || readF(last, 68) != c.pos.Y {
					t.Errorf("%s moved unexpectedly: (%v,%v) -> (%v,%v)", c.name, c.pos.X, c.pos.Y, readF(last, 64), readF(last, 68))
				}
			case "start east":
				if !(readF(last, 80) > 0 && readF(last, 64) > c.pos.X) {
					t.Errorf("start east did not advance: vel=%v pos=%v", readF(last, 80), readF(last, 64))
				}
			case "start and stop":
				peak := math.Abs(float64(readF(3, 84)))
				end := math.Abs(float64(readF(last, 84)))
				if !(peak > 1 && end < peak*0.25) {
					t.Errorf("start and stop did not decay: peak=%v end=%v", peak, end)
				}
			case "diagonal":
				if !(readF(0, 80) > 0 && readF(0, 84) > 0 && readF(last, 68) > c.pos.Y) {
					t.Errorf("diagonal did not move on both axes")
				}
			}
			if c.trans != nil {
				goldenObserve(t, c.scene, 1, res, c.trans...)
			}
		})
	}
}

// TestGoldenMovementCollision exercises wall blocking during velocity integration,
// circle-circle object collision repulsion, height/gravity fall & bounce, and
// player action state transitions against Game.exe.
func TestGoldenMovementCollision(t *testing.T) {
	golden.RequireData(t)

	t.Run("wall-block", func(t *testing.T) {
		p := golden.NewProgram()
		obj := uint32(golden.ArenaBase + 0x1000)
		for i := uint32(0); i < 10; i++ {
			p.WriteU32(vaFlameTypes+4*i, 0xffff)
		}
		var o server.Object
		o.ObjFlags = object.FlagActive | object.FlagNoCollide
		o.PosVec = types.Pointf{X: 2315, Y: 2311}
		o.NewPos, o.PrevPos = o.PosVec, o.PosVec
		o.Float28 = 0.5
		o.Mass = 10
		o.NetCode = 9
		o.TypeInd = 1
		p.Write(obj, objBytes(&o))
		p.WriteU32(vaCollideHead, obj, obj)
		emptyWorld(p)
		// Place a solid wall immediately east at grid (101, 100) (X=2323..2346).
		p.CallVoid(vaWallCreate, 101, 100)
		var fields []golden.Field
		mask := map[int][][2]int{}
		for tick := uint32(0); tick < 6; tick++ {
			p.Mark(tick)
			p.WriteF32(obj+88, 6, 0) // push hard east into the wall
			for j := 0; j < 5; j++ {
				p.CallVoid(vaUpdateVelocity, math.Float32bits(0.2))
			}
			p.Read(obj, objSize)
			mask[len(fields)] = callbackMask
			fields = append(fields, objField("wall-walker"))
			p.Copy(obj+72, obj+56, 8)
			p.Copy(obj+56, obj+64, 8)
		}
		res := golden.Check{
			Program: p,
			Setup:   velocitySide,
			Fields:  fields,
			Mask:    mask,
		}.Compare(t)
		if golden.IsWorker() {
			return
		}
		// Confirm on Game.exe trace that the wall actually stopped the unit before X=2323.
		var reads [][]byte
		for _, r := range (golden.Machine{}).Run(t, p) {
			if r.Kind == "read" {
				reads = append(reads, r.Data)
			}
		}
		lastX := math.Float32frombits(binary.LittleEndian.Uint32(reads[len(reads)-1][64:68]))
		if !(lastX > 2315 && lastX < 2346) {
			t.Fatalf("wall did not block unit inside wall cell (2323..2346): final NewPos.X=%v", lastX)
		}
		t.Logf("wall-block: 6 ticks, final NewPos.X=%v (blocked by wall at grid 101,100)", lastX)
		goldenObserve(t, "move.collision", 1, res, "wall-blocked")
	})

	t.Run("circle-wall", func(t *testing.T) {
		// Exercises sub_54FEF0 -> sub_54FFC0 -> sub_550280 / sub_5502F0 -> sub_550380
		// with FlagNoCollide OFF and real circle radius (13.0) across multiple wall
		// directions (NW-SE, NE-SW, cross, corners) so x87 chop wall repulsion and
		// velocity projection are verified bit-for-bit against Game.exe.
		p := golden.NewProgram()
		obj := uint32(golden.ArenaBase + 0x1000)
		for i := uint32(0); i < 10; i++ {
			p.WriteU32(vaFlameTypes+4*i, 0xffff)
		}
		emptyWorld(p)
		p.CallVoid(vaAllocHitArray)
		type wallCase struct {
			name  string
			dir   byte
			wx    uint32
			wy    uint32
			pos   types.Pointf
			force types.Pointf
		}
		cases := []wallCase{
			{name: "dir0-nwse", dir: 0, wx: 100, wy: 100, pos: types.Pointf{X: 2304.5, Y: 2317.25}, force: types.Pointf{X: 4.5, Y: -3.25}},
			{name: "dir1-nesw", dir: 1, wx: 105, wy: 100, pos: types.Pointf{X: 2420.25, Y: 2306.75}, force: types.Pointf{X: 3.75, Y: 4.1}},
			{name: "dir2-cross", dir: 2, wx: 110, wy: 100, pos: types.Pointf{X: 2532.0, Y: 2318.5}, force: types.Pointf{X: 4.2, Y: -2.8}},
			{name: "dir3-corner", dir: 3, wx: 115, wy: 100, pos: types.Pointf{X: 2648.75, Y: 2315.5}, force: types.Pointf{X: 3.3, Y: -3.1}},
			{name: "dir7-half", dir: 7, wx: 120, wy: 100, pos: types.Pointf{X: 2763.5, Y: 2316.25}, force: types.Pointf{X: 4.0, Y: -3.5}},
			{name: "dir9-half", dir: 9, wx: 125, wy: 100, pos: types.Pointf{X: 2880.25, Y: 2308.5}, force: types.Pointf{X: 3.5, Y: 3.8}},
		}
		for _, wc := range cases {
			p.CallVoid(vaWallCreate, wc.wx, wc.wy)
			p.SaveRet(0)
			p.WriteReg(0, 0, []byte{wc.dir, 0, 0, 0, 0})
		}
		var fields []golden.Field
		mask := map[int][][2]int{}
		for ci, wc := range cases {
			var o server.Object
			o.ObjFlags = object.FlagActive
			o.PosVec = wc.pos
			o.NewPos, o.PrevPos = wc.pos, wc.pos
			o.Float28 = 0.5
			o.Mass = 50
			o.NetCode = uint32(100 + ci)
			o.TypeInd = 1
			o.Shape.Kind = server.ShapeKindCircle
			o.Shape.Circle.R = 13.0
			o.UpdateCollider(o.PosVec)
			p.Write(obj, objBytes(&o))
			p.WriteU32(vaCollideHead, obj, obj)
			for tick := uint32(0); tick < 8; tick++ {
				p.Mark(uint32(ci*100) + tick)
				p.WriteF32(obj+88, wc.force.X, wc.force.Y)
				for j := 0; j < 5; j++ {
					p.CallVoid(vaUpdateVelocity, math.Float32bits(0.2))
				}
				p.Read(obj, objSize)
				mask[len(fields)] = callbackMask
				fields = append(fields, objField(wc.name))
				p.Copy(obj+72, obj+56, 8)
				p.Copy(obj+56, obj+64, 8)
			}
		}
		res := golden.Check{Program: p, Setup: velocitySide, Fields: fields, Mask: mask}.Compare(t)
		if golden.IsWorker() {
			return
		}
		// Verify wall repulsion actually occurred on Game.exe (non-zero Pos24).
		var reads [][]byte
		for _, r := range (golden.Machine{}).Run(t, p) {
			if r.Kind == "read" {
				reads = append(reads, r.Data)
			}
		}
		contacts := 0
		for _, rd := range reads {
			if binary.LittleEndian.Uint32(rd[96:100]) != 0 || binary.LittleEndian.Uint32(rd[100:104]) != 0 {
				contacts++
			}
		}
		if contacts == 0 {
			t.Fatalf("circle-wall produced zero wall repulsion contacts across %d reads", len(reads))
		}
		t.Logf("circle-wall: %d wall directions x 8 ticks, %d wall-contact reads matched Game.exe bit-for-bit", len(cases), contacts)
		goldenObserve(t, "move.collision", len(cases), res, "wall-blocked", "collision-response")
	})

	t.Run("shapes-door-box", func(t *testing.T) {
		p := golden.NewProgram()
		const (
			u1     = golden.ArenaBase + 0x1000
			u2     = golden.ArenaBase + 0x1400
			door   = golden.ArenaBase + 0x1800
			doorUD = golden.ArenaBase + 0x2000
		)
		emptyWorld(p)
		p.CallVoid(vaAllocHitArray)
		var fields []golden.Field
		mask := map[int][][2]int{}

		// 1. Circle vs Box (0x54AD50) with non-trivial velocities and diagonal overlap.
		var c1, b1 server.Object
		c1.ObjFlags, b1.ObjFlags = object.FlagActive, object.FlagActive
		c1.PosVec, c1.NewPos, c1.VelVec = types.Pointf{X: 300.3, Y: 305.7}, types.Pointf{X: 300.3, Y: 305.7}, types.Pointf{X: 3.7, Y: -2.1}
		b1.PosVec, b1.NewPos, b1.VelVec = types.Pointf{X: 315.1, Y: 312.4}, types.Pointf{X: 315.1, Y: 312.4}, types.Pointf{X: -1.3, Y: 0.9}
		c1.Mass, b1.Mass = 35, 50
		c1.Shape.Kind, c1.Shape.Circle.R = server.ShapeKindCircle, 13.0
		b1.Shape.Kind = server.ShapeKindBox
		b1.Shape.Box.W, b1.Shape.Box.H = 24, 24
		b1.Shape.Box.Calc()
		c1.NetCode, b1.NetCode = 201, 202
		p.Mark(1)
		p.Write(u1, objBytes(&c1))
		p.Write(u2, objBytes(&b1))
		p.CallVoid(vaCircleBoxCollide, u1, u2, 0)
		p.Read(u1, objSize)
		mask[len(fields)] = callbackMask
		fields = append(fields, objField("circle-box.u1"))

		// 2. Box vs Box (0x550F80) with rotated box overlap.
		var b2, b3 server.Object
		b2.ObjFlags, b3.ObjFlags = object.FlagActive, object.FlagActive
		b2.PosVec, b2.NewPos = types.Pointf{X: 500.25, Y: 504.75}, types.Pointf{X: 500.25, Y: 504.75}
		b3.PosVec, b3.NewPos = types.Pointf{X: 511.6, Y: 510.2}, types.Pointf{X: 511.6, Y: 510.2}
		b2.Mass, b3.Mass = 40, 40
		b2.Shape.Kind, b3.Shape.Kind = server.ShapeKindBox, server.ShapeKindBox
		b2.Shape.Box.W, b2.Shape.Box.H = 24, 24
		b2.Shape.Box.Calc()
		b3.Shape.Box.W, b3.Shape.Box.H = 24, 24
		b3.Shape.Box.Calc()
		b2.NetCode, b3.NetCode = 203, 204
		p.Mark(2)
		p.Write(u1, objBytes(&b2))
		p.Write(u2, objBytes(&b3))
		p.CallVoid(vaBoxBoxCollide, u1, u2)
		p.Read(u1, objSize)
		mask[len(fields)] = callbackMask
		fields = append(fields, objField("box-box.u1"))

		// 3. Circle vs Door (0x5488B0) with non-zero velocity & repulsion.
		var dObj, uDoor server.Object
		dObj.ObjClass, dObj.ObjFlags = object.ClassDoor, object.FlagActive
		dObj.PosVec, dObj.NewPos = types.Pointf{X: 700, Y: 700}, types.Pointf{X: 700, Y: 700}
		dObj.NetCode = 205
		uDoor.ObjFlags = object.FlagActive
		uDoor.PosVec, uDoor.NewPos, uDoor.VelVec = types.Pointf{X: 708.5, Y: 695.25}, types.Pointf{X: 708.5, Y: 695.25}, types.Pointf{X: -3.25, Y: 2.75}
		uDoor.Mass = 50
		uDoor.Shape.Kind, uDoor.Shape.Circle.R = server.ShapeKindCircle, 13.0
		uDoor.NetCode = 206
		p.Mark(3)
		p.Fill(doorUD, 64, 0)
		p.WriteU32(doorUD+0, 32)  // Direction
		p.WriteU32(doorUD+4, 4)   // Angle
		p.WriteU32(doorUD+8, 4)   // TargetAngle
		p.Write(door, objBytes(&dObj))
		p.WriteU32(door+748, doorUD)
		p.Write(u1, objBytes(&uDoor))
		p.CallVoid(vaCircleDoorCollide, door, u1, 1)
		p.Read(u1, objSize)
		mask[len(fields)] = callbackMask
		fields = append(fields, objField("circle-door.u1"))
		p.Read(doorUD, 64)
		fields = append(fields, wordsField("circle-door.doorUD"))

		// 4. Box vs Wall (0x5504B0 -> sub_550580).
		p.CallVoid(vaWallCreate, 130, 100)
		p.SaveRet(0)
		p.WriteReg(0, 0, []byte{0, 0, 0, 0, 0}) // NW-SE wall at X=2990..3013, Y=2300..2323
		var bw server.Object
		bw.ObjFlags = object.FlagActive
		bw.PosVec, bw.NewPos, bw.PrevPos = types.Pointf{X: 2997.25, Y: 2314.75}, types.Pointf{X: 2997.25, Y: 2314.75}, types.Pointf{X: 2992.0, Y: 2319.0}
		bw.VelVec = types.Pointf{X: 2.5, Y: -2.25}
		bw.Mass = 40
		bw.Shape.Kind = server.ShapeKindBox
		bw.Shape.Box.W, bw.Shape.Box.H = 20, 20
		bw.Shape.Box.Calc()
		bw.UpdateCollider(bw.PosVec)
		bw.NetCode = 207
		p.Mark(4)
		p.Write(u1, objBytes(&bw))
		p.CallVoid(vaBoxWallCollide, u1)
		p.Read(u1, objSize)
		mask[len(fields)] = callbackMask
		fields = append(fields, objField("box-wall.u1"))

		res := golden.Check{Program: p, Setup: velocitySide, Fields: fields, Mask: mask}.Compare(t)
		t.Logf("shapes-door-box: 4 collision shape routines compared, %d calls and %d reads matched Game.exe", res.Calls, res.Reads)
	})

	t.Run("player-update-4F8460", func(t *testing.T) {
		// Calls Game.exe 0x4F8460 (unitUpdatePlayerImplA + ImplB) directly across
		// walking (<100px), running (>100px), and multiple non-cardinal directions
		// to verify x87 53-bit chop movement force, SpeedCur doubling, and walk/run
		// distance threshold bit-for-bit against OpenNox.
		p := golden.NewProgram()
		const (
			uAddr = golden.ArenaBase + 0x1000
			plUD  = golden.ArenaBase + 0x2000
			plRec = golden.ArenaBase + 0x3000
		)
		emptyWorld(p)
		p.WriteU32(0x84EA04, 100) // gameFrame = 100
		p.WriteU32(0x85B3FC, 30)  // tickRate = 30
		p.WriteU32(0x62EFD0, 17)  // Rand.Logic.Index = 17
		p.CallVoid(vaSetPlayerAnimFrames, 4, 12, 1) // walk: 12 frames, div 1
		p.CallVoid(vaSetPlayerAnimFrames, 6, 12, 1) // run: 12 frames, div 1
		p.Fill(plUD, 0x200, 0)
		p.Fill(plRec, 0x1300, 0)
		p.WriteU32(plUD+0x114, plRec)      // ud.Player = plRec
		p.WriteU32(plRec+0x808, uAddr)     // pl.PlayerUnit = uAddr
		p.Write(plRec+0x810, []byte{0})    // pl.PlayerInd = 0
		p.WriteU32(plRec+0xe60, 0x10)      // pl.Field3680 = 0x10 (input enabled)

		type moveCase struct {
			name    string
			state   byte
			dir     uint16
			speed   float32
			pos     types.Pointf
			cursorX int32
			cursorY int32
		}
		cases := []moveCase{
			{name: "walk-diag-47", state: 0, dir: 47, speed: 3.0, pos: types.Pointf{X: 1000.25, Y: 1000.75}, cursorX: 1040, cursorY: 1040},
			{name: "run-diag-47", state: 0, dir: 47, speed: 3.0, pos: types.Pointf{X: 1000.25, Y: 1000.75}, cursorX: 1200, cursorY: 1200},
			{name: "run-state5-19", state: 5, dir: 19, speed: 2.35, pos: types.Pointf{X: 500.125, Y: 600.375}, cursorX: 510, cursorY: 610},
			{name: "walk-near-100px", state: 0, dir: 113, speed: 2.7, pos: types.Pointf{X: 1000.0, Y: 1000.0}, cursorX: 1060, cursorY: 1080},
			{name: "run-over-100px", state: 0, dir: 113, speed: 2.7, pos: types.Pointf{X: 1000.0, Y: 1000.0}, cursorX: 1061, cursorY: 1080},
			{name: "run-diag-211", state: 5, dir: 211, speed: 1.9, pos: types.Pointf{X: 2300.5, Y: 2300.5}, cursorX: 2100, cursorY: 2050},
		}
		var fields []golden.Field
		mask := map[int][][2]int{}
		for i, c := range cases {
			var o server.Object
			o.ObjClass = object.ClassPlayer
			o.ObjFlags = object.FlagActive
			o.NetCode = uint32(300 + i)
			o.PosVec, o.NewPos, o.PrevPos = c.pos, c.pos, c.pos
			o.SpeedBase, o.SpeedCur = c.speed, c.speed
			o.Direction1, o.Direction2 = server.Dir16(c.dir), server.Dir16(c.dir)
			o.Mass = 50
			p.Mark(uint32(i))
			p.Write(uAddr, objBytes(&o))
			p.WriteU32(uAddr+748, plUD)
			p.Write(plUD+0x58, []byte{c.state})
			p.WriteU32(plRec+0x8ec, uint32(c.cursorX), uint32(c.cursorY))
			p.CallVoid(vaPlayerUpdateImpl, uAddr)
			p.Read(uAddr, objSize)
			mask[len(fields)] = callbackMask
			fields = append(fields, objField(c.name))
		}
		res := golden.Check{Program: p, Setup: velocitySide, Fields: fields, Mask: mask}.Compare(t)
		t.Logf("player-update-4F8460: %d movement force cases matched Game.exe bit-for-bit", len(cases))
		goldenObserve(t, "move.start", len(cases), res, "velocity-from-force")
	})

	t.Run("circle-circle", func(t *testing.T) {
		p := golden.NewProgram()
		u1 := uint32(golden.ArenaBase + 0x1000)
		u2 := uint32(golden.ArenaBase + 0x1400)
		emptyWorld(p)
		p.CallVoid(vaAllocHitArray)
		type pair struct {
			name   string
			p1, p2 types.Pointf
			v1, v2 types.Pointf
			r1, r2 float32
			f1, f2 object.Flags
		}
		pairs := []pair{
			{name: "overlap-east", p1: types.Pointf{X: 100, Y: 100}, p2: types.Pointf{X: 112, Y: 100}, v1: types.Pointf{X: 4}, r1: 10, r2: 10, f1: object.FlagActive, f2: object.FlagActive},
			{name: "overlap-diagonal", p1: types.Pointf{X: 200, Y: 200}, p2: types.Pointf{X: 208, Y: 208}, v1: types.Pointf{X: 3, Y: 2}, v2: types.Pointf{X: -1, Y: 1}, r1: 10, r2: 10, f1: object.FlagActive, f2: object.FlagActive},
			{name: "separated-miss", p1: types.Pointf{X: 100, Y: 100}, p2: types.Pointf{X: 140, Y: 100}, r1: 10, r2: 10, f1: object.FlagActive, f2: object.FlagActive},
			{name: "no-push-flag", p1: types.Pointf{X: 100, Y: 100}, p2: types.Pointf{X: 105, Y: 100}, r1: 10, r2: 10, f1: object.FlagActive | 0x8, f2: object.FlagActive},
		}
		var fields []golden.Field
		mask := map[int][][2]int{}
		for i, c := range pairs {
			var o1, o2 server.Object
			o1.ObjFlags, o2.ObjFlags = c.f1, c.f2
			o1.PosVec, o1.NewPos, o1.VelVec = c.p1, c.p1, c.v1
			o2.PosVec, o2.NewPos, o2.VelVec = c.p2, c.p2, c.v2
			o1.Mass, o2.Mass = 20, 30
			o1.Shape.Kind, o2.Shape.Kind = server.ShapeKindCircle, server.ShapeKindCircle
			o1.Shape.Circle.R, o2.Shape.Circle.R = c.r1, c.r2
			o1.NetCode, o2.NetCode = uint32(10+2*i), uint32(11+2*i)
			p.Mark(uint32(i))
			p.Write(u1, objBytes(&o1))
			p.Write(u2, objBytes(&o2))
			p.CallVoid(vaCircleCollide, u1, u2)
			p.Read(u1, objSize)
			mask[len(fields)] = callbackMask
			fields = append(fields, objField(c.name+".u1"))
			p.Read(u2, objSize)
			mask[len(fields)] = callbackMask
			fields = append(fields, objField(c.name+".u2"))
		}
		res := golden.Check{Program: p, Setup: velocitySide, Fields: fields, Mask: mask}.Compare(t)
		if golden.IsWorker() {
			return
		}
		var reads [][]byte
		for _, r := range (golden.Machine{}).Run(t, p) {
			if r.Kind == "read" {
				reads = append(reads, r.Data)
			}
		}
		// Case 0 (overlap-east): u1 receives negative X repulsion force in Pos24 (+96).
		repX := math.Float32frombits(binary.LittleEndian.Uint32(reads[0][96:100]))
		if !(repX < 0) {
			t.Fatalf("overlap-east produced no repulsion force: Pos24.X=%v", repX)
		}
		// Case 2 (separated-miss): u1 Pos24 stays 0.
		missX := math.Float32frombits(binary.LittleEndian.Uint32(reads[4][96:100]))
		if missX != 0 {
			t.Fatalf("separated-miss produced unexpected repulsion: Pos24.X=%v", missX)
		}
		t.Logf("circle-circle: %d pairs, overlap repulsion=%v, miss=%v", len(pairs), repX, missX)
		goldenObserve(t, "move.collision", len(pairs), res, "collision-response")
	})

	t.Run("height-and-action", func(t *testing.T) {
		p := golden.NewProgram()
		const (
			uDrop   = golden.ArenaBase + 0x1000
			uBounce = golden.ArenaBase + 0x1400
			uPlayer = golden.ArenaBase + 0x1800
			plUD    = golden.ArenaBase + 0x4000
			plRec   = golden.ArenaBase + 0x5000
		)
		emptyWorld(p)
		// Falling object: starts at Z=15 with upward vel +2, falls under gravity until Z=0.
		var drop server.Object
		drop.ObjClass = object.ClassPlayer
		drop.ObjFlags = object.FlagActive
		drop.PosVec = types.Pointf{X: 1000, Y: 1000}
		drop.NewPos = drop.PosVec
		drop.ZVal = 15
		drop.Field27 = 2
		drop.NetCode = 50
		p.Write(uDrop, objBytes(&drop))
		// Bouncing item: FlagBounce (0x800000) with elasticity Field29=8.0.
		var bounce server.Object
		bounce.ObjClass = object.ClassPlayer
		bounce.ObjFlags = object.FlagActive | 0x800000
		bounce.PosVec = types.Pointf{X: 1100, Y: 1000}
		bounce.NewPos = bounce.PosVec
		bounce.ZVal = 10
		bounce.Field27 = -5
		bounce.Field29 = math.Float32bits(8.0)
		bounce.NetCode = 51
		p.Write(uBounce, objBytes(&bounce))
		// Player unit for action state transitions (nox_xxx_playerSetState_4FA020).
		var pl server.Object
		pl.ObjClass = object.ClassPlayer
		pl.ObjFlags = object.FlagActive
		pl.PosVec = types.Pointf{X: 1200, Y: 1000}
		pl.NewPos = pl.PosVec
		pl.NetCode = 52
		p.Write(uPlayer, objBytes(&pl))
		p.Fill(plUD, 0x200, 0)
		p.Fill(plRec, 0x1300, 0)
		p.WriteU32(uPlayer+748, plUD)
		p.WriteU32(plUD+276, plRec)
		var fields []golden.Field
		mask := map[int][][2]int{}
		for tick := uint32(0); tick < 10; tick++ {
			p.Mark(tick)
			p.CallVoid(vaUpdateFall, uDrop)
			p.CallVoid(vaUpdateFall, uBounce)
			p.Read(uDrop, objSize)
			mask[len(fields)] = callbackMask
			fields = append(fields, objField("drop"))
			p.Read(uBounce, objSize)
			mask[len(fields)] = callbackMask
			fields = append(fields, objField("bounce"))
		}
		for i, st := range []uint32{0, 5, 1, 13, 0} {
			p.Mark(100 + uint32(i))
			p.Call(vaPlayerSetState, uPlayer, st)
			p.Read(plUD, 0x200)
			fields = append(fields, wordsField("state"))
		}
		res := golden.Check{Program: p, Setup: velocitySide, Fields: fields, Mask: mask}.Compare(t)
		if golden.IsWorker() {
			return
		}
		var reads [][]byte
		for _, r := range (golden.Machine{}).Run(t, p) {
			if r.Kind == "read" {
				reads = append(reads, r.Data)
			}
		}
		finalDropZ := math.Float32frombits(binary.LittleEndian.Uint32(reads[18][104:108]))
		if finalDropZ != 0 {
			t.Fatalf("falling unit did not land at Z=0: got %v", finalDropZ)
		}
		t.Logf("height-and-action: 10 fall/bounce ticks + 5 player state transitions matched Game.exe")
		goldenObserve(t, "move.collision", 3, res, "height-fall-land", "player-action-state")
	})

	// Support-object physics: standing on an elevator platform (0x551AE0),
	// horizontal blocking against a raised platform, elevator shaft support
	// vs pit-fall initiation (0x551C40), and pit-fall pull/teleport in
	// updateFallLogic (0x51B870).
	t.Run("support-object", func(t *testing.T) {
		p := golden.NewProgram()
		const (
			uElev    = golden.ArenaBase + 0x1000
			uShaft   = golden.ArenaBase + 0x1400
			uRider   = golden.ArenaBase + 0x1800
			uBlocked = golden.ArenaBase + 0x1C00
			uFaller  = golden.ArenaBase + 0x2000
			udElev   = golden.ArenaBase + 0x4000
			udShaft  = golden.ArenaBase + 0x4100
			udFaller = golden.ArenaBase + 0x4400
			plFaller = golden.ArenaBase + 0x5000
		)
		emptyWorld(p)
		p.CallVoid(vaAllocHitArray)
		// Mark elevator exclusion type IDs initialized (4 dummy IDs + init=1) so neither side looks up thing.bin names.
		p.WriteU32(vaElevTypesInit, 0xffff, 0xffff, 0xffff, 0xffff, 1)

		var elev, shaft, rider, blocked, faller server.Object
		// Elevator platform at (1000, 1000), box 40x40 (LeftBottom=-20, RightTop=+20).
		elev.ObjClass = object.ClassElevator
		elev.ObjFlags = object.FlagActive
		elev.TypeInd = 10
		elev.NetCode = 60
		elev.PosVec = types.Pointf{X: 1000, Y: 1000}
		elev.NewPos = elev.PosVec
		elev.Shape.Kind = server.ShapeKindBox
		elev.Shape.Box.W, elev.Shape.Box.H = 40, 40
		elev.Shape.Box.Calc()
		// Shaft at (1200, 1000), box 40x40, linked to elev.
		shaft = elev
		shaft.ObjClass = object.ClassElevatorShaft
		shaft.TypeInd = 11
		shaft.NetCode = 61
		shaft.PosVec = types.Pointf{X: 1200, Y: 1000}
		shaft.NewPos = shaft.PosVec

		// Rider standing on elevator platform at Z=16 while platform Field_4=12 (|16-12|<=10).
		rider.ObjClass = object.ClassPlayer
		rider.ObjFlags = object.FlagActive
		rider.TypeInd = 1
		rider.NetCode = 62
		rider.Mass = 50
		rider.PosVec = types.Pointf{X: 1005, Y: 1002}
		rider.NewPos = rider.PosVec
		rider.ZVal = 16
		rider.Field27 = -3
		rider.Shape.Kind = server.ShapeKindCircle
		rider.Shape.Circle.R, rider.Shape.Circle.R2 = 10, 100

		// Blocked unit colliding horizontally with raised platform (Field_4=30 > Z=0).
		blocked = rider
		blocked.NetCode = 63
		blocked.PosVec = types.Pointf{X: 975, Y: 1000}
		blocked.NewPos = blocked.PosVec
		blocked.ZVal = 0
		blocked.Field27 = 0

		// Faller over the shaft at (1205, 1003), Z=0.
		faller = rider
		faller.NetCode = 64
		faller.PosVec = types.Pointf{X: 1205, Y: 1003}
		faller.NewPos = faller.PosVec
		faller.ZVal = 0
		faller.Field27 = 0

		p.Write(uElev, objBytes(&elev))
		p.Write(uShaft, objBytes(&shaft))
		p.Write(uRider, objBytes(&rider))
		p.Write(uBlocked, objBytes(&blocked))
		p.Write(uFaller, objBytes(&faller))
		p.Fill(udElev, 20, 0)
		p.Fill(udShaft, 20, 0)
		// ElevatorUpdateData: +0 Field_0, +4 Target, +8 Field_2, +12 Field_3, +16 Field_4 (height).
		p.WriteU32(udElev, 0, uShaft, 0, 0, 12)
		p.WriteU32(udShaft, 0, uElev, 0, 0, 0)
		p.WriteU32(uElev+748, udElev)
		p.WriteU32(uShaft+748, udShaft)
		p.Fill(udFaller, 0x200, 0)
		p.Fill(plFaller, 0x1300, 0)
		p.WriteU32(uFaller+748, udFaller)
		p.WriteU32(udFaller+276, plFaller)

		var fields []golden.Field
		mask := map[int][][2]int{}

		// Step 0: rider supported by elevator platform (Field_4=12 -> Z=16, Flag 0x100000 set, Field27=0),
		// then updateFallLogic keeps rider supported at Z=16 without falling.
		p.Mark(0)
		p.CallVoid(vaElevatorCollide, uElev, uRider, 1)
		p.CallVoid(vaUpdateFall, uRider)
		p.Read(uRider, objSize)
		mask[len(fields)] = callbackMask
		fields = append(fields, objField("rider_supported"))

		// Step 1: raise elevator to Field_4=30; blocked unit at Z=0 hits side of platform (circle-vs-box).
		p.Mark(1)
		p.WriteU32(udElev+16, 30)
		p.CallVoid(vaElevatorCollide, uElev, uBlocked, 1)
		p.Read(uBlocked, objSize)
		mask[len(fields)] = callbackMask
		fields = append(fields, objField("blocked_by_elev"))

		// Step 2: shaft with elevator at top (Field_4=64 -> v10=0): faller supported at Z=4 with 0x100000.
		p.Mark(2)
		p.WriteU32(udElev+16, 64)
		p.CallVoid(vaElevatorShaftCollide, uShaft, uFaller)
		p.Read(uFaller, objSize)
		mask[len(fields)] = callbackMask
		fields = append(fields, objField("shaft_supported"))

		// Step 3: drop elevator to bottom (Field_4=0 -> v10=-64): shaft sets pit-fall flag 0x40000,
		// Pos39=shaft.NewPos, Field41/42=elev.NewPos; 12 ticks of updateFallLogic pull faller toward
		// shaft center, drop Z below -50, clear 0x40000, raise Z to 90, and move to elevator pos!
		p.Mark(3)
		p.WriteU32(uFaller+16, uint32(object.FlagActive)) // clear 0x100000 so faller drops
		p.WriteF32(uFaller+104, 0)
		p.WriteU32(udElev+16, 0)
		p.CallVoid(vaElevatorShaftCollide, uShaft, uFaller)
		for tick := 0; tick < 12; tick++ {
			p.CallVoid(vaUpdateFall, uFaller)
		}
		p.Read(uFaller, objSize)
		mask[len(fields)] = callbackMask
		fields = append(fields, objField("shaft_pitfall_landed"))

		res := golden.Check{Program: p, Setup: velocitySide, Fields: fields, Mask: mask}.Compare(t)
		if golden.IsWorker() {
			return
		}
		var reads [][]byte
		for _, r := range (golden.Machine{}).Run(t, p) {
			if r.Kind == "read" {
				reads = append(reads, r.Data)
			}
		}
		riderFlags := binary.LittleEndian.Uint32(reads[0][16:20])
		riderZ := math.Float32frombits(binary.LittleEndian.Uint32(reads[0][104:108]))
		shaftFlags := binary.LittleEndian.Uint32(reads[2][16:20])
		landedFlags := binary.LittleEndian.Uint32(reads[3][16:20])
		landedZ := math.Float32frombits(binary.LittleEndian.Uint32(reads[3][104:108]))
		landedX := math.Float32frombits(binary.LittleEndian.Uint32(reads[3][56:60]))
		if riderFlags&0x100000 == 0 || riderZ != 16 {
			t.Fatalf("rider not supported on elevator: flags=%#x Z=%v", riderFlags, riderZ)
		}
		if shaftFlags&0x100000 == 0 {
			t.Fatalf("faller not supported at top of shaft: flags=%#x", shaftFlags)
		}
		if landedFlags&0x40000 != 0 || landedZ != 79 || landedX != 1000 {
			t.Fatalf("shaft pitfall did not complete teleport to elevator: flags=%#x Z=%v X=%v", landedFlags, landedZ, landedX)
		}
		t.Logf("support-object: elevator support (Z=%v), side block, shaft support, and 12-tick pit-fall teleport (X=%v Z=%v) matched Game.exe",
			riderZ, landedX, landedZ)
		goldenObserve(t, "move.collision", 4, res, "support-object")
	})
}
