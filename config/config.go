package config

import (
	"net/http"
	"slices"
	"time"

	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/globals"
)

var Config *IridiumConfig

type IridiumConfig struct {
	// AppName specifies the name of your application. This is often used for your login page or your navigation header.
	AppName string
	// AppDescription specified the description used in your navigation header.
	AppDescription string
	// AppIcon specifies the icon for your application. If you don't provide a an image, Iridium will fallback to your icon.
	AppIcon *icon.Icon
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
	//AppHost defines the default serving host. This only applies if you allow Iridium to serve your application.
	AppHost string
	//AppPort defines the default serving port. This only applies if you allow Iridium to serve your application.
	AppPort string

	// TimeZone sets the internal timezone for the application. It can be a good idea to make sure this matches your
	// defined TimeZone for your database as well.
	TimeZone *time.Location

	// InternalLogLevel sets the logging level for the internal logger. Valid levels are: "debug", "info", "warn", "error".
	InternalLogLevel string

	// DefaultScreenSize determines the default page width for Iridium's internal pages
	DefaultScreenSize enum.PageSize

	// MultiPartFormSizeBytes is the default maximum allowed size in system memory of multi-part form parsed using `ParseMultipartForm`.
	// If your form exceeds this, `ParseMultipartForm` stores that extra data in temporary files to avoid consuming too much system memory.
	// If your form exceeds MaxMultiPartFormSizeBytes it's rejected entirely as a hard backstop against DDOS attempts.
	MultiPartFormSizeBytes int64

	// MaxMultiPartFormSizeBytes is a hard stop for the size of forms (including the size of files) that Iridium will attempt to parse.
	// Unlike MultiPartFormSizeBytes which only specifies how much of the form will be placed in memory (rest is in temporary files)
	// if the form's size exceeds this value, Iridium will entirely reject the request. It's highly recommended to set a value for this
	// to avoid opening your application up to unwanted DDOS attacks by users injecting massive files / forms. Iridium sets its value to the same
	// as MultiPartFormSizeBytes by default.
	MaxMultiPartFormSizeBytes int64

	// EnableInternalAsserts configures whether or not Iridium will panic internally when certain conditions are met. When set to `false` Iridium logs the error instead.
	// For example, if you pass incorrect types into iridium's bootstrap module, this will cause a panic. These are errors you want to panic on
	// since they are fundamental and need to be addressed by developers prior to shipping. They are not safely recoverable and are developer mis-configurations.
	// However, EnableInternalAsserts should be set to false in production to attempt to keep the application running.
	// By default, Iridium checks if your AppEnv is "production" or "prod" and sets this to false.
	EnableInternalAsserts bool

	// HTMXPreload enables HTMX's preload extension for your application on all links. This allows HTMX to
	// preload a page before a user clicks which makes page transitions appear almost instant.
	// Warning: This will increase the load on your backend and network as links with preloaded content aren't
	// always viewed by your user. Hence this is off by default. Right now, this is only HTMX's mousedown event.
	// https://htmx.org/extensions/preload/
	HTMXPreload bool

	// ShowStartupBanner will display the Iridium banner in the terminal when the application is launched. Only applies if using Iridium's internal serve method.
	ShowStartupBanner bool

	// RootTags allows you to add custom attributes to the <head/> tag in your application's root HTML file.
	// This is a good location to call out to additional JS scripts, inject meta-data information, styles, etc.
	// CAUTION: This is rendered through templ.Raw. There is no content escaping here. Make sure what you're putting
	// here is safe. Do not allow this to be set from content sourced from your users! XSS attack vector.
	RootTags []string

	// LocalAssetsPath allows you to override the default location of your application's static assets.
	LocalAssetsPath string

	// RootFileStoragePath is the path to store uploaded files. This path is used by Iridium's default FileUploader.
	// If a custom file driver is provided, this path is ignored.
	RootFileStoragePath string

	// RootFileTempStoragePath is the path to store temporary files. This path is used by Iridium's default FileUploader.
	// If a custom file driver is provided, this path is ignored.
	RootFileTempStoragePath string

	// AUTH //
	CookiePath     string
	CookieHttpOnly *bool
	CookieSecure   *bool
	CookieSameSite *http.SameSite
}

func (c *IridiumConfig) GetLocation() *time.Location {
	if c.TimeZone == nil {
		return time.Local
	}
	return c.TimeZone
}

func NewIridiumConfig() *IridiumConfig {
	return &IridiumConfig{
		AppName:                   "Iridium",
		AppDescription:            "v0.1.0",
		AppKey:                    "dawdaw",
		AppIcon:                   icons.Anvil,
		AppLocale:                 "en",
		AppEnv:                    "development",
		AppHost:                   "localhost",
		AppPort:                   "3333",
		InternalLogLevel:          "debug",
		DefaultScreenSize:         enum.PageSize8Xl,
		TimeZone:                  time.Local,
		MultiPartFormSizeBytes:    32 << 20, // 32MB
		MaxMultiPartFormSizeBytes: 32 << 20,
		EnableInternalAsserts:     true,
		HTMXPreload:               false,
		ShowStartupBanner:         true,
		LocalAssetsPath:           "/static/assets",
		RootFileStoragePath:       "./test_files/storage",
		RootFileTempStoragePath:   "./test_files/tmp",
	}
}

func SetIridiumConfig(config *IridiumConfig) {
	Config = config
	if slices.Contains([]string{"production", "prod"}, config.AppEnv) {
		config.EnableInternalAsserts = false
	}
}

func (c *IridiumConfig) GetCookieConfig() *http.Cookie {
	httpOnly := true
	if c.AppEnv == "production" {
		httpOnly = false
	}
	secure := false
	if c.AppEnv == "production" {
		secure = true
	}

	return &http.Cookie{
		Name:     globals.CookieName,
		Path:     "/",
		HttpOnly: httpOnly,
		Secure:   secure,
	}
}

func init() {
	Config = NewIridiumConfig()
}
