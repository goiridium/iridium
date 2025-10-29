.PHONY: kill-ports live live_backend live/templ live/server live/tailwind live/esbuild live/sync_assets wait-for-server

# Kill any process bound to the dev ports before starting watchers
kill-ports:
	@for port in 3333 7331 8080; do \
	   pids=$$(lsof -ti tcp:$$port); \
	   if [ -n "$$pids" ]; then \
	      echo "Killing process(es) on port $$port: $$pids"; \
	      kill -9 $$pids || true; \
	   else \
	      echo "No process found on port $$port"; \
	   fi; \
	done
	@sleep 1

# Wait for server to be ready on port 3333
wait-for-server:
	@echo "Waiting for server on port 3333..."
	@for i in $$(seq 1 30); do \
		if curl -s http://localhost:3333 > /dev/null 2>&1; then \
			echo "Server is ready!"; \
			break; \
		fi; \
		if [ $$i -eq 30 ]; then \
			echo "Server failed to start within 30 seconds"; \
			exit 1; \
		fi; \
		sleep 1; \
	done


live/templ: wait-for-server
	templ generate --watch --proxy="http://localhost:8080" --open-browser=false -v

tmp/bin:
	mkdir -p tmp/bin

# run air to detect any go file changes to re-build and re-run the server.
live/server: tmp/bin
	air \
	--build.cmd "go build -o tmp/bin/main ./_app/main && chmod +x tmp/bin/main" \
	--build.bin "./tmp/bin/main" \
	--build.delay "100" \
	--build.exclude_dir "node_modules" \
	--build.exclude_dir "view/icons" \
	--build.include_ext "go" \
	--build.stop_on_error "true" \
	--misc.clean_on_exit true

# run tailwindcss to generate the styles.css bundle in watch mode.
live/tailwind:
	npx @tailwindcss/cli --input ./static/core.css --output ./static/assets/css/core.css --minify --watch

# run esbuild to generate the index.js bundle in watch mode.
live/esbuild:
	npx --yes esbuild ./scripts/iridium.js \
		--bundle --minify --platform=node \
		--outdir=./static/assets/js --watch

	# Compress after build
	brotli -kf ./static/assets/js/iridium.js


# watch for any js or css change in the assets/ folder, then reload the browser via templ proxy.
live/sync_assets: wait-for-server
	air \
	--build.cmd "templ generate --notify-proxy" \
	--build.bin "/usr/bin/true" \
	--build.delay "100" \
	--build.exclude_dir "" \
	--build.include_dir "static/" \
	--build.include_ext "js,css"

live: kill-ports
	@echo "Starting server first..."
	@make live/server & \
	SERVER_PID=$$!; \
	make wait-for-server && \
	echo "Starting remaining processes..." && \
	make -j4 live/templ live/tailwind live/esbuild live/sync_assets || (kill $$SERVER_PID 2>/dev/null; exit 1)

live_backend: kill-ports
	@make live/server & \
	SERVER_PID=$$!; \
	make wait-for-server && \
	make live/templ || (kill $$SERVER_PID 2>/dev/null; exit 1)