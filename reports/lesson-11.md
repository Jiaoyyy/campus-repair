# 第 11 课核查与复跑记录

依据[第 11 课评分要求](https://devops.hello1023.com/课件/第11课-课件-展示与复盘/index.html)和[报告示例](https://devops.hello1023.com/课件/第11课-课件-展示与复盘/report-template.html)。最近一次本地复跑为 2026-12-08，代码版本为 `5c11827`。

## AI 产出与位置

本组使用 Codex。以下按用途列出代码和 OpenSpec 规约以外的产出；人工复审和网关实测各自保留原始记录。

| 产出 | 具体内容 | 仓库位置 |
| --- | --- | --- |
| 项目规则 | 三角色授权、组织隔离、AI 只读、写入需用户确认、交叉审阅与验收要求 | [AGENTS.md](../AGENTS.md) |
| 接口用例与测试夹具 | 建单重试、并发派单、事务回滚、越权和改派撤权；模拟网关覆盖正常和异常回答 | [apitest/verify_manual.py](../apitest/verify_manual.py)、[apitest/mock_chat.py](../apitest/mock_chat.py) |
| 查询评测 | 12 个固定问法，核对实际工具调用、筛选条件、总数和工单集合；基线逐题记录 11 项通过、1 项失败 | [apitest/order_query_cases.json](../apitest/order_query_cases.json)、[逐题验收记录](order-query-eval.md) |
| 验证编排 | 同一入口串联 Go 单测与静态检查、前端构建与五组脚本、临时 MySQL 和工单 API；PR 自动执行 | [Makefile](../Makefile)、[apitest/run_isolated_check.py](../apitest/run_isolated_check.py)、[.github/workflows/check.yml](../.github/workflows/check.yml) |
| 审核与验收记录 | 整理三项脚本发现、原始依据、整改结果，并发／事务／权限各有复跑判据 | [review-01.md](review-01.md)、[review-02.md](review-02.md)、[review-03.md](review-03.md)、[risk-concurrency.md](risk-concurrency.md)、[risk-transaction.md](risk-transaction.md)、[risk-authz.md](risk-authz.md) |
| 部署与演示材料 | 部署前提、三角色登录与操作步骤、系统架构图、用于检索与引用核对的虚构照明手册 | [README.md](../README.md)、[docs/portfolio/architecture.svg](../docs/portfolio/architecture.svg)、[docs/materials/校园公共照明报修与到场指引.md](../docs/materials/校园公共照明报修与到场指引.md) |

## 七类核查

| 类别与问题 | 检查手段和判据 | 可核验证据及边界 |
| --- | --- | --- |
| 接口入口：非法参数和未登录请求会被拒绝吗？ | 接口脚本提交空位置、未知类别和缺失凭证，分别断言 400、400、401。 | [apitest/verify_manual.py](../apitest/verify_manual.py)；已随本轮 97 项回归通过。 |
| 业务逻辑：要求重修后由谁负责，历史还在吗？ | 对照工单规约与接口回归，断言工单回到待派单、清空指派且保留两条维修记录。 | [工单规约](../openspec/changes/build-campus-repair-mvp/specs/repair-work-orders/spec.md)、[接口脚本](../apitest/verify_manual.py)。 |
| 数据库：审核、事件和审计能一起回滚吗？ | 在隔离 MySQL 中令审计插入失败，核对 503 及操作前后的状态、版本、事件数。 | [risk-transaction.md](risk-transaction.md)；典型查询执行计划和慢查询阈值仍待补。 |
| 公共函数：切片的长度、重叠和 Unicode 边界正确吗？ | Go 单测核对切片位置、内容及原文范围，同一命令运行边界测试。 | [backend/internal/app/knowledge_test.go](../backend/internal/app/knowledge_test.go)；尚无覆盖率下限门禁。 |
| 错误处理：流中断、截断或登录失效会被显示成完成吗？ | 模拟异常 SSE，断言解析失败、中止处理或清理过期会话。 | [apitest/assistant_stream_checks.mjs](../apitest/assistant_stream_checks.mjs)；已随本次前端检查通过。 |
| 安全：依赖、密钥和越权风险怎么查？ | 后端 CI 扫描 Go 调用路径，前端 CI 审计生产依赖；接口用例验证归属。历史密钥检查使用 Gitleaks。 | [.github/workflows/ci.yml](../.github/workflows/ci.yml)、[安全审查](../docs/reviews/2026-11-23-security-review.md)、[risk-authz.md](risk-authz.md)。尚无统一的 make check-security 目标和持续密钥扫描。 |
| 性能：减少模型调用后，响应时间有无改善？ | 对照同一批待办计数、问候、知识问答样本，记录调用次数和端到端 P95。九个样本中调用从 15 次减至 12 次，P95 从 18.32 ms 增至 33.70 ms。 | [apitest/measure_assistant.py](../apitest/measure_assistant.py)、[docs/verification.md](../docs/verification.md)。当前证据只支持小样本对照；并发负载下 P95、吞吐阈值及压测门禁仍待补。 |

## 门禁与复跑

**环境与命令。** 从仓库根目录运行 `make check`。需 Make、Python 3.9+、Node 24 及运行中的 Docker Compose 2.24.4+。该入口自动创建临时测试容器、随机本地端口和独立数据库。可在[项目指南](../docs/project-guide.md#83-统一检查与合入门禁)核对依赖。

| 证据 | 实际结果 |
| --- | --- |
| 首次本地接入前端回归 | Node 24 在加载 TypeScript 参数属性时失败，Make 在前端阶段退出。修正转换参数后复跑通过。[原始记录](review-01.md) |
| 主干规则生效 | 12 月 5 日建立 main 规则，要求至少一名审阅者批准、Actions 的 check 成功。[仓库规则](https://github.com/Jiaoyyy/campus-repair/rules/28809308) |
| 同一 PR 的红、绿两次运行 | 演练提交 7a2b815 触发预设的回滚断言错误，其他两个 CI 作业成功，必需检查失败，合入状态为 blocked。修正提交 5c11827 后三项检查通过。[PR #24](https://github.com/Jiaoyyy/campus-repair/pull/24) · [红](https://github.com/Jiaoyyy/campus-repair/actions/runs/47499997004/job/145611627429) · [绿](https://github.com/Jiaoyyy/campus-repair/actions/runs/47500182735/job/145612215763) |
| 12 月 8 日重新执行 | 版本 5c11827，Go 测试和 vet、前端生产构建及五组回归、97 项接口检查全部通过。末行输出 `PASS: backend, frontend and isolated work-order API checks`，命令退出 0。 |
| 历史直接提交 | 11 月 18 日直接向 main 提交业务改动，47 秒后完整撤销，缺少该次提交前审核凭据。[原提交](https://github.com/Jiaoyyy/campus-repair/commit/695b190) · [撤销提交](https://github.com/Jiaoyyy/campus-repair/commit/b4841b7) |

## 汇报当天

仓库根目录与课堂派提交同一份 [report.md](../report.md)。录屏不超过 3 分钟，先介绍项目，显示报告中验证命令的执行及结果，再登录演示同一张工单走完三角色流程。视频上传百度网盘或北大网盘，把下载地址填回报告开头。研发楼 1202 的五分钟汇报按六节展开，两位成员各讲自己负责的证据。
