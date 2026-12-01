package main

import (
	"embed"
	"log"
	"time"

	"wcj-go-video/app"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wyzzgzhdcxy/wcj-go-common/utils"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/windows/icon.ico
var appIcon []byte

func main() {
	utils.InitLog(true)

	a := app.NewApp(assets)
	log.Printf("%s", "log init finish! "+time.Now().Format("2006-01-02 15:04:05.000"))

	// 初始化配置数据库（sqlite）
	log.Printf("开始初始化配置数据库...")
	if err := a.InitSettingsDb(); err != nil {
		log.Printf("初始化配置数据库失败: %v", err)
	}
	log.Printf("配置数据库初始化完成")

	// 默认窗口尺寸
	defaultWidth := 1200
	defaultHeight := 800

	// 优先从 SQLite 加载窗口状态，否则使用默认尺寸
	ws := a.GetWindowState()
	width := ws.Width
	height := ws.Height
	if width == 0 || height == 0 {
		width = defaultWidth
		height = defaultHeight
	}

	// 共用 WebView2 用户数据目录（UDF）：和自研的其它 Wails 程序指向同一个
	// 目录，各程序共用同一个浏览器进程，登录态也能互通。
	udfPath, udfErr := EnsureSharedUserDataDir()
	if udfErr != nil {
		log.Printf("[ERROR] %v", udfErr)
	}

	wailsApp := application.New(application.Options{
		Name: "视频工具箱",
		Icon: appIcon,
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Services: []application.Service{
			application.NewService(a),
		},
		Windows: application.WindowsOptions{
			// 共用 UDF：%APPDATA%\MySuiteSharedWebView
			WebviewUserDataPath: udfPath,
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
		OnShutdown: func() {
			_ = a.ServiceShutdown()
		},
	})

	// 窗口尺寸不要超过主屏可用区域（拿不到屏幕信息时按保存值处理）
	if screen := wailsApp.Screen.GetPrimary(); screen != nil {
		maxWidth := screen.Size.Width - 100
		maxHeight := screen.Size.Height - 100
		if width > maxWidth {
			width = maxWidth
		}
		if height > maxHeight {
			height = maxHeight
		}
	}

	winOptions := application.WebviewWindowOptions{
		Name:             "main",
		Title:            "视频工具箱",
		Width:            width,
		Height:           height,
		InitialPosition:  application.WindowCentered,
		BackgroundColour: application.NewRGB(255, 255, 255),
		EnableFileDrop:   true,
		URL:              "/",
	}
	if ws.X > 0 || ws.Y > 0 {
		winOptions.InitialPosition = application.WindowXY
		winOptions.X = ws.X
		winOptions.Y = ws.Y
	}
	mainWindow := wailsApp.Window.NewWithOptions(winOptions)

	// 文件拖放：把系统拖入的文件路径转发给前端（前端监听 files:dropped）
	mainWindow.OnWindowEvent(events.Common.WindowFilesDropped, func(e *application.WindowEvent) {
		files := e.Context().DroppedFiles()
		if len(files) > 0 {
			wailsApp.Event.Emit("files:dropped", files)
		}
	})

	if err := wailsApp.Run(); err != nil {
		println("Error:", err.Error())
	}
	log.Printf("%s", "main start finish! "+time.Now().Format("2006-01-02 15:04:05.000"))
}
