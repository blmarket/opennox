package legacy

import (
	"image"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/internal/funcptr"
)

var (
	Nox_xxx_cliUpdateCameraPos_435600    func(x, y int)
	Sub_437260                           func()
	Get_nox_client_texturedFloors_154956 func() bool
	Sub_480860                           func(dst, src []uint16, w int, a4p, a5p []uint32)
	Sub_473970                           func(a1 image.Point) image.Point
	Nox_client_isConnected               func() bool
	Nox_video_inFadeTransition_44E0D0    func() int
)

func asViewportP(p unsafe.Pointer) *noxrender.Viewport {
	return (*noxrender.Viewport)(p)
}

func asViewport(p *nox_draw_viewport_t) *noxrender.Viewport {
	return asViewportP(unsafe.Pointer(p))
}

func get_nox_client_texturedFloors_154956() bool {
	return bool(Get_nox_client_texturedFloors_154956())
}

func sub_4C42A0(a1 *int2, a2 *int2, a3 *int, a4 *int) int32 {
	return GetClient().Sub4C42A0(AsPoint(unsafe.Pointer(a1)), AsPoint(unsafe.Pointer(a2)), a3, a4)
}

func sub_4C5630(a1 int, a2 int, a3 int) int {
	return GetClient().Sub4C5630(a1, a2, a3)
}

func nox_draw_getViewport_437250() *nox_draw_viewport_t {
	return (*nox_draw_viewport_t)(GetClient().Viewport().C())
}

func nox_xxx_getSomeCoods_435670(a1 *int2) {
	p := GetClient().Viewport().World.Max
	a1.field_0 = int32(p.X)
	a1.field_4 = int32(p.Y)
}

func nox_xxx_cliUpdateCameraPos_435600(x, y int) {
	Nox_xxx_cliUpdateCameraPos_435600(x, y)
}

func sub_437260() {
	Sub_437260()
}

func nox_draw_splitColor_435280(cl int16, pr, pg, pb *uint8) {
	c := noxrender.SplitColor(noxcolor.RGBA5551(cl))
	*pr = uint8(c.R)
	*pg = uint8(c.G)
	*pb = uint8(c.B)
}

func nox_draw_setMaterial_4340A0(ind, r, g, b int) {
	GetClient().R2().Data().SetMaterialRGB(ind, r, g, b)
}

func nox_draw_setMaterial_4341D0(ind, cl int) {
	GetClient().R2().Data().SetMaterial(ind, noxcolor.RGBA5551(cl))
}

func sub_434080(a1 int) {
	GetClient().R2().Data().SetField262(a1)
}

func nox_xxx_drawSetTextColor_434390(a1 int) {
	GetClient().R2().Data().SetTextColor(noxcolor.RGBA5551(a1))
}

func nox_xxx_drawSetColor_4343E0(a1 int) {
	GetClient().R2().Data().SetColor(noxcolor.RGBA5551(a1))
}

func nox_client_drawSetColor_434460(a1 int) {
	GetClient().R2().Data().SetColor2(noxcolor.RGBA5551(a1))
}

func nox_client_drawEnableAlpha_434560(a1 int) {
	GetClient().R2().Data().SetAlphaEnabled(a1 != 0)
}

func sub_4345F0(a1 int) {
	GetClient().R2().Data().SetMultiply14(a1)
}

func nox_xxx_draw_434600(a1 int) {
	GetClient().R2().Data().SetColorize17(a1)
}

func sub_434990(r, g, b int) {
	GetClient().R2().Data().SetLightColor(noxrender.RGB{
		R: r,
		G: g,
		B: b,
	})
}

func sub_4349C0(a1 *uint32) {
	arr := unsafe.Slice(a1, 3)
	GetClient().R2().Data().SetLightColor(noxrender.RGB{
		R: int(arr[0]),
		G: int(arr[1]),
		B: int(arr[2]),
	})
}

func sub_47D370(a1 int) {
	GetClient().R2().Set_dword_5d4594_3799484(a1)
}

func sub_47D400(a1 int, a2 int8) {
	GetClient().R2().SetInterlacing(a1 != 0, int(a2))
}

func sub_49F7C0_def() {
	GetClient().R2().Sub_49F7C0_def_go()
}

func nox_client_drawSetAlpha_434580(a uint8) {
	GetClient().R2().Data().SetAlpha(byte(a))
}

func nox_draw_enableTextSmoothing_43F670(v int) {
	GetClient().R2().SetTextSmooting(v != 0)
}

func nox_client_drawResetPoints_49F5A0() {
	GetClient().R2().ClearPoints()
}

func nox_client_drawAddPoint_49F500(x, y int) {
	GetClient().R2().AddPoint(image.Pt(x, y))
}

func nox_xxx_rasterPointRel_49F570(x, y int) {
	GetClient().R2().AddPointRel(image.Pt(x, y))
}

func nox_client_drawLineFromPoints_49E4B0() int {
	r := GetClient().R2()
	return bool2int(r.DrawLineFromPoints(r.Data().Color2()))
}

func sub_49E4F0(a1 int) int {
	return bool2int(GetClient().R2().DrawParticles49ED80(a1))
}

func sub_480860(a1, a2 *uint16, w int, a4, a5 *int32) {
	dst := unsafe.Slice((*uint16)(unsafe.Pointer(a1)), w)
	src := unsafe.Slice((*uint16)(unsafe.Pointer(a2)), w)
	a4p := unsafe.Slice((*uint32)(unsafe.Pointer(a4)), 3)
	a5p := unsafe.Slice((*uint32)(unsafe.Pointer(a5)), 3)
	Sub_480860(dst, src, w, a4p, a5p)
}

func nox_draw_setColorMultAndIntensityRGB_433CD0(r, g, b uint8) int {
	return int(GetClient().R2().SetColorMultAndIntensityRGB(byte(r), byte(g), byte(b)))
}

func nox_draw_set54RGB32_434040(cl int) {
	c := noxrender.SplitColor(noxcolor.RGBA5551(cl))
	GetClient().R2().Data().SetColorInt54(noxrender.RGB{
		R: int(c.R),
		G: int(c.G),
		B: int(c.B),
	})
}

func nox_draw_setColorMultAndIntensity_433E40(cl int) int {
	c := noxcolor.RGBA5551(cl).ColorNRGBA()
	return int(GetClient().R2().SetColorMultAndIntensityRGB(c.R, c.G, c.B))
}

func sub_437290() {
	GetClient().R2().SetRectFullScreen()
}

func nox_client_drawRectFilledOpaque_49CE30(a1, a2, a3, a4 int) {
	r := GetClient().R2()
	r.DrawRectFilledOpaque(a1, a2, a3, a4, r.Data().Color2())
}

func nox_client_drawRectFilledAlpha_49CF10(a1, a2, a3, a4 int) {
	GetClient().R2().DrawRectFilledAlpha(a1, a2, a3, a4)
}

func nox_client_drawBorderLines_49CC70(a1, a2, a3, a4 int) {
	r := GetClient().R2()
	r.DrawBorder(a1, a2, a3, a4, r.Data().Color2())
}

func nox_client_drawPixel_49EFA0(a1, a2 int) {
	r := GetClient().R2()
	r.DrawPixel(image.Pt(a1, a2), r.Data().Color2())
}

func nox_client_drawPoint_4B0BC0(a1, a2, a3 int) {
	r := GetClient().R2()
	r.DrawPointRad(image.Pt(a1, a2), a3, r.Data().Color2())
}

func nox_xxx_drawPointMB_499B70(a1, a2, a3 int) {
	r := GetClient().R2()
	r.DrawPoint(image.Pt(a1, a2), a3, r.Data().Color2())
}

func nox_xxx_guiFontHeightMB_43F320(fnt unsafe.Pointer) int {
	r := GetClient().R2()
	return r.FontHeight(r.GetFonts().AsFont(fnt))
}

func nox_draw_setTabWidth_43FE20(v int) int {
	old := GetClient().R2().TabWidth()
	GetClient().R2().SetTabWidth(v)
	return old
}

func nox_xxx_drawGetStringSize_43F840(font unsafe.Pointer, sp *wchar2_t, outW, outH *int32, maxW int) int {
	r := GetClient().R2()
	sz := r.GetStringSizeWrapped(r.GetFonts().AsFont(font), GoWString(sp), maxW)
	if outW != nil {
		*outW = int32(sz.X)
	}
	if outH != nil {
		*outH = int32(sz.Y)
	}
	return bool2int(sz != (image.Point{}))
}

func nox_xxx_bookGetStringSize_43FA80(font unsafe.Pointer, sp *wchar2_t, outW, outH *int32, maxW int) int {
	r := GetClient().R2()
	sz := r.GetStringSizeWrappedStyle(r.GetFonts().AsFont(font), GoWString(sp), maxW)
	if outW != nil {
		*outW = int32(sz.X)
	}
	if outH != nil {
		*outH = int32(sz.Y)
	}
	return bool2int(sz != (image.Point{}))
}

func nox_xxx_drawString_43F6E0(font unsafe.Pointer, sp *wchar2_t, x, y int) int {
	r := GetClient().R2()
	return r.DrawString(r.GetFonts().AsFont(font), GoWString(sp), image.Point{X: x, Y: y})
}

func nox_draw_drawStringHL_43F730(font unsafe.Pointer, sp *wchar2_t, x, y int) int {
	r := GetClient().R2()
	return r.DrawStringHL(r.GetFonts().AsFont(font), GoWString(sp), image.Point{X: x, Y: y})
}

func nox_xxx_drawStringWrap_43FAF0(font unsafe.Pointer, sp *wchar2_t, x, y, maxW, maxH int) int {
	r := GetClient().R2()
	return r.DrawStringWrapped(r.GetFonts().AsFont(font), GoWString(sp), image.Rect(x, y, x+maxW, y+maxH))
}

func nox_xxx_drawStringWrapHL_43FD00(font unsafe.Pointer, sp *wchar2_t, x, y, maxW, maxH int) int {
	r := GetClient().R2()
	return r.DrawStringWrappedHL(r.GetFonts().AsFont(font), GoWString(sp), image.Rect(x, y, x+maxW, y+maxH))
}

func nox_xxx_bookDrawString_43FA80_43FD80(font unsafe.Pointer, s *wchar2_t, x, y, maxW, maxH int) int {
	r := GetClient().R2()
	return r.DrawStringWrappedStyle(r.GetFonts().AsFont(font), GoWString(s), image.Rect(x, y, x+maxW, y+maxH))
}

func nox_xxx_drawStringStyle_43F7B0(font unsafe.Pointer, sp *wchar2_t, x, y int) int {
	r := GetClient().R2()
	return r.DrawStringStyle(r.GetFonts().AsFont(font), GoWString(sp), image.Point{X: x, Y: y})
}

func nox_video_drawAnimatedImageOrCursorAt_4BE6D0(a1 *ImageRef, a2 int, a3 int) {
	GetClient().Nox_video_drawAnimatedImageOrCursorAt(a1, image.Point{X: a2, Y: a3})
}

func sub_484C60(a1 float32) int {
	return client.LightRadius(float32(a1))
}

func sub_469920(p *nox_point) *int8 {
	dst := GetClient().Sub469920(AsPoint(unsafe.Pointer(p)))
	return (*int8)(unsafe.Pointer(&dst[0]))
}

func nox_video_drawCircleColored_4C3270(a1, a2, a3, a4 int) {
	GetClient().R2().DrawCircle(a1, a2, a3, noxcolor.RGBA5551(a4))
}

func nox_video_drawCircle_4B0B90(a1, a2, a3 int) {
	GetClient().R2().DrawCircle(a1, a2, a3, GetClient().R2().Data().Color2())
}

func nox_client_drawImageAt_47D2C0(img *nox_video_bag_image_t, x, y int) {
	GetClient().R2().DrawImageAt(asImage(img), image.Point{X: x, Y: y})
}

func nox_draw_imageMeta_47D5C0(img *nox_video_bag_image_t, px, py, pw, ph *uint32) int {
	if img == nil {
		return 0
	}
	if pw != nil {
		*pw = 0
	}
	if ph != nil {
		*ph = 0
	}
	off, sz, ok := asImage(img).Meta()
	if !ok {
		return 0
	}
	if px != nil {
		*px += uint32(off.X)
	}
	if py != nil {
		*py += uint32(off.Y)
	}
	if pw != nil {
		*pw = uint32(sz.X)
	}
	if ph != nil {
		*ph = uint32(sz.Y)
	}
	return 1
}

func nox_video_getImagePixdata_42FB30(img *nox_video_bag_image_t) unsafe.Pointer {
	data := asImage(img).Pixdata()
	if len(data) == 0 {
		return nil
	}
	return unsafe.Pointer(&data[0])
}

func sub_4AE6F0(cx, cy, rad, ang, ccl int) {
	GetClient().R2().DrawCircleSegment(cx, cy, rad, ang, noxcolor.RGBA5551(ccl))
}

func sub_473970(a1, a2p *int2) {
	a2 := Sub_473970(image.Pt(int(a1.field_0), int(a1.field_4)))
	a2p.field_0 = int32(a2.X)
	a2p.field_4 = int32(a2.Y)
}

func nox_client_isConnected_43C700() int {
	return bool2int(Nox_client_isConnected())
}

func nox_video_stopAllFades_44E040() {
	GetClient().Nox_video_stopAllFades44E040()
}

func nox_video_inFadeTransition_44E0D0() int {
	return Nox_video_inFadeTransition_44E0D0()
}

func nox_video_fadeInScreen_44DAB0(a1, a2 int32, fnc func()) {
	GetClient().R2().FadeInScreen(int(a1), a2 != 0, fnc)
}

func nox_video_fadeOutScreen_44DB30(a1, a2 int32, fnc func()) {
	GetClient().R2().FadeOutScreen(int(a1), a2 != 0, fnc)
}

func sub_4B6720(a1 *int2, a2, a3 int32, a4 int8) {
	GetClient().R2().DrawGlow(AsPoint(unsafe.Pointer(a1)), noxcolor.RGBA5551(a2), int(a3), int(a4))
}

func toRect(cr *nox_rect) image.Rectangle {
	return image.Rect(int(cr.min_x), int(cr.min_y), int(cr.max_x), int(cr.max_y))
}

func setRect(cr *nox_rect, r image.Rectangle) {
	cr.min_x = int32(r.Min.X)
	cr.min_y = int32(r.Min.Y)
	cr.max_x = int32(r.Max.X)
	cr.max_y = int32(r.Max.Y)
}

func Sub_437180() {
	sub_48D990((*nox_draw_viewport_t)(GetClient().Viewport().C()))
}

func Sub_476AE0(vp *noxrender.Viewport, dr *client.Drawable) {
	sub_476AE0((*nox_draw_viewport_t)(vp.C()), (*nox_drawable)(dr.C()))
}

func Nox_xxx_drawShinySpot_4C4F40(vp *noxrender.Viewport, dr *client.Drawable) {
	nox_xxx_drawShinySpot_4C4F40((*nox_draw_viewport_t)(vp.C()), (*nox_drawable)(dr.C()))
}

func Sub_499F60(p int, pos image.Point, a4 int, a5, a6, a7, a8, a9 int, a10 int) {
	sub_499F60(int32(p), int32(pos.X), int32(pos.Y), int16(a4), int8(a5), int8(a6), int8(a7), int8(a8), int8(a9), int32(a10))
}

type (
	RGBTo565Func           = funcptr.Callback[func(*uint8, *uint16) *uint16]
	RGBFrom565Func         = funcptr.Callback[func(*uint8, *uint8) *uint8]
	tileDrawFunc           = funcptr.Callback[func(p *int2, img, id uint32)]
	tileEdgeDrawFunc       = funcptr.Callback[func(a1, a2 int32) int32]
	screenParticleDrawFunc = funcptr.Callback[func(vp *noxrender.Viewport, p *nox_screenParticle) int32]
)

var (
	drawFunc480250 = funcptr.New("sub_480250", func(a1 *uint8, a2 *uint16) *uint16 {
		return sub_480250(a1, a2)
	})
	drawFunc480220 = funcptr.New("sub_480220", func(a1, a2 *uint8) *uint8 {
		return sub_480220(a1, a2)
	})
	tileDrawFuncTex = funcptr.New("nox_xxx_tileDraw_4815E0", func(p *int2, img, _ uint32) {
		_ = nox_xxx_tileDraw_4815E0(p, (*nox_video_bag_image_t)(u32Ptr(img)))
	})
	tileDrawFuncFlat = funcptr.New("sub_481770", func(p *int2, img, id uint32) {
		_ = sub_481770(p, int32(img), uint16(id))
	})
	tileEdgeDrawFuncTex = funcptr.New("nox_xxx_drawTexEdgesProbably_481900", func(a1, a2 int32) int32 {
		return int32(nox_xxx_drawTexEdgesProbably_481900((*int2)(intPtr(a1)), (*tileEdgeRef)(intPtr(a2))))
	})
	tileEdgeDrawFuncNull = funcptr.New("nullsub_8", func(a1, a2 int32) int32 {
		return nullsub_8(a1, a2)
	})
	screenParticleDrawFunc489700 *screenParticleDrawFunc
)

func init() {
	screenParticleDrawFunc489700 = funcptr.New("nox_client_screenParticleDraw_489700", func(vp *noxrender.Viewport, p *nox_screenParticle) int32 {
		return nox_client_screenParticleDraw_489700(vp, p)
	})
}

func Get_sub_480250() *RGBTo565Func {
	return drawFunc480250
}
func Get_sub_480220() *RGBFrom565Func {
	return drawFunc480220
}
func Get_nox_xxx_tileDraw_4815E0() *tileDrawFunc {
	return tileDrawFuncTex
}
func Get_nox_xxx_drawTexEdgesProbably_481900() *tileEdgeDrawFunc {
	return tileEdgeDrawFuncTex
}
func Get_sub_481770() *tileDrawFunc {
	return tileDrawFuncFlat
}
func Get_nullsub_8() *tileEdgeDrawFunc {
	return tileEdgeDrawFuncNull
}
func Sub_435120(a1 unsafe.Pointer, a2 unsafe.Pointer) {
	sub_435120((*paletteRGBXGame12)(a1), (*paletteRGBGame12)(a2))
}
func Sub_435040() {
	sub_435040()
}
func Sub_435150(a1 unsafe.Pointer, a2 unsafe.Pointer) {
	sub_435150((*paletteRGBGame12)(a1), (*paletteRGBXGame12)(a2))
}
func Nox_xxx_wndDraw_49F7F0() {
	nox_xxx_wndDraw_49F7F0()
}
func Sub_49F780(a1 int, a2 int) {
	sub_49F780(int32(a1), int32(a2))
}
func Sub_49F860() {
	sub_49F860()
}
func Nox_xxx_drawEnergyBolt_499710(a1 int, a2 int, a3 int, a4 int) {
	nox_xxx_drawEnergyBolt_499710(int32(a1), int32(a2), int16(a3), int32(a4))
}
func Nox_xxx_drawShield_499810(vp *noxrender.Viewport, dr *client.Drawable) {
	nox_xxx_drawShield_499810((*nox_draw_viewport_t)(vp.C()), (*nox_drawable)(dr.C()))
}
func Sub_474B40(dr *client.Drawable) int {
	return int(sub_474B40((*nox_drawable)(dr.C())))
}
func Sub_495BB0(dr *client.Drawable, vp *noxrender.Viewport) {
	sub_495BB0((*nox_drawable)(dr.C()), (*nox_draw_viewport_t)(vp.C()))
}
