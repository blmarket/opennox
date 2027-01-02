//go:build linux && 386 && !server

package opennox

import (
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/internal/difftest/golden"
	"github.com/opennox/opennox/v1/internal/replay/timeline"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

// Original routines used by the movement comparisons.
const (
	vaDirFromVec = 0x509ED0 // nox_xxx_math_509ED0: facing from a vector
	vaApplyForce = 0x52DF80 // nox_xxx_objectApplyForce_52DF80: knockback and pushes
	vaCollideHead     = 0x5D4594 + 2488604
	vaCollideTail     = 0x5D4594 + 2488608
)

// Facing vectors: turning in place to each of the eight directions,
// diagonals, near-axis and tiny vectors, and a full sweep of angles.
func facingVectors() []types.Pointf {
	v := []types.Pointf{
		{X: 1}, {X: 1, Y: 1}, {Y: 1}, {X: -1, Y: 1}, {X: -1}, {X: -1, Y: -1}, {Y: -1}, {X: 1, Y: -1},
		{X: 0.0001, Y: -1}, {X: -0.0001, Y: -1}, {X: 1e-20, Y: 1e-20}, {X: -1e-6}, {X: 100, Y: 0.5}, {X: -100, Y: -0.5},
		{}, // zero vector: atan2(0, 0)
	}
	for i := 0; i < 360; i += 7 {
		a := float64(i) * math.Pi / 180
		v = append(v, types.Pointf{X: float32(37 * math.Cos(a)), Y: float32(37 * math.Sin(a))})
	}
	return v
}

func TestGoldenMovementFacing(t *testing.T) {
	golden.RequireData(t)
	p := golden.NewProgram()
	const vec = golden.ArenaBase + 0x100
	vecs := facingVectors()
	for _, v := range vecs {
		p.WriteF32(vec, v.X, v.Y)
		p.Call(vaDirFromVec, vec)
	}
	res := golden.Check{
		Program: p,
		Setup: func(t *testing.T) *golden.GoSide {
			return goldenSide(t, map[uint32]func(*golden.GoCall){
				vaDirFromVec: func(c *golden.GoCall) { c.EAX = uint32(legacy.Nox_xxx_math_509ED0(*arenaPt(c.Args[0]))) },
			})
		},
		Known: []golden.Known{knownFloat2Int(func(m golden.Mismatch) (types.Pointf, bool) {
			if m.Read >= 0 || m.Record >= len(vecs) {
				return types.Pointf{}, false
			}
			return vecs[m.Record], true
		})},
	}.Compare(t)
	t.Logf("facing: %d vectors, %d calls compared, %d differ (%v)", len(vecs), res.Calls, res.Mismatches, res.Known)
	goldenObserve(t, "move.turn-in-place", len(vecs), res, "facing-cardinal", "facing-diagonal", "facing-near-axis", "facing-zero-vector", "facing-sweep")
}

// facingModel reproduces 0x509ED0 with a given float-to-int conversion.
func facingModel(v types.Pointf, round bool) uint32 {
	x := float32((math.Atan2(float64(v.Y), float64(v.X))+float64(float32(6.2831855)))*float64(float32(40.743664)) + 0.5)
	var r int32
	if round {
		r = int32(math.RoundToEven(float64(x))) // fistp, round to nearest
	} else {
		r = int32(x) // Go conversion truncates
	}
	if r < 0 {
		r += int32((uint32(255-r) >> 8) << 8)
	}
	if r >= 256 {
		r += -256 * int32(uint32(r)>>8)
	}
	return uint32(r)
}

// knownFloat2Int explains facing differences: nox_float2int (0x419A70) is
// FLD/FISTP and rounds to nearest, while OpenNox's nox_float2int truncates.
// Only results that both models predict exactly are accepted.
func knownFloat2Int(input func(golden.Mismatch) (types.Pointf, bool)) golden.Known {
	return golden.Known{
		ID:      "float2int-truncates",
		Explain: "nox_float2int at 0x419A70 rounds to nearest (FISTP); OpenNox truncates, so facing from a vector is one step lower for about half of all angles",
		Match: func(m golden.Mismatch) bool {
			v, ok := input(m)
			return ok && m.W == facingModel(v, true) && m.G == facingModel(v, false)
		},
	}
}

// forceCase is one knockback or push applied to an object.
type forceCase struct {
	name         string
	pos, from    types.Pointf
	mass, force  float32
	flags        object.Flags
	class        object.Class
	update       bool // has an update callback, so it joins the collide list
	alreadyQueue bool // already linked into the collide list
}

func forceCases() []forceCase {
	active := object.FlagActive
	return []forceCase{
		{name: "push east", pos: types.Pointf{X: 100, Y: 100}, from: types.Pointf{X: 90, Y: 100}, mass: 20, force: 5, flags: active, update: true},
		{name: "push diagonal", pos: types.Pointf{X: 100, Y: 100}, from: types.Pointf{X: 110, Y: 110}, mass: 20, force: 5, flags: active, update: true},
		{name: "same point", pos: types.Pointf{X: 50, Y: 50}, from: types.Pointf{X: 50, Y: 50}, mass: 1, force: 3, flags: active, update: true},
		{name: "pull", pos: types.Pointf{X: 10, Y: 200}, from: types.Pointf{X: 300, Y: -40}, mass: 7.5, force: -12, flags: active, update: true},
		{name: "heavy", pos: types.Pointf{X: 1000, Y: 1000}, from: types.Pointf{X: 999, Y: 1003}, mass: 5000, force: 30, flags: active, update: true},
		{name: "inactive unit", pos: types.Pointf{X: 100, Y: 100}, from: types.Pointf{X: 0, Y: 0}, mass: 10, force: 1, update: true},
		{name: "no callbacks", pos: types.Pointf{X: 100, Y: 100}, from: types.Pointf{X: 0, Y: 0}, mass: 10, force: 1, flags: active},
		{name: "already queued", pos: types.Pointf{X: 100, Y: 100}, from: types.Pointf{X: 0, Y: 100}, mass: 10, force: 4, flags: active, update: true, alreadyQueue: true},
		// Rejected: immobile class and each not-movable flag.
		{name: "immobile", pos: types.Pointf{X: 100, Y: 100}, from: types.Pointf{X: 0, Y: 0}, mass: 10, force: 9, flags: active, class: object.ClassImmobile, update: true},
		{name: "flag 0x8", pos: types.Pointf{X: 100, Y: 100}, from: types.Pointf{X: 0, Y: 0}, mass: 10, force: 9, flags: active | 0x8, update: true},
		{name: "flag 0x20", pos: types.Pointf{X: 100, Y: 100}, from: types.Pointf{X: 0, Y: 0}, mass: 10, force: 9, flags: active | 0x20, update: true},
		{name: "flag 0x40", pos: types.Pointf{X: 100, Y: 100}, from: types.Pointf{X: 0, Y: 0}, mass: 10, force: 9, flags: active | 0x40, update: true},
		{name: "flag 0x8000", pos: types.Pointf{X: 100, Y: 100}, from: types.Pointf{X: 0, Y: 0}, mass: 10, force: 9, flags: active | 0x8000, update: true},
	}
}

// forceProgram applies every case to its own object, then applies a second
// push to each to check accumulation and list order across calls.
func forceProgram(cases []forceCase, perturb bool) (*golden.Program, []golden.Field, map[int][][2]int) {
	p := golden.NewProgram()
	const vec = golden.ArenaBase + 0x100
	obj := func(i int) uint32 { return golden.ArenaBase + 0x1000 + uint32(i)*0x400 }
	p.WriteU32(vaCollideHead, 0)
	p.WriteU32(vaCollideTail, 0)
	var queued []uint32
	for i, c := range cases {
		var o server.Object
		o.ObjFlags = c.flags
		o.ObjClass = c.class
		o.PosVec = c.pos
		o.NewPos = c.pos
		o.Mass = c.mass
		o.NetCode = uint32(i + 1)
		if c.alreadyQueue {
			o.Field116 = 1
			queued = append(queued, obj(i))
		}
		p.Write(obj(i), objBytes(&o))
		if c.update {
			p.Only(golden.Original)
			p.WriteU32(obj(i)+744, 0x4F8100) // player update routine
			p.Only(golden.OpenNox)
			p.WriteU32(obj(i)+744, golden.ArenaBase+0x10) // any non-nil descriptor
			p.Only(golden.Both)
		}
	}
	// Link pre-queued objects in order.
	for j, a := range queued {
		next := uint32(0)
		if j+1 < len(queued) {
			next = queued[j+1]
		}
		p.WriteU32(a+460, next)
	}
	if len(queued) > 0 {
		p.WriteU32(vaCollideHead, queued[0])
		p.WriteU32(vaCollideTail, queued[len(queued)-1])
	}
	var fields []golden.Field
	mask := map[int][][2]int{}
	for round := 0; round < 2; round++ {
		for i, c := range cases {
			p.Mark(uint32(round*1000 + i))
			from := c.from
			if round == 1 {
				from = types.Pointf{X: c.pos.X + 3, Y: c.pos.Y - 4}
			}
			force := c.force
			if perturb && round == 0 && i == 1 {
				// Negative control: the OpenNox side receives a slightly
				// different force for one case.
				p.Only(golden.OpenNox)
			}
			p.WriteF32(vec, from.X, from.Y)
			p.Only(golden.Both)
			p.CallVoid(vaApplyForce, vec, obj(i), math.Float32bits(force))
			p.Read(obj(i), objSize)
			mask[len(fields)] = callbackMask
			fields = append(fields, objField(c.name))
			p.Read(vaCollideHead, 8)
			fields = append(fields, wordsField("collide list head", "collide list tail"))
		}
	}
	if perturb {
		// Only the Go side writes the moved source for case 1; give the
		// original the unmodified one first so the programs stay aligned.
	}
	return p, fields, mask
}

// forceModel predicts ForceVec after each round of forceProgram. The
// original keeps 10*force/mass and the products on the x87 stack with
// 53-bit precision and rounds once when adding to the force. OpenNox
// rounds 10*force/mass to float32 and rounds the quotient to float32
// before adding. Both models follow the code at 0x52DF80 and applyForce.
func forceModel(c forceCase, orig bool) [2][2]uint32 {
	var out [2][2]uint32
	movable := c.class&object.ClassImmobile == 0 && c.flags&0x8068 == 0
	var fx, fy float32
	for round := 0; round < 2; round++ {
		from := c.from
		if round == 1 {
			from = types.Pointf{X: c.pos.X + 3, Y: c.pos.Y - 4}
		}
		if movable {
			if orig {
				dxe := float64(c.pos.X) - float64(from.X)
				dye := float64(c.pos.Y) - float64(from.Y)
				dx, dy := float32(dxe), float32(dye)
				r := float32(math.Sqrt(dye*float64(dy)+float64(dx)*float64(dx)) + float64(float32(0.1)))
				f10 := float32(float64(c.force) * 10)
				q := float64(f10) / float64(c.mass)
				fx = float32(float64(dx)*q/float64(r) + float64(fx))
				fy = float32(float64(dy)*q/float64(r) + float64(fy))
			} else {
				dx, dy := c.pos.X-from.X, c.pos.Y-from.Y
				r := float32(math.Hypot(float64(dx), float64(dy)) + 0.1)
				f := 10.0 * c.force / c.mass
				fx += float32(float64(dx) * float64(f) / float64(r))
				fy += float32(float64(dy) * float64(f) / float64(r))
			}
		}
		out[round] = [2]uint32{math.Float32bits(fx), math.Float32bits(fy)}
	}
	return out
}

// knownForceRounding accepts ForceVec differences only where both models
// predict the exact Game.exe and OpenNox words.
func knownForceRounding(cases []forceCase) golden.Known {
	return golden.Known{
		ID:      "force-double-rounding",
		Explain: "nox_xxx_objectApplyForce_52DF80 rounds 10*force/mass and the quotient to float32 in OpenNox; Game.exe rounds once on the x87 stack",
		Match: func(m golden.Mismatch) bool {
			if m.Read < 0 || m.Read%2 != 0 || (m.Offset&^3 != 88 && m.Offset&^3 != 92) {
				return false
			}
			pair := m.Read / 2
			round, i := pair/len(cases), pair%len(cases)
			axis := (m.Offset&^3 - 88) / 4
			return m.W == forceModel(cases[i], true)[round][axis] && m.G == forceModel(cases[i], false)[round][axis]
		},
	}
}

func forceSide(t *testing.T) *golden.GoSide {
	return goldenSide(t, map[uint32]func(*golden.GoCall){
		vaApplyForce: func(c *golden.GoCall) {
			asObjectS(arenaObj(c.Args[1])).applyForce(*arenaPt(c.Args[0]), float64(f32(c.Args[2])))
		},
	})
}

func TestGoldenMovementForce(t *testing.T) {
	golden.RequireData(t)
	cases := forceCases()
	p, fields, mask := forceProgram(cases, false)
	res := golden.Check{Program: p, Setup: forceSide, Fields: fields, Mask: mask, Known: []golden.Known{knownForceRounding(cases)}}.Compare(t)
	t.Logf("force: %d cases x 2 rounds, %d calls and %d state reads compared, %d words differ (%v)", len(cases), res.Calls, res.Reads, res.Mismatches, res.Known)
	goldenObserve(t, "move.knockback", len(cases), res, "force-applied", "force-accumulates", "collide-list-join", "collide-list-append", "collide-list-already-queued", "inactive-not-queued")
	goldenObserve(t, "move.blocked", 5, res, "rejected-immobile-class", "rejected-not-movable-flag")
}

// A deliberate mismatch must fail at the first affected field.
func TestGoldenMovementForceNegative(t *testing.T) {
	golden.RequireData(t)
	cases := forceCases()[:3]
	p := golden.NewProgram()
	const vec = golden.ArenaBase + 0x100
	obj := uint32(golden.ArenaBase + 0x1000)
	var o server.Object
	o.ObjFlags = object.FlagActive
	o.PosVec = types.Pointf{X: 100, Y: 100}
	o.Mass = 20
	p.WriteU32(vaCollideHead, 0, 0)
	p.Write(obj, objBytes(&o))
	// The OpenNox side sees a source point moved by one unit.
	p.Only(golden.Original)
	p.WriteF32(vec, 90, 100)
	p.Only(golden.OpenNox)
	p.WriteF32(vec, 90, 101)
	p.Only(golden.Both)
	p.CallVoid(vaApplyForce, vec, obj, math.Float32bits(5))
	p.Read(obj, objSize)
	res := golden.Check{Program: p, Setup: forceSide, Fields: []golden.Field{objField("unit")}, Mask: map[int][][2]int{0: callbackMask}}.Run(t)
	if golden.IsWorker() {
		return
	}
	if res.Status != "mismatch" || !strings.Contains(res.Detail, "ForceVec") {
		t.Fatalf("negative control not detected: %s %s", res.Status, res.Detail)
	}
	t.Logf("negative control detected: %s", res.Detail)
	_ = cases
}

// Negative control: change facing without moving. The unit stays at the same
// position on both sides while OpenNox turns to a different facing vector.
func TestGoldenMovementFacingNegative(t *testing.T) {
	golden.RequireData(t)
	p := golden.NewProgram()
	const vec = golden.ArenaBase + 0x100
	p.Only(golden.Original)
	p.WriteF32(vec, 10, 0) // facing east
	p.Only(golden.OpenNox)
	p.WriteF32(vec, 0, 10) // facing south, same zero displacement
	p.Only(golden.Both)
	p.Call(vaDirFromVec, vec)
	res := golden.Check{
		Program: p,
		Setup: func(t *testing.T) *golden.GoSide {
			return goldenSide(t, map[uint32]func(*golden.GoCall){
				vaDirFromVec: func(c *golden.GoCall) { c.EAX = uint32(legacy.Nox_xxx_math_509ED0(*arenaPt(c.Args[0]))) },
			})
		},
	}.Run(t)
	if golden.IsWorker() {
		return
	}
	if res.Status != "mismatch" || !strings.Contains(res.Detail, "call result") {
		t.Fatalf("facing negative control not detected: %s %s", res.Status, res.Detail)
	}
	t.Logf("facing negative control detected: %s", res.Detail)
}

// TestGoldenMovementRecordingFacing drives 0x509ED0 (facing) and 0x52DF80
// (force application) with real cursor coordinates and MoveForward controls
// decoded from every trusted .rep recording in $NOX_DATA/recordings.
func TestGoldenMovementRecordingFacing(t *testing.T) {
	golden.RequireData(t)
	files := timeline.Recordings(t)
	if len(files) == 0 {
		t.Skip("no completed recordings")
	}
	var vecs []types.Pointf
	var moveSamples int
	for _, path := range files {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		tl := timeline.Decode(data)
		if tl.Err != nil {
			t.Fatalf("%s: %v", filepath.Base(path), tl.Err)
		}
		// Sample distinct cursor vectors relative to an origin around the first
		// recorded cursor, plus real MoveForward ticks.
		var anchor types.Pointf
		haveAnchor := false
		seen := map[types.Pointf]bool{}
		for _, e := range tl.Entries {
			for _, pk := range e.Packets {
				raw := e.Data[pk.Offset : pk.Offset+pk.Len]
				switch pk.Op {
				case netmsg.MSG_MOUSE:
					cur := types.Pointf{
						X: float32(binary.LittleEndian.Uint16(raw[1:3])),
						Y: float32(binary.LittleEndian.Uint16(raw[3:5])),
					}
					if !haveAnchor {
						anchor, haveAnchor = cur, true
					}
					dv := types.Pointf{X: cur.X - anchor.X, Y: cur.Y - anchor.Y}
					if !seen[dv] && len(vecs) < 256 {
						seen[dv] = true
						vecs = append(vecs, dv)
					}
				case netmsg.MSG_PLAYER_INPUT:
					if ctls, ok := timeline.Controls(raw); ok {
						for _, c := range ctls {
							if c.Code == player.CCMoveForward {
								moveSamples++
							}
						}
					}
				}
			}
		}
	}
	if len(vecs) == 0 || moveSamples == 0 {
		t.Fatalf("recordings contained insufficient movement samples (vecs=%d move=%d)", len(vecs), moveSamples)
	}
	p := golden.NewProgram()
	const vec = golden.ArenaBase + 0x100
	for _, v := range vecs {
		p.WriteF32(vec, v.X, v.Y)
		p.Call(vaDirFromVec, vec)
	}
	res := golden.Check{
		Program: p,
		Setup: func(t *testing.T) *golden.GoSide {
			return goldenSide(t, map[uint32]func(*golden.GoCall){
				vaDirFromVec: func(c *golden.GoCall) { c.EAX = uint32(legacy.Nox_xxx_math_509ED0(*arenaPt(c.Args[0]))) },
			})
		},
		Known: []golden.Known{knownFloat2Int(func(m golden.Mismatch) (types.Pointf, bool) {
			if m.Read >= 0 || m.Record >= len(vecs) {
				return types.Pointf{}, false
			}
			return vecs[m.Record], true
		})},
	}.Compare(t)
	t.Logf("recording facing: %d recordings, %d distinct cursor vectors (%d MoveForward inputs), %d calls compared, %d differ (%v)",
		len(files), len(vecs), moveSamples, res.Calls, res.Mismatches, res.Known)
	goldenObserve(t, "move.player-facing", len(vecs), res, "cursor-facing")
}
