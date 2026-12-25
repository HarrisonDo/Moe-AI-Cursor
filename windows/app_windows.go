//go:build windows

package main

import (
	"fmt"
	"image"
	"image/png"
	"math"
	"math/rand"
	"os"
	"os/signal"
	"runtime"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

const (
	NIM_ADD    = 0x00000000
	NIM_MODIFY = 0x00000001
	NIM_DELETE = 0x00000002

	NIF_MESSAGE = 0x00000001
	NIF_ICON    = 0x00000002
	NIF_TIP     = 0x00000004

	MF_STRING    = 0x00000000
	MF_CHECKED   = 0x00000008
	MF_POPUP     = 0x00000010
	MF_SEPARATOR = 0x00000800
	MF_GRAYED    = 0x00000001

	TPM_RIGHTBUTTON = 0x0002
	TPM_RETURNCMD   = 0x0100

	ID_TRAY_TOGGLE = 1001
	ID_TRAY_PROP   = 1002
	ID_TRAY_TALK   = 1003
	ID_TRAY_SOUNDS = 1004
	ID_TRAY_STUDIO = 1005
	ID_TRAY_RESTORE = 1006
	ID_TRAY_QUIT   = 1007
	ID_STYLE_BASE  = 2000
)

type NOTIFYICONDATAW struct {
	CbSize           uint32
	HWnd             uintptr
	UID              uint32
	UFlags           uint32
	UCallbackMessage uint32
	HIcon            uintptr
	SzTip            [128]uint16
	DwState          uint32
	DwStateMask      uint32
	SzInfo           [256]uint16
	UVersion         uint32
	SzInfoTitle      [64]uint16
	DwInfoFlags      uint32
	GuidItem         [16]byte
	HBalloonIcon     uintptr
}

type WinApp struct {
	model    *AppModel
	audio    *AudioPlayer
	studio   *StudioServer
	follower *Follower
	dpiScale float64

	hInst       uintptr
	hwndOverlay uintptr
	hwndProp    uintptr
	trayIcon    uintptr

	surface    LayeredSurface
	propSurf   LayeredSurface
	frameBuf   *image.RGBA
	propBuf    *image.RGBA

	scrollAccum  int32
	keyCounter   uint32
	volTriggers  int32
	typingHidden bool
	fade         float64
	prevLeft     bool
	prevRight    bool
	prevMiddle   bool

	// PropToy physics state
	propPresent bool
	propGrabbed bool
	propX, propY float64
	propVX, propVY float64
	propSpin    float64
	propLastPX, propLastPY float64
}

var gApp *WinApp

func main() {
	runtime.LockOSThread()
	dpiScale := InitHighDPI()

	args := os.Args[1:]
	for i, a := range args {
		switch a {
		case "--restore-cursor":
			RestoreSystemCursors()
			return
		case "--logictest":
			if RunSelfTests() {
				os.Exit(0)
			}
			os.Exit(1)
		case "--sheet":
			if i+1 < len(args) {
				if err := ExportPreviewSheet(args[i+1]); err != nil {
					fmt.Fprintln(os.Stderr, err)
					os.Exit(1)
				}
				return
			}
		}
	}

	// Single-instance check
	mutexName, _ := syscall.UTF16PtrFromString(`Local\MoeAICursorSingletonMutex`)
	hMutex, _, lastErr := procCreateMutexW.Call(0, 1, uintptr(unsafe.Pointer(mutexName)))
	if hMutex == 0 || lastErr == syscall.Errno(183 /* ERROR_ALREADY_EXISTS */) {
		return
	}

	// Always restore Windows system cursors on any exit, panic, Ctrl+C, or shutdown!
	defer RestoreSystemCursors()
	sigCh := make(chan os.Signal, 2)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigCh
		RestoreSystemCursors()
		os.Exit(0)
	}()
	ctrlHandler := syscall.NewCallback(func(ctrlType uint32) uintptr {
		RestoreSystemCursors()
		return 0
	})
	procSetConsoleCtrlHandler.Call(ctrlHandler, 1)

	store := InitStorePaths()
	model := NewAppModel(store)
	bank := LoadSoundBank(store.SoundsDir)
	audio := NewAudioPlayer(bank)

	app := &WinApp{
		model:    model,
		audio:    audio,
		follower: NewFollower(),
		dpiScale: dpiScale,
		fade:     1.0,
		propBuf:  image.NewRGBA(image.Rect(0, 0, int(math.Round(68*dpiScale)), int(math.Round(68*dpiScale)))),
	}
	gApp = app

	studio, err := StartStudioServer(model, audio, StudioCallbacks{
		OnTossProp: func() {
			procPostMessageW.Call(app.hwndOverlay, WM_COMMAND, ID_TRAY_PROP, 0)
		},
	})
	if err == nil {
		app.studio = studio
	}

	if err := app.initWindows(); err != nil {
		RestoreSystemCursors()
		return
	}
	defer app.cleanup()

	model.OnChange = func() {
		procPostMessageW.Call(app.hwndOverlay, WM_APP_WAKE, 1, 0)
	}
	model.OnToggle = func(enabled bool) {
		procPostMessageW.Call(app.hwndOverlay, WM_APP_WAKE, 2, 0)
	}

	bgLaunch := false
	for _, a := range args {
		if a == "--background" {
			bgLaunch = true
		}
	}
	if !bgLaunch && app.studio != nil {
		app.studio.OpenWindow()
	}

	app.runLoop()
}

func (app *WinApp) initWindows() error {
	hInst, _, _ := procGetModuleHandleW.Call(0)
	app.hInst = hInst

	clsName, _ := syscall.UTF16PtrFromString("MoeAICursorOverlayWnd")
	wndProc := syscall.NewCallback(overlayWndProc)
	wc := WNDCLASSEXW{
		Size:      uint32(unsafe.Sizeof(WNDCLASSEXW{})),
		WndProc:   wndProc,
		Instance:  hInst,
		ClassName: clsName,
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	title, _ := syscall.UTF16PtrFromString("Moe AI Cursor")
	exOverlay := uintptr(WS_EX_LAYERED | WS_EX_TRANSPARENT | WS_EX_TOPMOST | WS_EX_TOOLWINDOW | WS_EX_NOACTIVATE)
	hwnd, _, _ := procCreateWindowExW.Call(exOverlay, uintptr(unsafe.Pointer(clsName)), uintptr(unsafe.Pointer(title)), WS_POPUP, 0, 0, 100, 100, 0, 0, hInst, 0)
	if hwnd == 0 {
		return fmt.Errorf("CreateWindowExW failed")
	}
	app.hwndOverlay = hwnd

	propTitle, _ := syscall.UTF16PtrFromString("Moe AI Prop")
	exProp := uintptr(WS_EX_LAYERED | WS_EX_TOPMOST | WS_EX_TOOLWINDOW | WS_EX_NOACTIVATE)
	hwndP, _, _ := procCreateWindowExW.Call(exProp, uintptr(unsafe.Pointer(clsName)), uintptr(unsafe.Pointer(propTitle)), WS_POPUP, 0, 0, 68, 68, 0, 0, hInst, 0)
	app.hwndProp = hwndP

	// Register non-intrusive RAWINPUT sink for global scroll wheel & typing/volume-key detection (no WH_MOUSE_LL hooks!)
	rids := [2]RAWINPUTDEVICE{
		{UsagePage: 0x01, Usage: 0x02, Flags: RIDEV_INPUTSINK, Target: hwnd}, // Mouse (wheel)
		{UsagePage: 0x01, Usage: 0x06, Flags: RIDEV_INPUTSINK, Target: hwnd}, // Keyboard (typing & volume)
	}
	procRegisterRawInputDevices.Call(uintptr(unsafe.Pointer(&rids[0])), 2, unsafe.Sizeof(rids[0]))

	// Global hotkey: Ctrl + Alt + Shift + M (isolated from any other shortcut)
	procRegisterHotKey.Call(hwnd, 1, MOD_CONTROL|MOD_ALT|MOD_SHIFT|MOD_NOREPEAT, 'M')

	// Jump follower near current cursor
	var pt POINT
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	app.follower.Jump(float64(pt.X)+60, -float64(pt.Y)+30)

	app.addOrUpdateTray(true)
	if app.model.Settings.Enabled {
		procShowWindow.Call(hwnd, SW_SHOWNOACTIVATE)
	}
	return nil
}

func (app *WinApp) cleanup() {
	procUnregisterHotKey.Call(app.hwndOverlay, 1)
	app.removeTray()
	app.surface.Release()
	app.propSurf.Release()
	if app.hwndProp != 0 {
		procDestroyWindow.Call(app.hwndProp)
	}
	if app.hwndOverlay != 0 {
		procDestroyWindow.Call(app.hwndOverlay)
	}
	RestoreSystemCursors()
}

func (app *WinApp) addOrUpdateTray(first bool) {
	cur := app.model.Current()
	iconImg := BuildAppIconRGBA(cur, app.model.Store, 64)
	newHIcon := CreateHIconOrCursor(iconImg, true, 0, 0)
	if newHIcon != 0 {
		if app.trayIcon != 0 {
			procDestroyIcon.Call(app.trayIcon)
		}
		app.trayIcon = newHIcon
	}

	var nid NOTIFYICONDATAW
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.HWnd = app.hwndOverlay
	nid.UID = 1
	nid.UFlags = NIF_MESSAGE | NIF_ICON | NIF_TIP
	nid.UCallbackMessage = WM_APP_TRAY
	nid.HIcon = app.trayIcon
	tip, _ := syscall.UTF16FromString("Moe AI Cursor · " + cur.Name + " (Ctrl+Alt+Shift+M)")
	copy(nid.SzTip[:], tip)

	cmd := uintptr(NIM_MODIFY)
	if first {
		cmd = NIM_ADD
	}
	procShellNotifyIconW.Call(cmd, uintptr(unsafe.Pointer(&nid)))
}

func (app *WinApp) removeTray() {
	var nid NOTIFYICONDATAW
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.HWnd = app.hwndOverlay
	nid.UID = 1
	procShellNotifyIconW.Call(NIM_DELETE, uintptr(unsafe.Pointer(&nid)))
	if app.trayIcon != 0 {
		procDestroyIcon.Call(app.trayIcon)
		app.trayIcon = 0
	}
}

func (app *WinApp) showTrayMenu() {
	st, cur, all := app.model.Snapshot()
	hMenu, _, _ := procCreatePopupMenu.Call()
	if hMenu == 0 {
		return
	}
	defer procDestroyMenu.Call(hMenu)

	addStr := func(menu uintptr, flags uintptr, id uintptr, text string) {
		u, _ := syscall.UTF16PtrFromString(text)
		procAppendMenuW.Call(menu, flags, id, uintptr(unsafe.Pointer(u)))
	}

	toggleLabel := "暂停 Moe AI Cursor (Ctrl+Alt+Shift+M)"
	if !st.Enabled {
		toggleLabel = "开启 Moe AI Cursor (Ctrl+Alt+Shift+M)"
	}
	addStr(hMenu, MF_STRING, ID_TRAY_TOGGLE, toggleLabel)
	procAppendMenuW.Call(hMenu, MF_SEPARATOR, 0, 0)

	hSub, _, _ := procCreatePopupMenu.Call()
	for i, s := range all {
		if i >= 60 {
			break
		}
		fl := uintptr(MF_STRING)
		if s.ID == cur.ID {
			fl |= MF_CHECKED
		}
		addStr(hSub, fl, uintptr(ID_STYLE_BASE+i), s.Name)
	}
	addStr(hMenu, MF_POPUP, hSub, "切换 AI 娘（"+cur.Name+"）")

	propText := cur.Prop.MenuTitle()
	if app.propPresent {
		propText = "收起桌面道具"
	}
	propFlags := uintptr(MF_STRING)
	if !st.Enabled {
		propFlags |= MF_GRAYED
	}
	addStr(hMenu, propFlags, ID_TRAY_PROP, propText)
	addStr(hMenu, propFlags, ID_TRAY_TALK, "随机说一句台词")

	sndFlags := uintptr(MF_STRING)
	if st.Sounds {
		sndFlags |= MF_CHECKED
	}
	addStr(hMenu, sndFlags, ID_TRAY_SOUNDS, "软萌交互音效")
	procAppendMenuW.Call(hMenu, MF_SEPARATOR, 0, 0)
	addStr(hMenu, MF_STRING, ID_TRAY_STUDIO, "打开角色工坊与设置…")
	addStr(hMenu, MF_STRING, ID_TRAY_RESTORE, "立即恢复系统默认光标")
	addStr(hMenu, MF_STRING, ID_TRAY_QUIT, "退出 Moe AI Cursor")

	var pt POINT
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	procSetForegroundWindow.Call(app.hwndOverlay)
	cmd, _, _ := procTrackPopupMenu.Call(hMenu, TPM_RIGHTBUTTON|TPM_RETURNCMD, uintptr(pt.X), uintptr(pt.Y), 0, app.hwndOverlay, 0)
	if cmd != 0 {
		app.handleMenuCommand(int(cmd), all)
	}
}

func (app *WinApp) handleMenuCommand(cmd int, styles []Style) {
	switch {
	case cmd == ID_TRAY_TOGGLE:
		app.model.ToggleEnabled()
	case cmd == ID_TRAY_PROP:
		if app.propPresent {
			app.hideProp()
		} else {
			app.tossProp()
		}
	case cmd == ID_TRAY_TALK:
		app.follower.Anim.Play(ActMeow, true)
		st := app.model.Settings
		if st.Sounds {
			app.audio.Play(ActMeow, app.model.Current().Voice, st.SoundVolume)
		}
	case cmd == ID_TRAY_SOUNDS:
		app.model.UpdateSettings(func(s *Settings) { s.Sounds = !s.Sounds })
		if app.model.Settings.Sounds {
			app.audio.Play(ActMeow, app.model.Current().Voice, app.model.Settings.SoundVolume)
		}
	case cmd == ID_TRAY_STUDIO:
		if app.studio != nil {
			app.studio.OpenWindow()
		}
	case cmd == ID_TRAY_RESTORE:
		app.model.UpdateSettings(func(s *Settings) { s.HidePointer = false })
		RestoreSystemCursors()
	case cmd == ID_TRAY_QUIT:
		RestoreSystemCursors()
		procPostQuitMessage.Call(0)
	case cmd >= ID_STYLE_BASE && cmd < ID_STYLE_BASE+len(styles):
		app.model.SelectStyle(styles[cmd-ID_STYLE_BASE].ID)
	}
}

func (app *WinApp) tossProp() {
	var pt POINT
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	app.propX, app.propY = float64(pt.X), float64(pt.Y)
	dir := 1.0
	if rand.Intn(2) == 0 {
		dir = -1.0
	}
	app.propVX = (360 + rand.Float64()*240) * dir
	app.propVY = -260 + rand.Float64()*520
	app.propPresent = true
	app.propGrabbed = false
	procShowWindow.Call(app.hwndProp, SW_SHOWNOACTIVATE)
	app.renderAndPresentProp()
}

func (app *WinApp) hideProp() {
	app.propPresent = false
	app.propGrabbed = false
	procShowWindow.Call(app.hwndProp, SW_HIDE)
}

func (app *WinApp) stepProp(dt, px, py float64, leftHeld bool) {
	if !app.propPresent || app.hwndProp == 0 {
		return
	}
	pvx := (px - app.propLastPX) / math.Max(0.001, dt)
	pvy := (py - app.propLastPY) / math.Max(0.001, dt)
	app.propLastPX, app.propLastPY = px, py
	r := 22.0 * app.dpiScale

	moving := false
	if app.propGrabbed {
		if leftHeld {
			app.propVX += (pvx - app.propVX) * 0.35
			app.propVY += (pvy - app.propVY) * 0.35
			app.propSpin += (px - app.propX) / r * 0.4
			app.propX, app.propY = px, py
			moving = true
		} else {
			app.propGrabbed = false
			sp := math.Hypot(app.propVX, app.propVY)
			if sp > 1600 {
				app.propVX *= 1600 / sp
				app.propVY *= 1600 / sp
			}
		}
	} else {
		ox, oy := app.propX-px, app.propY-py
		dd := math.Hypot(ox, oy)
		sp := math.Hypot(pvx, pvy)
		if !leftHeld && dd < r+5 && sp > 380 {
			n := math.Max(dd, 1)
			push := math.Min(720, sp*0.45)
			app.propVX = ox/n*push*0.4 + pvx/sp*push
			app.propVY = oy/n*push*0.4 + pvy/sp*push
		}
		if math.Hypot(app.propVX, app.propVY) > 3 {
			moving = true
			app.propX += app.propVX * dt
			app.propY += app.propVY * dt
			app.propSpin += app.propVX * dt / (r * 1.4)
			f := math.Exp(-1.55 * dt)
			app.propVX *= f
			app.propVY *= f
			if math.Hypot(app.propVX, app.propVY) <= 3 {
				app.propVX, app.propVY = 0, 0
			}
			work := MonitorWorkAreaAt(int(app.propX), int(app.propY))
			minX, maxX := float64(work.Left)+r, float64(work.Right)-r
			minY, maxY := float64(work.Top)+r, float64(work.Bottom)-r
			if app.propX < minX {
				app.propX = minX
				app.propVX = math.Abs(app.propVX) * 0.72
			}
			if app.propX > maxX {
				app.propX = maxX
				app.propVX = -math.Abs(app.propVX) * 0.72
			}
			if app.propY < minY {
				app.propY = minY
				app.propVY = math.Abs(app.propVY) * 0.72
			}
			if app.propY > maxY {
				app.propY = maxY
				app.propVY = -math.Abs(app.propVY) * 0.72
			}
		}
	}
	if moving {
		app.renderAndPresentProp()
	}
}

func (app *WinApp) renderAndPresentProp() {
	cur := app.model.Current()
	RenderPropBadge(app.propBuf, cur.Prop, cur.Accent, cur.Accent2, app.propSpin)
	half := app.propBuf.Bounds().Dx() / 2
	app.propSurf.Present(app.hwndProp, int(math.Round(app.propX))-half, int(math.Round(app.propY))-half, app.propBuf, 1.0)
}

func (app *WinApp) runLoop() {
	last := time.Now()
	prevKeys := atomic.LoadUint32(&app.keyCounter)

	for {
		var msg MSG
		for {
			r, _, _ := procPeekMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0, 1 /* PM_REMOVE */)
			if r == 0 {
				break
			}
			if msg.Message == 0x0012 /* WM_QUIT */ {
				RestoreSystemCursors()
				return
			}
			procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
			procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
		}

		now := time.Now()
		dt := now.Sub(last).Seconds()
		if dt <= 0 {
			dt = 1.0 / 60.0
		} else if dt > 0.05 {
			dt = 0.05
		}
		last = now

		st, cur, _ := app.model.Snapshot()
		if !st.Enabled {
			RestoreSystemCursors()
			procShowWindow.Call(app.hwndOverlay, SW_HIDE)
			if app.propPresent {
				app.hideProp()
			}
			time.Sleep(45 * time.Millisecond)
			continue
		}

		// Sample mouse & clicks without low-level hooks
		var pt POINT
		procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
		lState, _, _ := procGetAsyncKeyState.Call(VK_LBUTTON)
		rState, _, _ := procGetAsyncKeyState.Call(VK_RBUTTON)
		mState, _, _ := procGetAsyncKeyState.Call(VK_MBUTTON)
		lDown := (lState & 0x8000) != 0
		rDown := (rState & 0x8000) != 0
		mDown := (mState & 0x8000) != 0

		var sample MouseSample
		sample.X = float64(pt.X)
		sample.Y = -float64(pt.Y) // y-up virtual coordinates matching macOS
		sample.Left = lDown
		sample.Right = rDown
		sample.Other = mDown
		if lDown && !app.prevLeft {
			sample.LeftClicks = 1
		}
		if rDown && !app.prevRight {
			sample.RightClicks = 1
		}
		if mDown && !app.prevMiddle {
			sample.OtherClicks = 1
		}
		app.prevLeft, app.prevRight, app.prevMiddle = lDown, rDown, mDown

		wheel := atomic.SwapInt32(&app.scrollAccum, 0)
		if wheel != 0 {
			sample.Scroll = float64(wheel) / 30.0
		}
		if atomic.SwapInt32(&app.volTriggers, 0) > 0 {
			sample.HasVolume = true
			sample.Volume = 0.75
		}

		scale := (st.Size / 100.0) * app.dpiScale
		app.follower.Size = scale
		app.follower.AllowSleep = st.Naps
		prevPosX, prevPosY := app.follower.PosX, app.follower.PosY
		app.follower.Step(dt, sample)

		if app.follower.Cue != "" && st.Sounds {
			app.audio.Play(app.follower.Cue, cur.Voice, st.SoundVolume)
		}

		// Typing auto-fade
		kc := atomic.LoadUint32(&app.keyCounter)
		if kc != prevKeys {
			prevKeys = kc
			if st.HideTyping && app.follower.Idle > 0.3 {
				app.typingHidden = true
			}
		}
		if app.follower.Idle < 0.05 {
			app.typingHidden = false
		}
		targetFade := 1.0
		if app.typingHidden {
			targetFade = 0.0
		}
		app.fade += (targetFade - app.fade) * (1 - math.Exp(-10*dt))

		// Update system arrow cursor (theme dot or hidden arrow; I-Beam/Hand/Resize remain native!)
		sysPtr.Apply(st.HidePointer && !app.typingHidden, st.ShowDot, cur.Accent, app.dpiScale)

		// Render & blit layered overlay window
		effScale := scale * app.follower.Shrink
		bufW := maxInt(32, int(math.Round(CanvasW*effScale)))
		bufH := maxInt(32, int(math.Round(CanvasH*effScale)))
		if app.frameBuf == nil || app.frameBuf.Bounds().Dx() != bufW || app.frameBuf.Bounds().Dy() != bufH {
			app.frameBuf = image.NewRGBA(image.Rect(0, 0, bufW, bufH))
		}
		RenderFrame(app.frameBuf, effScale, app.follower.Anim, cur, app.model.Store, false)

		screenX := app.follower.PosX
		screenY := -app.follower.PosY
		winX := int(math.Round(screenX - OriginX*effScale))
		winY := int(math.Round(screenY - (CanvasH-OriginY)*effScale))
		app.surface.Present(app.hwndOverlay, winX, winY, app.frameBuf, app.fade*st.Opacity)

		app.stepProp(dt, float64(pt.X), float64(pt.Y), lDown)

		// Adaptive power-saving frame rate (60 FPS active -> 30 FPS idle -> 15 FPS sleeping)
		quiet := app.follower.Idle > 1.5 && math.Hypot(app.follower.PosX-prevPosX, app.follower.PosY-prevPosY) < 0.05 && !app.propGrabbed && math.Hypot(app.propVX, app.propVY) < 3
		sleepDur := 16 * time.Millisecond
		if app.follower.Anim.Act == ActSleep && app.follower.Idle > 45 {
			sleepDur = 66 * time.Millisecond
		} else if quiet {
			sleepDur = 33 * time.Millisecond
		}
		time.Sleep(sleepDur)
	}
}

func overlayWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	app := gApp
	if app == nil {
		r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
		return r
	}

	switch msg {
	case WM_HOTKEY:
		app.model.ToggleEnabled()
		return 0

	case WM_APP_WAKE:
		app.addOrUpdateTray(false)
		if app.model.Settings.Enabled {
			procShowWindow.Call(app.hwndOverlay, SW_SHOWNOACTIVATE)
		} else {
			RestoreSystemCursors()
			procShowWindow.Call(app.hwndOverlay, SW_HIDE)
		}
		if app.propPresent {
			app.renderAndPresentProp()
		}
		return 0

	case WM_APP_TRAY:
		ev := uint32(lParam & 0xFFFF)
		if ev == WM_RBUTTONUP {
			app.showTrayMenu()
		} else if ev == WM_LBUTTONDBLCLK {
			if app.studio != nil {
				app.studio.OpenWindow()
			}
		}
		return 0

	case WM_COMMAND:
		_, _, all := app.model.Snapshot()
		app.handleMenuCommand(int(wParam&0xFFFF), all)
		return 0

	case WM_LBUTTONDOWN:
		if hwnd == app.hwndProp && app.propPresent {
			app.propGrabbed = true
			app.propVX, app.propVY = 0, 0
			return 0
		}

	case WM_RBUTTONDOWN, WM_RBUTTONUP:
		if hwnd == app.hwndProp && app.propPresent {
			app.hideProp()
			return 0
		}

	case WM_INPUT:
		app.handleRawInput(lParam)
		return 0

	case WM_QUERYENDSESSION, WM_ENDSESSION:
		RestoreSystemCursors()
		return 1

	case WM_CLOSE, WM_DESTROY:
		if hwnd == app.hwndOverlay {
			RestoreSystemCursors()
			procPostQuitMessage.Call(0)
			return 0
		}
	}

	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}

func (app *WinApp) handleRawInput(hRawInput uintptr) {
	var sz uint32
	hdrSz := uint32(unsafe.Sizeof(RAWINPUTHEADER{}))
	procGetRawInputData.Call(hRawInput, RID_INPUT, 0, uintptr(unsafe.Pointer(&sz)), uintptr(hdrSz))
	if sz == 0 || sz > 256 {
		return
	}
	var buf [256]byte
	r, _, _ := procGetRawInputData.Call(hRawInput, RID_INPUT, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&sz)), uintptr(hdrSz))
	if uint32(r) != sz {
		return
	}
	hdr := (*RAWINPUTHEADER)(unsafe.Pointer(&buf[0]))
	payload := buf[hdrSz:]
	switch hdr.Type {
	case RIM_TYPEMOUSE:
		// RAWMOUSE: usFlags (2), padding (2), usButtonFlags (2), usButtonData (2)
		if len(payload) >= 8 {
			btnFlags := uint16(payload[4]) | (uint16(payload[5]) << 8)
			if (btnFlags & RI_MOUSE_WHEEL) != 0 {
				delta := int16(uint16(payload[6]) | (uint16(payload[7]) << 8))
				atomic.AddInt32(&app.scrollAccum, int32(delta))
			}
		}
	case RIM_TYPEKEYBOARD:
		// RAWKEYBOARD: MakeCode (2), Flags (2), Reserved (2), VKey (2)
		if len(payload) >= 8 {
			flags := uint16(payload[2]) | (uint16(payload[3]) << 8)
			vkey := uint16(payload[6]) | (uint16(payload[7]) << 8)
			if (flags & 1) == 0 { // RI_KEY_MAKE (key down)
				if vkey == VK_VOLUME_UP || vkey == VK_VOLUME_DOWN || vkey == VK_VOLUME_MUTE {
					atomic.AddInt32(&app.volTriggers, 1)
				} else {
					atomic.AddUint32(&app.keyCounter, 1)
				}
			}
		}
	}
}

func ExportPreviewSheet(outPath string) error {
	img := BuildShowcaseSheet(InitStorePaths())
	f, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}
