package main

import (
	"runtime"

	"github.com/imdake/travisher/internal/i18n"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// applyMenu 按当前界面语言重建原生菜单。
// 启动前调用只会记下菜单；应用进入运行态后才能真正挂到菜单栏。
func (s *AppService) applyMenu() {
	app := application.Get()
	if app == nil {
		return
	}
	app.Menu.Set(s.buildMenu(app))
}

// buildMenu 按当前语言组装菜单。关于在 macOS 应用菜单里，其他系统放在帮助菜单。
func (s *AppService) buildMenu(app *application.App) *application.Menu {
	text := i18n.Menu(s.currentLocale())
	menu := app.NewMenu()

	if runtime.GOOS == "darwin" {
		appMenu := menu.AddSubmenu("Travisher")
		// 关于和应用内对话框对接，避免系统关于框只有名称和一句说明。
		appMenu.Add(text.About).OnClick(func(*application.Context) { app.Event.Emit("menu-about", true) })
		appMenu.AddSeparator()
		appMenu.Add(text.Settings).SetAccelerator("CmdOrCtrl+,").OnClick(func(*application.Context) {
			app.Event.Emit("menu-page", "settings")
		})
		appMenu.AddSeparator()
		appMenu.AddRole(application.ServicesMenu)
		if item := appMenu.FindByRole(application.ServicesMenu); item != nil {
			item.SetLabel(text.Services)
		}
		appMenu.AddSeparator()
		appMenu.Add(text.Hide).SetAccelerator("CmdOrCtrl+h").SetRole(application.Hide)
		appMenu.Add(text.HideOthers).SetAccelerator("CmdOrCtrl+OptionOrAlt+h").SetRole(application.HideOthers)
		appMenu.Add(text.ShowAll).SetRole(application.UnHide)
		appMenu.AddSeparator()
		appMenu.Add(text.Quit).SetAccelerator("CmdOrCtrl+q").OnClick(func(*application.Context) { closeMainWindow() })
	}

	fileMenu := menu.AddSubmenu(text.File)
	fileMenu.Add(text.Open).SetAccelerator("CmdOrCtrl+o").OnClick(func(*application.Context) {
		app.Event.Emit("menu-open", true)
	})
	fileMenu.AddSeparator()
	fileMenu.Add(text.Close).SetAccelerator("CmdOrCtrl+w").OnClick(func(*application.Context) {
		closeMainWindow()
	})
	if runtime.GOOS != "darwin" {
		fileMenu.AddSeparator()
		fileMenu.Add(text.Settings).SetAccelerator("CmdOrCtrl+,").OnClick(func(*application.Context) {
			app.Event.Emit("menu-page", "settings")
		})
		fileMenu.Add(text.Quit).SetAccelerator("CmdOrCtrl+q").OnClick(func(*application.Context) { closeMainWindow() })
	}

	editMenu := menu.AddSubmenu(text.Edit)
	editMenu.Add(text.Undo).SetAccelerator("CmdOrCtrl+z").SetRole(application.Undo)
	editMenu.Add(text.Redo).SetAccelerator("CmdOrCtrl+Shift+z").SetRole(application.Redo)
	editMenu.AddSeparator()
	editMenu.Add(text.Cut).SetAccelerator("CmdOrCtrl+x").SetRole(application.Cut)
	editMenu.Add(text.Copy).SetAccelerator("CmdOrCtrl+c").SetRole(application.Copy)
	editMenu.Add(text.Paste).SetAccelerator("CmdOrCtrl+v").SetRole(application.Paste)
	if runtime.GOOS == "darwin" {
		editMenu.Add(text.PasteMatch).SetAccelerator("CmdOrCtrl+OptionOrAlt+Shift+v").SetRole(application.PasteAndMatchStyle)
		editMenu.Add(text.Delete).SetRole(application.Delete)
	}
	editMenu.Add(text.All).SetAccelerator("CmdOrCtrl+a").SetRole(application.SelectAll)

	viewMenu := menu.AddSubmenu(text.View)
	viewMenu.Add(text.Home).OnClick(func(*application.Context) { app.Event.Emit("menu-page", "home") })
	viewMenu.Add(text.Queue).OnClick(func(*application.Context) { app.Event.Emit("menu-page", "queue") })
	viewMenu.AddSeparator()
	for _, item := range []struct{ id, label string }{
		{"transcode", text.Transcode}, {"compress", text.Compress}, {"trim", text.Trim}, {"merge", text.Merge},
		{"audio", text.Audio}, {"subtitle", text.Subtitle}, {"image", text.Image}, {"picture", text.Picture},
	} {
		id := item.id
		viewMenu.Add(item.label).OnClick(func(*application.Context) { app.Event.Emit("menu-page", id) })
	}
	viewMenu.AddSeparator()
	for _, item := range []struct{ id, label string }{
		{"info", text.Info}, {"advanced", text.Advanced}, {"filters", text.Filters}, {"import", text.Import}, {"record", text.Record},
	} {
		id := item.id
		viewMenu.Add(item.label).OnClick(func(*application.Context) { app.Event.Emit("menu-page", id) })
	}
	viewMenu.AddSeparator()
	viewMenu.Add(text.ActualSize).SetAccelerator("CmdOrCtrl+0").SetRole(application.ResetZoom).OnClick(func(*application.Context) {
		if win := app.Window.Current(); win != nil {
			win.ZoomReset()
		}
	})
	viewMenu.Add(text.ZoomIn).SetAccelerator("CmdOrCtrl+plus").SetRole(application.ZoomIn).OnClick(func(*application.Context) {
		if win := app.Window.Current(); win != nil {
			win.ZoomIn()
		}
	})
	viewMenu.Add(text.ZoomOut).SetAccelerator("CmdOrCtrl+-").SetRole(application.ZoomOut).OnClick(func(*application.Context) {
		if win := app.Window.Current(); win != nil {
			win.ZoomOut()
		}
	})
	// macOS 只在名为 View 的菜单末尾自动加入全屏幕；其他语言需要自己补上。
	if runtime.GOOS != "darwin" || text.View != "View" {
		viewMenu.AddSeparator()
		fullscreen := viewMenu.Add(text.Fullscreen).OnClick(func(*application.Context) {
			if win := app.Window.Current(); win != nil {
				win.ToggleFullscreen()
			}
		})
		if runtime.GOOS == "darwin" {
			fullscreen.SetAccelerator("Ctrl+Command+F")
		} else {
			fullscreen.SetAccelerator("F11")
		}
	}

	windowMenu := menu.AddSubmenu(text.Window)
	windowMenu.Add(text.Minimize).SetAccelerator("CmdOrCtrl+m").SetRole(application.Minimise).OnClick(func(*application.Context) {
		if win := app.Window.Current(); win != nil {
			win.Minimise()
		}
	})
	windowMenu.Add(text.Zoom).SetRole(application.Zoom).OnClick(func(*application.Context) {
		if win := app.Window.Current(); win != nil {
			win.Zoom()
		}
	})
	if runtime.GOOS == "darwin" {
		windowMenu.AddSeparator()
		windowMenu.Add(text.Front).SetRole(application.Front)
	}

	helpMenu := menu.AddSubmenu(text.Help)
	helpMenu.Add(text.Usage).OnClick(func(*application.Context) { app.Event.Emit("menu-usage", true) })
	if runtime.GOOS != "darwin" {
		helpMenu.AddSeparator()
		helpMenu.Add(text.About).OnClick(func(*application.Context) { app.Event.Emit("menu-about", true) })
	}
	return menu
}

// closeMainWindow 关闭当前窗口，让 WindowClosing 有机会询问仍在运行的任务。
func closeMainWindow() {
	app := application.Get()
	if app == nil {
		return
	}
	if win := app.Window.Current(); win != nil {
		win.Close()
		return
	}
	app.Quit()
}
