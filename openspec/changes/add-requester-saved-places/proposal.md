## Why

报修人在新会话里说“我宿舍漏水了”时需要重新填写地点，希望复用本人确认过的地址。

## What Changes

从本人对话原话自动提取宿舍候选，单击确认保存。提供私人常用地点的保存、查看、修改和删除。助手在当前报修明确引用已保存别称时预填可编辑草稿。本次范围为常用地点，上门时间偏好另行规划。

## Capabilities

### New Capabilities

- `requester-saved-places`：报修人跨会话复用确认过的常用地点。

### Modified Capabilities

无。

## Impact

涉及报修草稿、个人地点接口、MySQL 表及 API 账号授权、React 助手和验收文档。

本人宿舍报修在草稿补填的地址也可产生候选。
