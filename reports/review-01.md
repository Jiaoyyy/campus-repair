# 本地前端验证入口

2026-12-05，脚本发现。基于 a785156 的新 Makefile 直接用 Node 24.21.0 加载前端 TypeScript。判据为测试执行完成且返回 0。首次运行在 presentation_checks.mjs 导入依赖时返回 ERR_UNSUPPORTED_TYPESCRIPT_SYNTAX，make check-web 失败。给直接加载 TypeScript 的五项检查统一加上转换参数后，完整 make check 退出 0。复跑入口见 [Makefile](../Makefile)。这是本地检查入口的修复。
