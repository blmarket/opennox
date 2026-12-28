package legacy

import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func nox_shape_box_calc(s *nox_shape) {
	const mul float32 = 0.35354999
	px := float32(s.box_w) * mul
	py := float32(s.box_h) * mul

	v := float64(-px + py)
	s.box_left_top = float32(v)
	s.box_left_top_2 = float32(v)

	v = float64(-px - py)
	s.box_left_bottom = float32(v)
	s.box_left_bottom_2 = float32(v)

	v = float64(px + py)
	s.box_right_top = float32(v)
	s.box_right_top_2 = float32(v)

	v = float64(px - py)
	s.box_right_bottom = float32(v)
	s.box_right_bottom_2 = float32(v)
}

type reportName [10]int8

func newReportNames(count uint32) []*reportName {
	names := unsafe.Slice((**reportName)(alloc.AllocPinned(uintptr(count), unsafe.Sizeof((*reportName)(nil)))), count)
	for i := range names {
		names[i] = nativeAlloc[reportName]()
	}
	return names
}

// The two WOL report formats share the string widths but use different
// headers and player columns. All column storage belongs to the C allocator.
type gameReport struct {
	_                          [6]byte
	Count                      int16
	MaxPlayers, ID, SKU, Style int32
	Clan, Teams, Tournament    byte
	_                          byte
	Duration, Limit, TimeLimit int32
	Restricted                 byte
	_                          [3]byte
	MinE, MaxE, MinP, MaxP     int32
	Video, Server              byte
	_                          [2]byte
	Spells                     [3]int32
	_                          [8]byte
	Weapons                    [3]byte
	_                          byte
	Armor, Staff               int32
	Scenario, Name             [256]int8
	Names                      **reportName
	IP, Connection             *uint32
	Class, CMP                 *byte
	Durations                  *uint32
	PAR                        *byte
	Extra                      unsafe.Pointer
}

type scoreReport struct {
	Count                                                int16
	_                                                    [2]byte
	ID, SKU, Style                                       int32
	Tournament                                           byte
	_                                                    [3]byte
	Duration                                             int32
	Scenario, Name                                       [256]int8
	Names                                                **reportName
	IP, CSTS, HSTS, MKLS, ANKS, GNDS, SECS, BPTS, Scores *uint32
	Class                                                *byte
}

type reportPlayer struct {
	Name           [12]int8
	IP, Connection uint32
	Class, CMP     byte
	_              [2]byte
	Time           int32
	PAR            byte
	_              [3]byte
}

func sub_4282F0(a1 int32, a2 int32, a3 uint32) unsafe.Pointer {
	r := (*gameReport)(intPtr(a1))
	if r.Names != nil {
		for _, name := range unsafe.Slice(r.Names, uint32(dword_5d4594_741332)) {
			alloc.FreePinned(unsafe.Pointer(name))
		}
		alloc.FreePinned(unsafe.Pointer(r.Names))
	}
	alloc.FreePinned(unsafe.Pointer(r.IP))
	alloc.FreePinned(unsafe.Pointer(r.Connection))
	alloc.FreePinned(unsafe.Pointer(r.Class))
	alloc.FreePinned(unsafe.Pointer(r.CMP))
	alloc.FreePinned(unsafe.Pointer(r.Durations))
	alloc.FreePinned(unsafe.Pointer(r.PAR))
	names := newReportNames(a3)
	r.Names = unsafe.SliceData(names)
	r.IP = (*uint32)(alloc.AllocPinned(uintptr(a3), 4))
	r.Connection = (*uint32)(alloc.AllocPinned(uintptr(a3), 4))
	r.Class = (*byte)(alloc.AllocPinned(uintptr(a3), 1))
	r.CMP = (*byte)(alloc.AllocPinned(uintptr(a3), 1))
	r.Durations = (*uint32)(alloc.AllocPinned(uintptr(a3), 4))
	r.PAR = (*byte)(alloc.AllocPinned(uintptr(a3), 1))
	result := unsafe.Pointer(r.PAR)
	if a3 != 0 {
		players := unsafe.Slice((*reportPlayer)(intPtr(a2)), a3)
		for i := range players {
			pl := &players[i]
			cStrcpy(&names[i][0], &pl.Name[0])
			unsafe.Slice(r.IP, a3)[i] = pl.IP
			unsafe.Slice(r.Connection, a3)[i] = pl.Connection
			unsafe.Slice(r.Class, a3)[i] = pl.Class
			unsafe.Slice(r.CMP, a3)[i] = pl.CMP
			unsafe.Slice(r.PAR, a3)[i] = pl.PAR
			pl.Time = int32(cTime(nil)) - pl.Time
			unsafe.Slice(r.Durations, a3)[i] = uint32(pl.Time)
		}
		result = u32Ptr(uint32(a3))
	}
	r.Count = int16(a3)
	dword_5d4594_741332 = uint32(a3)
	return result
}

func sub_4285C0(a1 *int16) *int8 {
	res := nox_xxx_player_4E3CE0()
	*a1 = int16(res)
	cnt := int16(*a1)
	if cnt <= 0 {
		dword_5d4594_741332 = uint32(int32(cnt))
		return (*int8)(intPtr(res))
	}
	r := (*scoreReport)(unsafe.Pointer(a1))
	n := uint32(cnt)
	names := newReportNames(n)
	r.Names = unsafe.SliceData(names)
	r.IP = (*uint32)(alloc.AllocPinned(uintptr(n), 4))
	r.Class = (*byte)(alloc.AllocPinned(uintptr(n), 1))
	r.CSTS = (*uint32)(alloc.AllocPinned(uintptr(n), 4))
	r.HSTS = (*uint32)(alloc.AllocPinned(uintptr(n), 4))
	r.MKLS = (*uint32)(alloc.AllocPinned(uintptr(n), 4))
	r.ANKS = (*uint32)(alloc.AllocPinned(uintptr(n), 4))
	r.GNDS = (*uint32)(alloc.AllocPinned(uintptr(n), 4))
	r.SECS = (*uint32)(alloc.AllocPinned(uintptr(n), 4))
	r.BPTS = (*uint32)(alloc.AllocPinned(uintptr(n), 4))
	r.Scores = (*uint32)(alloc.AllocPinned(uintptr(n), 4))
	v20 := 0
	v12 := nox_common_playerInfoGetFirst_416EA0()
	result := (*int8)(unsafe.Pointer(v12))
	if v12 != nil {
		for v12 != nil {
			p12 := AsPlayerP(unsafe.Pointer(v12))
			if p12.Field4792 != 0 {
				cStrcpy(&names[v20][0], (*int8)(unsafe.Pointer(&p12.Field2096Buf[0])))
				v13 := nox_xxx_net_getIP_554200(int(int32(p12.PlayerInd) + 1))
				unsafe.Slice(r.IP, n)[v20] = uint32(c296_htonl(uint32(v13)))
				unsafe.Slice(r.Class, n)[v20] = byte(p12.Info().PlayerClass())
				unsafe.Slice(r.CSTS, n)[v20] = p12.Field4688
				unsafe.Slice(r.HSTS, n)[v20] = p12.Field4688
				unsafe.Slice(r.MKLS, n)[v20] = p12.Field4664
				unsafe.Slice(r.ANKS, n)[v20] = p12.Field4660
				unsafe.Slice(r.GNDS, n)[v20] = p12.Field4668
				unsafe.Slice(r.SECS, n)[v20] = p12.Field4672
				unsafe.Slice(r.BPTS, n)[v20] = p12.Field4684
				unsafe.Slice(r.Scores, n)[v20] = uint32(sub_4D6540(int32(p12.PlayerInd)))
				v20++
			}
			v12 = nox_common_playerInfoGetNext_416EE0(v12)
		}
		result = (*int8)(intPtr(int32(int16(*a1))))
		dword_5d4594_741332 = uint32(int32(int16(*a1)))
	} else {
		dword_5d4594_741332 = uint32(int32(int16(*a1)))
	}
	return result
}

func sub_428810(a1 int32, a2 int32) int32 {
	v2 := sub_42ADA0(a1, a2, int16(memmap.Int16(0x5D4594, 741308)), (*uint32)(memmap.PtrOff(0x5D4594, 741312)))
	v3 := sub_42A8B0((*uint8)(unsafe.Pointer(v2)), (*int32)(memmap.PtrOff(0x5D4594, 741312)))
	alloc.FreePinned(unsafe.Pointer(v2))
	var v6 [72]int8
	a2v := a2
	if sub_420360(&v6[0], (*uint16)(unsafe.Pointer(&a2v))) != 0 {
		cAbort()
	}
	alloc.FreePinned(unsafe.Pointer(v3))
	return 1
}

func sub_428890(a1 *int16) int32 {
	v1 := sub_42B810(a1, (*uint32)(memmap.PtrOff(0x5D4594, 741300)))
	v2 := sub_42A8B0((*uint8)(unsafe.Pointer(v1)), (*int32)(memmap.PtrOff(0x5D4594, 741300)))
	alloc.FreePinned(unsafe.Pointer(v1))
	var v5 [72]int8
	a1v := a1
	if sub_420360(&v5[0], (*uint16)(unsafe.Pointer(&a1v))) != 0 {
		cAbort()
	}
	alloc.FreePinned(unsafe.Pointer(v2))
	return 1
}

func sub_42A8B0(a1 *uint8, a2 *int32) *uint16 {
	var v10 nox_packet_t
	v2 := int(*a2)
	if v2 < 0 {
		v2 = 0
	}
	if v2 > (math.MaxInt32-1)/2 {
		sub_42C330(&v10)
		return nil
	}
	scratch := make([]byte, 2*v2+1)
	sub_42A970(a1, (*uint8)(&scratch[0]), a2)
	compLen := int(*a2)
	if compLen < 0 {
		compLen = 0
	}
	if compLen > len(scratch) {
		compLen = len(scratch)
	}
	v4 := sub_42AC50(scratch[:compLen], (*uint32)(unsafe.Pointer(a2)))
	if len(v4) > 0 {
		v6 := *a2
		v7 := nativeAlloc[nox_packet_field_t]()
		var v8 *nox_packet_field_t
		if v7 != nil {
			v8 = sub_42C910(v7, (*int8)(memmap.PtrOff(0x587000, 71480)), unsafe.Pointer(&v4[0]), uint16(v6))
		}
		sub_42C360(&v10, v8)
		v9 := sub_42C480(&v10, (*uint32)(unsafe.Pointer(a2)))
		sub_42C330(&v10)
		return v9
	}
	sub_42C330(&v10)
	return nil
}

func sub_42AAA0(a1 *int32) float64 {
	if int32(*a1) < 0 || memmap.Uint32(0x5D4594, 741656) == 0 {
		*memmap.PtrUint32(0x5D4594, 741656) = 1
		v1 := int32(*a1)
		if v1 < 0 {
			v1 = -v1
		}
		v2 := int32(1)
		v3 := int32(21)
		v4 := (161803398 - v1) % 1000000000
		*memmap.PtrUint32(0x5D4594, 741604) = uint32(v4)
		for {
			off := uintptr(741384 + 4*(v3%55))
			*memmap.PtrUint32(0x5D4594, off) = uint32(v2)
			diff := v4 - v2
			if diff < 0 {
				diff += 0x3B9ACA00
			}
			v2 = diff
			v4 = int32(memmap.Uint32(0x5D4594, off))
			v3 += 21
			if v3 > 1134 {
				break
			}
		}
		for v5 := 4; v5 > 0; v5-- {
			v6 := int32(1)
			for off := uintptr(741388); off <= 741604; off += 4 {
				v8 := int32(memmap.Uint32(0x5D4594, off)) - int32(memmap.Uint32(0x5D4594, uintptr(741388+4*((v6+30)%55))))
				if v8 < 0 {
					v8 += 1000000000
				}
				*memmap.PtrUint32(0x5D4594, off) = uint32(v8)
				v6++
			}
		}
		dword_5d4594_741648 = 0
		dword_5d4594_741652 = 31
		*a1 = 1
	}
	dword_5d4594_741648++
	v9 := int32(dword_5d4594_741648)
	if v9 == 56 {
		v9 = 1
		dword_5d4594_741648 = 1
	}
	dword_5d4594_741652++
	v10 := int32(dword_5d4594_741652)
	if v10 == 56 {
		v10 = 1
		dword_5d4594_741652 = 1
	}
	v11 := int32(memmap.Uint32(0x5D4594, uintptr(741384+4*v9))) - int32(memmap.Uint32(0x5D4594, uintptr(741384+4*v10)))
	if v11 < 0 {
		v11 += 1000000000
	}
	*memmap.PtrUint32(0x5D4594, uintptr(741384+4*v9)) = uint32(v11)
	return float64(float64(v11) * memmap.Float64(0x581450, 8368))
}

func sub_42ABF0(dst []byte, a3 int32) {
	if a3 > 0 {
		a3 = -a3
	}
	v3 := sub_42AAA0(&a3)
	for i := range dst {
		v5 := int32(float64(v3) * 255.0)
		if v5 < 0 {
			v5 = -v5
		}
		dst[i] = uint8(v5)
		v3 = sub_42AAA0(&a3)
	}
}
