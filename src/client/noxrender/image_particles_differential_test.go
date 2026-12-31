package noxrender

import (
	"bytes"
	"encoding/binary"
	"image"
	"testing"

	noxcolor "github.com/opennox/libs/color"
	"github.com/stretchr/testify/require"
)

func buildRawType2Image(w, h, offX, offY int, pix16 uint16) []byte {
	var buf bytes.Buffer
	_ = binary.Write(&buf, binary.LittleEndian, uint32(w))
	_ = binary.Write(&buf, binary.LittleEndian, uint32(h))
	_ = binary.Write(&buf, binary.LittleEndian, int32(offX))
	_ = binary.Write(&buf, binary.LittleEndian, int32(offY))
	buf.WriteByte(0)
	for i := 0; i < w*h; i++ {
		_ = binary.Write(&buf, binary.LittleEndian, pix16)
	}
	return buf.Bytes()
}

// buildEncodedImage constructs an op-stream image (type 3/4/5/6/8) with width=6, height=rows.
// Each row contains:
//   - op 1 (skip 1 px)
//   - op 2 (1 u16 pixel: c2)
//   - op 7 (1 u16 pixel: c7)
//   - op 4 (material 1, 1 u8 intensity: 0xC0)
//   - op 5 (1 RGBA4444 pixel: 0x8F42)
//   - op 6 (1 u16 dummy pixel: 0x1234)
func buildEncodedImage(rows int, offX, offY int, c2, c7 uint16) []byte {
	var buf bytes.Buffer
	_ = binary.Write(&buf, binary.LittleEndian, uint32(6))
	_ = binary.Write(&buf, binary.LittleEndian, uint32(rows))
	_ = binary.Write(&buf, binary.LittleEndian, int32(offX))
	_ = binary.Write(&buf, binary.LittleEndian, int32(offY))
	buf.WriteByte(0)
	for row := 0; row < rows; row++ {
		buf.Write([]byte{1, 1}) // op 1: skip 1
		buf.Write([]byte{2, 1}) // op 2: 1 u16
		_ = binary.Write(&buf, binary.LittleEndian, c2)
		buf.Write([]byte{7, 1}) // op 7: 1 u16
		_ = binary.Write(&buf, binary.LittleEndian, c7)
		buf.Write([]byte{(1 << 4) | 4, 1, 0xC0}) // op 4: material 1, 1 u8
		buf.Write([]byte{5, 1})                  // op 5: 1 RGBA4444
		_ = binary.Write(&buf, binary.LittleEndian, uint16(0x8F42))
		buf.Write([]byte{6, 1}) // op 6: 1 u16 (no-op draw6)
		_ = binary.Write(&buf, binary.LittleEndian, uint16(0x1234))
	}
	return buf.Bytes()
}

func TestDifferentialImageDrawing(t *testing.T) {
	r, d, pix := newTestRenderer(32, 32)
	bg := noxcolor.RGB5551Color(40, 80, 120)
	c2 := uint16(noxcolor.RGB5551Color(248, 32, 16))
	c7 := uint16(0x8005) // >= len(revTable) to also cover out-of-range check in pixOpSrcColorize

	// Nil / typed-nil / unsupported type are safe no-ops.
	r.ClearScreen(bg)
	r.DrawImage16(nil, image.Pt(2, 2))
	var nilImg *Image
	r.DrawImage16(nilImg, image.Pt(2, 2))
	r.DrawImage16(NewRawImage16(1, []byte{1, 2, 3}), image.Pt(2, 2))
	require.Equal(t, uint16(bg), pix.Pix[pix.PixOffset(2, 2)])

	// Type 2/7 (nox_client_drawImg_bbb_4C7860): empty data, height trim, empty clip, partial clip, unclipped.
	r.DrawImage16(NewRawImage16(2, nil), image.Pt(2, 2))
	raw2 := NewRawImage16(2, buildRawType2Image(4, 4, 0, 0, c2))

	r.Set_dword_5d4594_3799484(4) // height -= 4 == 0 -> early return
	r.DrawImage16(raw2, image.Pt(4, 4))
	require.Equal(t, uint16(bg), pix.Pix[pix.PixOffset(4, 5)])

	r.Set_dword_5d4594_3799484(1) // height becomes 3, sets dword_5d4594_3799476
	d.SetClip(false)
	r.DrawImage16(raw2, image.Pt(4, 4))
	require.Equal(t, 4+3, r.Get_dword_5d4594_3799476())
	require.Equal(t, c2, pix.Pix[pix.PixOffset(4, 5)])
	r.Set_dword_5d4594_3799484(0)

	// Type 7 with clipping: empty intersect, partial intersect (Min shifted), full intersect.
	raw7 := NewRawImage16(7, buildRawType2Image(4, 4, 0, 0, c2))
	d.SetClip(true)
	d.SetClipRect(image.Rect(20, 20, 28, 28))
	r.DrawImage16(raw7, image.Pt(0, 0)) // empty clip
	d.SetClipRect(image.Rect(6, 6, 12, 12))
	r.ClearScreen(bg)
	r.DrawImage16(raw7, image.Pt(4, 4)) // partial clip shifts pos & data
	require.Equal(t, c2, pix.Pix[pix.PixOffset(6, 7)])

	// Type 3/4/5/6 (nox_client_drawImg_aaa_4C79F0): empty data, height trim, hook, every blend mode.
	r.DrawImage16(NewRawImage16(3, nil), image.Pt(2, 2))
	enc := NewRawImage16(4, buildEncodedImage(4, 0, 0, c2, c7))
	d.SetMaterial(1, noxcolor.RGB5551Color(0, 248, 0))
	d.SetColorMultA(Color16{R: 200, G: 180, B: 220})

	// Height trim to 0 returns early.
	r.Set_dword_5d4594_3799484(4)
	r.DrawImage16(enc, image.Pt(2, 2))
	r.Set_dword_5d4594_3799484(1)
	hookCalled := false
	r.HookImageDrawXxx = func(pos, sz image.Point) {
		hookCalled = true
		require.Equal(t, image.Pt(2, 2), pos)
		require.Equal(t, image.Pt(6, 3), sz)
	}
	d.SetClip(false)
	r.DrawImage16(enc, image.Pt(2, 2))
	require.True(t, hookCalled)
	require.Equal(t, 2+3, r.Get_dword_5d4594_3799476())
	r.HookImageDrawXxx = nil
	r.Set_dword_5d4594_3799484(0)

	// Exercise all blend modes on unclipped AND partially-clipped paths!
	modes := []blendConf{
		{alphaEnabled: false, multiply14: false, colorize17: false},
		{alphaEnabled: false, multiply14: false, colorize17: true},
		{alphaEnabled: false, multiply14: true},
		{alphaEnabled: true, multiply14: false, alpha: 0xFF},
		{alphaEnabled: true, multiply14: false, alpha: 0x80},
		{alphaEnabled: true, multiply14: false, alpha: 0x40},
		{alphaEnabled: true, multiply14: true, alpha: 0xFF, flag16: true},
		{alphaEnabled: true, multiply14: true, alpha: 0xFF, flag16: false},
		{alphaEnabled: true, multiply14: true, alpha: 0x80},
		{alphaEnabled: true, multiply14: true, alpha: 0x40},
	}
	for _, m := range modes {
		r.ClearScreen(bg)
		m.SetTo(d)
		d.SetClip(false)
		r.DrawImage16(enc, image.Pt(4, 4))
		// Pixel at (4+1, 4) was drawn by op 2 (not skipped), while (4, 4) was skipped by op 1.
		require.Equal(t, uint16(bg), pix.Pix[pix.PixOffset(4, 4)])

		// Also draw clipped inside and partially clipped (triggers nox_client_drawXxx_4C7C80).
		d.SetClip(true)
		d.SetClipRect(image.Rect(0, 0, 32, 32))
		r.DrawImage16(enc, image.Pt(4, 4)) // rc == a1a
		d.SetClipRect(image.Rect(25, 25, 30, 30))
		r.DrawImage16(enc, image.Pt(0, 0)) // a1a.Empty()
		d.SetClipRect(image.Rect(5, 5, 9, 8))
		r.DrawImage16(enc, image.Pt(4, 4)) // rc != a1a -> clipped path (op 1, 2, 4, 5, 6, 7 + left/right skip)
	}

	// Reset blend state, test interlacing on both unclipped (aaa) and clipped (drawXxx).
	(&blendConf{}).SetTo(d)
	r.ClearScreen(bg)
	r.SetInterlacing(true, 1)
	d.SetClip(false)
	r.DrawImage16(enc, image.Pt(4, 4))
	// Clipped interlacing with dy > 0 and height > 2.
	d.SetClip(true)
	d.SetClipRect(image.Rect(5, 5, 10, 8))
	r.DrawImage16(enc, image.Pt(4, 4))
	r.SetInterlacing(false, 0)

	// Clipped path (drawXxx) edge cases:
	// 1. dword_5d4594_3799484 trims height to <=0 and >0 inside drawXxx.
	// 2. height == 0 early return.
	// 3. width == 0 continue.
	// 4. interlacing with clip.Dx() > width (w > width clamp).
	// 5. xs < left and xe > right partial span clipping.
	ops := &drawOps{
		draw27: pixOpSrc,
		draw4:  r.pixOpSrcIndexed,
		draw5:  r.pixOpOver4444,
		draw6:  func(dst []uint16, src []byte, val int) ([]uint16, []byte) { return dst, src },
	}
	rawPix := buildEncodedImage(4, 0, 0, c2, c7)[17:]

	r.Set_dword_5d4594_3799484(5)
	r.nox_client_drawXxx_4C7C80(ops, rawPix, image.Pt(4, 4), 6, image.Rect(5, 5, 9, 8)) // height <= 0
	r.Set_dword_5d4594_3799484(1)
	r.nox_client_drawXxx_4C7C80(ops, rawPix, image.Pt(4, 4), 6, image.Rect(5, 5, 9, 8)) // height > 0
	require.Equal(t, 4+2, r.Get_dword_5d4594_3799476())
	r.Set_dword_5d4594_3799484(0)

	r.nox_client_drawXxx_4C7C80(ops, rawPix, image.Pt(4, 4), 6, image.Rect(5, 5, 9, 5)) // height == 0
	r.nox_client_drawXxx_4C7C80(ops, rawPix, image.Pt(4, 4), 0, image.Rect(5, 5, 9, 7)) // width <= 0

	// Interlacing with clip.Dx() > width (w > width clamp) and starting at i=0 skipped, i=1 drawn, i=2 copied.
	r.SetInterlacing(true, 1)
	r.nox_client_drawXxx_4C7C80(ops, rawPix, image.Pt(4, 4), 6, image.Rect(4, 4, 14, 8))
	r.SetInterlacing(false, 0)

	// Span of 4 pixels (op 2, n=4) clipped on both left and right (xs < left AND xe > right).
	var wideSpan bytes.Buffer
	wideSpan.Write([]byte{2, 4})
	for i := 0; i < 4; i++ {
		_ = binary.Write(&wideSpan, binary.LittleEndian, c2)
	}
	r.ClearScreen(bg)
	r.nox_client_drawXxx_4C7C80(ops, wideSpan.Bytes(), image.Pt(4, 4), 4, image.Rect(5, 4, 7, 5))
	require.Equal(t, uint16(bg), pix.Pix[pix.PixOffset(4, 4)])
	require.Equal(t, c2, pix.Pix[pix.PixOffset(5, 4)])
	require.Equal(t, c2, pix.Pix[pix.PixOffset(6, 4)])
	require.Equal(t, uint16(bg), pix.Pix[pix.PixOffset(7, 4)])

	// Type 8 (pixBlendPremult).
	var t8 bytes.Buffer
	_ = binary.Write(&t8, binary.LittleEndian, uint32(1))
	_ = binary.Write(&t8, binary.LittleEndian, uint32(1))
	_ = binary.Write(&t8, binary.LittleEndian, int32(0))
	_ = binary.Write(&t8, binary.LittleEndian, int32(0))
	t8.WriteByte(0)
	t8.Write([]byte{2, 1})
	_ = binary.Write(&t8, binary.LittleEndian, uint16(0xFFFF))
	d.SetClip(false)
	r.ClearScreen(bg)
	r.DrawImage16(NewRawImage16(8, t8.Bytes()), image.Pt(2, 2))
	require.Equal(t, uint16(noxcolor.RGB5551Color(255, 255, 255)), pix.Pix[pix.PixOffset(2, 2)])

	// Invalid draw ops panic in both unclipped (aaa) and clipped (drawXxx).
	var badOp bytes.Buffer
	_ = binary.Write(&badOp, binary.LittleEndian, uint32(1))
	_ = binary.Write(&badOp, binary.LittleEndian, uint32(1))
	_ = binary.Write(&badOp, binary.LittleEndian, int32(0))
	_ = binary.Write(&badOp, binary.LittleEndian, int32(0))
	badOp.WriteByte(0)
	badOp.Write([]byte{0x03, 1}) // invalid op 3
	badImg := NewRawImage16(3, badOp.Bytes())
	d.SetClip(false)
	require.Panics(t, func() { r.DrawImage16(badImg, image.Pt(2, 2)) })
	d.SetClip(true)
	d.SetClipRect(image.Rect(2, 2, 3, 2))
	require.Panics(t, func() { r.nox_client_drawXxx_4C7C80(ops, []byte{0x03, 1}, image.Pt(2, 2), 1, image.Rect(2, 2, 3, 3)) })

	// Negative size panics in drawOpU16, drawOpU8, pixOpSrc.
	require.Panics(t, func() { r.drawOpU16(nil, nil, -1, nil) })
	require.Panics(t, func() { r.drawOpU8(nil, nil, -1, nil) })
	require.Panics(t, func() { pixOpSrc(nil, nil, -1) })
}

func TestDifferentialParticles(t *testing.T) {
	r, d, pix := newTestRenderer(64, 64)
	defer r.Part.Free()

	// genParticle with rad == 0 returns valid empty type-8 image without panicking.
	img0 := genParticle(particleOpt{rad: 0, blur: 0, intens: 255, color: RGB{R: 255, G: 255, B: 255}})
	defer img0.Free()
	off, sz, ok := img0.Meta()
	require.True(t, ok)
	require.Equal(t, image.Pt(0, 0), sz)
	require.Equal(t, image.Pt(0, 0), off)

	// NewParticle cache miss + cache hit + DrawAt + Free.
	d.SetField262(8)
	d.SetColorInt54(RGB{R: 255, G: 128, B: 64})
	p1 := r.NewParticle(2, 0xff)
	p2 := r.NewParticle(2, 0xff)
	require.Same(t, p1, p2)

	r.ClearScreen(noxcolor.RGB5551Color(0, 0, 0))
	d.SetClip(false)
	p1.DrawAt(image.Pt(32, 32))
	require.NotEqual(t, uint16(0), pix.Pix[pix.PixOffset(32, 32)])

	// DrawGlow: disabled (no-op) vs enabled.
	r.ClearScreen(noxcolor.RGB5551Color(0, 0, 0))
	r.Part.RenderGlow = false
	r.DrawGlow(image.Pt(20, 20), noxcolor.RGB5551Color(248, 248, 248), 4, 4)
	require.Equal(t, uint16(0), pix.Pix[pix.PixOffset(20, 20)])
	r.Part.RenderGlow = true
	r.DrawGlow(image.Pt(20, 20), noxcolor.RGB5551Color(248, 248, 248), 4, 4)
	require.NotEqual(t, uint16(0), pix.Pix[pix.PixOffset(20, 20)])

	// DrawParticles49ED80: 0 points, 1 point, alpha-enabled, clip-rejected, and all octants (dx<=dy and dx>dy).
	r.ClearPoints()
	require.False(t, r.DrawParticles49ED80(0xff))
	r.AddPoint(image.Pt(10, 10))
	require.False(t, r.DrawParticles49ED80(0xff))

	// Alpha enabled draws line alpha instead of particles.
	d.SetAlphaEnabled(true)
	d.SetAlpha(0x80)
	d.SetColor2(noxcolor.RGB5551Color(248, 0, 0))
	r.AddPoint(image.Pt(10, 10))
	r.AddPoint(image.Pt(20, 15))
	require.True(t, r.DrawParticles49ED80(0xff))
	d.SetAlphaEnabled(false)

	// Clip rejected returns true without drawing.
	d.SetClip(true)
	d.SetClipRect(image.Rect(0, 0, 64, 64))
	d.SetClipRect2(image.Rect(10, 10, 50, 50))
	r.AddPoint(image.Pt(0, 0))
	r.AddPoint(image.Pt(5, 5))
	require.True(t, r.DrawParticles49ED80(0xff))

	// Particle line drawing across dx<=dy and dx>dy with both positive and negative deltas.
	d.SetField262(8) // each = 8/4 = 2 so step < each and step >= each both trigger
	d.SetColorInt54(RGB{R: 255, G: 255, B: 255})
	segs := [][2]image.Point{
		{image.Pt(20, 20), image.Pt(25, 34)}, // dx <= dy, +x, +y
		{image.Pt(25, 34), image.Pt(20, 20)}, // dx <= dy, -x, -y
		{image.Pt(20, 20), image.Pt(34, 25)}, // dx > dy, +x, +y
		{image.Pt(34, 25), image.Pt(20, 20)}, // dx > dy, -x, -y
	}
	for _, s := range segs {
		r.AddPoint(s[0])
		r.AddPoint(s[1])
		require.True(t, r.DrawParticles49ED80(0xff))
	}

	// Free individual particle and remaining cached particles via renderParticles.Free.
	p1.Free()
	r.Part.Free()
	require.Empty(t, r.Part.byOpts)
}
