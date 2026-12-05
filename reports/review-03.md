# 模拟服务版本与引用回归

历史脚本发现。2026-11-17 对 a1c142d 复审时，verify_stability.py 的 negative warning retains actual citation 断言失败。判据为简单的安全提醒应保留真实材料引用。排查发现运行中的模拟服务仍加载旧版代码；重启 mock 服务后重新执行七组回归，全部通过。原始记录同时建议补模拟服务版本核对，其自动化状态需单独验证。[组员原始复审记录](../docs/reviews/2026-11-12-yyhg707.md)
