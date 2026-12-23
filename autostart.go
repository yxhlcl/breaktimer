package main

import (
	"fmt"
	"os"
	"strings"

	"golang.org/x/sys/windows/registry"
)

const runKeyPath = `Software\Microsoft\Windows\CurrentVersion\Run`
const runValueName = "BreakTimer"

func currentExePath() string {
	p, err := os.Executable()
	if err != nil {
		return ""
	}
	return p
}

// applyAutoStart 通过 HKCU\...\Run 实现/取消开机自动启动。
func applyAutoStart(enabled bool) error {
	key, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.SET_VALUE|registry.QUERY_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()

	if enabled {
		exe := currentExePath()
		if exe == "" {
			return fmt.Errorf("无法获取程序路径")
		}
		return key.SetStringValue(runValueName, fmt.Sprintf(`"%s" --minimized`, exe))
	}
	if err := key.DeleteValue(runValueName); err != nil && err != registry.ErrNotExist {
		return err
	}
	return nil
}

// isAutoStartEnabled 查询注册表中当前是否已启用自启，且指向当前程序路径。
func isAutoStartEnabled() bool {
	key, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer key.Close()
	val, _, err := key.GetStringValue(runValueName)
	if err != nil || val == "" {
		return false
	}
	exe := currentExePath()
	return exe != "" && strings.Contains(val, exe)
}
