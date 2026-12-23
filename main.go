package main

import (
	"embed"
	"syscall"
	"unsafe"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

const windowTitle = "休息提醒"

// acquireSingleInstance 用命名互斥量保证只运行一个实例；重复启动时唤起已有窗口。
func acquireSingleInstance() bool {
	name := utf16Ptr(`Global\BreakTimerAppInstance`)
	if errno, ok := callCreateMutex(name); ok && errno == 183 { // ERROR_ALREADY_EXISTS
		hwnd, _, _ := procFindWindowW.Call(0, uintptr(unsafe.Pointer(utf16Ptr(windowTitle))))
		if hwnd != 0 {
			showWindow(hwnd, swRestore)
			setForegroundWindow(hwnd)
		}
		return false
	}
	return true
}

func callCreateMutex(name *uint16) (syscall.Errno, bool) {
	_, _, err := procCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(name)))
	if err == nil {
		return 0, false
	}
	if errno, ok := err.(syscall.Errno); ok {
		return errno, true
	}
	return 0, false
}

func main() {
	if !acquireSingleInstance() {
		return
	}

	app := NewApp()

	err := wails.Run(&options.App{
		Title:             windowTitle,
		Width:             900,
		Height:            800,
		MinWidth:          820,
		MinHeight:         680,
		HideWindowOnClose: true,
		BackgroundColour:  &options.RGBA{R: 14, G: 16, B: 21, A: 255},
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		OnStartup: app.startup,
		Bind: []interface{}{
			app,
		},
	})
	if err != nil {
		println("Error:", err.Error())
	}
}
