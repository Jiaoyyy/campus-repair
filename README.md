# Campus Repair · 校园报修助手

学生用一句话生成报修草稿，管理员在对话里筛单、核对人选并确认派单，维修人员跟进上门任务。三方共用同一条工单时间线。

![Campus Repair 架构图，展示 React、Go API、只读 MCP、异步 Worker 与两个数据存储](docs/portfolio/architecture.svg)

- **业务执行**　助手通过只读 MCP 查询工单，每轮最多三次工具调用。用户确认后，Go API 按角色、组织和工单归属校验写入，幂等键防止重复建单。
- **记忆与检索**　MySQL 保存用户确认过的地点，新会话可直接回填草稿。知识问答按 RRF 合并全文与向量检索结果，引用可定位到原文字符范围。
- **可量化的优化**　真实网关小样本对照中，两种本人计数问法共测四次，优化前后均答对 4/4；每次模型调用从 2 次降至 0 次，保留 1 次授权查询。[逐题模拟基线与真实对照](docs/order-query-eval.md)

[本地启动](#从零运行) · [宿舍记忆（15 秒）](docs/portfolio/memory.mp4) ／ [管理员派单（30 秒）](docs/portfolio/dispatch.mp4) ／ [知识引用（15 秒）](docs/portfolio/rag.mp4)

## 三段实际操作

以下录屏来自隔离 Docker 环境，使用虚构工单、演示材料及模拟模型网关。浏览器、业务接口、数据库与检索服务均实际运行。

### 报修人 · 跨会话复用宿舍地址

助手从对话中提取地址，经本人确认后保存。新开会话发送“宿舍灯坏了，帮我报修”，可编辑草稿的“具体位置”自动填入梅园 3 栋 402。

![报修人确认保存宿舍，随后在新会话中看到已回填的地址](docs/portfolio/memory.gif)

### 管理员 · 多单筛选、逐单换人与确认派单

管理员先查三张待派工单，再追问其中的照明单。在派单卡片里，管理员把图书馆阅读灯工单从维修人员二改给维修人员一，取消勾选体育馆漏水单，确认派出两张照明单。打开图书馆工单可核对处理人、待接单状态和派单时间线。[观看完整操作（30 秒）](docs/portfolio/dispatch.mp4)

![15 秒节选：更换维修员、勾选两单、确认派单并核对工单详情](docs/portfolio/dispatch.gif)

### 知识问答 · 从回答引用跳到原文

助手检索《校园照明报修手册》，回答下方的引用可打开来源侧栏，定位并高亮本次引用的原文片段。

![打开知识引用后查看对应文档、片段和字符范围](docs/portfolio/rag.gif)

## 已有功能

- 报修人：提交、查看本人进度、补充信息、接单前取消、确认完成或申请重新处理。
- 现场附件：普通报修表单和助手草稿确认时均可附多张 JPEG/PNG 和一段短视频。浏览器自动压缩照片，授权人员可在详情预览和播放。
- 管理员：审核、要求补充、驳回、匹配人员派单、待接单改派、查看业务审计。
- 管理员可在助手中询问“最近哪些工单该先处理”或“给待派工单推荐维修人员”，查看逐单依据，勾选人选后直接确认派单。对助手说“帮我审核并派单”，可查看模型初审、勾选普通单通过，再为本次通过的工单确认派单。
- 维修人员：查看本人任务、接单、记录处理措施、提交维修结果。
- 服务端按组织、角色与工单归属授权；Bearer 登录、到期/登出撤销、登录失败限流。
- 24 小时创建幂等键、版本冲突、状态规则和业务/历史/审计事务；数据保存到 MySQL。
- 角色待办队列与全量概览、详情状态/责任/最新结果、次要操作按需展开、中文审计名称及手机工单卡片。

- 知识库：管理员上传 UTF-8 文本，持久任务租约恢复、800/80 字符切片、关键词/向量/RRF 检索、失败重试与原文定位。真实嵌入、Qdrant 索引及三路检索已使用演示材料验证。

- 角色报修助手：绑定范围检索、实际引用/原文、私有历史、停止生成和崩溃锁恢复；可自然交流、追问故障信息并自动查询资料；普通对话需服务端 CHAT_* 参数。
- 业务技能：故障信息补全、安全自查建议和管理员派单辅助，支持组织启停、助手绑定、版本和执行记录。新增工具需管理员显式绑定，依赖提示见助手设置。
- 常用地点：报修人说“我住梅园3栋402”后，助手从对话提取宿舍地址，点“记住这个地址”即可保存。也可在助手里管理私人地点别称。直接说“宿舍灯坏了”或明确引用常用地点时，助手在新会话的草稿里填入已确认地址，提交前仍可修改。
- 对话式报修：报修人通过对话补齐信息，在聊天内编辑/保存/取消草稿；本人确认后创建工单，显示真实编号和详情入口。刷新重开历史可恢复，重复确认不会重复建单。
- 内部 MCP：支持七个只读工具，覆盖报修进度、已分配任务、可派人员、授权工单查询/分析、详情与时间线、上门安排及授权知识检索。三角色可问待办数量、按类别/状态/位置/故障关键词/日期/编号筛选并继续追问，卡片可打开真实详情；明确的工具问题及有效筛选追问即使未配置模型也可使用。详见 [MCP 说明](docs/mcp.md)。
- 问题分析：支持问题总结、高发类别/准确位置/相同描述、真实白跑次数与工单数、当前上门异常和积压关注项；模型基于实际统计依据提出建议，失败时保留事实并标明未生成建议。
- 整站界面：统一导航、文字和控件；手机展开式菜单，助手连续对话与来源侧栏，紧凑材料列表及分组配置、未保存提醒。

当前面向单校区，支持照明、电器、给排水、空调与通风、门窗与锁具、家具、校园网络、房屋设施和其他九类故障。不做付款、库存采购、SSO、多校区运营、原生 App 或 AI 自动派单。

## 从零运行

首次在本机运行需要 Python 3 和 Docker Compose。已有配置可直接运行 `docker compose up --build -d`。

在仓库根目录执行：

```sh
python3 apitest/setup_local.py
docker compose up --build -d
```

脚本只在 `.env` 不存在时生成独立随机密码、会话密钥与 MCP 调用密钥，文件权限为 600，不打印或覆盖凭据。也可复制 `.env.example` 并自行填写空变量；账号密码须为 12 至 72 字节，SESSION_SECRET 与 MCP_CALL_SECRET 均至少 32 字符。密码和密钥不得提交 Git。

打开 **http://127.0.0.1:18087**。首次初始化 MySQL 和账号可能需要几十秒；就绪检查为 http://127.0.0.1:18087/health/ready 。端口通过 `.env` 的 WEB_PORT 配置，当前仅绑定本机，公网部署在后续阶段进行。

| 账号 | 角色 | 本地密码变量 |
| --- | --- | --- |
| admin | 后勤管理员 | SEED_ADMIN_PASSWORD |
| requester | 报修人一 | SEED_REQUESTER_PASSWORD |
| requester2 | 报修人二 | SEED_REQUESTER2_PASSWORD |
| tech | 维修人员一 | SEED_TECH_PASSWORD |
| tech2 | 维修人员二 | SEED_TECH2_PASSWORD |
| other | 隔离组织报修人 | SEED_OTHER_PASSWORD |
| other_admin | 隔离组织管理员 | SEED_OTHER_PASSWORD |

在自己的 `.env` 查看密码，不在聊天或截图中展示。初始化是幂等的：重新配置种子密码不会覆盖已有账号密码，也不会复制或删除工单。两个组织只用于隔离测试。

修改对话API时，在根目录 `.env` 设置 `CHAT_BASE_URL`、`CHAT_API_KEY`、`CHAT_MODEL`，然后执行 `docker compose up -d --no-build api worker mcp`。知识向量化使用独立的 `EMBEDDING_*` 参数。当前 `.env` 的 `COMPOSE_PROJECT_NAME` 沿用原18087项目名，以继续挂载现有数据卷。

API、worker、MCP共用 `.env` 的 `BACKEND_IMAGE` 后端镜像，本机为 `campus-repair-api:local`；前端使用 `WEB_IMAGE`，本机为 `campus-repair-web:local`。更新后端请统一执行 `docker compose build api web`，再执行 `docker compose up -d --no-build api worker mcp web`，最后运行 `python3 apitest/verify_backend_deployment.py` 核对三服务的实际镜像ID。只检查ready不足以证明工具参数协议已更新。

启用分服务数据库账号前，需要用目标镜像执行一次初始化，再应用 `compose.secure.yaml`。既有数据卷可原地升级。步骤、版本要求和回滚命令见 [数据库权限加固部署](docs/project-guide.md#数据库权限加固部署)。

Docker 数据卷与 CampusClaw 完全分离。普通 `docker compose down` 和重建保留数据库；不要使用 `down -v`，它会删除数据卷。API、MySQL、Qdrant 不直接开放主机端口。

## 开发与验证

前端：

```sh
cd frontend
npm ci
npm run dev
```

开发代理固定到本机 18087；修改服务端口时同步调整 vite.config.ts。前端构建为 `npm run build`。后台 Go 模块可以用已安装 Go 运行 `go test ./...`；主机没有 Go 时可用容器：

```sh
docker run --rm -v "$PWD/backend:/src" -w /src golang:1.26.11-alpine sh -c 'go test ./... && go vet ./...'
```

运行 API 成功/失败路径测试：

```sh
python3 apitest/verify_manual.py
```

此命令会创建演示测试工单，并在最后测试登录限流；一分钟后恢复登录。审计故障、账号禁用、数据库暂停和恢复测试只能在独立 `*-check` 环境运行，不允许对日常环境执行。具体隔离方式、实际结果和浏览器验收见 [验收记录](docs/verification.md)。

模拟依赖完整回归可运行 `python3 apitest/verify_stability.py`（只接受独立draft-check环境并恢复助手设置），客户端流解析测试为 `node --experimental-transform-types apitest/assistant_stream_checks.mjs`。真实网关额度受限时不运行真实验收，不能将模拟通过标为真实完成。

## 规约与文档

- [项目总体说明与开发约定](docs/project-guide.md)：项目目标、范围、架构、开发流程、规范、约束及当前交付状态。
- [UI设计规范](design-system/campus-repair/MASTER.md)：整站配色、布局、控件与页面专项规则。
- [页面布局与导航说明](docs/interface-guide.md)：本轮主操作、返回路径、助手输入区及统一控件的使用方式。
- [项目审核与测试清单](docs/acceptance-checklist.md)：当前界面快速审核、三角色完整流程、AI问法、权限故障及交付缺口；逐项记录实际结果。
- [提案](openspec/changes/build-campus-repair-mvp/proposal.md)
- [设计与状态转换](openspec/changes/build-campus-repair-mvp/design.md)
- [需求及验收场景](openspec/changes/build-campus-repair-mvp/specs/)
- [实施任务](openspec/changes/build-campus-repair-mvp/tasks.md)
- [已实现接口](docs/api.md)
- [协作约定](docs/collaboration.md)

```sh
openspec status --change build-campus-repair-mvp
openspec validate build-campus-repair-mvp --strict
```

当前变更中的 delta specs 是需求来源；全部实施验收后再同步主规约和归档。worker 与 MCP Server 已作为独立服务运行。GET /api/capabilities 区分知识管理、向量、对话模型及内部 MCP 服务状态。详见 [知识库运行与恢复](docs/knowledge.md)、[助手配置与引用](docs/assistant.md) 和 [MCP 协议与验收](docs/mcp.md)。


<details>
<summary>课程背景、交接与后续计划</summary>

焦阳、高慧莹小组的独立学期项目。教师已认可选题，当前完成三角色登录、人工报修闭环、知识库检索、角色报修助手及内部只读 MCP 查询。真实网关的嵌入与带引用问答已通过隔离联调；对话式报修支持草稿编辑和本人确认建单；已接入模型原生只读查询及单轮最多三次的有界工具编排。三项可配置技能与扩展工具已完成隔离模拟及限定真实网关验证，待人工交叉审核；公网部署仍待实施。

本机统一使用 **http://127.0.0.1:18087/**，配置在根目录 `compose.yaml` 和被Git忽略的 `.env`。原审核环境已转为唯一本地环境，保留现有81张工单、账号、会话和知识材料；历史数据与操作路线见[本地数据说明](docs/review-data.md)。旧18083已备份移除，原review JSON存于本机迁移备份。

## 后续实施

完成MCP/技能优化的人工交叉审核及对应原MVP任务核对 → 综合审计/统计 → 完整AI能力验收、备份恢复及公网验收。

已登记后续扩展：接入 MarkItDown，将经过验证的 PDF、Word、Excel 等知识材料统一转为 Markdown 后进入 RAG 流程；图片/扫描件 OCR 与音频转写单独评估依赖和效果。**尚未接入，当前仍仅支持 UTF-8 .txt/.md**，详见[实施任务第22节](openspec/changes/build-campus-repair-mvp/tasks.md)和[知识库规划](docs/knowledge.md#后续待办markitdown-文档转换)。

管理员可在派单建议或初审通过后的卡片逐单更换维修员，勾选后确认派单。维修员确认或调整上门时间时，系统检查本人的其他有效预约。[实施任务第26节](openspec/changes/build-campus-repair-mvp/tasks.md#26-三角色助手辅助办理后续待办)

## 课程依据

- [学期项目说明](https://devops.hello1023.com/项目介绍.html)：完整互联网应用、五项 AI 能力、规约与验收证据、公网交付。
- [分组要求](https://devops.hello1023.com/index.html#requirements)：共同仓库，覆盖规约、开发和验收。

技术方案与工单规则由小组设计，不是课程强制的唯一实现。

## 上门体验迭代

新增上门安排与维修工作台，已完成17项实施与隔离验收，进度见 `openspec/changes/improve-repair-visit-experience/tasks.md`（只有已验证项勾选）。报修成功后可选填方便在场的时间；当前维修人员接单后确认其中的预约，并记录出发、到场或异常。待备件需写预计恢复时间并人工恢复；白跑后需重新约时。安排仅在站内读取展示，不发送短信、不提供无人进入授权。

维修人员登录默认进入维修工作台；原“我的任务”列表仍可使用。管理员在“报修管理”的“上门异常”页签查看上门超时、需要重新约时间和等待备件，卡片说明原因、下一步负责的人与具体步骤；“查看上门记录”直达工单对应区域，白跑统计明确标为“已记录”。双方可在工单详情刷新最新安排，时间统一按北京时间展示。上门变化写入原时间线，改约或冲突不会静默覆盖；所有新动作由正常业务接口服务端校验，AI/MCP保持只读。

</details>
