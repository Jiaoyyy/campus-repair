# Proposal

## Why

派单后维修人员还需手动接单才能开始处理，多一步没有新增判断价值的确认；接单前管理员看不到维修人员预计何时能上门，报修学生也看不到安排进度。产品反馈要求：派单即默认分配、去掉接单步骤；管理员候选列表显示每人最早可排期；维修人员为处理中工单设置具体预计上门时间点，学生和管理员同步可见。

## What Changes

- 派单（assign）由 `unassigned → assigned` 改为 `unassigned → in_progress`，维修人员无需接单即默认获得工单。存量 `assigned` 工单保留原有接单/改派入口，不迁移历史。
- 处理中工单也可改派（`in_progress → in_progress`），避免去掉接单步骤后派错人无法纠正；改派仍要求填写原因。
- 工单新增 `expected_visit_at` 字段：维修人员仅可为自己负责的处理中工单设置/修改具体预计上门时间点，报修学生与管理员在详情同步可见；未设置时显示“待维修人员安排时间”。
- 管理员候选列表（`/api/technicians`、助手可派人员、派单建议）增加 `earliest_available`：该人员所有未终态工单的预计上门时间与未完成上门预约结束时间的最大值，作为最早可排期提示。
- 前端文案统一：接单相关文案改为待处理/直接处理。

## Capabilities

### Modified Capabilities

- `build-campus-repair-mvp` 的 `repair-work-orders`：派单转换与改派范围变更。
- `improve-repair-visit-experience` 的 `repair-workbench`：维修人员队列与按钮文案。
- `build-campus-repair-mvp` 的 `repair-mcp` / `repair-assistant`：候选负载展示术语与最早可排期。

## Impact

涉及状态转换、工单字段、迁移、详情展示、管理员候选列表、工作台与助手展示。服务端继续校验角色、组织隔离、工单归属与状态；AI 和 MCP 仍为只读。存量 `assigned` 工单按原规则处理。
