.PHONY: kill-ports live live_backend live/templ live/server live/tailwind live/esbuild live/sync_assets wait-for-server wait-for-proxy

# Kill any process bound to the dev ports before starting watchers
kill-ports:
	@for port in 3333 7331 8080; do \
	   pids=$$(lsof -ti tcp:$$port 2>/dev/null); \
	   if [ -n "$$pids" ]; then \
	      echo "Killing process(es) on port $$port: $$pids"; \
	      kill -9 $$pids 2>/dev/null || true; \
	   else \
	      echo "No process found on port $$port"; \
	   fi; \
	done
	@sleep 1

# Wait for server to be ready on port 8080
wait-for-server:
	@echo "Waiting for server on port 8080..."
	@for i in $$(seq 1 60); do \
		if curl -s http://localhost:8080 > /dev/null 2>&1; then \
			echo "Server is ready on port 8080!"; \
			sleep 1; \
			break; \
		fi; \
		if [ $$i -eq 60 ]; then \
			echo "Server failed to start within 60 seconds"; \
			exit 1; \
		fi; \
		sleep 1; \
	done

# Wait for templ proxy to be ready on port 7331
wait-for-proxy:
	@echo "Waiting for templ proxy on port 7331..."
	@for i in $$(seq 1 30); do \
		if curl -s http://localhost:7331 > /dev/null 2>&1; then \
			echo "Templ proxy is ready!"; \
			sleep 1; \
			break; \
		fi; \
		if [ $$i -eq 30 ]; then \
			echo "Templ proxy failed to start within 30 seconds"; \
			exit 1; \
		fi; \
		sleep 1; \
	done

tmp/bin:
	@mkdir -p tmp/bin

# run air to detect any go file changes to re-build and re-run the server.
live/server: tmp/bin
	@air \
	--build.cmd "go build -o tmp/bin/main ." \
	--build.bin "./tmp/bin/main" \
	--build.delay "100" \
	--build.exclude_dir "node_modules" \
	--build.exclude_dir "view/icons" \
	--build.include_ext "go" \
	--build.stop_on_error "false" \
	--build.send_interrupt "true" \
	--misc.clean_on_exit "true"

live/templ:
	@templ generate --watch --proxy="http://localhost:8080" --open-browser=false -v

# run tailwindcss to generate the styles.css bundle in watch mode.
live/tailwind:
	@npx @tailwindcss/cli --input ./static/core.css --output ./static/assets/css/core.css --minify --watch

# run esbuild to generate the index.js bundle in watch mode.
live/esbuild:
	@npx --yes esbuild ./scripts/iridium.js --platform=node --bundle --outdir=./static/assets/js --minify --watch

# watch for any js or css change in the assets/ folder, then reload the browser via templ proxy.
live/sync_assets: wait-for-proxy
	@air \
	--build.cmd "templ generate --notify-proxy" \
	--build.bin "/bin/true" \
	--build.delay "100" \
	--build.exclude_dir "" \
	--build.include_dir "static/" \
	--build.include_ext "js,css"

live: kill-ports
	@echo "Starting all development watchers..."
	@trap 'kill 0' EXIT; \
	make live/server & \
	sleep 3; \
	make wait-for-server && \
	make live/templ & \
	sleep 2; \
	make live/tailwind & \
	make live/esbuild & \
	make live/sync_assets & \
	wait

live_backend: kill-ports
	@echo "Starting backend watchers..."
	@trap 'kill 0' EXIT; \
	make live/server & \
	sleep 3; \
	make wait-for-server && \
	make live/templ & \
	wait