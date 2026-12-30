package legacy

import "unsafe"

func ctest_nox_xxx_netOnPacketRecvCli_48EA70_switch(a1, op int32, data unsafe.Pointer, sz int32) int32 {
	return int32(nox_xxx_netOnPacketRecvCli_48EA70_switch(int32(a1), int32(op), (*uint8)(data), int32(sz)))
}

func ctestvar_nox_client_fadeObjects_80836_304() (unsafe.Pointer, int) {
	return unsafe.Pointer(&nox_client_fadeObjects_80836), int(unsafe.Sizeof(nox_client_fadeObjects_80836))
}

func ctestvar_dword_5d4594_1200804_304() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_1200804), int(unsafe.Sizeof(dword_5d4594_1200804))
}

func ctest_nox_xxx_cliGamedataGet_416590_304(idx int32) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_cliGamedataGet_416590(idx))
}

func ctestfn_nox_xxx_sprite_4CA540_304() unsafe.Pointer {
	return unsafe.Pointer(clientUpdateFuncSprite4CA540)
}

func ctestvar_dword_5d4594_251560_304() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_251560), int(unsafe.Sizeof(dword_5d4594_251560))
}
