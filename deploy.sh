#!/bin/bash

# Shell 部署脚本
set -e

PROJECT_DIR=$(dirname "$0")
cd "$PROJECT_DIR"

ACTION=${1:-up}

echo "================================="
echo "ChatRoomPlus Docker 部署脚本"
echo "================================="

case $ACTION in
    up)
        echo "启动 ChatRoomPlus 服务..."
        docker-compose up -d
        
        if [ $? -eq 0 ]; then
            echo "服务启动成功!"
            echo "MySQL 服务: localhost:3306"
            echo "Server 服务: localhost:8888"
        else
            echo "服务启动失败!"
            exit 1
        fi
        ;;
        
    down)
        echo "停止 ChatRoomPlus 服务..."
        docker-compose down
        echo "服务已停止"
        ;;
        
    build)
        echo "构建 ChatRoomPlus 镜像..."
        docker-compose build
        if [ $? -eq 0 ]; then
            echo "镜像构建成功!"
        else
            echo "镜像构建失败!"
            exit 1
        fi
        ;;
        
    logs)
        echo "查看服务日志..."
        docker-compose logs -f
        ;;
        
    restart)
        echo "重启 ChatRoomPlus 服务..."
        docker-compose down
        docker-compose up -d
        if [ $? -eq 0 ]; then
            echo "服务重启成功!"
        else
            echo "服务重启失败!"
            exit 1
        fi
        ;;
        
    *)
        echo "用法: $0 {up|down|build|logs|restart}"
        echo "  up      - 启动服务 (默认)"
        echo "  down    - 停止服务"
        echo "  build   - 构建镜像"
        echo "  logs    - 查看日志"
        echo "  restart - 重启服务"
        exit 1
        ;;
esac

echo "================================="