package server

import (
	"bytes"
	"encoding/binary"
	"image"
	"path/filepath"
	"strings"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"
	"github.com/opennox/libs/wall"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/internal/cryptfile"
)

func makeCircleShape(r float32) Shape {
	var sh Shape
	sh.Kind = ShapeKindCircle
	sh.Circle.R = r
	sh.Circle.R2 = r * r
	return sh
}

func TestDifferentialActivators(t *testing.T) {
	s := newTestServer(t)
	s.SetFrame(100)

	// Empty ResolveObjs is a no-op.
	s.Activators.ResolveObjs(func(id int) *Object {
		t.Fatalf("ResolveObjs should not be called when pending is empty")
		return nil
	})

	id1 := s.NewTimer(10, 1, 111)
	id2 := s.NewTimer(20, 2, 222)
	id3 := s.NewTimer(30, 3, 333)
	if !s.Activators.Cancel(id2) || s.Activators.Cancel(id2) {
		t.Fatalf("Cancel id2 unexpected result")
	}

	// Attach Trigger and Caller via direct schedule on q for save/load round-trip.
	trig := &Object{ScriptIDVal: 701}
	caller := &Object{ScriptIDVal: 702}
	s.Activators.q.Schedule(140, ActivatorArgs{Callback: 4, Arg: 444, Trigger: trig, Caller: caller})

	// Save to file.
	path := filepath.Join(t.TempDir(), "act.bin")
	wf, err := cryptfile.OpenFile(path, cryptfile.WriteOnly, -1)
	if err != nil {
		t.Fatalf("OpenFile write: %v", err)
	}
	if err := s.SaveActivators(wf); err != nil {
		t.Fatalf("SaveActivators: %v", err)
	}
	_ = wf.Close()

	// ClearOnObject + EachTriggered + CancelAll on original.
	s.Activators.ClearOnObject(trig)
	var fired []int
	s.Activators.EachTriggered(115, func(it ActivatorArgs) {
		fired = append(fired, it.Callback)
	})
	if len(fired) != 1 || fired[0] != 1 {
		t.Fatalf("EachTriggered(115) = %v, want [1] (id1=%d, id3=%d)", fired, id1, id3)
	}
	s.Activators.CancelAll()

	// Load into fresh server at frame 200 (rebased by +100).
	s2 := newTestServer(t)
	s2.SetFrame(200)
	rf, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, -1)
	if err != nil {
		t.Fatalf("OpenFile read: %v", err)
	}
	if err := s2.LoadActivators(rf); err != nil {
		t.Fatalf("LoadActivators: %v", err)
	}
	_ = rf.Close()

	// ResolveObjs maps pending TriggerID/CallerID and skips non-pending timers.
	resolvedTrig := &Object{ScriptIDVal: 701}
	resolvedCaller := &Object{ScriptIDVal: 702}
	s2.Activators.ResolveObjs(func(id int) *Object {
		if id == 701 {
			return resolvedTrig
		}
		if id == 702 {
			return resolvedCaller
		}
		return nil
	})
	var got []ActivatorArgs
	s2.Activators.EachTriggered(300, func(it ActivatorArgs) {
		got = append(got, it)
	})
	if len(got) != 3 {
		t.Fatalf("loaded EachTriggered count = %d, want 3", len(got))
	}
	var foundResolved bool
	for _, a := range got {
		if a.Callback == 4 && a.Trigger == resolvedTrig && a.Caller == resolvedCaller {
			foundResolved = true
		}
	}
	if !foundResolved {
		t.Fatalf("did not find resolved Trigger/Caller in %+v", got)
	}

	// Load error path on empty file.
	emptyPath := filepath.Join(t.TempDir(), "empty.bin")
	ew, _ := cryptfile.OpenFile(emptyPath, cryptfile.WriteOnly, -1)
	_ = ew.Close()
	er, _ := cryptfile.OpenFile(emptyPath, cryptfile.ReadOnly, -1)
	if err := s2.LoadActivators(er); err == nil {
		t.Fatalf("expected error loading empty activator file")
	}
	_ = er.Close()
}

func TestDifferentialMapDebug(t *testing.T) {
	saveGameFlags(t)
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameHost)

	var d serverMapDebug
	d.Add("k1", "v1_long_value_123456")
	d.Add("k1", "v2")
	d.Add("k2", "v3")
	if vals := d.Get("k1"); len(vals) != 2 || vals[0] != "v1_long_value_123456" || vals[1] != "v2" {
		t.Fatalf("Get(k1) = %v", vals)
	}

	var subset []string
	d.Each([]string{"k2"}, func(k, v string) {
		subset = append(subset, k+"="+v)
	})
	if len(subset) != 1 || subset[0] != "k2=v3" {
		t.Fatalf("Each(subset) = %v", subset)
	}

	// Round-trip write & read via ReadWriteDebugData.
	path := filepath.Join(t.TempDir(), "dbg.bin")
	wf, err := cryptfile.OpenFile(path, cryptfile.WriteOnly, -1)
	if err != nil {
		t.Fatalf("OpenFile write: %v", err)
	}
	if err := d.ReadWriteDebugData(wf); err != nil {
		t.Fatalf("write debug data: %v", err)
	}
	_ = wf.Close()

	var d2 serverMapDebug
	rf, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, -1)
	if err != nil {
		t.Fatalf("OpenFile read: %v", err)
	}
	if err := d2.ReadWriteDebugData(rf); err != nil {
		t.Fatalf("read debug data: %v", err)
	}
	_ = rf.Close()
	if got := d2.Get("k1"); len(got) != 2 || got[1] != "v2" {
		t.Fatalf("round-trip Get(k1) = %v", got)
	}
	d2.Reset()
	if len(d2.Get("k1")) != 0 {
		t.Fatalf("Reset did not clear map debug")
	}

	// Read error paths: EOF version, version 0, truncated key, truncated val.
	badCases := []struct {
		name string
		data []byte
	}{
		{"eof_ver", []byte{}},
		{"ver_0", []byte{0, 0}},
		{"eof_key", []byte{1, 0, 1, 0, 0, 0}},
		{"eof_val", []byte{1, 0, 1, 0, 0, 0, 1, 0, 0, 0, 'a'}},
	}
	for _, tc := range badCases {
		p := filepath.Join(t.TempDir(), tc.name+".bin")
		wf, _ := cryptfile.OpenFile(p, cryptfile.WriteOnly, -1)
		_, _ = wf.Write(tc.data)
		_ = wf.Close()
		rf, _ := cryptfile.OpenFile(p, cryptfile.ReadOnly, -1)
		if err := d2.ReadWriteDebugData(rf); err == nil {
			t.Fatalf("case %s expected error, got nil", tc.name)
		}
		_ = rf.Close()
	}

	// Write error paths:
	// 1. WriteU16 fails (unbuffered closed file)
	p1 := filepath.Join(t.TempDir(), "w1.bin")
	wf1, _ := cryptfile.OpenFile(p1, cryptfile.WriteOnly, -1)
	_ = wf1.File.File.File.Close()
	if err := d.ReadWriteDebugData(wf1); err == nil {
		t.Fatalf("expected WriteU16 error")
	}

	// 2. WriteU32 fails (key=0 buffers 8 bytes; pre-write 4 bytes, close fd -> WriteU16=6 ok, WriteU32=10 flushes & fails)
	p2 := filepath.Join(t.TempDir(), "w2.bin")
	wf2, _ := cryptfile.OpenFile(p2, cryptfile.WriteOnly, 0)
	_ = wf2.WriteU32(0)
	_ = wf2.File.File.File.Close()
	if err := d.ReadWriteDebugData(wf2); err == nil {
		t.Fatalf("expected WriteU32 error")
	}

	// 3. WriteString32(key) & WriteString32(val) fail (key=0 empty buffer -> WriteU16=2, WriteU32=6 ok, strings flush & fail)
	p3 := filepath.Join(t.TempDir(), "w3.bin")
	wf3, _ := cryptfile.OpenFile(p3, cryptfile.WriteOnly, 0)
	_ = wf3.File.File.File.Close()
	if err := d.ReadWriteDebugData(wf3); err == nil {
		t.Fatalf("expected WriteString32 error")
	}
}

func TestDifferentialMapGroups(t *testing.T) {
	saveGameFlags(t)
	s := newTestServer(t)
	s.Map.Init()
	t.Cleanup(s.Map.Free)
	s.MapGroups.Init()
	t.Cleanup(s.MapGroups.Free)
	s.Walls.Init()
	t.Cleanup(s.Walls.Free)
	s.Objs.Init(16)
	t.Cleanup(s.Objs.FreeObjects)

	// Without host/flag22, sub57C330 returns nil.
	noxflags.ResetGame()
	if s.MapGroups.MapLoadAddGroup57C0C0("nope", 1, byte(MapGroupObjects)) != 0 {
		t.Fatalf("expected MapLoadAddGroup57C0C0 to fail without host flag")
	}
	s.MapGroups.Sub504600("nopeRef", 1, byte(MapGroupObjects))

	noxflags.SetGame(noxflags.GameHost)

	// Sub57C130 early exits: nil arg, empty groups.
	if s.MapGroups.Sub57C130(nil, 1) != 0 {
		t.Fatalf("Sub57C130(nil) != 0")
	}
	if s.MapGroups.Sub57C130([]uint32{1}, 1) != 0 {
		t.Fatalf("Sub57C130 on empty groups != 0")
	}

	// Create groups of every kind.
	if s.MapGroups.MapLoadAddGroup57C0C0("map:ObjGrp", 10, byte(MapGroupObjects)) != 1 {
		t.Fatalf("MapLoadAddGroup57C0C0 ObjGrp failed")
	}
	if s.MapGroups.MapLoadAddGroup57C0C0("WpGrp", 20, byte(MapGroupWaypoints)) != 1 {
		t.Fatalf("MapLoadAddGroup57C0C0 WpGrp failed")
	}
	if s.MapGroups.MapLoadAddGroup57C0C0("WallGrp", 30, byte(MapGroupWalls)) != 1 {
		t.Fatalf("MapLoadAddGroup57C0C0 WallGrp failed")
	}
	if s.MapGroups.MapLoadAddGroup57C0C0("MetaObj", 40, byte(MapGroupGroups)) != 1 {
		t.Fatalf("MapLoadAddGroup57C0C0 MetaObj failed")
	}
	if s.MapGroups.MapLoadAddGroup57C0C0("MetaWp", 41, byte(MapGroupGroups)) != 1 {
		t.Fatalf("MapLoadAddGroup57C0C0 MetaWp failed")
	}
	if s.MapGroups.MapLoadAddGroup57C0C0("MetaWall", 42, byte(MapGroupGroups)) != 1 {
		t.Fatalf("MapLoadAddGroup57C0C0 MetaWall failed")
	}
	if s.MapGroups.MapLoadAddGroup57C0C0("BadKind", 50, 99) != 1 {
		t.Fatalf("MapLoadAddGroup57C0C0 BadKind failed")
	}

	if got := s.MapGroups.NextMapGroupIndex(); got != 51 {
		t.Fatalf("NextMapGroupIndex = %d, want 51", got)
	}

	// AddNewMapGroup57C3B0 (when groups != nil and when groups == nil via separate instance).
	extra := s.MapGroups.AllocGroup.NewObject()
	extra.Ind = 60
	extra.typ = byte(MapGroupObjects)
	extra.SetID("ExtraGrp")
	if extra.C() != unsafe.Pointer(extra) || extra.ID() != "ExtraGrp" {
		t.Fatalf("extra group accessors failed")
	}
	s.MapGroups.AddNewMapGroup57C3B0(extra)

	// Nil receiver accessors.
	var nilGrp *MapGroup
	if nilGrp.Next() != nil || nilGrp.First() != nil {
		t.Fatalf("nil MapGroup Next/First != nil")
	}

	// Populate groups via Sub57C130.
	if s.MapGroups.Sub57C130([]uint32{1}, 999) != 0 {
		t.Fatalf("Sub57C130 unknown ind != 0")
	}
	if s.MapGroups.Sub57C130([]uint32{1}, 50) != 0 {
		t.Fatalf("Sub57C130 bad kind != 0")
	}

	obj1 := s.Objs.NewObject(&ObjectType{})
	obj1.Extent = 101
	obj1.ObjNext = s.Objs.List
	s.Objs.List = obj1
	obj2 := s.Objs.NewObject(&ObjectType{})
	obj2.Extent = 102
	obj2.ObjNext = s.Objs.List
	s.Objs.List = obj2
	if s.MapGroups.Sub57C130([]uint32{101}, 10) != 1 || s.MapGroups.Sub57C130([]uint32{102}, 10) != 1 {
		t.Fatalf("Sub57C130 objects failed")
	}

	wp1 := s.NewWaypoint(types.Ptf(100, 100))
	wp2 := s.NewWaypoint(types.Ptf(200, 200))
	t.Cleanup(s.Nox_xxx_waypointDeleteAll_579DD0)
	if s.MapGroups.Sub57C130([]uint32{wp1.Index}, 20) != 1 || s.MapGroups.Sub57C130([]uint32{wp2.Index}, 20) != 1 {
		t.Fatalf("Sub57C130 waypoints failed")
	}

	w1 := s.Walls.CreateAtGrid(image.Pt(2, 2))
	w2 := s.Walls.CreateAtGrid(image.Pt(4, 4))
	if w1 == nil || w2 == nil {
		t.Fatalf("CreateAtGrid failed")
	}
	if s.MapGroups.Sub57C130([]uint32{2, 2}, 30) != 1 || s.MapGroups.Sub57C130([]uint32{4, 4}, 30) != 1 {
		t.Fatalf("Sub57C130 walls failed")
	}

	if s.MapGroups.Sub57C130([]uint32{10}, 40) != 1 ||
		s.MapGroups.Sub57C130([]uint32{20}, 41) != 1 ||
		s.MapGroups.Sub57C130([]uint32{30}, 42) != 1 {
		t.Fatalf("Sub57C130 meta groups failed")
	}

	// Verify item C(), Data1(), Data2(), Next().
	wallGrp := s.MapGroups.GroupByInd(30)
	if wallGrp.First().C() != unsafe.Pointer(wallGrp.First()) {
		t.Fatalf("MapGroupItem.C() mismatch")
	}

	// MapGroupType & GroupByID (direct match, suffix match, recursive types, unknown kind, missing).
	if got := s.MapGroups.MapGroupType(s.MapGroups.GroupByInd(40)); got != MapGroupObjects {
		t.Fatalf("MapGroupType(MetaObj) = %v", got)
	}
	if got := s.MapGroups.MapGroupType(s.MapGroups.GroupByInd(41)); got != MapGroupWaypoints {
		t.Fatalf("MapGroupType(MetaWp) = %v", got)
	}
	if got := s.MapGroups.MapGroupType(s.MapGroups.GroupByInd(42)); got != MapGroupWalls {
		t.Fatalf("MapGroupType(MetaWall) = %v", got)
	}
	if got := s.MapGroups.MapGroupType(s.MapGroups.GroupByInd(50)); got != 0 {
		t.Fatalf("MapGroupType(BadKind) = %v", got)
	}
	if got := s.MapGroups.GroupByID("ObjGrp", MapGroupObjects); got == nil || got.Index() != 10 {
		t.Fatalf("GroupByID suffix match failed: %v", got)
	}
	if got := s.MapGroups.GroupByID("missing", MapGroupObjects); got != nil {
		t.Fatalf("GroupByID missing != nil")
	}
	if got := s.MapGroups.GroupByInd(9999); got != nil {
		t.Fatalf("GroupByInd missing != nil")
	}

	// EachObject / EachObjectRecursive / EachWaypointRecursive / EachWallRecursive (including nil and early stop).
	EachObject(s, nil, func(*Object) bool { t.Fatal("should not run"); return true })
	var objCnt int
	EachObject(s, s.MapGroups.GroupByInd(10), func(*Object) bool { objCnt++; return false })
	if objCnt != 1 {
		t.Fatalf("EachObject early stop count = %d, want 1", objCnt)
	}
	objCnt = 0
	EachObject(s, s.MapGroups.GroupByInd(10), func(*Object) bool { objCnt++; return true })
	if objCnt != 2 {
		t.Fatalf("EachObject full count = %d, want 2", objCnt)
	}

	if !EachObjectRecursive(s, nil, func(*Object) bool { return true }) {
		t.Fatalf("EachObjectRecursive(nil) = false")
	}
	if EachObjectRecursive(s, s.MapGroups.GroupByInd(40), func(*Object) bool { return false }) {
		t.Fatalf("EachObjectRecursive early stop returned true")
	}
	if !EachObjectRecursive(s, s.MapGroups.GroupByInd(40), func(*Object) bool { return true }) {
		t.Fatalf("EachObjectRecursive full returned false")
	}

	if !EachWaypointRecursive(s, nil, func(*Waypoint) bool { return true }) {
		t.Fatalf("EachWaypointRecursive(nil) = false")
	}
	if EachWaypointRecursive(s, s.MapGroups.GroupByInd(41), func(*Waypoint) bool { return false }) {
		t.Fatalf("EachWaypointRecursive early stop returned true")
	}
	if !EachWaypointRecursive(s, s.MapGroups.GroupByInd(41), func(*Waypoint) bool { return true }) {
		t.Fatalf("EachWaypointRecursive full returned false")
	}

	if !EachWallRecursive(s, nil, func(*Wall) bool { return true }) {
		t.Fatalf("EachWallRecursive(nil) = false")
	}
	if EachWallRecursive(s, s.MapGroups.GroupByInd(42), func(*Wall) bool { return false }) {
		t.Fatalf("EachWallRecursive early stop returned true")
	}
	if !EachWallRecursive(s, s.MapGroups.GroupByInd(42), func(*Wall) bool { return true }) {
		t.Fatalf("EachWallRecursive full returned false")
	}

	// Sub504600 & Sub5046A0 (Refs list: nil arg, missing ind, wall, obj, invalid kind, multiple items).
	s.MapGroups.Sub504600("RefObj", 100, byte(MapGroupObjects))
	s.MapGroups.Sub504600("RefWall", 101, byte(MapGroupWalls))
	s.MapGroups.Sub504600("RefBad", 102, 99)
	t.Cleanup(func() {
		for it := s.MapGroups.Refs; it != nil; {
			next := it.Next4
			alloc.Free(it)
			it = next
		}
		s.MapGroups.Refs = nil
	})
	if s.MapGroups.Sub5046A0(nil, 100) != 0 {
		t.Fatalf("Sub5046A0(nil) != 0")
	}
	if s.MapGroups.Sub5046A0([]uint32{1}, 999) != 0 {
		t.Fatalf("Sub5046A0(missing) != 0")
	}
	if s.MapGroups.Sub5046A0([]uint32{1}, 102) != 0 {
		t.Fatalf("Sub5046A0(bad kind) != 0")
	}
	if s.MapGroups.Sub5046A0([]uint32{1}, 100) != 1 || s.MapGroups.Sub5046A0([]uint32{2}, 100) != 1 {
		t.Fatalf("Sub5046A0(obj) failed")
	}
	if s.MapGroups.Sub5046A0([]uint32{3, 4}, 101) != 1 {
		t.Fatalf("Sub5046A0(wall) failed")
	}

	// Exhaust AllocItem on a tiny ServerMapGroups to hit NewObject()==nil branches.
	var tiny ServerMapGroups
	tiny.AllocGroup = alloc.NewClassT("TinyGrp", MapGroup{}, 4)
	tiny.AllocItem = alloc.NewClassT("TinyItem", MapGroupItem{}, 1)
	defer tiny.Free()
	tiny.MapLoadAddGroup57C0C0("G1", 1, byte(MapGroupObjects))
	tiny.Sub504600("R1", 2, byte(MapGroupObjects))
	defer func() {
		for it := tiny.Refs; it != nil; {
			next := it.Next4
			alloc.Free(it)
			it = next
		}
	}()
	if tiny.Sub57C130([]uint32{1}, 1) != 1 {
		t.Fatalf("tiny first item failed")
	}
	if tiny.Sub57C130([]uint32{2}, 1) != 0 {
		t.Fatalf("tiny second Sub57C130 should fail on exhausted AllocItem")
	}
	if tiny.Sub5046A0([]uint32{3}, 2) != 0 {
		t.Fatalf("tiny Sub5046A0 should fail on exhausted AllocItem")
	}

	// Reset clears groups.
	s.MapGroups.Reset()
	if s.MapGroups.GetFirstMapGroup() != nil {
		t.Fatalf("Reset did not clear groups")
	}
}

func TestDifferentialWaypoints(t *testing.T) {
	saveGameFlags(t)
	s := newTestServer(t)
	s.Map.Init()
	t.Cleanup(s.Map.Free)
	s.Walls.Init()
	t.Cleanup(s.Walls.Free)
	s.Objs.Init(16)
	t.Cleanup(s.Objs.FreeObjects)

	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameHost | 1)

	// Nil waypoint helpers.
	var nilWP *Waypoint
	if nilWP.Name() != "" || nilWP.IsEnabled() || nilWP.Pos() != (types.Pointf{}) || nilWP.dump() != nil {
		t.Fatalf("nil Waypoint helpers failed")
	}

	// Create active waypoints.
	wp1 := s.NewWaypoint(types.Ptf(100, 100))
	wp2 := s.NewWaypoint(types.Ptf(105, 105))
	wp1.SetID("map:WP1")
	wp2.SetName("WP2")
	if wp1.C() != unsafe.Pointer(wp1) || wp1.Ind() != int(wp1.Index) ||
		wp1.ScriptID() != int(wp1.Index) || wp1.WaypointScriptID() != int(wp1.Index) {
		t.Fatalf("Waypoint ID/Ind accessors mismatch")
	}
	if !strings.Contains(wp1.String(), "WP1") {
		t.Fatalf("Waypoint.String() = %q", wp1.String())
	}
	if !wp1.EqualID("WP1") || !wp1.EqualID("map:WP1") || wp1.EqualID("nope") {
		t.Fatalf("EqualID mismatch")
	}
	var blankWP Waypoint
	if blankWP.EqualID("anything") {
		t.Fatalf("blankWP.EqualID should be false")
	}

	wp1.Enable(false)
	if wp1.IsEnabled() {
		t.Fatalf("Enable(false) failed")
	}
	if !wp1.Toggle() || !wp1.IsEnabled() {
		t.Fatalf("Toggle() failed")
	}
	wp1.Enable(true)
	wp1.SetPos(types.Ptf(100, 100))

	data, err := wp1.MarshalJSON()
	if err != nil || !strings.Contains(string(data), "WP1") {
		t.Fatalf("MarshalJSON = %s, %v", data, err)
	}

	if len(s.WPs.All()) != 2 {
		t.Fatalf("All() len = %d, want 2", len(s.WPs.All()))
	}
	if s.WPs.ByInd(int(wp1.Index)) != wp1 || s.WPs.ByInd(999) != nil {
		t.Fatalf("ByInd mismatch")
	}
	if s.WPs.ByID("WP1") != wp1 || s.WPs.ByID("missing") != nil {
		t.Fatalf("ByID mismatch")
	}
	if got := s.WPs.Sub_579AD0(types.Ptf(101, 101)); got != wp1 {
		t.Fatalf("Sub_579AD0 = %v, want wp1", got)
	}

	// Pending waypoints: Nox_xxx_waypointNewNotMap_579970, Sub_579890, PendingByInd, PendingByIndTmp, Sub_579CA0, Sub_579D20, Sub_579E90, Nox_xxx_waypoint_5799C0.
	p1 := s.WPs.Nox_xxx_waypointNewNotMap_579970(10, types.Ptf(200, 200))
	p2 := s.WPs.Nox_xxx_waypointNewNotMap_579970(20, types.Ptf(250, 250))
	if s.WPs.Sub_579890() != p2 {
		t.Fatalf("Sub_579890 != p2")
	}
	if s.WPs.PendingByInd(10) != p1 || s.WPs.PendingByInd(999) != nil {
		t.Fatalf("PendingByInd mismatch")
	}
	p1.PointsCnt = 1
	p1.Field348[0] = 999 // missing target -> Sub_579CA0 returns 0
	if s.WPs.Sub_579CA0() != 0 {
		t.Fatalf("Sub_579CA0 with missing ref should return 0")
	}
	p1.Field348[0] = 20
	p1.Points[0].Ind = 0x80
	if s.WPs.Sub_579CA0() != 1 || p1.Points[0].Waypoint != p2 {
		t.Fatalf("Sub_579CA0 valid ref failed")
	}
	p2.PointsCnt = 2
	p2.Field348[0] = 10
	p2.Field348[1] = 999 // dropped by Sub_579D20
	p2.Points[0].Ind = 0x04
	s.WPs.Sub_579D20()
	if p2.PointsCnt != 1 || p2.Points[0].Waypoint != p1 {
		t.Fatalf("Sub_579D20 did not compact points: cnt=%d", p2.PointsCnt)
	}

	// Sub_579E90 registers pending waypoint.
	extraPend, _ := alloc.New(Waypoint{PosVec: types.Ptf(300, 300), Flags: 1})
	s.Sub_579E90(extraPend)
	s.Nox_xxx_waypoint_5799C0() // moves pending -> list and calls Sub_579A30

	// Sub_518460 (search finds p1 connected to p2 with mask 0x80, and also miss path).
	if got := s.Sub_518460(types.Ptf(200, 200), 0x80, true); got != p1 {
		t.Fatalf("Sub_518460 = %v, want p1", got)
	}
	if got := s.Sub_518460(types.Ptf(200, 200), 0x40, true); got != nil {
		t.Fatalf("Sub_518460 miss = %v, want nil", got)
	}

	// Nox_xxx_waypoint_579F00:
	// First with no 0x80 waypoints enabled -> returns 0.
	p1.Enable(false)
	p2.Enable(false)
	var outPt types.Pointf
	if s.Nox_xxx_waypoint_579F00(&outPt, nil) != 0 {
		t.Fatalf("Nox_xxx_waypoint_579F00 with none enabled should return 0")
	}
	// Enable p1 and p2 (both got Flags2 |= 0x80 from Sub_579A30), plus a disabled 0x80 WP and extra enabled 0x80 WPs.
	p1.Enable(true)
	p2.Enable(true)
	extraPend.Flags2 |= 0x80
	extraPend.Enable(false)
	wp1.Flags2 |= 0x80
	wp1.Enable(true)
	wp2.Flags2 &^= 0x80
	wp2.Enable(true)
	s.Rand.Logic.Reset(42)
	for i := 0; i < 8; i++ {
		if s.Nox_xxx_waypoint_579F00(&outPt, nil) != 1 {
			t.Fatalf("Nox_xxx_waypoint_579F00 should succeed")
		}
	}

	// CTF mode with enemy flag whose ray can see all waypoints -> skips them and returns 0.
	noxflags.SetGame(noxflags.GameModeCTF)
	flagPos := types.Ptf(210, 210)
	flagObj := s.Objs.NewObject(&ObjectType{})
	flagObj.ObjClass = object.ClassFlag
	flagObj.TeamVal.ID = 2
	flagObj.UpdateData = unsafe.Pointer(&flagPos)
	flagObj.ObjNext = s.Objs.List
	s.Objs.List = flagObj
	playerObj := &Object{TeamVal: ObjectTeam{ID: 1}}
	if s.Nox_xxx_waypoint_579F00(&outPt, playerObj) != 0 {
		t.Fatalf("Nox_xxx_waypoint_579F00 CTF visible flag should skip waypoints and return 0")
	}

	// Clean up all waypoints.
	s.Nox_xxx_waypointDeleteAll_579DD0()
	if s.WPs.First() != nil {
		t.Fatalf("waypointDeleteAll did not clear List")
	}
}

func TestDifferentialMapAndTrace(t *testing.T) {
	s := newTestServer(t)
	s.Map.Init()
	t.Cleanup(s.Map.Free)
	s.Walls.Init()
	t.Cleanup(s.Walls.Free)

	if c := s.Map.Center(); c.X != MapSize/2 || c.Y != MapSize/2 {
		t.Fatalf("Center = %v", c)
	}
	if !s.Map.ValidIndexPos(types.Ptf(100, 100)) || s.Map.ValidIndexPos(types.Ptf(-100, -100)) {
		t.Fatalf("ValidIndexPos mismatch")
	}

	// Out-of-bounds addObjToMap is a no-op.
	dummy := &Object{}
	s.Map.addObjToMap(false, image.Pt(-1, 0), dummy)

	// AddObjectToIndex early return (inactive / destroyed / partitioned).
	s.Map.AddObjectToIndex(dummy)
	if dummy.Flags().Has(object.FlagPartitioned) {
		t.Fatalf("inactive object should not be partitioned")
	}

	// Add multiple regular objects (with large box covering > len(ObjIndex) buckets to hit ObjIndex cap and clamp bounds).
	big := &Object{
		ObjClass: object.ClassObstacle,
		ObjFlags: object.FlagActive,
		PosVec:   types.Ptf(200, 200),
		NewPos:   types.Ptf(200, 200),
		Shape:    makeCircleShape(6000),
	}
	s.Map.AddObjectToIndex(big)
	if int(big.ObjIndexCur) != len(big.ObjIndex) {
		t.Fatalf("expected big object to saturate ObjIndex: %d", big.ObjIndexCur)
	}
	// Remove big's index entries via Sub5178E0.
	for i := 0; i < int(big.ObjIndexCur); i++ {
		s.Map.Sub5178E0(true, &big.ObjIndex[i])
	}
	s.Map.Sub5178E0(false, &big.ObjIndexBase)

	// Two normal objects in same bucket + a missile in same bucket.
	o1 := &Object{
		ObjClass: object.ClassObstacle,
		ObjFlags: object.FlagActive | object.FlagShadow,
		PosVec:   types.Ptf(200, 200),
		NewPos:   types.Ptf(200, 200),
		Shape:    makeCircleShape(40),
	}
	o2 := &Object{
		ObjClass: object.ClassImmobile,
		ObjFlags: object.FlagActive | object.FlagShadow,
		PosVec:   types.Ptf(210, 200),
		NewPos:   types.Ptf(210, 200),
		Shape:    makeCircleShape(10),
	}
	m1 := &Object{
		ObjClass: object.ClassMissile,
		ObjFlags: object.FlagActive,
		PosVec:   types.Ptf(205, 200),
		NewPos:   types.Ptf(205, 200),
	}
	m2 := &Object{
		ObjClass: object.ClassMissile,
		ObjFlags: object.FlagActive,
		PosVec:   types.Ptf(206, 200),
		NewPos:   types.Ptf(206, 200),
	}
	s.Map.AddObjectToIndex(o1)
	s.Map.AddObjectToIndex(o2)
	s.Map.AddObjectToIndex(m1)
	s.Map.AddObjectToIndex(m2)

	dbg := s.Map.DebugIndex()
	if len(dbg) == 0 {
		t.Fatalf("DebugIndex empty")
	}

	// Sub517B70 (nil fn, negative clamp, >indexSize clamp, class filter).
	s.Map.Sub517B70(types.Ptf(200, 200), nil)
	s.Map.Sub517B70(types.Ptf(-500, -500), func(*Object) {})
	s.Map.Sub517B70(types.Ptf(99999, 99999), func(*Object) {})
	if got := s.Map.Sub517B70byClass(types.Ptf(200, 200), object.ClassObstacle); got != o1 {
		t.Fatalf("Sub517B70byClass = %v, want o1", got)
	}

	// EachObjInRect: nil fn, clamped bounds, dedup across multiple buckets, early stop, nested stack cap (>= 1).
	s.Map.EachObjInRect(types.Rectf{}, nil)
	bigRect := types.Rectf{Min: types.Ptf(-500, -500), Max: types.Ptf(99999, 99999)}
	var seen int
	s.Map.EachObjInRect(bigRect, func(it *Object) bool {
		seen++
		s.Map.EachObjInRect(bigRect, func(it2 *Object) bool {
			// Nest depth 2 hits eachInRectStackInd >= 1 and returns immediately.
			s.Map.EachObjInRect(bigRect, func(it3 *Object) bool {
				t.Fatalf("depth 3 EachObjInRect should be blocked")
				return true
			})
			return false
		})
		return false
	})
	if seen != 1 {
		t.Fatalf("seen = %d, want 1", seen)
	}

	// EachObjAndMissileInRect / Circle (nil fn, out of circle radius, early stop, clamped bounds).
	s.Map.EachMissileInRect(bigRect, nil)
	s.Map.EachMissileInCircle(types.Ptf(200, 200), 10, nil)
	s.Map.EachObjAndMissileInRect(bigRect, func(*Object) bool { return false })
	s.Map.EachObjAndMissileInCircle(types.Ptf(205, 200), 50000, func(*Object) bool { return false })
	// Out-of-radius in circle.
	s.Map.EachObjInCircle(types.Ptf(210, 200), 5, func(*Object) bool { return true })
	s.Map.EachMissileInCircle(types.Ptf(-500, -500), 5, func(*Object) bool { return true })
	s.Map.EachMissileInCircle(types.Ptf(99999, 99999), 5, func(*Object) bool { return true })
	// Remove mid-list elements via Sub5178E0 to cover prev != nil and next != nil for both PartsList and List.
	s.Map.Sub5178E0(true, &o1.ObjIndex[0])
	s.Map.Sub5178E0(false, &m1.ObjIndexBase)
	s.Map.Sub5178E0(false, &m2.ObjIndexBase)
	s.Map.Sub5178E0(false, &o2.ObjIndexBase)
	s.Map.Sub5178E0(false, &o1.ObjIndexBase)
	for i := 1; i < int(o1.ObjIndexCur); i++ {
		s.Map.Sub5178E0(true, &o1.ObjIndex[i])
	}
	for i := 0; i < int(o2.ObjIndexCur); i++ {
		s.Map.Sub5178E0(true, &o2.ObjIndex[i])
	}

	// Waypoint registration/deregistration edge cases (double register, unlink middle/head/tail, double unregister).
	wA := &Waypoint{PosVec: types.Ptf(300, 300), Flags: 1, Flags2: 0x1}
	wB := &Waypoint{PosVec: types.Ptf(300, 300), Flags: 1, Flags2: 0x1}
	wC := &Waypoint{PosVec: types.Ptf(300, 300), Flags: 1, Flags2: 0x1}
	s.Map.Nox_xxx_waypointMapRegister_5179B0(wA)
	s.Map.Nox_xxx_waypointMapRegister_5179B0(wA) // already registered
	s.Map.Nox_xxx_waypointMapRegister_5179B0(wB)
	s.Map.Nox_xxx_waypointMapRegister_5179B0(wC)
	var tok uint32 = 1
	s.Map.Sub518550Base(image.Rect(-5, -5, 100, 100), 0x1, false, &tok, func(*Waypoint) {})
	s.Map.Sub517A70(wB) // middle
	s.Map.Sub517A70(wC) // head
	s.Map.Sub517A70(wA) // last
	s.Map.Sub517A70(wA) // already unregistered

	// MapTraceObstacles: self, enemy unit, non-obstacle item, NoCollide/Door, circle hit, and all 4 box edges!
	from := &Object{
		serverHandle: s.handle,
		ObjClass:     object.ClassPlayer,
		ObjFlags:     object.FlagActive,
		PosVec:       types.Ptf(100, 200),
		NewPos:       types.Ptf(100, 200),
		Shape:        makeCircleShape(5),
		UpdateData:   unsafe.Pointer(&PlayerUpdateData{Player: &Player{}}),
	}
	enemy := &Object{
		serverHandle: s.handle,
		ObjClass:     object.ClassMonster,
		ObjFlags:     object.FlagActive,
		PosVec:       types.Ptf(120, 200),
		NewPos:       types.Ptf(120, 200),
		Shape:        makeCircleShape(5),
		UpdateData:   unsafe.Pointer(&MonsterUpdateData{}),
	}
	food := &Object{
		ObjClass: object.ClassFood,
		ObjFlags: object.FlagActive,
		PosVec:   types.Ptf(130, 200),
		NewPos:   types.Ptf(130, 200),
		Shape:    makeCircleShape(5),
	}
	noColl := &Object{
		ObjClass: object.ClassObstacle,
		ObjFlags: object.FlagActive | object.FlagNoCollide,
		PosVec:   types.Ptf(140, 200),
		NewPos:   types.Ptf(140, 200),
		Shape:    makeCircleShape(5),
	}
	s.Map.AddObjectToIndex(from)
	s.Map.AddObjectToIndex(enemy)
	s.Map.AddObjectToIndex(food)
	s.Map.AddObjectToIndex(noColl)
	if !s.MapTraceObstacles(from, types.Ptf(100, 200), types.Ptf(300, 200)) {
		t.Fatalf("MapTraceObstacles should pass enemy/food/noCollide")
	}

	// Circle obstacle blocks.
	circObs := &Object{
		ObjClass: object.ClassObstacle,
		ObjFlags: object.FlagActive | object.FlagShadow,
		PosVec:   types.Ptf(200, 200),
		NewPos:   types.Ptf(200, 200),
		Shape:    makeCircleShape(15),
	}
	s.Map.AddObjectToIndex(circObs)
	if s.MapTraceObstacles(from, types.Ptf(100, 200), types.Ptf(300, 200)) {
		t.Fatalf("MapTraceObstacles should be blocked by circle")
	}
	// MapTraceVision blocked by circle.
	targ := &Object{PosVec: types.Ptf(300, 200), NewPos: types.Ptf(300, 200)}
	if s.MapTraceVision(from, targ) {
		t.Fatalf("MapTraceVision should be blocked by shadow circle")
	}
	// Remove circObs.
	for i := 0; i < int(circObs.ObjIndexCur); i++ {
		s.Map.Sub5178E0(true, &circObs.ObjIndex[i])
	}
	s.Map.Sub5178E0(false, &circObs.ObjIndexBase)

	// Box obstacle: test all 4 edges in both MapTraceObstacles and MapTraceVision!
	boxObs := &Object{
		ObjClass: object.ClassObstacle,
		ObjFlags: object.FlagActive | object.FlagShadow,
		PosVec:   types.Ptf(500, 500),
		NewPos:   types.Ptf(500, 500),
		Shape: Shape{
			Kind: ShapeKindBox,
			Box:  ShapeBox{W: 60, H: 60},
		},
	}
	boxObs.Shape.Box.Calc()
	s.Map.AddObjectToIndex(boxObs)
	// Edge 1: Canon[(457.6,457.6),(500,500)] -> horizontal ray (458,480)-(499,480)
	// Edge 2: Canon[(500,457.6),(542.4,500)] -> horizontal ray (501,480)-(541,480)
	// Edge 3: Canon[(500,500),(542.4,542.4)] -> horizontal ray (501,520)-(541,520)
	// Edge 4: Canon[(457.6,500),(500,542.4)] -> horizontal ray (458,520)-(499,520)
	edgeRays := [][2]types.Pointf{
		{types.Ptf(458, 480), types.Ptf(499, 480)},
		{types.Ptf(501, 480), types.Ptf(541, 480)},
		{types.Ptf(501, 520), types.Ptf(541, 520)},
		{types.Ptf(458, 520), types.Ptf(499, 520)},
		{types.Ptf(460, 490), types.Ptf(465, 495)}, // inside bbox, miss all 4 edges
	}
	for i, ray := range edgeRays {
		gotObs := s.MapTraceObstacles(from, ray[0], ray[1])
		a := &Object{PosVec: ray[0]}
		b := &Object{PosVec: ray[1]}
		gotVis := s.MapTraceVision(a, b)
		if i < 4 && (gotObs || gotVis) {
			t.Fatalf("edge %d expected blocked: obs=%v vis=%v", i, gotObs, gotVis)
		}
		if i == 4 && (!gotObs || !gotVis) {
			t.Fatalf("miss ray expected clear: obs=%v vis=%v", gotObs, gotVis)
		}
	}

	// MapTraceVision with door target (int8(Class) < 0 && SubClass.Has(4)) and shadow door in between.
	doorUD := &DoorUpdateData{Angle: 16}
	doorTarg := &Object{
		ObjClass:    object.ClassDoor,
		ObjSubClass: 0x4,
		PosVec:      types.Ptf(740, 500),
		NewPos:      types.Ptf(740, 500),
		UpdateData:  unsafe.Pointer(doorUD),
	}
	shadowDoor := &Object{
		ObjClass:   object.ClassDoor,
		ObjFlags:   object.FlagActive | object.FlagShadow,
		PosVec:     types.Ptf(700, 500),
		NewPos:     types.Ptf(700, 500),
		UpdateData: unsafe.Pointer(doorUD),
		Shape:      makeCircleShape(50),
	}
	s.Map.AddObjectToIndex(shadowDoor)
	if s.MapTraceVision(&Object{PosVec: types.Ptf(680, 511)}, doorTarg) {
		t.Fatalf("MapTraceVision expected blocked by shadow door")
	}
	// Door with SubClass 0x4 doesn't block in loop -> returns true.
	shadowDoor.ObjSubClass = 0x4
	if !s.MapTraceVision(&Object{PosVec: types.Ptf(680, 511)}, doorTarg) {
		t.Fatalf("MapTraceVision expected clear when shadow door has SubClass 4")
	}

	// LineTraceXxx & IntersectLines edge cases.
	if !LineTraceXxx(types.Rectf{Min: types.Ptf(0, 5), Max: types.Ptf(10, 5)}, types.Rectf{Min: types.Ptf(5, 5), Max: types.Ptf(15, 5)}) {
		t.Fatalf("collinear horizontal LineTraceXxx should return true")
	}
	if LineTraceXxx(types.Rectf{Min: types.Ptf(0, 0), Max: types.Ptf(10, 10)}, types.Rectf{Min: types.Ptf(0, 2), Max: types.Ptf(10, 12)}) {
		t.Fatalf("parallel LineTraceXxx should return false")
	}
	if LineTraceXxx(types.Rectf{Min: types.Ptf(0, 0), Max: types.Ptf(10, 10)}, types.Rectf{Min: types.Ptf(2, 0), Max: types.Ptf(5, 1)}) {
		t.Fatalf("non-intersecting overlapping bbox LineTraceXxx should return false")
	}
	if LineTraceXxx(types.Rectf{Min: types.Ptf(0, 0), Max: types.Ptf(10, 5)}, types.Rectf{Min: types.Ptf(1, 3), Max: types.Ptf(4, 4)}) {
		t.Fatalf("second-branch non-intersecting LineTraceXxx should return false")
	}
	if _, ok := IntersectLines(types.Rectf{Min: types.Ptf(0, 0), Max: types.Ptf(1, 1)}, types.Rectf{Min: types.Ptf(5, 5), Max: types.Ptf(6, 6)}); ok {
		t.Fatalf("disjoint IntersectLines should return false")
	}
	if _, ok := IntersectLines(types.Rectf{Min: types.Ptf(0, 0), Max: types.Ptf(10, 10)}, types.Rectf{Min: types.Ptf(0, 1), Max: types.Ptf(10, 11)}); ok {
		t.Fatalf("parallel IntersectLines should return false")
	}
	if pt, ok := IntersectLines(types.Rectf{Min: types.Ptf(0, 0), Max: types.Ptf(10, 10)}, types.Rectf{Min: types.Ptf(0, 10), Max: types.Ptf(10, 0)}); !ok || pt.X != 5 || pt.Y != 5 {
		t.Fatalf("IntersectLines = %v, %v; want (5,5), true", pt, ok)
	}
}

func buildWallDefBin(name string, flags uint32, bricks []string, openSnd, closeSnd, breakSnd string, endTag uint32, withNeg1 bool) []byte {
	var b bytes.Buffer
	writeU8 := func(v byte) { b.WriteByte(v) }
	writeU32 := func(v uint32) { _ = binary.Write(&b, binary.LittleEndian, v) }
	writeI32 := func(v int32) { _ = binary.Write(&b, binary.LittleEndian, v) }
	writeStr8 := func(s string) {
		writeU8(byte(len(s)))
		b.WriteString(s)
	}
	writeU64Align := func(v uint64) {
		if over := b.Len() % 8; over != 0 {
			b.Write(make([]byte, 8-over))
		}
		_ = binary.Write(&b, binary.LittleEndian, v)
	}

	writeU32(0) // skipped 4 bytes
	writeStr8(name)
	writeU32(flags)
	writeI32(1)
	writeI32(2)
	writeU8(3)
	writeU8(100)
	writeU64Align(uint64(len(bricks)))
	for _, br := range bricks {
		writeStr8(br)
	}
	writeStr8(openSnd)
	writeStr8(closeSnd)
	writeStr8(breakSnd)
	writeU8(7)
	for dir := WallDirUp; dir <= WallDirLeftHalfArrowUp; dir++ {
		if dir == WallDirUp {
			writeU64Align(1)
			for kk := 0; kk < 4; kk++ {
				writeI32(int32(kk))
				writeI32(int32(kk + 10))
				if withNeg1 && kk == 0 {
					writeI32(-1)
					writeU8(0)
					writeStr8("img")
				} else {
					writeI32(0)
				}
			}
		} else {
			writeU64Align(0)
		}
	}
	writeU32(endTag)
	return b.Bytes()
}

func TestDifferentialWalls(t *testing.T) {
	s := newTestServer(t)
	s.Walls.Init()
	t.Cleanup(s.Walls.Free)
	s.Walls.ResetDefs()
	s.Walls.fast.invis = -1
	s.Walls.fast.invisBlock = -1

	// Empty defs lookups.
	if s.Walls.DefIndByName("MagicWallSystemUseOnly") != -1 || s.Walls.DefByInd(-1) != nil || s.Walls.DefByInd(0) != nil {
		t.Fatalf("empty DefIndByName/DefByInd mismatch")
	}

	// ReadWall error cases: too many bricks, bad END tag.
	readBytes := func(data []byte) error {
		buf, free := alloc.Make(data, len(data))
		defer free()
		mf := binfile.NewMemFile(unsafe.Pointer(&buf[0]), len(buf))
		defer alloc.Free(mf)
		return s.Walls.ReadWall(mf)
	}
	if err := readBytes(buildWallDefBin("BadBricks", 0, make([]string, 9), "", "", "", 0x454E4420, false)); err == nil {
		t.Fatalf("expected error for >8 bricks")
	}
	if err := readBytes(buildWallDefBin("BadEnd", 0, []string{"B1"}, "", "", "", 0x12345678, false)); err == nil {
		t.Fatalf("expected error for bad END tag")
	}

	// Valid wall defs: MagicWallSystemUseOnly (0), InvisibleWallSet (1), InvisibleBlockingWallSet (2), DefaultSounds (3).
	if err := readBytes(buildWallDefBin("MagicWallSystemUseOnly", 0x1, []string{"MyBrick"}, "OpenSnd", "CloseSnd", "BreakSnd", 0x454E4420, true)); err != nil {
		t.Fatalf("ReadWall 0: %v", err)
	}
	if err := readBytes(buildWallDefBin("InvisibleWallSet", 0x2, nil, "", "", "", 0x454E4420, false)); err != nil {
		t.Fatalf("ReadWall 1: %v", err)
	}
	if err := readBytes(buildWallDefBin("InvisibleBlockingWallSet", 0x0, nil, "", "", "", 0x454E4420, false)); err != nil {
		t.Fatalf("ReadWall 2: %v", err)
	}
	if len(s.Walls.Defs()) != 3 {
		t.Fatalf("Defs len = %d, want 3", len(s.Walls.Defs()))
	}
	def0 := s.Walls.DefByInd(0)
	def1 := s.Walls.DefByInd(1)
	if def0.BrickObject(0) != "MyBrick" || def0.OpenSound() != "OpenSnd" || def0.CloseSound() != "CloseSnd" || def0.BreakSound() != "BreakSnd" {
		t.Fatalf("def0 custom names mismatch")
	}
	if def1.BrickObject(0) != "Brick0" || def1.OpenSound() != "SecretWallOpen" || def1.CloseSound() != "SecretWallClose" || def1.BreakSound() != "WallDestroyed" {
		t.Fatalf("def1 default names mismatch")
	}
	if def0.Variations(0, 0) != 1 || def0.Sprite(0, 0, 0) != nil || def0.DrawOffset(0, 0, 0) != image.Pt(0, 10) {
		t.Fatalf("def0 sprite/variations/offset mismatch")
	}
	s.Walls.ResetSprites()
	if s.Walls.DefIndByName("missing") != -1 {
		t.Fatalf("DefIndByName(missing) != -1")
	}

	// Test cap error in ReadWall on a separate serverWalls.
	var fullWalls serverWalls
	fullWalls.defsCnt = cap(fullWalls.defs)
	if err := fullWalls.ReadWall(nil); err == nil {
		t.Fatalf("expected too many wall definitions error")
	}

	// ParseWallDir & WallDir.String.
	if d, ok := ParseWallDir("CROSS"); !ok || d != WallDirCross || d.String() != "CROSS" {
		t.Fatalf("ParseWallDir(CROSS) failed")
	}
	if _, ok := ParseWallDir("NOPE"); ok {
		t.Fatalf("ParseWallDir(NOPE) should fail")
	}
	if got := WallDir(99).String(); got != "WallDir(99)" {
		t.Fatalf("WallDir(99).String() = %q", got)
	}

	// Wall grid creation, lookup, ordering in indexY, deletion, breakable list.
	if s.Walls.CreateAtGrid(image.Pt(-1, 0)) != nil || s.Walls.GetWallAtGrid(image.Pt(1, 0)) != nil ||
		s.Walls.GetWallAtGrid(image.Pt(-2, 0)) != nil || s.Walls.GetWallAtGrid2(image.Pt(-1, 0)) != nil ||
		s.Walls.GetWallAtGridRaw(image.Pt(-1, 0)) != nil || s.Walls.IndexByY(-1) != nil {
		t.Fatalf("out-of-bounds wall checks failed")
	}

	// Place walls on same Y in out-of-order X to test addByY (middle, front, back) and same hash bucket (diff x/y with same &0x1FFF).
	wA := s.Walls.CreateAtGrid(image.Pt(10, 10))
	wB := s.Walls.CreateAtGrid(image.Pt(4, 10))
	wC := s.Walls.CreateAtGrid(image.Pt(6, 10))
	wD := s.Walls.CreateAtGrid(image.Pt(12, 10))
	// Hash collision in byPos: (10,10) has (10 + 10<<8)&0x1FFF = 0xA0A; (42,10) has (10 + 42<<8)&0x1FFF = 0xA0A!
	_ = s.Walls.CreateAtGrid(image.Pt(42, 10))
	if s.Walls.CreateAtGrid(image.Pt(10, 10)) != wA {
		t.Fatalf("duplicate CreateAtGrid did not return existing wall")
	}
	wA.Tile1 = 0
	wB.Tile1 = 1
	wC.Tile1 = 2
	if !s.Walls.IsSysUse(wA) || !s.Walls.IsInvisible(wB) || !s.Walls.IsInvisible(wC) {
		t.Fatalf("IsSysUse / IsInvisible mismatch")
	}
	if s.Walls.IndexByY(10) != wB {
		t.Fatalf("IndexByY(10) head should be wB (x=4)")
	}
	if s.Walls.GetWallAt(wA.Pos()) != wA {
		t.Fatalf("GetWallAt mismatch")
	}
	// GetWallNear: direct hit, neighbor hit, miss.
	if s.Walls.GetWallNear(wA.Pos()) != wA {
		t.Fatalf("GetWallNear direct hit failed")
	}
	if s.Walls.GetWallNear(wall.GridToPos(image.Pt(11, 10))) == nil {
		t.Fatalf("GetWallNear neighbor hit failed")
	}
	if s.Walls.GetWallNear(wall.GridToPos(image.Pt(200, 200))) != nil {
		t.Fatalf("GetWallNear miss should return nil")
	}

	// Wall accessors & JSON & nil receiver.
	var nilWall *Wall
	if nilWall.String() != "Wall(nil)" || nilWall.IsEnabled() || nilWall.Flags() != 0 || nilWall.dump() != nil {
		t.Fatalf("nil Wall helpers failed")
	}
	if wA.C() != unsafe.Pointer(wA) || wA.WallScriptID() != (10<<16)|10 || wA.ScriptID() != (10<<16)|10 ||
		wA.String() != "Wall(10, 10)" || wA.Door() != nil || wA.Flags() != 0 {
		t.Fatalf("Wall accessors failed")
	}
	secData := &SecretWallData{State: 1, Progress: 5, Flags: 0x2}
	wA.Flags4 = wall.FlagSecret
	wA.Data = unsafe.Pointer(secData)
	if !wA.IsEnabled() {
		t.Fatalf("secret wall State=1 should be enabled")
	}
	doorObj := &Object{serverHandle: s.handle, ObjClass: object.ClassDoor, UpdateData: unsafe.Pointer(&DoorUpdateData{Angle: 32, TargetAngle: 32})}
	wD.Flags4 = wall.FlagDoor
	wD.Data = unsafe.Pointer(doorObj)
	if wD.Door() != doorObj {
		t.Fatalf("wD.Door() mismatch")
	}
	if jdata, err := wD.MarshalJSON(); err != nil || len(jdata) == 0 {
		t.Fatalf("Wall.MarshalJSON failed: %v", err)
	}

	// Iterators: All, EachWallXxx, EachWallRaw, EachInGridRect, EachInGridCircle, EachInRect, EachInCircle (with early stop).
	if len(s.Walls.All()) != 5 {
		t.Fatalf("All() len = %d, want 5", len(s.Walls.All()))
	}
	var cnt int
	s.Walls.EachWallXxx(func(*Wall) bool { cnt++; return false })
	s.Walls.EachWallXxx(func(*Wall) bool { return true })
	s.Walls.EachWallRaw(func(*Wall) bool { return false })
	s.Walls.EachWallRaw(func(*Wall) bool { return true })
	s.Walls.EachInGridCircle(image.Pt(6, 10), 2, func(*Wall) bool { return false })
	wCorner := s.Walls.CreateAtGrid(image.Pt(7, 11))
	s.Walls.EachInGridCircle(image.Pt(6, 10), 1, func(*Wall) bool { return true }) // filters out (7,11) with d^2=2 > r^2=1
	s.Walls.EachInCircle(wC.Pos(), 200, func(*Wall) bool { return false })
	s.Walls.EachInCircle(wC.Pos(), 30, func(*Wall) bool { return true }) // filters out (7,11) at dist 32.5 > 30
	if wCorner != nil {
		s.Walls.DeleteAtGrid(image.Pt(7, 11))
	}
	if cur, _ := s.Walls.findByY(image.Pt(99, 10)); cur != nil {
		t.Fatalf("findByY missing expected nil")
	}

	// Breakable list & BreakByID.
	var nilBW *BreakableWall
	if nilBW.Next() != nil {
		t.Fatalf("nil BreakableWall.Next != nil")
	}
	wA.Field10 = 55
	wB.Field10 = 66
	s.Walls.AddBreakable(wA)
	s.Walls.AddBreakable(wB)
	s.Walls.BreakByID(55)
	if !wA.Flags4.Has(wall.FlagBroken) {
		t.Fatalf("BreakByID(55) did not break wA")
	}
	s.Walls.BreakByID(999) // miss
	s.Walls.ClearBreakable()
	if s.Walls.FirstBreakable() != nil {
		t.Fatalf("ClearBreakable failed")
	}

	// DeleteAtGrid: missing, out-of-bounds, head & non-head in byPos/byY/head, and exhausted freeList.
	s.Walls.DeleteAtGrid(image.Pt(-1, 0))
	s.Walls.DeleteAtGrid(image.Pt(99, 99))
	s.Walls.DeleteAtGrid(image.Pt(10, 10)) // collides with wColl in byPos
	s.Walls.DeleteAtGrid(image.Pt(42, 10))
	s.Walls.DeleteAtGrid(image.Pt(4, 10)) // head of indexY[10]
	// Link s.Walls.head via NextByY24 so delete(wl) hits prev != nil too!
	wC.NextByY24 = wD
	s.Walls.head = wC
	s.Walls.DeleteAtGrid(image.Pt(12, 10))
	// find miss path (deleteByPos succeeds, find returns nil,prev -> delete unlinks head)
	s.Walls.DeleteAtGrid(image.Pt(6, 10))

	// Exhaust freeList check in CreateAtGrid.
	savedFree := s.Walls.freeList
	s.Walls.freeList = nil
	if s.Walls.CreateAtGrid(image.Pt(2, 2)) != nil {
		t.Fatalf("CreateAtGrid with empty freeList should return nil")
	}
	s.Walls.freeList = savedFree

	// addByPos out-of-grid panics.
	func() {
		defer func() {
			if recover() == nil {
				t.Fatalf("expected addByPos out of grid to panic")
			}
		}()
		s.Walls.addByPos(&Wall{}, image.Pt(-1, 0))
	}()

	// Sub_57B500, MapTraceRay9, MapTraceRay, MapTraceRayAt, mapTraceRayLookup, RandomReachablePointAround.
	s.Walls.Reset()
	if s.Sub_57B500(image.Pt(-1, 0), 0) != -1 || s.Sub_57B500(image.Pt(2, 2), 0) != -1 {
		t.Fatalf("Sub_57B500 oob/empty != -1")
	}

	// Normal wall, window wall, secret wall open (Progress > 11).
	wn := s.Walls.CreateAtGrid(image.Pt(2, 2))
	wn.Tile1 = 0
	wn.Dir0 = byte(WallDirCross)
	if s.Sub_57B500(image.Pt(2, 2), 0) != int8(WallDirCross) {
		t.Fatalf("Sub_57B500 normal wall mismatch")
	}
	wn.Flags4 = wall.FlagWindow
	if s.Sub_57B500(image.Pt(2, 2), 0) != -1 || s.Sub_57B500(image.Pt(2, 2), 0x40) != int8(WallDirCross) {
		t.Fatalf("Sub_57B500 window wall mismatch")
	}
	wn.Flags4 = wall.FlagSecret
	wn.Data = unsafe.Pointer(&SecretWallData{Progress: 12, Flags: 0x2})
	if s.Sub_57B500(image.Pt(2, 2), 0) != -1 {
		t.Fatalf("Sub_57B500 open secret wall mismatch")
	}

	// Door wall tests in Sub_57B500.
	wd := s.Walls.CreateAtGrid(image.Pt(4, 4))
	wd.Flags4 = wall.FlagDoor
	wd.Tile1 = 0
	if s.Sub_57B500(image.Pt(4, 4), 0) != -1 { // flags&0x10 == 0
		t.Fatalf("door without flag 0x10 should return -1")
	}
	if s.Sub_57B500(image.Pt(4, 4), 0x10) != -1 { // nil obj
		t.Fatalf("door with nil Data should return -1")
	}
	dUD := &DoorUpdateData{Lock: 0, Angle: 16, TargetAngle: 16}
	dObj := &Object{ObjClass: object.ClassDoor, UpdateData: unsafe.Pointer(dUD)}
	wd.Data = unsafe.Pointer(dObj)
	// flags&0x8 != 0 with Lock==0 -> -1
	if s.Sub_57B500(image.Pt(4, 4), 0x18) != -1 {
		t.Fatalf("unlocked door with flag 0x8 should return -1")
	}
	// KeyHolder with matching key -> clears keyHolderSet and returns -1.
	_ = s.Types.ReadObjectType(&things.Thing{Name: "SilverKey"})
	sKeyInd := s.Types.IndByID("SilverKey")
	keyHolder := &Object{InvFirstItem: &Object{TypeInd: uint16(sKeyInd), ObjClass: object.ClassKey}}
	dUD.Lock = 1
	s.Doors.SetKeyHolder(nil)
	s.Doors.SetKeyHolder(keyHolder)
	if s.Sub_57B500(image.Pt(4, 4), 0x18) != -1 || s.Doors.keyHolderSet {
		t.Fatalf("keyHolder match should return -1 and clear keyHolderSet")
	}
	// SubClass 0x4 with flags bit 7 clear -> -1.
	dObj.ObjSubClass = 0x4
	if s.Sub_57B500(image.Pt(4, 4), 0x10) != -1 {
		t.Fatalf("door SubClass 0x4 with bit7=0 should return -1")
	}
	dObj.ObjSubClass = 0
	// Moving door (Angle != TargetAngle) -> -1.
	dUD.TargetAngle = 20
	if s.Sub_57B500(image.Pt(4, 4), 0x10) != -1 {
		t.Fatalf("moving door should return -1")
	}
	// All 4 quadrants + cardinal (4 -> -1) of DoorSize(ang).
	for ang, want := range map[uint32]int8{
		16: 1,  // dx>0, dy>0
		0:  1,  // dx<0, dy<0
		24: 0,  // dx<0, dy>0
		8:  0,  // dx>0, dy<0
		4:  -1, // cardinal
	} {
		dUD.Angle = ang
		dUD.TargetAngle = ang
		if got := s.Sub_57B500(image.Pt(4, 4), 0x10); got != want {
			t.Fatalf("Sub_57B500 door ang=%d = %d, want %d", ang, got, want)
		}
	}

	// MapTraceRayAt / MapTraceRay9 / mapTraceRayLookup / RandomReachablePointAround.
	if s.MapTraceRay9(types.Ptf(-30, -30), types.Ptf(100, 100)) {
		t.Fatalf("MapTraceRay9 oob start should return false")
	}
	// Out-of-bounds lookup in mapTraceRayLookup.
	if _, ok := s.mapTraceRayLookup(image.Pt(-1, 0), types.Ptf(0, 0), 0); ok {
		t.Fatalf("mapTraceRayLookup oob should return false")
	}
	// Put a blocking wall at (6,6) with def0 (Flags32=0x1).
	wBlock := s.Walls.CreateAtGrid(image.Pt(6, 6))
	wBlock.Tile1 = 0
	wBlock.Dir0 = byte(WallDirCross)
	var hitPos types.Pointf
	var hitGrid image.Point
	pStart := wall.GridToPos(image.Pt(4, 6))
	pEnd := wall.GridToPos(image.Pt(8, 6))
	if s.MapTraceRayAt(pStart, pEnd, &hitPos, &hitGrid, MapTraceFlag1|MapTraceFlag4) {
		t.Fatalf("MapTraceRayAt should hit wall at (6,6)")
	}
	// Without MapTraceFlag1, odd-parity wall (5,6) triggers wl == nil in mapTraceRayLookup.
	wOdd := s.Walls.CreateAtGrid(image.Pt(5, 6))
	wOdd.Tile1 = 0
	wOdd.Dir0 = byte(WallDirCross)
	if _, ok := s.mapTraceRayLookup(image.Pt(5, 6), pStart, 0); ok {
		t.Fatalf("odd-parity wall without Flag1 should return false")
	}
	// Secret wall with Flag8 and SecretWallData.Flags&0x2 != 0.
	wBlock.Flags4 = wall.FlagSecret
	wBlock.Data = unsafe.Pointer(&SecretWallData{Progress: 0, Flags: 0x2})
	if _, ok := s.mapTraceRayLookup(image.Pt(6, 6), pStart, MapTraceFlag1|MapTraceFlag8); ok {
		t.Fatalf("secret wall with Flag8 should return false")
	}
	wBlock.Flags4 = 0
	// def1 has Flags32 = 0x2 -> returns false.
	wBlock.Tile1 = 1
	if _, ok := s.mapTraceRayLookup(image.Pt(6, 6), pStart, MapTraceFlag1); ok {
		t.Fatalf("def1 Flags32&0x2 should return false")
	}
	// def2 has Flags32 = 0x0 with MapTraceFlag7 -> returns false.
	wBlock.Tile1 = 2
	if _, ok := s.mapTraceRayLookup(image.Pt(6, 6), pStart, MapTraceFlag1|MapTraceFlag7); ok {
		t.Fatalf("def2 with Flag7 should return false")
	}

	// RandomReachablePointAround: clear (finds point) and completely blocked (returns pos).
	s.Walls.Reset()
	pt := s.RandomReachablePointAround(50, types.Ptf(500, 500))
	if pt == types.Ptf(500, 500) {
		t.Fatalf("RandomReachablePointAround on open map should move")
	}
	// Out of bounds start -> MapTraceRay always returns false -> falls through 64 tries and returns pos.
	oob := types.Ptf(-100, -100)
	if got := s.RandomReachablePointAround(50, oob); got != oob {
		t.Fatalf("RandomReachablePointAround oob = %v, want %v", got, oob)
	}
}
