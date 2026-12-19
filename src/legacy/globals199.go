package legacy

import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the next sounds of the events of the audio, and the random names, ported to Go.
// They keep their C names and signatures, for the C code that calls them.

//export sub_451E80
func sub_451E80(a1 C.int) C.int {
	// The next sound of the event a1 (of its sounds left at 440, of their count at 568, signed). Of
	// none left, its sounds left are the indexes of its sounds (of their count at 192 of its
	// definition at 36), from the last. Of the random events (of the flag 2 at 4 of the definition),
	// a random one of the sounds left, removed; else the last one.
	p := intPtr(a1)
	def := (*[10]unsafe.Pointer)(p)[9]
	flags := (*[2]uint32)(def)[1]
	if int32((*[143]uint32)(p)[142]) <= 0 {
		n := int32((*[49]uint32)(def)[48])
		(*[143]uint32)(p)[142] = uint32(n)
		for i := int32(0); i < n; {
			(*[142]uint32)(p)[110+i] = uint32(n - i - 1)
			i++
			n = int32((*[143]uint32)(p)[142])
		}
	}
	last := int32((*[143]uint32)(p)[142]) - 1
	(*[143]uint32)(p)[142] = uint32(last)
	if flags&2 == 0 {
		return C.int((*[142]uint32)(p)[110+last])
	}
	k := int32(nox_common_randomIntMinMax_415FF0(0, int(last), internCStr("C:\\NoxPost\\src\\client\\Audio\\AudEvent.c"), 431))
	v := (*[142]uint32)(p)[110+k]
	for i := k; i < int32((*[143]uint32)(p)[142]); i++ {
		(*[142]uint32)(p)[110+i] = (*[142]uint32)(p)[110+(i+1)]
	}
	return C.int(v)
}

// randomNames are the random names of the players.
var randomNames = []string{
	"Dweezle", "Glork", "Floogle", "Goombah", "Kraun", "Kloog", "Zurg", "Darg", "Arfingle", "Buurl",
	"Gurgin", "Grok", "Hurlong", "Luric", "Lupis", "Mallik", "Thrall", "Norwood", "Nulik", "Orin",
	"Olaf", "Orguk", "Pervis", "Paavik", "Qix", "Xevin", "Xurcon", "Markoan", "Yuric", "Yoovis",
	"Yalek", "Zug", "Zivik",
}

//export nox_xxx_getRandomName_4358A0
func nox_xxx_getRandomName_4358A0() *C.char {
	// A random name of the players, of their count cached at 814516 (of none at first).
	n := memmap.Uint32(0x5D4594, 814516)
	if n == 0 {
		n = uint32(len(randomNames))
		*memmap.PtrUint32(0x5D4594, 814516) = n
	}
	i := nox_common_randomIntMinMax_415FF0(0, int(n)-1, internCStr("C:\\NoxPost\\src\\client\\System\\client.c"), 559)
	return internCStr(randomNames[i])
}
