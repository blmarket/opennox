package legacy

func bolt371(p int32) int {
	return int(nox_xxx_spellEnergyBoltTick_52E850(intPtr(p)))
}
func stop371(p int32) int { return int(nox_xxx_spellEnergyBoltStop_52E820(int32(p))) }
func restore371() func() {
	a, b := dword_5d4594_2487884, nox_xxx_energyBoltTarget_5d4594_2487880
	return func() { dword_5d4594_2487884, nox_xxx_energyBoltTarget_5d4594_2487880 = a, b }
}
