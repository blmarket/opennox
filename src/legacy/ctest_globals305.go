package legacy

/*
#include "nox_wchar.h"
*/
import "C"
import "unsafe"

func ctest_sub_418A40(a1 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(sub_418A40((*C.wchar2_t)(a1)))
}
func ctest_nox_xxx_teamRenameMB_418CD0(a1, a2 unsafe.Pointer) {
	nox_xxx_teamRenameMB_418CD0((*C.wchar2_t)(a1), (*C.wchar2_t)(a2))
}
func ctest_sub_418D80(a1 int32) {
	sub_418D80(C.int(a1))
}
func ctest_sub_4190F0(a1 unsafe.Pointer) int32 {
	return int32(sub_4190F0((*C.wchar2_t)(a1)))
}
func ctest_nox_xxx_netChangeTeamMb_419570(a1 unsafe.Pointer, a2 int32) {
	nox_xxx_netChangeTeamMb_419570(a1, C.int(a2))
}
func ctest_sub_4196D0(a1, a2 unsafe.Pointer, a3, a4 int32) int32 {
	return int32(sub_4196D0(a1, a2, C.int(a3), C.int(a4)))
}
func ctest_nox_xxx_cliPlrInfoLoadFromFile_41A2E0(path unsafe.Pointer, pind int32) int32 {
	return int32(nox_xxx_cliPlrInfoLoadFromFile_41A2E0((*C.char)(path), C.int(pind)))
}
func ctest_nox_xxx_plrLoad_41A480(a1 unsafe.Pointer) int32 {
	return int32(nox_xxx_plrLoad_41A480((*C.char)(a1)))
}
func ctest_sub_41A590(a1, a2 unsafe.Pointer) int32 {
	return int32(sub_41A590(a1, a2))
}
func ctest_sub_41AA30(a1, a2 unsafe.Pointer) int32 {
	return int32(sub_41AA30(a1, a2))
}
func ctest_nox_xxx_guiFieldbook_41B420(a1, a2 unsafe.Pointer) int32 {
	return int32(nox_xxx_guiFieldbook_41B420(a1, a2))
}
func ctest_nox_xxx_guiSpellbook_41B660(a1, a2 unsafe.Pointer) int32 {
	return int32(nox_xxx_guiSpellbook_41B660(a1, a2))
}
func ctest_nox_xxx_unused_418840() int32 {
	return int32(nox_xxx_unused_418840())
}
