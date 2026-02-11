#!/bin/bash

# Get the absolute path of the current directory
DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"

echo "Starting Trading Engine Services..."

# 1. Start Brain (Python)
osascript -e "tell application \"Terminal\" to do script \"cd '$DIR/brain' && source .venv/bin/activate && python3 server.py\""

# 2. Start Backend (Go)
osascript -e "tell application \"Terminal\" to do script \"cd '$DIR/backend' && go run cmd/api/main.go\""

# 3. Start Frontend (Next.js)
osascript -e "tell application \"Terminal\" to do script \"cd '$DIR/frontend' && npm run dev\""

echo "All services launched in new Terminal windows!"