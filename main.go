package main

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"os"
	"sync/atomic"
	"time"

	"github.com/Bubble-droid/GUI.for.SingBox/bridge"
	"github.com/Bubble-droid/GUI.for.SingBox/internal/cli"
	"github.com/Bubble-droid/GUI.for.SingBox/internal/logging"
	"github.com/Bubble-droid/GUI.for.SingBox/internal/signals"
	"github.com/Bubble-droid/GUI.for.SingBox/internal/storage"
	"github.com/Bubble-droid/GUI.for.SingBox/internal/theme"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/logger"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed frontend/dist/favicon.ico
var icon []byte

//go:embed build/appicon.png
var appIcon []byte

func main() {
	// Default to silent before the persisted setting is loaded; dev builds
	// keep logging regardless of the setting.
	logging.Configure(false)

	cmd := cli.HandleFlags(os.Args[1:])
	if cmd.Action == cli.ActionExit {
		os.Exit(cmd.ExitCode)
	}

	// Persistent flags live in a fixed per-user file; command-line flags only
	// override them for this run and are never written back.
	launch := cli.LoadLaunchFlags(storage.LaunchFlagsPath()).WithOverride(cmd)

	// Record the effective launch parameters for this startup: persisted flags
	// after command-line overrides, plus deep links or file paths.
	bridge.Env.LaunchArgs = launch.Args(cmd.Positional)

	app := bridge.CreateApp(bridge.LaunchOptions{
		DataDir:          launch.DataDir,
		Portable:         launch.Portable,
		WindowStartState: launch.WindowStartState,
	})
	appLogger := logging.Configure(bridge.Config.BackendLog)

	windowStartState := options.Normal
	if bridge.Env.WindowStartState == bridge.WindowStartStateMinimised {
		windowStartState = options.Minimised
	}

	trayIcon := icon
	if bridge.Env.OS == "linux" {
		trayIcon = appIcon
	}
	trayStart, trayEnd := bridge.CreateTray(app, trayIcon)
	var isTrayStarted bool

	var sigHandler atomic.Pointer[signals.Handler]
	defer func() {
		if h := sigHandler.Load(); h != nil {
			h.Close()
		}
	}()

	// Create application with options
	err := wails.Run(&options.App{
		MinWidth:         600,
		MinHeight:        400,
		DisableResize:    false,
		Menu:             app.AppMenu,
		Title:            bridge.Env.AppName,
		Frameless:        bridge.Env.OS != "darwin" && !bridge.Config.SystemTitleBar,
		Width:            bridge.Config.Width,
		Height:           bridge.Config.Height,
		StartHidden:      windowStartState == options.Minimised,
		WindowStartState: windowStartState,
		BackgroundColour: &options.RGBA{R: 255, G: 255, B: 255, A: 1},
		Windows: &windows.Options{
			WebviewIsTransparent: true,
			WindowIsTranslucent:  true,
			ContentProtection:    bridge.Config.ContentProtection,
			BackdropType:         windows.Acrylic,
			WebviewBrowserPath:   bridge.Env.WebviewPath,
		},
		Mac: &mac.Options{
			TitleBar:             mac.TitleBarHiddenInset(),
			Appearance:           mac.DefaultAppearance,
			ContentProtection:    bridge.Config.ContentProtection,
			WebviewIsTransparent: true,
			WindowIsTranslucent:  true,
			About: &mac.AboutInfo{
				Title:   bridge.Env.AppName,
				Message: "© 2026 GUI.for.Cores",
				Icon:    icon,
			},
		},
		Linux: &linux.Options{
			Icon:                appIcon,
			WindowIsTranslucent: false,
			ProgramName:         bridge.Env.AppName,
			WebviewGpuPolicy:    linux.WebviewGpuPolicy(bridge.Config.WebviewGpuPolicy),
		},
		AssetServer: &assetserver.Options{
			Assets:     assets,
			Middleware: bridge.RollingRelease,
		},
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId: func() string {
				if bridge.Config.MultipleInstance {
					return time.Now().String()
				}
				// Scope the lock by the resolved data directory so instances
				// with different data directories can coexist. The app name
				// stays in the id and the path is hashed to keep it short.
				sum := sha256.Sum256([]byte(bridge.Env.DataDir))
				return bridge.Env.AppName + "-" + hex.EncodeToString(sum[:8])
			}(),
			OnSecondInstanceLaunch: func(data options.SecondInstanceData) {
				if cli.IsQuit(data.Args) {
					runtime.EventsEmit(app.Ctx, "onExitApp")
					return
				}
				runtime.Show(app.Ctx)
				runtime.EventsEmit(app.Ctx, "onLaunchApp", data.Args)
			},
		},
		OnStartup: func(ctx context.Context) {
			app.Ctx = ctx
			bridge.Startup(assets)
			theme.StartWatch(ctx)

			if cmd.Action == cli.ActionQuit {
				go func() {
					time.Sleep(50 * time.Millisecond)
					app.ExitApp()
				}()
				return
			}

			sigHandler.Store(signals.Setup(signals.Options{
				Context: func() context.Context { return app.Ctx },
				Exit:    app.ExitApp,
			}))

			runtime.InitializeNotifications(ctx)
			trayStart()
			isTrayStarted = true
		},
		OnDomReady: func(ctx context.Context) {
			if h := sigHandler.Load(); h != nil {
				h.Ready()
			}
		},
		OnShutdown: func(ctx context.Context) {
			if h := sigHandler.Load(); h != nil {
				h.Close()
			}
		},
		OnBeforeClose: func(ctx context.Context) (prevent bool) {
			if !bridge.Env.PreventExit {
				if isTrayStarted {
					trayEnd()
					runtime.CleanupNotifications(ctx)
				}
				return false
			}
			runtime.EventsEmit(ctx, "onBeforeExitApp")
			return true
		},
		Bind: []any{
			app,
		},
		LogLevel: logger.INFO,
		Logger:   appLogger,
		Debug: options.Debug{
			OpenInspectorOnStartup: true,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
