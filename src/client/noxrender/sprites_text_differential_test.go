package noxrender

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/noxfont"
	"github.com/opennox/libs/noximage/pcx"
	"github.com/opennox/libs/things"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/math/fixed"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/alloc/handles"
)

type synthBagEntry struct {
	name string
	typ  byte
	data []byte
}

func writeSyntheticBag(t *testing.T, dir string, entries []synthBagEntry) (bagPath string) {
	t.Helper()
	var idx bytes.Buffer
	var bag bytes.Buffer

	for _, e := range entries {
		bag.Write(e.data)
	}
	segSize := uint32(bag.Len())

	// 24-byte uncompressed idx header (magic 0xFAEDBCEA).
	_ = binary.Write(&idx, binary.LittleEndian, uint32(0xFAEDBCEA))
	_ = binary.Write(&idx, binary.LittleEndian, segSize)
	_ = binary.Write(&idx, binary.LittleEndian, uint32(1)) // segCnt = 1
	_ = binary.Write(&idx, binary.LittleEndian, uint32(0))
	_ = binary.Write(&idx, binary.LittleEndian, uint32(0))
	_ = binary.Write(&idx, binary.LittleEndian, uint32(0))

	// Segment 0 header: 4-byte unknown, size, count.
	_ = binary.Write(&idx, binary.LittleEndian, uint32(0))
	_ = binary.Write(&idx, binary.LittleEndian, segSize)
	_ = binary.Write(&idx, binary.LittleEndian, int32(len(entries)))

	for _, e := range entries {
		idx.WriteByte(byte(len(e.name)))
		idx.WriteString(e.name)
		idx.WriteByte(e.typ)
		_ = binary.Write(&idx, binary.LittleEndian, uint32(len(e.data)))
		_ = binary.Write(&idx, binary.LittleEndian, uint32(0))
	}

	bagPath = filepath.Join(dir, "video.bag")
	idxPath := filepath.Join(dir, "video.idx")
	require.NoError(t, os.WriteFile(idxPath, idx.Bytes(), 0600))
	require.NoError(t, os.WriteFile(bagPath, bag.Bytes(), 0600))
	return bagPath
}

func writePNG(t *testing.T, path string, img image.Image) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0755))
	f, err := os.Create(path)
	require.NoError(t, err)
	defer f.Close()
	require.NoError(t, png.Encode(f, img))
}

func writeJPG(t *testing.T, path string, img image.Image) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0755))
	f, err := os.Create(path)
	require.NoError(t, err)
	defer f.Close()
	require.NoError(t, jpeg.Encode(f, img, nil))
}

func writeZip(t *testing.T, path string, files map[string][]byte) {
	t.Helper()
	f, err := os.Create(path)
	require.NoError(t, err)
	defer f.Close()
	zw := zip.NewWriter(f)
	for name, content := range files {
		w, err := zw.Create(name)
		require.NoError(t, err)
		_, err = w.Write(content)
		require.NoError(t, err)
	}
	require.NoError(t, zw.Close())
}

func encodePNGBytes(t *testing.T, img image.Image) []byte {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, img))
	return buf.Bytes()
}

func encodeJPGBytes(t *testing.T, img image.Image) []byte {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, jpeg.Encode(&buf, img, nil))
	return buf.Bytes()
}

func buildSyntheticNoxFont() []byte {
	var buf bytes.Buffer
	// Swapped "FoNt" magic -> "tNoF".
	buf.WriteString("tNoF")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(0)) // Field0
	_ = binary.Write(&buf, binary.LittleEndian, uint32(0)) // Field1
	_ = binary.Write(&buf, binary.LittleEndian, uint32(1)) // stride = 1 byte
	_ = binary.Write(&buf, binary.LittleEndian, uint32(8)) // height = 8 px
	_ = binary.Write(&buf, binary.LittleEndian, uint32(1)) // 1 range
	_ = binary.Write(&buf, binary.LittleEndian, uint32(9)) // charSz = 1 (width) + 8 (bitmap)

	// Range: '?' (63) through 'Z' (90) -> 28 glyphs.
	_ = binary.Write(&buf, binary.LittleEndian, uint32(0))  // offset
	_ = binary.Write(&buf, binary.LittleEndian, uint16(63)) // '?'
	_ = binary.Write(&buf, binary.LittleEndian, uint16(90)) // 'Z'

	for c := 63; c <= 90; c++ {
		buf.WriteByte(5) // width = 5
		for row := 0; row < 8; row++ {
			buf.WriteByte(0xF8) // 5 lit pixels
		}
	}
	return buf.Bytes()
}

func TestDifferentialSprites(t *testing.T) {
	handles.Init()
	t.Cleanup(handles.Release)
	origData := datapath.Data()
	origDebug := debugBagImages
	origWD, err := os.Getwd()
	require.NoError(t, err)
	t.Cleanup(func() {
		datapath.SetData(origData)
		debugBagImages = origDebug
		_ = os.Chdir(origWD)
	})

	// 1. Nil and raw Image methods: C, Free, String, Type, loadOverride, Pixdata, bagPixdata, Meta.
	var nilImg *Image
	require.Nil(t, nilImg.C())
	nilImg.Free()
	require.Equal(t, "<nil>", nilImg.String())
	require.Equal(t, -1, nilImg.Type())
	require.Nil(t, nilImg.loadOverride())
	require.Nil(t, nilImg.Pixdata())
	require.Nil(t, nilImg.bagPixdata())
	_, _, ok := nilImg.Meta()
	require.False(t, ok)

	rawShort := NewRawImage(3, []byte{1, 2, 3, 4})
	require.Equal(t, 3, rawShort.Type())
	require.Contains(t, rawShort.String(), "raw=[4]")
	require.Panics(t, func() { _ = rawShort.C() }) // nocgo panic
	_, _, ok = rawShort.Meta()
	require.False(t, ok) // len < 8
	rawShort.Free()

	rawMid := NewRawImage(3, make([]byte, 12))
	binary.LittleEndian.PutUint32(rawMid.raw[0:], 10)
	binary.LittleEndian.PutUint32(rawMid.raw[4:], 20)
	_, szMid, ok := rawMid.Meta()
	require.False(t, ok) // len < 16
	require.Equal(t, image.Pt(10, 20), szMid)
	// Second Pixdata call hits img.cdata cache.
	require.Len(t, rawMid.Pixdata(), 12)
	rawMid.Free()

	// Type 7 bagPixdata returns nil; Pixdata panics "cannot load" when empty; type 0x80 panics "unreachable".
	imgType7 := &Image{typ: 7}
	require.Nil(t, imgType7.bagPixdata())
	require.Nil(t, imgType7.loadOverride()) // default type in switch
	require.Panics(t, func() { _ = imgType7.Pixdata() })
	imgHighBit := &Image{typ: 0x83}
	require.Panics(t, func() { _ = imgHighBit.bagPixdata() })

	// 2. RenderSprites error paths: missing bag, truncated idx, corrupt zip.
	tmpDir := t.TempDir()
	datapath.SetData(tmpDir)

	var rsErr RenderSprites
	rsErr.init(slog.Default())
	require.Error(t, rsErr.readVideobag(filepath.Join(tmpDir, "missing.bag")))
	_, err = rsErr.ImageByBagSection(0, 0)
	require.Error(t, err) // bag.Open fails inside once.Do and caches b.err
	_, err = rsErr.ImageByBagSection(0, 0)
	require.Error(t, err)

	// Truncated idx header (valid 24-byte header claiming 1 segment, then EOF) -> f.Images() / f.Segments() fail.
	truncDir := t.TempDir()
	var truncIdx bytes.Buffer
	_ = binary.Write(&truncIdx, binary.LittleEndian, uint32(0xFAEDBCEA))
	_ = binary.Write(&truncIdx, binary.LittleEndian, uint32(10))
	_ = binary.Write(&truncIdx, binary.LittleEndian, uint32(1))
	_ = binary.Write(&truncIdx, binary.LittleEndian, uint32(0))
	_ = binary.Write(&truncIdx, binary.LittleEndian, uint32(0))
	_ = binary.Write(&truncIdx, binary.LittleEndian, uint32(0))
	require.NoError(t, os.WriteFile(filepath.Join(truncDir, "video.idx"), truncIdx.Bytes(), 0600))
	require.NoError(t, os.WriteFile(filepath.Join(truncDir, "video.bag"), []byte{0}, 0600))

	var rsTrunc RenderSprites
	rsTrunc.init(slog.Default())
	require.Error(t, rsTrunc.readVideobag(filepath.Join(truncDir, "video.bag")))
	datapath.SetData(truncDir)
	_, err = rsTrunc.ImageByBagSection(0, 0)
	require.Error(t, err)

	// 3. Valid synthetic bag + overrides (PNG, JPG, ZIP, materials, metadata, error cases, debug logs).
	dataDir := t.TempDir()
	validPCX := pcx.Encode(&pcx.Image{
		Image:     image.NewNRGBA(image.Rect(0, 0, 2, 2)),
		ImageMeta: pcx.ImageMeta{Type: 3, Point: image.Pt(1, 2)},
	})
	badPCX := []byte{1, 2} // too short for DecodeHeader
	writeSyntheticBag(t, dataDir, []synthBagEntry{
		{name: "spr_png.pcx", typ: 3, data: validPCX},
		{name: "spr_jpg.pcx", typ: 3, data: badPCX},
		{name: "spr_zip_png.pcx", typ: 3, data: validPCX},
		{name: "spr_zip_jpg.pcx", typ: 3, data: validPCX},
		{name: "spr_zip_bad.pcx", typ: 3, data: validPCX},
		{name: "spr_miss.pcx", typ: 3, data: validPCX},
		{name: "spr_corrupt.pcx", typ: 3, data: validPCX},
	})

	// Test corrupt video.bag.zip error path first.
	datapath.SetData(dataDir)
	require.NoError(t, os.WriteFile(filepath.Join(dataDir, "video.bag.zip"), []byte("not a zip"), 0600))
	var rsBadZip RenderSprites
	rsBadZip.init(slog.Default())
	_, err = rsBadZip.ImageByBagSection(0, 0)
	require.Error(t, err)
	require.NoError(t, os.Remove(filepath.Join(dataDir, "video.bag.zip")))

	// Test no-zip openVideoZip() + openImageMeta() with b.zip == nil.
	var rsNoZip RenderSprites
	rsNoZip.init(slog.Default())
	require.NoError(t, rsNoZip.openVideoZip())
	metaNil, err := rsNoZip.openImageMeta(filepath.Join(dataDir, "images", "nonexistent"))
	require.NoError(t, err)
	require.Nil(t, metaNil)

	// Populate images/ overrides and video.bag.zip.
	imgDir := filepath.Join(dataDir, "images")
	rgbaImg := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	rgbaImg.SetNRGBA(0, 0, color.NRGBA{R: 255, G: 0, B: 0, A: 255})
	palImg := image.NewPaletted(image.Rect(0, 0, 2, 2), color.Palette{color.Black, color.White})

	// spr_png: PNG + paletted _mat + valid JSON meta.
	writePNG(t, filepath.Join(imgDir, "spr_png.png"), rgbaImg)
	writePNG(t, filepath.Join(imgDir, "spr_png_mat.png"), palImg)
	require.NoError(t, os.WriteFile(filepath.Join(imgDir, "spr_png.json"), []byte(`{"type":3,"offs":{"X":3,"Y":4}}`), 0600))

	// spr_jpg: JPG + non-paletted _mat (triggers unexpected type log) + invalid JSON meta (triggers meta error log) + bad PCX header fallback.
	writeJPG(t, filepath.Join(imgDir, "spr_jpg.jpg"), rgbaImg)
	writePNG(t, filepath.Join(imgDir, "spr_jpg_mat.png"), rgbaImg)
	require.NoError(t, os.WriteFile(filepath.Join(imgDir, "spr_jpg.json"), []byte(`{bad json`), 0600))

	// spr_corrupt: corrupt PNG (non-IsNotExist error).
	require.NoError(t, os.WriteFile(filepath.Join(imgDir, "spr_corrupt.png"), []byte("not a png"), 0600))

	// video.bag.zip: spr_zip_png (.png + valid .json), spr_zip_jpg (.jpg + bad .json), spr_zip_bad (corrupt .png).
	writeZip(t, filepath.Join(dataDir, "video.bag.zip"), map[string][]byte{
		"spr_zip_png.png":  encodePNGBytes(t, rgbaImg),
		"spr_zip_png.json": []byte(`{"type":3}`),
		"spr_zip_jpg.jpg":  encodeJPGBytes(t, rgbaImg),
		"spr_zip_jpg.json": []byte(`{invalid`),
		"spr_zip_bad.png":  []byte("corrupt png in zip"),
	})

	// ReadVideoBag from cwd = dataDir.
	require.NoError(t, os.Chdir(dataDir))
	r := NewRender(slog.Default(), nil)
	bagSprites := r.GetBag()
	require.NoError(t, bagSprites.ReadVideoBag())
	defer func() {
		if bagSprites.zip != nil {
			_ = bagSprites.zip.Close()
		}
		bagSprites.Free()
	}()

	// C(), AsImage(), ImageByIndex(), ThingsImageRef(), ImageRef(), LoadExternalImage().
	require.Nil(t, bagSprites.AsImage(nil))
	require.Nil(t, bagSprites.AsImage(ImageHandle(handles.NewPtr()))) // unexpected handle log
	require.Nil(t, bagSprites.ThingsImageRef(nil))
	require.Nil(t, bagSprites.ThingsImageRef(&things.ImageRef{Ind: -1, Ind2: 3, Name: "ext"}))

	im0 := bagSprites.ThingsImageRef(&things.ImageRef{Ind: 0})
	require.Equal(t, bagSprites.ImageByIndex(0), im0)
	h0 := im0.C()
	require.NotNil(t, h0)
	require.Equal(t, h0, im0.C()) // cached handle
	require.Equal(t, im0, bagSprites.AsImage(h0))
	require.Contains(t, im0.String(), "idx=0")

	// Enable debugBagImages to cover all debug logging branches.
	debugBagImages = true

	// Entry 0 (spr_png): PNG override + paletted mat + json meta, then cached override on second call.
	pix0 := im0.Pixdata()
	require.NotEmpty(t, pix0)
	require.Contains(t, im0.String(), "override=")
	require.Equal(t, im0.override, im0.loadOverride()) // cached override branch

	// Second lookup of same bag section hits `else { debug = false }` via `b.seen`.
	im0Meta, err := bagSprites.ImageByBagSection(0, int(im0.bag.Offset))
	require.NoError(t, err)
	require.NotNil(t, im0Meta.Material)

	// Entry 1 (spr_jpg): JPG override + non-paletted mat + invalid json.
	im1 := bagSprites.ImageByIndex(1)
	res1, err := bagSprites.ImageByBagSection(0, int(im1.bag.Offset))
	require.NoError(t, err)
	require.Nil(t, res1.Material)

	// Now remove spr_jpg.json so it falls back to img.DecodeHeader() (which fails on badPCX with debug=true!).
	require.NoError(t, os.Remove(filepath.Join(imgDir, "spr_jpg.json")))
	delete(bagSprites.seen, bagSprites.bySect[0][int(im1.bag.Offset)])
	res1b, err := bagSprites.ImageByBagSection(0, int(im1.bag.Offset))
	require.NoError(t, err)
	require.NotNil(t, res1b)

	// Entry 2 (spr_zip_png): PNG + JSON from zip.
	im2 := bagSprites.ImageByIndex(2)
	res2, err := bagSprites.ImageByBagSection(0, int(im2.bag.Offset))
	require.NoError(t, err)
	require.NotNil(t, res2)

	// Entry 3 (spr_zip_jpg): JPG + invalid JSON from zip.
	im3 := bagSprites.ImageByIndex(3)
	res3, err := bagSprites.ImageByBagSection(0, int(im3.bag.Offset))
	require.NoError(t, err)
	require.NotNil(t, res3)

	// Entry 4 (spr_zip_bad): corrupt PNG in zip returns non-IsNotExist error.
	im4 := bagSprites.ImageByIndex(4)
	_, err = bagSprites.ImageByBagSection(0, int(im4.bag.Offset))
	require.Error(t, err)

	// Entry 5 (spr_miss): miss returns nil, nil (with debug=true), and Pixdata falls back to bag.Raw().
	im5 := bagSprites.ImageByIndex(5)
	res5, err := bagSprites.ImageByBagSection(0, int(im5.bag.Offset))
	require.NoError(t, err)
	require.Nil(t, res5)
	require.NotEmpty(t, im5.Pixdata()) // reads from bag.Raw()

	// Entry 6 (spr_corrupt): corrupt PNG on disk returns error; loadOverride logs error and falls back to bag.Raw().
	im6 := bagSprites.ImageByIndex(6)
	require.NotEmpty(t, im6.Pixdata())

	// Also test valid DecodeHeader fallback when no json exists (write PNG for spr_miss, remove nothing else).
	writePNG(t, filepath.Join(imgDir, "spr_miss.png"), rgbaImg)
	res5b, err := bagSprites.ImageByBagSection(0, int(im5.bag.Offset))
	require.NoError(t, err)
	require.Equal(t, image.Pt(1, 2), res5b.ImageMeta.Point)

	// Not-found section/offset.
	_, err = bagSprites.ImageByBagSection(99, 999)
	require.Error(t, err)

	// openImageMeta error branches:
	// 1. OS read error that is not os.IsNotExist (directory named foo.json).
	dirJson := filepath.Join(tmpDir, "isdir.json")
	require.NoError(t, os.Mkdir(dirJson, 0755))
	_, err = bagSprites.openImageMeta(filepath.Join(tmpDir, "isdir"))
	require.Error(t, err)
	// 2. Zip open error that is not os.IsNotExist (invalid fs path "/.json").
	_, err = bagSprites.openImageMeta("/")
	require.Error(t, err)

	// bagPixdata error panic when underlying bag file is truncated so img.bag.Raw() fails.
	truncBagDir := t.TempDir()
	writeSyntheticBag(t, truncBagDir, []synthBagEntry{
		{name: "short.pcx", typ: 3, data: validPCX},
	})
	require.NoError(t, os.WriteFile(filepath.Join(truncBagDir, "video.bag"), []byte{0}, 0600))
	var rsShortBag RenderSprites
	rsShortBag.init(slog.Default())
	require.NoError(t, rsShortBag.readVideobag(filepath.Join(truncBagDir, "video.bag")))
	defer rsShortBag.Free()
	require.Panics(t, func() { _ = rsShortBag.ImageByIndex(0).bagPixdata() })
}

type zeroWidthMockFace struct {
	font.Face
}

func (m *zeroWidthMockFace) GlyphAdvance(r rune) (fixed.Int26_6, bool) {
	if r == '\u200b' {
		return 0, true
	}
	if r == '\u2603' {
		return 0, false
	}
	return m.Face.GlyphAdvance(r)
}

func (m *zeroWidthMockFace) GlyphBounds(r rune) (fixed.Rectangle26_6, fixed.Int26_6, bool) {
	if r == '\u2603' {
		return fixed.Rectangle26_6{}, 0, false
	}
	return m.Face.GlyphBounds(r)
}

func (m *zeroWidthMockFace) Glyph(dot fixed.Point26_6, r rune) (image.Rectangle, image.Image, image.Point, fixed.Int26_6, bool) {
	if r == '\u2603' {
		return image.Rectangle{}, nil, image.Point{}, 0, false
	}
	return m.Face.Glyph(dot, r)
}

func TestDifferentialTextAndFonts(t *testing.T) {
	handles.Init()
	t.Cleanup(handles.Release)
	origData := datapath.Data()
	origFonts := make([]fontFile, len(noxFontFiles))
	copy(origFonts, noxFontFiles)
	hadNoText := noxflags.HasEngine(noxflags.EngineNoTextRendering)
	t.Cleanup(func() {
		datapath.SetData(origData)
		copy(noxFontFiles, origFonts)
		if hadNoText {
			noxflags.SetEngine(noxflags.EngineNoTextRendering)
		} else {
			noxflags.UnsetEngine(noxflags.EngineNoTextRendering)
		}
	})
	noxflags.UnsetEngine(noxflags.EngineNoTextRendering)

	// 1. loadFont: .ttf, .otf, .fnt, and all error paths.
	fntDir := t.TempDir()
	ttfBase := filepath.Join(fntDir, "good_ttf")
	require.NoError(t, os.WriteFile(ttfBase+".ttf", goregular.TTF, 0600))
	ttfFace, err := loadFont(ttfBase, 10)
	require.NoError(t, err)
	defer ttfFace.Close()

	otfBase := filepath.Join(fntDir, "good_otf")
	require.NoError(t, os.WriteFile(otfBase+".otf", goregular.TTF, 0600))
	otfFace, err := loadFont(otfBase, 10)
	require.NoError(t, err)
	defer otfFace.Close()

	// Directory named dir_ttf.ttf -> ifs.Open succeeds, io.ReadAll fails.
	dirBase := filepath.Join(fntDir, "dir_ttf")
	require.NoError(t, os.Mkdir(dirBase+".ttf", 0755))
	_, err = loadFont(dirBase, 10)
	require.Error(t, err)

	// Corrupt .ttf -> opentype.Parse fails.
	badTTF := filepath.Join(fntDir, "bad_ttf")
	require.NoError(t, os.WriteFile(badTTF+".ttf", []byte("not a font"), 0600))
	_, err = loadFont(badTTF, 10)
	require.Error(t, err)

	// Missing .fnt -> ifs.Open fails.
	_, err = loadFont(filepath.Join(fntDir, "missing"), 10)
	require.Error(t, err)

	// Corrupt .fnt -> noxfont.Decode fails.
	badFNT := filepath.Join(fntDir, "bad_fnt")
	require.NoError(t, os.WriteFile(badFNT+noxfont.Ext, []byte("short"), 0600))
	_, err = loadFont(badFNT, 10)
	require.Error(t, err)

	// Valid synthetic .fnt -> noxfont.Decode succeeds.
	fntBytes := buildSyntheticNoxFont()
	goodFNT := filepath.Join(fntDir, "good_fnt")
	require.NoError(t, os.WriteFile(goodFNT+noxfont.Ext, fntBytes, 0600))
	fntFace, err := loadFont(goodFNT, 10)
	require.NoError(t, err)
	defer fntFace.Close()

	// 2. RenderFonts.Load (error, lang=0, lang=6 FileAlt), Free, lookup methods.
	r, d, pix := newTestRenderer(200, 120)
	rf := r.GetFonts()

	emptyDir := t.TempDir()
	datapath.SetData(emptyDir)
	require.Error(t, rf.Load(0))

	fontDataDir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(fontDataDir, noxfont.DefaultFile+noxfont.Ext), fntBytes, 0600))
	require.NoError(t, os.WriteFile(filepath.Join(fontDataDir, noxfont.LargeFile+noxfont.Ext), fntBytes, 0600))
	require.NoError(t, os.WriteFile(filepath.Join(fontDataDir, noxfont.NumbersFile+noxfont.Ext), fntBytes, 0600))
	require.NoError(t, os.WriteFile(filepath.Join(fontDataDir, noxfont.SmallFile+noxfont.Ext), fntBytes, 0600))
	datapath.SetData(fontDataDir)

	require.NoError(t, rf.Load(0))
	require.NotNil(t, rf.DefaultFont())
	require.Equal(t, rf.DefaultFont(), rf.FontByName("DEFAULT"))
	require.Nil(t, rf.FontByName("unknown_font"))
	ptr := rf.FontPtrByName("default")
	require.NotNil(t, ptr)
	require.Nil(t, rf.FontPtrByName("unknown_font"))
	require.Equal(t, rf.DefaultFont(), rf.AsFont(ptr))
	require.Nil(t, rf.AsFont(nil))
	require.Nil(t, rf.AsFont(handles.NewPtr()))
	rf.Free()

	// lang=6 uses FileAlt (default.fnt instead of large.fnt).
	require.NoError(t, os.Remove(filepath.Join(fontDataDir, noxfont.LargeFile+noxfont.Ext)))
	require.NoError(t, rf.Load(6))
	defer rf.Free()

	// 3. Text settings & rendering.
	r.SetTextSmooting(true)
	require.True(t, r.text.smooth)
	r.SetTabWidth(32)
	require.Equal(t, 32, r.TabWidth())
	require.Equal(t, 8, r.FontHeight(nil))
	require.Equal(t, 8, r.FontHeight(fntFace))

	// Nil font height / drawString / doStringWrapped when default font is nil.
	rNoFont, _, _ := newTestRenderer(64, 64)
	require.Equal(t, 0, rNoFont.FontHeight(nil))
	require.Equal(t, 5, rNoFont.DrawString(nil, "ABC", image.Pt(5, 5)))
	require.Equal(t, 5, rNoFont.DrawStringStyle(nil, "ABC", image.Pt(5, 5)))
	require.Equal(t, 5, rNoFont.DrawStringHL(nil, "ABC", image.Pt(5, 5)))
	require.Equal(t, 5, rNoFont.drawString(nil, "ABC", image.Pt(5, 5)))
	require.Equal(t, 5, rNoFont.DrawStringWrapped(nil, "ABC", image.Rect(5, 5, 50, 50)))

	// ShouldDrawText == false early returns.
	noxflags.SetEngine(noxflags.EngineNoTextRendering)
	require.Equal(t, 7, r.DrawString(fntFace, "ABC", image.Pt(7, 7)))
	require.Equal(t, 7, r.DrawStringStyle(fntFace, "ABC", image.Pt(7, 7)))
	require.Equal(t, 7, r.DrawStringHL(fntFace, "ABC", image.Pt(7, 7)))
	require.Equal(t, 7, r.DrawStringWrapped(fntFace, "ABC", image.Rect(7, 7, 50, 50)))
	require.Equal(t, 7, r.DrawStringWrappedHL(fntFace, "ABC", image.Rect(7, 7, 50, 50)))
	require.Equal(t, 7, r.DrawStringWrappedStyle(fntFace, "ABC", image.Rect(7, 7, 50, 50)))
	noxflags.UnsetEngine(noxflags.EngineNoTextRendering)

	// DrawString, DrawStringStyle (bold + non-bold), DrawStringHL.
	d.SetTextColor(image.White)
	d.SetColor(image.Black)
	r.ClearScreen(image.Black)
	endX := r.DrawString(fntFace, "AB\r\nC", image.Pt(10, 10))
	require.Greater(t, endX, 10)
	// Confirm text pixels were rendered.
	hasLit := false
	for _, p := range pix.Pix {
		if p != 0 {
			hasLit = true
			break
		}
	}
	require.True(t, hasLit)

	r.SetBold(false)
	endPlain := r.DrawStringStyle(fntFace, "ABC", image.Pt(10, 25))
	r.SetBold(true)
	endBold := r.DrawStringStyle(fntFace, "ABC", image.Pt(10, 40))
	require.Greater(t, endBold, endPlain)

	endHL := r.DrawStringHL(fntFace, "ABC", image.Pt(10, 55))
	require.Greater(t, endHL, 10)

	// DrawStringWrapped, DrawStringWrappedHL, DrawStringWrappedStyle (bold + non-bold), SplitStringWrapped, GetStringSizeWrapped(Style).
	mock := &zeroWidthMockFace{Face: fntFace}
	require.Equal(t, 0, r.DrawStringWrapped(mock, "", image.Rect(0, 0, 50, 50)))

	// Complex text exercising: tabs, \r\n, \n, zero-width rune (\u200b), missing glyph fallback (\u2603 -> '?'),
	// word wrapping, maxH cut-off on newline AND maxH cut-off on word wrap.
	wrappedText := "AA\tBB\r\nCC\u200bDD \u2603EE FF GG HH"
	r.SetBold(false)
	r.DrawStringWrappedStyle(mock, wrappedText, image.Rect(5, 5, 45, 100))
	r.SetBold(true)
	r.DrawStringWrappedStyle(mock, wrappedText, image.Rect(5, 5, 45, 100))
	r.DrawStringWrappedHL(mock, "AA BB CC", image.Rect(5, 5, 30, 50))

	// maxH cut-off triggered on newline and on word wrap (with and without lineFnc).
	r.DrawStringWrapped(mock, "AA\nBB\nCC", image.Rect(0, 0, 100, 8))
	r.DrawStringWrapped(mock, "AA BB CC DD EE", image.Rect(0, 0, 15, 8))

	lines := r.SplitStringWrapped(mock, "AA\r\nBB CC DD EE\nFF", 20)
	require.GreaterOrEqual(t, len(lines), 3)

	// Trigger maxH cut-off with lineFnc non-nil via direct doStringWrapped.
	var cbLines []string
	r.doStringWrapped(mock, "AA\nBB\nCC", image.Rect(0, 0, 100, 8), r.advanceString, func(s string) {
		cbLines = append(cbLines, s)
	})
	require.Equal(t, []string{"AA"}, cbLines)
	cbLines = nil
	r.doStringWrapped(mock, "AA BB CC DD", image.Rect(0, 0, 15, 8), r.advanceString, func(s string) {
		cbLines = append(cbLines, s)
	})
	require.NotEmpty(t, cbLines)

	r.SetBold(false)
	szPlain := r.GetStringSizeWrappedStyle(mock, "AA BB", 100)
	r.SetBold(true)
	szBold := r.GetStringSizeWrappedStyle(mock, "AA BB", 100)
	require.Greater(t, szBold.X, szPlain.X)
	require.Equal(t, szPlain.Y, szBold.Y)

	// renderFace wrapper methods directly (including Close, Glyph, GlyphBounds, GlyphAdvance, Kern, Metrics for ok=true & ok=false).
	rfWrap := &renderFace{r: r, f: mock}
	r.text.advance = 1
	_, _, _, adv, ok := rfWrap.Glyph(fixed.P(0, 8), 'A')
	require.True(t, ok)
	require.Positive(t, adv)
	_, _, _, _, ok = rfWrap.Glyph(fixed.P(0, 8), '\u2603')
	require.False(t, ok)

	_, bAdv, ok := rfWrap.GlyphBounds('A')
	require.True(t, ok)
	require.Positive(t, bAdv)
	_, _, ok = rfWrap.GlyphBounds('\u2603')
	require.False(t, ok)

	gAdv, ok := rfWrap.GlyphAdvance('A')
	require.True(t, ok)
	require.Positive(t, gAdv)
	_, ok = rfWrap.GlyphAdvance('\u2603')
	require.False(t, ok)

	require.Equal(t, fixed.Int26_6(0), rfWrap.Kern('A', 'B'))
	require.Equal(t, fixed.I(8), rfWrap.Metrics().CapHeight)
	require.NoError(t, rfWrap.Close())
	r.text.advance = 0
}
