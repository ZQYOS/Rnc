[![Rnc · Select. Send. Done.](website/banner.jpg)](https://zqyos.github.io/Rnc/)

# Rnc

[![Build](https://github.com/ZQYOS/Rnc/actions/workflows/build.yml/badge.svg)](https://github.com/ZQYOS/Rnc/actions/workflows/build.yml) [![Release](https://img.shields.io/github/v/release/ZQYOS/Rnc?include_prereleases)](https://github.com/ZQYOS/Rnc/releases) [![MIT](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

[English](README.en.md) · [下载测试版](https://github.com/ZQYOS/Rnc/releases) · [第三方许可](THIRD_PARTY_NOTICES.txt) · [Website](https://zqyos.github.io/Rnc/) · [Issues](https://github.com/ZQYOS/Rnc/issues)

在同一局域网内从访达或 Windows 文件资源管理器发送文件和文件夹。配对后静默接收。Go 独立实现，参考 LocalSend 的交互方式，协议不互通。无需账号、云端或剪贴板权限。

**v0.5.3 Beta** · [macOS · Apple silicon](https://github.com/ZQYOS/Rnc/releases/download/v0.5.3/Rnc-macOS-arm64.dmg) · [Windows · x64](https://github.com/ZQYOS/Rnc/releases/download/v0.5.3/Rnc-Setup-x64.exe) · [SHA256](https://github.com/ZQYOS/Rnc/releases/download/v0.5.3/SHA256SUMS)

![Rnc · Ctrl+Shift+J](website/demo.gif)

示例中按 Ctrl+Shift+J 发送选中的文件。设备和传输进度为模拟数据。

> 当前为测试版，建议在可信局域网内使用。此前版本已做 Windows 真机测试，v0.5.3 的新快捷键仍待真机验证。Windows 安装包未签名，macOS 版使用本地签名，未公证。

## 首次使用

1. **Apple 芯片 Mac** 退出旧版，打开 Rnc-macOS-arm64.dmg，将 Rnc.app 放进「应用程序」再打开。只有本地签名，未公证。若下载件被系统阻止，推荐从源码在自己的 Mac 构建。首次使用时允许本地网络和所需的文件夹访问权限。
2. **Windows x64** 退出旧版，双击 Rnc-Setup-x64.exe。安装到 %LOCALAPPDATA%\Rnc，创建开始菜单和「发送到」快捷方式，可选经典右键直接发送。也可直接运行 windows/Rnc.exe，免安装运行时保留其原路径。无需管理员权限。首次运行如有防火墙询问，只在信任的专用网络上允许。安装包未签名。
3. 两端保持 Rnc 运行。点击菜单栏或托盘中的 Rnc → 设备与传输。管理窗口独立运行，关闭窗口释放界面资源，后台仍可接收文件。登录自启默认关闭，可在右上角「设置」开启。Windows 需有 WebView2 运行时。
4. 两端打开管理窗口，在一端点「添加设备」，再点对方设备旁的「配对」。在两台电脑上核对六位数字，一致后分别确认。配对码有效期两分钟。只接受自己发起或确认的请求。每端独立保存信任关系，双向撤销时应在两端分别解除。
5. 如果没有发现设备，输入对方「添加设备」底部显示的同网段 IPv4 地址查找。访客网络的设备隔离可能阻止传输。

## 日常发送

- 界面默认跟随系统，可在「设置 → 语言」切换简体中文和 English。
- Mac 多选文件或文件夹，右键 → 服务 → 发送到 Windows（Rnc）。如未显示，启动 Rnc 后在系统设置的键盘快捷键 → 服务中检查该项。
- Windows 选中文件或文件夹，右键 → 发送到 Mac（Rnc）。在设置中可开关经典菜单项。Windows 11 的普通 EXE 版需先点「显示更多选项」。多选时也可通过「发送到 → Mac (Rnc)」发送。Windows 11 新式菜单需要另行生成带身份的 MSIX，见下文。
- 快捷发送默认关闭。在「设置 → 快捷发送」打开「启用全局快捷键」，用两个下拉框选择修饰键和主键，或点「录制快捷键」后按下想用的组合键（如 Ctrl+Shift+J，默认 Ctrl+J，Esc 取消录入），选择已配对目标，点右上角「保存」。快捷键全局生效。访达或资源管理器在前台且能读取选中项时直接发送，不做二次确认。其他应用中按键会打开系统文件选择框，确认后发送，取消则不发送。Windows 选择框仅支持文件。请避免使用 Ctrl+C 等常用组合。解除配对会清除绑定。快捷键目标独立于右键默认设备。Mac 第一次使用可能询问自动化访问访达的权限，Windows 无法区分多标签视图时请用独立窗口。
- 在「本机类型」可指定 Mac mini、MacBook、iMac、Mac Studio、Mac Pro 或 Windows 台式机、笔记本。默认尝试自动识别，机型类别会发给对端，不发送硬件序列号。
- 只有一台对端时自动选择。多台对端可在设备旁的「…」中指定右键发送的默认设备。
- 管理窗口内点按设备选择文件，或将文件与文件夹拖到设备图标上。点「…」还能选择文件夹、解除配对。
- 默认接收位置为用户主目录下的 Downloads/Rnc。建议使用专用目录，不要设置成程序目录、系统目录或登录启动目录。重名自动追加 (1)、(2) 等。不会自动打开收到的文件。
- 无逐文件确认框。管理页显示进度和最近 100 条记录。对端离线时系统菜单仍然可点，连接失败会记录，不会排队等待下次上线。

## 状态与提醒

设备图标上的绿点表示在线，黄点表示正在确认连接，灰点表示离线。悬停可查看说明。每 8 秒向已配对设备验证一次连接。最近一次成功验证超过 12 秒时转黄，达到 25 秒转灰。

以下三个开关默认关闭，点击立即保存。

- **仅已配对设备可见** 停止公开广播，拒绝陌生设备查询和新增配对，仍会用已知地址联系已配对设备。添加设备前请关闭此开关。如果两端都隐藏且 IP 同时变化，暂时在一端恢复可见以重新发现。其他电脑上的旧发现记录可能短暂保留。
- **传输完成提示音** 发送或接收一个顶层文件或文件夹成功后播放一次。
- **接收完成后通知** 接收落盘后调用系统通知，显示设备名及文件或文件夹名。macOS 首次开启会请求授权，Windows 使用原生 Toast。系统通知权限、横幅样式或专注模式可能影响显示。关闭管理窗口后，托盘程序仍可发送提醒。提醒不会自动打开文件。

## 传输边界

- 支持普通文件、空文件和目录树。符号链接、特殊文件和部分跨系统不兼容名称会导致该项失败。只复制文件内容和目录层次，不保留扩展属性、权限或时间戳。每个顶层项目的清单最多 100000 项、16 MiB。
- 分块大小 4 MiB。短暂断网时按接收端已写入位置恢复，最多连续重试五次。重启应用后需要重新发送。接收期间先写入 .rnc-* 暂存目录，成功后整体移动。运行中闲置一小时的任务会清理。异常退出遗留的暂存目录可在退出应用后核实并手动删除。
- UDP 42438 通过 IPv4 子网广播公开设备名、平台和证书指纹。广播信息不能授权接收。TCP 42438 使用 TLS 1.3、双向证书和配对证书指纹校验，配对码来自该连接的 TLS exporter。仅在可信局域网使用，不要将端口映射到公网。
- 托盘进程的本机接口仅监听 127.0.0.1:42439，令牌每次启动更新。配置在 Mac 的 ~/Library/Application Support/Rnc 或 Windows 的 %APPDATA%\Rnc。config.json 包含设备私钥，不要分享或提交。日志为 rnc.log，历史记录可能包含文件名和路径。
- 卸载前关闭登录启动，退出 Rnc 后移除应用。Mac 登录项位于 ~/Library/LaunchAgents/local.rnc.app.plist。Windows 在 shell:sendto 中移除 Mac (Rnc)，在开始菜单和 shell:startup 中移除 Rnc 快捷方式。删除配置会丢失配对，接收目录独立保留。

## 构建与验证

在 Mac 上安装 Go 1.26 或更高版本、Node.js 22.12+、npm、Python 3、makensis（brew install makensis）及 Xcode Command Line Tools。托盘依赖 github.com/energye/systray，许可证附在 packaging 中。

```sh
./build.sh
go vet ./...
GOOS=windows GOARCH=amd64 go vet ./...
go test -race ./...
# 先退出其他 Rnc 实例。此项会注册刚构建的应用并调用 macOS 系统服务。
RNC_TEST_WINDOW=1 RNC_TEST_SERVICE=1 go test -race -count=1 ./...
```

界面使用 Vue 3、TypeScript、Lucide 和 Wails v2。build.sh 会安装锁定的前端依赖、执行类型检查并将构建结果嵌入 Go 程序。直接运行 go test 前需先构建前端。产物在 dist 目录。Mac 面向当前架构。Windows x64 由 Go 交叉编译。系统服务测试使用临时配置、回环网络和模拟对端。RNC_LOOPBACK=1 用于禁用广播且仅监听本机，RNC_HOME 可指定独立的配置目录。

### Windows 11 新式菜单（可选构建，未真机验证）

packaging/win11 包含 IExplorerCommand 扩展源码和 MSIX 清单。经典菜单仅适用于普通 EXE，现代菜单仅适用于 MSIX。请勿同时安装两种版本。在 Windows 11 的 Visual Studio x64 开发者 PowerShell 中，确保 Windows SDK 以及与发布身份匹配的受信任代码签名证书可用。先把主程序放到 dist/windows/Rnc.exe，再运行以下命令。签名私钥无需上传。

```powershell
./packaging/win11/build.ps1 -Thumbprint <证书指纹>
```

生成 dist/Rnc-x64.msix，安装后根据需要重新登录再检查菜单。普通 EXE 安装程序不包含此扩展。参考 [Microsoft 文件资源管理器菜单扩展说明](https://learn.microsoft.com/en-us/windows/apps/desktop/modernize/integrate-packaged-app-with-file-explorer)。

### 版本回归测试清单

- [ ] Windows 安装、托盘、开始菜单、右键发送到以及两端登录自启。
- [ ] 局域网自动发现、手动 IP 查找、双向配对、重启后保留配对。
- [ ] 双向发送多选、中文目录、空文件、大视频和同名文件，核对内容及进度。
- [ ] 实际断网重连、离线失败、修改接收目录、解除配对后拒收。

## 搭配 Oink 使用

[Oink](https://github.com/oinkvm/oink) 可以让 Mac 和 Windows 共用一套键鼠、共享剪贴板，也支持在两台电脑之间拖拽文件。

如果你已经在访达或资源管理器里选好了整个文件夹，可以直接用 Rnc 右键发送。经常发给同一台电脑的话，给它绑定一个快捷键，选中后按一下就能发送。两款应用各自独立，使用 Rnc 时需单独配对。

## 许可

[MIT](LICENSE) · [第三方许可声明](THIRD_PARTY_NOTICES.txt)
