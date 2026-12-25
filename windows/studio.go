package main

import (
	"encoding/json"
	"fmt"
	"image/png"
	"io"
	"math"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

type StudioCallbacks struct {
	OnTossProp func()
	OnPreview  func(act Act)
}

type StudioServer struct {
	Model *AppModel
	Audio *AudioPlayer
	Hooks StudioCallbacks
	Addr  string
	URL   string
}

func StartStudioServer(model *AppModel, audio *AudioPlayer, hooks StudioCallbacks) (*StudioServer, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	s := &StudioServer{
		Model: model,
		Audio: audio,
		Hooks: hooks,
		Addr:  ln.Addr().String(),
		URL:   "http://" + ln.Addr().String(),
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handleIndex)
	mux.HandleFunc("/api/state", s.handleState)
	mux.HandleFunc("/api/select", s.handleSelect)
	mux.HandleFunc("/api/settings", s.handleSettings)
	mux.HandleFunc("/api/style", s.handleStyleEdit)
	mux.HandleFunc("/api/action", s.handleAction)
	mux.HandleFunc("/api/import", s.handleImportUpload)
	mux.HandleFunc("/api/thumb/", s.handleThumb)
	mux.HandleFunc("/api/stage_png", s.handleStagePNG)

	go func() {
		_ = http.Serve(ln, mux)
	}()
	return s, nil
}

func (s *StudioServer) OpenWindow() {
	if runtime.GOOS == "windows" {
		// Prefer Microsoft Edge frameless desktop app mode (pre-installed on Windows 10/11)
		edgePaths := []string{
			filepath.Join(os.Getenv("ProgramFiles(x86)"), `Microsoft\Edge\Application\msedge.exe`),
			filepath.Join(os.Getenv("ProgramFiles"), `Microsoft\Edge\Application\msedge.exe`),
			filepath.Join(os.Getenv("LocalAppData"), `Microsoft\Edge\Application\msedge.exe`),
		}
		for _, p := range edgePaths {
			if info, err := os.Stat(p); err == nil && !info.IsDir() {
				_ = exec.Command(p, "--app="+s.URL, "--window-size=980,760").Start()
				return
			}
		}
		_ = exec.Command("rundll32", "url.dll,FileProtocolHandler", s.URL).Start()
		return
	}
	if runtime.GOOS == "darwin" {
		_ = exec.Command("open", s.URL).Start()
	}
}

func (s *StudioServer) writeStateJSON(w http.ResponseWriter, msg string) {
	settings, current, all := s.Model.Snapshot()
	type propOpt struct {
		ID    PropKind `json:"id"`
		Label string   `json:"label"`
	}
	type voiceOpt struct {
		ID    VoiceKind `json:"id"`
		Label string    `json:"label"`
	}
	type actOpt struct {
		ID    Act    `json:"id"`
		Label string `json:"label"`
	}
	var props []propOpt
	for _, p := range AllProps {
		props = append(props, propOpt{ID: p, Label: p.Label()})
	}
	var voices []voiceOpt
	for _, v := range AllVoices {
		voices = append(voices, voiceOpt{ID: v, Label: v.Label()})
	}
	var acts []actOpt
	for _, a := range AllActs {
		acts = append(acts, actOpt{ID: a, Label: a.Label()})
	}
	resp := map[string]any{
		"settings":      settings,
		"current":       current,
		"isBuiltin":     current.IsBuiltin(),
		"styles":        all,
		"props":         props,
		"voices":        voices,
		"acts":          acts,
		"launchAtLogin": IsLaunchAtLoginEnabled(),
		"message":       msg,
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(resp)
}

func (s *StudioServer) handleState(w http.ResponseWriter, r *http.Request) {
	s.writeStateJSON(w, "")
}

func (s *StudioServer) handleSelect(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ID string `json:"id"`
	}
	if json.NewDecoder(r.Body).Decode(&body) == nil && body.ID != "" {
		s.Model.SelectStyle(body.ID)
	}
	s.writeStateJSON(w, "")
}

func (s *StudioServer) handleSettings(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Enabled       *bool    `json:"enabled"`
		Size          *float64 `json:"size"`
		Opacity       *float64 `json:"opacity"`
		HidePointer   *bool    `json:"hidePointer"`
		ShowDot       *bool    `json:"showDot"`
		HideTyping    *bool    `json:"hideTyping"`
		Naps          *bool    `json:"naps"`
		Sounds        *bool    `json:"sounds"`
		SoundVolume   *float64 `json:"soundVolume"`
		LaunchAtLogin *bool    `json:"launchAtLogin"`
	}
	if json.NewDecoder(r.Body).Decode(&body) == nil {
		s.Model.UpdateSettings(func(st *Settings) {
			if body.Enabled != nil {
				st.Enabled = *body.Enabled
			}
			if body.Size != nil {
				st.Size = math.Max(36, math.Min(150, *body.Size))
			}
			if body.Opacity != nil {
				st.Opacity = math.Max(0.3, math.Min(1.0, *body.Opacity))
			}
			if body.HidePointer != nil {
				st.HidePointer = *body.HidePointer
			}
			if body.ShowDot != nil {
				st.ShowDot = *body.ShowDot
			}
			if body.HideTyping != nil {
				st.HideTyping = *body.HideTyping
			}
			if body.Naps != nil {
				st.Naps = *body.Naps
			}
			if body.Sounds != nil {
				st.Sounds = *body.Sounds
			}
			if body.SoundVolume != nil {
				st.SoundVolume = Clamp01(*body.SoundVolume)
			}
		})
		if body.LaunchAtLogin != nil {
			_ = SetLaunchAtLogin(*body.LaunchAtLogin)
		}
	}
	s.writeStateJSON(w, "")
}

func (s *StudioServer) handleStyleEdit(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name           *string        `json:"name"`
		Subtitle       *string        `json:"subtitle"`
		Kind           *CharacterKind `json:"kind"`
		GazeTracking   *bool          `json:"gazeTracking"`
		CharacterScale *float64       `json:"characterScale"`
		Outline        *string        `json:"outline"`
		OutlineWidth   *float64       `json:"outlineWidth"`
		Prop           *PropKind      `json:"prop"`
		Voice          *VoiceKind     `json:"voice"`
		Accent         *string        `json:"accent"`
		Accent2        *string        `json:"accent2"`
		Word           *string        `json:"word"`
	}
	if json.NewDecoder(r.Body).Decode(&body) == nil {
		s.Model.EditCurrent(func(st *Style) {
			if body.Name != nil {
				st.Name = *body.Name
			}
			if body.Subtitle != nil {
				st.Subtitle = *body.Subtitle
			}
			if body.Kind != nil {
				st.Kind = *body.Kind
			}
			if body.GazeTracking != nil {
				st.GazeTracking = *body.GazeTracking
			}
			if body.CharacterScale != nil {
				st.CharacterScale = math.Max(0.75, math.Min(1.35, *body.CharacterScale))
			}
			if body.Outline != nil {
				st.Outline = strings.TrimPrefix(*body.Outline, "#")
			}
			if body.OutlineWidth != nil {
				st.OutlineWidth = math.Max(0, math.Min(1.8, *body.OutlineWidth))
			}
			if body.Prop != nil {
				st.Prop = *body.Prop
			}
			if body.Voice != nil {
				st.Voice = *body.Voice
			}
			if body.Accent != nil {
				st.Accent = strings.TrimPrefix(*body.Accent, "#")
			}
			if body.Accent2 != nil {
				st.Accent2 = strings.TrimPrefix(*body.Accent2, "#")
			}
			if body.Word != nil {
				st.Word = *body.Word
			}
		})
	}
	s.writeStateJSON(w, "")
}

func (s *StudioServer) handleAction(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Action string `json:"action"`
		Act    Act    `json:"act"`
		ID     string `json:"id"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	msg := ""
	switch body.Action {
	case "random":
		st := RandomStyle()
		s.Model.AddStyle(st)
		msg = "已生成特调角色「" + st.Name + "」✦"
	case "duplicate":
		st := s.Model.DuplicateCurrent()
		msg = "已复制「" + st.Name + "」"
	case "delete":
		target := body.ID
		if target == "" {
			target = s.Model.Current().ID
		}
		s.Model.DeleteStyle(target)
	case "scan_codex":
		n, err := s.Model.ScanCodexPets()
		if err != nil {
			msg = err.Error()
		} else if n > 0 {
			msg = fmt.Sprintf("成功从 .codex/pets 导入 %d 款角色！", n)
		} else {
			msg = "未发现新的 .codex/pets 角色包"
		}
	case "toss_prop":
		if s.Hooks.OnTossProp != nil {
			s.Hooks.OnTossProp()
		}
	case "play_sound":
		st := s.Model.Settings
		cur := s.Model.Current()
		if st.Sounds && s.Audio != nil {
			s.Audio.Play(body.Act, cur.Voice, st.SoundVolume)
		}
		if s.Hooks.OnPreview != nil {
			s.Hooks.OnPreview(body.Act)
		}
	}
	s.writeStateJSON(w, msg)
}

func (s *StudioServer) handleImportUpload(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(40 << 20); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	files := map[string][]byte{}
	folderHint := r.FormValue("folderName")
	if r.MultipartForm != nil {
		for _, fhs := range r.MultipartForm.File["files"] {
			f, err := fhs.Open()
			if err != nil {
				continue
			}
			b, _ := io.ReadAll(io.LimitReader(f, 25<<20))
			f.Close()
			files[fhs.Filename] = b
		}
	}
	if len(files) == 0 {
		s.writeStateJSON(w, "未选择有效的图集或角色包文件")
		return
	}
	// Check if custom picture sticker mode upload
	if r.FormValue("mode") == "sticker" {
		for name, data := range files {
			ext := strings.ToLower(filepath.Ext(name))
			saveName := fmt.Sprintf("sticker-%08x%s", hashString(name)^uint32(len(data)), ext)
			if err := os.WriteFile(filepath.Join(s.Model.Store.Root, saveName), data, 0o644); err == nil {
				s.Model.EditCurrent(func(st *Style) {
					st.Kind = KindPicture
					st.ImageFile = saveName
				})
				s.writeStateJSON(w, "已更新自定义贴纸图片 ✦")
				return
			}
		}
	}

	st, err := s.Model.InstallPackFromUploadedFiles(files, folderHint)
	if err != nil {
		s.writeStateJSON(w, "导入失败："+err.Error())
		return
	}
	s.writeStateJSON(w, "已导入「"+st.Name+"」✦")
}

func (s *StudioServer) handleThumb(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/thumb/")
	_, _, all := s.Model.Snapshot()
	target := BuiltinStyles[0]
	for _, st := range all {
		if st.ID == id {
			target = st
			break
		}
	}
	img := BuildAppIconRGBA(target, s.Model.Store, 112)
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-cache")
	_ = png.Encode(w, img)
}

func (s *StudioServer) handleStagePNG(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	act := Act(q.Get("act"))
	if act == "" {
		act = ActIdle
	}
	var tVal, hVal, idleVal float64
	_, _ = fmt.Sscanf(q.Get("t"), "%f", &tVal)
	if _, err := fmt.Sscanf(q.Get("h"), "%f", &hVal); err != nil {
		hVal = -2.3
	}
	if _, err := fmt.Sscanf(q.Get("idle"), "%f", &idleVal); err != nil {
		idleVal = 2.0
	}
	guide := q.Get("guide") == "1"
	var seed int
	_, _ = fmt.Sscanf(q.Get("seed"), "%d", &seed)

	anim := NewAnimator()
	anim.Act = act
	anim.T = tVal
	anim.Time = tVal
	anim.Heading = hVal
	anim.IdleSeconds = idleVal
	anim.TalkSeed = seed
	if act == ActWalk {
		anim.Gait = 1.6
	} else if act == ActRun {
		anim.Gait = 2.6
	}
	anim.Phase = Frac(tVal * anim.Gait)
	anim.RollAngle = tVal * 5.5

	const sc = 1.5
	s.writeStagePNG(w, anim, guide)
}

