package legacy

/*
#include "defs.h"
#include "client__network__cdecode.h"
int nox_xxx_netOnPacketRecvCli_48EA70_switch(int a1, int op, unsigned char* data, int sz);
*/
import "C"
import "unsafe"

func ctest_nox_xxx_netOnPacketRecvCli_48EA70_switch(a1, op int32, data unsafe.Pointer, sz int32) int32 {
	return int32(C.nox_xxx_netOnPacketRecvCli_48EA70_switch(C.int(a1), C.int(op), (*C.uchar)(data), C.int(sz)))
}
