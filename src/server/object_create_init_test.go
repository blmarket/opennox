package server

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/things"
)

func TestParseCreateAndInitBaseline(t *testing.T) {
	dupCreate := "__test_dup_create__"
	dupInit := "__test_dup_init__"
	aliasInitA := "__test_alias_init_a__"
	aliasInitB := "__test_alias_init_b__"
	t.Cleanup(func() {
		delete(createFuncs, dupCreate)
		delete(initFuncs, dupInit)
		delete(initFuncs, aliasInitA)
		delete(initFuncs, aliasInitB)
	})

	// Duplicate-name registrations must panic.
	RegisterObjectCreate(dupCreate, nil)
	func() {
		defer func() {
			if recover() == nil {
				t.Fatalf("expected duplicate RegisterObjectCreate to panic")
			}
		}()
		RegisterObjectCreate(dupCreate, nil)
	}()

	RegisterObjectInit(dupInit, nil, 0)
	func() {
		defer func() {
			if recover() == nil {
				t.Fatalf("expected duplicate RegisterObjectInit to panic")
			}
		}()
		RegisterObjectInit(dupInit, nil, 0)
	}()

	// Nil ProcFunc is a no-op.
	var typ ObjectType
	if err := typ.parseCreate(nil); err != nil {
		t.Fatalf("parseCreate(nil): %v", err)
	}
	if typ.Create != nil {
		t.Fatalf("parseCreate(nil) set Create=%v", typ.Create)
	}
	if err := typ.parseInit(nil); err != nil {
		t.Fatalf("parseInit(nil): %v", err)
	}
	if typ.Init != nil || typ.InitData != nil || typ.InitDataSize != 0 {
		t.Fatalf("parseInit(nil) mutated type: Init=%v Data=%v Size=%d", typ.Init, typ.InitData, typ.InitDataSize)
	}

	// Unknown create name returns an error; unknown init name logs and returns nil.
	if err := typ.parseCreate(&things.ProcFunc{Name: "__definitely_unknown_create__"}); err == nil {
		t.Fatalf("expected error for unknown create func")
	}
	if err := typ.parseInit(&things.ProcFunc{Name: "__definitely_unknown_init__"}); err != nil {
		t.Fatalf("parseInit(unknown): %v", err)
	}
	if typ.Init != nil || typ.InitData != nil || typ.InitDataSize != 0 {
		t.Fatalf("parseInit(unknown) mutated type: Init=%v Data=%v Size=%d", typ.Init, typ.InitData, typ.InitDataSize)
	}

	// Nil callback init entries still allocate their InitData buffer.
	typ = ObjectType{}
	if err := typ.parseInit(&things.ProcFunc{Name: "RewardMarkerInit"}); err != nil {
		t.Fatalf("parseInit(RewardMarkerInit): %v", err)
	}
	if typ.Init != nil || typ.InitData == nil || typ.InitDataSize != 220 {
		t.Fatalf("RewardMarkerInit = (%v, %v, %d), want (nil, non-nil, 220)", typ.Init, typ.InitData, typ.InitDataSize)
	}

	// SkullInit is registered by legacy; register a stub in server to exercise its parseInit hook.
	t.Cleanup(func() { delete(initFuncs, "SkullInit") })
	RegisterObjectInit("SkullInit", nil, 8)
	typ = ObjectType{}
	if err := typ.parseInit(&things.ProcFunc{Name: "SkullInit", Args: []string{"12", "34"}}); err != nil {
		t.Fatalf("parseInit(SkullInit): %v", err)
	}
	if typ.InitDataSize != 8 || typ.InitData == nil {
		t.Fatalf("SkullInit data = (%v, %d), want (non-nil, 8)", typ.InitData, typ.InitDataSize)
	}
	vals := unsafe.Slice((*int32)(typ.InitData), 2)
	if vals[0] != 12 || vals[1] != 34 {
		t.Fatalf("SkullInit parsed args = %v, want [12 34]", vals)
	}
	if err := typ.parseInit(&things.ProcFunc{Name: "SkullInit", Args: []string{"only_one"}}); err == nil {
		t.Fatalf("expected error for malformed SkullInit args")
	}

	// Shared descriptor aliases preserve pointer equality across distinct registrations.
	shared := NewInit("sharedInit", testSampleInit)
	RegisterObjectInit(aliasInitA, shared, 0)
	RegisterObjectInit(aliasInitB, shared, 8)
	var typA, typB ObjectType
	if err := typA.parseInit(&things.ProcFunc{Name: aliasInitA}); err != nil {
		t.Fatalf("parseInit(aliasA): %v", err)
	}
	if err := typB.parseInit(&things.ProcFunc{Name: aliasInitB}); err != nil {
		t.Fatalf("parseInit(aliasB): %v", err)
	}
	if typA.Init != typB.Init || typA.Init != shared {
		t.Fatalf("alias mismatch: A=%p B=%p shared=%p", typA.Init, typB.Init, shared)
	}
}

func testSampleCreate(obj *Object) { obj.Field33 = 55 }
func testSampleInit(obj *Object)   { obj.Field34 = 66 }

func TestCreateAndInitFuncDescriptors(t *testing.T) {
	c1 := NewCreate("testSampleCreate", testSampleCreate)
	cAlias := c1
	c2 := NewCreate("testSampleCreate", testSampleCreate)
	if c1 != cAlias {
		t.Fatalf("expected create alias equality: %p != %p", c1, cAlias)
	}
	if c1 == c2 {
		t.Fatalf("expected distinct create descriptors for separate NewCreate calls")
	}
	if c1.Name() != "testSampleCreate" {
		t.Fatalf("create Name() = %q, want %q", c1.Name(), "testSampleCreate")
	}

	i1 := NewInit("testSampleInit", testSampleInit)
	iAlias := i1
	i2 := NewInit("testSampleInit", testSampleInit)
	if i1 != iAlias {
		t.Fatalf("expected init alias equality: %p != %p", i1, iAlias)
	}
	if i1 == i2 {
		t.Fatalf("expected distinct init descriptors for separate NewInit calls")
	}
	if i1.Name() != "testSampleInit" {
		t.Fatalf("init Name() = %q, want %q", i1.Name(), "testSampleInit")
	}

	var obj Object
	c1.Func()(&obj)
	i1.Func()(&obj)
	if obj.Field33 != 55 || obj.Field34 != 66 {
		t.Fatalf("unexpected side effects: Field33=%d Field34=%d", obj.Field33, obj.Field34)
	}

	func() {
		defer func() {
			if recover() == nil {
				t.Fatalf("expected NewCreate(nil) to panic")
			}
		}()
		NewCreate("nilCreate", nil)
	}()
	func() {
		defer func() {
			if recover() == nil {
				t.Fatalf("expected NewInit(nil) to panic")
			}
		}()
		NewInit("nilInit", nil)
	}()
}
