// Run in package legacy at c3e4d389b. See internal/difftest/README.md.
package legacy

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestRecordTrade(t *testing.T) {
	results := make(map[string]bool)
	for _, ids := range [][]uint16{{}, {1}, {1, 2, 2, 3}, {1, 2, 3, 4}, {1, 2, 2, 3, 4, 1}, {0, 1, 2, 3}, {65535, 1, 2, 3}} {
		for _, id := range []uint16{1, 4, 5, 65535} {
			for _, class := range []object.Class{0, object.ClassWeapon, object.ClassArmor, object.ClassFlag, object.ClassWand, object.ClassPlayer} {
				var head *nox_trade_item_t
				for i := len(ids) - 1; i >= 0; i-- {
					head = &nox_trade_item_t{item: asObjectC(&server.Object{TypeInd: ids[i]}), next: head}
				}
				candidate, free := alloc.New(server.Object{TypeInd: id, ObjClass: class})
				key := fmt.Sprintf("offer=%v id=%d class=%#x", ids, id, uint32(class))
				results[key] = sub_50FD60(head, int32(uintptr(unsafe.Pointer(candidate)))) != 0
				free()
			}
		}
	}
	data, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("trade.json", append(data, '\n'), 0644); err != nil {
		t.Fatal(err)
	}
}
