## Decisions
本地与 GitHub Actions 调用同一个 Make 目标。测试后端使用当前源码和项目 Dockerfile 的工具链；每次接口测试使用独立 Compose 项目、临时凭据和动态回环端口。CI 仅需仓库读取权限。
## Risks
远端分支保护需要单独配置并核实。课程记录区分历史结果、本地结果与远端结果。
