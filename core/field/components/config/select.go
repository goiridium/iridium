package config

type SelectType string

const (
	SelectTypeNative SelectType = "native"
	SelectTypeStatic SelectType = "static"
	SelectTypeSearch SelectType = "search"
)
