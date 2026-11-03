package tools

import (
	"math"
	"strconv"
	"strings"
)

// ContrastTextColor returns "#000000" or "#FFFFFF", whichever has the higher
// WCAG contrast ratio against the background colour. It accepts 3-, 4-, 6- and
// 8-digit hex colours, with or without a leading "#"; alpha is ignored. Any
// other value falls back to black.
func ContrastTextColor(background string) string {
	r, g, b, ok := parseHexColor(background)
	if !ok {
		return "#000000"
	}
	luminance := 0.2126*linearChannel(r) + 0.7152*linearChannel(g) + 0.0722*linearChannel(b)
	// Contrast with black is (L+0.05)/0.05 and with white 1.05/(L+0.05);
	// they are equal where L+0.05 = sqrt(0.0525).
	if luminance+0.05 > math.Sqrt(0.05*1.05) {
		return "#000000"
	}
	return "#FFFFFF"
}

// OpaqueContrastTextColor returns ContrastTextColor's choice only when the
// background is an opaque hex colour. Anything else, a translucent hex,
// color-mix(), rgb(), a named colour or a var(), shows through to whatever is
// beneath it, so no fixed text colour is right; ok is false and the caller
// should leave the text colour to the theme.
func OpaqueContrastTextColor(background string) (color string, ok bool) {
	r, g, b, alpha, parsed := parseHexColorAlpha(background)
	if !parsed || alpha != 0xff {
		return "", false
	}
	return ContrastTextColor(string([]byte{'#', hexDigit(r >> 4), hexDigit(r), hexDigit(g >> 4), hexDigit(g), hexDigit(b >> 4), hexDigit(b)})), true
}

func hexDigit(v uint8) byte {
	return "0123456789abcdef"[v&0xf]
}

func parseHexColor(value string) (r, g, b uint8, ok bool) {
	r, g, b, _, ok = parseHexColorAlpha(value)
	return r, g, b, ok
}

func parseHexColorAlpha(value string) (r, g, b, alpha uint8, ok bool) {
	h := strings.TrimPrefix(strings.TrimSpace(value), "#")
	switch len(h) {
	case 3, 4:
		expanded := make([]byte, 0, 8)
		for i := 0; i < len(h); i++ {
			expanded = append(expanded, h[i], h[i])
		}
		h = string(expanded)
	case 6, 8:
	default:
		return 0, 0, 0, 0, false
	}
	if len(h) == 6 {
		h += "ff"
	}
	rgba, err := strconv.ParseUint(h, 16, 32)
	if err != nil {
		return 0, 0, 0, 0, false
	}
	return uint8(rgba >> 24), uint8(rgba >> 16), uint8(rgba >> 8), uint8(rgba), true
}

func linearChannel(channel uint8) float64 {
	c := float64(channel) / 255
	if c <= 0.04045 {
		return c / 12.92
	}
	return math.Pow((c+0.055)/1.055, 2.4)
}
