package cnxz

import (
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/common/gcov"
)

// The cases below drive the codec through all of its paths. The expected hashes are of the output
// of the original C code, so a port must give exactly the same results, down to the broken streams
// it crashes on.

// compressStream compresses src the way CompressFile does: in parts of at most chunk bytes, with one
// compressor state for the whole stream.
func compressStream(t testing.TB, src []byte, chunk int) []byte {
	sbuf, sfree := alloc.Make([]byte{}, len(src)+1)
	defer sfree()
	copy(sbuf, src)
	dbuf, dfree := alloc.Make([]byte{}, compBufferSize(len(src)))
	defer dfree()
	c := newCompressor()
	defer c.free()
	n := 0
	for i := 0; i < len(src); i += chunk {
		v := min(len(src)-i, chunk)
		n += c.compress(dbuf[n:], sbuf[i:i+v])
		require.LessOrEqual(t, n, len(dbuf))
	}
	if len(src) == 0 {
		n += c.compress(dbuf, sbuf[:0:0])
	}
	return append([]byte{}, dbuf[:n]...)
}

// decompressResult is what decompressStream observed: the output, and the sizes left after each call.
type decompressResult struct {
	out   []byte
	calls []int // dleft, sleft and the result after each call
}

// decompressStream decompresses z into a buffer of size n, the way DecompressFile does, but gives
// at most part bytes of input to each call.
func decompressStream(z []byte, n int, part int) decompressResult {
	sbuf, sfree := alloc.Make([]byte{}, len(z)+1)
	defer sfree()
	copy(sbuf, z)
	dbuf, dfree := alloc.Make([]byte{}, n+1)
	defer dfree()
	d := newDecompressor()
	defer d.free()
	var res decompressResult
	dleft, zleft := n, len(z)
	for zleft > 0 && dleft > 0 {
		sleft := min(zleft, part)
		ok := d.decompress(dbuf[n-dleft:], &dleft, sbuf[len(z)-zleft:], &sleft)
		res.calls = append(res.calls, dleft, sleft, bool2int(ok))
		if !ok {
			break
		}
		zleft -= min(zleft, part) - sleft
	}
	res.out = append([]byte{}, dbuf[:n]...)
	return res
}

func bool2int(v bool) int {
	if v {
		return 1
	}
	return 0
}

func hashBytes(b []byte) string {
	h := sha1.Sum(b)
	return hex.EncodeToString(h[:])
}

func newRand(seed uint64) *rand.Rand {
	return rand.New(rand.NewPCG(seed, 0x6e6f78))
}

// genRandom returns n bytes drawn uniformly from the first syms values.
func genRandom(r *rand.Rand, n, syms int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(r.IntN(syms))
	}
	return b
}

// genSkewed returns n bytes where byte value k is about 1/(k+1)^p as frequent as 0.
func genSkewed(r *rand.Rand, n int, p float64) []byte {
	var w [256]float64
	sum := 0.0
	for k := range w {
		v := 1.0
		for i := 0.0; i < p; i++ {
			v /= float64(k + 1)
		}
		sum += v
		w[k] = sum
	}
	b := make([]byte, n)
	for i := range b {
		x := r.Float64() * sum
		k := 0
		for w[k] < x {
			k++
		}
		b[i] = byte(k)
	}
	return b
}

// genLZ returns n bytes made of literals and copies of earlier data, at distances up to maxDist
// and of lengths up to maxLen.
func genLZ(r *rand.Rand, n, syms, maxDist, maxLen int, litProb float64) []byte {
	b := make([]byte, 0, n)
	for len(b) < n {
		if len(b) < 2 || r.Float64() < litProb {
			b = append(b, byte(r.IntN(syms)))
			continue
		}
		dist := 1 + r.IntN(min(maxDist, len(b)))
		l := 1 + r.IntN(maxLen)
		for i := 0; i < l && len(b) < n; i++ {
			b = append(b, b[len(b)-dist])
		}
	}
	return b
}

type codecCase struct {
	name  string
	data  func() []byte
	chunk int    // size of the parts given to compress; 0 is the 500000 of CompressFile
	hash  string // sha1 of the compressed stream
}

func codecCases() []codecCase {
	text := []byte("Nox is an action role-playing game. The world of Nox is in danger. ")
	return []codecCase{
		{name: "empty", hash: "f393c2e6559ebf5515d2403e167c3e9677c4d55b", data: func() []byte { return []byte{} }},
		{name: "one", hash: "a0bc0ba6f66d74893e92402563cdaf48209518e8", data: func() []byte { return []byte{7} }},
		{name: "four", hash: "fb3ba15e55223336bee1f58e0485925369d89c90", data: func() []byte { return []byte{1, 2, 3, 4} }},
		{name: "five", hash: "c72430ba76833cee4794df8508b24323f75258b7", data: func() []byte { return []byte{1, 2, 3, 4, 5} }},
		{name: "six-same", hash: "14117f267a978d7a308959c5ea97ce41fafbbbf7", data: func() []byte { return []byte{9, 9, 9, 9, 9, 9} }},
		{name: "short-text", hash: "a59c9fa6202f018876ae0cdf606fecf740383448", data: func() []byte { return text }},
		{name: "text-repeat", hash: "5666a882e57034f1706f5992dbf4bbcbbc992e22", data: func() []byte {
			var b []byte
			for len(b) < 5000 {
				b = append(b, text...)
			}
			return b
		}},
		{name: "zeros-100", hash: "22a35aa08f100e7826ed362407ee21ab029b405d", data: func() []byte { return make([]byte, 100) }},
		{name: "zeros-200000", hash: "04f0edf761c18712c6326a903143dd8d5f62eb55", data: func() []byte { return make([]byte, 200000) }},
		{name: "random-100", hash: "84c0fda35d03ee6e13fcb16cbbef8b51ded66508", data: func() []byte { return genRandom(newRand(1), 100, 256) }},
		{name: "random-70000", hash: "e7cfd36b17a384c69f46d5dae55b4841931c8e2e", data: func() []byte { return genRandom(newRand(2), 70000, 256) }},
		{name: "random2-20000", hash: "b26161df6865a85b8009cd6e74fb5dbbb2be653d", data: func() []byte { return genRandom(newRand(3), 20000, 2) }},
		{name: "random4-20000", hash: "f1027e364dc5b8fc379797635e602367f248914e", data: func() []byte { return genRandom(newRand(4), 20000, 4) }},
		{name: "random16-50000", hash: "ddba35c003ea87d63f07f009e190dfa0e12accb7", data: func() []byte { return genRandom(newRand(5), 50000, 16) }},
		{name: "skewed1-100000", hash: "b752056f718afbbafc97288927820bee87913dad", data: func() []byte { return genSkewed(newRand(6), 100000, 1) }},
		{name: "skewed2-100000", hash: "c192ca0eca81058ef8476bc8f65c8c70bb65bb2b", data: func() []byte { return genSkewed(newRand(7), 100000, 2) }},
		{name: "skewed3-60000", hash: "343564cda5a05f582f2a4e9650c47c7ab25a9290", data: func() []byte { return genSkewed(newRand(8), 60000, 3) }},
		{name: "lz-short", hash: "69e915085a782a385d85345b2a8e94a52ec0ee90", data: func() []byte { return genLZ(newRand(9), 100000, 256, 64, 8, 0.3) }},
		{name: "lz-far", hash: "1bbb4277ccdd606000f835c7aa5dead8cf87398d", data: func() []byte { return genLZ(newRand(10), 300000, 256, 65535, 40, 0.2) }},
		{name: "lz-long", hash: "04f1fc2bc8b7dc196f7b5ecffefe3966f4114753", data: func() []byte { return genLZ(newRand(11), 300000, 64, 70000, 2000, 0.05) }},
		{name: "lz-mixed", hash: "39507a779af5340a0f4a56bca0835fba915a4a8d", data: func() []byte { return genLZ(newRand(12), 1200000, 200, 30000, 600, 0.1) }},
		{name: "lz-chunks", hash: "751962abb8182005ebe69965a7f614b7956ef7ef", chunk: 1000, data: func() []byte { return genLZ(newRand(13), 200000, 32, 70000, 300, 0.1) }},
		{name: "lz-tiny-chunks", hash: "d6a99777535ce7d0b84ebbd4e4f8f7fcfbafe826", chunk: 7, data: func() []byte { return genLZ(newRand(14), 20000, 8, 500, 50, 0.1) }},
		{name: "random-chunks", hash: "d48b883310bba02dba9d21a0060c075eece4b648", chunk: 333, data: func() []byte { return genRandom(newRand(15), 140000, 256) }},
		// Literals only: the end of the stream is the 4096th symbol, where the tables are rebuilt.
		{name: "end-at-rebuild", hash: "7098703edbe5f91856053ca44ecc79fbce82b2e4", data: func() []byte { return genRandom(newRand(16), 4095, 256) }},
		{name: "random-5000", hash: "d4083b4096a1f637993f812d7717cff08e3c0045", data: func() []byte { return genRandom(newRand(24), 5000, 256) }},
		// A part of 65..69 bytes ends with literals only, but is not short enough for the end of the part.
		{name: "random-67", hash: "0c07d806a83451cf490596956046a7dede67b589", chunk: 67, data: func() []byte { return genRandom(newRand(17), 670, 256) }},
		// Parts that end on the end of the window.
		{name: "random-chunks7", hash: "d38d6713fa10133e4eafe2adef257bf35f1c8586", chunk: 7, data: func() []byte { return genRandom(newRand(18), 140000, 256) }},
		{name: "random-chunks3", hash: "3c3d29a30b9f69fa2122fa18975bce57a0b91a91", chunk: 3, data: func() []byte { return genRandom(newRand(19), 70000, 256) }},
		{name: "pending-at-wrap", hash: "18b3976bcbfe5c2831f44836dccc2747b655fcbe", data: genPendingAtWrap},
		{name: "backward-at-wrap", hash: "7ab308d867d10646ec0ea29d4fb6f7d12cf2cb25", data: genBackwardAtWrap},
		{name: "far-match", hash: "9f3ea73496f1866c87419547e8cd92fc61ec9db7", data: genFarMatch},
		// Copies that overlap themselves, from the end of the window.
		{name: "repeat-300", hash: "f5cb190b00d00b1ed4d3ffc821e99d59cb5e25c1", data: func() []byte {
			blk := genRandom(newRand(20), 300, 256)
			var b []byte
			for len(b) < 400000 {
				b = append(b, blk...)
			}
			return b
		}},
	}
}

// rol4 is __ROL4__.
func rol4(v uint32, n int) uint32 {
	return v<<n | v>>(32-n)
}

// hashSlot is the slot of the 5 bytes at b in the compressor's hash table.
func hashSlot(b []byte) uint32 {
	var h uint32
	for i := 0; i < 5; i++ {
		h = rol4(h^uint32(b[i]), 5)
	}
	return (214013*h + 2531011) >> 17
}

// Without matches, the compressor looks for them in steps of 64 bytes, and its window position is
// the offset in the input.

// genPendingAtWrap has a match that is found at the last position of a step (so it is still pending
// when the step ends) and that crosses the end of the window.
func genPendingAtWrap() []byte {
	b := genRandom(newRand(21), 70000, 256)
	const src, dst, n = 65000, 65472, 100
	copy(b[dst:dst+n], b[src:src+n])
	b[dst-1] = b[src-1] + 1
	return b
}

// genBackwardAtWrap has a match that is found one byte after its start, extended back by one byte,
// and that crosses the end of the window. The match is not found at its start because different
// 5 bytes with the same hash slot come later than the source.
func genBackwardAtWrap() []byte {
	r := newRand(22)
	b := genRandom(r, 70000, 256)
	const start, n = 65530, 40
	const src = start - 600
	copy(b[start-1:start+n], b[src-1:src+n])
	b[start-2] = b[src-2] + 1
	slot := hashSlot(b[src-1:])
	z := b[src+200 : src+205]
	for {
		for i := range z {
			z[i] = byte(r.IntN(256))
		}
		if z[0] != b[src-1] && hashSlot(z) == slot {
			break
		}
	}
	return b
}

// genFarMatch has matches at a distance of 65530: the backward search for them stops at the window.
func genFarMatch() []byte {
	b := genRandom(newRand(23), 100000, 256)
	const dist, n = 65530, 40
	for src := 1000; src < 31000; src += 1000 {
		copy(b[src+dist:src+dist+n], b[src:src+n])
	}
	return b
}

func TestCodec(t *testing.T) {
	for _, c := range codecCases() {
		t.Run(c.name, func(t *testing.T) {
			src := c.data()
			chunk := c.chunk
			if chunk == 0 {
				chunk = 500000
			}
			z := compressStream(t, src, chunk)
			t.Logf("%d -> %d bytes", len(src), len(z))
			require.Equal(t, c.hash, hashBytes(z))
			got := decompressStream(z, len(src), len(z))
			require.Equal(t, src, got.out)
		})
	}
}

// hashResult hashes the results of a test case for its expected hash.
type hashResult struct {
	h hash.Hash
}

func newHashResult() *hashResult {
	return &hashResult{h: sha1.New()}
}

func (h *hashResult) add(v ...any) {
	for _, x := range v {
		switch x := x.(type) {
		case []byte:
			fmt.Fprintf(h.h, "%d:", len(x))
			h.h.Write(x)
		default:
			fmt.Fprintf(h.h, "%v;", x)
		}
	}
}

func (h *hashResult) sum() string {
	return hex.EncodeToString(h.h.Sum(nil))
}

func checkHash(t testing.TB, exp string, h *hashResult) {
	require.Equal(t, exp, h.sum())
}

// encTableCounts returns symbol counts for TestEncTable, of the kinds the compressor has.
func encTableCounts(r *rand.Rand, kind int) *[274]uint16 {
	var c [274]uint16
	nz := 1 + r.IntN(274)
	for i := range c {
		var v int
		switch kind {
		case 0: // any
			v = r.IntN(0x8000)
		case 1: // the first ones only
			if i < nz {
				v = r.IntN(100)
			}
		case 2: // some of them
			if r.IntN(274) < nz {
				v = r.IntN(0x8000)
			}
		case 3: // some of them, small
			if r.IntN(274) < nz {
				v = 1 + r.IntN(3)
			}
		case 4: // powers of two
			v = 0x7fff >> r.IntN(16)
		case 5: // some of them, powers of two
			if r.IntN(274) < nz {
				v = 0x7fff >> r.IntN(16)
			}
		}
		c[i] = uint16(v)
	}
	return &c
}

var encTableRandomHashes = [6]string{
	"6af746bf2fa1221c212acde5139a8863d848e1c6",
	"baec8d28c00571a09eac8ddbd01d6d23c3950c2f",
	"64d9a8f01db920a0fb63e3f6ba4665a9a6c82236",
	"af685768496be36439e77a808ee97d85bfc7f0a5",
	"982db99e5abdd7b0dddb67a7ac7f6b11bb467f48",
	"e6ca7f534cd50c195d17f5b8e24ba5c7b265a768",
}

func TestEncTable(t *testing.T) {
	cases := []struct {
		name   string
		counts func() *[274]uint16
		hash   string
	}{
		// The last two groups are found after all others, and one of them is shorter than all others.
		{name: "short-last", hash: "94b2591ac0b6e29f8bbd98c099b816d92ce2fbc6", counts: func() *[274]uint16 {
			var c [274]uint16
			for i := range c {
				c[i] = 3
				if i < 29 {
					c[i] = 300
				}
			}
			return &c
		}},
		{name: "zero", hash: "9e881a6ed7c3eee91aafd73ad5b4fede5f33a87b", counts: func() *[274]uint16 { return new([274]uint16) }},
	}
	for kind := 0; kind < 6; kind++ {
		cases = append(cases, struct {
			name   string
			counts func() *[274]uint16
			hash   string
		}{name: fmt.Sprintf("random-%d", kind), hash: encTableRandomHashes[kind], counts: func() *[274]uint16 {
			return encTableCounts(newRand(uint64(100+kind)), kind)
		}})
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := newHashResult()
			counts := c.counts()
			// Random counts are many tables from one seed.
			n := 1
			if strings.HasPrefix(c.name, "random-") {
				n = 2000
			}
			r := newRand(1)
			for i := 0; i < n; i++ {
				if i > 0 {
					counts = encTableCounts(r, int(c.name[len(c.name)-1]-'0'))
				}
				groups, codes := encTable(counts)
				h.add(groups, codes, *counts)
			}
			checkHash(t, c.hash, h)
		})
	}
}

// decompressCall decompresses src into a buffer of n bytes with one call to a new decompressor, and
// records what it did.
func decompressCall(h *hashResult, src []byte, n int) {
	sbuf, sfree := alloc.Make([]byte{}, len(src)+1)
	defer sfree()
	copy(sbuf, src)
	dbuf, dfree := alloc.Make([]byte{}, n+1)
	defer dfree()
	d := newDecompressor()
	defer d.free()
	dleft, sleft := n, len(src)
	ok := d.decompress(dbuf, &dleft, sbuf, &sleft)
	h.add(ok, dleft, sleft, dbuf[:n])
}

func TestDecompressEmpty(t *testing.T) {
	h := newHashResult()
	decompressCall(h, nil, 10)
	checkHash(t, "6497eb9c7bb1928152cf25ef013f2cbbad7b3962", h)
}

// TestDecompressShort decompresses streams into buffers too small for them.
func TestDecompressShort(t *testing.T) {
	for _, c := range []struct {
		name, hash string
	}{
		{"short-text", "aacb7067e81d772bd55702c2c52177296bc2929e"},
		{"text-repeat", "7c075a8e2b596ab9a17e1e8587896cc2fdea2c62"},
		{"random-100", "9019f2c1ae160612bc813c6940a28281155b6f12"},
		{"lz-short", "fb58483dce538219e916ea9570bb45c800ee573f"},
	} {
		name := c.name
		t.Run(name, func(t *testing.T) {
			src := findCodecCase(t, name).data()
			z := compressStream(t, src, 500000)
			h := newHashResult()
			for n := 0; n < len(src) && n < 3000; n++ {
				decompressCall(h, z, n)
			}
			checkHash(t, c.hash, h)
		})
	}
}

// brokenCases are streams that the decompressor gets broken: cut short, or with a corrupt byte.
var brokenCases = []struct {
	name    string
	data    string // the codec case
	size    int    // of the beginning of the data to compress; 0 is all of it
	corrupt int    // offset of the first byte to corrupt; 0 is to cut the stream instead
	hash    string // sha1 of the results
}{
	{name: "cut-short-text", hash: "58a0e9e1d20b0700a4e0b1991c8b881caf1a4f5a", data: "short-text"},
	{name: "cut-text-repeat", hash: "98fb3ac05636792102790ffe63b3fa77dd7a2f24", data: "text-repeat"},
	{name: "cut-random-100", hash: "3a43d0164d045ec19b02f2f233778b01ce921b85", data: "random-100"},
	{name: "cut-lz-short", hash: "daae09b734496a851d1d66ff8db5c61a294a29e4", data: "lz-short", size: 3000},
	{name: "cut-end-at-rebuild", hash: "e2d845fb2e14d546d8b7dc90d196f2b867cc73d0", data: "end-at-rebuild"},
	{name: "cut-skewed2", hash: "af83fa20f8692f75c52f91c1da90a97084472105", data: "skewed2-100000", size: 9000},
	// Corrupt the tables sent at the 4096th symbol, and what comes after them.
	{name: "corrupt-random-5000", hash: "99d6682e096348e0a14b288abc2c0e99480223d7", data: "random-5000", corrupt: 4100},
}

// brokenStream is the stream of brokenCases[i] before it is broken, the number of ways it is broken,
// and the size of its data.
func brokenStream(t testing.TB, i int) ([]byte, int, int) {
	c := brokenCases[i]
	src := findCodecCase(t, c.data).data()
	if c.size != 0 {
		src = src[:c.size]
	}
	z := compressStream(t, src, 500000)
	if c.corrupt == 0 {
		return z, len(z) - 1, len(src)
	}
	return z, len(z) - c.corrupt, len(src)
}

// breakStream breaks the stream z of brokenCases[i] in the n-th way.
func breakStream(z []byte, i, n int) []byte {
	c := brokenCases[i]
	if c.corrupt == 0 {
		// Every beginning, up to all but the last byte.
		return z[:n+1]
	}
	z = append([]byte{}, z...)
	z[c.corrupt+n] ^= 0xff
	return z
}

// TestDecompressBroken decompresses streams broken in every way. The decompressor crashes on many of
// them (it copies -1 bytes for a distance cut short), so a child process decompresses them, and is
// started again after the one it crashed on.
func TestDecompressBroken(t *testing.T) {
	for i, c := range brokenCases {
		t.Run(c.name, func(t *testing.T) {
			_, ways, _ := brokenStream(t, i)
			h := newHashResult()
			crashes := 0
			for from := 0; from < ways; {
				args := []string{"-test.run=^TestDecompressBrokenChild$"}
				to := ways
				if dir := os.Getenv("NXZ_GOCOVERDIR"); dir != "" {
					// Go coverage: a child writes it when it exits, so it does one at a time.
					to = from + 1
					args = append(args, fmt.Sprintf("-test.coverprofile=%s/%s-%d.txt", dir, c.name, from))
				}
				cmd := exec.Command(os.Args[0], args...)
				cmd.Env = append(os.Environ(), fmt.Sprintf("NXZ_BROKEN=%d,%d,%d", i, from, to))
				var stderr bytes.Buffer
				cmd.Stderr = &stderr
				out, err := cmd.Output()
				// The child prints the result of each one, in order.
				next := from
				for _, line := range strings.Split(string(out), "\n") {
					var n int
					var res string
					if _, err := fmt.Sscanf(line, "broken %d %s", &n, &res); err != nil {
						continue
					}
					require.Equal(t, next, n)
					h.add(n, res)
					next++
				}
				if err == nil {
					require.Equal(t, to, next)
					if from = next; from == ways {
						break
					}
					continue
				}
				// The child crashed on the one after the last it printed: a crash in C or a panic
				// in Go exits with 2, a failed test with 1.
				var exit *exec.ExitError
				require.True(t, errors.As(err, &exit) && exit.ExitCode() == 2, "child failed: %v\n%s%s", err, out, stderr.String())
				require.Less(t, next, ways)
				h.add(next, "crash")
				crashes++
				from = next + 1
			}
			t.Logf("%d broken streams, %d crashes", ways, crashes)
			checkHash(t, c.hash, h)
		})
	}
}

// TestDecompressBrokenChild is the child process of TestDecompressBroken.
func TestDecompressBrokenChild(t *testing.T) {
	env := os.Getenv("NXZ_BROKEN")
	if env == "" {
		t.Skip("child process of TestDecompressBroken")
	}
	var i, from, to int
	_, err := fmt.Sscanf(env, "%d,%d,%d", &i, &from, &to)
	require.NoError(t, err)
	z, _, size := brokenStream(t, i)
	for n := from; n < to; n++ {
		h := newHashResult()
		decompressCall(h, breakStream(z, i, n), size)
		// Keep the coverage of the C code if the next one crashes.
		gcov.Flush()
		fmt.Fprintf(os.Stdout, "broken %d %s\n", n, h.sum())
	}
}

func findCodecCase(t testing.TB, name string) codecCase {
	for _, c := range codecCases() {
		if c.name == name {
			return c
		}
	}
	t.Fatalf("no case %q", name)
	return codecCase{}
}

// TestFiles compresses and decompresses files, with the same parts as the original game.
func TestFiles(t *testing.T) {
	dir := t.TempDir()
	src := genLZ(newRand(30), 1100000, 64, 70000, 300, 0.1)
	mname := filepath.Join(dir, "test.map")
	zname := filepath.Join(dir, "test.nxz")
	oname := filepath.Join(dir, "out.map")
	require.NoError(t, os.WriteFile(mname, src, 0644))
	require.NoError(t, CompressFile(mname, zname))
	z, err := os.ReadFile(zname)
	require.NoError(t, err)
	require.Equal(t, "47a2a8bd967e589d91ea438e342a7a92e02826f3", hashBytes(z))
	require.NoError(t, DecompressFile(zname, oname))
	out, err := os.ReadFile(oname)
	require.NoError(t, err)
	require.True(t, bytes.Equal(src, out))

	require.Error(t, CompressFile("", zname))
	require.Error(t, CompressFile(mname, ""))
	require.Error(t, CompressFile(filepath.Join(dir, "none"), zname))
	require.Error(t, DecompressFile("", oname))
	require.Error(t, DecompressFile(zname, ""))
	require.Error(t, DecompressFile(filepath.Join(dir, "none"), oname))
}

func TestFreeNil(t *testing.T) {
	compressor{}.free()
	decompressor{}.free()
}

func TestCopyMatchRejectsInvalidLengthSymbol(t *testing.T) {
	var d decompressor
	if d.copyMatch(int32(len(nxzTable1)), nil, nil, 0, nil, nil, 0, nil) {
		t.Fatal("accepted a length symbol past the table")
	}
}
