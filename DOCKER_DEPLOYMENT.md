# ChatRoomPlus Docker 部署指南

## 项目概述

ChatRoomPlus 是一个基于 Go 语言开发的聊天室应用，包含服务端和客户端两部分。

## 部署前准备

### 1. 环境要求

- Docker Engine >= 18.06.0
- Docker Compose >= 1.21.0
- Git

### 2. 克隆项目

```bash
git clone <your-repo-url>
cd chatroomPlus
```

### 3. 配置环境变量

复制 `.env.example` 为 `.env` 并根据实际情况修改配置：

```bash
cp .env.example .env
```

编辑 `.env` 文件中的数据库配置：

```env
# 数据库配置
DB_HOST=localhost
DB_PORT=3306
DB_USER=chatuser
DB_PASSWORD=chatpass
DB_NAME=demo_ecommerce
DB_ROOT_PASSWORD=rootpassword

# 服务器配置
SERVER_HOST=0.0.0.0
SERVER_PORT=8888
```

## 快速部署

### 1. 构建并启动所有服务

```bash
docker-compose up -d
```

### 2. 查看服务状态

```bash
docker-compose ps
```

### 3. 查看日志

```bash
# 查看所有服务日志
docker-compose logs

# 查看特定服务日志
docker-compose logs server
docker-compose logs mysql
```

## 服务说明

### MySQL 数据库服务

- 容器名称: `chatroom-mysql`
- 端口映射: 主机 3306 -> 容器 3306
- 数据持久化: 使用 `mysql_data` 卷存储数据
- 健康检查: 自动检测 MySQL 是否正常运行

### 服务端

- 容器名称: `chatroom-server`
- 端口映射: 主机 8888 -> 容器 8888
- 依赖: 等待 MySQL 服务健康后启动
- 健康检查: 检测端口 8888 是否开放

### 客户端

- 容器名称: `chatroom-client`
- 注意: 客户端主要用于测试，实际使用时可能需要交互式运行

## 手动运行客户端

由于客户端需要交互，建议单独运行：

```bash
# 交互式运行客户端
docker run -it --network chatroomplus_chatnet --rm chatroomplus_client

# 或者连接到正在运行的服务
docker-compose run --rm client
```

## 构建自定义镜像

如果你想重新构建镜像：

```bash
# 构建服务端镜像
docker build -f Dockerfile -t chatroom-server .

# 构建客户端镜像
docker build -f Dockerfile.client -t chatroom-client .
```

## 管理命令

### 停止所有服务

```bash
docker-compose down
```

### 停止并删除数据卷

```bash
docker-compose down -v
```

### 重建镜像并启动

```bash
docker-compose up -d --build
```

### 扩展服务端实例

```bash
docker-compose up -d --scale server=2
```

## 故障排除

### 1. 数据库连接问题

检查 `.env` 文件中的数据库配置是否正确，确认服务间的网络连接。

### 2. 端口冲突

确保主机上的 3306 和 8888 端口未被占用。

### 3. 权限问题

确认 Docker 有足够的权限访问项目目录。

### 4. 查看详细日志

```bash
docker-compose logs --tail=50 --follow server
```

## 安全注意事项

1. 生产环境中请使用强密码替换默认密码
2. 不要在代码中硬编码敏感信息
3. 定期备份数据库
4. 限制对数据库端口的外部访问

## 扩展配置

如需扩展配置，请参考以下高级选项：

- 调整 MySQL 内存限制
- 配置负载均衡器
- 添加监控和日志聚合服务
- 配置 SSL/TLS 加密