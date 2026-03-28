# ERP项目启动脚本
# 分别启动各个服务

Write-Host "Starting ERP Services..." -ForegroundColor Green

# 启动Go后端服务
Write-Host "Starting Go Backend Service..." -ForegroundColor Yellow
Start-Process powershell -ArgumentList "-NoExit", "-Command", "cd e:\原理\trae\erp-code\backend-go; go mod tidy; go run cmd\main.go" -WindowStyle Normal

# 等待Go服务启动
Start-Sleep -Seconds 3

# 启动Python AI服务
Write-Host "Starting Python AI Service..." -ForegroundColor Yellow
Start-Process powershell -ArgumentList "-NoExit", "-Command", "cd e:\原理\trae\erp-code\ai-service; pip install -r requirements.txt; uvicorn app.main:app --host 0.0.0.0 --port 8000 --reload" -WindowStyle Normal

# 等待AI服务启动
Start-Sleep -Seconds 3

# 启动前端主应用
Write-Host "Starting Frontend Main App..." -ForegroundColor Yellow
Start-Process powershell -ArgumentList "-NoExit", "-Command", "cd e:\原理\trae\erp-code\frontend\main-app; npm install; npm run dev" -WindowStyle Normal

Write-Host "All services started!" -ForegroundColor Green
Write-Host "Services:" -ForegroundColor Cyan
Write-Host "  - Go Backend: http://localhost:8080" -ForegroundColor White
Write-Host "  - AI Service: http://localhost:8000" -ForegroundColor White
Write-Host "  - Frontend:   http://localhost:5173" -ForegroundColor White
