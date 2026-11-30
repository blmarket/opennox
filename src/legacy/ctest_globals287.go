package legacy

/*
#include "defs.h"
#include "client__gui__servopts__guiserv.h"
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_3.h"
#include "GAME3_1.h"

extern unsigned int dword_5d4594_1046492;
extern uint32_t dword_5d4594_1046496;
extern uint32_t dword_5d4594_1046500;
extern uint32_t dword_5d4594_1046504;
extern uint32_t dword_5d4594_1046508;
extern nox_window* dword_5d4594_1046512;
extern uint32_t dword_5d4594_1046516;
extern uint32_t dword_5d4594_1046520;
extern uint32_t dword_5d4594_1046524;
extern uint32_t dword_5d4594_1046528;
extern uint32_t dword_5d4594_1046532;
extern uint32_t dword_5d4594_1046536;
extern uint32_t dword_5d4594_1046540;
extern uint32_t nox_color_white_2523948;

extern uint32_t dword_5d4594_600116;
extern uint32_t dword_5d4594_608316;
extern uint32_t dword_5d4594_1563096;
extern uint32_t dword_5d4594_1568024;
extern uint32_t dword_5d4594_1568028;
extern uint32_t dword_5d4594_1568300;
extern uint32_t dword_5d4594_1599656;
extern void* dword_5d4594_251560;

extern void sub_426060();
extern void sub_4D2160();
extern void sub_4D22B0();
extern void sub_4DBA30(int a1);
extern void sub_4E4170();
extern void sub_4EC720();
extern int sub_4EDD70();
extern void sub_4F1F20();
extern void nox_xxx_voteUptate_506F30();
extern unsigned int sub_50D890();
extern void sub_51A1F0(int a1);
extern void nox_xxx_updateUnits_51B100_D();
*/
import "C"
import "unsafe"

func ctest287GetGametypeName(mode int16) *uint16 {
	return (*uint16)(unsafe.Pointer(C.nox_xxx_guiServerOptionsGetGametypeName_4573C0(C.short(mode))))
}

func ctest287Sub459C10() int {
	return int(C.sub_459C10())
}

func ctest287Options457AA0(a1 int, a2 *uint8) int {
	return int(C.nox_xxx_options_457AA0(C.int(a1), (*C.uint8_t)(unsafe.Pointer(a2))))
}

func ctest287Options457B00(a1 int, a2 *uint8) int {
	return int(C.nox_xxx_options_457B00(C.int(a1), (*C.uint8_t)(unsafe.Pointer(a2))))
}

func ctest287Sub457FE0() int {
	return int(C.sub_457FE0())
}

func ctest287Sub4580E0(a1 int) int {
	return int(C.sub_4580E0(C.int(a1)))
}

func ctest287UpdateMapList(mode int, cur *byte, a3 bool) {
	C.nox_client_guiserv_updateMapList_458230(C.int(mode), (*C.char)(unsafe.Pointer(cur)), C.bool(a3))
}

func ctest287ProcPre(a1 int, a2 uint32, a3 int, a4 int) int {
	return int(C.nox_xxx_guiServerOptionsProcPre_4585D0(C.int(a1), C.uint(a2), C.int(a3), C.int(a4)))
}

func ctest287Sub459CD0() int {
	return int(C.sub_459CD0())
}

func ctest287SetServRoot(root, mapList, w500, w504, w508, w516, w520, w524 uint32) {
	C.dword_5d4594_1046492 = C.uint(root)
	C.dword_5d4594_1046496 = C.uint32_t(mapList)
	C.dword_5d4594_1046500 = C.uint32_t(w500)
	C.dword_5d4594_1046504 = C.uint32_t(w504)
	C.dword_5d4594_1046508 = C.uint32_t(w508)
	C.dword_5d4594_1046516 = C.uint32_t(w516)
	C.dword_5d4594_1046520 = C.uint32_t(w520)
	C.dword_5d4594_1046524 = C.uint32_t(w524)
}

func ctest287GetWhiteColor() uint32 {
	return uint32(C.nox_color_white_2523948)
}

func ctest287SetWhiteColor(v uint32) {
	C.nox_color_white_2523948 = C.uint32_t(v)
}

func ctest287Sub426060() {
	C.sub_426060()
}

func ctest287Get426060State() (uint32, uint32) {
	return uint32(C.dword_5d4594_608316), uint32(C.dword_5d4594_600116)
}

func ctest287Set426060State(v608316, v600116 uint32) {
	C.dword_5d4594_608316 = C.uint32_t(v608316)
	C.dword_5d4594_600116 = C.uint32_t(v600116)
}

func ctest287Sub4D2160() {
	C.sub_4D2160()
}

func ctest287Sub4D22B0() {
	C.sub_4D22B0()
}

func ctest287Sub4DBA30(a1 int) {
	C.sub_4DBA30(C.int(a1))
}

func ctest287Set1563096(v uint32) {
	C.dword_5d4594_1563096 = C.uint32_t(v)
}

func ctest287Get1563096() uint32 {
	return uint32(C.dword_5d4594_1563096)
}

func ctest287Sub4E4170() {
	C.sub_4E4170()
}

func ctest287Sub4EC720() {
	C.sub_4EC720()
}

func ctest287SetRespawnList(head uint32, crown uint32) {
	C.dword_5d4594_1568024 = C.uint32_t(head)
	C.dword_5d4594_1568028 = C.uint32_t(crown)
}

func ctest287Sub4EDD70() int {
	return int(C.sub_4EDD70())
}

func ctest287Sub4F1F20() {
	C.sub_4F1F20()
}

func ctest287GetRewardMarkerID() uint32 {
	return uint32(C.dword_5d4594_1568300)
}

func ctest287SetRewardMarkerID(v uint32) {
	C.dword_5d4594_1568300 = C.uint32_t(v)
}

func ctest287VoteUpdate() {
	C.nox_xxx_voteUptate_506F30()
}

func ctest287SetVoteHead(v uint32) {
	C.dword_5d4594_1599656 = C.uint32_t(v)
}

func ctest287Sub50D890() uint32 {
	return uint32(C.sub_50D890())
}

func ctest287Sub51A1F0(a1 int) {
	C.sub_51A1F0(C.int(a1))
}

func ctest287UpdateUnitsD() {
	C.nox_xxx_updateUnits_51B100_D()
}

func ctest287SetSecretWallHead(p unsafe.Pointer) {
	C.dword_5d4594_251560 = p
}

func ctest287GetSecretWallHead() unsafe.Pointer {
	return C.dword_5d4594_251560
}

func ctest287GetCliGamedata() unsafe.Pointer {
	return unsafe.Pointer(C.sub_4165B0())
}
