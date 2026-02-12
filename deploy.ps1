# PowerShell 部署脚本
param(
    [Parameter(Mandatory=$false)]
    [ValidateSet("up", "down", "build", "logs", "restart")]
    [string]$Action = "up"
)

Write-Host "=================================" -ForegroundColor Green
Write-Host "ChatRoomPlus Docker 部署脚本" -ForegroundColor Green
Write-Host "=================================" -ForegroundColor Green

$projectDir = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location $projectDir

switch ($Action) {
    "up" {
        Write-Host "启动 ChatRoomPlus 服务..." -ForegroundColor Yellow
        docker-compose up -d
        
        if ($LASTEXITCODE -eq 0) {
            Write-Host "服务启动成功!" -ForegroundColor Green
            Write-Host "MySQL 服务: localhost:3306" -ForegroundColor Cyan
            Write-Host "Server 服务: localhost:8888" -ForegroundColor Cyan
        } else {
            Write-Host "服务启动失败!" -ForegroundColor Red
        }
    }
    
    "down" {
        Write-Host "停止 ChatRoomPlus 服务..." -ForegroundColor Yellow
        docker-compose down
        Write-Host "服务已停止" -ForegroundColor Green
    }
    
    "build" {
        Write-Host "构建 ChatRoomPlus 镜像..." -ForegroundColor Yellow
        docker-compose build
        if ($LASTEXITCODE -eq 0) {
            Write-Host "镜像构建成功!" -ForegroundColor Green
        } else {
            Write-Host "镜像构建失败!" -ForegroundColor Red
        }
    }
    
    "logs" {
        Write-Host "查看服务日志..." -ForegroundColor Yellow
        docker-compose logs -f
    }
    
    "restart" {
        Write-Host "重启 ChatRoomPlus 服务..." -ForegroundColor Yellow
        docker-compose down
        docker-compose up -d
        if ($LASTEXITCODE -eq 0) {
            Write-Host "服务重启成功!" -ForegroundColor Green
        } else {
            Write-Host "服务重启失败!" -ForegroundColor Red
        }
    }
}

Write-Host "=================================" -ForegroundColor Green