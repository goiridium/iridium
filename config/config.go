package config

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/netip"
	"reflect"
	"time"

	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium/core/auth/guard"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/formstate"
	"github.com/gorilla/sessions"
)

type IridiumConfig struct {
	// AppName specifies the name of your application. This is often used for your login page or your navigation header.
	AppName string
	// AppDescription is the line under AppName in the navigation header. Empty
	// (the default) shows no line.
	AppDescription string
	// AppIcon is the icon in the navigation header, beside AppName, on every panel that sets no NavTopIcon of its
	// own. The default is IridiumMark.
	AppIcon *icon.Icon
	// AppKey is the secret key used to sign and authenticate session cookies.
	// This is provided as the first argument to gorrila/sessions NewCookieStore method
	// This must be set to a cryptographically random, base64-encoded value of
	// at least 32 bytes (MinAppKeyBytes); the app refuses to start otherwise.
	// You can generate one with: openssl rand -base64 64
	// Never commit this value to source control. Use an environment variable.
	// Changing it signs every user out: existing session cookies stop
	// verifying.
	AppKey string
	// AppEncryptionKey is the secret key used to encrypt your session cookies.
	// This is provided as the second argument to gorrila/sessions NewCookieStore method
	// This must be set to a cryptographically random, base64-encoded value of
	// exactly 32 bytes; the app refuses to start otherwise.
	// You can generate one with: openssl rand -base64 32
	// Never commit this value to source control. Use an environment variable.
	AppEncryptionKey string
	// FormStateKeyID identifies the active derived form-state key in the
	// bounded checkpoint key ring. The application encryption key is never used
	// directly; formstate derives a dedicated key with HKDF-SHA256.
	FormStateKeyID string
	// FormStatePreviousKeys are read-only keys retained during planned key
	// rotation. They must use unique IDs and the same 32-byte key material.
	FormStatePreviousKeys  []formstate.Key
	FormStateTokenLifetime time.Duration
	FormStateDraftLifetime time.Duration
	FormStateLimits        formstate.Limits
	// AppLocale is the default locale used when a request has no account or cookie preference.
	AppLocale string
	// TranslateText shows the app's own static text (labels, titles,
	// descriptions, tooltips, tab names, option labels) in the request's
	// locale: Iridium looks each string up in the translator's catalogue
	// (i18n.SetTranslator), using the text as the key. Text without an entry
	// shows as written. Off by default.
	TranslateText bool
	// AppEnv is the environment the application runs in. EnvDevelopment and
	// EnvTest relax Iridium's safety defaults: session cookies go out without
	// Secure over plain HTTP, internal asserts panic (see
	// EnableInternalAsserts), static assets are not cached, and no
	// Strict-Transport-Security header is sent. EnvProduction, the zero value,
	// keeps them, so an app that never sets AppEnv runs with production
	// settings, as EnvStaging does. Read it from the environment with ParseEnv
	// (os.Getenv("APP_ENV")). Iridium logs a warning at startup while it runs
	// with development settings.
	AppEnv Env
	// AppHost defines the default serving host. This only applies if you allow Iridium to serve your application.
	AppHost string
	// AppPort defines the default serving port. This only applies if you allow Iridium to serve your application.
	AppPort string

	// TimeZone sets the internal timezone for the application. It can be a good idea to make sure this matches your
	// defined TimeZone for your database as well.
	TimeZone *time.Location

	// ErrorReporter is told of each error that fails a request, or a part of
	// a page that goes on without it (a widget, a select's options), once
	// Iridium has logged it, to send it on to an error tracker or the log of
	// the framework the panel is part of: a panic that Iridium caught (a
	// *report.Panic, with its stack: find it with errors.As), a guard, driver
	// or render that failed, a callback's error. r is the failed request, or
	// the page's. It runs before the response is written, so it must not
	// block: queue the error if sending it is slow. Nil, errors are only
	// logged.
	ErrorReporter func(r *http.Request, err error)

	// InternalLogLevel is the least severe level the internal logger logs:
	// LogLevelDebug (every level), LogLevelInfo (the default from New),
	// LogLevelWarn or LogLevelError. ParseLogLevel reads one from a name.
	// The logger is the process's: NewApp gives it this, EnableInternalLogging
	// and EnableInternalAsserts, so with two apps in one process the one built
	// last sets them.
	InternalLogLevel LogLevel
	// EnableInternalLogging controls whether Iridium emits its internal logs.
	EnableInternalLogging bool

	// DefaultScreenSize determines the default page width for Iridium's internal pages
	DefaultScreenSize enum.PageSize

	// MultiPartFormSizeBytes is the default maximum allowed size in system memory of multi-part form parsed using `ParseMultipartForm`.
	// If your form exceeds this, `ParseMultipartForm` stores that extra data in temporary files to avoid consuming too much system memory.
	// If your form exceeds MaxMultiPartFormSizeBytes it's rejected entirely as a hard backstop against DDOS attempts.
	MultiPartFormSizeBytes int64

	// MaxMultiPartFormSizeBytes is a hard stop for the size of forms (including the size of files) that Iridium will attempt to parse.
	// Unlike MultiPartFormSizeBytes which only specifies how much of the form will be placed in memory (rest is in temporary files)
	// if the form's size exceeds this value, Iridium stops reading it and rejects the request with 413. Raise it for larger uploads: a
	// file upload takes files up to 1 MB short of it, whatever its MaxSizeBytes, as the rest of the form is sent with the file. A
	// URL-encoded form is also held to 10MB, net/http's own limit, as it is read into memory whole. Iridium sets its value to the same
	// as MultiPartFormSizeBytes by default.
	MaxMultiPartFormSizeBytes int64

	// EnableInternalAsserts configures whether or not Iridium will panic internally when certain conditions are met. When set to `false` Iridium logs the error instead.
	// For example, if you pass incorrect types into iridium's bootstrap module, this will cause a panic. These are errors you want to panic on
	// since they are fundamental and need to be addressed by developers prior to shipping. They are not safely recoverable and are developer mis-configurations.
	// It is on by default, and has no effect unless AppEnv is EnvDevelopment or EnvTest, so a deployment keeps running
	// (InternalAsserts).
	EnableInternalAsserts bool

	// HTMXPreload enables HTMX's preload extension for your application on all links. This allows HTMX to
	// preload a page before a user clicks which makes page transitions appear almost instant.
	// Warning: This will increase the load on your backend and network as links with preloaded content aren't
	// always viewed by your user. Hence this is off by default. Right now, this is only HTMX's mousedown event.
	// https://htmx.org/extensions/preload/
	HTMXPreload bool

	// AnimationMode controls the amount of motion used by Iridium's UI.
	// Full is the default; Reduced tones motion down and None turns it off.
	// A user's prefers-reduced-motion setting always takes precedence over
	// this value.
	AnimationMode enum.AnimationMode

	// WarnOnUnsavedChanges enables unsaved-change protection for every form by
	// default. Individual forms can override this with WarnOnUnsavedChanges(false).
	WarnOnUnsavedChanges bool

	// InputDebounceMs is the global debounce rate (in milliseconds) applied to
	// inputs that refresh the server as the user types: live form fields, the
	// table search input, remote-select search, and table text filters. Defaults
	// to 500ms. Set to 0 to disable debouncing entirely. Individual
	// fields/filters/tables can still override this with their own DebounceMs
	// setting. It is read when a field, filter or table renders, so one built
	// before NewApp(cfg) still uses the configured value.
	InputDebounceMs uint

	// ShowStartupBanner will display the Iridium banner in the terminal when the application is launched. Only applies if using Iridium's internal serve method.
	ShowStartupBanner bool

	// RootTags allows you to add custom attributes to the <head/> tag in your application's root HTML file.
	// This is a good location to call out to additional JS scripts, inject meta-data information, styles, etc.
	// CAUTION: This is rendered through templ.Raw. There is no content escaping here. Make sure what you're putting
	// here is safe. Do not allow this to be set from content sourced from your users! XSS attack vector.
	// In CSP mode, the nonce is auto-applied to any <script> and <style> tags
	RootTags []string

	// LocalAssetsPath is the directory Iridium serves its own static assets from when they are read from disk
	// instead of the embedded bundle, which only Iridium's internal network.DebugLocalFiles does (for work on
	// Iridium's CSS and JS). An app serves the embedded bundle and doesn't need to set it.
	LocalAssetsPath string

	// RootFileStoragePath is the path to store uploaded files. This path is used by Iridium's default FileUploader.
	// If a custom file driver is provided, this path is ignored.
	RootFileStoragePath string

	// RootFileTempStoragePath is the path to store temporary files. This path is used by Iridium's default FileUploader.
	// If a custom file driver is provided, this path is ignored.
	RootFileTempStoragePath string

	// CORS //
	// AllowedOrigins specifies which origins to accept requests from. This is directly used in iridium's CORS middleware.
	AllowedOrigins []string

	// AUTH //
	// CookiePath, CookieHTTPOnly, CookieSecure, CookieSameSite and CookieDomain
	// apply to every cookie Iridium writes: the auth session, the CSRF token
	// and the anonymous session ID (see CookieOptions). CookiePath defaults to
	// "/" and CookieDomain to the request's host only.
	CookiePath     string
	CookieHTTPOnly *bool
	CookieSecure   *bool
	CookieSameSite *http.SameSite
	CookieDomain   string
	// CookiePrefix starts the names of Iridium's cookies: <prefix>session
	// (the auth session), <prefix>csrf (the CSRF token) and <prefix>anon-id
	// (the anonymous session ID). Browsers keep cookies per host name, not
	// per port, so two Iridium apps opened on one host (127.0.0.1:3000 and
	// 127.0.0.1:4000) overwrite each other's cookies, and signing in to one
	// signs you out of the other, unless each has a prefix of its own. It
	// names the table states saved in the browser (a table's Persist) as well.
	// Defaults to "ir-"; use letters, digits, '-', '_' and '.'. Changing it
	// signs everyone out.
	CookiePrefix string
	// AnonCookieMaxAge sets the lifetime of the anonymous session cookie.
	// Defaults to 30 days.
	AnonCookieMaxAge time.Duration
	// Guard says who a request's user is (package guard): sessionguard's, for
	// users who sign in on Iridium's login page and stay signed in with its
	// session cookie, or the app's own, for users who sign in elsewhere.
	// Without one nobody is signed in, and RequireUserAccount answers 500.
	Guard guard.Guard
	// SessionMaxAge is how long a signed-in session lasts while the person
	// does nothing. Defaults to 8 hours. With Iridium's own sign-in
	// (sessionguard), each request through RequireUserAccount renews it, up
	// to the guard's MaxLifetime (a day) after sign-in, except those a page
	// makes by itself: a table that polls or refreshes live doesn't keep an
	// unattended page signed in. Sessions are cookies with nothing stored on
	// the server, so signing out does not revoke a copy of the cookie: it
	// works until it expires.
	SessionMaxAge time.Duration
	// LoginThrottle limits failed sign-ins and concurrent password checks in
	// LoginUser outside development; the zero value takes the defaults. See
	// LoginThrottle.
	LoginThrottle LoginThrottle
	// Streams limits the SSE streams the app keeps open; the zero value takes
	// the defaults. See Streams.
	Streams Streams
	// TrustedProxies are the reverse proxies and load balancers in front of
	// the app; write a single address as a /32 or /128 prefix. A request from
	// one of them is counted by login throttling against the client it
	// forwards: the rightmost address in X-Forwarded-For that isn't itself a
	// trusted proxy. Without them every request is counted against its direct
	// peer, so behind a proxy all clients share its address.
	TrustedProxies []netip.Prefix

	// StrictTransportSecurity is the Strict-Transport-Security header the
	// security header middleware sends in production. Empty sends
	// "max-age=31536000" (one year, this host only). includeSubDomains and
	// preload bind every subdomain, and preload the browsers' built-in list,
	// for a long time, so add them here only once that is what you want.
	StrictTransportSecurity string

	// ReadTimeout is how long the server waits for a whole request, its body
	// included. Defaults to 30 seconds; an app taking large uploads over slow
	// links needs longer. Serve reads it at start.
	ReadTimeout time.Duration

	// BulkActionMaxSelection is the most rows one bulk action request may
	// select, and the most a table's "Select all" takes. Each selected row is
	// looked up through the driver before the action's checks run, so a larger
	// selection is refused (400) before any lookup. Defaults to 1000.
	BulkActionMaxSelection int

	// CSPMode loads Alpine's CSP build and htmx's CSP extension, so the panel
	// runs under a Content-Security-Policy without 'unsafe-eval'.
	//
	// CSPMode needs middleware.SecurityHeadersCSP mounted on the panel:
	// it gives every request the nonce the page's scripts and htmx attributes
	// carry, and sends the policy. Iridium mounts no middleware by itself, and
	// without that one there is no nonce: htmx refuses to run anything and
	// every htmx interaction in the panel does nothing.
	//
	// Alpine expressions in views and in Attributes maps still work, but the
	// CSP build parses them itself and refuses template literals, globals
	// (window, document, Object, JSON, ...), new, arrow functions, ?. and ??,
	// and string escapes other than \n \t \r \\ \uXXXX and the quote. As an
	// expression runs, it also refuses DOM calls that write markup or
	// attributes (setAttribute, appendChild, insertBefore, createElement, ...),
	// reaching a document, and assigning to a DOM object's property
	// ($el.textContent = ...); assigning to your data (x-model="filters.name")
	// works. Iridium adds the page's nonce and an htmx event's request
	// ($event.detail.ctx) to what it refuses. Move such logic into an
	// Alpine.data component in a registered script.
	//
	// An element may use htmx only if the server gave it the nonce
	// (csp.HTMXNonceAttrs), and htmx runs script (js: values, hx-on, trigger
	// filters) only as the server wrote it in such an element's attributes.
	// Alpine may bind the others (:hx-post, or JSON in :hx-vals).
	// See: https://four.htmx.org/docs and https://alpinejs.dev/advanced/csp
	CSPMode bool

	// Notifications //

	// NotificationPosition is where toasts appear when they don't set a
	// position of their own (notification.New(...).Position, .Bottom(), ...):
	// notifications sent from the server, and the ones the browser shows
	// itself (request errors, a lost connection, copied values). Use
	// notification.Bottom for the centre of the bottom edge. Unset means
	// notification.TopRight; an unknown value also means TopRight, with a
	// warning at startup. A user model that implements
	// user.NotificationPositionProvider overrides it for that user.
	NotificationPosition enum.NotificationPosition

	// HideConnectionNotifications stops the browser showing toasts about the
	// page's live-update stream: "Connection lost" when it drops, "Connection
	// failed" when it has stayed away for a minute and a half, and "Connection
	// restored" when it comes back. The page goes on trying for as long as it
	// takes, and catches up, with the toasts or without them. Turn it on
	// where drops are expected and short, such as an app in a phone's web
	// view, whose server pauses each time the app goes to the background.
	HideConnectionNotifications bool

	// HideLoadingBar turns off the thin bar across the top of the page that
	// shows while a request is in flight. Every other animation is unchanged;
	// AnimationModeNone turns them all off. Turn it on for pages that poll or
	// refresh live often enough that the bar would show most of the time.
	HideLoadingBar bool
}

func (c *IridiumConfig) GetLocation() *time.Location {
	if c.TimeZone == nil {
		return time.Local
	}
	return c.TimeZone
}

// New returns a configuration with Iridium's defaults. Set at least AppKey and
// AppEncryptionKey before passing it to iridium.NewApp.
func New() *IridiumConfig {
	return &IridiumConfig{
		AppName:                   "Iridium",
		AppDescription:            "",
		AppKey:                    "",
		AppEncryptionKey:          "",
		FormStateKeyID:            "app",
		FormStateTokenLifetime:    8 * time.Hour,
		FormStateDraftLifetime:    24 * time.Hour,
		FormStateLimits:           formstate.DefaultLimits(),
		AppIcon:                   IridiumMark,
		AppLocale:                 "en",
		AppHost:                   "localhost",
		AppPort:                   "3333",
		EnableInternalLogging:     true,
		InternalLogLevel:          LogLevelInfo,
		DefaultScreenSize:         enum.PageSize8Xl,
		TimeZone:                  time.Local,
		MultiPartFormSizeBytes:    32 << 20, // 32MB
		MaxMultiPartFormSizeBytes: 32 << 20,
		EnableInternalAsserts:     true,
		HTMXPreload:               false,
		AnimationMode:             enum.AnimationModeFull,
		WarnOnUnsavedChanges:      false,
		InputDebounceMs:           DefaultInputDebounceMs,
		ShowStartupBanner:         true,
		LocalAssetsPath:           "/static/assets",
		RootFileStoragePath:       "./storage/files",
		RootFileTempStoragePath:   "./storage/tmp",
		NotificationPosition:      enum.NotificationPositionTopRight,
	}
}

// GetAnimationMode returns a supported animation mode, falling back to the
// default when a zero or invalid value is supplied.
func (c *IridiumConfig) GetAnimationMode() enum.AnimationMode {
	if c != nil && c.AnimationMode.IsValid() {
		return c.AnimationMode
	}
	return enum.AnimationModeFull
}

// GetNotificationPosition returns where toasts without a position of their
// own appear: NotificationPosition, or top-right when it is unset or unknown.
func (c *IridiumConfig) GetNotificationPosition() enum.NotificationPosition {
	if c != nil && c.NotificationPosition.IsValid() {
		return c.NotificationPosition
	}
	return enum.NotificationPositionTopRight
}

// GetNotificationPositionFor returns where toasts without a position of their
// own appear for account: the position it stores, when it implements
// user.NotificationPositionProvider with a valid one, or else
// GetNotificationPosition. A nil account (anonymous sessions) gets the app's.
func (c *IridiumConfig) GetNotificationPositionFor(account user.IUser) enum.NotificationPosition {
	if provider, ok := account.(user.NotificationPositionProvider); ok && !isNilValue(account) {
		if position := provider.GetNotificationPosition(); position.IsValid() {
			return position
		}
	}
	return c.GetNotificationPosition()
}

// isNilValue also catches a typed nil, such as a user lookup's (*User)(nil),
// whose methods would panic.
func isNilValue(v any) bool {
	if v == nil {
		return true
	}
	value := reflect.ValueOf(v)
	switch value.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice:
		return value.IsNil()
	}
	return false
}

// GetDefaultScreenSize returns the content width of pages that don't set
// their own: DefaultScreenSize, or 8xl when it is unset.
func (c *IridiumConfig) GetDefaultScreenSize() enum.PageSize {
	if c == nil || c.DefaultScreenSize == "" {
		return enum.PageSize8Xl
	}
	return c.DefaultScreenSize
}

// DefaultInputDebounceMs is InputDebounceMs in the config New returns.
const DefaultInputDebounceMs uint = 500

// GetInputDebounceMs returns the global input debounce rate. A value of 0
// means no debounce is applied.
func (c *IridiumConfig) GetInputDebounceMs() uint {
	if c == nil {
		return 0
	}
	return c.InputDebounceMs
}

// MinAppKeyBytes is the shortest AppKey accepted, in bytes after base64
// decoding. The key signs every session cookie with HMAC-SHA256, so a shorter
// one makes sessions easier to forge.
const MinAppKeyBytes = 32

const keyHelp = "Generate the keys with: openssl rand -base64 64 (app_key) and openssl rand -base64 32 (app_encryption_key)"

// Validate reports what keeps c from running an app: keys that are missing,
// too short or not base64, a cookie prefix that isn't one, form-state
// settings that don't hold. NewApp returns it as its error.
func (c *IridiumConfig) Validate() error {
	if c.AppKey == "" || c.AppEncryptionKey == "" {
		return errors.New("app_key and app_encryption_key must be set in config to secure random values. " + keyHelp)
	}
	if err := c.validateKeys(); err != nil {
		return errors.New(err.Error() + ". " + keyHelp)
	}
	if err := validateCookiePrefix(c.CookiePrefix); err != nil {
		return err
	}
	if _, err := c.NewFormStateCodec(); err != nil {
		return errors.New("form-state configuration is invalid: " + err.Error())
	}
	return nil
}

// InternalAsserts reports whether Iridium's internal asserts panic:
// EnableInternalAsserts, in development (EnvDevelopment or EnvTest) only.
// NewApp sets the logger's switch from it.
func (c *IridiumConfig) InternalAsserts() bool {
	return c != nil && c.EnableInternalAsserts && c.IsDevelopment()
}

// IsDevelopment reports whether AppEnv relaxes the safety defaults:
// EnvDevelopment or EnvTest (see AppEnv).
func (c *IridiumConfig) IsDevelopment() bool {
	// The two values are named, so a value that is neither (Env(7)) keeps
	// the safety defaults instead of relaxing them.
	return c != nil && (c.AppEnv == EnvDevelopment || c.AppEnv == EnvTest)
}

// IsProduction reports whether the app runs with production settings: with
// EnvProduction, the zero value of AppEnv.
func (c *IridiumConfig) IsProduction() bool {
	return !c.IsDevelopment()
}

func (c *IridiumConfig) GetCookieSecure() bool {
	if c.CookieSecure != nil {
		return *c.CookieSecure
	}
	return c.IsProduction()
}

// GetCookieSecureForRequest reports whether the cookies written for a request
// are Secure: CookieSecure when it is set, otherwise outside development (see
// AppEnv). The request's Host doesn't relax it: a reverse proxy on the same
// machine forwards public traffic with a loopback Host (nginx's default).
// Chromium and Firefox accept a Secure cookie from http://localhost, so local
// sign-in works there either way; set AppEnv to EnvDevelopment for local work.
func (c *IridiumConfig) GetCookieSecureForRequest(_ *http.Request) bool {
	return c.GetCookieSecure()
}

func (c *IridiumConfig) GetCookieHTTPOnly() bool {
	if c.CookieHTTPOnly != nil {
		return *c.CookieHTTPOnly
	}
	return true
}

func (c *IridiumConfig) GetCookieSameSite() http.SameSite {
	if c.CookieSameSite != nil {
		return *c.CookieSameSite
	}
	return http.SameSiteStrictMode
}

// GetStrictTransportSecurity returns the HSTS header value to send in
// production (see StrictTransportSecurity).
func (c *IridiumConfig) GetStrictTransportSecurity() string {
	if c != nil && c.StrictTransportSecurity != "" {
		return c.StrictTransportSecurity
	}
	return "max-age=31536000"
}

// GetBulkActionMaxSelection returns BulkActionMaxSelection, or 1000 when it
// is not set.
func (c *IridiumConfig) GetBulkActionMaxSelection() int {
	if c != nil && c.BulkActionMaxSelection > 0 {
		return c.BulkActionMaxSelection
	}
	return 1000
}

// GetReadTimeout returns ReadTimeout, or 30 seconds when it is not set.
func (c *IridiumConfig) GetReadTimeout() time.Duration {
	if c != nil && c.ReadTimeout > 0 {
		return c.ReadTimeout
	}
	return 30 * time.Second
}

// GetCookiePath returns the path Iridium's cookies are written with: CookiePath,
// or "/" when it is not set.
func (c *IridiumConfig) GetCookiePath() string {
	if c != nil && c.CookiePath != "" {
		return c.CookiePath
	}
	return "/"
}

// DefaultCookiePrefix is the CookiePrefix used when none is set.
const DefaultCookiePrefix = "ir-"

// GetCookiePrefix returns CookiePrefix, or DefaultCookiePrefix when it is not
// set.
func (c *IridiumConfig) GetCookiePrefix() string {
	if c != nil && c.CookiePrefix != "" {
		return c.CookiePrefix
	}
	return DefaultCookiePrefix
}

// SessionCookieName names the signed-in user's session and its cookie.
func (c *IridiumConfig) SessionCookieName() string {
	return c.GetCookiePrefix() + "session"
}

// CSRFCookieName names the session (and its cookie) that keeps the CSRF
// token.
func (c *IridiumConfig) CSRFCookieName() string {
	return c.GetCookiePrefix() + "csrf"
}

// AnonCookieName names the cookie of a visitor who isn't signed in.
func (c *IridiumConfig) AnonCookieName() string {
	return c.GetCookiePrefix() + "anon-id"
}

// validateCookiePrefix refuses a prefix that can't start a cookie name:
// net/http drops a cookie with an invalid name without an error, which would
// leave nobody able to sign in.
func validateCookiePrefix(prefix string) error {
	for _, r := range prefix {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_', r == '.':
		default:
			return fmt.Errorf("cookie_prefix %q may only use letters, digits, '-', '_' and '.'", prefix)
		}
	}
	return nil
}

// CookieOptions returns the options for every cookie Iridium writes (the auth
// session, the CSRF token and the anonymous session ID), so a cookie is
// always deleted with the same path and domain it was set with. A negative
// maxAge deletes the cookie.
func (c *IridiumConfig) CookieOptions(r *http.Request, maxAge int) *sessions.Options {
	if c == nil {
		return &sessions.Options{Path: "/", MaxAge: maxAge, HttpOnly: true, SameSite: http.SameSiteStrictMode}
	}
	return &sessions.Options{
		Path:     c.GetCookiePath(),
		Domain:   c.CookieDomain,
		MaxAge:   maxAge,
		HttpOnly: c.GetCookieHTTPOnly(),
		Secure:   c.GetCookieSecureForRequest(r),
		SameSite: c.GetCookieSameSite(),
	}
}

func (c *IridiumConfig) GetSessionMaxAge() int {
	if c.SessionMaxAge > 0 {
		return int(c.SessionMaxAge.Seconds())
	}
	return 8 * 60 * 60
}

func (c *IridiumConfig) GetAnonCookieMaxAge() int {
	if c.AnonCookieMaxAge > 0 {
		return int(c.AnonCookieMaxAge.Seconds())
	}
	return 24 * 60 * 60 * 30
}

// validateKeys checks the keys before the app uses them: AppKey must be at
// least MinAppKeyBytes long, and AppEncryptionKey exactly 32 bytes (the form
// state cipher's key size, and AES-256 for the session cookies).
func (c *IridiumConfig) validateKeys() error {
	appKey, err := base64.StdEncoding.DecodeString(c.AppKey)
	if err != nil {
		return errors.New("app_key could not be base64 decoded: " + err.Error())
	}
	if len(appKey) < MinAppKeyBytes {
		return fmt.Errorf("app_key is %d bytes; it signs every session cookie and must be at least %d random bytes", len(appKey), MinAppKeyBytes)
	}
	encryptionKey, err := base64.StdEncoding.DecodeString(c.AppEncryptionKey)
	if err != nil {
		return errors.New("app_encryption_key could not be base64 decoded: " + err.Error())
	}
	if len(encryptionKey) != 32 {
		return fmt.Errorf("app_encryption_key is %d bytes; it must be exactly 32 random bytes", len(encryptionKey))
	}
	return nil
}

func (c *IridiumConfig) GetBase64Keys() ([]byte, []byte) {
	appKey, err := base64.StdEncoding.DecodeString(c.AppKey)
	if err != nil {
		panic("app_key could not be base64 decoded: " + err.Error())
	}
	encryptKey, err := base64.StdEncoding.DecodeString(c.AppEncryptionKey)
	if err != nil {
		panic("app_encryption_key could not be base64 decoded: " + err.Error())
	}
	return appKey, encryptKey
}

// NewFormStateCodec constructs the checkpoint codec from the decoded
// application encryption key and the configured read-only rotation keys.
func (c *IridiumConfig) NewFormStateCodec() (*formstate.Codec, error) {
	if c == nil {
		return nil, errors.New("Iridium configuration is unavailable")
	}
	keyID := c.FormStateKeyID
	if keyID == "" {
		keyID = "app"
	}
	material, err := base64.StdEncoding.DecodeString(c.AppEncryptionKey)
	if err != nil {
		return nil, errors.New("app_encryption_key could not be base64 decoded")
	}
	return formstate.NewCodec(formstate.Config{
		Active:        formstate.Key{ID: keyID, Material: material},
		Previous:      append([]formstate.Key(nil), c.FormStatePreviousKeys...),
		TokenLifetime: c.FormStateTokenLifetime,
		DraftLifetime: c.FormStateDraftLifetime,
		Limits:        c.FormStateLimits,
	})
}

// defaultConfig is the config of a context that belongs to no app. AppEnv is
// EnvProduction, so it has production settings.
func defaultConfig() *IridiumConfig {
	cfg := New()
	cfg.EnableInternalAsserts = false
	return cfg
}
