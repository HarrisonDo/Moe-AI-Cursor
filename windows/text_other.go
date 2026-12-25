//go:build !windows

package main

import (
	"image"
	"image/color"
	"math"
	"unicode/utf8"
)

// RenderBubbleSprite provides a clean pill sprite fallback when running headless Go tests on macOS/Linux.
func RenderBubbleSprite(phrase string, scale float64, accent color.NRGBA) *image.RGBA {
	if phrase == "" {
		return nil
	}
	runes := utf8.RuneCountInString(phrase)
	bw := clampInt(int(float64(runes*12+22)*scale), int(54*scale), int(196*scale))
	bh := maxInt(int(26*scale), 20)
	out := image.NewRGBA(image.Rect(0, 0, bw+6, bh+6))
	rad := math.Min(12*scale, float64(bh)*0.48)
	borderW := math.Max(1.5, 2.0*scale)
	white := color.NRGBA{255, 255, 255, 248}
	ink := color.NRGBA{32, 36, 44, 220}

	for y := 0; y < bh+6; y++ {
		for x := 0; x < bw+6; x++ {
			d := roundedBoxSDF(float64(x)+0.5, float64(y)+0.5, 3, 3, float64(bw), float64(bh), rad)
			if d < borderW+0.8 {
				blendPixel(out, x, y, accent, Clamp01(borderW+0.8-d))
			}
			if d < 0.7 {
				blendPixel(out, x, y, white, Clamp01(0.7-d))
			}
		}
	}
	// Decorative text bar indicator for headless test previews
	barY := (bh + 6) / 2
	for x := 12; x < bw-6; x++ {
		if (x/5)%4 != 3 {
			blendPixel(out, x, barY, ink, 0.85)
			blendPixel(out, x, barY+1, ink, 0.85)
		}
	}
	return out
}
