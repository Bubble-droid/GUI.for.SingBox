<div align="center">
  <img src="build/appicon.png" alt="GUI.for.SingBox 图标" width="120" />
  <h1>GUI.for.SingBox <sup>fork</sup></h1>
  <p><a href="https://github.com/GUI-for-Cores/GUI.for.SingBox">GUI-for-Cores/GUI.for.SingBox</a> 的非官方 Linux 优先分支，新增 Linux 软件包、root 核心守护进程、用户级配置目录、持久化启动参数以及其他行为改动。</p>
  <p><a href="README.md">English</a> · <strong>简体中文</strong></p>
</div>

本仓库是 [GUI-for-Cores/GUI.for.SingBox](https://github.com/GUI-for-Cores/GUI.for.SingBox) 的非官方 fork。它保留上游的 sing-box 图形客户端功能，同时新增 Linux 打包、系统核心守护进程、XDG 感知的存储布局和桌面端功能。上游的[应用文档](https://gui-for-cores.github.io/guide/gfs/)与[在线演示](https://gui-for-cores.github.io/guide/gfs/)仍可用于了解通用功能，但与本 fork 相关的差异请以本 README 为准。

> [!CAUTION]
> **与本 fork 相关的问题只能反馈到本 fork。** 本仓库不是官方/上游仓库。切勿将本 fork 引入的问题，或你怀疑与 fork 改动有关的问题，报告给 `GUI-for-Cores/GUI.for.SingBox` 或其官方渠道。请使用[本 fork 的 Issue 跟踪器](https://github.com/Bubble-droid/GUI.for.SingBox/issues/new/choose)并选择对应的问题模板。提交前请隐去订阅地址、节点信息、访问令牌等敏感内容。

> [!WARNING]
> **使用风险自负。** 本 fork 的大部分新增功能以 vibe coding 方式实现，未经过严格的安全审计，可能包含危险漏洞，包括下文所述的 Linux 特权守护进程与特权组带来的风险。是否使用这些功能由你自行判断。

> [!NOTE]
> **面向 Linux，且仅在 Linux 上测试。** 本 fork 的大部分改动面向 Linux，并且只在 Linux 上验证过。即使构建脚本中存在 Windows/macOS 目标，也不保证其在 Windows 或 macOS 上的兼容性、构建结果或行为。

## 界面预览

界面继承自上游；[上游在线演示](https://gui-for-cores.github.io/guide/gfs/)展示的是通用界面。与本 fork 相关的设置和 Linux 行为请参见下文。

<p align="center">
  <img src="docs/imgs/light.png" alt="GUI.for.SingBox 界面截图" width="760" />
</p>

## 与上游的主要差异

| 方面 | 本 fork 新增或改动 |
| --- | --- |
| Linux 软件包与核心 | 提供 `.deb`、`.rpm`、Arch `.pkg.tar.zst` 软件包以及 Linux 便携 `.tar.gz`；系统包内置由校验和锁定的 stable/alpha sing-box 核心、启动包装脚本、Shell 补全、桌面集成，以及用于 systemd-resolved DNS 修改的 polkit 规则。 |
| Linux 系统核心守护进程 | 系统包通过 `gui-for-singbox-daemon` 管理核心，由 systemd socket activation 按需启动。核心作为 root 运行，权限由特权组 `gui-for-singbox` 控制；系统包模式不使用 setcap、sudo 或 pkexec。 |
| 存储与配置 | Linux 上使用 XDG 感知的用户级数据/配置/缓存目录（目录名 `gui-for-singbox`），应用管理的配置位于 `data/config/*.yaml`，支持便携模式、显式 `--data-dir`、旧配置自动迁移，以及配置/缓存文件夹快捷入口。 |
| 命令行与启动参数 | 单次生效的 `--data-dir`、`--portable`、`--window-start-state`；固定的用户级持久化 `flags.conf` 及编辑/重新加载界面、本次启动参数展示、按数据目录区分的单实例锁，以及自启动时携带窗口启动状态。 |
| 启动参数导入 | 启动参数可导入配置 JSON 文件和多个订阅导入链接；Linux 桌面入口支持多文件/URI（`%U`）。 |
| 更新 | 预发布版本更新检查可主动开启；滚动发行被禁用；系统包和不可写的安装目录禁止自动更新；移除应用内重启；关于窗口显示当前运行的守护进程版本。 |
| 界面、主题与日志 | 支持动态系统强调色（Linux 通过 XDG portal，Windows 通过 DWM，macOS 通过 `AppleAccentColor`）；系统代理默认关闭；后端标准输出日志默认关闭，可按需开启；守护进程启动失败时会在日志视图显示核心 stderr/日志尾部。 |
| 网络与修复 | HTTP 请求、下载和上传遇到非 2xx 响应会返回错误，前端使用统一的错误类型；失败的下载不会写入文件；终止信号会经过前端清理流程；支持 `OpenURI` 相对路径以及跨文件系统移动文件。 |

## Linux 软件包与核心守护进程

Linux 构建会生成：

- 通过 `make build-linux` 生成便携二进制和 `.tar.gz`；
- 通过 `make package-*` 生成 `.deb`、`.rpm` 和 Arch `.pkg.tar.zst` 软件包。

系统软件包同时内置 stable 和 alpha 两个 sing-box 核心。版本和 SHA-256 校验和统一维护在 [`packaging/linux/cores/cores.txt`](packaging/linux/cores/cores.txt)，打包时会下载并校验对应压缩包。安装后的 `gui-for-singbox` 命令是一个启动包装脚本：它会运行位于 `/usr/lib/gui-for-singbox/` 下的实际二进制，并在有效数据目录中不存在用户核心时，把内置核心链接进去。

在系统软件包安装模式下，核心管理交由 `gui-for-singbox-daemon` 负责：

- systemd socket activation 会按需启动 root 守护进程，GUI 不需要 `systemctl` 权限；
- 守护进程只接受固定语义的操作，不接收任意命令、参数、环境变量或文件路径；提交的配置会先经过 `sing-box check` 校验，再原子写入；
- 核心以 root 运行，因此可以像官方 sing-box 软件包一样使用 TUN、nftables、透明代理和系统进程追踪；
- stable/alpha 切换、按用户隔离的状态以及 `/var/lib/gui-for-singbox/` 下的核心日志都由守护进程管理；
- 系统包模式不使用 `setcap`、`sudo`、`sudoers`、`pkexec` 或特权 helper。

`gui-for-singbox` 是一个**特权组**：组成员可以让 root 守护进程以 root 启动 sing-box 核心，相当于拥有系统级网络控制能力。安装脚本不会自动把任何用户加入该组。只应添加可信用户，并在添加后重新登录：

```bash
sudo usermod -aG gui-for-singbox <user>
```

使用 `id -nG` 确认组关系已生效。系统软件包依赖 systemd socket activation；如果系统没有 systemd，守护进程无法启动，请改用便携包。便携包和非系统安装继续沿用原有的 setcap + 子进程方案，支持在应用内下载、替换和回滚核心，不使用守护进程、socket 或 `/var/lib/gui-for-singbox`。

完整的架构、路径、权限、故障排查以及升级/卸载行为见 [`docs/linux-daemon.md`](docs/linux-daemon.md)。

## 数据、配置与命令行

### 目录解析

数据、配置和缓存目录按以下顺序解析：

1. `--data-dir`（命令行或 `flags.conf`）指定且可写的显式数据目录：数据、配置（`config/`）和缓存（`.cache/`）都位于该目录下。
2. 系统软件包，或应用二进制所在目录不可写：使用用户级目录。
3. 可写的便携数据目录（指定 `--portable`，或应用根目录旁已存在 `data/` 目录）：保持自包含，使用 `data/`、`data/config/` 和 `data/.cache/`。
4. 其他情况：使用用户级目录。

Linux 上默认的用户级位置如下：

| 用途 | Linux 默认位置 | 逻辑路径 |
| --- | --- | --- |
| 数据 | `${XDG_DATA_HOME:-~/.local/share}/gui-for-singbox` | `data` |
| 应用管理的配置 YAML | `${XDG_CONFIG_HOME:-~/.config}/gui-for-singbox` | `data/config` |
| 缓存 | `${XDG_CACHE_HOME:-~/.cache}/gui-for-singbox` | `data/.cache` |
| 持久化启动参数 | `${XDG_CONFIG_HOME:-~/.config}/gui-for-singbox/flags.conf` | 固定文件 |

应用管理的配置文件位于 `data/config/*.yaml`（`user.yaml`、`profiles.yaml`、`subscribes.yaml`、`rulesets.yaml`、`plugins.yaml`、`scheduledtasks.yaml`）。生成的 sing-box 配置仍位于数据目录下的 `data/sing-box/*`。请通过图形界面修改设置和配置，不要手动编辑生成文件。

便携模式会把数据、配置和缓存放在 `<应用根目录>/data`、`<应用根目录>/data/config` 和 `<应用根目录>/data/.cache`。`flags.conf` 始终位于固定的用户级配置目录，这样它仍可以指向自定义数据目录。非 Linux 平台保留上游的 `GUI.for.SingBox` 目录命名和平台用户目录，其行为不做保证。

启动时，如果配置目录中的目标文件尚不存在，解析后数据目录顶层的旧配置文件会被移动到配置目录；配置目录中已有同名文件时始终优先保留现有文件。参与迁移的旧文件为 `user.yaml`、`profiles.yaml`、`subscribes.yaml`、`rulesets.yaml`、`plugins.yaml` 和 `scheduledtasks.yaml`。因为迁移会移动源文件，首次启动前请备份现有数据。

`--data-dir` 会展开环境变量和开头的 `~`，相对路径基于当前工作目录解析；目标不可写时会回退到正常目录解析顺序。指定的便携目录不可写时也会回退到用户级目录。

### 命令行参数

| 参数 | 行为 |
| --- | --- |
| `-h`, `--help` | 显示帮助并退出。 |
| `-v`, `--version` | 显示构建信息（版本、提交、工作区状态、构建时间、构建者、Go 版本、平台、系统包标记）并退出。 |
| `-q`, `--quit` | 请求正在运行的实例退出。 |
| `--data-dir <path>` | 本次运行使用自定义数据目录。 |
| `--portable` | 本次运行尽可能将数据保存在应用旁（便携模式）。 |
| `--window-start-state <normal\|minimised>` | 本次运行以指定状态启动窗口。 |

非参数位置参数会作为启动导入处理：配置 JSON 文件（包括 `file://` URI）以及订阅导入链接，例如 `sing-box://import-remote-profile?...`。Linux 桌面入口支持多文件/URI（`%U`），并注册 JSON 和 `sing-box://` 处理。

### 持久化启动参数

启动参数可以保存在固定用户级配置路径的 `flags.conf` 中。该文件会在解析数据目录之前读取。文件每行一个参数；空行和以 `#` 开头的行会被忽略；支持 `--flag=value` 和 `--flag value` 两种写法。无效行会被记录并跳过。

“设置 → 通用 → 启动参数”区域可以编辑、保存、重新加载并打开该文件，同时显示本次运行实际生效的启动参数。保存后的参数在下次启动生效。命令行传入的同名参数只覆盖本次运行，不会被写回文件。数据目录或便携模式参数不会移动或复制已有数据。

单实例锁按解析后的数据目录区分，因此使用不同数据目录的实例可以同时运行。自启动项会把配置的窗口启动状态作为一次性的 `--window-start-state` 参数传入。

## 应用行为、更新与界面

- **更新：** 开启“更新包含预发布版本”后，会从本 fork 的发布中检查预发布版本。滚动发行被强制禁用，对应开关也已锁定关闭。系统软件包以及二进制目录不可写时无法使用应用内自动更新，请通过系统包管理器升级或手动替换文件。应用内重启已被移除：自动更新完成后，需要手动退出并重新启动应用。“关于”窗口会为系统包安装显示当前运行的守护进程版本。
- **主题与设置：** “动态”颜色选项会跟随系统强调色：Linux 通过 XDG 桌面 portal，Windows 通过 DWM，macOS 通过 `AppleAccentColor`；系统强调色变化时界面会更新，无法获取时回退到默认配色。数据、配置和缓存文件夹均提供快捷打开按钮。新设置的系统代理自动配置默认关闭。
- **日志：** 生产构建默认不向标准输出打印后端和 Wails 日志。可在高级设置中开启“将后端日志输出到标准输出”并重启应用以捕获日志；开发构建始终输出日志。系统包模式下核心启动失败时，守护进程配置检查返回的 stderr 以及尚未读取的核心日志尾部会追加到核心日志存储中，以便日志视图显示失败详情。
- **网络与稳定性：** 请求、下载和上传遇到非 2xx HTTP 响应时会判定为失败，前端统一抛出 `HttpError`；失败的下载不会写出目标文件。终止信号会经过前端清理流程；`OpenURI` 支持相对路径；跨文件系统移动文件时会回退为先复制再删除。
- **构建信息：** Go 模块路径已改为 `github.com/Bubble-droid/GUI.for.SingBox`，项目/更新链接指向本 fork，版本输出包含构建元数据。

## 快速迁移

1. **先备份。** 停止正在运行的上游或 fork 实例，并备份现有的数据/配置目录。上游 Linux 默认数据目录通常是 `~/.local/share/GUI.for.SingBox`，本 fork 的用户级默认目录是 `~/.local/share/gui-for-singbox`；如果不显式指向旧目录或手动复制，旧数据不会被自动接管。
2. **安装本 fork。**
   - **Linux 系统软件包：** 从[发布页面](https://github.com/Bubble-droid/GUI.for.SingBox/releases)安装 `.deb`、`.rpm` 或 `.pkg.tar.zst`（也可以自行构建）。系统包需要 systemd。将可信用户加入特权组后重新登录：

     ```bash
     sudo usermod -aG gui-for-singbox "$USER"
     ```

     如果系统可用，安装脚本会自动启用 `gui-for-singbox-daemon.socket`；如果没有启用，可手动执行 `sudo systemctl enable --now gui-for-singbox-daemon.socket`。没有 systemd 时请改用便携包。
   - **便携包：** 解压 Linux `.tar.gz` 即可。它不使用守护进程、特权组或 systemd，继续沿用 setcap + 子进程的核心管理方式。
3. **复用或复制已有数据。**
   - 如果要在原位置复用数据，可先用 `--data-dir=/path/to/old/data` 启动一次；后续长期使用可在 `flags.conf` 或启动参数编辑器中写入 `--data-dir=/path/to/old/data`。
   - 如果要使用新的默认目录，请在首次启动前把旧数据内容复制到 `~/.local/share/gui-for-singbox`。数据根目录顶层的旧 YAML 文件随后会在目标不存在时自动移入解析后的配置目录；已有目标文件优先保留，不会自动合并。
   - `--data-dir` 和 `--portable` 只决定本次运行使用的路径，不会复制或移动已有数据。在便携包和系统软件包之间切换同样不会自动迁移数据。
4. **验证配置。** 确认 `id -nG` 包含 `gui-for-singbox`（系统包安装），检查 `systemctl status gui-for-singbox-daemon.socket`，然后启动应用并查看核心日志视图。如果失败，请查看 `journalctl -u gui-for-singbox-daemon.service -b` 以及 [`docs/linux-daemon.md`](docs/linux-daemon.md) 中的故障排查部分。仍无法解决的问题请通过本 fork 的 Issue 跟踪器反馈，切勿提交到上游。

## 使用 Makefile 构建

[`Makefile`](Makefile) 是对 [`scripts/task.sh`](scripts/task.sh) 的简单封装。运行 `make help` 可查看内置帮助。工作流安装的工具位于 `.bin/`，构建输出位于 `build/bin/`，软件包输出位于 `dist/`。

前置条件：

- 与 `go.mod` 匹配的 Go、Node.js、pnpm、git、bash，以及打包时下载核心所需的 `curl`、`tar`、`sha256sum`。
- Linux 上的 Wails 构建依赖，例如 Debian/Ubuntu 的 `libgtk-3-dev` 和 `libwebkit2gtk-4.1-dev`。软件包运行时依赖声明在 [`nfpm.yaml`](nfpm.yaml) 中。
- pnpm 需要单独安装；`make init` 会通过 `go install` 把 `lefthook`、`wails` 和 `nfpm` 安装到 `.bin/`，并设置 git hooks。

常用目标：

| 目标 | 说明 |
| --- | --- |
| `make init` | 把工具安装到 `.bin/` 并设置 git hooks。 |
| `make dev` | 启动 Wails 开发模式（Linux 上使用 `dev` 和 `webkit2_41` 标签）。 |
| `make build-frontend` | 通过 `pnpm install --frozen-lockfile` 安装前端依赖，并注入 `VITE_APP_VERSION` 构建资源。 |
| `make all` | 默认目标：先构建前端，再构建当前宿主平台版本。 |
| `make build-linux` | 使用 `webkit2_41` 构建 Linux 便携二进制，并生成 `build/bin/GUI.for.SingBox-<version>-linux-<arch>.tar.gz`。 |
| `make package-deb` / `package-rpm` / `package-pacman` | 使用 nFPM 在 `dist/` 中构建对应格式的软件包。 |
| `make package-linux` | 依次执行上述三种 Linux 软件包构建。 |
| `make build-windows` / `build-macos` | 构建 Windows/macOS 产物；目标存在，但本 fork 不做保证。 |
| `make clean` | 删除 `build/bin/` 中的应用/守护进程二进制及标记文件，以及 `dist/gui-for-singbox*` 软件包；`dist/cores/` 下的核心下载缓存会保留。 |
| `make help` | 显示目标和环境变量覆盖帮助。 |

打包说明：

- 在运行 `make build-linux` 或打包目标之前需要先运行 `make build-frontend`。也可以先运行 `make all`，它会先构建前端和宿主平台二进制，然后再运行 `make package-linux` 生成 Linux 软件包。依次运行 `make all` 和 `make package-linux` 会同时生成 Linux 便携压缩包和全部软件包。
- 打包目标会自动确保存在专用的系统包二进制（带系统包标记）以及 `build/bin/gui-for-singbox-daemon`。打包前还会根据 `packaging/linux/cores/cores.txt` 下载稳定版和 alpha 版 sing-box 压缩包、执行 SHA-256 校验，并解压到 `dist/cores/`。`build-linux` 会清除打包二进制标记，因此之后再执行打包目标会重新构建专用二进制，而不会误打包便携版本。
- `make install-tools` 安装全部工具；`make install-tools TOOLS="wails nfpm"` 或 `make install-wails` / `make install-nfpm` 可只安装部分工具。

环境变量覆盖：

| 变量 | 默认值 | 用途 |
| --- | --- | --- |
| `ARCH` | `go env GOARCH` | 构建和打包的目标架构。 |
| `APP_VERSION` | `git describe --tags --always --match="v*.*.*"` 或 `v0.0.0-dev` | 注入二进制、前端和软件包命名的版本号。 |
| `PACKAGER` | Git 配置中的 `user.name <user.email>`，否则为 `Unknown Packager <user@example.com>` | 软件包维护者信息。 |
| `SOURCE_DATE_EPOCH` | 当前 Unix 时间 | 作为 `BuildDate` 注入并用于软件包时间戳的 Unix 时间戳；可复现构建时可显式指定。 |

示例：

```bash
# 构建 Linux 便携压缩包和全部软件包格式
make init
make all
make package-linux

# 单独构建前端后再打包（自动构建专用包二进制 + 守护进程 + 核心）
make build-frontend
make package-linux

# 为其他架构打包，并指定版本与维护者
ARCH=arm64 APP_VERSION=v1.2.3 PACKAGER="Your Name <you@example.com>" make package-linux
```

内置核心清单与校验和更新流程见 [`packaging/linux/cores/README.md`](packaging/linux/cores/README.md)。

## Arch Linux 原生 PKGBUILD（手动使用）

Arch Linux 打包配方独立维护在 [`gui-for-singbox-arch`](https://github.com/Bubble-droid/gui-for-singbox-arch) 仓库，不接入本仓库的 Makefile、`scripts/task.sh` 或 GitHub Actions，也不替代 nFPM 的 `make package-pacman`。

```bash
git clone https://github.com/Bubble-droid/gui-for-singbox-arch.git
cd gui-for-singbox-arch
makepkg -si
```

该仓库跟踪本 fork 的 `dev` 分支，每次构建会获取最新提交并据此生成包版本。alpha 核心默认不捆绑，需要时在同仓库的 `gui-for-singbox-alpha-core` 目录执行 `makepkg -si`。两个仓库的 Git 历史相互独立，打包仓库的变更不会影响本仓库。

## 文档与反馈

- [上游应用文档](https://gui-for-cores.github.io/guide/gfs/)和[社区](https://gui-for-cores.github.io/guide/gfs/community)——通用功能介绍，可能未涵盖本 fork 的改动。
- [`docs/linux-daemon.md`](docs/linux-daemon.md)——Linux 守护进程架构、权限、路径与故障排查。
- [本 fork 的发布页面](https://github.com/Bubble-droid/GUI.for.SingBox/releases)和 [Issue 跟踪器](https://github.com/Bubble-droid/GUI.for.SingBox/issues/new/choose)——与本 fork 相关的问题请在这里反馈，切勿提交到上游。
