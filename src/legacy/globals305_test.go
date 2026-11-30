package legacy

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestSmallLegacyFiles305(t *testing.T) {
	_ = newTestServer(t)

	h := sha1.New()

	ws, freeWs := alloc.Calloc(1, 16)
	defer freeWs()
	stU16(ws, 0, 'A')
	stU16(ws, 2, 0)

	// 1. sub_418A40 & sub_4190F0 (no teams)
	fmt.Fprintf(h, "%v,%d,", ctest_sub_418A40(ws) == nil, ctest_sub_4190F0(ws))

	// 2. nox_xxx_teamRenameMB_418CD0, sub_418D80, nox_xxx_netChangeTeamMb_419570, sub_4196D0
	ctest_nox_xxx_teamRenameMB_418CD0(nil, ws)
	ctest_sub_418D80(0)
	ctest_nox_xxx_netChangeTeamMb_419570(nil, 0)
	fmt.Fprintf(h, "%d,", ctest_sub_4196D0(nil, nil, 0, 0))

	// 3. nox_xxx_cliPlrInfoLoadFromFile_41A2E0 & nox_xxx_plrLoad_41A480
	badPath, freeBad := alloc.CString("/nonexistent/opennox_test_305.plr")
	defer freeBad()
	fmt.Fprintf(h, "%d,%d,",
		ctest_nox_xxx_cliPlrInfoLoadFromFile_41A2E0(unsafe.Pointer(badPath), 99),
		ctest_nox_xxx_plrLoad_41A480(unsafe.Pointer(badPath)),
	)

	// 4. sub_41A590, sub_41AA30, nox_xxx_guiFieldbook_41B420, nox_xxx_guiSpellbook_41B660
	fakeObj, freeObj := alloc.Calloc(1, 1024)
	defer freeObj()
	stU32(fakeObj, 36, 9999)
	fmt.Fprintf(h, "%d,%d,%d,%d,",
		ctest_sub_41A590(nil, nil),
		ctest_sub_41AA30(fakeObj, nil),
		ctest_nox_xxx_guiFieldbook_41B420(fakeObj, nil),
		ctest_nox_xxx_guiSpellbook_41B660(fakeObj, nil),
	)

	got := hex.EncodeToString(h.Sum(nil))
	const want = "96b2cd072ec85f4ec9ba587d52fa7324a1a5c41b"
	if got != want {
		t.Fatalf("hash mismatch: got %s, want %s", got, want)
	}
}
