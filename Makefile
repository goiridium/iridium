.PHONY: live live/server live/templ live/tailwind live/vite

# Run all watchers in parallel
live:
	make -j4 live/server live/templ live/tailwind live/vite

# Go Server (Air) - Builds and runs the binary
live/server:
	mkdir -p tmp/bin
	air \
	--build.cmd "go build -o tmp/bin/main ./_app/main && chmod +x tmp/bin/main" \
	--build.bin "./tmp/bin/main" \
	--build.exclude_dir "node_modules" \
	--build.include_ext "go" \
	--misc.clean_on_exit true

# Templ - Watches .templ files and proxies requests to localhost:3333
live/templ:
	templ generate --watch --proxy="http://localhost:3333" --open-browser=false

# Tailwind - Watches input css
live/tailwind:
	npx @tailwindcss/cli --input ./static/core.css --output ./static/assets/css/core.css --minify --watch

# Vite - Watches JS bundles
live/vite:
	npx vite build --watch