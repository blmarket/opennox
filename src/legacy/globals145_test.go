package legacy

import (
	"strings"
	"testing"

	"github.com/opennox/libs/platform"
	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of the random numbers of the generation of the maps, and the parses of
// the data of the updates and the collides of the types of the objects. The expected values are
// those of the original C code.

// testPlatform is a platform of the random numbers of rand, of their seeds recorded to seeds.
type testPlatform struct {
	platform.Platform
	rand  func() int
	seeds []int64
}

func (p *testPlatform) RandInt() int { return p.rand() }

func (p *testPlatform) RandSeed(seed int64) { p.seeds = append(p.seeds, seed) }

func TestMapGenRandParses(t *testing.T) {
	tp := &testPlatform{Platform: platform.Get()}
	platform.Set(tp)
	t.Cleanup(func() { platform.Set(tp.Platform) })
	// The table of the names of the 18 damages (not loaded for the tests).
	damages := cmemmap(0x587000, 200728, 4*18).restored(t)
	dmgNames := []string{"BLADE", "FLAME", "CRUSH", "IMPALE", "DRAIN", "POISON", "DISPEL_UNDEAD", "EXPLOSION", "BITE",
		"ELECTRIC", "CLAW", "IMPACT", "LAVA", "DEATH_MAGIC", "PLASMA", "MANA_BOMB", "ZAP_RAY", "AIRBORNE_ELECTRIC"}
	for i, n := range dmgNames {
		damages.setPtr(4*i, newCstr(t, n))
	}
	words := []string{"0", "12", "-7", "+5", "2147483647", "99999999999", "abc", "3x", "AnchorCast", "AnchorOn", "NULL",
		"Bogus", "FLAME", "flame", "ZAP_RAY", "AIRBORNE_ELECTRIC", "BLADE"}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		tp.seeds = nil
		ncalls := 0
		// (Of the edges of the random numbers, or any.)
		tp.rand = func() int {
			ncalls++
			return []int{0, 1, 0x3FFF, 0x7FFE, 0x7FFF, r.IntN(0x8000), r.IntN(0x8000)}[r.IntN(7)]
		}
		var ret any
		switch r.IntN(4) {
		case 0:
			ctest_nox_xxx_mapGenSetRngSeed_526AB0(r.Uint32())
			ret = tp.seeds
		case 1:
			a1 := int32([]int{0, 1, -1, 5, -100, 0x7FFFFFFF, -0x80000000, int(r.Uint32())}[r.IntN(8)])
			a2 := int32([]int{0, 1, -1, 5, 100, 0x7FFFFFFF, -0x80000000, int(r.Uint32())}[r.IntN(8)])
			if r.IntN(2) == 0 {
				a2 = a1 + int32(r.IntN(200)) - 50
			}
			ret = []any{ctest_nox_xxx_mapGenRandFunc_526AC0(a1, a2), ncalls}
		case 2:
			// (Of a positive range, or none.)
			tp.rand = func() int { ncalls++; return r.IntN(0x8000) }
			a2 := int32([]int{0, 1, 2, 3, 10, 100, 10000, r.IntN(300)}[r.IntN(8)])
			ret = []any{ctest_nox_xxx_mapGenRandFunc2_526B00(int32(r.Uint32()), a2), ncalls}
		default:
			// A text of the words (of one at least, and of two for the damages), of the spaces.
			n := 1 + r.IntN(3)
			if r.IntN(4) == 0 {
				n = 2
			}
			var sb strings.Builder
			for i := 0; i < n; i++ {
				sep := []string{"", " ", "   "}[r.IntN(3)]
				if i != 0 && sep == "" {
					sep = " "
				}
				sb.WriteString(sep)
				sb.WriteString(words[r.IntN(len(words))])
			}
			sb.WriteString([]string{"", " ", "  "}[r.IntN(3)])
			text := sb.String()
			if r.IntN(10) == 0 {
				// (Of no words, but for the updates.)
				text = []string{"", "  "}[r.IntN(2)]
			}
			s := newCstr(t, text)
			buf := newCmem(t, 48)
			for i := range buf {
				buf[i] = uint8(r.Uint32())
			}
			var v int32
			switch k := r.IntN(4); {
			case k == 0 || text == "" || text == "  ":
				v = ctest_sub_5365B0(s.ptr(0), (*server.TriggerUpdateData)(intPtr(buf.addr(0))))
			case k == 1 && n >= 2:
				v = ctest_nox_xxx_collideDamageLoad_536E10(s.ptr(0), (*collideDamage145)(intPtr(buf.addr(0))))
			case k == 2:
				v = ctest_sub_536E80(s.ptr(0), buf.ptr(0))
			default:
				v = ctest_sub_536E50(s.ptr(0), buf.ptr(0))
			}
			ret = []any{v, buf.clone(), s.clone()}
		}
		res = append(res, ret)
	}
	require.Equal(t, "8e4ede97f62dcdc190b81779f7c35be606584c62", hashResults(res...))
}
