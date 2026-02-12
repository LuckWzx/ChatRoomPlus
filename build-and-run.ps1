# PowerShell脚本：构建和运行聊天室应用

Write-Host "构建聊天室应用..." -ForegroundColor Green

# 构建所有服务
docker-compose build

Write-Host "启动聊天室服务..." -ForegroundColor Green
# 启动服务（分离模式运行，不占用终端）
docker-compose up -d

Write-Host "服务已启动！" -ForegroundColor Green
Write-Host "服务器将在端口 8888 上运行" -ForegroundColor Yellow
Write-Host "要查看日志，请运行: docker-compose logs -f server" -ForegroundColor Yellow
Write-Host "要停止服务，请运行: docker-compose down" -ForegroundColor Yellow