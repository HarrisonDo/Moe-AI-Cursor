//go:build windows

package main

import (
	"os"
	"syscall"
	"time"
	"unsafe"
)

const (
	SND_ASYNC     = 0x0001
	SND_NODEFAULT = 0x0002
	SND_MEMORY    = 0x0004
)

type AudioPlayer struct {
	bank     *SoundBank
	ch       chan audioReq
	activeBuf []byte // pinned alive while winmm plays asynchronously
	lastVoice time.Time
}

type audioReq struct {
	name string
	vol  float64
}

func NewAudioPlayer(bank *SoundBank) *AudioPlayer {
	ap := &AudioPlayer{
		bank: bank,
		ch:   make(chan audioReq, 8),
	}
	go ap.loop()
	return ap
}

func (ap *AudioPlayer) Play(a Act, v VoiceKind, volume float64) {
	name := SoundNameForAct(a, v)
	if name == "" || volume <= 0.01 {
		return
	}
	select {
	case ap.ch <- audioReq{name: name, vol: volume}:
	default:
	}
}

func (ap *AudioPlayer) loop() {
	for req := range ap.ch {
		raw, ok := ap.bank.raw[req.name]
		if !ok || len(raw) == 0 {
			continue
		}
		if len(req.name) > 6 && req.name[:6] == "voice-" {
			if time.Since(ap.lastVoice) < 320*time.Millisecond {
				continue
			}
			ap.lastVoice = time.Now()
		}
		ap.activeBuf = ScaleWAVVolume(raw, req.vol)
		procPlaySoundW.Call(
			uintptr(unsafe.Pointer(&ap.activeBuf[0])),
			0,
			SND_MEMORY|SND_ASYNC|SND_NODEFAULT,
		)
	}
}

const (
	HKEY_CURRENT_USER = 0x80000001
	KEY_READ          = 0x20019
	KEY_SET_VALUE     = 0x0002
	REG_SZ            = 1
)

func IsLaunchAtLoginEnabled() bool {
	subKey, _ := syscall.UTF16PtrFromString(`Software\Microsoft\Windows\CurrentVersion\Run`)
	var hKey uintptr
	r, _, _ := procRegOpenKeyExW.Call(HKEY_CURRENT_USER, uintptr(unsafe.Pointer(subKey)), 0, KEY_READ, uintptr(unsafe.Pointer(&hKey)))
	if r != 0 {
		return false
	}
	defer procRegCloseKey.Call(hKey)
	valName, _ := syscall.UTF16PtrFromString("MoeAICursor")
	var dataType, dataLen uint32
	r2, _, _ := procRegQueryValueExW.Call(hKey, uintptr(unsafe.Pointer(valName)), 0, uintptr(unsafe.Pointer(&dataType)), 0, uintptr(unsafe.Pointer(&dataLen)))
	return r2 == 0 && dataLen > 2
}

func SetLaunchAtLogin(enable bool) error {
	subKey, _ := syscall.UTF16PtrFromString(`Software\Microsoft\Windows\CurrentVersion\Run`)
	var hKey uintptr
	r, _, _ := procRegOpenKeyExW.Call(HKEY_CURRENT_USER, uintptr(unsafe.Pointer(subKey)), 0, KEY_SET_VALUE, uintptr(unsafe.Pointer(&hKey)))
	if r != 0 {
		return syscall.Errno(r)
	}
	defer procRegCloseKey.Call(hKey)
	valName, _ := syscall.UTF16PtrFromString("MoeAICursor")
	if !enable {
		procRegDeleteValueW.Call(hKey, uintptr(unsafe.Pointer(valName)))
		return nil
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cmdStr := `"` + exe + `" --background`
	utf16Val, _ := syscall.UTF16FromString(cmdStr)
	byteLen := uint32(len(utf16Val) * 2)
	r2, _, _ := procRegSetValueExW.Call(
		hKey,
		uintptr(unsafe.Pointer(valName)),
		0,
		REG_SZ,
		uintptr(unsafe.Pointer(&utf16Val[0])),
		uintptr(byteLen),
	)
	if r2 != 0 {
		return syscall.Errno(r2)
	}
	return nil
}
