package legacy

func drain370(p int32) int {
	return int(nox_xxx_spellDrainMana_52E210(intPtr(p)))
}
func transfer370(a, b int32, amount int) int {
	return int(sub_52E450(int32(a), int32(b), int32(amount)))
}
func select370(a, b int32) { sub_52E660(int32(a), int32(b)) }
