package main

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

type StorePaths struct {
	Root        string // %APPDATA%\Moe AI Cursor (or MOEAICURSOR_DIR in tests)
	CustomPets  string // <Root>\Pets
	BuiltinPets string // <ExeDir>\Pets
	SoundsDir   string // <ExeDir>\Sounds
}

func InitStorePaths() *StorePaths {
	var root string
	if env := os.Getenv("MOEAICURSOR_DIR"); env != "" {
		root = env
	} else if cfg, err := os.UserConfigDir(); err == nil && cfg != "" {
		root = filepath.Join(cfg, "Moe AI Cursor")
	} else {
		root = filepath.Join(os.TempDir(), "Moe AI Cursor")
	}
	customPets := filepath.Join(root, "Pets")
	_ = os.MkdirAll(customPets, 0o755)

	exePath, _ := os.Executable()
	exeDir := filepath.Dir(exePath)
	cwd, _ := os.Getwd()

	findAssetDir := func(sub string) string {
		candidates := []string{
			filepath.Join(exeDir, sub),
			filepath.Join(cwd, sub),
			filepath.Join(cwd, "..", sub),
			filepath.Join(exeDir, "..", sub),
		}
		for _, c := range candidates {
			if info, err := os.Stat(c); err == nil && info.IsDir() {
				return c
			}
		}
		return filepath.Join(exeDir, sub)
	}

	return &StorePaths{
		Root:        root,
		CustomPets:  customPets,
		BuiltinPets: findAssetDir("Pets"),
		SoundsDir:   findAssetDir("Sounds"),
	}
}

func (sp *StorePaths) ResolvePackFolder(packID string, isCustom bool) string {
	if isCustom {
		p := filepath.Join(sp.CustomPets, packID)
		if info, err := os.Stat(p); err == nil && info.IsDir() {
			return p
		}
	}
	p := filepath.Join(sp.BuiltinPets, packID)
	if info, err := os.Stat(p); err == nil && info.IsDir() {
		return p
	}
	p2 := filepath.Join(sp.CustomPets, packID)
	if info, err := os.Stat(p2); err == nil && info.IsDir() {
		return p2
	}
	return ""
}

type Settings struct {
	Selected    string  `json:"selected"`
	Enabled     bool    `json:"enabled"`
	Size        float64 `json:"size"`
	Opacity     float64 `json:"opacity"`
	HidePointer bool    `json:"hidePointer"`
	ShowDot     bool    `json:"showDot"`
	HideTyping  bool    `json:"hideTyping"`
	Naps        bool    `json:"naps"`
	Sounds      bool    `json:"sounds"`
	SoundVolume float64 `json:"soundVolume"`
}

func DefaultSettings() Settings {
	return Settings{
		Selected:    "deepseek-maid",
		Enabled:     true,
		Size:        76,
		Opacity:     1.0,
		HidePointer: true,
		ShowDot:     true,
		HideTyping:  true,
		Naps:        true,
		Sounds:      true,
		SoundVolume: 0.45,
	}
}

type importedDialogueFile struct {
	Tone      string              `json:"tone"`
	Templates map[string][]string `json:"templates"`
}

type AppModel struct {
	mu       sync.RWMutex
	Store    *StorePaths
	Settings Settings
	Custom   []Style

	OnChange func()
	OnToggle func(enabled bool)
}

func NewAppModel(store *StorePaths) *AppModel {
	m := &AppModel{
		Store:    store,
		Settings: DefaultSettings(),
		Custom:   []Style{},
	}
	m.load()
	return m
}

func (m *AppModel) settingsFile() string { return filepath.Join(m.Store.Root, "settings.json") }
func (m *AppModel) stylesFile() string   { return filepath.Join(m.Store.Root, "styles.json") }

func (m *AppModel) load() {
	if b, err := os.ReadFile(m.settingsFile()); err == nil {
		s := DefaultSettings()
		if json.Unmarshal(b, &s) == nil {
			if s.Size < 36 || s.Size > 160 {
				s.Size = 76
			}
			if s.Opacity < 0.2 || s.Opacity > 1.0 {
				s.Opacity = 1.0
			}
			m.Settings = s
		}
	}
	if b, err := os.ReadFile(m.stylesFile()); err == nil {
		var list []Style
		if json.Unmarshal(b, &list) == nil {
			m.Custom = list
		}
	}
}

func (m *AppModel) Save() {
	m.mu.RLock()
	st := m.Settings
	cu := append([]Style(nil), m.Custom...)
	m.mu.RUnlock()

	if b, err := json.MarshalIndent(st, "", "  "); err == nil {
		_ = writeAtomic(m.settingsFile(), b)
	}
	if b, err := json.MarshalIndent(cu, "", "  "); err == nil {
		_ = writeAtomic(m.stylesFile(), b)
	}
}

func writeAtomic(path string, data []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func (m *AppModel) Snapshot() (Settings, Style, []Style) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	all := make([]Style, 0, len(BuiltinStyles)+len(m.Custom))
	for i := len(m.Custom) - 1; i >= 0; i-- {
		all = append(all, m.Custom[i])
	}
	all = append(all, BuiltinStyles...)
	cur := m.currentLocked()
	return m.Settings, cur, all
}

func (m *AppModel) Current() Style {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.currentLocked()
}

func (m *AppModel) currentLocked() Style {
	sel := m.Settings.Selected
	for _, s := range m.Custom {
		if s.ID == sel {
			return s
		}
	}
	for _, s := range BuiltinStyles {
		if s.ID == sel {
			return s
		}
	}
	return BuiltinStyles[0]
}

func (m *AppModel) SelectStyle(id string) {
	m.mu.Lock()
	m.Settings.Selected = id
	cb := m.OnChange
	m.mu.Unlock()
	m.Save()
	if cb != nil {
		cb()
	}
}

func (m *AppModel) SetEnabled(on bool) {
	m.mu.Lock()
	changed := m.Settings.Enabled != on
	m.Settings.Enabled = on
	cbToggle := m.OnToggle
	cbChange := m.OnChange
	m.mu.Unlock()
	m.Save()
	if changed && cbToggle != nil {
		cbToggle(on)
	}
	if cbChange != nil {
		cbChange()
	}
}

func (m *AppModel) ToggleEnabled() bool {
	m.mu.RLock()
	next := !m.Settings.Enabled
	m.mu.RUnlock()
	m.SetEnabled(next)
	return next
}

func (m *AppModel) UpdateSettings(fn func(*Settings)) {
	m.mu.Lock()
	prevEnabled := m.Settings.Enabled
	fn(&m.Settings)
	nowEnabled := m.Settings.Enabled
	cbToggle := m.OnToggle
	cbChange := m.OnChange
	m.mu.Unlock()
	m.Save()
	if prevEnabled != nowEnabled && cbToggle != nil {
		cbToggle(nowEnabled)
	}
	if cbChange != nil {
		cbChange()
	}
}

// EditCurrent Style: editing a built-in creates a personal copy automatically, preserving built-in presets.
func (m *AppModel) EditCurrent(fn func(*Style)) Style {
	m.mu.Lock()
	cur := m.currentLocked()
	oldName := cur.Name
	fn(&cur)
	if cur.IsBuiltin() {
		cur.ID = fmt.Sprintf("custom-%08x", uint32(os.Getpid())^uint32(len(m.Custom)+1)*0x9e3779b9)
		for m.hasCustomIDLocked(cur.ID) {
			cur.ID += "x"
		}
		if cur.Name == oldName {
			cur.Name = oldName + " · 自定义"
		}
		m.Custom = append(m.Custom, cur)
		m.Settings.Selected = cur.ID
	} else {
		for i := range m.Custom {
			if m.Custom[i].ID == cur.ID {
				m.Custom[i] = cur
				break
			}
		}
	}
	cb := m.OnChange
	m.mu.Unlock()
	m.Save()
	if cb != nil {
		cb()
	}
	return cur
}

func (m *AppModel) hasCustomIDLocked(id string) bool {
	for _, c := range m.Custom {
		if c.ID == id {
			return true
		}
	}
	return false
}

func (m *AppModel) AddStyle(s Style) {
	m.mu.Lock()
	m.Custom = append(m.Custom, s)
	m.Settings.Selected = s.ID
	cb := m.OnChange
	m.mu.Unlock()
	m.Save()
	if cb != nil {
		cb()
	}
}

func (m *AppModel) DuplicateCurrent() Style {
	cur := m.Current()
	cur.ID = fmt.Sprintf("copy-%08x", uint32(len(m.Custom)+1)*2654435761)
	m.mu.RLock()
	for m.hasCustomIDLocked(cur.ID) {
		cur.ID += "1"
	}
	m.mu.RUnlock()
	clean := strings.TrimSuffix(cur.Name, " · 自定义")
	cur.Name = clean + " · 副本"
	m.AddStyle(cur)
	return cur
}

func (m *AppModel) DeleteStyle(id string) {
	m.mu.Lock()
	var removed *Style
	kept := m.Custom[:0]
	for _, c := range m.Custom {
		if c.ID == id {
			cp := c
			removed = &cp
		} else {
			kept = append(kept, c)
		}
	}
	m.Custom = kept
	if m.Settings.Selected == id {
		m.Settings.Selected = "deepseek-maid"
	}
	stillUsed := false
	if removed != nil && removed.IsCustomPack {
		for _, c := range m.Custom {
			if c.PackID == removed.PackID {
				stillUsed = true
				break
			}
		}
	}
	cb := m.OnChange
	m.mu.Unlock()

	if removed != nil && removed.IsCustomPack && !stillUsed {
		_ = os.RemoveAll(filepath.Join(m.Store.CustomPets, removed.PackID))
		InvalidateAtlasCache()
	}
	m.Save()
	if cb != nil {
		cb()
	}
}

// InstallPackFromDir imports a folder containing `pet.json` / `spritesheet.webp` (or `.png`).
func (m *AppModel) InstallPackFromDir(srcDir string, preferredPackID string) (Style, error) {
	sheetSrc := ResolveSpritesheetPath(srcDir)
	if sheetSrc == "" {
		return Style{}, errors.New("未找到 spritesheet.webp 或 spritesheet.png")
	}
	packID := preferredPackID
	if packID == "" {
		packID = fmt.Sprintf("pack-%08x", uint32(len(m.Custom)+1)*0x45d9f3b^uint32(len(srcDir)*97))
	}
	destDir := filepath.Join(m.Store.CustomPets, packID)
	_ = os.RemoveAll(destDir)
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return Style{}, err
	}
	ext := strings.ToLower(filepath.Ext(sheetSrc))
	destSheet := filepath.Join(destDir, "spritesheet"+ext)
	if err := copyFile(sheetSrc, destSheet); err != nil {
		return Style{}, err
	}

	displayName := filepath.Base(srcDir)
	subtitle := "社区导入 Codex / Petdex 动态角色包"
	if b, err := os.ReadFile(filepath.Join(srcDir, "pet.json")); err == nil {
		var man PetManifest
		if json.Unmarshal(b, &man) == nil {
			if man.DisplayName != "" {
				displayName = man.DisplayName
			}
			if man.Description != "" {
				runes := []rune(man.Description)
				if len(runes) > 34 {
					runes = runes[:34]
				}
				subtitle = string(runes)
			}
			man.SpritesheetPath = filepath.Base(destSheet)
			if out, err := json.MarshalIndent(man, "", "  "); err == nil {
				_ = os.WriteFile(filepath.Join(destDir, "pet.json"), out, 0o644)
			}
		}
	}

	lines := []string{"来陪你一起工作啦~ ✦", "准备就绪，随时出发！", "干得漂亮，休息一下吧~"}
	if b, err := os.ReadFile(filepath.Join(srcDir, "dialogue.zh-CN.json")); err == nil {
		var dlg importedDialogueFile
		if json.Unmarshal(b, &dlg) == nil && len(dlg.Templates) > 0 {
			var extracted []string
			for _, arr := range dlg.Templates {
				for _, line := range arr {
					if !strings.Contains(line, "{") && len([]rune(line)) <= 24 {
						extracted = append(extracted, line)
					}
				}
			}
			if len(extracted) > 0 {
				if len(extracted) > 8 {
					extracted = extracted[:8]
				}
				lines = extracted
			}
		}
	}

	InvalidateAtlasCache()
	h := math.Mod(float64(hashString(displayName)%360)/360.0, 1.0)
	st := Style{
		ID:             "style-" + packID,
		Name:           displayName,
		Subtitle:       subtitle,
		Kind:           KindSpritePack,
		PackID:         packID,
		IsCustomPack:   true,
		Accent:         hsvToHex(h, 0.68, 0.90),
		Accent2:        hsvToHex(math.Mod(h+0.08, 1.0), 0.45, 0.98),
		Outline:        "FFFFFF",
		OutlineWidth:   0.85,
		CharacterScale: 1.0,
		GazeTracking:   true,
		Prop:           PropDriedFish,
		Voice:          VoiceGenki,
		Phrases:        lines,
		Emoji:          "✦",
	}
	return st, nil
}

// InstallPackFromUploadedFiles supports browser multi-file/folder upload or .zip upload in Studio.
func (m *AppModel) InstallPackFromUploadedFiles(files map[string][]byte, folderHint string) (Style, error) {
	tmpDir, err := os.MkdirTemp("", "moeaicursor-import-*")
	if err != nil {
		return Style{}, err
	}
	defer os.RemoveAll(tmpDir)

	// If a single .zip was uploaded, extract it into tmpDir
	if len(files) == 1 {
		for name, data := range files {
			if strings.HasSuffix(strings.ToLower(name), ".zip") {
				zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
				if err != nil {
					return Style{}, err
				}
				for _, zf := range zr.File {
					if zf.FileInfo().IsDir() {
						continue
					}
					base := filepath.Base(zf.Name)
					rc, err := zf.Open()
					if err != nil {
						continue
					}
					b, _ := io.ReadAll(io.LimitReader(rc, 25*1024*1024))
					rc.Close()
					_ = os.WriteFile(filepath.Join(tmpDir, base), b, 0o644)
				}
				if folderHint == "" {
					folderHint = strings.TrimSuffix(filepath.Base(name), filepath.Ext(name))
				}
				return m.finishTempDirImport(tmpDir, folderHint)
			}
		}
	}

	for name, data := range files {
		base := filepath.Base(name)
		ext := strings.ToLower(filepath.Ext(base))
		if (ext == ".webp" || ext == ".png") && len(files) == 1 {
			if folderHint == "" {
				folderHint = strings.TrimSuffix(base, ext)
			}
			base = "spritesheet" + ext
		}
		_ = os.WriteFile(filepath.Join(tmpDir, base), data, 0o644)
	}
	return m.finishTempDirImport(tmpDir, folderHint)
}

func (m *AppModel) finishTempDirImport(tmpDir, folderHint string) (Style, error) {
	if folderHint != "" {
		namedDir := filepath.Join(tmpDir, filepath.Base(folderHint))
		if err := os.MkdirAll(namedDir, 0o755); err == nil {
			entries, _ := os.ReadDir(tmpDir)
			for _, e := range entries {
				if !e.IsDir() {
					_ = os.Rename(filepath.Join(tmpDir, e.Name()), filepath.Join(namedDir, e.Name()))
				}
			}
			tmpDir = namedDir
		}
	}
	st, err := m.InstallPackFromDir(tmpDir, "")
	if err != nil {
		return Style{}, err
	}
	m.AddStyle(st)
	return st, nil
}

// ScanCodexPets imports any pets found in `%USERPROFILE%\.codex\pets` (or `~/.codex/pets`).
func (m *AppModel) ScanCodexPets() (int, error) {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return 0, errors.New("无法定位用户主目录")
	}
	codexPets := filepath.Join(home, ".codex", "pets")
	entries, err := os.ReadDir(codexPets)
	if err != nil {
		return 0, fmt.Errorf("未检测到 %s 目录", codexPets)
	}
	added := 0
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		packID := "codex-" + e.Name()
		m.mu.RLock()
		exists := false
		for _, c := range m.Custom {
			if c.PackID == packID {
				exists = true
				break
			}
		}
		m.mu.RUnlock()
		if exists {
			continue
		}
		st, err := m.InstallPackFromDir(filepath.Join(codexPets, e.Name()), packID)
		if err == nil {
			m.AddStyle(st)
			added++
		}
	}
	return added, nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}

func hashString(s string) uint32 {
	var h uint32 = 2166136261
	for i := 0; i < len(s); i++ {
		h ^= uint32(s[i])
		h *= 16777619
	}
	return h
}

// SoundBank loads all 11 WAV sound effects and scales 16-bit PCM amplitudes per-play for smooth volume control.
type SoundBank struct {
	raw map[string][]byte
}

func AllSoundNames() []string {
	names := []string{"tap", "tap2", "roll", "purr", "fall"}
	for _, v := range AllVoices {
		names = append(names, "voice-"+string(v))
	}
	return names
}

func SoundNameForAct(a Act, v VoiceKind) string {
	switch a {
	case ActLeftPaw, ActBothPaws:
		return "tap"
	case ActRightPaw:
		return "tap2"
	case ActRoll:
		return "roll"
	case ActPurr:
		return "purr"
	case ActFall:
		return "fall"
	case ActMeow:
		return "voice-" + string(v)
	default:
		return ""
	}
}

func LoadSoundBank(soundsDir string) *SoundBank {
	sb := &SoundBank{raw: map[string][]byte{}}
	for _, n := range AllSoundNames() {
		p := filepath.Join(soundsDir, n+".wav")
		if b, err := os.ReadFile(p); err == nil && len(b) > 44 {
			sb.raw[n] = b
		}
	}
	return sb
}

func (sb *SoundBank) Missing() []string {
	var miss []string
	for _, n := range AllSoundNames() {
		if len(sb.raw[n]) <= 44 {
			miss = append(miss, n)
		}
	}
	return miss
}

// ScaleWAVVolume returns an in-memory copy of a 16-bit PCM WAV with samples scaled by `vol` in [0, 1].
func ScaleWAVVolume(wav []byte, vol float64) []byte {
	if len(wav) < 44 || string(wav[0:4]) != "RIFF" || string(wav[8:12]) != "WAVE" {
		return wav
	}
	vol = Clamp01(vol)
	if vol >= 0.99 {
		return wav
	}
	out := make([]byte, len(wav))
	copy(out, wav)

	// Locate "data" chunk
	pos := 12
	for pos+8 <= len(out) {
		chunkID := string(out[pos : pos+4])
		chunkSz := int(binary.LittleEndian.Uint32(out[pos+4 : pos+8]))
		pos += 8
		if chunkID == "data" {
			end := minInt(len(out), pos+chunkSz)
			gain := int32(math.Round(vol * 32768))
			for i := pos; i+1 < end; i += 2 {
				sample := int32(int16(binary.LittleEndian.Uint16(out[i : i+2])))
				scaled := (sample * gain) >> 15
				if scaled > 32767 {
					scaled = 32767
				} else if scaled < -32768 {
					scaled = -32768
				}
				binary.LittleEndian.PutUint16(out[i:i+2], uint16(int16(scaled)))
			}
			break
		}
		pos += chunkSz
		if chunkSz%2 == 1 {
			pos++
		}
	}
	return out
}

func RuntimePlatformLabel() string {
	return runtime.GOOS + "/" + runtime.GOARCH
}
