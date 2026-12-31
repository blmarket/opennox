package server

import (
	"testing"

	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"
)

func testSampleUse(by, item *Object) bool {
	by.Field33 = 11
	item.Field34 = 22
	return true
}

func testSampleDrop(who, item *Object, pos types.Pointf) bool {
	who.PosVec = pos
	item.Field34 = 33
	return true
}

func testSamplePickup(who, item *Object, a3, a4 int) bool {
	who.Field33 = uint32(a3)
	item.Field34 = uint32(a4)
	return true
}

func TestUseDropPickupDescriptors(t *testing.T) {
	u1 := NewUse("testSampleUse", testSampleUse)
	uAlias := u1
	u2 := NewUse("testSampleUse", testSampleUse)
	if u1 != uAlias || u1 == u2 {
		t.Fatalf("Use descriptor identity mismatch: u1=%p alias=%p u2=%p", u1, uAlias, u2)
	}
	if u1.Name() != "testSampleUse" {
		t.Fatalf("Use Name() = %q", u1.Name())
	}

	d1 := NewDrop("testSampleDrop", testSampleDrop)
	dAlias := d1
	d2 := NewDrop("testSampleDrop", testSampleDrop)
	if d1 != dAlias || d1 == d2 {
		t.Fatalf("Drop descriptor identity mismatch: d1=%p alias=%p d2=%p", d1, dAlias, d2)
	}
	if d1.Name() != "testSampleDrop" {
		t.Fatalf("Drop Name() = %q", d1.Name())
	}

	p1 := NewPickup("testSamplePickup", testSamplePickup)
	pAlias := p1
	p2 := NewPickup("testSamplePickup", testSamplePickup)
	if p1 != pAlias || p1 == p2 {
		t.Fatalf("Pickup descriptor identity mismatch: p1=%p alias=%p p2=%p", p1, pAlias, p2)
	}
	if p1.Name() != "testSamplePickup" {
		t.Fatalf("Pickup Name() = %q", p1.Name())
	}

	var who, item Object
	item.Use = u1
	if !item.CallUse(&who) || who.Field33 != 11 || item.Field34 != 22 {
		t.Fatalf("CallUse failed: Field33=%d Field34=%d", who.Field33, item.Field34)
	}
	item.Use = nil
	if item.CallUse(&who) {
		t.Fatalf("expected nil Use to return false")
	}

	item.Drop = d1
	pos := types.Ptf(12, 34)
	if !who.CallDrop(&item, pos) || who.PosVec != pos || item.Field34 != 33 {
		t.Fatalf("CallDrop failed: pos=%v Field34=%d", who.PosVec, item.Field34)
	}
	item.Drop = nil
	who.Drop = d1 // A holder callback must never substitute for the item callback.
	if who.CallDrop(&item, pos) || who.CallDrop(nil, pos) {
		t.Fatalf("expected nil Drop to return false")
	}

	item.SetPickup(p1)
	if !item.CallPickup(&who, 7, 9) || who.Field33 != 7 || item.Field34 != 9 {
		t.Fatalf("CallPickup failed: Field33=%d Field34=%d", who.Field33, item.Field34)
	}
	item.SetPickup(nil)
	if item.Pickup != nil {
		t.Fatalf("expected SetPickup(nil) to clear Pickup")
	}

	for name, fn := range map[string]func(){
		"NewUse(nil)":    func() { NewUse("nilUse", nil) },
		"NewDrop(nil)":   func() { NewDrop("nilDrop", nil) },
		"NewPickup(nil)": func() { NewPickup("nilPickup", nil) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Fatalf("expected %s to panic", name)
				}
			}()
			fn()
		}()
	}
}

func TestParseUseDropPickupBaseline(t *testing.T) {
	dupUse := "__test_dup_use__"
	dupDrop := "__test_dup_drop__"
	dupPickup := "__test_dup_pickup__"
	t.Cleanup(func() {
		delete(useFuncs, dupUse)
		delete(dropFuncs, dupDrop)
		delete(pickupFuncs, dupPickup)
	})

	RegisterObjectUse(dupUse, nil, 0)
	func() {
		defer func() {
			if recover() == nil {
				t.Fatalf("expected duplicate RegisterObjectUse to panic")
			}
		}()
		RegisterObjectUse(dupUse, nil, 0)
	}()

	RegisterObjectDrop(dupDrop, nil)
	func() {
		defer func() {
			if recover() == nil {
				t.Fatalf("expected duplicate RegisterObjectDrop to panic")
			}
		}()
		RegisterObjectDrop(dupDrop, nil)
	}()

	RegisterObjectPickup(dupPickup, nil)
	func() {
		defer func() {
			if recover() == nil {
				t.Fatalf("expected duplicate RegisterObjectPickup to panic")
			}
		}()
		RegisterObjectPickup(dupPickup, nil)
	}()

	// Nil callback Use entries still allocate their UseData buffer (AmmoUse=3, BowUse=1).
	var typ ObjectType
	if err := typ.parseUse(&things.ProcFunc{Name: "AmmoUse"}); err != nil {
		t.Fatalf("parseUse(AmmoUse): %v", err)
	}
	if typ.Use != nil || typ.UseData.Ptr == nil || typ.UseDataSize != 3 {
		t.Fatalf("AmmoUse = (%v, %v, %d), want (nil, non-nil, 3)", typ.Use, typ.UseData.Ptr, typ.UseDataSize)
	}
	typ.UseData.Free()

	// Unknown names log and return nil without mutating fields.
	typ = ObjectType{}
	if err := typ.parseUse(&things.ProcFunc{Name: "__unknown_use__"}); err != nil || typ.Use != nil {
		t.Fatalf("parseUse(unknown) = (%v, %v)", err, typ.Use)
	}
	if err := typ.parseDrop(&things.ProcFunc{Name: "__unknown_drop__"}); err != nil || typ.Drop != nil {
		t.Fatalf("parseDrop(unknown) = (%v, %v)", err, typ.Drop)
	}
	if err := typ.parsePickup(&things.ProcFunc{Name: "__unknown_pickup__"}); err != nil || typ.Pickup != nil {
		t.Fatalf("parsePickup(unknown) = (%v, %v)", err, typ.Pickup)
	}
}
