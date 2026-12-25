//go:build windows

package main

import (
	"image"
	"image/color"
	"math"
	"sync"
	"syscall"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	winmm    = syscall.NewLazyDLL("winmm.dll")
	advapi32 = syscall.NewLazyDLL("advapi32.dll")

	procSetProcessDpiAwarenessContext = user32.NewProc("SetProcessDpiAwarenessContext")
	procSetProcessDPIAware            = user32.NewProc("SetProcessDPIAware")
	procGetDpiForSystem               = user32.NewProc("GetDpiForSystem")
	procRegisterClassExW              = user32.NewProc("RegisterClassExW")
	procCreateWindowExW               = user32.NewProc("CreateWindowExW")
	procDefWindowProcW                = user32.NewProc("DefWindowProcW")
	procDestroyWindow                 = user32.NewProc("DestroyWindow")
	procShowWindow                    = user32.NewProc("ShowWindow")
	procSetWindowPos                  = user32.NewProc("SetWindowPos")
	procUpdateLayeredWindow           = user32.NewProc("UpdateLayeredWindow")
	procPeekMessageW                  = user32.NewProc("PeekMessageW")
	procGetMessageW                   = user32.NewProc("GetMessageW")
	procTranslateMessage              = user32.NewProc("TranslateMessage")
	procDispatchMessageW              = user32.NewProc("DispatchMessageW")
	procPostQuitMessage               = user32.NewProc("PostQuitMessage")
	procPostMessageW                  = user32.NewProc("PostMessageW")
	procGetCursorPos                  = user32.NewProc("GetCursorPos")
	procGetAsyncKeyState              = user32.NewProc("GetAsyncKeyState")
	procSetSystemCursor               = user32.NewProc("SetSystemCursor")
	procSystemParametersInfoW         = user32.NewProc("SystemParametersInfoW")
	procCreateIconIndirect            = user32.NewProc("CreateIconIndirect")
	procCopyIcon                      = user32.NewProc("CopyIcon")
	procDestroyIcon                   = user32.NewProc("DestroyIcon")
	procDestroyCursor                 = user32.NewProc("DestroyCursor")
	procRegisterHotKey                = user32.NewProc("RegisterHotKey")
	procUnregisterHotKey              = user32.NewProc("UnregisterHotKey")
	procRegisterRawInputDevices       = user32.NewProc("RegisterRawInputDevices")
	procGetRawInputData               = user32.NewProc("GetRawInputData")
	procCreatePopupMenu               = user32.NewProc("CreatePopupMenu")
	procAppendMenuW                   = user32.NewProc("AppendMenuW")
	procTrackPopupMenu                = user32.NewProc("TrackPopupMenu")
	procDestroyMenu                   = user32.NewProc("DestroyMenu")
	procSetForegroundWindow           = user32.NewProc("SetForegroundWindow")
	procMonitorFromPoint              = user32.NewProc("MonitorFromPoint")
	procGetMonitorInfoW               = user32.NewProc("GetMonitorInfoW")
	procGetDC                         = user32.NewProc("GetDC")
	procReleaseDC                     = user32.NewProc("ReleaseDC")

	procCreateCompatibleDC  = gdi32.NewProc("CreateCompatibleDC")
	procDeleteDC            = gdi32.NewProc("DeleteDC")
	procCreateDIBSection    = gdi32.NewProc("CreateDIBSection")
	procCreateBitmap        = gdi32.NewProc("CreateBitmap")
	procSelectObject        = gdi32.NewProc("SelectObject")
	procDeleteObject        = gdi32.NewProc("DeleteObject")
	procCreateFontIndirectW = gdi32.NewProc("CreateFontIndirectW")
	procSetBkMode           = gdi32.NewProc("SetBkMode")
	procSetTextColor        = gdi32.NewProc("SetTextColor")
	procGdiFlush            = gdi32.NewProc("GdiFlush")
	procDrawTextW           = user32.NewProc("DrawTextW")

	procShellNotifyIconW = shell32.NewProc("Shell_NotifyIconW")

	procGetModuleHandleW      = kernel32.NewProc("GetModuleHandleW")
	procCreateMutexW          = kernel32.NewProc("CreateMutexW")
	procSetConsoleCtrlHandler = kernel32.NewProc("SetConsoleCtrlHandler")

	procPlaySoundW = winmm.NewProc("PlaySoundW")

	procRegOpenKeyExW    = advapi32.NewProc("RegOpenKeyExW")
	procRegSetValueExW   = advapi32.NewProc("RegSetValueExW")
	procRegDeleteValueW  = advapi32.NewProc("RegDeleteValueW")
	procRegQueryValueExW = advapi32.NewProc("RegQueryValueExW")
	procRegCloseKey      = advapi32.NewProc("RegCloseKey")
)

const (
	WS_POPUP          = 0x80000000
	WS_EX_TOPMOST     = 0x00000008
	WS_EX_TRANSPARENT = 0x00000020
	WS_EX_TOOLWINDOW  = 0x00000080
	WS_EX_LAYERED     = 0x00080000
	WS_EX_NOACTIVATE  = 0x08000000

	SW_SHOWNOACTIVATE = 4
	SW_HIDE           = 0

	ULW_ALPHA     = 0x00000002
	AC_SRC_OVER   = 0x00
	AC_SRC_ALPHA  = 0x01
	OCR_NORMAL    = 32512
	SPI_SETCURSORS = 0x0057

	WM_DESTROY         = 0x0002
	WM_CLOSE           = 0x0010
	WM_QUERYENDSESSION = 0x0011
	WM_ENDSESSION      = 0x0016
	WM_INPUT           = 0x00FF
	WM_COMMAND         = 0x0111
	WM_LBUTTONDOWN     = 0x0201
	WM_RBUTTONDOWN     = 0x0204
	WM_RBUTTONUP       = 0x0205
	WM_LBUTTONDBLCLK   = 0x0203
	WM_HOTKEY          = 0x0312
	WM_APP_TRAY        = 0x8001
	WM_APP_WAKE        = 0x8002

	VK_LBUTTON     = 0x01
	VK_RBUTTON     = 0x02
	VK_MBUTTON     = 0x04
	VK_VOLUME_MUTE = 0xAD
	VK_VOLUME_DOWN = 0xAE
	VK_VOLUME_UP   = 0xAF

	MOD_ALT      = 0x0001
	MOD_CONTROL  = 0x0002
	MOD_SHIFT    = 0x0004
	MOD_NOREPEAT = 0x4000

	RIDEV_INPUTSINK = 0x00000100
	RID_INPUT       = 0x10000003
	RIM_TYPEMOUSE   = 0
	RIM_TYPEKEYBOARD = 1
	RI_MOUSE_WHEEL  = 0x0400
)

type POINT struct{ X, Y int32 }
type SIZE struct{ CX, CY int32 }
type RECT struct{ Left, Top, Right, Bottom int32 }

type BLENDFUNCTION struct {
	BlendOp             byte
	BlendFlags          byte
	SourceConstantAlpha byte
	AlphaFormat         byte
}

type BITMAPINFOHEADER struct {
	Size          uint32
	Width         int32
	Height        int32
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPelsPerMeter int32
	YPelsPerMeter int32
	ClrUsed       uint32
	ClrImportant  uint32
}

type BITMAPINFO struct {
	Header BITMAPINFOHEADER
	Colors [1]uint32
}

type LOGFONTW struct {
	Height         int32
	Width          int32
	Escapement     int32
	Orientation    int32
	Weight         int32
	Italic         byte
	Underline      byte
	StrikeOut      byte
	CharSet        byte
	OutPrecision   byte
	ClipPrecision  byte
	Quality        byte
	PitchAndFamily byte
	FaceName       [32]uint16
}

type ICONINFO struct {
	FIcon    int32
	XHotspot uint32
	YHotspot uint32
	HbmMask  uintptr
	HbmColor uintptr
}

type WNDCLASSEXW struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}

type MSG struct {
	HWnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      POINT
}

type RAWINPUTDEVICE struct {
	UsagePage uint16
	Usage     uint16
	Flags     uint32
	Target    uintptr
}

type RAWINPUTHEADER struct {
	Type   uint32
	Size   uint32
	Device uintptr
	WParam uintptr
}

type MONITORINFO struct {
	Size    uint32
	Monitor RECT
	Work    RECT
	Flags   uint32
}

func InitHighDPI() float64 {
	// DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 = (DPI_AWARENESS_CONTEXT)-4
	if procSetProcessDpiAwarenessContext.Find() == nil {
		neg4 := ^uintptr(3)
		r, _, _ := procSetProcessDpiAwarenessContext.Call(neg4)
		if r != 0 {
			return systemDPIScale()
		}
	}
	if procSetProcessDPIAware.Find() == nil {
		procSetProcessDPIAware.Call()
	}
	return systemDPIScale()
}

func systemDPIScale() float64 {
	if procGetDpiForSystem.Find() == nil {
		dpi, _, _ := procGetDpiForSystem.Call()
		if dpi >= 96 && dpi <= 480 {
			return float64(dpi) / 96.0
		}
	}
	return 1.0
}

// CreateHIconOrCursor converts a premultiplied image.RGBA into a Win32 32-bit ARGB HICON or HCURSOR.
func CreateHIconOrCursor(img *image.RGBA, isIcon bool, hotX, hotY int) uintptr {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	if w <= 0 || h <= 0 {
		return 0
	}
	hdc, _, _ := procCreateCompatibleDC.Call(0)
	if hdc == 0 {
		return 0
	}
	defer procDeleteDC.Call(hdc)

	var bi BITMAPINFO
	bi.Header.Size = uint32(unsafe.Sizeof(bi.Header))
	bi.Header.Width = int32(w)
	bi.Header.Height = -int32(h) // top-down
	bi.Header.Planes = 1
	bi.Header.BitCount = 32
	var bits unsafe.Pointer
	hColor, _, _ := procCreateDIBSection.Call(hdc, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if hColor == 0 || bits == nil {
		return 0
	}
	defer procDeleteObject.Call(hColor)

	dst := unsafe.Slice((*byte)(bits), w*h*4)
	maskStride := ((w + 15) / 16) * 2
	maskBytes := make([]byte, maskStride*h)
	for i := range maskBytes {
		maskBytes[i] = 0xFF // default transparent AND mask
	}

	for y := 0; y < h; y++ {
		sRow := y * img.Stride
		dRow := y * w * 4
		mRow := y * maskStride
		for x := 0; x < w; x++ {
			si := sRow + x*4
			di := dRow + x*4
			a := img.Pix[si+3]
			dst[di+0] = img.Pix[si+2] // B
			dst[di+1] = img.Pix[si+1] // G
			dst[di+2] = img.Pix[si+0] // R
			dst[di+3] = a             // A
			if a > 0 {
				maskBytes[mRow+(x>>3)] &^= (0x80 >> (x & 7))
			}
		}
	}

	hMask, _, _ := procCreateBitmap.Call(uintptr(w), uintptr(h), 1, 1, uintptr(unsafe.Pointer(&maskBytes[0])))
	if hMask == 0 {
		return 0
	}
	defer procDeleteObject.Call(hMask)

	fIcon := int32(0)
	if isIcon {
		fIcon = 1
	}
	ii := ICONINFO{
		FIcon:    fIcon,
		XHotspot: uint32(hotX),
		YHotspot: uint32(hotY),
		HbmMask:  hMask,
		HbmColor: hColor,
	}
	hOut, _, _ := procCreateIconIndirect.Call(uintptr(unsafe.Pointer(&ii)))
	return hOut
}

// SystemPointerManager safely replaces ONLY Windows OCR_NORMAL (arrow) while preserving I-Beam, Hand, Resize, etc.
type SystemPointerManager struct {
	mu      sync.Mutex
	active  bool
	modeSig string
}

var sysPtr SystemPointerManager

func (pm *SystemPointerManager) Apply(hideArrow, showDot bool, accentHex string, dpiScale float64) {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	if !hideArrow {
		if pm.active {
			procSystemParametersInfoW.Call(SPI_SETCURSORS, 0, 0, 0)
			pm.active = false
			pm.modeSig = ""
		}
		return
	}

	sig := "blank"
	if showDot {
		sig = "dot:" + accentHex
	}
	if pm.active && pm.modeSig == sig {
		return
	}

	sz := maxInt(32, int(math.Round(32*dpiScale)))
	cx := sz / 2
	curImg := image.NewRGBA(image.Rect(0, 0, sz, sz))
	if showDot {
		acc := ParseHexColor(accentHex)
		rDot := math.Max(3.6, 4.2*dpiScale)
		fillEllipseSoft(curImg, float64(cx)+0.5, float64(cx)+0.5, rDot+1.6*dpiScale, rDot+1.6*dpiScale, color.NRGBA{255, 255, 255, 245})
		fillEllipseSoft(curImg, float64(cx)+0.5, float64(cx)+0.5, rDot, rDot, acc)
	}
	hCur := CreateHIconOrCursor(curImg, false, cx, cx)
	if hCur == 0 {
		return
	}
	// Note: SetSystemCursor takes ownership of the cursor handle passed to it.
	r, _, _ := procSetSystemCursor.Call(hCur, OCR_NORMAL)
	if r != 0 {
		pm.active = true
		pm.modeSig = sig
	} else {
		procDestroyCursor.Call(hCur)
	}
}

func RestoreSystemCursors() {
	sysPtr.mu.Lock()
	defer sysPtr.mu.Unlock()
	procSystemParametersInfoW.Call(SPI_SETCURSORS, 0, 0, 0)
	sysPtr.active = false
	sysPtr.modeSig = ""
}

// LayeredSurface manages a reusable 32-bit premultiplied BGRA DIB section for 60-120Hz UpdateLayeredWindow blits.
type LayeredSurface struct {
	W, H   int
	hdcMem uintptr
	hBmp   uintptr
	oldBmp uintptr
	bits   unsafe.Pointer
}

func (ls *LayeredSurface) Ensure(w, h int) bool {
	if w <= 0 || h <= 0 {
		return false
	}
	if ls.W == w && ls.H == h && ls.hdcMem != 0 && ls.bits != nil {
		return true
	}
	ls.Release()
	hdc, _, _ := procCreateCompatibleDC.Call(0)
	if hdc == 0 {
		return false
	}
	var bi BITMAPINFO
	bi.Header.Size = uint32(unsafe.Sizeof(bi.Header))
	bi.Header.Width = int32(w)
	bi.Header.Height = -int32(h) // top-down
	bi.Header.Planes = 1
	bi.Header.BitCount = 32
	var bits unsafe.Pointer
	hBmp, _, _ := procCreateDIBSection.Call(hdc, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if hBmp == 0 || bits == nil {
		procDeleteDC.Call(hdc)
		return false
	}
	old, _, _ := procSelectObject.Call(hdc, hBmp)
	ls.W, ls.H = w, h
	ls.hdcMem = hdc
	ls.hBmp = hBmp
	ls.oldBmp = old
	ls.bits = bits
	return true
}

func (ls *LayeredSurface) Present(hwnd uintptr, x, y int, src *image.RGBA, masterOpacity float64) {
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	if !ls.Ensure(w, h) {
		return
	}
	dst := unsafe.Slice((*byte)(ls.bits), w*h*4)
	for py := 0; py < h; py++ {
		sRow := py * src.Stride
		dRow := py * w * 4
		for px := 0; px < w; px++ {
			si := sRow + px*4
			di := dRow + px*4
			dst[di+0] = src.Pix[si+2] // B
			dst[di+1] = src.Pix[si+1] // G
			dst[di+2] = src.Pix[si+0] // R
			dst[di+3] = src.Pix[si+3] // A
		}
	}

	ptDst := POINT{X: int32(x), Y: int32(y)}
	sz := SIZE{CX: int32(w), CY: int32(h)}
	ptSrc := POINT{X: 0, Y: 0}
	alpha := uint8(math.Round(Clamp01(masterOpacity) * 255))
	blend := BLENDFUNCTION{
		BlendOp:             AC_SRC_OVER,
		BlendFlags:          0,
		SourceConstantAlpha: alpha,
		AlphaFormat:         AC_SRC_ALPHA,
	}
	hdcScreen, _, _ := procGetDC.Call(0)
	procUpdateLayeredWindow.Call(
		hwnd,
		hdcScreen,
		uintptr(unsafe.Pointer(&ptDst)),
		uintptr(unsafe.Pointer(&sz)),
		ls.hdcMem,
		uintptr(unsafe.Pointer(&ptSrc)),
		0,
		uintptr(unsafe.Pointer(&blend)),
		ULW_ALPHA,
	)
	if hdcScreen != 0 {
		procReleaseDC.Call(0, hdcScreen)
	}
}

func (ls *LayeredSurface) Release() {
	if ls.hdcMem != 0 {
		if ls.oldBmp != 0 {
			procSelectObject.Call(ls.hdcMem, ls.oldBmp)
		}
		if ls.hBmp != 0 {
			procDeleteObject.Call(ls.hBmp)
		}
		procDeleteDC.Call(ls.hdcMem)
	}
	ls.W, ls.H = 0, 0
	ls.hdcMem, ls.hBmp, ls.oldBmp, ls.bits = 0, 0, 0, nil
}

func MonitorWorkAreaAt(x, y int) RECT {
	pt := uint64(uint32(x)) | (uint64(uint32(y)) << 32)
	hMon, _, _ := procMonitorFromPoint.Call(uintptr(pt), 2 /* MONITOR_DEFAULTTONEAREST */)
	var mi MONITORINFO
	mi.Size = uint32(unsafe.Sizeof(mi))
	if hMon != 0 {
		r, _, _ := procGetMonitorInfoW.Call(hMon, uintptr(unsafe.Pointer(&mi)))
		if r != 0 {
			return mi.Work
		}
	}
	return RECT{Left: 0, Top: 0, Right: 1920, Bottom: 1080}
}
