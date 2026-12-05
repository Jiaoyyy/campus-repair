# 运行产物的 Go 漏洞扫描

历史脚本发现。2026-11-23 安全审查用 govulncheck 扫描源码和实际部署的后端二进制，判据为主结果中无已调用漏洞。初查 29 项，升级 Go 和 MCP SDK 并重建 API、worker、MCP 后，源码与最终三份产物复扫均为 0 项。此次整理引用当时的扫描结果。见[原始安全审查](../docs/reviews/2026-11-23-security-review.md)及[整改和复验](../docs/verification.md#2026-11-23-安全整改与版本兼容)。
