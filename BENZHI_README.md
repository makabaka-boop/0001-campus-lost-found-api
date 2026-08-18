# 校园失物招领 API 服务（benzhi 评测说明）

面向校内师生的失物招领后端服务，使用 Go 构建，数据持久化到 SQLite（纯 Go 驱动 `modernc.org/sqlite`，无 cgo，支持 arm64/amd64 交叉编译）。任何状态变更都留存操作人、操作时间与变更前后值，形成可审计流水。

前端为纯静态单页应用（`web/static/` 下的 HTML/CSS/JS，由 Go 静态文件服务托管，无 npm 构建步骤）。

## 目录结构

- `cmd/server`：入口，装配配置、存储、服务、路由与优雅退出
- `internal/config`：环境配置
- `internal/model`：实体、DTO、枚举与校验
- `internal/store`：SQLite 仓储、迁移、事务
- `internal/service`：业务规则、状态机、审计与脱敏
- `internal/httpapi`：路由、handler 与中间件
- `internal/errs`：业务错误码与 HTTP 映射
- `web/static`：前端静态资源（不计 Go 规模）

## 标准命令

```bash
go build ./...              # 编译全部包
go run ./cmd/server         # 启动服务（默认监听 :8080）
go test -count=1 ./...      # 运行测试
go vet ./...                # 静态检查
bash scripts/smoke_test.sh  # 冒烟测试（构建并拉起服务，轮询 /healthz 并发布一条 FOUND 记录）
```

> 说明：容器内已完成依赖预下载（`go mod download`），离线环境运行上述命令不应出现 `downloading ...` 字样。镜像基于官方 `golang:1.22` 单阶段构建，保留完整 Go 工具链，评测时可直接在容器内改代码、编译、跑测试。

### 启动配置（环境变量）

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `PORT` | `8080` | 监听端口 |
| `DB_PATH` | `data/lostfound.db` | SQLite 数据库路径 |
| `STATIC_DIR` | `web/static` | 前端静态资源目录 |
| `UPLOAD_DIR` | `data/uploads` | 图片上传目录 |
| `EXPIRY_AFTER` | `24h` | 超期自动关闭阈值 |
| `WORKER_INTERVAL` | `1m` | 后台任务周期 |

## 构建镜像（多架构）

```bash
chmod +x build_benzhi_docker.sh          # 仅第一次需要
./build_benzhi_docker.sh campus-lost-found            # 默认构建 linux/amd64
./build_benzhi_docker.sh campus-lost-found linux/arm64  # 构建 linux/arm64
./build_benzhi_docker.sh campus-lost-found linux/amd64  # 构建 linux/amd64
```

容器启动后进入 bash，容器内自带完整 Go 工具链与预下载依赖，离线即可 `go build ./...` / `go test ./...`：

```bash
docker run -it campus-lost-found:latest
```
