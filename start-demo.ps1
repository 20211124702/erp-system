# ERP项目演示启动脚本
# 使用简化版本快速启动

Write-Host "=====================================" -ForegroundColor Cyan
Write-Host "    ERP系统演示启动脚本" -ForegroundColor Cyan
Write-Host "=====================================" -ForegroundColor Cyan
Write-Host ""

# 检查端口占用
Write-Host "检查端口状态..." -ForegroundColor Yellow

$ports = @(8080, 8000, 5173)
foreach ($port in $ports) {
    $connection = Get-NetTCPConnection -LocalPort $port -ErrorAction SilentlyContinue
    if ($connection) {
        Write-Host "  端口 $port 已被占用" -ForegroundColor Red
    } else {
        Write-Host "  端口 $port 可用" -ForegroundColor Green
    }
}

Write-Host ""
Write-Host "=====================================" -ForegroundColor Cyan
Write-Host "启动选项:" -ForegroundColor White
Write-Host "  1. 启动前端演示 (仅前端界面)" -ForegroundColor Green
Write-Host "  2. 启动AI服务演示 (Python)" -ForegroundColor Green
Write-Host "  3. 启动完整演示 (所有服务)" -ForegroundColor Green
Write-Host "  4. 退出" -ForegroundColor Red
Write-Host "=====================================" -ForegroundColor Cyan

$choice = Read-Host "请选择 (1-4)"

switch ($choice) {
    "1" {
        Write-Host "启动前端演示..." -ForegroundColor Green
        cd e:\原理\trae\erp-code\frontend\main-app
        if (!(Test-Path node_modules)) {
            Write-Host "安装依赖..." -ForegroundColor Yellow
            npm install
        }
        npm run dev
    }
    "2" {
        Write-Host "启动AI服务演示..." -ForegroundColor Green
        cd e:\原理\trae\erp-code\ai-service
        if (!(Test-Path venv)) {
            Write-Host "创建虚拟环境..." -ForegroundColor Yellow
            python -m venv venv
        }
        .\venv\Scripts\activate
        Write-Host "安装依赖..." -ForegroundColor Yellow
        pip install fastapi uvicorn
        uvicorn app.main:app --host 0.0.0.0 --port 8000 --reload
    }
    "3" {
        Write-Host "启动完整演示..." -ForegroundColor Green
        
        # 启动AI服务
        Write-Host "启动AI服务..." -ForegroundColor Yellow
        Start-Process powershell -ArgumentList "-NoExit", "-Command", "cd e:\原理\trae\erp-code\ai-service; if (!(Test-Path venv)) { python -m venv venv }; .\venv\Scripts\activate; pip install fastapi uvicorn pydantic -q; uvicorn app.main:app --host 0.0.0.0 --port 8000" -WindowStyle Normal
        
        Start-Sleep -Seconds 2
        
        # 启动前端
        Write-Host "启动前端..." -ForegroundColor Yellow
        Start-Process powershell -ArgumentList "-NoExit", "-Command", "cd e:\原理\trae\erp-code\frontend\main-app; if (!(Test-Path node_modules)) { npm install }; npm run dev" -WindowStyle Normal
        
        Write-Host ""
        Write-Host "服务已启动:" -ForegroundColor Green
        Write-Host "  AI服务: http://localhost:8000" -ForegroundColor White
        Write-Host "  前端:   http://localhost:5173" -ForegroundColor White
        Write-Host "  API文档: http://localhost:8000/docs" -ForegroundColor White
    }
    "4" {
        Write-Host "退出" -ForegroundColor Red
        exit
    }
    default {
        Write-Host "无效选择" -ForegroundColor Red
    }
}
