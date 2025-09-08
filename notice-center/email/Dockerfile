# 多阶段构建
FROM golang:1.21-alpine AS builder

# 设置工作目录
WORKDIR /app

# 安装必要的包
RUN apk add --no-cache git ca-certificates tzdata

# 复制go mod文件
COPY email-service/go.mod email-service/go.sum ./email-service/
COPY shared/go.mod shared/go.sum ./shared/

# 下载依赖
WORKDIR /app/email-service
RUN go mod download

# 复制源代码
COPY . /app/

# 构建应用
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o emailservice .

# 运行阶段
FROM alpine:latest

# 安装ca证书和时区数据
RUN apk --no-cache add ca-certificates tzdata

# 设置时区
ENV TZ=Asia/Shanghai

# 创建非root用户
RUN addgroup -g 1001 -S emailservice && \
    adduser -u 1001 -S emailservice -G emailservice

# 设置工作目录
WORKDIR /app

# 从构建阶段复制二进制文件
COPY --from=builder /app/email-service/emailservice .
COPY --from=builder /app/email-service/etc/emailservice.yaml ./etc/

# 创建日志目录
RUN mkdir -p /app/logs && \
    chown -R emailservice:emailservice /app

# 切换到非root用户
USER emailservice

# 暴露端口
EXPOSE 8080

# 健康检查
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/api/v1/health || exit 1

# 启动应用
CMD ["./emailservice", "-f", "etc/emailservice.yaml"]
