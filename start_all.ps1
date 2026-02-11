Write-Host "Starting Trading Engine Services..." -ForegroundColor Green

# 1. Start Brain (Python gRPC Service)
Write-Host "Launching Brain..." -ForegroundColor Cyan
Start-Process powershell -ArgumentList "-NoExit", "-Command", "& { cd brain; if (Test-Path .venv) { Write-Host 'Activating Brain venv...'; .\.venv\Scripts\Activate.ps1 }; python server.py }"

# 2. Start Backend (Go API)
Write-Host "Launching Backend..." -ForegroundColor Cyan
Start-Process powershell -ArgumentList "-NoExit", "-Command", "& { cd backend; go run cmd/api/main.go }"

# 3. Start Frontend (Next.js)
Write-Host "Launching Frontend..." -ForegroundColor Cyan
Start-Process powershell -ArgumentList "-NoExit", "-Command", "& { cd frontend; npm run dev }"

Write-Host "All services launched in new windows!" -ForegroundColor Green
