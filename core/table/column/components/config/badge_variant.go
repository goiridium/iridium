package config

type BadgeVariant string

const (
	BadgeDefault     BadgeVariant = "badge"
	BadgePrimary     BadgeVariant = "badge-primary"
	BadgeSecondary   BadgeVariant = "badge-secondary"
	BadgeDestructive BadgeVariant = "badge-destructive"
	BadgeOutline     BadgeVariant = "badge-outline"
)
