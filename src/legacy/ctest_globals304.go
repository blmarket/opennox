package legacy

/*
#include <stdint.h>
int nox_xxx_netOnPacketRecvCli_48EA70_switch(int a1, int op, unsigned char* data, int sz);
extern unsigned int nox_client_fadeObjects_80836;
extern uint32_t dword_5d4594_1200804;
char* nox_xxx_cliGamedataGet_416590(int a1);
int nox_xxx_sprite_4CA540(uint32_t* a1, int a2);
extern void* dword_5d4594_251560;
*/
import "C"
import "unsafe"

func ctest_nox_xxx_netOnPacketRecvCli_48EA70_switch(a1, op int32, data unsafe.Pointer, sz int32) int32 {
	return int32(nox_xxx_netOnPacketRecvCli_48EA70_switch(C.int(a1), C.int(op), (*C.uchar)(data), C.int(sz)))
}

func ctestvar_nox_client_fadeObjects_80836_304() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.nox_client_fadeObjects_80836), int(unsafe.Sizeof(C.nox_client_fadeObjects_80836))
}

func ctestvar_dword_5d4594_1200804_304() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.dword_5d4594_1200804), int(unsafe.Sizeof(C.dword_5d4594_1200804))
}

func ctest_nox_xxx_cliGamedataGet_416590_304(idx int32) unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_cliGamedataGet_416590(C.int(idx)))
}

func ctestfn_nox_xxx_sprite_4CA540_304() unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_sprite_4CA540)
}

func ctestvar_dword_5d4594_251560_304() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.dword_5d4594_251560), int(unsafe.Sizeof(C.dword_5d4594_251560))
}
