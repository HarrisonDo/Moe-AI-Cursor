//go:build !windows

package main

type AudioPlayer struct {
	bank *SoundBank
}

func NewAudioPlayer(bank *SoundBank) *AudioPlayer {
	return &AudioPlayer{bank: bank}
}

func (ap *AudioPlayer) Play(a Act, v VoiceKind, volume float64) {}

func IsLaunchAtLoginEnabled() bool       { return false }
func SetLaunchAtLogin(enable bool) error { return nil }
