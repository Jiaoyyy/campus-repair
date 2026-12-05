## ADDED Requirements

### Requirement: 可复跑的合入检查
仓库 SHALL 提供 make check 并在面向 main 的 PR 中调用同一入口；检查失败时返回非零退出码。

#### Scenario: 验证工单变更
- **WHEN** 开发者或 CI 执行统一检查
- **THEN** 验证后端、前端及独立数据库中的工单流程，保留阶段结果并清理本轮临时资源
