package legacy

import (
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/opennox/v1/client"
)

// Map data only replaces selected bits of the defaults set by the constructor.
func setMapObjectFlags(d *client.Drawable, flags uint32) {
	d.ObjFlags = object.Flags(flags) | (d.ObjFlags & 0xEEBF7E9D)
}
func setMapAnimationFlags(d *client.Drawable, flags uint32) {
	d.Flags70Val = flags | (d.Flags70Val & 0xFFFFFFA1)
}

func prepareMapSprite(d *client.Drawable) {
	d.Field_72 = 0
}

// The light animation occupies bytes 176..275 of a color-light drawable.
// The direction at 268 is derived, and is never read from the map.
type mapLightAnimation struct {
	Field176                      uint16
	Colors                        [16][3]byte
	Intensities                   [16]byte
	Radii                         [16]byte
	Field258, Field260, Field262  uint16
	Field264                      uint32
	Direction, Field270, Field272 uint16
	Field274                      byte
	_                             byte
}

func lightAnimation(d *client.Drawable) *mapLightAnimation {
	return (*mapLightAnimation)(unsafe.Pointer(&d.Field_44))
}

func (a *mapLightAnimation) counts() (n [3]byte) {
	for i, c := range a.Colors {
		if c != [3]byte{} {
			n[0]++
		}
		if a.Intensities[i] != 0 {
			n[1]++
		}
		if a.Radii[i] != 0 {
			n[2]++
		}
	}
	return n
}

// Preserve each read boundary because the crypt stream tracks individual reads.
type mapFieldReader func(unsafe.Pointer, uint32)

func readMapField[T any](read mapFieldReader, field *T) {
	read(unsafe.Pointer(field), uint32(unsafe.Sizeof(*field)))
}

func readColorLight(d *client.Drawable, version int16, read mapFieldReader) {
	readMapField(read, &d.LightFlags)
	readMapField(read, &d.LightIntensity)
	readMapField(read, &d.LightIntensityRad)
	readMapField(read, &d.LightIntensityU16)
	readMapField(read, &d.LightColor)
	readMapField(read, &d.LightDir)
	readMapField(read, &d.LightPenumbra)
	readMapField(read, &d.Field_42)
	a := lightAnimation(d)
	if version < 2 {
		a.Field176 = 0
		a.Field258, a.Field260, a.Field262 = 0, 0, 0
		a.Field264, a.Field270, a.Field274 = 0, 0, 0x80
		return
	}
	readMapField(read, &a.Field176)
	readMapField(read, &a.Colors)
	readMapField(read, &a.Intensities)
	readMapField(read, &a.Radii)
	readMapField(read, &a.Field258)
	readMapField(read, &a.Field260)
	readMapField(read, &a.Field262)
	readMapField(read, &a.Field264)
	readMapField(read, &a.Field270)
	readMapField(read, &a.Field272)
	readMapField(read, &a.Field274)
	if version >= 42 {
		readMapField(read, &d.Field_43)
	} else if version == 41 {
		var b byte
		readMapField(read, &b)
		d.Field_43 = uint32(b)
	}
}

type mapTeamBase struct {
	Modifiers          [4]uint32
	Field448, Field450 uint16
}

type mapPressurePlate struct {
	Data [6]byte
}

func teamBaseData(d *client.Drawable) *mapTeamBase { return (*mapTeamBase)(unsafe.Pointer(&d.Union)) }
func pressurePlateData(d *client.Drawable) *[6]byte {
	return &(*mapPressurePlate)(unsafe.Pointer(&d.Union)).Data
}

// Orb effects reuse the drawable union starting at byte 432.
type orbAnimation struct {
	TargetX, TargetY                 uint16
	_                                [7]byte
	Speed, Radius, Period, Remaining byte
}

type mapLightCounts struct {
	Counts [3]byte
}

func lightCounts(d *client.Drawable) *[3]byte {
	return &(*mapLightCounts)(unsafe.Pointer(&d.Union)).Counts
}
