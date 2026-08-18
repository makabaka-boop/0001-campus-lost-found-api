# 校园失物招领 API 服务

面向校内师生的失物招领后端服务，使用 Go 构建，数据持久化到 SQLite（纯 Go 驱动，无 cgo，支持 arm64/amd64 交叉编译）。任何状态变更都留存操作人、操作时间与变更前后值，形成可审计流水。

## 快速开始

```bash
go build -o bin/server ./cmd/server
./bin/server
```

默认监听 `:8080`。可用环境变量覆盖配置：

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `PORT` | `8080` | 监听端口 |
| `DB_PATH` | `data/lostfound.db` | SQLite 数据库路径 |
| `STATIC_DIR` | `web/static` | 前端静态资源目录 |

## 健康检查

```
GET /healthz  → 200 {"status":"ok"}
```

## 核心 API

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/v1/items` | 发布遗失/拾取登记 |
| GET | `/api/v1/items` | 分页查询（type/category/keyword/status/page/page_size） |
| GET | `/api/v1/items/{id}` | 详情（普通用户联系方式脱敏） |
| POST | `/api/v1/items/{id}/claims` | 提交认领申请 |
| GET | `/api/v1/items/{id}/claims` | 管理员列出该物品申请 |
| POST | `/api/v1/claims/{id}/review` | 管理员审核（approve/reject） |
| POST | `/api/v1/items/{id}/status` | 管理员标记状态（CLAIMED/RETURNED/CLOSED） |
| GET | `/api/v1/items/{id}/changelogs` | 变更流水 |

身份通过请求头 `X-User-Id`、`X-User-Role`（`user`/`admin`）标识；管理接口要求 `admin` 角色。

## 前端

单页应用由 Go 静态文件服务托管，访问 `http://localhost:8080/` 即可使用检索、发布、详情（认领与流水）和管理四个视图，所有按钮真实调用上述 API。

## 测试

```bash
go test -count=1 ./...
go vet ./...
```

## 冒烟测试

```bash
bash scripts/smoke_test.sh
```

该脚本会真实构建并启动服务、轮询健康检查、发布一条 FOUND 记录、校验详情，最后用 `trap` 清理进程和临时数据。

## Docker

```bash
docker build --platform linux/amd64,linux/arm64 -t campus-lost-found .
docker run -p 8080:8080 campus-lost-found
```

## 模块结构

- `cmd/server`：入口，装配配置、存储、服务、路由与优雅退出
- `internal/config`：环境配置
- `internal/model`：实体、DTO、枚举与校验
- `internal/store`：SQLite 仓储、迁移、事务
- `internal/service`：业务规则、状态机、审计与脱敏
- `internal/httpapi`：路由、handler 与中间件
- `internal/errs`：业务错误码与 HTTP 映射
- `web/static`：前端（不计 Go 规模）
