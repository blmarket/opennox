package noxscript

import (
	"fmt"
	"image"
	"testing"

	"github.com/opennox/libs/player"
	"github.com/opennox/libs/types"
	"github.com/opennox/noxscript/ns/asm"
	ns4 "github.com/opennox/noxscript/ns/v4"
	"github.com/opennox/noxscript/ns/v4/audio"
	"github.com/opennox/noxscript/ns/v4/class"
	"github.com/opennox/noxscript/ns/v4/damage"
	"github.com/opennox/noxscript/ns/v4/effect"
	"github.com/opennox/noxscript/ns/v4/enchant"
	"github.com/opennox/noxscript/ns/v4/spell"
	"github.com/opennox/noxscript/ns/v4/subclass"
)

type callLog struct {
	calls []string
}

func (l *callLog) add(format string, args ...any) {
	l.calls = append(l.calls, fmt.Sprintf(format, args...))
}

func (l *callLog) reset() {
	l.calls = nil
}

func (l *callLog) require(t *testing.T, want ...string) {
	t.Helper()
	if len(l.calls) != len(want) {
		t.Fatalf("calls = %q (len %d), want %q (len %d)", l.calls, len(l.calls), want, len(want))
	}
	for i := range want {
		if l.calls[i] != want[i] {
			t.Fatalf("call[%d] = %q, want %q (all: %q)", i, l.calls[i], want[i], l.calls)
		}
	}
	l.reset()
}

type valKind string

const (
	kindU32    valKind = "u32"
	kindI32    valKind = "i32"
	kindF32    valKind = "f32"
	kindBool   valKind = "bool"
	kindString valKind = "string"
	kindHandle valKind = "handle"
	kindPoint  valKind = "point"
	kindPointf valKind = "pointf"
	kindWallG  valKind = "wallGroup"
	kindWp     valKind = "waypoint"
	kindWpG    valKind = "wpGroup"
	kindObj    valKind = "obj"
	kindObjG   valKind = "objGroup"
)

type stackVal struct {
	kind valKind
	val  any
}

type fakeVM struct {
	t        *testing.T
	ns       *fakeNS
	dpos     image.Point
	dposf    types.Pointf
	nameSuff string
	stack    []stackVal
}

func newFakeVM(t *testing.T) (*fakeVM, *fakeNS, *callLog) {
	t.Helper()
	log := &callLog{}
	fns := &fakeNS{
		log:        log,
		objects:    make(map[string]ns4.Obj),
		objGroups:  make(map[string]ns4.ObjGroup),
		walls:      make(map[image.Point]ns4.WallObj),
		wallGroups: make(map[string]ns4.WallGroupObj),
		waypoints:  make(map[string]ns4.WaypointObj),
		wpGroups:   make(map[string]ns4.WaypointGroupObj),
	}
	return &fakeVM{t: t, ns: fns}, fns, log
}

func (v *fakeVM) NoxScript() ns4.Implementation { return v.ns }
func (v *fakeVM) DPos() image.Point           { return v.dpos }
func (v *fakeVM) DPosf() types.Pointf         { return v.dposf }
func (v *fakeVM) NameSuff() string            { return v.nameSuff }

func (v *fakeVM) push(k valKind, val any) {
	v.stack = append(v.stack, stackVal{kind: k, val: val})
}

func (v *fakeVM) pop(want valKind) any {
	v.t.Helper()
	if len(v.stack) == 0 {
		v.t.Fatalf("stack underflow expecting %s", want)
	}
	top := v.stack[len(v.stack)-1]
	v.stack = v.stack[:len(v.stack)-1]
	if top.kind != want {
		v.t.Fatalf("stack type mismatch: got %s (%#v), want %s", top.kind, top.val, want)
	}
	return top.val
}

func (v *fakeVM) PushU32(x uint32)        { v.push(kindU32, x) }
func (v *fakeVM) PushI32(x int32)         { v.push(kindI32, x) }
func (v *fakeVM) PushF32(x float32)       { v.push(kindF32, x) }
func (v *fakeVM) PushBool(x bool)         { v.push(kindBool, x) }
func (v *fakeVM) PushString(x string)     { v.push(kindString, x) }
func (v *fakeVM) PushHandleNS(h ns4.Handle) { v.push(kindHandle, h) }

func (v *fakeVM) PushPoint(p image.Point)         { v.push(kindPoint, p) }
func (v *fakeVM) PushPointf(p types.Pointf)       { v.push(kindPointf, p) }
func (v *fakeVM) PushWallGroupNS(g ns4.WallGroupObj) { v.push(kindWallG, g) }
func (v *fakeVM) PushWaypointNS(w ns4.WaypointObj)   { v.push(kindWp, w) }
func (v *fakeVM) PushWpGroupNS(g ns4.WaypointGroupObj) { v.push(kindWpG, g) }
func (v *fakeVM) PushObjectNS(o ns4.Obj)          { v.push(kindObj, o) }
func (v *fakeVM) PushObjGroupNS(g ns4.ObjGroup)   { v.push(kindObjG, g) }

func (v *fakeVM) PopI32() int32        { return v.pop(kindI32).(int32) }
func (v *fakeVM) PopU32() uint32       { return v.pop(kindU32).(uint32) }
func (v *fakeVM) PopF32() float32      { return v.pop(kindF32).(float32) }
func (v *fakeVM) PopBool() bool        { return v.pop(kindBool).(bool) }
func (v *fakeVM) PopString() string    { return v.pop(kindString).(string) }
func (v *fakeVM) PopPoint() image.Point  { return v.pop(kindPoint).(image.Point) }
func (v *fakeVM) PopPointf() types.Pointf { return v.pop(kindPointf).(types.Pointf) }

func (v *fakeVM) PopWallGroupNS() ns4.WallGroupObj {
	val := v.pop(kindWallG)
	if val == nil {
		return nil
	}
	return val.(ns4.WallGroupObj)
}

func (v *fakeVM) PopWaypointNS() ns4.WaypointObj {
	val := v.pop(kindWp)
	if val == nil {
		return nil
	}
	return val.(ns4.WaypointObj)
}

func (v *fakeVM) PopWpGroupNS() ns4.WaypointGroupObj {
	val := v.pop(kindWpG)
	if val == nil {
		return nil
	}
	return val.(ns4.WaypointGroupObj)
}

func (v *fakeVM) PopObjectNS() ns4.Obj {
	val := v.pop(kindObj)
	if val == nil {
		return nil
	}
	return val.(ns4.Obj)
}

func (v *fakeVM) PopObjGroupNS() ns4.ObjGroup {
	val := v.pop(kindObjG)
	if val == nil {
		return nil
	}
	return val.(ns4.ObjGroup)
}

func (v *fakeVM) PopHandleNS() ns4.Handle {
	val := v.pop(kindHandle)
	if val == nil {
		return nil
	}
	return val.(ns4.Handle)
}

func (v *fakeVM) requireEmpty() {
	v.t.Helper()
	if len(v.stack) != 0 {
		v.t.Fatalf("expected empty stack, remaining: %#v", v.stack)
	}
}

func (v *fakeVM) call(op asm.Builtin) int {
	v.t.Helper()
	ret, ok := CallBuiltin(v, op)
	if !ok {
		v.t.Fatalf("builtin %v not registered", op)
	}
	return ret
}

func (v *fakeVM) callZero(op asm.Builtin) {
	v.t.Helper()
	if ret := v.call(op); ret != 0 {
		v.t.Fatalf("builtin %v returned %d, want 0", op, ret)
	}
}

// fakeNS implements the subset of ns4.Implementation used by server/noxscript.
type fakeNS struct {
	ns4.Implementation
	log *callLog

	triggerObj ns4.Obj
	callerObj  ns4.Obj
	hostObj    ns4.Obj
	createdObj ns4.Obj

	objects    map[string]ns4.Obj
	objGroups  map[string]ns4.ObjGroup
	walls      map[image.Point]ns4.WallObj
	wallGroups map[string]ns4.WallGroupObj
	waypoints  map[string]ns4.WaypointObj
	wpGroups   map[string]ns4.WaypointGroupObj

	randInt   int
	randFloat float32
	charData  map[int]int
	unused5e  int

	gameBalls map[int]bool
	crowns    map[int]bool
	summoned  map[int]bool
	answers   map[int]ns4.DialogAnswer
}

func objID(o ns4.Obj) int {
	if o == nil {
		return 0
	}
	return o.ScriptID()
}

func wpID(w ns4.WaypointObj) int {
	if w == nil {
		return 0
	}
	return w.ScriptID()
}

func objGroupID(g ns4.ObjGroup) int {
	if g == nil {
		return 0
	}
	return g.ScriptID()
}

func posStr(p ns4.Positioner) string {
	if p == nil {
		return "<nil>"
	}
	if o, ok := p.(ns4.Obj); ok {
		return fmt.Sprintf("obj#%d", o.ScriptID())
	}
	if w, ok := p.(ns4.WaypointObj); ok {
		return fmt.Sprintf("wp#%d", w.ScriptID())
	}
	pt := p.Pos()
	return fmt.Sprintf("pt(%.2f,%.2f)", pt.X, pt.Y)
}

func durStr(d ns4.Duration) string {
	if f, ok := d.Frames(); ok {
		return fmt.Sprintf("%df", f)
	}
	if tm, ok := d.Time(); ok {
		return tm.String()
	}
	return "other"
}

func (n *fakeNS) AudioEvent(snd audio.Name, p ns4.Positioner) {
	n.log.add("AudioEvent(%s,%s)", snd, posStr(p))
}
func (n *fakeNS) Music(m, v int)  { n.log.add("Music(%d,%d)", m, v) }
func (n *fakeNS) MusicPushEvent() { n.log.add("MusicPushEvent()") }
func (n *fakeNS) MusicPopEvent()  { n.log.add("MusicPopEvent()") }
func (n *fakeNS) MusicEvent()     { n.log.add("MusicEvent()") }

func (n *fakeNS) RandomFloat(min, max float32) float32 {
	n.log.add("RandomFloat(%.2f,%.2f)", min, max)
	return n.randFloat
}
func (n *fakeNS) Random(min, max int) int {
	n.log.add("Random(%d,%d)", min, max)
	return n.randInt
}
func (n *fakeNS) EndGame(c player.Class)  { n.log.add("EndGame(%d)", c) }
func (n *fakeNS) ImmediateBlind()         { n.log.add("ImmediateBlind()") }
func (n *fakeNS) WideScreen(enable bool)  { n.log.add("WideScreen(%v)", enable) }
func (n *fakeNS) AutoSave()               { n.log.add("AutoSave()") }
func (n *fakeNS) DeathScreen(which int)   { n.log.add("DeathScreen(%d)", which) }
func (n *fakeNS) StartupScreen(which int) { n.log.add("StartupScreen(%d)", which) }
func (n *fakeNS) Print(msg ns4.StringID)  { n.log.add("Print(%s)", msg) }
func (n *fakeNS) PrintToAll(msg ns4.StringID) {
	n.log.add("PrintToAll(%s)", msg)
}
func (n *fakeNS) UnBlind() { n.log.add("UnBlind()") }
func (n *fakeNS) Blind()   { n.log.add("Blind()") }
func (n *fakeNS) JournalEntry(obj ns4.Obj, msg ns4.StringID, typ ns4.EntryType) {
	n.log.add("JournalEntry(%d,%s,%d)", objID(obj), msg, typ)
}
func (n *fakeNS) GetCharacterData(fld int) int {
	n.log.add("GetCharacterData(%d)", fld)
	return n.charData[fld]
}

func (n *fakeNS) Effect(eff effect.Effect, p1, p2 ns4.Positioner) {
	n.log.add("Effect(%s,%s,%s)", eff, posStr(p1), posStr(p2))
}
func (n *fakeNS) CastSpell(sp spell.Spell, src, dst ns4.Positioner) {
	n.log.add("CastSpell(%s,%s,%s)", sp, posStr(src), posStr(dst))
}

func (n *fakeNS) NoWallSound(v bool) { n.log.add("NoWallSound(%v)", v) }
func (n *fakeNS) Wall(x, y int) ns4.WallObj {
	n.log.add("Wall(%d,%d)", x, y)
	return n.walls[image.Pt(x, y)]
}
func (n *fakeNS) WallGroup(name string) ns4.WallGroupObj {
	n.log.add("WallGroup(%s)", name)
	return n.wallGroups[name]
}

func (n *fakeNS) Waypoint(name string) ns4.WaypointObj {
	n.log.add("Waypoint(%s)", name)
	return n.waypoints[name]
}
func (n *fakeNS) WaypointGroup(name string) ns4.WaypointGroupObj {
	n.log.add("WaypointGroup(%s)", name)
	return n.wpGroups[name]
}

func (n *fakeNS) Object(name string) ns4.Obj {
	n.log.add("Object(%s)", name)
	return n.objects[name]
}
func (n *fakeNS) ObjectGroup(name string) ns4.ObjGroup {
	n.log.add("ObjectGroup(%s)", name)
	return n.objGroups[name]
}
func (n *fakeNS) CreateObject(typ ns4.ObjTypeName, pos ns4.Positioner) ns4.Obj {
	n.log.add("CreateObject(%s,%s)", typ, posStr(pos))
	return n.createdObj
}
func (n *fakeNS) GetTrigger() ns4.Obj { return n.triggerObj }
func (n *fakeNS) GetCaller() ns4.Obj  { return n.callerObj }
func (n *fakeNS) GetHost() ns4.Obj    { return n.hostObj }
func (n *fakeNS) IsTrigger(obj ns4.Obj) bool {
	n.log.add("IsTrigger(%d)", objID(obj))
	return n.triggerObj != nil && objID(obj) == objID(n.triggerObj)
}
func (n *fakeNS) IsCaller(obj ns4.Obj) bool {
	n.log.add("IsCaller(%d)", objID(obj))
	return n.callerObj != nil && objID(obj) == objID(n.callerObj)
}
func (n *fakeNS) ClearMessages(pl ns4.Obj) {
	n.log.add("ClearMessages(%d)", objID(pl))
}
func (n *fakeNS) DestroyEveryChat() { n.log.add("DestroyEveryChat()") }
func (n *fakeNS) IsGameBall(obj ns4.Obj) bool {
	n.log.add("IsGameBall(%d)", objID(obj))
	return n.gameBalls[objID(obj)]
}
func (n *fakeNS) IsCrown(obj ns4.Obj) bool {
	n.log.add("IsCrown(%d)", objID(obj))
	return n.crowns[objID(obj)]
}
func (n *fakeNS) IsSummoned(obj ns4.Obj) bool {
	n.log.add("IsSummoned(%d)", objID(obj))
	return n.summoned[objID(obj)]
}
func (n *fakeNS) SetDialog(obj ns4.Obj, typ ns4.DialogType, start, end ns4.Func) {
	n.log.add("SetDialog(%d,%s,%v,%v)", objID(obj), typ, start, end)
}
func (n *fakeNS) StartDialog(o1, o2 ns4.Obj) {
	n.log.add("StartDialog(%d,%d)", objID(o1), objID(o2))
}
func (n *fakeNS) GetAnswer(obj ns4.Obj) ns4.DialogAnswer {
	n.log.add("GetAnswer(%d)", objID(obj))
	return n.answers[objID(obj)]
}
func (n *fakeNS) CancelDialog(obj ns4.Obj) {
	n.log.add("CancelDialog(%d)", objID(obj))
}
func (n *fakeNS) StoryPic(obj ns4.Obj, name string) {
	n.log.add("StoryPic(%d,%s)", objID(obj), name)
}
func (n *fakeNS) TellStory(snd audio.Name, story ns4.StringID) {
	n.log.add("TellStory(%s,%s)", snd, story)
}

func (n *fakeNS) Unused1f(a int)    { n.log.add("Unused1f(%d)", a) }
func (n *fakeNS) Unused20(a int)    { n.log.add("Unused20(%d)", a) }
func (n *fakeNS) Unused50()         { n.log.add("Unused50()") }
func (n *fakeNS) Unused58(a, b int) { n.log.add("Unused58(%d,%d)", a, b) }
func (n *fakeNS) Unused59(a, b int) { n.log.add("Unused59(%d,%d)", a, b) }
func (n *fakeNS) Unused5a(a, b int) { n.log.add("Unused5a(%d,%d)", a, b) }
func (n *fakeNS) Unused5b(a, b int) { n.log.add("Unused5b(%d,%d)", a, b) }
func (n *fakeNS) Unused5c(a, b int) { n.log.add("Unused5c(%d,%d)", a, b) }
func (n *fakeNS) Unused5d(a, b int) { n.log.add("Unused5d(%d,%d)", a, b) }
func (n *fakeNS) Unused5e(s string) int {
	n.log.add("Unused5e(%s)", s)
	return n.unused5e
}
func (n *fakeNS) Unused74(a, b int) { n.log.add("Unused74(%d,%d)", a, b) }
func (n *fakeNS) Unknownc4()        { n.log.add("Unknownc4()") }

// fakeObj implements the subset of ns4.Obj used by server/noxscript.
type fakeObj struct {
	ns4.Obj
	id  int
	log *callLog

	pos           ns4.Pointf
	z             float32
	enabled       bool
	locked        bool
	classes       map[class.Class]bool
	subclasses    map[subclass.SubClass]bool
	enchants      map[enchant.Enchant]bool
	curHP         int
	maxHP         int
	dir           ns4.Direction
	score         int
	gold          int
	elevatorStat  int
	owner         ns4.Obj
	ownerGroup    ns4.ObjGroup
	lastItem      ns4.Obj
	prevItem      ns4.Obj
	holder        ns4.Obj
	mover         ns4.Obj
	items         map[int]bool
	pickupOK      bool
	dropOK        bool
	attackedBy    map[int]bool
	canSee        map[int]bool
	awardSpellOK  bool
}

func newFakeObj(id int, log *callLog) *fakeObj {
	return &fakeObj{
		id:         id,
		log:        log,
		classes:    make(map[class.Class]bool),
		subclasses: make(map[subclass.SubClass]bool),
		enchants:   make(map[enchant.Enchant]bool),
		items:      make(map[int]bool),
		attackedBy: make(map[int]bool),
		canSee:     make(map[int]bool),
	}
}

func (o *fakeObj) ScriptID() int    { return o.id }
func (o *fakeObj) ObjScriptID() int { return o.id }
func (o *fakeObj) Pos() ns4.Pointf  { return o.pos }
func (o *fakeObj) SetPos(p ns4.Pointf) {
	o.pos = p
	o.log.add("obj#%d.SetPos(%.2f,%.2f)", o.id, p.X, p.Y)
}
func (o *fakeObj) Z() float32 { return o.z }
func (o *fakeObj) SetZ(z float32) {
	o.z = z
	o.log.add("obj#%d.SetZ(%.2f)", o.id, z)
}
func (o *fakeObj) IsEnabled() bool { return o.enabled }
func (o *fakeObj) Enable(v bool) {
	o.enabled = v
	o.log.add("obj#%d.Enable(%v)", o.id, v)
}
func (o *fakeObj) Toggle() bool {
	o.enabled = !o.enabled
	o.log.add("obj#%d.Toggle()", o.id)
	return o.enabled
}
func (o *fakeObj) HasClass(c class.Class) bool {
	o.log.add("obj#%d.HasClass(%s)", o.id, c)
	return o.classes[c]
}
func (o *fakeObj) HasSubclass(sc subclass.SubClass) bool {
	o.log.add("obj#%d.HasSubclass(%s)", o.id, sc)
	return o.subclasses[sc]
}
func (o *fakeObj) CurrentHealth() int { return o.curHP }
func (o *fakeObj) MaxHealth() int     { return o.maxHP }
func (o *fakeObj) RestoreHealth(v int) {
	o.curHP += v
	o.log.add("obj#%d.RestoreHealth(%d)", o.id, v)
}
func (o *fakeObj) Direction() ns4.Direction { return o.dir }
func (o *fakeObj) LookWithAngle(angle int) {
	o.log.add("obj#%d.LookWithAngle(%d)", o.id, angle)
}
func (o *fakeObj) LookAtObject(t ns4.Positioner) {
	o.log.add("obj#%d.LookAtObject(%s)", o.id, posStr(t))
}
func (o *fakeObj) LookAtDirection(d ns4.Direction) {
	o.dir = d
	o.log.add("obj#%d.LookAtDirection(%d)", o.id, d)
}
func (o *fakeObj) Delete() { o.log.add("obj#%d.Delete()", o.id) }
func (o *fakeObj) DeleteAfter(dt ns4.Duration) {
	o.log.add("obj#%d.DeleteAfter(%s)", o.id, durStr(dt))
}
func (o *fakeObj) ApplyForce(v ns4.Pointf) {
	o.log.add("obj#%d.ApplyForce(%.2f,%.2f)", o.id, v.X, v.Y)
}
func (o *fakeObj) PushTo(pos ns4.Positioner, force float32) {
	o.log.add("obj#%d.PushTo(%s,%.2f)", o.id, posStr(pos), force)
}
func (o *fakeObj) Freeze(v bool) { o.log.add("obj#%d.Freeze(%v)", o.id, v) }
func (o *fakeObj) Pickup(item ns4.Obj) bool {
	o.log.add("obj#%d.Pickup(%d)", o.id, objID(item))
	return o.pickupOK
}
func (o *fakeObj) Drop(item ns4.Obj) bool {
	o.log.add("obj#%d.Drop(%d)", o.id, objID(item))
	return o.dropOK
}
func (o *fakeObj) HasOwner(owner ns4.Obj) bool {
	o.log.add("obj#%d.HasOwner(%d)", o.id, objID(owner))
	return o.owner != nil && objID(o.owner) == objID(owner)
}
func (o *fakeObj) SetOwner(owner ns4.Obj) {
	o.owner = owner
	o.log.add("obj#%d.SetOwner(%d)", o.id, objID(owner))
}
func (o *fakeObj) SetOwners(g ns4.ObjGroup) {
	o.ownerGroup = g
	o.log.add("obj#%d.SetOwners(%d)", o.id, objGroupID(g))
}
func (o *fakeObj) HasOwnerIn(g ns4.ObjGroup) bool {
	o.log.add("obj#%d.HasOwnerIn(%d)", o.id, objGroupID(g))
	return o.ownerGroup != nil && g != nil && objGroupID(o.ownerGroup) == objGroupID(g)
}
func (o *fakeObj) Return() { o.log.add("obj#%d.Return()", o.id) }
func (o *fakeObj) Idle()   { o.log.add("obj#%d.Idle()", o.id) }
func (o *fakeObj) Wander() { o.log.add("obj#%d.Wander()", o.id) }
func (o *fakeObj) Follow(t ns4.Positioner) {
	o.log.add("obj#%d.Follow(%s)", o.id, posStr(t))
}
func (o *fakeObj) Hunt() { o.log.add("obj#%d.Hunt()", o.id) }
func (o *fakeObj) WalkTo(p ns4.Pointf) {
	o.log.add("obj#%d.WalkTo(%.2f,%.2f)", o.id, p.X, p.Y)
}
func (o *fakeObj) CreateMover(wp ns4.WaypointObj, speed float32) ns4.Obj {
	o.log.add("obj#%d.CreateMover(%d,%.2f)", o.id, wpID(wp), speed)
	return o.mover
}
func (o *fakeObj) IsLocked() bool { return o.locked }
func (o *fakeObj) Lock(v bool) {
	o.locked = v
	o.log.add("obj#%d.Lock(%v)", o.id, v)
}
func (o *fakeObj) GetLastItem() ns4.Obj {
	o.log.add("obj#%d.GetLastItem()", o.id)
	return o.lastItem
}
func (o *fakeObj) GetPreviousItem() ns4.Obj {
	o.log.add("obj#%d.GetPreviousItem()", o.id)
	return o.prevItem
}
func (o *fakeObj) HasItem(item ns4.Obj) bool {
	o.log.add("obj#%d.HasItem(%d)", o.id, objID(item))
	return o.items[objID(item)]
}
func (o *fakeObj) GetHolder() ns4.Obj {
	o.log.add("obj#%d.GetHolder()", o.id)
	return o.holder
}
func (o *fakeObj) RaiseZombie()            { o.log.add("obj#%d.RaiseZombie()", o.id) }
func (o *fakeObj) ZombieStayDown()         { o.log.add("obj#%d.ZombieStayDown()", o.id) }
func (o *fakeObj) GetElevatorStatus() int  { return o.elevatorStat }
func (o *fakeObj) Move(wp ns4.WaypointObj) { o.log.add("obj#%d.Move(%d)", o.id, wpID(wp)) }
func (o *fakeObj) Damage(src ns4.Obj, dmg int, typ damage.Type) bool {
	o.log.add("obj#%d.Damage(%d,%d,%d)", o.id, objID(src), dmg, typ)
	return true
}
func (o *fakeObj) ChangeScore(v int) {
	o.score += v
	o.log.add("obj#%d.ChangeScore(%d)", o.id, v)
}
func (o *fakeObj) GetScore() int { return o.score }
func (o *fakeObj) IsAttackedBy(by ns4.Obj) bool {
	o.log.add("obj#%d.IsAttackedBy(%d)", o.id, objID(by))
	return o.attackedBy[objID(by)]
}
func (o *fakeObj) Chat(msg ns4.StringID) {
	o.log.add("obj#%d.Chat(%s)", o.id, msg)
}
func (o *fakeObj) ChatTimer(msg ns4.StringID, dt ns4.Duration) {
	o.log.add("obj#%d.ChatTimer(%s,%s)", o.id, msg, durStr(dt))
}
func (o *fakeObj) DestroyChat() { o.log.add("obj#%d.DestroyChat()", o.id) }
func (o *fakeObj) CanSee(other ns4.Obj) bool {
	o.log.add("obj#%d.CanSee(%d)", o.id, objID(other))
	return o.canSee[objID(other)]
}
func (o *fakeObj) AggressionLevel(v float32) {
	o.log.add("obj#%d.AggressionLevel(%.2f)", o.id, v)
}
func (o *fakeObj) RetreatLevel(v float32) {
	o.log.add("obj#%d.RetreatLevel(%.2f)", o.id, v)
}
func (o *fakeObj) ResumeLevel(v float32) {
	o.log.add("obj#%d.ResumeLevel(%.2f)", o.id, v)
}
func (o *fakeObj) GetGold() int { return o.gold }
func (o *fakeObj) ChangeGold(v int) {
	o.gold += v
	o.log.add("obj#%d.ChangeGold(%d)", o.id, v)
}
func (o *fakeObj) Attack(t ns4.Positioner) {
	o.log.add("obj#%d.Attack(%s)", o.id, posStr(t))
}
func (o *fakeObj) Flee(t ns4.Positioner, dt ns4.Duration) {
	o.log.add("obj#%d.Flee(%s,%s)", o.id, posStr(t), durStr(dt))
}
func (o *fakeObj) Guard(p1, p2 ns4.Pointf, dist float32) {
	o.log.add("obj#%d.Guard(%.2f,%.2f,%.2f,%.2f,%.2f)", o.id, p1.X, p1.Y, p2.X, p2.Y, dist)
}
func (o *fakeObj) Pause(dt ns4.Duration) {
	o.log.add("obj#%d.Pause(%s)", o.id, durStr(dt))
}
func (o *fakeObj) OnEvent(ev ns4.ObjectEvent, fnc ns4.Func) {
	o.log.add("obj#%d.OnEvent(%d,%v)", o.id, ev, fnc)
}
func (o *fakeObj) HitMelee(p ns4.Pointf) {
	o.log.add("obj#%d.HitMelee(%.2f,%.2f)", o.id, p.X, p.Y)
}
func (o *fakeObj) HitRanged(p ns4.Pointf) {
	o.log.add("obj#%d.HitRanged(%.2f,%.2f)", o.id, p.X, p.Y)
}
func (o *fakeObj) SetShopText(s ns4.StringID) {
	o.log.add("obj#%d.SetShopText(%s)", o.id, s)
}
func (o *fakeObj) HasEnchant(e enchant.Enchant) bool {
	o.log.add("obj#%d.HasEnchant(%s)", o.id, e)
	return o.enchants[e]
}
func (o *fakeObj) Enchant(e enchant.Enchant, dt ns4.Duration) {
	o.enchants[e] = true
	o.log.add("obj#%d.Enchant(%s,%s)", o.id, e, durStr(dt))
}
func (o *fakeObj) EnchantOff(e enchant.Enchant) {
	delete(o.enchants, e)
	o.log.add("obj#%d.EnchantOff(%s)", o.id, e)
}
func (o *fakeObj) AwardSpell(sp spell.Spell) bool {
	o.log.add("obj#%d.AwardSpell(%s)", o.id, sp)
	return o.awardSpellOK
}
func (o *fakeObj) TrapSpells(sps ...spell.Spell) {
	o.log.add("obj#%d.TrapSpells(%v)", o.id, sps)
}

// fakeObjGroup implements the subset of ns4.ObjGroup used by server/noxscript.
type fakeObjGroup struct {
	ns4.ObjGroup
	id         int
	log        *callLog
	members    []ns4.Obj
	hasOwner   bool
	hasOwnerIn bool
}

func (g *fakeObjGroup) ScriptID() int         { return g.id }
func (g *fakeObjGroup) ObjGroupScriptID() int { return g.id }
func (g *fakeObjGroup) Enable(v bool)         { g.log.add("og#%d.Enable(%v)", g.id, v) }
func (g *fakeObjGroup) Toggle() bool {
	g.log.add("og#%d.Toggle()", g.id)
	return true
}
func (g *fakeObjGroup) SetOwner(o ns4.Obj) {
	g.log.add("og#%d.SetOwner(%d)", g.id, objID(o))
}
func (g *fakeObjGroup) SetOwners(o ns4.ObjGroup) {
	g.log.add("og#%d.SetOwners(%d)", g.id, objGroupID(o))
}
func (g *fakeObjGroup) HasOwner(o ns4.Obj) bool {
	g.log.add("og#%d.HasOwner(%d)", g.id, objID(o))
	return g.hasOwner
}
func (g *fakeObjGroup) HasOwnerIn(o ns4.ObjGroup) bool {
	g.log.add("og#%d.HasOwnerIn(%d)", g.id, objGroupID(o))
	return g.hasOwnerIn
}
func (g *fakeObjGroup) EachObject(rec bool, fnc func(ns4.Obj) bool) {
	g.log.add("og#%d.EachObject(%v)", g.id, rec)
	for _, m := range g.members {
		if !fnc(m) {
			break
		}
	}
}
func (g *fakeObjGroup) LookAtDirection(d ns4.Direction) {
	g.log.add("og#%d.LookAtDirection(%d)", g.id, d)
}
func (g *fakeObjGroup) Idle() { g.log.add("og#%d.Idle()", g.id) }
func (g *fakeObjGroup) Hunt() { g.log.add("og#%d.Hunt()", g.id) }
func (g *fakeObjGroup) Follow(t ns4.Positioner) {
	g.log.add("og#%d.Follow(%s)", g.id, posStr(t))
}
func (g *fakeObjGroup) WalkTo(p ns4.Pointf) {
	g.log.add("og#%d.WalkTo(%.2f,%.2f)", g.id, p.X, p.Y)
}
func (g *fakeObjGroup) Move(wp ns4.WaypointObj) {
	g.log.add("og#%d.Move(%d)", g.id, wpID(wp))
}
func (g *fakeObjGroup) CreateMover(wp ns4.WaypointObj, speed float32) {
	g.log.add("og#%d.CreateMover(%d,%.2f)", g.id, wpID(wp), speed)
}
func (g *fakeObjGroup) RaiseZombie()    { g.log.add("og#%d.RaiseZombie()", g.id) }
func (g *fakeObjGroup) ZombieStayDown() { g.log.add("og#%d.ZombieStayDown()", g.id) }
func (g *fakeObjGroup) Enchant(e enchant.Enchant, dt ns4.Duration) {
	g.log.add("og#%d.Enchant(%s,%s)", g.id, e, durStr(dt))
}
func (g *fakeObjGroup) AwardSpell(sp spell.Spell) {
	g.log.add("og#%d.AwardSpell(%s)", g.id, sp)
}
func (g *fakeObjGroup) AggressionLevel(v float32) {
	g.log.add("og#%d.AggressionLevel(%.2f)", g.id, v)
}
func (g *fakeObjGroup) RetreatLevel(v float32) {
	g.log.add("og#%d.RetreatLevel(%.2f)", g.id, v)
}
func (g *fakeObjGroup) ResumeLevel(v float32) {
	g.log.add("og#%d.ResumeLevel(%.2f)", g.id, v)
}
func (g *fakeObjGroup) Attack(t ns4.Positioner) {
	g.log.add("og#%d.Attack(%s)", g.id, posStr(t))
}
func (g *fakeObjGroup) Flee(t ns4.Positioner, dt ns4.Duration) {
	g.log.add("og#%d.Flee(%s,%s)", g.id, posStr(t), durStr(dt))
}
func (g *fakeObjGroup) Guard(p1, p2 ns4.Pointf, dist float32) {
	g.log.add("og#%d.Guard(%.2f,%.2f,%.2f,%.2f,%.2f)", g.id, p1.X, p1.Y, p2.X, p2.Y, dist)
}
func (g *fakeObjGroup) Pause(dt ns4.Duration) {
	g.log.add("og#%d.Pause(%s)", g.id, durStr(dt))
}
func (g *fakeObjGroup) HitMelee(p ns4.Pointf) {
	g.log.add("og#%d.HitMelee(%.2f,%.2f)", g.id, p.X, p.Y)
}
func (g *fakeObjGroup) HitRanged(p ns4.Pointf) {
	g.log.add("og#%d.HitRanged(%.2f,%.2f)", g.id, p.X, p.Y)
}

// fakeWall implements ns4.WallObj methods used by server/noxscript.
type fakeWall struct {
	ns4.WallObj
	id  int
	log *callLog
}

func (w *fakeWall) ScriptID() int     { return w.id }
func (w *fakeWall) WallScriptID() int { return w.id }
func (w *fakeWall) Enable(v bool)     { w.log.add("wall#%d.Enable(%v)", w.id, v) }
func (w *fakeWall) Toggle() bool {
	w.log.add("wall#%d.Toggle()", w.id)
	return true
}
func (w *fakeWall) Destroy() { w.log.add("wall#%d.Destroy()", w.id) }

// fakeWallGroup implements ns4.WallGroupObj methods used by server/noxscript.
type fakeWallGroup struct {
	ns4.WallGroupObj
	id  int
	log *callLog
}

func (g *fakeWallGroup) ScriptID() int          { return g.id }
func (g *fakeWallGroup) WallGroupScriptID() int { return g.id }
func (g *fakeWallGroup) Enable(v bool)          { g.log.add("wg#%d.Enable(%v)", g.id, v) }
func (g *fakeWallGroup) Toggle() bool {
	g.log.add("wg#%d.Toggle()", g.id)
	return true
}
func (g *fakeWallGroup) Destroy() { g.log.add("wg#%d.Destroy()", g.id) }

// fakeWaypoint implements ns4.WaypointObj methods used by server/noxscript.
type fakeWaypoint struct {
	ns4.WaypointObj
	id      int
	log     *callLog
	pos     ns4.Pointf
	enabled bool
}

func (w *fakeWaypoint) ScriptID() int         { return w.id }
func (w *fakeWaypoint) WaypointScriptID() int { return w.id }
func (w *fakeWaypoint) Pos() ns4.Pointf       { return w.pos }
func (w *fakeWaypoint) SetPos(p ns4.Pointf) {
	w.pos = p
	w.log.add("wp#%d.SetPos(%.2f,%.2f)", w.id, p.X, p.Y)
}
func (w *fakeWaypoint) IsEnabled() bool { return w.enabled }
func (w *fakeWaypoint) Enable(v bool) {
	w.enabled = v
	w.log.add("wp#%d.Enable(%v)", w.id, v)
}
func (w *fakeWaypoint) Toggle() bool {
	w.enabled = !w.enabled
	w.log.add("wp#%d.Toggle()", w.id)
	return w.enabled
}

// fakeWaypointGroup implements ns4.WaypointGroupObj methods used by server/noxscript.
type fakeWaypointGroup struct {
	ns4.WaypointGroupObj
	id  int
	log *callLog
}

func (g *fakeWaypointGroup) ScriptID() int              { return g.id }
func (g *fakeWaypointGroup) WaypointGroupScriptID() int { return g.id }
func (g *fakeWaypointGroup) Enable(v bool)              { g.log.add("wpg#%d.Enable(%v)", g.id, v) }
func (g *fakeWaypointGroup) Toggle() bool {
	g.log.add("wpg#%d.Toggle()", g.id)
	return true
}
