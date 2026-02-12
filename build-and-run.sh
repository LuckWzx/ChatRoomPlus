#!/bin/bash
# 构建和运行聊天室应用的脚本

echo "构建聊天室应用..."

# 构建所有服务
docker-compose build

echo "启动聊天室服务..."
# 启动服务（分离模式运行，不占用终端）
docker-compose up -d

echo "服务已启动！"
echo "服务器将在端口 8888 上运行"
echo "要查看日志，请运行: docker-compose logs -f server"
echo "要停止服务，请运行: docker-compose down"