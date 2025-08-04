#!/bin/bash

# Kill any process running on ports 3333 and 7331
for port in 3333 7331; do
  pid=$(lsof -ti tcp:$port)
  if [ -n "$pid" ]; then
    echo "Killing process on port $port (PID: $pid)"
    kill -9 $pid
  else
    echo "No process found on port $port"
  fi
done

# Start Tailwind watcher
echo "Starting Tailwind CSS watcher..."
npx @tailwindcss/cli --input ./static/core.css --output ./static/core-compiled.css --watch &
# Capture the Tailwind process ID
TAILWIND_PID=$!

# Run templ with watch
echo "Starting Templ watcher..."
templ generate --watch --proxy="http://localhost:3333" --cmd="go run ."

# If the Templ process exits, kill Tailwind watcher
kill $TAILWIND_PID
