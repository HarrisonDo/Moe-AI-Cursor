package main

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"

	_ "golang.org/x/image/webp"
)

type PetManifest struct {
	ID                  string `json:"id,omitempty"`
	DisplayName         string `json:"displayName,omitempty"`
	Description         string `json:"description,omitempty"`
	SpriteVersionNumber int    `json:"spriteVersionNumber,omitempty"`
	SpritesheetPath     string `json:"spritesheetPath,omitempty"`
}

type AtlasRow int

const (
	RowIdle     AtlasRow = 0
	RowRunRight AtlasRow = 1
	RowRunLeft  AtlasRow = 2
	RowWaving   AtlasRow = 3
	RowJumping  AtlasRow = 4
	RowFailed   AtlasRow = 5
	RowWaiting  AtlasRow = 6
	RowWorking  AtlasRow = 7
	RowReview   AtlasRow = 8
	RowLookA    AtlasRow = 9
	RowLookB    AtlasRow = 10
)

type SpriteAtlas struct {
	PackID            string
	Cols, Rows        int
	CellW, CellH      int
	HasLookDirections bool
	// AnchorX in [0,1] from left; AnchorFootY in [0,1] from TOP of cell (since Go image.RGBA is top-down!).
	AnchorX       float64
	AnchorFootY   float64
	NormScale     float64
	HeadTopOffset float64 // fraction of cell height from AnchorFootY up to top of head

	rowCounts    []int
	rawFrames    [][]*image.RGBA
	headCropRect image.Rectangle

	mu            sync.Mutex
	outlinedCache map[string]*image.RGBA
	mirrorCache   map[int]*image.RGBA
}

var (
	atlasMu       sync.Mutex
	atlasRegistry = map[string]*SpriteAtlas{}
)

func InvalidateAtlasCache() {
	atlasMu.Lock()
	atlasRegistry = map[string]*SpriteAtlas{}
	atlasMu.Unlock()
}

func LoadAtlas(s Style, store *StorePaths) *SpriteAtlas {
	if s.Kind != KindSpritePack || s.PackID == "" {
		return nil
	}
	key := fmt.Sprintf("%v:%s", s.IsCustomPack, s.PackID)
	atlasMu.Lock()
	if hit, ok := atlasRegistry[key]; ok {
		atlasMu.Unlock()
		return hit
	}
	atlasMu.Unlock()

	dir := store.ResolvePackFolder(s.PackID, s.IsCustomPack)
	if dir == "" {
		return nil
	}
	sheetPath := ResolveSpritesheetPath(dir)
	if sheetPath == "" {
		return nil
	}
	atlas, err := decodeSpriteAtlas(s.PackID, sheetPath, dir)
	if err != nil {
		return nil
	}
	atlasMu.Lock()
	if len(atlasRegistry) > 16 {
		atlasRegistry = map[string]*SpriteAtlas{}
	}
	atlasRegistry[key] = atlas
	atlasMu.Unlock()
	return atlas
}

func ResolveSpritesheetPath(dir string) string {
	manifestPath := filepath.Join(dir, "pet.json")
	if b, err := os.ReadFile(manifestPath); err == nil {
		var m PetManifest
		if json.Unmarshal(b, &m) == nil && m.SpritesheetPath != "" {
			cand := filepath.Join(dir, m.SpritesheetPath)
			if info, err := os.Stat(cand); err == nil && !info.IsDir() {
				return cand
			}
		}
	}
	for _, name := range []string{"spritesheet.webp", "spritesheet.png", "atlas.webp", "atlas.png"} {
		cand := filepath.Join(dir, name)
		if info, err := os.Stat(cand); err == nil && !info.IsDir() {
			return cand
		}
	}
	return ""
}

func decodeRGBAImage(path string) (*image.RGBA, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}
	if rgba, ok := img.(*image.RGBA); ok && rgba.Rect.Min.X == 0 && rgba.Rect.Min.Y == 0 {
		return rgba, nil
	}
	b := img.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(out, out.Bounds(), img, b.Min, draw.Src)
	return out, nil
}

func decodeSpriteAtlas(packID, sheetPath, dir string) (*SpriteAtlas, error) {
	sheet, err := decodeRGBAImage(sheetPath)
	if err != nil {
		return nil, err
	}
	W, H := sheet.Bounds().Dx(), sheet.Bounds().Dy()
	if W < 64 || H < 64 {
		return nil, fmt.Errorf("spritesheet too small: %dx%d", W, H)
	}

	var manifestVer int
	if b, err := os.ReadFile(filepath.Join(dir, "pet.json")); err == nil {
		var m PetManifest
		if json.Unmarshal(b, &m) == nil {
			manifestVer = m.SpriteVersionNumber
		}
	}
	ratio := float64(H) / float64(W)
	var cols, rows int
	var hasLook bool
	switch {
	case manifestVer == 2 || ratio > 1.35:
		cols, rows, hasLook = 8, 11, true
	case manifestVer == 1 || (ratio > 1.05 && W >= 512):
		cols, rows, hasLook = 8, 9, false
	default:
		cols, rows, hasLook = 1, 1, false
	}

	cw, ch := W/cols, H/rows
	if cols > 1 {
		cleanMarginalBleed(sheet, cols, rows, cw, ch)
	}

	frames := make([][]*image.RGBA, rows)
	counts := make([]int, rows)
	stepX := maxInt(1, cw/48)
	stepY := maxInt(1, ch/52)

	for r := 0; r < rows; r++ {
		frames[r] = make([]*image.RGBA, cols)
		lastNonEmpty := -1
		for c := 0; c < cols; c++ {
			x0, y0 := c*cw, r*ch
			opaque := 0
			for y := y0; y < y0+ch; y += stepY {
				rowOff := y * sheet.Stride
				for x := x0; x < x0+cw; x += stepX {
					if sheet.Pix[rowOff+x*4+3] > 18 {
						opaque++
					}
				}
			}
			if opaque >= 4 || (r == 0 && c == 0) {
				cell := image.NewRGBA(image.Rect(0, 0, cw, ch))
				for ly := 0; ly < ch; ly++ {
					srcOff := (y0+ly)*sheet.Stride + x0*4
					dstOff := ly * cell.Stride
					copy(cell.Pix[dstOff:dstOff+cw*4], sheet.Pix[srcOff:srcOff+cw*4])
				}
				frames[r][c] = cell
				lastNonEmpty = c
			}
		}
		minCnt := 0
		if r == 0 {
			minCnt = 1
		}
		counts[r] = maxInt(minCnt, lastNonEmpty+1)
	}

	// Measure idle frame (0, 0) bounding box in top-down cell coordinates
	idle0 := frames[0][0]
	minX, maxX, minY, maxY := cw, 0, ch, 0
	for y := 0; y < ch; y++ {
		rowOff := y * idle0.Stride
		for x := 0; x < cw; x++ {
			if idle0.Pix[rowOff+x*4+3] > 20 {
				if x < minX {
					minX = x
				}
				if x > maxX {
					maxX = x
				}
				if y < minY {
					minY = y
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}
	if minX > maxX || minY > maxY {
		minX, maxX, minY, maxY = 0, cw-1, 0, ch-1
	}

	bw := float64(maxInt(32, maxX-minX+1))
	bh := float64(maxInt(32, maxY-minY+1))
	centerX := math.Min(0.65, math.Max(0.35, float64(minX+maxX)*0.5/float64(cw)))
	footYFromTop := math.Min(1.0, math.Max(0.62, float64(maxY+1)/float64(ch)))
	normScale := math.Min(1.32, math.Max(0.92, math.Min(192.0/bh, 198.0/bw)))
	headTopOff := math.Min(1.0, math.Max(0.55, footYFromTop-float64(minY)/float64(ch)))

	// Smart head portrait crop (skips top full-width speech banner if baked into idle0, e.g. deepseek-sign)
	headTopY := minY
	upperCheckEnd := minInt(ch, minY+int(bh*0.42))
	maxUpperW := 0
	for y := minY; y < upperCheckEnd; y++ {
		lx, rx := cw, -1
		rowOff := y * idle0.Stride
		for x := minX; x <= maxX; x++ {
			if idle0.Pix[rowOff+x*4+3] > 24 {
				if x < lx {
					lx = x
				}
				if x > rx {
					rx = x
				}
			}
		}
		if rx >= lx && rx-lx+1 > maxUpperW {
			maxUpperW = rx - lx + 1
		}
	}
	if float64(maxUpperW) > float64(cw)*0.91 && bh > float64(ch)*0.85 {
		bestY := minY + int(bh*0.36)
		bestW := cw
		for y := minY + int(bh*0.24); y < minInt(ch, minY+int(bh*0.48)); y++ {
			cnt := 0
			rowOff := y * idle0.Stride
			for x := minX; x <= maxX; x++ {
				if idle0.Pix[rowOff+x*4+3] > 24 {
					cnt++
				}
			}
			if cnt < bestW {
				bestW = cnt
				bestY = y
			}
		}
		headTopY = bestY
	}

	effBH := float64(maxInt(48, maxY-headTopY+1))
	headSpan := maxInt(int(effBH*0.58), minInt(cw, ch)*2/5)
	headYEnd := minInt(ch, headTopY+headSpan)
	var sumX, weight float64
	for y := headTopY; y < headYEnd; y++ {
		rowOff := y * idle0.Stride
		for x := minX; x <= maxX; x++ {
			a := float64(idle0.Pix[rowOff+x*4+3])
			if a > 24 {
				sumX += float64(x) * a
				weight += a
			}
		}
	}
	faceCX := float64(minX+maxX) * 0.5
	if weight > 0 {
		faceCX = sumX / weight
	}
	side := minInt(minInt(cw, ch), maxInt(int(float64(headSpan)*1.10), 72))
	cropX := clampInt(int(math.Round(faceCX-float64(side)*0.5)), 0, cw-side)
	cropY := clampInt(int(math.Round(float64(headTopY)-float64(side)*0.04)), 0, ch-side)

	return &SpriteAtlas{
		PackID:            packID,
		Cols:              cols,
		Rows:              rows,
		CellW:             cw,
		CellH:             ch,
		HasLookDirections: hasLook,
		AnchorX:           centerX,
		AnchorFootY:       footYFromTop,
		NormScale:         normScale,
		HeadTopOffset:     headTopOff,
		rowCounts:         counts,
		rawFrames:         frames,
		headCropRect:      image.Rect(cropX, cropY, cropX+side, cropY+side),
		outlinedCache:     map[string]*image.RGBA{},
		mirrorCache:       map[int]*image.RGBA{},
	}, nil
}

func cleanMarginalBleed(sheet *image.RGBA, cols, rows, cw, ch int) {
	marginL := maxInt(12, cw/5)
	marginR := cw - marginL
	n := cw * ch
	visited := make([]uint8, n)
	queue := make([]int, n)

	for r := 0; r < rows; r++ {
		y0 := r * ch
		for c := 0; c < cols; c++ {
			x0 := c * cw
			for i := range visited {
				visited[i] = 0
			}
			head, tail := 0, 0
			for ly := 0; ly < ch; ly++ {
				rowOff := (y0+ly)*sheet.Stride + x0*4
				lBase := ly * cw
				for lx := marginL; lx < marginR; lx++ {
					if sheet.Pix[rowOff+lx*4+3] > 12 {
						visited[lBase+lx] = 1
						queue[tail] = lBase + lx
						tail++
					}
				}
			}
			if tail == 0 {
				continue
			}
			for head < tail {
				cur := queue[head]
				head++
				cy, cx := cur/cw, cur%cw
				ny0, ny1 := maxInt(0, cy-2), minInt(ch-1, cy+2)
				nx0, nx1 := maxInt(0, cx-2), minInt(cw-1, cx+2)
				for ny := ny0; ny <= ny1; ny++ {
					lRow := ny * cw
					pRow := (y0+ny)*sheet.Stride + x0*4
					for nx := nx0; nx <= nx1; nx++ {
						idx := lRow + nx
						if visited[idx] == 0 && sheet.Pix[pRow+nx*4+3] > 8 {
							visited[idx] = 1
							queue[tail] = idx
							tail++
						}
					}
				}
			}
			for ly := 0; ly < ch; ly++ {
				pRow := (y0+ly)*sheet.Stride + x0*4
				lRow := ly * cw
				for lx := 0; lx < cw; lx++ {
					if visited[lRow+lx] == 0 {
						pIdx := pRow + lx*4
						if sheet.Pix[pIdx+3] > 0 {
							sheet.Pix[pIdx] = 0
							sheet.Pix[pIdx+1] = 0
							sheet.Pix[pIdx+2] = 0
							sheet.Pix[pIdx+3] = 0
						}
					}
				}
			}
		}
	}
}

func (a *SpriteAtlas) FrameCount(r AtlasRow) int {
	if int(r) < 0 || int(r) >= len(a.rowCounts) {
		return 0
	}
	return a.rowCounts[int(r)]
}

func DirectionIndex(heading float64) int {
	cw := math.Atan2(math.Cos(heading), math.Sin(heading))
	if cw < 0 {
		cw += 2 * math.Pi
	}
	return int(math.Round(cw/(2*math.Pi)*16.0)) % 16
}

func (a *SpriteAtlas) SelectCell(anim *Animator, gazeEnabled bool) (row, col int, mirror bool) {
	if a.Rows == 1 {
		return 0, 0, math.Cos(anim.Heading) < 0
	}
	pick := func(r AtlasRow, idx int) (int, int, bool) {
		n := a.FrameCount(r)
		if n <= 0 {
			return 0, 0, false
		}
		c := clampInt(idx, 0, n-1)
		if a.rawFrames[int(r)][c] == nil {
			c = 0
		}
		return int(r), c, false
	}
	loop := func(r AtlasRow, prog float64) (int, int, bool) {
		n := a.FrameCount(r)
		if n <= 0 {
			return 0, 0, false
		}
		return pick(r, int(Frac(prog)*float64(n))%n)
	}

	gazeAng := anim.Heading
	if anim.HasGaze {
		gazeAng = anim.GazeHeading
	}

	switch anim.Act {
	case ActGaze:
		if a.HasLookDirections {
			idx := DirectionIndex(gazeAng)
			return 9 + idx/8, idx % 8, false
		}
		return loop(RowIdle, anim.Time*0.85)

	case ActIdle:
		if gazeEnabled && a.HasLookDirections && anim.IdleSeconds < 1.35 {
			idx := DirectionIndex(gazeAng)
			r, c := 9+idx/8, idx%8
			if r < a.Rows && a.rawFrames[r][c] != nil {
				return r, c, false
			}
		}
		return a.idleBlinkCell(anim.Time)

	case ActWalk, ActRun:
		right := math.Cos(anim.Heading) >= -0.05
		if right && a.FrameCount(RowRunRight) > 0 {
			return loop(RowRunRight, anim.Phase)
		} else if !right && a.FrameCount(RowRunLeft) > 0 {
			return loop(RowRunLeft, anim.Phase)
		} else if a.FrameCount(RowRunRight) > 0 {
			r, c, _ := loop(RowRunRight, anim.Phase)
			return r, c, !right
		}
		return loop(RowIdle, anim.Phase)

	case ActLeftPaw:
		n := maxInt(1, a.FrameCount(RowWaving))
		if anim.Held {
			return pick(RowWaving, minInt(1, n-1))
		}
		k := Clamp01(anim.T / ActLeftPaw.Duration())
		return pick(RowWaving, minInt(n-1, int(k*float64(n))))

	case ActRightPaw, ActBothPaws:
		n := maxInt(1, a.FrameCount(RowJumping))
		if anim.Held {
			return pick(RowJumping, minInt(2, n-1))
		}
		dur := anim.Act.Duration()
		if dur <= 0 {
			dur = 0.48
		}
		k := Clamp01(anim.T / dur)
		return pick(RowJumping, minInt(n-1, int(k*float64(n))))

	case ActDrag:
		if a.FrameCount(RowWorking) > 0 {
			return loop(RowWorking, anim.Phase*0.9)
		}
		if math.Cos(anim.Heading) >= 0 {
			return loop(RowRunRight, anim.Phase)
		}
		return loop(RowRunLeft, anim.Phase)

	case ActRoll:
		if a.FrameCount(RowJumping) > 0 {
			return loop(RowJumping, math.Abs(anim.RollAngle)*0.22)
		}
		return loop(RowWaving, anim.Time*1.8)

	case ActPurr:
		if a.FrameCount(RowWaving) > 0 {
			return loop(RowWaving, anim.Time*1.6)
		}
		return a.idleBlinkCell(anim.Time)

	case ActFall:
		n := maxInt(1, a.FrameCount(RowFailed))
		k := Clamp01(anim.T / 1.4)
		return pick(RowFailed, minInt(n-1, int(k*float64(n))))

	case ActLoading:
		if a.FrameCount(RowReview) > 0 {
			return loop(RowReview, anim.Time*0.95)
		}
		if a.FrameCount(RowWorking) > 0 {
			return loop(RowWorking, anim.Time*1.1)
		}
		return a.idleBlinkCell(anim.Time)

	case ActSit:
		if a.FrameCount(RowWaiting) > 0 {
			return loop(RowWaiting, anim.Time*0.85)
		}
		return a.idleBlinkCell(anim.Time)

	case ActStretch, ActWake:
		dur := anim.Act.Duration()
		if dur <= 0 {
			dur = 1.0
		}
		k := Clamp01(anim.T / dur)
		if k < 0.55 && a.FrameCount(RowJumping) > 0 {
			nj := a.FrameCount(RowJumping)
			return pick(RowJumping, minInt(nj-1, int((k/0.55)*float64(nj))))
		} else if a.FrameCount(RowWaving) > 0 {
			nw := a.FrameCount(RowWaving)
			q := (k - 0.55) / 0.45
			return pick(RowWaving, minInt(nw-1, int(q*float64(nw))))
		}
		return a.idleBlinkCell(anim.Time)

	case ActSleep:
		nw := a.FrameCount(RowWaiting)
		if nw >= 2 {
			return pick(RowWaiting, nw-1)
		}
		return pick(RowIdle, minInt(2, maxInt(0, a.FrameCount(RowIdle)-1)))

	case ActMeow:
		if a.FrameCount(RowWaving) > 0 {
			return loop(RowWaving, anim.T*1.35)
		}
		return a.idleBlinkCell(anim.Time)
	}
	return a.idleBlinkCell(anim.Time)
}

func (a *SpriteAtlas) idleBlinkCell(timeSec float64) (int, int, bool) {
	n := maxInt(1, a.FrameCount(RowIdle))
	weights := []float64{0.42, 0.11, 0.11, 0.14, 0.14, 0.34, 0.45, 0.30}
	if n < len(weights) {
		weights = weights[:n]
	}
	total := 0.0
	for _, w := range weights {
		total += w
	}
	if total < 0.2 {
		total = 0.2
	}
	rem := Frac(timeSec/total) * total
	for i, w := range weights {
		if rem <= w {
			if a.rawFrames[0][i] != nil {
				return 0, i, false
			}
			return 0, 0, false
		}
		rem -= w
	}
	return 0, 0, false
}

func (a *SpriteAtlas) ImageFor(anim *Animator, s Style) *image.RGBA {
	r, c, m := a.SelectCell(anim, s.GazeTracking)
	return a.FrameImage(r, c, m, s.Outline, s.OutlineWidth)
}

func (a *SpriteAtlas) FrameImage(row, col int, mirror bool, outlineHex string, outlineWidth float64) *image.RGBA {
	if row < 0 || row >= a.Rows || col < 0 || col >= a.Cols {
		return nil
	}
	base := a.rawFrames[row][col]
	if base == nil {
		base = a.rawFrames[0][0]
	}
	if base == nil {
		return nil
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	if mirror {
		mKey := row*16 + col
		if hit, ok := a.mirrorCache[mKey]; ok {
			base = hit
		} else {
			flipped := flipHorizontalRGBA(base)
			a.mirrorCache[mKey] = flipped
			base = flipped
		}
	}

	if outlineWidth <= 0.04 {
		return base
	}
	qW := int(math.Round(outlineWidth * 10))
	key := fmt.Sprintf("%d:%d:%v:%s:%d", row, col, mirror, strings.ToUpper(outlineHex), qW)
	if hit, ok := a.outlinedCache[key]; ok {
		return hit
	}
	if len(a.outlinedCache) > 110 {
		a.outlinedCache = map[string]*image.RGBA{}
	}
	outlined := ApplyStickerOutline(base, ParseHexColor(outlineHex), outlineWidth*2.8)
	a.outlinedCache[key] = outlined
	return outlined
}

func (a *SpriteAtlas) HeadPortrait(outlineHex string, outlineWidth float64) *image.RGBA {
	idle0 := a.rawFrames[0][0]
	if idle0 == nil {
		return nil
	}
	r := a.headCropRect
	cropped := image.NewRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
	draw.Draw(cropped, cropped.Bounds(), idle0, r.Min, draw.Src)
	if outlineWidth > 0.05 {
		return ApplyStickerOutline(cropped, ParseHexColor(outlineHex), outlineWidth*2.4)
	}
	return cropped
}

func flipHorizontalRGBA(src *image.RGBA) *image.RGBA {
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		sRow := y * src.Stride
		dRow := y * dst.Stride
		for x := 0; x < w; x++ {
			si := sRow + x*4
			di := dRow + (w-1-x)*4
			dst.Pix[di+0] = src.Pix[si+0]
			dst.Pix[di+1] = src.Pix[si+1]
			dst.Pix[di+2] = src.Pix[si+2]
			dst.Pix[di+3] = src.Pix[si+3]
		}
	}
	return dst
}

// ApplyStickerOutline generates a smooth 16-tap 2D sticker outline around any RGBA sprite.
func ApplyStickerOutline(src *image.RGBA, col color.NRGBA, radius float64) *image.RGBA {
	pad := int(math.Ceil(radius)) + 2
	sw, sh := src.Bounds().Dx(), src.Bounds().Dy()
	dw, dh := sw+pad*2, sh+pad*2
	alphaMask := make([]uint16, dw*dh)

	const taps = 16
	offsets := make([][2]int, 0, taps)
	seen := map[[2]int]bool{}
	for i := 0; i < taps; i++ {
		ang := float64(i) / float64(taps) * 2 * math.Pi
		ox := int(math.Round(math.Cos(ang) * radius))
		oy := int(math.Round(math.Sin(ang) * radius))
		k := [2]int{ox, oy}
		if !seen[k] {
			seen[k] = true
			offsets = append(offsets, k)
		}
	}

	for _, off := range offsets {
		dx0, dy0 := pad+off[0], pad+off[1]
		for y := 0; y < sh; y++ {
			sRow := y * src.Stride
			mRow := (dy0 + y) * dw
			for x := 0; x < sw; x++ {
				sa := uint16(src.Pix[sRow+x*4+3])
				if sa == 0 {
					continue
				}
				mi := mRow + dx0 + x
				// Porter-Duff over accumulation for smooth antialiased rim
				cur := alphaMask[mi]
				alphaMask[mi] = cur + sa - (cur*sa)/255
			}
		}
	}

	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	cr, cg, cb := uint32(col.R), uint32(col.G), uint32(col.B)
	for y := 0; y < dh; y++ {
		dRow := y * dst.Stride
		mRow := y * dw
		for x := 0; x < dw; x++ {
			ma := uint32(alphaMask[mRow+x])
			if ma == 0 {
				continue
			}
			if ma > 255 {
				ma = 255
			}
			di := dRow + x*4
			dst.Pix[di+0] = uint8((cr * ma) / 255)
			dst.Pix[di+1] = uint8((cg * ma) / 255)
			dst.Pix[di+2] = uint8((cb * ma) / 255)
			dst.Pix[di+3] = uint8(ma)
		}
	}

	// Composite original premultiplied sprite over outline
	for y := 0; y < sh; y++ {
		sRow := y * src.Stride
		dRow := (y + pad) * dst.Stride
		for x := 0; x < sw; x++ {
			si := sRow + x*4
			sa := uint32(src.Pix[si+3])
			if sa == 0 {
				continue
			}
			di := dRow + (x+pad)*4
			if sa == 255 {
				copy(dst.Pix[di:di+4], src.Pix[si:si+4])
				continue
			}
			inv := 255 - sa
			dst.Pix[di+0] = uint8(uint32(src.Pix[si+0]) + (uint32(dst.Pix[di+0])*inv)/255)
			dst.Pix[di+1] = uint8(uint32(src.Pix[si+1]) + (uint32(dst.Pix[di+1])*inv)/255)
			dst.Pix[di+2] = uint8(uint32(src.Pix[si+2]) + (uint32(dst.Pix[di+2])*inv)/255)
			dst.Pix[di+3] = uint8(sa + (uint32(dst.Pix[di+3])*inv)/255)
		}
	}
	return dst
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
