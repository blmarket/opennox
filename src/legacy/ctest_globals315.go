package legacy

func ctest_4831C0(a1, a2 int32) int16 {
	return int16(sub_4831C0(int32(a1), int32(a2)))
}

func ctest_484450(a1, a2 int32) int32 {
	return int32(sub_484450(int32(a1), int32(a2)))
}

func ctest315_getPitch() uint32 {
	return uint32(dword_5d4594_3798804)
}

func ctest315_setPitch(v uint32) {
	dword_5d4594_3798804 = uint32(v)
}
