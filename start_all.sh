#!/bin/bash

echo "Starting Trading Engine Services..."

# 1. Start Brain (Python)
# We use -- bash -c '...' to keep the window open after command finishes or fails
gnome-terminal --title="Brain (Python)" -- bash -c "cd brain; source .venv/bin/activate; python3 server.py; exec bash"

# 2. Start Backend (Go)
gnome-terminal --title="Backend (Go)" -- bash -c "cd backend; go run cmd/api/main.go; exec bash"

# 3. Start Frontend (Next.js)
gnome-terminal --title="Frontend (Next.js)" -- bash -c "cd frontend; npm run dev; exec bash"

echo "All services launched in new terminal windows!"