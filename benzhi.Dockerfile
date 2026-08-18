# 官方 Go 镜像，自带完整工具链（保持单阶段，评测时模型可在容器内修改、编译、测试）
FROM golang:1.22

WORKDIR /app

# 先复制依赖文件并下载依赖（利用 Docker 缓存，也保证容器内离线可用）
COPY go.mod go.sum ./
RUN go mod download

# 复制所有项目文件（含 web/static 前端静态资源）
COPY . .

# 预编译一次，把编译缓存留在镜像里（不影响源码，模型仍可自由修改）
RUN go build ./...

# 声明服务端口（评测/运行时可 -p 映射）
EXPOSE 8080

# 容器启动后进入 shell，方便操作
CMD ["bash"]
