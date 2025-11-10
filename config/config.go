package config

import "github.com/iridiumgo/iridium/core/enum"

var Config *IridiumConfig

type IridiumConfig struct {
	DefaultScreenSize enum.PageSize
}

func NewIridiumConfig() {
	Config = &IridiumConfig{
		DefaultScreenSize: enum.PageSize8Xl,
	}
}

func init() {
	NewIridiumConfig()
}
