package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"math"
	"path/filepath"
	"sync"
)

// Placement holds top-down logical canvas (240 x 220, feet at (120, 162)) transform metrics.
type Placement struct {
	Img         *image.RGBA
	AnchorX     float64 // [0,1] from left
	AnchorFootY float64 // [0,1] from top
	PosX, PosY  float64 // feet position in top-down canvas units (default 120, 162)
	Width       float64
	Height      float64
	Rotation    float64 // clockwise radians in top-down screen space
	ScaleX      float64
	ScaleY      float64
	ShadowX     float64
	ShadowY     float64
	ShadowRX    float64
	ShadowRY    float64
	HeadCX      float64
	HeadCY      float64
	HeadTopY    float64
	TapX, TapY  float64
}

var (
	stickerMu    sync.Mutex
	stickerCache = map[string]*image.RGBA{}
)

func loadCustomSticker(s Style, store *StorePaths) *image.RGBA {
	if s.ImageFile == "" {
		return nil
	}
	key := s.ImageFile + "|" + s.Outline + "|" + string(rune(int(s.OutlineWidth*10)))
	stickerMu.Lock()
	if hit, ok := stickerCache[key]; ok {
		stickerMu.Unlock()
		return hit
	}
	stickerMu.Unlock()

	p := filepath.Join(store.Root, s.ImageFile)
	img, err := decodeRGBAImage(p)
	if err != nil {
		return nil
	}
	if s.OutlineWidth > 0.04 {
		img = ApplyStickerOutline(img, ParseHexColor(s.Outline), s.OutlineWidth*4.0)
	}
	stickerMu.Lock()
	if len(stickerCache) > 24 {
		stickerCache = map[string]*image.RGBA{}
	}
	stickerCache[key] = img
	stickerMu.Unlock()
	return img
}

func ComputePlacement(a *Animator, s Style, store *StorePaths) Placement {
	t := a.T
	T := a.Time
	w := a.Phase * 2 * math.Pi
	facingLeft := -1.0
	if math.Cos(a.Heading) < 0 {
		facingLeft = 1.0
	}

	// dyUp > 0 lifts character UP (which decreases top-down Y!)
	var dx, dyUp, rotCCW float64
	sx, sy := 1.0, 1.0

	switch a.Act {
	case ActWalk:
		dyUp = math.Abs(math.Sin(w)) * 2.2
		rotCCW = math.Sin(w) * 0.035
	case ActRun:
		dyUp = math.Abs(math.Sin(w)) * 3.8
		rotCCW = facingLeft*0.045 + math.Sin(w)*0.03
		sy = 1 + math.Abs(math.Sin(w))*0.035
		sx = 2 - sy
	case ActDrag:
		dyUp = math.Abs(math.Sin(w)) * 1.8
		rotCCW = -facingLeft * 0.06
	case ActLeftPaw:
		var k float64
		if t < 0.08 {
			k = t / 0.08
		} else {
			k = math.Max(0, 1-(t-0.08)/0.32)
		}
		sy = 1 - 0.11*k
		sx = 1 + 0.09*k
		rotCCW = facingLeft * 0.09 * k
	case ActRightPaw, ActBothPaws:
		k := math.Sin(math.Min(1, t/0.44) * math.Pi)
		dyUp = k * 10
		sy = 1 + 0.08*k
		sx = 1 - 0.05*k
	case ActPurr:
		rotCCW = math.Sin(T*14) * 0.075
		dx = math.Sin(T*34) * 0.7
		sy = 1 + math.Abs(math.Sin(T*10))*0.045
		sx = 2 - sy
	case ActFall:
		if t < 0.45 {
			rotCCW = math.Sin(t*28) * 0.16
			dyUp = 4
		} else {
			settle := math.Min(1, (t-0.45)/0.4)
			sy = 1 - 0.08*settle
			sx = 1 + 0.06*settle
		}
	case ActRoll:
		bounce := math.Abs(math.Sin(a.RollAngle * 0.65))
		dyUp = bounce * 9
		rotCCW = math.Sin(a.RollAngle*0.65) * 0.14
		sy = 1 + bounce*0.07
		sx = 2 - sy
	case ActSleep:
		k := math.Min(1, t*1.8)
		breathe := math.Sin(T*1.7) * 0.025
		sy = 1 - 0.10*k + breathe
		sx = 1 + 0.06*k - breathe*0.6
		rotCCW = facingLeft * 0.05 * k
	case ActMeow:
		pop := math.Sin(math.Min(1, t/0.32) * math.Pi)
		sy = 1 + pop*0.09
		sx = 2 - sy
	case ActStretch, ActWake:
		pop := math.Sin(math.Min(1, t/0.85) * math.Pi)
		sy = 1 + pop*0.11
		sx = 2 - sy
	case ActLoading:
		rotCCW = math.Sin(T*2.6) * 0.04
	default:
		breathe := math.Sin(T*2.3) * 0.014
		sy = 1 + breathe
		sx = 1 - breathe*0.5
	}

	const feetBaseY = CanvasH - OriginY // 162.0 from top
	userScale := s.CharacterScale
	if userScale <= 0.2 {
		userScale = 1.0
	}
	rx, ry := ProjectGround(math.Cos(a.Heading)*33, math.Sin(a.Heading)*33)
	tapX := OriginX + rx
	tapY := feetBaseY - ry // y-up rx,ry -> top-down canvas

	if s.Kind == KindSpritePack {
		if atlas := LoadAtlas(s, store); atlas != nil {
			img := atlas.ImageFor(a, s)
			aspect := float64(atlas.CellW) / float64(maxInt(1, atlas.CellH))
			baseH := 108.0 * atlas.NormScale * userScale
			baseW := baseH * aspect
			shadowW := math.Min(76, math.Max(40, baseW*0.48)) * sx * (1 - math.Min(0.35, dyUp/40.0))
			charAboveFeet := baseH * atlas.HeadTopOffset * sy
			posY := feetBaseY - dyUp
			return Placement{
				Img:         img,
				AnchorX:     atlas.AnchorX,
				AnchorFootY: atlas.AnchorFootY,
				PosX:        OriginX + dx,
				PosY:        posY,
				Width:       baseW,
				Height:      baseH,
				Rotation:    -rotCCW,
				ScaleX:      sx,
				ScaleY:      sy,
				ShadowX:     OriginX + dx*0.5,
				ShadowY:     feetBaseY + 0.5,
				ShadowRX:    shadowW * 0.5,
				ShadowRY:    6.5,
				HeadCX:      OriginX + dx,
				HeadCY:      posY - charAboveFeet*0.66,
				HeadTopY:    posY - charAboveFeet,
				TapX:        tapX,
				TapY:        tapY,
			}
		}
	}

	// Fallback / Custom picture sticker
	img := loadCustomSticker(s, store)
	if img == nil {
		// Fall back to default DeepSeek Maid head if no image uploaded yet
		if defAtlas := LoadAtlas(BuiltinStyles[0], store); defAtlas != nil {
			img = defAtlas.HeadPortrait(s.Outline, s.OutlineWidth)
		}
	}
	D := 86.0 * userScale
	if math.Cos(a.Heading) > 0 && s.ImageFile != "" {
		sx = -sx
	}
	posY := feetBaseY - dyUp
	return Placement{
		Img:         img,
		AnchorX:     0.5,
		AnchorFootY: 0.90,
		PosX:        OriginX + dx,
		PosY:        posY,
		Width:       D,
		Height:      D,
		Rotation:    -rotCCW,
		ScaleX:      sx,
		ScaleY:      sy,
		ShadowX:     OriginX + dx,
		ShadowY:     feetBaseY + 0.5,
		ShadowRX:    28 * userScale * math.Abs(sx),
		ShadowRY:    6.5,
		HeadCX:      OriginX + dx,
		HeadCY:      posY - D*0.58,
		HeadTopY:    posY - D*0.88,
		TapX:        tapX,
		TapY:        tapY,
	}
}

// RenderFrame draws the active AI Girl + shadow + anime VFX onto `dst` (which has size round(240*scale) x round(220*scale)).
func RenderFrame(dst *image.RGBA, scale float64, a *Animator, s Style, store *StorePaths, showGuide bool) {
	clearRGBA(dst)
	p := ComputePlacement(a, s, store)

	// 1. Soft ground shadow ellipse
	fillEllipseSoft(dst, p.ShadowX*scale, p.ShadowY*scale, p.ShadowRX*scale, p.ShadowRY*scale, color.NRGBA{0, 0, 0, 38})

	// 2. Affine-transformed chibi sprite with bilinear filtering
	if p.Img != nil && math.Abs(p.ScaleX) > 0.01 && math.Abs(p.ScaleY) > 0.01 {
		drawSpriteAffine(dst, p.Img, p.PosX*scale, p.PosY*scale, p.Width*scale, p.Height*scale, p.AnchorX, p.AnchorFootY, p.Rotation, p.ScaleX, p.ScaleY)
	}

	// 3. Anime particle VFX & Chinese speech bubbles
	drawAnimeEffects(dst, scale, a, p, s, showGuide)
}

func clearRGBA(img *image.RGBA) {
	for i := range img.Pix {
		img.Pix[i] = 0
	}
}

func drawSpriteAffine(dst, src *image.RGBA, posX, posY, dstW, dstH, anchorX, anchorY, rot, sx, sy float64) {
	sw, sh := float64(src.Bounds().Dx()), float64(src.Bounds().Dy())
	if sw < 1 || sh < 1 || dstW < 1 || dstH < 1 {
		return
	}
	// Forward transform maps local cell normalized u,v in [0,1] -> screen (x, y):
	// dx = (u - anchorX) * dstW * sx; dy = (v - anchorY) * dstH * sy
	// screenX = posX + dx*cos(rot) - dy*sin(rot)
	// screenY = posY + dx*sin(rot) + dy*cos(rot)
	c, sn := math.Cos(rot), math.Sin(rot)
	// Compute bounding box of the 4 corners on dst
	corners := [4][2]float64{
		{-anchorX * dstW * sx, -anchorY * dstH * sy},
		{(1 - anchorX) * dstW * sx, -anchorY * dstH * sy},
		{(1 - anchorX) * dstW * sx, (1 - anchorY) * dstH * sy},
		{-anchorX * dstW * sx, (1 - anchorY) * dstH * sy},
	}
	minX, minY := 1e9, 1e9
	maxX, maxY := -1e9, -1e9
	for _, pt := range corners {
		wx := posX + pt[0]*c - pt[1]*sn
		wy := posY + pt[0]*sn + pt[1]*c
		if wx < minX {
			minX = wx
		}
		if wx > maxX {
			maxX = wx
		}
		if wy < minY {
			minY = wy
		}
		if wy > maxY {
			maxY = wy
		}
	}

	b := dst.Bounds()
	x0 := clampInt(int(math.Floor(minX))-1, 0, b.Dx())
	x1 := clampInt(int(math.Ceil(maxX))+1, 0, b.Dx())
	y0 := clampInt(int(math.Floor(minY))-1, 0, b.Dy())
	y1 := clampInt(int(math.Ceil(maxY))+1, 0, b.Dy())

	invW := sw / (dstW * sx)
	invH := sh / (dstH * sy)
	ax := anchorX * sw
	ay := anchorY * sh
	swi, shi := src.Bounds().Dx(), src.Bounds().Dy()

	for py := y0; py < y1; py++ {
		ry := float64(py) + 0.5 - posY
		dRow := py * dst.Stride
		for px := x0; px < x1; px++ {
			rx := float64(px) + 0.5 - posX
			// Inverse rotate by -rot
			lx := rx*c + ry*sn
			ly := -rx*sn + ry*c
			u := lx*invW + ax - 0.5
			v := ly*invH + ay - 0.5
			if u < -0.5 || v < -0.5 || u >= sw-0.5 || v >= sh-0.5 {
				continue
			}
			r, g, bl, al := sampleBilinearPremul(src, swi, shi, u, v)
			if al == 0 {
				continue
			}
			di := dRow + px*4
			if al == 255 {
				dst.Pix[di+0] = r
				dst.Pix[di+1] = g
				dst.Pix[di+2] = bl
				dst.Pix[di+3] = 255
			} else {
				inv := 255 - uint32(al)
				dst.Pix[di+0] = uint8(uint32(r) + (uint32(dst.Pix[di+0])*inv)/255)
				dst.Pix[di+1] = uint8(uint32(g) + (uint32(dst.Pix[di+1])*inv)/255)
				dst.Pix[di+2] = uint8(uint32(bl) + (uint32(dst.Pix[di+2])*inv)/255)
				dst.Pix[di+3] = uint8(uint32(al) + (uint32(dst.Pix[di+3])*inv)/255)
			}
		}
	}
}

func sampleBilinearPremul(src *image.RGBA, w, h int, u, v float64) (r, g, b, a uint8) {
	x0 := int(math.Floor(u))
	y0 := int(math.Floor(v))
	fx := uint32((u - float64(x0)) * 256)
	fy := uint32((v - float64(y0)) * 256)
	x1 := x0 + 1
	y1 := y0 + 1

	get := func(x, y int) (uint32, uint32, uint32, uint32) {
		if x < 0 || y < 0 || x >= w || y >= h {
			return 0, 0, 0, 0
		}
		i := y*src.Stride + x*4
		return uint32(src.Pix[i+0]), uint32(src.Pix[i+1]), uint32(src.Pix[i+2]), uint32(src.Pix[i+3])
	}
	r00, g00, b00, a00 := get(x0, y0)
	r10, g10, b10, a10 := get(x1, y0)
	r01, g01, b01, a01 := get(x0, y1)
	r11, g11, b11, a11 := get(x1, y1)

	w00 := (256 - fx) * (256 - fy)
	w10 := fx * (256 - fy)
	w01 := (256 - fx) * fy
	w11 := fx * fy

	aOut := (a00*w00 + a10*w10 + a01*w01 + a11*w11) >> 16
	if aOut == 0 {
		return 0, 0, 0, 0
	}
	rOut := (r00*w00 + r10*w10 + r01*w01 + r11*w11) >> 16
	gOut := (g00*w00 + g10*w10 + g01*w01 + g11*w11) >> 16
	bOut := (b00*w00 + b10*w10 + b01*w01 + b11*w11) >> 16
	return uint8(rOut), uint8(gOut), uint8(bOut), uint8(aOut)
}

func drawAnimeEffects(dst *image.RGBA, scale float64, a *Animator, p Placement, s Style, showGuide bool) {
	t := a.T
	T := a.Time
	accent := ParseHexColor(s.Accent)
	accent2 := ParseHexColor(s.Accent2)
	white := color.NRGBA{255, 255, 255, 255}

	switch a.Act {
	case ActLeftPaw, ActRightPaw, ActBothPaws:
		dur := 0.36
		if a.Act == ActBothPaws {
			dur = 0.44
		}
		k := (t - 0.04) / dur
		if k > 0 && k < 1 {
			fade := (1 - k) * (1 - k*0.3)
			ringR := (6 + 16*k) * scale
			strokeEllipse(dst, p.TapX*scale, p.TapY*scale, ringR, ringR*0.68, 2.8*scale, withAlpha(white, 0.75*fade))
			strokeEllipse(dst, p.TapX*scale, p.TapY*scale, ringR, ringR*0.68, 1.5*scale, withAlpha(accent, 0.95*fade))
			cnt := 3
			if a.Act != ActLeftPaw {
				cnt = 5
			}
			for i := 0; i < cnt; i++ {
				ang := float64(i)/float64(cnt)*2*math.Pi + 0.4
				dist := (7 + 15*k) * scale
				qx := p.TapX*scale + math.Cos(ang)*dist
				qy := p.TapY*scale + math.Sin(ang)*dist*0.78 - 3*k*scale
				c := accent
				if i%2 == 1 {
					c = accent2
				}
				drawSparkle4(dst, qx, qy, (4.8-2.2*k)*scale, withAlpha(c, fade), withAlpha(white, fade))
			}
		}

	case ActSleep:
		if t > 0.6 {
			b := 0.5 + 0.5*math.Sin(T*1.7)
			r := (4.5 + 3.2*b) * scale
			side := 1.0
			if math.Cos(a.Heading) <= 0 {
				side = -1.0
			}
			bx := (p.HeadCX + side*14) * scale
			by := (p.HeadCY + 2 - b*2) * scale
			fillEllipseSoft(dst, bx, by, r, r, withAlpha(accent2, 0.40))
			strokeEllipse(dst, bx, by, r, r, 1.4*scale, withAlpha(white, 0.88))
			fillEllipseSoft(dst, bx-r*0.35, by-r*0.35, r*0.24, r*0.24, withAlpha(white, 0.92))
		}
		if t > 1.0 {
			for i := 0; i < 3; i++ {
				k := Frac((t-1.0)/2.6 + float64(i)/3.0)
				al := math.Min(1, k*5) * (1 - k)
				zx := (p.HeadCX + 12 + 16*k + math.Sin(k*7)*2.5) * scale
				zy := math.Max(14*scale, (p.HeadTopY+2-30*k)*scale)
				drawZGlyph(dst, zx, zy, (7+5*k)*scale, withAlpha(accent, al), withAlpha(white, al*0.95))
			}
		}

	case ActMeow:
		dur := ActMeow.Duration()
		pop := math.Min(1, t/0.14)
		out := math.Max(0, (t-(dur-0.26))/0.26)
		al := math.Min(1, pop*1.4) * (1 - out)
		if al > 0.03 {
			drawSpeechBubble(dst, scale, s.ActivePhrase(a.TalkSeed), p.HeadCX, p.HeadTopY, a.Heading, accent, al)
		}

	case ActPurr:
		for i := 0; i < 4; i++ {
			k := t/1.45 - float64(i)*0.16
			if k <= 0 || k >= 1 {
				continue
			}
			side := -1.0
			if i%2 == 0 {
				side = 1.0
			}
			fade := 1 - k*k
			hx := (p.HeadCX + side*(16+float64(i)*4.5) + math.Sin(k*8)*2.2) * scale
			hy := math.Max(12*scale, (p.HeadTopY+10-30*k)*scale)
			if i == 2 {
				drawSparkle4(dst, hx, hy, 4.8*scale, withAlpha(accent2, fade), withAlpha(white, fade))
			} else {
				drawHeart(dst, hx, hy, (5.2+float64(i%2)*1.4)*scale, withAlpha(accent, fade), withAlpha(white, fade))
			}
		}
		if t > 0.12 && t < 1.75 {
			al := math.Min(1, (t-0.12)/0.15) * math.Min(1, (1.75-t)/0.25)
			drawSpeechBubble(dst, scale, s.ActivePhrase(a.TalkSeed), p.HeadCX, p.HeadTopY, a.Heading, accent, al)
		}

	case ActFall:
		fade := math.Min(1, t*4) * math.Min(1, math.Max(0, (2.4-t)*3.5))
		if fade > 0.03 {
			gold := color.NRGBA{245, 158, 11, 255}
			for i := 0; i < 4; i++ {
				g := float64(i)/4.0*2*math.Pi + T*4.6
				sx := (p.HeadCX + math.Cos(g)*22) * scale
				sy := math.Max(12*scale, (p.HeadTopY+4+math.Sin(g)*6.5)*scale)
				c := gold
				if i%2 == 1 {
					c = accent
				}
				drawSparkle4(dst, sx, sy, 4.4*scale, withAlpha(c, fade), withAlpha(white, fade))
			}
			dropCol := color.NRGBA{56, 189, 248, 255}
			fillEllipseSoft(dst, (p.HeadCX+21)*scale, (p.HeadCY-6+math.Min(6, t*4))*scale, 3.2*scale, 4.8*scale, withAlpha(dropCol, fade))
		}

	case ActLoading:
		for i := 0; i < 3; i++ {
			g := T*3.2 + float64(i)*(2*math.Pi/3)
			sx := (p.HeadCX + math.Cos(g)*18) * scale
			sy := math.Max(10*scale, (p.HeadTopY-4+math.Sin(g)*4.5)*scale)
			c := accent2
			rad := 3.0 * scale
			if i == 0 {
				c = accent
				rad = 4.2 * scale
			}
			drawSparkle4(dst, sx, sy, rad, withAlpha(c, 0.9), withAlpha(white, 0.9))
		}
	}

	if showGuide {
		gazeAng := a.Heading
		if a.HasGaze {
			gazeAng = a.GazeHeading
		}
		activeIdx := DirectionIndex(gazeAng)
		rx, ry := 54*scale, 22*scale
		strokeEllipse(dst, p.PosX*scale, p.PosY*scale, rx, ry, 1.2*scale, withAlpha(accent, 0.30))
		for i := 0; i < 16; i++ {
			cw := float64(i) / 16.0 * 2 * math.Pi
			qx := p.PosX*scale + math.Sin(cw)*rx
			qy := p.PosY*scale - math.Cos(cw)*ry
			if i == activeIdx {
				fillEllipseSoft(dst, qx, qy, 4.2*scale, 4.2*scale, white)
				fillEllipseSoft(dst, qx, qy, 3.2*scale, 3.2*scale, accent)
			} else {
				fillEllipseSoft(dst, qx, qy, 1.7*scale, 1.7*scale, withAlpha(accent, 0.48))
			}
		}
	}
}

func drawSpeechBubble(dst *image.RGBA, scale float64, phrase string, headCX, headTopY, heading float64, accent color.NRGBA, alpha float64) {
	badge := RenderBubbleSprite(phrase, scale, accent)
	if badge == nil {
		return
	}
	bw, bh := float64(badge.Bounds().Dx()), float64(badge.Bounds().Dy())
	side := -1.0
	if math.Cos(heading) > 0.15 {
		side = 1.0
	}
	cx := math.Min(math.Max(headCX*scale+side*14*scale, bw*0.5+4*scale), float64(dst.Bounds().Dx())-bw*0.5-4*scale)
	cy := math.Max(bh*0.5+3*scale, headTopY*scale-bh*0.5-8*scale)

	// Cute thought-tail dots pointing down to character head
	tx := cx + math.Max(-bw*0.3, math.Min(bw*0.3, (headCX*scale-cx)*0.5))
	white := color.NRGBA{255, 255, 255, 255}
	for _, d := range [][2]float64{{cy + bh*0.5 + 2.5*scale, 3.2 * scale}, {cy + bh*0.5 + 7.2*scale, 2.0 * scale}} {
		fillEllipseSoft(dst, tx, d[0], d[1]+1.2*scale, d[1]+1.2*scale, withAlpha(accent, alpha))
		fillEllipseSoft(dst, tx, d[0], d[1], d[1], withAlpha(white, alpha))
	}

	blitPremulAlpha(dst, badge, int(math.Round(cx-bw*0.5)), int(math.Round(cy-bh*0.5)), alpha)
}

func blitPremulAlpha(dst, src *image.RGBA, ox, oy int, alpha float64) {
	if alpha <= 0.01 {
		return
	}
	aScale := uint32(Clamp01(alpha) * 256)
	sw, sh := src.Bounds().Dx(), src.Bounds().Dy()
	dw, dh := dst.Bounds().Dx(), dst.Bounds().Dy()
	for y := 0; y < sh; y++ {
		dy := oy + y
		if dy < 0 || dy >= dh {
			continue
		}
		sRow := y * src.Stride
		dRow := dy * dst.Stride
		for x := 0; x < sw; x++ {
			dx := ox + x
			if dx < 0 || dx >= dw {
				continue
			}
			si := sRow + x*4
			sa := (uint32(src.Pix[si+3]) * aScale) >> 8
			if sa == 0 {
				continue
			}
			sr := (uint32(src.Pix[si+0]) * aScale) >> 8
			sg := (uint32(src.Pix[si+1]) * aScale) >> 8
			sb := (uint32(src.Pix[si+2]) * aScale) >> 8
			di := dRow + dx*4
			inv := 255 - sa
			dst.Pix[di+0] = uint8(sr + (uint32(dst.Pix[di+0])*inv)/255)
			dst.Pix[di+1] = uint8(sg + (uint32(dst.Pix[di+1])*inv)/255)
			dst.Pix[di+2] = uint8(sb + (uint32(dst.Pix[di+2])*inv)/255)
			dst.Pix[di+3] = uint8(sa + (uint32(dst.Pix[di+3])*inv)/255)
		}
	}
}

func withAlpha(c color.NRGBA, a float64) color.NRGBA {
	c.A = uint8(Clamp01(a) * float64(c.A))
	return c
}

func blendPixel(dst *image.RGBA, x, y int, c color.NRGBA, cov float64) {
	if x < 0 || y < 0 || x >= dst.Bounds().Dx() || y >= dst.Bounds().Dy() || cov <= 0 {
		return
	}
	sa := uint32(Clamp01(cov) * float64(c.A))
	if sa == 0 {
		return
	}
	sr := (uint32(c.R) * sa) / 255
	sg := (uint32(c.G) * sa) / 255
	sb := (uint32(c.B) * sa) / 255
	i := y*dst.Stride + x*4
	inv := 255 - sa
	dst.Pix[i+0] = uint8(sr + (uint32(dst.Pix[i+0])*inv)/255)
	dst.Pix[i+1] = uint8(sg + (uint32(dst.Pix[i+1])*inv)/255)
	dst.Pix[i+2] = uint8(sb + (uint32(dst.Pix[i+2])*inv)/255)
	dst.Pix[i+3] = uint8(sa + (uint32(dst.Pix[i+3])*inv)/255)
}

func fillEllipseSoft(dst *image.RGBA, cx, cy, rx, ry float64, col color.NRGBA) {
	if rx < 0.5 || ry < 0.5 || col.A == 0 {
		return
	}
	x0 := int(math.Floor(cx - rx - 1.5))
	x1 := int(math.Ceil(cx + rx + 1.5))
	y0 := int(math.Floor(cy - ry - 1.5))
	y1 := int(math.Ceil(cy + ry + 1.5))
	for y := y0; y <= y1; y++ {
		ny := (float64(y) + 0.5 - cy) / ry
		for x := x0; x <= x1; x++ {
			nx := (float64(x) + 0.5 - cx) / rx
			d := math.Hypot(nx, ny)
			cov := Clamp01((1.0 - d) * math.Min(rx, ry))
			if cov > 0 {
				blendPixel(dst, x, y, col, cov)
			}
		}
	}
}

func strokeEllipse(dst *image.RGBA, cx, cy, rx, ry, width float64, col color.NRGBA) {
	if rx < 0.5 || ry < 0.5 || col.A == 0 {
		return
	}
	hw := width * 0.5
	x0 := int(math.Floor(cx - rx - hw - 2))
	x1 := int(math.Ceil(cx + rx + hw + 2))
	y0 := int(math.Floor(cy - ry - hw - 2))
	y1 := int(math.Ceil(cy + ry + hw + 2))
	avgR := math.Sqrt(rx * ry)
	for y := y0; y <= y1; y++ {
		ny := (float64(y) + 0.5 - cy) / ry
		for x := x0; x <= x1; x++ {
			nx := (float64(x) + 0.5 - cx) / rx
			distPx := math.Abs(math.Hypot(nx, ny)-1.0) * avgR
			cov := Clamp01(hw + 0.6 - distPx)
			if cov > 0 {
				blendPixel(dst, x, y, col, cov)
			}
		}
	}
}

func drawSparkle4(dst *image.RGBA, cx, cy, r float64, col, halo color.NRGBA) {
	if r < 1 {
		return
	}
	ir := int(math.Ceil(r + 2.5))
	for dy := -ir; dy <= ir; dy++ {
		for dx := -ir; dx <= ir; dx++ {
			ax, ay := math.Abs(float64(dx))/r, math.Abs(float64(dy))/r
			// L^0.55 astroid star SDF
			d := math.Pow(ax, 0.58) + math.Pow(ay, 0.58)
			if d <= 1.28 {
				blendPixel(dst, int(cx)+dx, int(cy)+dy, halo, Clamp01((1.28-d)*4.5))
			}
			if d <= 1.0 {
				blendPixel(dst, int(cx)+dx, int(cy)+dy, col, Clamp01((1.0-d)*5.0))
			}
		}
	}
}

func drawHeart(dst *image.RGBA, cx, cy, r float64, col, halo color.NRGBA) {
	ir := int(math.Ceil(r * 1.6))
	for dy := -ir; dy <= ir; dy++ {
		for dx := -ir; dx <= ir; dx++ {
			x := float64(dx) / r
			y := -float64(dy)/r + 0.15
			// Implicit heart curve: (x^2 + y^2 - 0.8)^3 - x^2 * y^3 <= 0
			a := x*x + y*y - 0.85
			val := a*a*a - x*x*y*y*y
			if val < 0.35 {
				blendPixel(dst, int(cx)+dx, int(cy)+dy, halo, Clamp01((0.35-val)*3.5))
			}
			if val < 0.0 {
				blendPixel(dst, int(cx)+dx, int(cy)+dy, col, Clamp01(-val*5.0+0.4))
			}
		}
	}
}

func drawZGlyph(dst *image.RGBA, cx, cy, size float64, col, halo color.NRGBA) {
	h := size * 0.5
	w := size * 0.42
	drawSegment := func(x0, y0, x1, y1, rad float64, c color.NRGBA) {
		minX := int(math.Floor(math.Min(x0, x1) - rad - 1))
		maxX := int(math.Ceil(math.Max(x0, x1) + rad + 1))
		minY := int(math.Floor(math.Min(y0, y1) - rad - 1))
		maxY := int(math.Ceil(math.Max(y0, y1) + rad + 1))
		vx, vy := x1-x0, y1-y0
		l2 := vx*vx + vy*vy
		for py := minY; py <= maxY; py++ {
			for px := minX; px <= maxX; px++ {
				t := 0.0
				if l2 > 1e-4 {
					t = Clamp01(((float64(px)-x0)*vx + (float64(py)-y0)*vy) / l2)
				}
				d := math.Hypot(float64(px)-(x0+vx*t), float64(py)-(y0+vy*t))
				if d < rad+0.7 {
					blendPixel(dst, px, py, c, Clamp01(rad+0.7-d))
				}
			}
		}
	}
	segs := [3][4]float64{
		{cx - w, cy - h, cx + w, cy - h},
		{cx + w, cy - h, cx - w, cy + h},
		{cx - w, cy + h, cx + w, cy + h},
	}
	for _, sg := range segs {
		drawSegment(sg[0], sg[1], sg[2], sg[3], math.Max(1.8, size*0.22), halo)
	}
	for _, sg := range segs {
		drawSegment(sg[0], sg[1], sg[2], sg[3], math.Max(1.0, size*0.12), col)
	}
}

// RenderPropBadge renders the 68x68 desktop throwable toy (Rice Bowl, "区" Plaque, Dragon Orb, etc.).
func RenderPropBadge(dst *image.RGBA, prop PropKind, accentHex, accent2Hex string, spin float64) {
	clearRGBA(dst)
	w, h := dst.Bounds().Dx(), dst.Bounds().Dy()
	cx, cy := float64(w)*0.5, float64(h)*0.5
	scale := float64(w) / 68.0
	accent := ParseHexColor(accentHex)
	accent2 := ParseHexColor(accent2Hex)
	white := color.NRGBA{255, 255, 255, 255}

	// Ground shadow
	fillEllipseSoft(dst, cx, float64(h)-11*scale, 18*scale, 5.2*scale, color.NRGBA{0, 0, 0, 42})

	// White sticker rim + gradient badge
	r := 20.0 * scale
	fillEllipseSoft(dst, cx, cy-1*scale, r+2.5*scale, r+2.5*scale, white)
	fillEllipseSoft(dst, cx, cy-1*scale, r, r, accent)
	fillEllipseSoft(dst, cx-3*scale, cy-5*scale, r*0.72, r*0.65, withAlpha(accent2, 0.65))

	switch prop {
	case PropRiceBowl:
		// Fluffy white rice mound + blue porcelain bowl
		fillEllipseSoft(dst, cx, cy-4*scale, 12.5*scale, 8.5*scale, white)
		fillEllipseSoft(dst, cx, cy-8*scale, 8.5*scale, 5.5*scale, white)
		fillHalfBowl(dst, cx, cy-1*scale, 13.5*scale, 11.5*scale, color.NRGBA{29, 78, 216, 255})
	case PropSignBoard:
		// Wooden plaque with 「区」
		badge := RenderBubbleSprite("区", scale*1.25, color.NRGBA{146, 64, 14, 255})
		if badge != nil {
			blitPremulAlpha(dst, badge, int(cx)-badge.Bounds().Dx()/2, int(cy-1*scale)-badge.Bounds().Dy()/2, 1.0)
		}
	default:
		drawSparkle4(dst, cx, cy-1*scale, 11*scale, white, accent2)
		_ = spin
	}
}

func fillHalfBowl(dst *image.RGBA, cx, cy, rx, ry float64, col color.NRGBA) {
	x0, x1 := int(cx-rx-2), int(cx+rx+2)
	y0, y1 := int(cy), int(cy+ry+2)
	for y := y0; y <= y1; y++ {
		ny := (float64(y) - cy) / ry
		for x := x0; x <= x1; x++ {
			nx := (float64(x) - cx) / rx
			d := math.Hypot(nx, ny)
			if d <= 1.05 {
				blendPixel(dst, x, y, col, Clamp01((1.05-d)*6))
			}
		}
	}
}

// ResizeSquare scales any RGBA image into an NxN square icon with bilinear smoothing.
func ResizeSquare(src *image.RGBA, n int) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, n, n))
	if src == nil || n <= 0 {
		return out
	}
	sw, sh := src.Bounds().Dx(), src.Bounds().Dy()
	k := math.Min(float64(n)/float64(sw), float64(n)/float64(sh)) * 0.96
	dw, dh := float64(sw)*k, float64(sh)*k
	drawSpriteAffine(out, src, float64(n)*0.5, float64(n)*0.5, dw, dh, 0.5, 0.5, 0, 1, 1)
	return out
}

// BuildAppIconRGBA renders a rounded-square gradient app icon (matching macOS Still.appIcon) for .ico & tray.
func BuildAppIconRGBA(s Style, store *StorePaths, px int) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, px, px))
	acc1 := ParseHexColor(s.Accent)
	acc2 := ParseHexColor(s.Accent2)
	margin := float64(px) * 0.07
	rad := float64(px) * 0.22

	for y := 0; y < px; y++ {
		t := float64(y) / float64(maxInt(1, px-1))
		cr := uint8(float64(acc2.R)*(1-t) + float64(acc1.R)*t)
		cg := uint8(float64(acc2.G)*(1-t) + float64(acc1.G)*t)
		cb := uint8(float64(acc2.B)*(1-t) + float64(acc1.B)*t)
		for x := 0; x < px; x++ {
			d := roundedBoxSDF(float64(x)+0.5, float64(y)+0.5, margin, margin, float64(px)-margin*2, float64(px)-margin*2, rad)
			if d < 0.8 {
				cov := Clamp01(0.8 - d)
				blendPixel(out, x, y, color.NRGBA{cr, cg, cb, 255}, cov)
			}
		}
	}
	fillEllipseSoft(out, float64(px)*0.5, float64(px)*0.52, float64(px)*0.32, float64(px)*0.32, color.NRGBA{255, 255, 255, 48})

	var head *image.RGBA
	if atlas := LoadAtlas(s, store); atlas != nil {
		head = atlas.HeadPortrait("FFFFFF", 1.1)
	}
	if head != nil {
		box := float64(px) * 0.74
		k := math.Min(box/float64(head.Bounds().Dx()), box/float64(head.Bounds().Dy()))
		drawSpriteAffine(out, head, float64(px)*0.5, float64(px)*0.54, float64(head.Bounds().Dx())*k, float64(head.Bounds().Dy())*k, 0.5, 0.5, 0, 1, 1)
	}
	return out
}

func roundedBoxSDF(px, py, x, y, w, h, r float64) float64 {
	cx, cy := x+w*0.5, y+h*0.5
	qx := math.Abs(px-cx) - (w*0.5 - r)
	qy := math.Abs(py-cy) - (h*0.5 - r)
	out := math.Hypot(math.Max(qx, 0), math.Max(qy, 0))
	in := math.Min(math.Max(qx, qy), 0)
	return out + in - r
}

// EncodeICO packages multi-resolution PNG-compressed icons (256, 64, 32, 16) into a valid Windows .ico file.
func EncodeICO(s Style, store *StorePaths) ([]byte, error) {
	sizes := []int{256, 64, 32, 16}
	pngBlobs := make([][]byte, len(sizes))
	for i, sz := range sizes {
		img := BuildAppIconRGBA(s, store, sz)
		var b bytes.Buffer
		if err := png.Encode(&b, img); err != nil {
			return nil, err
		}
		pngBlobs[i] = b.Bytes()
	}

	var out bytes.Buffer
	// ICONDIR header (6 bytes)
	_ = binary.Write(&out, binary.LittleEndian, uint16(0))
	_ = binary.Write(&out, binary.LittleEndian, uint16(1)) // 1 = ICO
	_ = binary.Write(&out, binary.LittleEndian, uint16(len(sizes)))

	offset := uint32(6 + 16*len(sizes))
	for i, sz := range sizes {
		wByte := uint8(sz)
		if sz >= 256 {
			wByte = 0
		}
		out.WriteByte(wByte)
		out.WriteByte(wByte)
		out.WriteByte(0)
		out.WriteByte(0)
		_ = binary.Write(&out, binary.LittleEndian, uint16(1))  // planes
		_ = binary.Write(&out, binary.LittleEndian, uint16(32)) // bpp
		_ = binary.Write(&out, binary.LittleEndian, uint32(len(pngBlobs[i])))
		_ = binary.Write(&out, binary.LittleEndian, offset)
		offset += uint32(len(pngBlobs[i]))
	}
	for _, blob := range pngBlobs {
		out.Write(blob)
	}
	return out.Bytes(), nil
}
