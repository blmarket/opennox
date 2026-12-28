package noxrender

import (
	"crypto/md5"
	"encoding/binary"
	"encoding/hex"
	"image"
	"image/png"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

var particleCases = []struct {
	name string
	opt  particleOpt
	exp  string
}{
	{
		name: "white",
		opt:  particleOpt{rad: 10, blur: 0, intens: 0xff, color: RGB{0xff, 0xff, 0xff}},
		exp:  "75a43a027168faf16e83d0bdd3ac1cb5",
	},
	{
		name: "green",
		opt:  particleOpt{rad: 10, blur: 0, intens: 0xff, color: RGB{140, 220, 80}},
		exp:  "f74b324e7d0d9765c1dfad8edb93f36e",
	},
	{
		name: "white3",
		opt:  particleOpt{rad: 10, blur: 3, intens: 0xff, color: RGB{0xff, 0xff, 0xff}},
		exp:  "bec9e6e92ea1144a923efd9e95696d68",
	},
	{
		name: "green3",
		opt:  particleOpt{rad: 10, blur: 3, intens: 0xff, color: RGB{140, 220, 80}},
		exp:  "d5c3d671e204b902aa87a6a1c6ed2e5b",
	},
	{
		name: "white32",
		opt:  particleOpt{rad: 10, blur: 32, intens: 0x80, color: RGB{0xff, 0xff, 0xff}},
		exp:  "beae093eff48cd27886df4fe1aa47d33",
	},
	{
		name: "green32",
		opt:  particleOpt{rad: 10, blur: 32, intens: 0x80, color: RGB{140, 220, 80}},
		exp:  "6b6a38d5f01360304d510fa1f74e1053",
	},
}

func TestDrawParticle(t *testing.T) {
	debug := os.Getenv("NOX_RENDER_DEBUG") == "true"
	h := md5.New()
	const outDir = ".testOut"
	if debug {
		err := os.MkdirAll(outDir, 0755)
		require.NoError(t, err)
	}
	for _, c := range particleCases {
		t.Run(c.name, func(t *testing.T) {
			img := genParticle(c.opt)
			off, sz, _ := img.Meta()
			csz := image.Point{
				X: (sz.X + off.X) * 2,
				Y: (sz.Y + off.Y) * 2,
			}
			pos := image.Pt(sz.X/2, sz.Y/2)

			pix := newBlack16(csz.X, csz.Y)
			d := newRenderData(csz.X, csz.Y)

			r := NewRender(slog.Default(), nil)
			r.SetPixBuffer(pix)
			r.SetData(d)

			r.DrawImage16(img, pos)

			if debug {
				fname := filepath.Join(outDir, "part_"+c.name+".png")
				out, err := os.Create(fname)
				require.NoError(t, err)
				defer out.Close()
				err = png.Encode(out, pix)
				require.NoError(t, err)
			}

			h.Reset()
			err := binary.Write(h, binary.LittleEndian, int32(pix.Rect.Dx()))
			require.NoError(t, err)
			err = binary.Write(h, binary.LittleEndian, int32(pix.Rect.Dy()))
			require.NoError(t, err)
			err = binary.Write(h, binary.LittleEndian, pix.Pix)
			require.NoError(t, err)

			got := hex.EncodeToString(h.Sum(nil))
			if c.exp == "" {
				t.Logf("%q", got)
				t.SkipNow()
			}
			require.Equal(t, c.exp, got)
		})
	}
}
