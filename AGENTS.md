# 插件仓库维护规则

- 每个插件（包括配置型插件和示例）单独维护 `plugins/<id>/CHANGELOG.md`。新增插件时创建该文件。修改插件功能、行为或修复问题时，同步在对应文件顶部的 `## [Unreleased]` 下记录中文更新说明。多插件改动分别记录。
- 共用 SDK、打包工具、发布流程和脚手架的变更写到仓库根目录 `CHANGELOG.md`。宿主变更写到宿主仓库的更新日志。
- 使用 `### 新增`、`### 优化`、`### 修复` 等分组，每项用 `- ` 开头，说明对用户的影响。避免敏感信息、调试输出和内部路径。
- 需要升级版本时，原生插件修改 `mygo.json`，配置型插件修改 `manifest.json`。不批量调整无关插件或 SDK 版本。已发布版本不可覆盖。
- 发布前运行 `python3 -B -m unittest discover -s scripts` 和 `python3 -B scripts/release.py --dry-run <插件ID>`。打包从目标版本或未发布小节提取正文，GitHub Release 和商店索引的 `releaseNotes` 使用同一份内容。
- 正式发布由本地发布脚本或手动工作流执行。合并正式索引时自动归档到 `## [版本号] - YYYY-MM-DD` 并保留空的未发布小节。不手工修改正式索引。未经明确要求不提交、推送、打标签或发布。

## 商店详情

每个官方插件的 `README.md` 使用一级标题、简介、`## 主要功能` 项目列表和 `## 使用方式`。版本历史来自 `CHANGELOG.md` 已归档小节，不展示 Unreleased。运行 `python3 -B scripts/plugin_details.py` 可重新生成 `store/details/<id>.json`。本地发布和手动工作流在归档后自动同步对应详情，无需修改 SDK 或索引字段。
