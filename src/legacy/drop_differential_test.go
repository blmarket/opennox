package legacy

import (
	"testing"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/internal/difftest"
	"github.com/opennox/opennox/v1/server"
)

func TestDifferentialDrop(t *testing.T) {
	type event struct {
		Callback     string
		Holder, Item uint32
		Position     types.Pointf
	}
	type observation struct {
		OK    bool
		Calls []event
		Held  bool
	}
	type fixture struct {
		holder, item *server.Object
		pos          types.Pointf
		calls        []event
	}
	for _, tc := range []struct {
		name                    string
		decoy, success, missing bool
	}{
		{name: "item only", success: true},
		{name: "distinct callbacks", decoy: true, success: true},
		{name: "rejected", decoy: true},
		{name: "nil item", missing: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setup := func(t *testing.T) *fixture {
				setGameFlags(t, 0)
				f := &fixture{holder: &server.Object{NetCode: 11}, pos: types.Ptf(-1.25, 37.5)}
				callback := func(name string, ok bool) *server.DropFunc {
					return server.NewDrop(name, func(who, it *server.Object, pos types.Pointf) bool {
						f.calls = append(f.calls, event{name, who.NetCode, it.NetCode, pos})
						if ok {
							it.InvHolder = nil
						}
						return ok
					})
				}
				if tc.decoy {
					f.holder.Drop = callback("holder", !tc.success)
				}
				if !tc.missing {
					f.item = &server.Object{NetCode: 22, InvHolder: f.holder, Drop: callback("item", tc.success)}
				}
				return f
			}
			observe := func(f *fixture, ok bool) observation {
				return observation{ok, f.calls, f.item != nil && f.item.InvHolder == f.holder}
			}
			difftest.Compare(t, setup, func(f *fixture) observation {
				p := float2{field_0: f.pos.X, field_4: f.pos.Y}
				return observe(f, nox_xxx_drop_4ED790(asObjectC(f.holder), asObjectC(f.item), &p) != 0)
			}, func(f *fixture) observation {
				return observe(f, f.holder.CallDrop(f.item, f.pos))
			})
		})
	}
}
