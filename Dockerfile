# 使用官方Golang镜像作为构建环境
FROM golang:1.22.2-alpine AS server-builder

# 设置工作目录
WORKDIR /app
# 设置GOPROXY
ENV GOPROXY=https://goproxy.cn,direct
# 复制go模块文件
COPY go.mod go.sum ./

# 下载依赖
RUN go mod download

# 复制源代码
COPY . .

# 构建服务端应用
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o server ./server

# 最终镜像
FROM alpine:latest AS server

WORKDIR /root/

# 从构建阶段复制二进制文件
COPY --from=server-builder /app/server .
# 确保二进制文件有执行权限
RUN chmod +x ./server

# 创建日志目录
RUN mkdir -p ./logs

# 暴露端口
EXPOSE 8888

# 运行服务
CMD ["./server"]