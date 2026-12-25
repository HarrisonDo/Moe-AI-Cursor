//go:build windows

package main

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"sync"
	"syscall"
	"unsafe"
)

var (
	bubbleMu    sync.Mutex
	bubbleCache = map[string]*image.RGBA{}
)

// RenderBubbleSprite uses Win32 GDI ("Microsoft YaHei UI" bold) to rasterize crisp ClearType-grade Chinese speech bubbles.
func RenderBubbleSprite(phrase string, scale float64, accent color.NRGBA) *image.RGBA {
	if phrase == "" {
		return nil
	}
	qScale := int(math.Round(scale * 10))
	key := fmt.Sprintf("%s|%d|%02X%02X%02X", phrase, qScale, accent.R, accent.G, accent.B)
	bubbleMu.Lock()
	if hit, ok := bubbleCache[key]; ok {
		bubbleMu.Unlock()
		return hit
	}
	bubbleMu.Unlock()

	fontH := maxInt(11, int(math.Round(13.0*scale)))
	maxW := maxInt(80, int(math.Round(178.0*scale)))

	hdc, _, _ := procCreateCompatibleDC.Call(0)
	if hdc == 0 {
		return nil
	}
	defer procDeleteDC.Call(hdc)

	faceName, _ := syscall.UTF16FromString("Microsoft YaHei UI")
	var lf LOGFONTW
	lf.Height = -int32(fontH)
	lf.Weight = 600 // Semibold
	lf.CharSet = 1  // DEFAULT_CHARSET
	lf.Quality = 4  // ANTIALIASED_QUALITY (clean grayscale alpha without RGB subpixel fringing)
	copy(lf.FaceName[:], faceName)

	hFont, _, _ := procCreateFontIndirectW.Call(uintptr(unsafe.Pointer(&lf)))
	if hFont == 0 {
		return nil
	}
	defer procDeleteObject.Call(hFont)
	oldFont, _, _ := procSelectObject.Call(hdc, hFont)
	defer procSelectObject.Call(hdc, oldFont)

	utf16Text, _ := syscall.UTF16FromString(phrase)
	textLen := len(utf16Text) - 1
	if textLen <= 0 {
		return nil
	}

	const dtCalc = 0x00000400 | 0x00000010 | 0x00000001 | 0x00000800 // DT_CALCRECT | DT_WORDBREAK | DT_CENTER | DT_NOPREFIX
	rc := RECT{Left: 0, Top: 0, Right: int32(maxW), Bottom: 0}
	procDrawTextW.Call(hdc, uintptr(unsafe.Pointer(&utf16Text[0])), uintptr(textLen), uintptr(unsafe.Pointer(&rc)), dtCalc)
	tw := clampInt(int(rc.Right-rc.Left), 16, maxW)
	th := clampInt(int(rc.Bottom-rc.Top), fontH, int(120*scale))

	padX := maxInt(8, int(math.Round(11*scale)))
	padY := maxInt(5, int(math.Round(6*scale)))
	bw := tw + padX*2
	bh := th + padY*2

	// Rasterize white text onto black 32-bit DIB to extract smooth grayscale alpha coverage
	var bi BITMAPINFO
	bi.Header.Size = uint32(unsafe.Sizeof(bi.Header))
	bi.Header.Width = int32(bw)
	bi.Header.Height = -int32(bh) // top-down
	bi.Header.Planes = 1
	bi.Header.BitCount = 32
	var bits unsafe.Pointer
	hBmp, _, _ := procCreateDIBSection.Call(hdc, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if hBmp == 0 || bits == nil {
		return nil
	}
	defer procDeleteObject.Call(hBmp)
	oldBmp, _, _ := procSelectObject.Call(hdc, hBmp)
	defer procSelectObject.Call(hdc, oldBmp)

	procSetBkMode.Call(hdc, 1) // TRANSPARENT
	procSetTextColor.Call(hdc, 0x00FFFFFF)
	drawRC := RECT{Left: int32(padX), Top: int32(padY), Right: int32(padX + tw), Bottom: int32(padY + th)}
	const dtDraw = 0x00000010 | 0x00000001 | 0x00000800 // DT_WORDBREAK | DT_CENTER | DT_NOPREFIX
	procDrawTextW.Call(hdc, uintptr(unsafe.Pointer(&utf16Text[0])), uintptr(textLen), uintptr(unsafe.Pointer(&drawRC)), dtDraw)
	procGdiFlush.Call()

	out := buildBubblePill(bw, bh, scale, accent)
	raw := unsafe.Slice((*byte)(bits), bw*bh*4)
	ink := color.NRGBA{28, 30, 36, 255}
	for y := 0; y < bh; y++ {
		for x := 0; x < bw; x++ {
			off := (y*bw + x) * 4
			lum := (uint32(raw[off+0]) + uint32(raw[off+1]) + uint32(raw[off+2])) / 3
			if lum > 4 {
				blendPixel(out, x, y, ink, float64(lum)/255.0)
			}
		}
	}

	bubbleMu.Lock()
	if len(bubbleCache) > 64 {
		bubbleCache = map[string]*image.RGBA{}
	}
	bubbleCache[key] = out
	bubbleMu.Unlock()
	return out
}

func buildBubblePill(bw, bh int, scale float64, accent color.NRGBA) *image.RGBA {
	margin := int(math.Ceil(3 * scale))
	W, H := bw+margin*2, bh+margin*2
	out := image.NewRGBA(image.Rect(0, 0, W, H))
	rad := math.Min(12*scale, float64(bh)*0.48)
	borderW := math.Max(1.5, 2.0*scale)
	white := color.NRGBA{255, 255, 255, 248}

	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			d := roundedBoxSDF(float64(x)+0.5, float64(y)+0.5, float64(margin), float64(margin), float64(bw), float64(bh), rad)
			if d < borderW+0.8 {
				blendPixel(out, x, y, accent, Clamp01(borderW+0.8-d))
			}
			if d < 0.7 {
				blendPixel(out, x, y, white, Clamp01(0.7-d))
			}
		}
	}
	drawSparkle4(out, float64(margin+bw)-2*scale, float64(margin)+2*scale, 3.4*scale, accent, color.NRGBA{255, 255, 255, 255})
	return out
}
