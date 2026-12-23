package main

import (
	_ "embed"
	"os"
)

//go:embed build/windows/icon.ico
var trayIconData []byte

// extractTrayIcon 将内嵌图标释放到数据目录，供托盘 LoadImage 使用。
func extractTrayIcon() string {
	path := iconPath()
	if len(trayIconData) == 0 {
		return ""
	}
	if _, err := os.Stat(path); err == nil {
		return path
	}
	if err := os.WriteFile(path, trayIconData, 0o644); err != nil {
		return ""
	}
	return path
}
