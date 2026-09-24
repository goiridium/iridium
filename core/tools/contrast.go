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

func parseHexColor(value string) (r, g, b uint8, ok bool) {
	h := strings.TrimPrefix(strings.TrimSpace(value), "#")
	switch len(h) {
	case 3, 4:
		h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
	case 6, 8:
		h = h[:6]
	default:
		return 0, 0, 0, false
	}
	rgb, err := strconv.ParseUint(h, 16, 32)
	if err != nil {
		return 0, 0, 0, false
	}
	return uint8(rgb >> 16), uint8(rgb >> 8), uint8(rgb), true
}

func linearChannel(channel uint8) float64 {
	c := float64(channel) / 255
	if c <= 0.04045 {
		return c / 12.92
	}
	return math.Pow((c+0.055)/1.055, 2.4)
}
