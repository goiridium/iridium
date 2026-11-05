package format

import (
	"strings"

	"github.com/iridiumgo/iridium/core/tools"
)

// BadgeStyle returns a badge's inline style for a custom colour. The value
// may be a bare colour ("#ff0000"), which paints the badge, or a CSS
// declaration list. Either way, an opaque hex background without an explicit
// text colour gets black or white text, whichever reads better on it; any
// other background keeps the badge's own text colour.
func BadgeStyle(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	if !strings.Contains(value, ":") {
		style := "background-color: " + value + "; border-color: " + value + ";"
		if textColor, ok := tools.OpaqueContrastTextColor(value); ok {
			style += " color: " + textColor + ";"
		}
		return style
	}

	background := ""
	for _, declaration := range strings.Split(value, ";") {
		property, propertyValue, ok := strings.Cut(declaration, ":")
		if !ok {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(property)) {
		case "color":
			return value
		case "background", "background-color":
			background = strings.TrimSpace(propertyValue)
		}
	}
	textColor, ok := tools.OpaqueContrastTextColor(background)
	if !strings.HasPrefix(background, "#") || !ok {
		return value
	}
	return strings.TrimRight(value, "; ") + "; color: " + textColor + ";"
}
