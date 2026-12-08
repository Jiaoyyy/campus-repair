# 审核失败回滚

2026-12-05，在业务基线 a785156 的独立 Compose 项目中执行。

- 手段：接口脚本 [apitest/verify_manual.py](../apitest/verify_manual.py)，由根目录 `make check` 调用。单独复跑用 `make check-api`。
- 场景：记录工单版本和事件数，在临时 MySQL 库用触发器使审计插入失败，执行审核，移除触发器后重新读取。
- 判据：审核返回 503；工单版本和事件数均与审核前一致。
- 实际结果：该组断言通过，整套脚本输出 `PASS: 97 API checks`，统一入口退出码为 0。

## 2026-12-05 补查工单状态

[PR #24](https://github.com/Jiaoyyy/campus-repair/pull/24) 在原有版本号、事件数检查之外，直接比较故障前后的工单状态。演练提交 7a2b815 故意要求失败后进入待派单；隔离接口用例实际触发 AssertionError，make check-api 非零退出。该提交的 frontend 和 backend 均成功，必需的 check 失败；GitHub 在此时报告 mergeable_state 为 blocked，main 同时要求一名审阅者批准。[失败的检查日志](https://github.com/Jiaoyyy/campus-repair/actions/runs/47499997004/job/145611627429)

修正提交使用审核前的工单状态作为期望值。远端复测结果见同一 PR 的 Checks 和说明。

2026-12-08 在版本 `5c11827` 重跑 `make check`，本项断言通过，隔离接口共 97 项通过，退出码为 0。[本轮复跑记录](lesson-11.md#门禁与复跑)
