package config

import "github.com/iridiumgo/iridium-icons/icon"

// IridiumMark is the default AppIcon: an "Ir" tile in grey metal.
//
// Its shading is mixed from the theme's foreground and background (the
// .ir-mark rules in iridium.css), so it follows light and dark mode and any
// custom theme. The colours written on the SVG are the light-mode fallback
// for a page without that stylesheet.
var IridiumMark = icon.New(
	`<defs><linearGradient id="ir-mark-metal" x1="0" y1="0" x2="1" y2="1">` +
		`<stop class="ir-mark-s1" offset="0" stop-color="#fdfdfe"/>` +
		`<stop class="ir-mark-s2" offset=".38" stop-color="#d3d8de"/>` +
		`<stop class="ir-mark-s3" offset=".58" stop-color="#f4f5f7"/>` +
		`<stop class="ir-mark-s4" offset="1" stop-color="#b7bdc6"/>` +
		`</linearGradient></defs>` +
		`<rect width="24" height="24" rx="6" fill="url(#ir-mark-metal)"/>` +
		`<text class="ir-mark-ink" x="12" y="16.5" text-anchor="middle" fill="#14171c" ` +
		`font-family="ui-sans-serif, system-ui, sans-serif" font-size="12.5" font-weight="700" letter-spacing="-.4">Ir</text>`,
).Stroke("none").Class("ir-mark")
