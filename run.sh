#!/bin/bash

# Kill processes on ports
for port in 3333 7331; do
  pid=$(lsof -ti tcp:$port)
  if [ -n "$pid" ]; then
    echo "Killing process on port $port (PID: $pid)"
    kill -9 $pid
  else
    echo "No process found on port $port"
  fi
done

# Start Tailwind in background with unbuffered output
npx @tailwindcss/cli --input ./static/core.css --output ./static/assets/css/core.css --watch | stdbuf -o0 cat &
TAILWIND_PID=$!

# Trap exit to ensure Tailwind is killed
trap "kill $TAILWIND_PID" EXIT

# Run templ with watch
templ generate --watch --proxy="http://localhost:3333" --cmd="go run ."
