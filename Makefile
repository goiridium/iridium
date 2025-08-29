.PHONY: kill-ports live live_backend live/templ live/server live/tailwind live/esbuild live/sync_assets

# Kill any process bound to the dev ports before starting watchers
kill-ports:
	@for port in 3333 7331; do \
		pids=$$(lsof -ti tcp:$$port); \
		if [ -n "$$pids" ]; then \
			echo "Killing process(es) on port $$port: $$pids"; \
			kill -9 $$pids || true; \
		else \
			echo "No process found on port $$port"; \
		fi; \
	done

# run templ generation in watch mode to detect all .templ files and
# re-create _templ.txt files on change, then send reload event to browser.
# Default url: http://localhost:7331
live/templ:
	templ generate --watch --proxy="http://localhost:8080" --open-browser=false -v

tmp/bin:
	mkdir -p tmp/bin

# run air to detect any go file changes to re-build and re-run the server.
live/server: tmp/bin
	air \
	--build.cmd "mkdir -p tmp/bin && go build -o tmp/bin/main ." --build.bin "./tmp/bin/main" --build.delay "100" \
	--build.exclude_dir "node_modules" \
	--build.exclude_dir "view/icons" \
	--build.include_ext "go" \
	--build.stop_on_error "false" \
	--misc.clean_on_exit true


# run tailwindcss to generate the styles.css bundle in watch mode.
live/tailwind:
	npx @tailwindcss/cli --input ./static/core.css --output ./static/assets/css/core.css --minify --watch

# run esbuild to generate the index.js bundle in watch mode.
live/esbuild:
	 npx --yes esbuild ./scripts/iridium.js --platform=node --bundle --outdir=./static/assets/js --minify --watch

# watch for any js or css change in the assets/ folder, then reload the browser via templ proxy.
live/sync_assets:
	air \
	--build.cmd "templ generate --notify-proxy" \
	--build.bin "/usr/bin/true" \
	--build.delay "100" \
	--build.exclude_dir "" \
	--build.include_dir "static/" \
	--build.include_ext "js,css"

# start all 5 watch processes in parallel.
live: kill-ports
	make -j5 live/templ live/server live/tailwind live/esbuild live/sync_assets

live_backend: kill-ports
	make -j2 live/templ live/server