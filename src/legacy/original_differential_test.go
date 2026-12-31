package legacy

import (
	"fmt"
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/internal/difftest"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/server"
)

// Each key is a complete input line for ../../scripts/oldest_driver.c.
func TestDifferentialOriginal(t *testing.T) {
	cases := make(map[string]string)
	s := newTestServer(t)
	s.NetList.Init()
	defer s.NetList.Free()
	team := func(id int) *server.ObjectTeam {
		if id == 256 {
			return nil
		}
		return &server.ObjectTeam{ID: server.TeamID(id)}
	}
	for _, a := range []int{0, 1, 2, 128, 255, 256} {
		for _, b := range []int{0, 1, 2, 128, 255, 256} {
			x, y := team(a), team(b)
			cases[fmt.Sprintf("team %d %d 0 0", a, b)] = fmt.Sprintf("%d/%d", bool2int(x.Has()), bool2int(x.SameAs(y)))
		}
	}
	for _, class := range []object.Class{0, object.ClassClientPersist, object.ClassImmobile} {
		for _, code := range []uint32{0, 42, 0x7fff, 0x8000, 0xffff, 0xffffffff} {
			dr := &client.Drawable{ObjClass: class, NetCode32: code}
			for _, extent := range []uint32{0, 123, 0x7fff, 0x8000, 0x80000000, 0xffffffff} {
				obj := &server.Object{ObjClass: class, NetCode: code, Extent: extent}
				key := fmt.Sprintf("code %d %d %d 0", uint32(class), code, extent)
				cases[key] = fmt.Sprintf("%d/%d/%d", s.GetUnitNetCode(obj), nox_xxx_netGetUnitCodeCli_578B00(dr), nox_xxx_netClearHighBit_578B30(int16(code)))
			}
		}
		for _, flags := range []uint32{0, 32} {
			for _, z := range []float32{-257.75, -0.5, 0, 12.75, 256.5} {
				obj := &server.Object{ObjClass: class, NetCode: 0x2345, Extent: 123, Field5: flags, ZVal: z, Field27: -3.5, Field29: math.Float32bits(9.5)}
				s.NetList.ResetByInd(1, netlist.Kind1)
				result := nox_xxx_netReportUnitHeight_4D9020(1, asObjectC(obj))
				packet := s.NetList.CopyPacketsA(1, netlist.Kind1)
				key := fmt.Sprintf("height %d %d %d %d", flags, obj.NetCode, math.Float32bits(z), uint32(class))
				cases[key] = fmt.Sprintf("1/1/%x/%d", packet, result)
			}
		}
	}
	for _, success := range []int{0, 1} {
		for _, decoy := range []int{0, 1} {
			for _, missing := range []int{0, 1} {
				var calls string
				holder := &server.Object{NetCode: 11}
				if decoy != 0 {
					holder.Drop = server.NewDrop("holder", func(*server.Object, *server.Object, types.Pointf) bool { calls += "holder/"; return false })
				}
				var item *server.Object
				if missing == 0 {
					item = &server.Object{NetCode: 22}
					item.Drop = server.NewDrop("item", func(who, it *server.Object, p types.Pointf) bool {
						calls += fmt.Sprintf("item/%d/%d/%g/%g/", who.NetCode, it.NetCode, p.X, p.Y)
						return success != 0
					})
				}
				ok := holder.CallDrop(item, types.Ptf(-1.25, 37.5))
				cases[fmt.Sprintf("drop %d %d %d 0", success, decoy, missing)] = fmt.Sprintf("%s%d", calls, bool2int(ok))
			}
		}
	}
	originalTradeCases(cases)
	difftest.Original(t, "../../scripts/oldest_driver.c", "testdata/original.txt", cases)
}

func originalTradeCases(cases map[string]string) {
	ids := []uint16{1, 2, 2, 3, 4}
	for n := 0; n <= len(ids); n++ {
		for _, id := range []uint16{1, 4, 5} {
			for _, class := range []object.Class{0, object.ClassWeapon, object.ClassWand, object.ClassArmor, object.ClassFlag} {
				var head *server.TradeItem
				for i := n - 1; i >= 0; i-- {
					head = &server.TradeItem{Item: &server.Object{TypeInd: ids[i], NetCode: uint32(10 + i)}, Cost: uint32(3 + i), Next: head}
				}
				gold1, gold2 := uint32(0xfffffffa), uint32(23)
				session := server.TradeSession{Player1: &server.Object{}, Player2: &server.Object{}, Offer1: head,
					GoldObj1: &server.Object{InitData: unsafe.Pointer(&gold1)}, GoldObj2: &server.Object{InitData: unsafe.Pointer(&gold2)}}
				if head != nil {
					session.Offer2 = head.Next
				}
				query := uint32(10 + id - 1)
				var cost uint32
				if found := head.FindByNetCode(query); found != nil {
					cost = found.Cost
				}
				ok := head.CanAddOffer(&server.Object{TypeInd: id, ObjClass: class})
				key := fmt.Sprintf("trade %d %d %d %d", n, id, uint32(class), query)
				cases[key] = fmt.Sprintf("%d/%d/%d/%d", bool2int(ok), session.OfferTotal(session.Player1), session.OfferTotal(session.Player2), cost)
			}
		}
	}
}
