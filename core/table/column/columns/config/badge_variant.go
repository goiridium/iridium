package config

type BadgeVariant string

const (
	// BadgeDefault is the plain badge class, which looks the same as
	// BadgePrimary. Use BadgeSecondary or BadgeOutline for a neutral badge.
	BadgeDefault     BadgeVariant = "ir-badge"
	BadgePrimary     BadgeVariant = "ir-badge-primary"
	BadgeSecondary   BadgeVariant = "ir-badge-secondary"
	BadgeDestructive BadgeVariant = "ir-badge-destructive"
	BadgeOutline     BadgeVariant = "ir-badge-outline"
	// BadgeSuccess, BadgeWarning and BadgeInfo use the theme's --success,
	// --warning and --info colours.
	BadgeSuccess BadgeVariant = "ir-badge-success"
	BadgeWarning BadgeVariant = "ir-badge-warning"
	BadgeInfo    BadgeVariant = "ir-badge-info"
)
