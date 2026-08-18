项目文档：校园失物招领服务（Go + SQLite + 可操作前端）

一、业务目标与真实使用者
服务面向校内真实使用者：学生、教职工（发布遗失/拾取信息、检索、提交认领）以及负责失物招领的管理员（保卫处/后勤/学工值班，审核认领、标记状态、关闭失效记录）。目标是建立校内可信、可追溯的失物招领闭环：发布者快速登记，寻物者按类别/关键词检索并申请认领，管理员审核推进状态，任何状态或字段变更都留存操作人、操作时间与变更前后值，形成可审计流水，处理过程有据可查。服务以 REST API 为核心，配套可操作前端页面真实调用这些 API；前端资源不计入 Go 规模。

二、核心业务闭环
1 发布：发布者选择遗失(LOST)或拾取(FOUND)类型，填写标题、类别、地点、发生时间、联系方式、描述，服务校验必填项与格式后入库，返回完整数据与流水。
2 检索：任何人按类型、类别、关键词、状态分页浏览。
3 详情：查看单条记录及联系方式（普通用户脱敏，管理员可见明文）。
4 认领：申请人针对物品提交认领申请，说明身份与佐证特征。
5 审核：管理员查看申请，通过或驳回；通过后 FOUND 置已认领、LOST 置已归还，同一物品的其他待审申请自动关闭。
6 关闭：超期或无效记录由管理员关闭，或后台任务按阈值自动关闭。
7 追溯：所有写操作在同一事务内写入变更流水，供详情页与审计查询。

三、实体字段与关系
Item 失物招领单：id(自增)、item_type(LOST/FOUND)、title、category、location、occurred_at、contact_name、contact_type(PHONE/WECHAT/EMAIL/QQ)、contact_value、description、status(OPEN/CLAIMED/RETURNED/CLOSED)、publisher_id、publisher_name、version(乐观锁)、created_at、updated_at。
Claim 认领申请：id、item_id(外键)、applicant_id、applicant_name、contact_type、contact_value、feature_desc(佐证描述)、status(PENDING/APPROVED/REJECTED)、reviewer_id、reviewer_name、review_note、created_at、reviewed_at。
ChangeLog 变更流水：id、entity_type(ITEM/CLAIM)、entity_id、field、old_value、new_value、operation(CREATE/UPDATE/STATUS_CHANGE/REVIEW/CLOSE)、operator_id、operator_name、reason、created_at。
关系：Item 1—N Claim，Item 1—N ChangeLog，Claim 1—N ChangeLog。类别使用代码内枚举白名单校验，不单独建表，避免无意义表结构。

四、状态流转与约束
Item 状态机：OPEN→CLAIMED（仅 FOUND，审核通过触发）；OPEN→RETURNED（仅 LOST，确认归还触发）；OPEN→CLOSED（管理员关闭或后台超期关闭）；CLAIMED/RETURNED/CLOSED 为终态，禁止回退与二次变更。
Claim 状态机：PENDING→APPROVED/REJECTED，重复审核返回 409。
约束：title 1-100 字；category 白名单；location 1-100；occurred_at 不得晚于当前时间，可为空表示时间不详；联系方式按类型校验（手机 11 位、邮箱格式、微信/QQ 非空）；description≤1000；同一发布者、同类型、同标题且发生时间窗口内重复提交返回 409；所有写操作带 version 乐观锁，冲突 409；必填缺失 400 并返回字段级 details。

五、API 输入输出与错误语义
统一错误信封：{code,message,details}，code 为稳定业务码；HTTP 状态 200/201/400/401/403/404/409/422/500。所有写操作成功后返回该实体完整最新数据（含 id、version、时间戳），无需客户端二次查询。
- GET /healthz：200 {status:ok}，无鉴权。
- POST /api/v1/items：创建遗失/拾取登记，201 返回完整 Item 与本次 ChangeLog。
- GET /api/v1/items：分页查询，query 参数 type、category、keyword、status、page、page_size；200 返回 {items,total,page,page_size}；非法分页 400。
- GET /api/v1/items/{id}：详情，200 或 404，联系方式按角色脱敏。
- POST /api/v1/items/{id}/claims：提交认领申请，201 返回 Claim。
- GET /api/v1/items/{id}/claims：管理员列出该物品申请，200。
- POST /api/v1/claims/{id}/review：管理员审核，body {action:approve|reject,note}，200 返回更新后 Claim 与联动 Item。
- POST /api/v1/items/{id}/status：管理员标记状态，body {status:CLAIMED|RETURNED|CLOSED,reason}，200 返回完整 Item。
- GET /api/v1/items/{id}/changelogs：变更流水，200。
身份：请求头 X-User-Id 与 X-User-Role(user/admin) 标识操作人；管理接口要求 admin，否则 401/403。所有接口 JSON，Content-Type 校验，非法 JSON 400。

六、持久化与变更留存
SQLite 使用纯 Go 驱动 modernc.org/sqlite（无 cgo，便于交叉编译 arm64/amd64），开启 WAL、foreign_keys、busy_timeout。启动时按版本号迁移 schema（items、claims、changelogs、meta 等）。变更留存采用服务层统一审计事务：先读旧值，执行业务写，再逐字段比对生成 ChangeLog 行，与业务写同一事务提交，失败整体回滚。操作人取自身份头，操作时间为服务端 UTC 时间。version 每次更新 +1，UPDATE 使用 WHERE id=? AND version=? 实现乐观锁。

七、模块边界
cmd/server：main 入口，装配配置、存储、服务、路由、静态资源与后台任务，优雅退出。
internal/config：端口、DB 路径、静态目录、超期阈值。
internal/model：实体、DTO、枚举、校验函数。
internal/store：仓储接口与 SQLite 实现（迁移、查询、事务）。
internal/service：业务规则、状态机、审计、重复判定、脱敏、后台任务调度。
internal/httpapi：路由、handler、中间件（恢复、请求日志、CORS、身份解析、错误映射）、DTO 绑定。
internal/errs：业务错误码与 HTTP 映射。
web/static：前端 HTML/CSS/JS（不计规模）。
依赖单向：httpapi→service→store→model，禁止反向依赖与循环引用。每个生产文件中的导出符号必须被 API、service、后台任务或启动路径真实调用。

八、前端可操作页面
单页应用由 Go 静态文件服务托管，含四个视图：
1 检索页：类型/类别/关键词/状态筛选表单、分页列表、点击进入详情；调用 GET /api/v1/items。
2 发布页：遗失/拾取表单（含联系方式类型切换与前端校验），提交调用 POST /api/v1/items，成功回显完整数据。
3 详情页：展示物品字段、脱敏联系方式、认领表单（提交调用 POST /api/v1/items/{id}/claims）、变更流水（调用 GET /api/v1/items/{id}/changelogs）。
4 管理页：管理员登录态（X-User-Role:admin），列出待审申请，通过/驳回调用 POST /api/v1/claims/{id}/review，标记已认领/已归还/关闭调用 POST /api/v1/items/{id}/status，操作后刷新列表与流水。
所有按钮均真实发起 fetch 请求并渲染返回 JSON，前端不做死链或假数据。

九、关键测试
- 参数校验：缺标题、类别非法、手机/邮箱格式错、occurred_at 未来时间、描述超长、非法分页→400 且 details 正确。
- 状态流转：OPEN→CLOSED 合法；CLOSED→CLAIMED 拒绝；FOUND 标 RETURNED 拒绝；version 冲突 409。
- 分页查询：page/page_size 边界、total 正确、类别与关键词过滤、排序稳定。
- 重复提交：同内容窗口内第二次 409；同人同物品第二条待审 409。
- 审计：创建、认领、审核、关闭分别断言 ChangeLog 的 before/after/operator/time。
- 健康检查：200。
- 接口集成：httptest + 临时 SQLite，串起发布→查询→认领→审核→已认领→流水。
- 前端仅冒烟手动验证，不计 Go 规模。

十、启动冒烟与验收场景
scripts/smoke_test.sh：以临时 DB 真实启动二进制，循环 GET /healthz 直至 200，再 POST 创建一条 FOUND 记录断言 201，GET 详情断言字段，最后 trap 杀进程并删除临时数据。验收场景：1 发布遗失与拾取各一条；2 按类别/关键词分页检索；3 提交认领申请；4 管理员审核通过与拒绝；5 标记已认领/已归还；6 关闭失效记录；7 查看变更流水确认每步可追溯；8 前端完成上述操作并调用对应 API；9 healthz 200；10 docker buildx 双平台构建并 EXPOSE 8080 后运行。

十一、两阶段实施计划与规模
初始核心版本（完整可运行、代码量适中）：实现上述实体、schema、审计、状态机、全部核心 API、healthz、Dockerfile、smoke_test.sh、单元与集成测试及单页前端四视图。预计非测试 Go 源码约 2600-3200 行、约 28-34 个 .go 文件，此版本即可满足全部验收 API 与闭环，不依赖后续扩写。
第一次业务扩写（通过新增真实业务能力达到最终规模）：1 真实账号体系：注册/登录、bcrypt 密码哈希、会话令牌、角色权限，替换 header 身份；2 我的发布/我的认领列表；3 图片上传与本地文件存储、路径回显；4 后台任务：超期自动关闭与认领超时提醒（定时器真实调度并调用 service）；5 站内消息/邮件通知服务；6 分类统计与管理员看板；7 变更流水导出 CSV；8 全站检索缓存与限流中间件。这些模块均被 API、前端或后台任务真实调用，最终非测试 Go 源码控制在 4200-4800 行、约 42-48 个 .go 文件。
规模硬约束：非测试 Go 源码严格大于 2000 且小于 5000 行，非测试 .go 文件严格大于 20 且小于 50 个；测试代码、前端 HTML/CSS/JS、空行与纯注释不计入。本项目计划产出 1 条 Bug 数据。禁止复制粘贴、空实现、无调用模块、无意义包装与纯凑行代码；每个新增模块必须有对应测试与真实调用入口。

代码质量与规模约束：不得用重复代码、死代码、空实现、无调用模块或无意义包装凑行数；每个生产文件、类型和函数都必须服务于文档中的真实业务路径，并由 API、业务服务、后台任务或启动流程实际使用。
