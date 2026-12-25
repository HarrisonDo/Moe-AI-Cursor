package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"net/http"
	"os"
)

func RunSelfTests() bool {
	ok := true
	check := func(name string, cond bool, note string) bool {
		status := "PASS"
		if !cond {
			status = "FAIL"
			ok = false
		}
		if note != "" {
			fmt.Printf("%s %s (%s)\n", status, name, note)
		} else {
			fmt.Printf("%s %s\n", status, name)
		}
		return cond
	}

	at := func(x, y float64) MouseSample { return MouseSample{X: x, Y: y} }
	run := func(secs float64, f *Follower, gen func(t float64, i int) MouseSample) map[Act]bool {
		seen := map[Act]bool{}
		steps := int(secs * 60)
		for i := 0; i < steps; i++ {
			f.Step(1.0/60.0, gen(float64(i)/60.0, i))
			seen[f.Anim.Act] = true
		}
		return seen
	}
	fresh := func() *Follower {
		f := NewFollower()
		f.Size = 0.76
		f.Jump(500, -500)
		_ = run(1.5, f, func(_ float64, _ int) MouseSample { return at(500, -500) })
		return f
	}

	// 1. Follower physics & 16 cursor states
	f := fresh()
	check("settles to idle", f.Anim.Act == ActIdle, string(f.Anim.Act))
	px, py := ProjectGround(math.Cos(f.Anim.Heading)*33, math.Sin(f.Anim.Heading)*33)
	check("anchor rests behind pointer", math.Hypot(f.PosX+px*0.76-500, f.PosY+py*0.76-(-500+1)) < 2.2, "")

	for _, tc := range []struct {
		n    string
		x, y float64
	}{
		{"right", 900, -500},
		{"left", 100, -500},
		{"up", 500, -100},
		{"down", 500, -900},
	} {
		f = fresh()
		seen := run(0.6, f, func(_ float64, _ int) MouseSample { return at(tc.x, tc.y) })
		check("runs "+tc.n, seen[ActRun], "")
		check("catches up "+tc.n, math.Hypot(f.PosX-tc.x, f.PosY-tc.y) < 48, fmt.Sprintf("gap %.0f", f.Gap))
	}

	f = fresh()
	check("slow move walks", run(1.0, f, func(t float64, _ int) MouseSample { return at(500+90*t, -500) })[ActWalk], "")
	f = fresh()
	check("left click", run(0.1, f, func(_ float64, i int) MouseSample {
		m := at(500, -500)
		if i == 2 {
			m.LeftClicks = 1
		}
		return m
	})[ActLeftPaw], "")
	f = fresh()
	check("right click", run(0.1, f, func(_ float64, i int) MouseSample {
		m := at(500, -500)
		if i == 2 {
			m.RightClicks = 1
		}
		return m
	})[ActRightPaw], "")
	f = fresh()
	check("middle click", run(0.1, f, func(_ float64, i int) MouseSample {
		m := at(500, -500)
		if i == 2 {
			m.OtherClicks = 1
		}
		return m
	})[ActBothPaws], "")
	f = fresh()
	check("drag", run(0.5, f, func(t float64, i int) MouseSample {
		m := at(500+100*t, -500)
		m.Left = true
		if i == 0 {
			m.LeftClicks = 1
		}
		return m
	})[ActDrag], "")
	f = fresh()
	check("scroll bounces", run(0.4, f, func(_ float64, _ int) MouseSample {
		m := at(500, -500)
		m.Scroll = 4
		return m
	})[ActRoll], "")
	f = fresh()
	check("volume talks", run(0.1, f, func(_ float64, i int) MouseSample {
		m := at(500, -500)
		if i == 1 {
			m.HasVolume = true
			m.Volume = 0.6
		}
		return m
	})[ActMeow], "")
	f = fresh()
	seen := run(1.6, f, func(t float64, _ int) MouseSample { return at(500+35*math.Sin(t*2*math.Pi*3), -500) })
	check("gentle shake pats/purrs", seen[ActPurr] && !seen[ActFall], "")
	f = fresh()
	seen = run(1.6, f, func(t float64, _ int) MouseSample { return at(500+150*math.Sin(t*2*math.Pi*4), -500) })
	check("hard shake gets dizzy", seen[ActFall] && !seen[ActPurr], "")
	f = fresh()
	seen = run(60, f, func(_ float64, _ int) MouseSample { return at(500, -500) })
	check("waits, then sleeps", seen[ActSit] && f.Anim.Act == ActSleep, "")

	// 2. 16-direction clockwise gaze angle mapping
	for _, dc := range []struct {
		label string
		ang   float64
		want  int
	}{
		{"up (000°)", math.Pi / 2, 0},
		{"up-right (045°)", math.Pi / 4, 2},
		{"right (090°)", 0, 4},
		{"down-right (135°)", -math.Pi / 4, 6},
		{"down (180°)", -math.Pi / 2, 8},
		{"down-left (225°)", -3 * math.Pi / 4, 10},
		{"left (270°)", math.Pi, 12},
		{"up-left (315°)", 3 * math.Pi / 4, 14},
	} {
		got := DirectionIndex(dc.ang)
		check("16-dir gaze "+dc.label, got == dc.want, fmt.Sprintf("got %d", got))
	}

	// 3. Assets: 9 built-in AI Girl WebP atlases + 11 WAV sounds + ICO generation
	tmpDir, _ := os.MkdirTemp("", "moeaicursor-win-test-*")
	defer os.RemoveAll(tmpDir)
	_ = os.Setenv("MOEAICURSOR_DIR", tmpDir)

	store := InitStorePaths()
	bank := LoadSoundBank(store.SoundsDir)
	miss := bank.Missing()
	check("all 11 anime WAV sounds loaded", len(miss) == 0, fmt.Sprintf("missing=%v", miss))
	if rawTap := bank.raw["tap"]; len(rawTap) > 100 {
		scaled := ScaleWAVVolume(rawTap, 0.35)
		check("PCM WAV volume scaler preserves header", len(scaled) == len(rawTap) && string(scaled[:4]) == "RIFF", "")
	}

	dst := image.NewRGBA(image.Rect(0, 0, 240, 220))
	anim := NewAnimator()
	anim.Act = ActMeow
	anim.T = 0.3
	packCount := 0
	for _, b := range BuiltinStyles {
		if b.Kind != KindSpritePack {
			continue
		}
		packCount++
		atlas := LoadAtlas(b, store)
		okAtlas := atlas != nil && atlas.HasLookDirections && atlas.FrameCount(RowIdle) >= 4 && atlas.FrameCount(RowRunRight) >= 6
		RenderFrame(dst, 1.0, anim, b, store, true)
		hasPixels := false
		for i := 3; i < len(dst.Pix); i += 4 {
			if dst.Pix[i] > 20 {
				hasPixels = true
				break
			}
		}
		check("Windows renderer pack "+b.ID, okAtlas && hasPixels, "")
	}
	check("9 built-in AI Girl packs verified", packCount == 9, fmt.Sprintf("%d", packCount))

	icoBytes, err := EncodeICO(BuiltinStyles[0], store)
	check("Windows multi-res .ico encoder", err == nil && len(icoBytes) > 2048, fmt.Sprintf("%d bytes", len(icoBytes)))

	// 4. Isolated persistence, Codex v2 importer & Studio local loopback server
	m := NewAppModel(store)
	m.SelectStyle("chatgpt-dragon")
	m.EditCurrent(func(s *Style) { s.Name = "我的白龙娘 Windows" })
	check("editing built-in creates personal copy", len(m.Custom) == 1 && m.Current().Name == "我的白龙娘 Windows" && BuiltinStyles[2].Name == "ChatGPT · 白发龙娘", "")

	m2 := NewAppModel(store)
	check("settings & custom styles persist across restart", len(m2.Custom) == 1 && m2.Current().Name == "我的白龙娘 Windows", "")
	m2.DeleteStyle(m2.Current().ID)
	check("deleting custom style falls back to DeepSeek Maid", len(m2.Custom) == 0 && m2.Current().ID == "deepseek-maid", "")

	signDir := store.ResolvePackFolder("deepseek-sign", false)
	if signDir != "" {
		imp, err := m2.InstallPackFromDir(signDir, "")
		check("Codex v2 folder importer works", err == nil && imp.IsCustomPack && LoadAtlas(imp, store) != nil, "")
	}

	srv, err := StartStudioServer(m2, NewAudioPlayer(bank), StudioCallbacks{})
	if check("Studio loopback HTTP server starts", err == nil && srv != nil, "") {
		resp1, err1 := http.Get(srv.URL + "/api/state")
		resp2, err2 := http.Get(srv.URL + "/api/stage_png?act=idle&t=0.2&guide=1")
		check("Studio API & live stage PNG respond 200", err1 == nil && resp1.StatusCode == 200 && err2 == nil && resp2.StatusCode == 200, "")
		if resp1 != nil {
			resp1.Body.Close()
		}
		if resp2 != nil {
			resp2.Body.Close()
		}
	}

	return ok
}

// BuildShowcaseSheet renders a 9x3 visual verification sheet using the Windows software compositor.
func BuildShowcaseSheet(store *StorePaths) *image.RGBA {
	cw, ch := 200, 192
	cols, rows := 9, 3
	out := image.NewRGBA(image.Rect(0, 0, cw*cols, ch*rows))
	draw.Draw(out, out.Bounds(), &image.Uniform{color.RGBA{242, 245, 250, 255}}, image.Point{}, draw.Src)

	cellBuf := image.NewRGBA(image.Rect(0, 0, 240, 220))
	put := func(col, row int, src *image.RGBA, cropX, cropY int) {
		r := image.Rect(col*cw, row*ch, (col+1)*cw, (row+1)*ch)
		draw.Draw(out, r, src, image.Point{X: cropX, Y: cropY}, draw.Over)
	}

	var packs []Style
	for _, b := range BuiltinStyles {
		if b.Kind == KindSpritePack {
			packs = append(packs, b)
		}
	}
	// Row 0: All 9 AI Girls idle
	for i, s := range packs {
		if i >= cols {
			break
		}
		a := NewAnimator()
		a.Act = ActIdle
		a.IdleSeconds = 2.5
		RenderFrame(cellBuf, 1.0, a, s, store, false)
		put(i, 0, cellBuf, 20, 8)
	}
	// Row 1: DeepSeek Maid 9 gaze angles + compass
	for i := 0; i < cols; i++ {
		a := NewAnimator()
		a.Act = ActIdle
		a.IdleSeconds = 0.2
		a.Heading = math.Pi/2 - float64(i)*(2*math.Pi/float64(cols))
		RenderFrame(cellBuf, 1.0, a, packs[0], store, i == 0)
		put(i, 1, cellBuf, 20, 8)
	}
	// Row 2: All 9 Windows App Icons
	for i, s := range packs {
		if i >= cols {
			break
		}
		ic := BuildAppIconRGBA(s, store, 180)
		r := image.Rect(i*cw+10, 2*ch+6, i*cw+190, 2*ch+186)
		draw.Draw(out, r, ic, image.Point{}, draw.Over)
	}
	return out
}
