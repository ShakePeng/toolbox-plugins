# Toolbox 官方插件

使用 Go 1.27.3。SDK 在 [toolbox/sdk](https://github.com/ShakePeng/toolbox/tree/main/sdk) 维护和发布，外部作者可按 [独立 ZIP 指南](sdk/README.md) 接入。本仓库的 `sdk/` 是供独立开发和打包使用的副本，SDK 变更后从宿主同步。

## 插件分类

在 `manifest.json` 中用单个 `category` 声明主要用途，例如 `"category": "productivity"`。分类 ID、中文名称及顺序统一维护在 [SDK 分类表](sdk/categories.json)，打包时拒绝自定义值和多选。旧清单可省略，宿主按已知 ID 兼容归类，其余归入「其他」。快速打开项目归效率工具，文件对比归开发工具。

## 插件日志

通过本地工作区引用当前 SDK 后可直接调用：

```go
sdk.Debug("准备打开窗口")
sdk.Info("压缩完成", "durationMs", 320, "fileCount", 3)
sdk.Warn("响应较慢", "durationMs", 3200)
sdk.Error("请求失败", "errorCode", "TIMEOUT")
```

SDK 按行向 stderr 输出 JSON，stdout 仅供协议使用。开发模式启用 DEBUG，正式版默认 INFO。字段使用简单标量，宿主按实际插件 ID 保存到日志目录下的 `plugins/<id>.log`。基础过滤无法识别所有敏感内容，不要记录选区、正文、剪贴板、原始请求、路径、密钥或凭据。旧版 SDK 需切换到本地工作区或升级到包含日志接口的版本。

### 调用追踪

`sdk.Serve` 自动接收或补齐 `traceId`，记录命令耗时和失败，跳过成功的状态轮询。命令内优先用 `c.Logger()`，后台任务只传 logger 或 TraceID，避免保存含有用户数据的命令。主线程回调要单独保护，例如：

```go
mygo.RunOnMain(func() {
    defer c.Recover(&reply)
    c.Logger().Info("窗口已就绪")
})
```

`Recover` 仅保护当前协程。异步任务应在自身的 defer 中捕获异常，用 `sdk.LogPanic(logger, "阶段名")` 记录堆栈，并正常结束任务和清理状态。不要把 panic 原文、请求体或文件路径放入日志。

## 本地联调

1. 在主程序仓库执行 `bash scripts/dev.sh` 启动 macOS 开发版。正式版与开发版双开时各有一个托盘图标。开发版默认没有全局快捷键，右键托盘选择「打开启动器」。
2. 在本仓库根目录执行 `go run ./cmd/toolbox-plugin run file-diff`（也可传目录 `run plugins/file-diff`），在启动器输入 `diff`。也可用 `go run ./cmd/toolbox-plugin run example` 测试 `example 你好`。
3. 保存插件或 SDK 源码会触发当前插件重建。编译失败保留上次成功版本。重启插件会丢失窗口临时内容。按 Ctrl+C 结束监听并清理临时清单，恢复之前的本地安装版。

单次安装用 `go run ./cmd/toolbox-plugin install file-diff`，卸载用 `go run ./cmd/toolbox-plugin remove file-diff`。卸载开发副本后若已有商店版则恢复商店版，否则文件对比入口消失。以上命令只操作开发版。仅加载可信源码。

使用 `go run ./cmd/toolbox-plugin disable example` 停用本地安装版，使用 `go run ./cmd/toolbox-plugin enable example` 恢复。启停保留构建文件，临时联调版本仍优先。`install` 会清除停用标记并清理旧二进制。

## 独立插件开发

不克隆本仓库也可以开发插件。先安装开发工具：

```bash
go install github.com/ShakePeng/toolbox-plugins/cmd/toolbox-plugin@latest
toolbox-plugin init -name "我的插件" my-plugin
cd my-plugin
toolbox-plugin run
```

- `init` 生成 `manifest.json`、`mygo.json`、`go.mod`、`main.go`；目录名就是插件 ID（小写字母开头，只含 `a-z0-9-`），同时作为默认触发词，至少两个字符。
- 插件 `go.mod` 直接 `require github.com/ShakePeng/toolbox/sdk v0.1.1`，首次 `run` 会自动执行 `go mod tidy` 下载依赖。
- 独立插件默认面向开发版 `Toolbox V3 Dev`；若本机只有正式版数据目录，会写入 `~/Library/Application Support/Toolbox/dev-plugins`，此时宿主需以 `Toolbox --dev`（或环境变量 `TOOLBOX_DEV=1`）启动才能加载。
- 用 `-app Toolbox` 或 `-app "Toolbox V3 Dev"` 可显式指定宿主目录。
- 官方商店只从官方索引安装。独立作者可按 [示例插件打包说明](plugins/example/custom/README.md) 生成单平台 ZIP，通过「自定义插件」离线导入。

## 检查与打包

开发命令会自动生成临时工作区，优先使用同级仓库的 `../toolbox/sdk`，单独克隆时使用 `./sdk`。下方命令按同级仓库布局编写，单独克隆时将路径换成 `./sdk`。若要直接使用 Go 工具，首次在仓库根目录创建本地工作区，已有工作区时使用 `go work use` 补齐模块。

```bash
go work init . ./plugins/example ./plugins/file-diff ./plugins/ai-chat ./plugins/image-compress ./plugins/translate ./plugins/screenshot
go work edit -replace=github.com/ShakePeng/toolbox/sdk=../toolbox/sdk
go test ./... ./plugins/example/... ./plugins/file-diff/... ./plugins/ai-chat/... ./plugins/image-compress/... ./plugins/translate/... ./plugins/screenshot/...
cd plugins/file-diff
go tool mygo vet .
go tool mygo build -platform darwin/arm64,windows/amd64 -sign "Toolbox Local Dev" -skip-installer
```

签名命令在已配置签名身份的 macOS 运行。构建产物位于对应插件的 build 目录。插件需要宿主通过标准输入输出通信，日志写入标准错误。

## 单插件候选包

配置好上面的工作区后，在仓库根目录执行以下命令。

```bash
python3 -B -m unittest discover -s scripts
python3 -B scripts/package_plugin.py file-diff/v0.1.2 --sign "Toolbox Local Dev"
```

脚本要求 Tag 中的 ID、版本分别与 manifest.json、mygo.json 一致。只测试和构建指定插件，输出至 `.dev/packages/file-diff/v0.1.2/`。候选 index.json 中的下载地址是未来发布地址，当前不会上传，也不会覆盖 store/index.json。

- [x] 本地双平台打包、索引合并、防降级、SHA-256 及 macOS 解压后启动验证。
- macOS 插件使用临时签名，Windows 未做代码签名。插件索引不做签名校验。

## 插件更新日志

每个插件在 `plugins/<id>/CHANGELOG.md` 的 `## [Unreleased]` 下维护本次变更，参考[截图标注](plugins/screenshot/CHANGELOG.md)。用三级标题分组，每项占一行，以 `- ` 开头。公共工具和 SDK 变更记录在[仓库更新日志](CHANGELOG.md)。

打包优先读取目标版本的小节，尚未归档时读未发布小节。正文至少包含一条更新。候选目录的 `release-notes.md` 用作 GitHub Release 说明，同一份正文写入索引的 `releaseNotes`，供新版宿主在更新弹窗中显示。旧索引不含此字段时仍可更新。

本地发布和手动工作流在合并正式索引时一并归档插件日志，日期按北京时间计算。若未发布正文在打包后被改动，脚本停止归档，保留新内容。仅打包和演练不会修改工作区内的更新日志。

## 正式发布

在本地 Mac 安装 Go、Python 3.9+ 和 GitHub CLI，确认 Git 可以推送到官方仓库，`gh auth login` 已登录有发布权限的账号。首次使用前先将仅手动触发的工作流同步到 GitHub 的 main，避免旧工作流重复发布。

原生插件在 mygo.json、配置型插件在 manifest.json 中更新版本。先演练，再将改动提交并推送到 main。正式发布要求工作区干净，当前 main 与 origin/main 一致。以下命令按需选择：

```bash
# 仅演练，允许未提交的改动和已发布版本，在临时目录中构建
./scripts/release.sh translate fork --dry-run

# 发布单个或多个插件
./scripts/release.sh translate
./scripts/release.sh translate screenshot image-compress

# 自动选择新插件和版本有变化的插件，跳过 example，拒绝降级
./scripts/release.sh --all --dry-run
./scripts/release.sh --all
```

正式发布先构建整批插件，再逐个推送轻量 Tag、创建 Release 草稿、上传双平台 ZIP 并公开。全部成功后在临时克隆中合并 store/index.json 并归档各插件更新日志，统一提交并推送 main，冲突时最多尝试 5 次。成功后执行 `git pull --ff-only` 同步本地 main。不要手工修改索引或覆盖已发布版本。

### 中断恢复

保留原提交和本机 `.dev/releases/<插件ID>/v<版本>/` 下的 ZIP、候选索引及提交记录。在原命令后追加 `--resume`，例如：

```bash
./scripts/release.sh translate screenshot image-compress --resume
./scripts/release.sh --all --resume
```

脚本复用已构建的包，核对远端 Tag、已有文件的大小和 SHA256，仅补传草稿缺失的整份 ZIP。已公开且校验通过的 Release 会跳过上传。若只剩索引未推送，重跑即可补齐索引。提交或校验不匹配时停止，不覆盖远端文件。若构建前就发现版本错误且需要修改代码，请先核实远端状态，避免复用已经发布的版本号。

### 手动 Actions 备用入口

推送 Tag 不会触发 Actions。需要在 GitHub 上构建时，手动推送指向目标提交的插件 Tag，在 Actions → 插件发布 → Run workflow 中填写已有 Tag（例如 `file-diff/v0.1.2`）。手动工作流仍会重新构建，只用于独立发布，不用于接管本地中断的任务。

- 本地演练索引合并（不创建 Release、不改正式索引）：

```bash
cp store/index.json /tmp/index.json
python3 -B scripts/release_index.py .dev/packages/file-diff/v0.1.2/index.json /tmp/index.json file-diff/v0.1.2
```



## 商店本地验证

在主仓库 `toolbox-v3` 根目录执行以下命令，导入已构建的本机候选包。多个索引作为参数一次传入，命令会替换开发商店的候选列表。

```bash
go run ./cmd/store-preview ../toolbox-plugins/.dev/packages/file-diff/v0.1.2/index.json
```

重新进入商店读取本机索引。「刷新」访问远端正式索引，离线时保留缓存。预览工具只把本机候选包及其索引复制进开发版商店目录，不能用于正式分发。请先停止同名开发监听，在插件仓库用 `go run ./cmd/toolbox-plugin disable file-diff` 停用已安装的开发副本，再测试商店版。

- [x] 文件对比已独立提供图标、描述、入口及两个文件的选区声明，移除商店版且无开发版时所有入口消失。
- [x] 本地验证真实包安装及卸载。双版本更新和异常回退通过模拟 HTTP 验证。
- [ ] 正式发布远端验证和 Windows 真机验证待完成。

### 文件对比资源

Monaco Editor 及其工作线程随文件对比插件打包。修改 `diffui/vendor.js` 或升级依赖时，在 `diffui` 目录执行 `yarn install --frozen-lockfile` 和 `yarn build`，同步更新 `web` 中的构建产物和许可文件。日常 Go 构建无需安装 Node.js。

## 阶段 5 · 轻量插件

| 插件 | 类型 | 安装后的入口 |
| --- | --- | --- |
| ai-chat | 独立 MyGo 进程 | 功能中心或 `chat` |
| web-search | search | 启用后添加搜索引擎 |
| vscode | project | `code ` |
| trae | project | `trae ` |
| fork | project | `fork `，仅 Git 项目 |

配置型插件的版本来自 manifest.json，打包时只压缩清单，两个平台都无需编译。原生插件版本仍来自 mygo.json。开发命令、安装和卸载方式相同。项目启动依赖本机安装对应工具。

```bash
go run ./cmd/toolbox-plugin run web-search
# 单独生成一个配置插件的候选包
python3 -B scripts/package_plugin.py vscode/v0.1.0
```

- [x] 五个插件已生成本机候选包，验证安装、卸载及重装。AI 快问已测试 macOS 签名应用的窗口生命周期，配置插件已测试纯清单打包。
- [ ] 待验证 Windows 真机、外部编辑器实际打开项目和 AI 快问登录态。

## 阶段 6 · 复杂原生插件

| 插件 ID | 插件负责 | 宿主负责 |
| --- | --- | --- |
| `image-compress` | 压缩、额度、队列、保存和独立配置 | 触发词、开关、选中文件 |
| `translate` | 请求、取消、缓存和翻译浮窗 | 选区权限、服务配置与测试、全局快捷键 |
| `screenshot` | 屏幕录制权限、屏幕捕获、截图覆盖层、标注和多张贴图 | 入口与开关（功能中心卡片、托盘项、快捷键）、收起翻译浮窗；宿主不保留内置实现 |

开发时选择一个 ID 运行 `go run ./cmd/toolbox-plugin run translate`。触发截图前请先保存临时贴图，热更新会重启进程。不要在终端参数或日志中传递真实凭据。图片压缩插件在用户数据目录保存 `compression.json`，卸载保留配置。

```bash
go work use ./plugins/image-compress ./plugins/translate ./plugins/screenshot
go test -race ./plugins/image-compress ./plugins/translate ./plugins/screenshot
TOOLBOX_TEST_OVERLAY=1 go test -count=1 -v ./plugins/screenshot
python3 -B scripts/package_plugin.py image-compress/v0.1.2 --sign "Toolbox Local Dev"
```

- [x] 三个 0.1.0 候选包均已构建双平台产物，验证本地安装、卸载与重装。
- [x] macOS 验证签名和管道通信。桌面测试使用合成图创建蒙层和两张贴图，检查取消与独立关闭，不读取屏幕或剪贴板。
- [ ] Windows 真机、两端真实授权与多屏响应、外部翻译和 TinyPNG 联调待验收。

## 阶段 8 · 插件开发者指南

SDK 的协议、清单字段和权限说明见本仓库 `sdk/README.md`。下面是本仓库里的配套内容和打包时的检查。

| 插件 | 声明的权限 | 用途 |
| --- | --- | --- |
| `ai-chat` | `network` | 加载内嵌的 DeepSeek 对话页 |
| `file-diff` | `files` | 读取用户选择的两个文件 |
| `image-compress` | `files`、`network` | 选择、拖放和保存图片；TinyPNG 云端压缩 |
| `screenshot` | `screen`、`clipboard`、`files` | 截取屏幕和窗口列表；复制、保存 |
| `translate` | `clipboard`、`network` | 复制译文；请求翻译服务 |
| `example` 与配置型插件 | 无 | — |

正式发布时，使用新增权限的插件写入同一索引的 `extendedPlugins`，旧宿主只读取 `plugins`，新宿主合并读取两组。安装时展示权限说明，更新时突出新增权限。

打包前 `scripts/package_plugin.py` 会调用 `scripts/check_permissions.py`：清单里的权限名必须是 [SDK 权限字典](sdk/permissions.json) 定义的 34 项之一、不能重复、配置型插件不能声明；源码里出现的 `mygo.Clipboard`、`mygo.Dialog.Open/Save`、`DroppedFiles`、`UserHomeDir`、`net/http`、`netproxy`、`CapturePage`、`CGWindow*`、`screencapture`、`mygo.Shell`、`AXUIElement` 等调用，必须在清单里声明对应权限，否则打包失败。这项检查只覆盖常用接口，直接调用系统 API 的用法需要人工审核。

```bash
python3 -B -m unittest discover -s scripts
python3 -B scripts/package_plugin.py translate/v0.1.0 --sign "Toolbox Local Dev"
```

新增或修改插件时的检查清单：

1. 以 `plugins/example` 为模板，先声明 `id`、`name`、`keyword`、`apiVersion` 和实际用到的 `permissions`；可选 `hotkey` 声明默认全局快捷键。
2. 日志只写标准错误，不在命令行、日志或清单中写入选区、密钥、翻译配置等敏感内容。
3. 宿主会清空环境变量，插件不能依赖宿主进程的代理、令牌或其他变量。
4. 执行 `go test ./...`、`go tool mygo vet .` 和 `package_plugin.py`，再按「商店本地验证」导入开发版试用。

- [x] 清单权限声明、打包前权限检查、SDK 文档与最小模板（`plugins/example`）。
- [x] 宿主不校验插件签名（官方商店只从官方索引安装），插件进程环境隔离，商店卡片在安装前展示权限。
- [x] 自定义 ZIP 由用户手动导入。插件以当前用户身份运行，没有系统级沙箱，只应加载可信来源。
