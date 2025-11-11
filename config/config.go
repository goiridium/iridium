package config

import (
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/enum"
)

var Config *IridiumConfig

type IridiumConfig struct {
	AppName           string
	AppIcon           icon.Icon
	DefaultScreenSize enum.PageSize
}

func NewIridiumConfig() {
	Config = &IridiumConfig{
		AppName: "Iridium",
		AppIcon: *icons.Anvil,

		DefaultScreenSize: enum.PageSize8Xl,
	}
}

func init() {
	NewIridiumConfig()
}
