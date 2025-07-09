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

# Run the templ generate command
templ generate --watch --proxy="http://localhost:3333" --cmd="go run ."
