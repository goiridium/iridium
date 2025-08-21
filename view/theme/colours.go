package theme

// CSSColor represents a CSS variable color token.
// To override these colours, you do so in your own style sheet that matches a ShadCN theme.
// These are just for internal reference
type CSSColor string

const (
	// Base colors
	ColorBackground CSSColor = "background"
	ColorForeground CSSColor = "foreground"

	// Card
	ColorCard           CSSColor = "card"
	ColorCardForeground CSSColor = "card-foreground"

	// Popover
	ColorPopover           CSSColor = "popover"
	ColorPopoverForeground CSSColor = "popover-foreground"

	// Primary
	ColorPrimary           CSSColor = "primary"
	ColorPrimaryForeground CSSColor = "primary-foreground"

	// Secondary
	ColorSecondary           CSSColor = "secondary"
	ColorSecondaryForeground CSSColor = "secondary-foreground"

	// Muted
	ColorMuted           CSSColor = "muted"
	ColorMutedForeground CSSColor = "muted-foreground"

	// Accent
	ColorAccent           CSSColor = "accent"
	ColorAccentForeground CSSColor = "accent-foreground"

	// Destructive
	ColorDestructive CSSColor = "destructive"

	// Generic UI
	ColorBorder CSSColor = "border"
	ColorInput  CSSColor = "input"
	ColorRing   CSSColor = "ring"

	// Charts
	ColorChart1 CSSColor = "chart-1"
	ColorChart2 CSSColor = "chart-2"
	ColorChart3 CSSColor = "chart-3"
	ColorChart4 CSSColor = "chart-4"
	ColorChart5 CSSColor = "chart-5"

	// Sidebar
	ColorSidebar                  CSSColor = "sidebar"
	ColorSidebarForeground        CSSColor = "sidebar-foreground"
	ColorSidebarPrimary           CSSColor = "sidebar-primary"
	ColorSidebarPrimaryForeground CSSColor = "sidebar-primary-foreground"
	ColorSidebarAccent            CSSColor = "sidebar-accent"
	ColorSidebarAccentForeground  CSSColor = "sidebar-accent-foreground"
	ColorSidebarBorder            CSSColor = "sidebar-border"
	ColorSidebarRing              CSSColor = "sidebar-ring"
)

var AllColors = []CSSColor{
	ColorBackground,
	ColorForeground,
	ColorCard,
	ColorCardForeground,
	ColorPopover,
	ColorPopoverForeground,
	ColorPrimary,
	ColorPrimaryForeground,
	ColorSecondary,
	ColorSecondaryForeground,
	ColorMuted,
	ColorMutedForeground,
	ColorAccent,
	ColorAccentForeground,
	ColorDestructive,
	ColorBorder,
	ColorInput,
	ColorRing,
	ColorChart1,
	ColorChart2,
	ColorChart3,
	ColorChart4,
	ColorChart5,
	ColorSidebar,
	ColorSidebarForeground,
	ColorSidebarPrimary,
	ColorSidebarPrimaryForeground,
	ColorSidebarAccent,
	ColorSidebarAccentForeground,
	ColorSidebarBorder,
	ColorSidebarRing,
}
