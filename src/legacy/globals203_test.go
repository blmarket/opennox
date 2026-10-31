package legacy

import (
	"encoding/json"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/strman"
	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of the commands of the console of the sets of the sysop password, the
// allows of the users and the IPs, and the sets of the points of the spells (the last three not
// implemented). The expected values are those of the original C code.

// testPrinter203 records the prints of the console (of their colors).
type testPrinter203 struct{ calls *[]any }

func (p testPrinter203) Print(cl console.Color, str string) {
	*p.calls = append(*p.calls, "print", int(cl), str)
}

func (p testPrinter203) Printf(cl console.Color, format string, args ...any) {
	*p.calls = append(*p.calls, "printf", int(cl), format, args)
}

// testFormat203 is a random format of no arguments for the console: of chars (of ASCII, and others
// of 16 bits or of 2 units of UTF-16), of words, and of the escapes %% and %! (of their flags,
// widths and precisions, parsed and ignored by the C code). (The other conversions read arguments
// that the commands do not give, and the unknown ones abort.)
func testFormat203(r *rand.Rand) string {
	switch r.IntN(6) {
	case 0:
		return ""
	case 1:
		return "Not yet implemented."
	}
	var sb strings.Builder
	for i, n := 0, 1+r.IntN(12); i < n; i++ {
		switch r.IntN(6) {
		case 0:
			sb.WriteByte(byte('a' + r.IntN(26)))
		case 1:
			sb.WriteString([]string{" ", "é", "Ж", "中", "😀", "7", ".", "\t"}[r.IntN(8)])
		case 2:
			sb.WriteString([]string{"sysop", "Password", "set", "100"}[r.IntN(4)])
		default:
			sb.WriteByte('%')
			sb.WriteString([]string{"", "", "+", "-", "0"}[r.IntN(5)])
			if r.IntN(2) == 0 {
				sb.WriteString(strconv.Itoa([]int{0, 1, 5, 12, r.IntN(1000)}[r.IntN(5)]))
			}
			if r.IntN(3) == 0 {
				sb.WriteByte('.')
				if r.IntN(2) == 0 {
					sb.WriteString(strconv.Itoa(r.IntN(100)))
				}
			}
			sb.WriteByte("%!"[r.IntN(2)])
		}
	}
	return sb.String()
}

func TestConsoleCommandsSysop(t *testing.T) {
	s := newTestServer(t)
	sm := s.Strings()
	var calls []any
	cn := console.New(testPrinter203{calls: &calls})
	oldConsole := GetConsole
	GetConsole = func() *console.Console { return cn }
	t.Cleanup(func() { GetConsole = oldConsole })
	// The sysop password (at 3540, of 20 chars).
	pass := cmemmap(0x5D4594, 3540, 40).restored(t)
	path := filepath.Join(t.TempDir(), "strings.json")
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		// The strings (of the file of the C code, of its IDs of any case), of none or of no values,
		// and of other IDs (of no file and of another).
		var ents []strman.Entry
		for _, id := range []string{"notyetimplemented", "sysoppasswordset"} {
			file := []string{"parsecmd.c:" + id, "PARSECMD.C:" + strings.ToUpper(id)}[r.IntN(2)]
			for _, name := range []string{id, "guicon.c:" + id, file} {
				switch r.IntN(4) {
				case 0:
				case 1:
					ents = append(ents, strman.Entry{ID: strman.ID(name)})
				default:
					ents = append(ents, strman.Entry{ID: strman.ID(name), Vals: []strman.Variant{{Str: testFormat203(r)}}})
				}
			}
		}
		data, err := json.Marshal(map[string]any{"entries": ents})
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(path, data, 0o644))
		require.NoError(t, sm.ReadJSON(path))
		for i := range pass {
			pass[i] = uint8(r.Uint32())
		}
		// The tokens (of 6, of their array from the second, for the index -1), of the passwords.
		toks := newCmem(t, 6*4)
		for i := 0; i < 6; i++ {
			n := []int{0, 1, 5, 17, r.IntN(18)}[r.IntN(5)]
			var sb strings.Builder
			for k := 0; k < n; k++ {
				sb.WriteByte("abcXYZ019_-!. "[r.IntN(14)])
			}
			tok := newCmem(t, 2*n+2)
			setWstr(tok, 0, sb.String())
			toks.setPtr(4*i, tok)
		}
		for k, m := 0, 1+r.IntN(3); k < m; k++ {
			calls = nil
			ind := int32(r.IntN(6) - 1)
			// (Of the counts of 3 in the low bytes, or words.)
			cnt := []int32{3, 3, 3, 0, 1, 2, 4, -1, -3, 259, -253, 0x10003}[r.IntN(12)]
			arr := toks.ptr(4)
			var ret int32
			switch r.IntN(5) {
			case 0:
				ret = ctest_nox_cmd_allow_user(ind, cnt, arr)
			case 1:
				ret = ctest_nox_cmd_allow_ip(ind, cnt, arr)
			case 2:
				ret = ctest_nox_cmd_set_spellpts(ind, cnt, nil)
			default:
				ret = ctest_nox_cmd_set_sysop(ind, cnt, arr)
			}
			res = append(res, ret, calls, pass.clone())
		}
	}
	require.Equal(t, "5c5771b9d255ff13e4bbc8a8e65cc388b7062548", hashResults(res...))
}
