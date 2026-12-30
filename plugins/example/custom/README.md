# 独立 ZIP 示例

先按仓库 README 配好 go.work，在 plugins/example 目录执行对应平台的命令。示例使用原有窗口代码，独立清单只用于手动打包，不改变商店索引。重新打包前移走旧 ZIP。

## macOS Apple Silicon

```bash
go tool mygo build -platform darwin/arm64 -skip-installer
cd build/darwin-arm64
cp ../../custom/darwin-arm64/manifest.json .
zip -r example.zip manifest.json "Toolbox Example.app"
```

## Windows x64

```powershell
go tool mygo build -platform windows/amd64 -skip-installer
Set-Location build/windows-amd64
Copy-Item ../../custom/windows-amd64/manifest.json .
Compress-Archive -Path manifest.json,"Toolbox Example.exe" -DestinationPath example.zip -Force
```

打开「插件商店 → 安装本地插件」导入 example.zip。若已有官方示例，请在确认弹窗调整触发词。用启动器打开示例窗口，关闭后再尝试更新或卸载。
