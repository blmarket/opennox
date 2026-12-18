package legacy

import "unsafe"

type menuAnimation struct {
	Name                               *byte
	Image                              unsafe.Pointer
	X, Y                               int32
	Hidden                             uint32
	ShowMin, ShowMax, HideMin, HideMax int32
	Remaining, Blink, Cooldown         uint32
}

func (a *menuAnimation) tick(random func(int, int, int) uint32) {
	if a.Cooldown != 0 {
		a.Cooldown--
	}
	if a.Blink != 0 {
		a.Blink--
		a.Cooldown = random(60, 120, 180)
	}
	a.Remaining--
	if a.Remaining == 0 {
		if a.Hidden != 0 {
			a.Hidden = 0
			a.Remaining = random(int(a.ShowMin), int(a.ShowMax), 211)
			a.Cooldown = random(60, 90, 214)
		} else {
			a.Hidden = 1
			a.Remaining = random(int(a.HideMin), int(a.HideMax), 199)
		}
	} else if a.Hidden == 0 && a.Cooldown == 0 && a.Blink == 0 && random(0, 100, 228) > 75 {
		a.Blink = random(4, 8, 229)
	}
}

type generatorAnimation struct {
	_            uint32
	Images       [5]*unsafe.Pointer
	Count, Delay [5]byte
	_            [2]byte
	Kind         [4]uint32
}

func (a *generatorAnimation) image(state int, frame int32) unsafe.Pointer {
	if frame < 0 || frame >= int32(a.Count[state]) || a.Images[state] == nil {
		return nil
	}
	return unsafe.Slice(a.Images[state], a.Count[state])[frame]
}
