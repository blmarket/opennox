package legacy

import (
	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the next sounds of the events of the audio, and the random names, ported to Go.
// They keep their C names and signatures, for the C code that calls them.

func sub_451E80(a1 int32) int32 {
	// The next sound of the event a1 (of its sounds left at 440, of their count at 568, signed). Of
	// none left, its sounds left are the indexes of its sounds (of their count at 192 of its
	// definition at 36), from the last. Of the random events (of the flag 2 at 4 of the definition),
	// a random one of the sounds left, removed; else the last one.
	s := (*soundInstance)(intPtr(a1))
	def := s.Event
	flags := def.Mode
	if int32(s.Field568) <= 0 {
		n := int32(def.Count)
		s.Field568 = uint32(n)
		for i := int32(0); i < n; {
			s.Pool[i] = uint32(n - i - 1)
			i++
			n = int32(s.Field568)
		}
	}
	last := int32(s.Field568) - 1
	s.Field568 = uint32(last)
	if flags&2 == 0 {
		if last < 0 {
			return int32(s.LoopCount)
		}
		return int32(s.Pool[last])
	}
	k := int32(nox_common_randomIntMinMax_415FF0(0, int(last), internCStr("C:\\NoxPost\\src\\client\\Audio\\AudEvent.c"), 431))
	v := s.Pool[k]
	for i := k; i < int32(s.Field568); i++ {
		s.Pool[i] = s.Pool[i+1]
	}
	return int32(v)
}

// randomNames are the random names of the players.
var randomNames = []string{
	"Dweezle", "Glork", "Floogle", "Goombah", "Kraun", "Kloog", "Zurg", "Darg", "Arfingle", "Buurl",
	"Gurgin", "Grok", "Hurlong", "Luric", "Lupis", "Mallik", "Thrall", "Norwood", "Nulik", "Orin",
	"Olaf", "Orguk", "Pervis", "Paavik", "Qix", "Xevin", "Xurcon", "Markoan", "Yuric", "Yoovis",
	"Yalek", "Zug", "Zivik",
}

func nox_xxx_getRandomName_4358A0() *int8 {
	// A random name of the players, of their count cached at 814516 (of none at first).
	n := memmap.Uint32(0x5D4594, 814516)
	if n == 0 {
		n = uint32(len(randomNames))
		*memmap.PtrUint32(0x5D4594, 814516) = n
	}
	i := nox_common_randomIntMinMax_415FF0(0, int(n)-1, internCStr("C:\\NoxPost\\src\\client\\System\\client.c"), 559)
	return internCStr(randomNames[i])
}
