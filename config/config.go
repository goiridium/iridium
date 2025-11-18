package config

import (
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/enum"
)

var Config *IridiumConfig

type IridiumConfig struct {
	// AppName specifies the name of your application. This is often used for your login page or your navigation header.
	AppName string
	// AppIcon specifies the icon for your application. If you don't provide a an image, Iridium will fallback to your icon.
	AppIcon icon.Icon
	// AppKey determines the session key used by gorilla/sessions.
	AppKey string
	// AppLocale determines the language used by Iridium.
	AppLocale string
	// AppEnv determines the environment for the application.
	// Iridium has two modes: 'production' and everything else ('test', 'debug', 'development', etc).
	// In 'production' mode, Iridium defaults to embedding certain static files into your binary. Other modes will serve
	// from Iridium's local files (enables faster iteration in style sheets for example)
	// Additionally, 'production' mode overrides Iridium's logger.Assert method. In production this logs an Error
	// and in other modes it will panic your app.
	AppEnv string
	//AppHost defines the default serving host
	AppHost string
	//AppPort defines the default serving port
	AppPort string

	// TimeZone sets the internal timezone for the application. It can be a good idea to make sure this matches your
	// defined TimeZone for your database as well.
	TimeZone string

	// InternalDebuggerLevel sets the logging level for the internal debugger. Valid levels are: "debug", "info", "warn", "error".
	InternalDebuggerLevel string

	// DefaultScreenSize determines the default page width for Iridium's internal pages
	DefaultScreenSize enum.PageSize
}

func NewIridiumConfig() *IridiumConfig {
	return &IridiumConfig{
		AppName:               "Iridium",
		AppIcon:               *icons.Anvil,
		AppLocale:             "en",
		InternalDebuggerLevel: "debug",
		DefaultScreenSize:     enum.PageSize8Xl,
		AppEnv:                "development",
		AppHost:               "localhost",
		AppPort:               "3333",
	}
}

func init() {
	Config = NewIridiumConfig()
}
