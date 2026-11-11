# Serving

Iridium is an `http.Handler` (your `*http.ServeMux`) plus a server it runs for you. There are two ways to run it.

## `Serve`: Iridium owns the process

```go
if err := iridium.NewIridiumApp(cfg).RegisterPanels(admin).Serve(mux); err != nil {
	log.Fatal(err)
}
```

`Serve`:

- binds `AppHost:AppPort`. In development, a port in use moves it to the next free one, up to ten ports; in
  production a busy port is an error. Port `0` takes any free port;
- prints the startup banner (`ShowStartupBanner`);
- blocks until SIGINT or SIGTERM. It then refuses new connections, gives in-flight requests up to 30 seconds and
  closes open SSE streams so they don't hold the drain. It returns nil after that shutdown and an error when the
  server can't start or stops for another reason. It never exits the process.

## `ServeListener`: your program owns the process

```go
ln, err := net.Listen("tcp", "127.0.0.1:0")
if err != nil {
	log.Fatal(err)
}
url := "http://" + ln.Addr().String() + "/admin" // known before anything is served

ctx, stop := context.WithCancel(context.Background())
defer stop()
go func() {
	if err := app.ServeListener(ctx, mux, ln); err != nil {
		log.Print(err)
	}
}()
// ... open a window on url; call stop() when it closes.
```

`ServeListener` serves on a listener you have already bound:

- you know the address before the first request, so a desktop window, a test or a parent process can use it at
  once; a request that arrives before serving starts waits in the listener's backlog;
- it installs no signal handler and prints no banner: cancelling `ctx` is how it stops, with the same 30-second
  drain and SSE close as `Serve`;
- it sets `AppPort` to the listener's port when the listener is TCP, and leaves `AppHost` as configured;
- it closes `ln` when it returns.

Both apply the same server settings: header and read timeouts (`ReadTimeout`), a 64 KiB header limit and no write
timeout, so SSE streams stay open.

`iridium.Serve(mux, app)` and `iridium.ServeListener(ctx, handler, app, ln)` are the package-level forms; they
expect `app.Initialize(mux)` to have run, which the methods do for you. The package-level `ServeListener` takes any
`http.Handler`, so a program can put its own handler in front of the mux (a desktop shell's access check, for
example). Initialize the app once: check `app.Initialized()` before calling `app.Initialize(mux)` yourself.
