package legacy

import "unsafe"

type doorWall161 struct {
	_    [28]byte
	Data uint32 // 7, 28
}

var _ = [1]struct{}{}[28-unsafe.Offsetof(doorWall161{}.Data)]

// Functions of the walls of the doors, and the addresses of the servers, ported to Go. They keep
// their C names and signatures, for the C code that calls them.

func nox_xxx_doorAttachWall_410360(a1, a2, a3 int32) *uint8 {
	// The wall at (a2, a3), made if none, of the door a1 (at 28, of the flag 0x10 at 4), or none.
	p := nox_xxx_wallCreateAt_410250(int(a2), int(a3))
	if p != nil {
		(*doorWall161)(p).Data = uint32(a1)
		asWallP(p).Flags4 |= 0x10
	}
	return (*uint8)(p)
}

func nox_client_getServerAddr_43B300() uint32 {
	// The address (as of inet_addr) of the server (at 12 of 814624), if shown (at 815056), or none.
	if dword_5d4594_815056 == 0 {
		return 0
	}
	return uint32(cInetAddr(&(*struct {
		_    [12]byte
		Addr [1]int8
	})(dword_5d4594_814624).Addr[0]))
}
