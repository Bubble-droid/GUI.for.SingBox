<div align="center">
  <img src="build/appicon.png" alt="GUI.for.SingBox icon" width="120" />
  <h1>GUI.for.SingBox <sup>fork</sup></h1>
  <p>An unofficial, Linux-focused fork of <a href="https://github.com/GUI-for-Cores/GUI.for.SingBox">GUI-for-Cores/GUI.for.SingBox</a>, adding Linux packages, a root core daemon, per-user config handling, persistent launch flags, and other behavior changes.</p>
  <p><strong>English</strong> · <a href="README.zh-CN.md">简体中文</a></p>
</div>

This repository is an unofficial fork of [GUI-for-Cores/GUI.for.SingBox](https://github.com/GUI-for-Cores/GUI.for.SingBox). It keeps the upstream GUI client for sing-box while adding Linux packaging, a system core daemon, XDG-aware storage, and additional desktop features. The [upstream documentation](https://gui-for-cores.github.io/guide/gfs/) and [live demo](https://gui-for-cores.github.io/guide/gfs/) are still useful for general app usage, but check this README for fork-specific differences.

> [!CAUTION]
> **Report fork-related issues only to this fork.** This is not the official/upstream repository. Never report issues caused by this fork—or issues you suspect may be related to fork changes—to `GUI-for-Cores/GUI.for.SingBox` or its official channels. Use [this fork's issue tracker](https://github.com/Bubble-droid/GUI.for.SingBox/issues/new/choose) with one of the bug report templates. Redact subscription URLs, server details, access tokens, and other sensitive information.

> [!WARNING]
> **Use at your own risk.** Most fork-specific features were vibe-coded and have not undergone a strict security audit. They may contain dangerous vulnerabilities, including risks arising from the privileged Linux daemon and group described below. Whether to use these features is your decision.

> [!NOTE]
> **Linux first; tested only on Linux.** Most fork changes target Linux and have only been tested on Linux. Compatibility, builds, and behavior on Windows and macOS are not guaranteed, even though build targets exist.

## Preview

The interface is inherited from upstream; the [upstream live demo](https://gui-for-cores.github.io/guide/gfs/) shows the general UI. Fork-specific settings and Linux behavior are documented below.

<p align="center">
  <img src="docs/imgs/light.png" alt="GUI.for.SingBox interface screenshot" width="760" />
</p>

## Differences from upstream

| Area | What this fork adds or changes |
| --- | --- |
| Linux packages and cores | `.deb`, `.rpm`, and Arch `.pkg.tar.zst` packages, plus a portable Linux `.tar.gz`; system packages bundle checksum-pinned stable and alpha sing-box cores, a launcher wrapper, shell completions, desktop integration, and a polkit rule for systemd-resolved DNS changes. |
| Linux system core daemon | System packages manage the core through `gui-for-singbox-daemon`, activated on demand by systemd socket activation. The core runs as root via a privileged `gui-for-singbox` group; system package mode does not use setcap, sudo, or pkexec. |
| Storage and config | Per-user XDG-aware data/config/cache directories on Linux (`gui-for-singbox`), managed config files in `data/config/*.yaml`, portable mode, explicit `--data-dir`, automatic legacy config migration, and config/cache folder shortcuts. |
| CLI and launch flags | One-shot `--data-dir`, `--portable`, and `--window-start-state`; persistent user-level `flags.conf` with an editor/reload UI, current launch-argument display, data-directory-scoped single-instance locking, and window start state carried into autostart. |
| Launch argument imports | Launch arguments can import profile JSON files and multiple subscription import links; the Linux desktop entry accepts multiple files/URIs (`%U`). |
| Updates | Prerelease update checks are opt-in; rolling release is disabled; self-update is blocked for system packages and non-writable install directories; in-app restart is removed; the running daemon version is shown in About. |
| UI, theme, and logging | Dynamic system accent color (XDG portal on Linux, DWM on Windows, `AppleAccentColor` on macOS); system proxy is off by default; backend stdout logging is opt-in; daemon startup failures surface core stderr/log tail in the log view. |
| Network and fixes | HTTP requests, downloads, and uploads fail on non-2xx responses with a unified frontend error; failed downloads do not write files; termination signals route through frontend cleanup; relative `OpenURI` paths and cross-device file moves are handled. |

## Linux packages and the core daemon

Linux builds produce:

- a portable binary and `.tar.gz` via `make build-linux`;
- `.deb`, `.rpm`, and Arch `.pkg.tar.zst` packages via the `make package-*` targets.

System packages bundle both stable and alpha sing-box cores. The versions and SHA-256 checksums are pinned in [`packaging/linux/cores/cores.txt`](packaging/linux/cores/cores.txt), and packaging downloads and verifies those archives before creating the package. The installed `gui-for-singbox` command is a small launcher that runs the real binary under `/usr/lib/gui-for-singbox/` and links the bundled cores into the effective data directory when no user-supplied core exists.

On system-package installs, core management goes through `gui-for-singbox-daemon`:

- systemd socket activation starts the root daemon on demand; the GUI does not need `systemctl` privileges;
- the daemon accepts fixed operations only (no arbitrary commands, arguments, environment variables, or file paths), validates submitted configurations with `sing-box check`, and writes them atomically;
- the core runs as root, so TUN, nftables, transparent proxying, and system process tracking work as with the official sing-box package;
- stable/alpha switching, per-user state, and core logs under `/var/lib/gui-for-singbox/` are managed by the daemon;
- system package mode does not use `setcap`, `sudo`, `sudoers`, `pkexec`, or a privileged helper.

`gui-for-singbox` is a **privileged group**. Members can ask the root daemon to run the sing-box core, giving them system-level network control. The installer never adds users to it automatically. Add only trusted users and log in again afterwards:

```bash
sudo usermod -aG gui-for-singbox <user>
```

Confirm the result with `id -nG`. System packages require systemd socket activation. If systemd is unavailable, the daemon cannot start; use the portable package instead. Portable and non-system installs keep the existing setcap/subprocess path, support downloading, replacing, and rolling back cores in the app, and do not use the daemon, socket, or `/var/lib/gui-for-singbox`.

See [`docs/linux-daemon.md`](docs/linux-daemon.md) (Chinese) for architecture, file paths, permissions, troubleshooting, and upgrade/uninstall behavior.

## Storage, configuration, and CLI

### Directory resolution

Data, config, and cache are resolved in this order:

1. A writable explicit data directory from `--data-dir` (command line or `flags.conf`): data, config (`config/`), and cache (`.cache/`) stay together under that directory.
2. A system package or a non-writable application binary directory: use per-user directories.
3. A writable portable data directory (`--portable`, or an existing `data/` directory next to the app root): stay self-contained with `data/`, `data/config/`, and `data/.cache/`.
4. Otherwise, use per-user directories.

On Linux, the default per-user locations are:

| Purpose | Default Linux location | Logical path |
| --- | --- | --- |
| Data | `${XDG_DATA_HOME:-~/.local/share}/gui-for-singbox` | `data` |
| Managed config YAML | `${XDG_CONFIG_HOME:-~/.config}/gui-for-singbox` | `data/config` |
| Cache | `${XDG_CACHE_HOME:-~/.cache}/gui-for-singbox` | `data/.cache` |
| Persistent launch flags | `${XDG_CONFIG_HOME:-~/.config}/gui-for-singbox/flags.conf` | fixed file |

Managed configuration files live in `data/config/*.yaml` (`user.yaml`, `profiles.yaml`, `subscribes.yaml`, `rulesets.yaml`, `plugins.yaml`, `scheduledtasks.yaml`). Generated core configuration remains under `data/sing-box/*` in the data directory. Edit app settings and profiles through the GUI rather than editing generated files by hand.

Portable mode keeps data, config, and cache under `<app root>/data`, `<app root>/data/config`, and `<app root>/data/.cache`. `flags.conf` always stays in the fixed per-user config directory so it can still point to a custom data directory. Non-Linux platforms keep upstream's `GUI.for.SingBox` directory naming and platform user directories; their behavior is not guaranteed.

On startup, legacy config files in the top level of the resolved data directory are moved to the config directory if the target does not already exist; existing files in the config directory always win. The legacy files are `user.yaml`, `profiles.yaml`, `subscribes.yaml`, `rulesets.yaml`, `plugins.yaml`, and `scheduledtasks.yaml`. Back up existing data before the first launch because this migration moves files.

`--data-dir` expands environment variables and a leading `~`, resolves relative paths against the working directory, and falls back to the normal layout if the target is not writable. A requested portable directory also falls back to per-user directories if it is not writable.

### Command-line flags

| Flag | Behavior |
| --- | --- |
| `-h`, `--help` | Show help and exit. |
| `-v`, `--version` | Show build metadata (version, commit, tree state, build date, builder, Go version, platform, system-package flag) and exit. |
| `-q`, `--quit` | Ask the running instance to quit. |
| `--data-dir <path>` | Use a custom data directory for this run. |
| `--portable` | Keep data next to the application for this run when possible. |
| `--window-start-state <normal\|minimised>` | Start the window in the given state for this run. |

Non-flag arguments are treated as launch imports: profile JSON files (including `file://` URIs) and subscription import links such as `sing-box://import-remote-profile?...`. The Linux desktop entry accepts multiple files/URIs (`%U`) and registers JSON and `sing-box://` handling.

### Persistent launch flags

Launch flags can be stored in `flags.conf` at the fixed per-user config path. The file is read before the data directory is resolved. It accepts one flag per line; blank lines and lines starting with `#` are ignored, and both `--flag=value` and `--flag value` forms are supported. Invalid lines are logged and skipped.

The Settings → General → Launch Flags section can edit, save, reload, and open the file, and shows the effective launch arguments for this run. Saved flags apply on the next launch. Command-line flags override the same values for one run only and are never written back. Data-directory and portable flags do not move or copy existing data.

The single-instance lock is scoped by the resolved data directory, so instances using different data directories can coexist. Autostart entries pass the configured window start state as a one-shot `--window-start-state` argument.

## App behavior, updates, and UI

- **Updates:** `Include Pre-release Versions in Updates` opts in to prerelease releases from this fork. Rolling release is forcibly disabled and its switch is locked off. Self-updates are blocked for system packages and whenever the application binary directory is not writable; use the package manager or replace the files manually instead. In-app restart has been removed: after a self-update completes, exit and start the app again manually. The About dialog shows the running daemon version for system package installs.
- **Theme and settings:** the `Dynamic` accent color option follows the system accent color via the XDG desktop portal on Linux, DWM on Windows, and `AppleAccentColor` on macOS, updating when the accent changes and falling back to the default palette when unavailable. The data, config, and cache folders have shortcut buttons. New settings default system proxy auto-configuration to off.
- **Logging:** backend and Wails stdout logs are silent in production by default. Enable `Print backend logs to stdout` in advanced settings and restart the app to capture them; development builds always log. In system package mode, when core startup fails, the daemon's configuration-check stderr and the unread core log tail are appended to the kernel log store so the log view can show the failure.
- **Network and stability:** non-2xx HTTP responses now fail for requests, downloads, and uploads, with a unified `HttpError` in frontend wrappers; unsuccessful downloads do not write destination files. Termination signals route through frontend cleanup, `OpenURI` resolves relative paths, and file moves fall back to copy-then-delete across filesystems.
- **Build metadata:** the Go module is now `github.com/Bubble-droid/GUI.for.SingBox`, project/update links point to this fork, and version output includes build metadata.

## Quick migration

1. **Back up first.** Stop any running upstream or fork instance and back up your existing data/config directory. Upstream's default Linux data directory is typically `~/.local/share/GUI.for.SingBox`; this fork's per-user default is `~/.local/share/gui-for-singbox`, so old data is not picked up automatically unless you point to it or copy it.
2. **Install the fork.**
   - **Linux system package:** install the `.deb`, `.rpm`, or `.pkg.tar.zst` from the [releases page](https://github.com/Bubble-droid/GUI.for.SingBox/releases) (or build it yourself). systemd is required. Add your trusted user to the privileged group and log in again:

     ```bash
     sudo usermod -aG gui-for-singbox "$USER"
     ```

     The package install script enables `gui-for-singbox-daemon.socket` when systemd is available. If it was not enabled, run `sudo systemctl enable --now gui-for-singbox-daemon.socket`; without systemd, use the portable package instead.
   - **Portable package:** extract the Linux `.tar.gz`. It does not use the daemon, privileged group, or systemd and keeps the setcap/subprocess core workflow.
3. **Reuse or copy existing data.**
   - To reuse data in place, launch once with `--data-dir=/path/to/old/data`, or put `--data-dir=/path/to/old/data` in `flags.conf` / the Launch Flags editor for future launches.
   - To use the new default directory, copy your old data contents into `~/.local/share/gui-for-singbox` before first launch. Legacy YAML files at the data root are then moved into the resolved config directory when no target file exists; existing target files take precedence and there is no merge.
   - `--data-dir` and `--portable` only select paths for the run; they never copy or move existing data. Switching between portable and system package installs likewise does not migrate data automatically.
4. **Verify the setup.** Confirm `id -nG` lists `gui-for-singbox` (system package), check `systemctl status gui-for-singbox-daemon.socket`, then start the app and check the core log view. For failures, inspect `journalctl -u gui-for-singbox-daemon.service -b` and the troubleshooting section in [`docs/linux-daemon.md`](docs/linux-daemon.md). Report remaining issues through this fork's issue tracker, never upstream.

## Building with the Makefile

The [`Makefile`](Makefile) is a thin wrapper around [`scripts/task.sh`](scripts/task.sh). Run `make help` for the built-in help. Tools installed by the workflow live in `.bin/`; build outputs go to `build/bin/` and packages go to `dist/`.

Prerequisites:

- Go (matching `go.mod`), Node.js, pnpm, git, bash, plus `curl`, `tar`, and `sha256sum` for downloading checksum-pinned cores during packaging.
- Linux Wails build dependencies, for example `libgtk-3-dev` and `libwebkit2gtk-4.1-dev` on Debian/Ubuntu. Runtime package dependencies are declared in [`nfpm.yaml`](nfpm.yaml).
- pnpm must be installed separately; `make init` installs `lefthook`, `wails`, and `nfpm` into `.bin/` using `go install` and sets up git hooks.

Common targets:

| Target | Description |
| --- | --- |
| `make init` | Install tools into `.bin/` and set up git hooks. |
| `make dev` | Start Wails dev mode (`dev` plus `webkit2_41` tags on Linux). |
| `make build-frontend` | Install frontend dependencies with `pnpm install --frozen-lockfile` and build assets with `VITE_APP_VERSION` injected. |
| `make all` | Default target: build the frontend, then build for the host platform. |
| `make build-linux` | Build the portable Linux binary and `build/bin/GUI.for.SingBox-<version>-linux-<arch>.tar.gz` using `webkit2_41`. |
| `make package-deb` / `package-rpm` / `package-pacman` | Build a package in `dist/` with nFPM. |
| `make package-linux` | Run all three Linux package targets. |
| `make build-windows` / `build-macos` | Build Windows/macOS artifacts; these targets exist but are not guaranteed for this fork. |
| `make clean` | Remove application/daemon binaries and markers from `build/bin/` and packages matching `dist/gui-for-singbox*`; the core download cache under `dist/cores/` is left in place. |
| `make help` | Show target and override help. |

Packaging notes:

- Run `make build-frontend` before `make build-linux` or a package target. Alternatively, `make all` builds the frontend and host binary first, after which `make package-linux` creates the Linux packages. Run `make all` followed by `make package-linux` to produce both the Linux portable archive and all packages.
- Package targets automatically ensure a dedicated system-package binary (built with the system-package flag) and `build/bin/gui-for-singbox-daemon` exist. They also download and SHA-256-verify the stable and alpha sing-box archives from `packaging/linux/cores/cores.txt` into `dist/cores/` before packaging. `build-linux` clears the package-binary markers, so a later package target rebuilds its dedicated binary instead of packaging the portable one.
- `make install-tools` installs all tools; `make install-tools TOOLS="wails nfpm"` or `make install-wails` / `make install-nfpm` installs a subset.

Environment overrides:

| Variable | Default | Purpose |
| --- | --- | --- |
| `ARCH` | `go env GOARCH` | Target architecture for builds and packages. |
| `APP_VERSION` | `git describe --tags --always --match="v*.*.*"` or `v0.0.0-dev` | Version injected into binaries, frontend, and package names. |
| `PACKAGER` | Git config `user.name <user.email>`, or `Unknown Packager <user@example.com>` | Package maintainer information. |
| `SOURCE_DATE_EPOCH` | Current Unix time | Unix timestamp embedded as `BuildDate` and used for package timestamps; set it for reproducible builds. |

Examples:

```bash
# Linux portable archive and all package formats
make init
make all
make package-linux

# Build frontend separately, then package (dedicated package binary + daemon + cores)
make build-frontend
make package-linux

# Cross-build packages for another architecture with explicit version/maintainer
ARCH=arm64 APP_VERSION=v1.2.3 PACKAGER="Your Name <you@example.com>" make package-linux
```

See [`packaging/linux/cores/README.md`](packaging/linux/cores/README.md) for the bundled core manifest and checksum update workflow.

## Arch Linux PKGBUILD (manual)

Arch Linux packaging is maintained in the separate [`gui-for-singbox-arch`](https://github.com/Bubble-droid/gui-for-singbox-arch) repository. It is not wired into this repository's Makefile, `scripts/task.sh`, or GitHub Actions, and does not replace the nFPM `make package-pacman` target.

```bash
git clone https://github.com/Bubble-droid/gui-for-singbox-arch.git
cd gui-for-singbox-arch
makepkg -si
```

The repository tracks this fork's `dev` branch and derives the package version from the latest fetched commit. The alpha core is not bundled by default; build it with `makepkg -si` from the `gui-for-singbox-alpha-core` directory in the same repository when needed. The two repositories have independent Git histories, so changes in the packaging repository do not affect this one.

## Documentation and support

- [Upstream application documentation](https://gui-for-cores.github.io/guide/gfs/) and [community](https://gui-for-cores.github.io/guide/gfs/community) — general usage; may not describe fork changes.
- [`docs/linux-daemon.md`](docs/linux-daemon.md) — Linux daemon architecture, permissions, paths, and troubleshooting (Chinese).
- [This fork's releases](https://github.com/Bubble-droid/GUI.for.SingBox/releases) and [issue tracker](https://github.com/Bubble-droid/GUI.for.SingBox/issues/new/choose) — report fork-related issues here, never upstream.
