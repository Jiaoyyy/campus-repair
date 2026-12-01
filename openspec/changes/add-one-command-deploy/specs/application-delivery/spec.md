## ADDED Requirements

### Requirement: 一条命令部署本机实例

部署入口 SHALL 在首次运行时生成配置并完成 Docker 部署，在重复运行时复用已有配置和数据卷。

#### Scenario: 教师验收

- **WHEN** 在安装 Docker Compose 和 Python 的干净检出中执行部署入口
- **THEN** 系统完成初始化与权限配置，通过实际入口就绪检查并显示访问地址

#### Scenario: 重试与升级

- **WHEN** 用户在同一配置下再次执行部署入口
- **THEN** 服务复用原账号与数据，核对运行镜像；失败时命令以非零状态退出
