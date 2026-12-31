package server

import (
	"fmt"
	"testing"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/internal/difftest"
)

// The baseline comes from sub_50FD60 in c3e4d389b. Its recorder lives
// under testdata because it needs the old trade types and implementation.
func TestDifferentialTrade(t *testing.T) {
	results := make(map[string]bool)
	offers := [][]uint16{
		{}, {1}, {1, 2, 2, 3}, {1, 2, 3, 4},
		{1, 2, 2, 3, 4, 1}, {0, 1, 2, 3}, {65535, 1, 2, 3},
	}
	classes := []object.Class{
		0, object.ClassWeapon, object.ClassArmor, object.ClassFlag, object.ClassWand, object.ClassPlayer,
	}
	for _, ids := range offers {
		for _, id := range []uint16{1, 4, 5, 65535} {
			for _, class := range classes {
				var head *TradeItem
				for i := len(ids) - 1; i >= 0; i-- {
					head = &TradeItem{Item: &Object{TypeInd: ids[i]}, Next: head}
				}
				key := fmt.Sprintf("offer=%v id=%d class=%#x", ids, id, uint32(class))
				results[key] = head.CanAddOffer(&Object{TypeInd: id, ObjClass: class})
			}
		}
	}
	difftest.Golden(t, "testdata/trade.json", results)
}
