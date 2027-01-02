//go:build linux && 386 && !server

package opennox

import (
	"encoding/binary"
	"image"
	"math"
	"testing"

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
	vaCircleCollide  = 0x550D00           // nox_xxx_collisionCheckCircleCircle_550D00
	vaUpdateFall     = 0x51B870           // nox_xxx_updateFallLogic_51B870
	vaPlayerSetState = 0x4FA020           // nox_xxx_playerSetState_4FA020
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

// velocityTickSnap holds predicted float32 bits for PosVec, NewPos, PrevPos, VelVec.
type velocityTickSnap struct {
	pos, newPos, prevPos, vel [2]uint32
}

// velocityModel reproduces 0x5118A0 across ticks for either Game.exe (x87 53-bit
// intermediate precision on X/Y velocity & NewPos integration) or OpenNox (float32
// intermediate rounding in globals295.go).
func velocityModel(c velocityCase, orig bool) []velocityTickSnap {
	var out []velocityTickSnap
	pos, newPos, prevPos := c.pos, c.pos, c.pos
	var vel types.Pointf
	const step = float32(0.2)
	held := c.buffs&((1<<5)|(1<<25)|(1<<28)) != 0
	frozen := uint8(c.flags)&2 != 0
	for _, st := range c.steps {
		for i := 0; i < st.ticks; i++ {
			force := st.force
			for j := 0; j < 5; j++ {
				if frozen {
					vel = types.Pointf{}
				} else if orig {
					var ax float64
					var ay float32
					if !held {
						ax = float64(force.X)
						ay = float32(float64(force.Y))
					}
					ax -= float64(c.damp) * float64(vel.X)
					ay = float32(float64(ay) - float64(vel.Y)*float64(c.damp))
					vel.X = float32(ax*float64(step) + float64(vel.X))
					vel.Y = float32(float64(ay)*float64(step) + float64(vel.Y))
					newPos.X = float32(float64(step)*float64(vel.X) + float64(newPos.X))
					newPos.Y = float32(float64(step)*float64(vel.Y) + float64(newPos.Y))
				} else {
					var v4 float64
					var v13 float32
					if !held {
						v4 = float64(force.X)
						v13 = force.Y
					}
					vel.X = vel.X + float32((v4-float64(vel.X*c.damp))*float64(step))
					vel.Y = vel.Y + (v13-vel.Y*c.damp)*step
					newPos.X = step*vel.X + newPos.X
					newPos.Y = step*vel.Y + newPos.Y
				}
			}
			out = append(out, velocityTickSnap{
				pos:     [2]uint32{math.Float32bits(pos.X), math.Float32bits(pos.Y)},
				newPos:  [2]uint32{math.Float32bits(newPos.X), math.Float32bits(newPos.Y)},
				prevPos: [2]uint32{math.Float32bits(prevPos.X), math.Float32bits(prevPos.Y)},
				vel:     [2]uint32{math.Float32bits(vel.X), math.Float32bits(vel.Y)},
			})
			prevPos = pos
			pos = newPos
		}
	}
	return out
}

func knownVelocityRounding(c velocityCase) golden.Known {
	want := velocityModel(c, true)
	got := velocityModel(c, false)
	return golden.Known{
		ID:      "velocity-x87-rounding",
		Explain: "nox_xxx_updateObjectsVelocity_5118A0 keeps intermediate acceleration/step products in x87 53-bit precision in Game.exe, while OpenNox rounds VelVec*Float28 and step*VelVec to float32 before adding",
		Match: func(m golden.Mismatch) bool {
			if m.Read < 0 || m.Read >= len(want) {
				return false
			}
			w, g := want[m.Read], got[m.Read]
			switch m.Offset &^ 3 {
			case 56:
				return m.W == w.pos[0] && m.G == g.pos[0]
			case 60:
				return m.W == w.pos[1] && m.G == g.pos[1]
			case 64:
				return m.W == w.newPos[0] && m.G == g.newPos[0]
			case 68:
				return m.W == w.newPos[1] && m.G == g.newPos[1]
			case 72:
				return m.W == w.prevPos[0] && m.G == g.prevPos[0]
			case 76:
				return m.W == w.prevPos[1] && m.G == g.prevPos[1]
			case 80:
				return m.W == w.vel[0] && m.G == g.vel[0]
			case 84:
				return m.W == w.vel[1] && m.G == g.vel[1]
			}
			return false
		},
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
	return goldenSide(t, worldFuncs(t, map[uint32]func(*golden.GoCall){
		vaUpdateVelocity: func(c *golden.GoCall) { legacy.Nox_xxx_updateObjectsVelocity_5118A0(f32(c.Args[0])) },
		vaWallCreate: func(c *golden.GoCall) {
			wl := noxServer.Walls.CreateAtGrid(image.Pt(int(c.Args[0]), int(c.Args[1])))
			if wl != nil {
				c.EAX = 1
			}
		},
		vaAllocHitArray: func(c *golden.GoCall) { legacy.Nox_xxx_allocHitArray_5486D0() },
		vaCircleCollide: func(c *golden.GoCall) {
			legacy.GoldenCircleCollide_550D00(arenaObj(c.Args[0]), arenaObj(c.Args[1]))
		},
		vaUpdateFall: func(c *golden.GoCall) { legacy.Nox_xxx_updateFallLogic_51B870(arenaObj(c.Args[0])) },
		vaPlayerSetState: func(c *golden.GoCall) {
			if nox_xxx_playerSetState_4FA020(arenaObj(c.Args[0]), server.PlayerState(c.Args[1])) {
				c.EAX = 1
			}
		},
	}))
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
			var known []golden.Known
			want, got := velocityModel(c, true), velocityModel(c, false)
			for i := range want {
				if want[i] != got[i] {
					known = []golden.Known{knownVelocityRounding(c)}
					break
				}
			}
			res := golden.Check{Program: p, Setup: velocitySide, Fields: fields, Mask: mask, Known: known}.Compare(t)
			t.Logf("%s: %d ticks, %d calls, %d states compared, %d differ", c.name, n, res.Calls, res.Reads, res.Mismatches)
			if golden.IsWorker() {
				return
			}
			// Verify the intended gameplay transition occurred on Game.exe.
			first, last := want[0], want[len(want)-1]
			switch c.name {
			case "idle", "held", "frozen flag":
				if f32(last.newPos[0]) != c.pos.X || f32(last.newPos[1]) != c.pos.Y {
					t.Errorf("%s moved unexpectedly: (%v,%v) -> (%v,%v)", c.name, c.pos.X, c.pos.Y, f32(last.newPos[0]), f32(last.newPos[1]))
				}
			case "start east":
				if !(f32(last.vel[0]) > 0 && f32(last.newPos[0]) > c.pos.X) {
					t.Errorf("start east did not advance: vel=%v pos=%v", f32(last.vel[0]), f32(last.newPos[0]))
				}
			case "start and stop":
				peak := math.Abs(float64(f32(want[3].vel[1])))
				end := math.Abs(float64(f32(last.vel[1])))
				if !(peak > 1 && end < peak*0.25) {
					t.Errorf("start and stop did not decay: peak=%v end=%v", peak, end)
				}
			case "diagonal":
				if !(f32(first.vel[0]) > 0 && f32(first.vel[1]) > 0 && f32(last.newPos[1]) > c.pos.Y) {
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
		// Velocity still accrues with the same x87 rounding difference; NewPos stays blocked by the wall.
		res := golden.Check{
			Program: p,
			Setup:   velocitySide,
			Fields:  fields,
			Mask:    mask,
			Known: []golden.Known{{
				ID:      "velocity-x87-rounding-wall",
				Explain: "nox_xxx_updateObjectsVelocity_5118A0 x87 vs float32 1-ULP rounding in VelVec/PosVec before wall block",
				Match: func(m golden.Mismatch) bool {
					if m.Read < 0 {
						return false
					}
					off := m.Offset &^ 3
					if off != 56 && off != 64 && off != 72 && off != 80 {
						return false
					}
					d := int64(m.W) - int64(m.G)
					return d >= -2 && d <= 2
				},
			}},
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
}
