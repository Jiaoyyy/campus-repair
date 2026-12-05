# 审核失败回滚

2026-12-05，在业务基线 a785156 的独立 Compose 项目中执行。

- 手段：接口脚本 [apitest/verify_manual.py](../apitest/verify_manual.py)，由根目录 `make check` 调用。单独复跑用 `make check-api`。
- 场景：记录工单版本和事件数，在临时 MySQL 库用触发器使审计插入失败，执行审核，移除触发器后重新读取。
- 判据：审核返回 503；工单版本和事件数均与审核前一致。
- 实际结果：该组断言通过，整套脚本输出 `PASS: 97 API checks`，统一入口退出码为 0。
