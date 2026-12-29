# 更新日志

## [Unreleased]

### 优化

- 插件 SDK 统一使用 `github.com/ShakePeng/toolbox/sdk`，本地开发继续通过 `replace` 引用源码。

### 新增

- SDK v0.1.2 随模块提供 AGENTS.md，包含原生插件示例、通信规范和打包验收步骤。
- SDK 新增单平台自定义 ZIP 清单及校验规则，提供 macOS 和 Windows 示例。

- 插件脚手架自动生成独立更新日志。打包提取本版说明，本地和手动发布流程同步生成 GitHub Release 说明和商店更新内容。
- SDK 和打包脚本共用 34 项权限定义，发布索引兼容旧宿主。
- 支持本地批量发布和中断续传，保留手动发布工作流。
