package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
)

// Config 是用户可配置项，持久化在 %APPDATA%\BreakTimer\config.toml。
type Config struct {
	// 专注与休息时长（分钟）
	FocusMinutes int `toml:"focus_minutes" json:"focusMinutes"`
	BreakMinutes int `toml:"break_minutes" json:"breakMinutes"`

	// 休息时是否弹出全屏遮罩 / 是否发送 Windows 通知
	OverlayEnabled bool `toml:"overlay_enabled" json:"overlayEnabled"`
	NotifyEnabled  bool `toml:"notify_enabled" json:"notifyEnabled"`

	// 是否允许手动跳过休息
	AllowSkip bool `toml:"allow_skip" json:"allowSkip"`

	// 休息遮罩上是否展示健康贴士
	TipsEnabled bool `toml:"tips_enabled" json:"tipsEnabled"`

	// 开机自动启动
	AutoStart bool `toml:"autostart" json:"autoStart"`

	// 免打扰时段（该时段内冻结计时、不提醒）
	DndEnabled bool   `toml:"dnd_enabled" json:"dndEnabled"`
	DndStart   string `toml:"dnd_start" json:"dndStart"`
	DndEnd     string `toml:"dnd_end" json:"dndEnd"`

	// 健康贴士文案
	Tips []string `toml:"tips" json:"tips"`
}

var defaultTips = []string{
	"站起来走几步，活动一下腰背和颈椎",
	"望向 6 米外的地方 20 秒，让眼睛放松",
	"喝几口水，补充水分",
	"做几次深呼吸，让大脑短暂放空",
	"手腕画圈、手指张开再握紧，缓解鼠标手",
	"耸肩、绕肩各 10 次，放松肩颈",
	"闭眼 30 秒，让睫状肌休息",
	"站立拉伸小腿，促进下肢血液循环",
}

func defaultConfig() Config {
	return Config{
		FocusMinutes:   45,
		BreakMinutes:   5,
		OverlayEnabled: true,
		NotifyEnabled:  true,
		AllowSkip:      true,
		TipsEnabled:    true,
		AutoStart:      true,
		DndEnabled:     false,
		DndStart:       "12:00",
		DndEnd:         "13:30",
		Tips:           append([]string(nil), defaultTips...),
	}
}

// dataDir 返回配置与统计数据目录，例如 C:\Users\xxx\AppData\Roaming\BreakTimer。
func dataDir() string {
	base, err := os.UserConfigDir()
	if err != nil || base == "" {
		base = "."
	}
	dir := filepath.Join(base, "BreakTimer")
	_ = os.MkdirAll(dir, 0o755)
	return dir
}

func configPath() string { return filepath.Join(dataDir(), "config.toml") }
func statsPath() string  { return filepath.Join(dataDir(), "stats.json") }
func iconPath() string   { return filepath.Join(dataDir(), "icon.ico") }

// loadConfig 读取配置；文件不存在时写入默认配置。
func loadConfig() Config {
	cfg := defaultConfig()
	if _, err := os.Stat(configPath()); err != nil {
		normalizeConfig(&cfg)
		_ = saveConfig(&cfg)
		return cfg
	}
	if _, err := toml.DecodeFile(configPath(), &cfg); err != nil {
		normalizeConfig(&cfg)
		return cfg
	}
	normalizeConfig(&cfg)
	return cfg
}

// normalizeConfig 兜底修正非法值，避免用户手改配置后程序异常。
func normalizeConfig(cfg *Config) {
	if cfg.FocusMinutes < 1 || cfg.FocusMinutes > 240 {
		cfg.FocusMinutes = 45
	}
	if cfg.BreakMinutes < 1 || cfg.BreakMinutes > 120 {
		cfg.BreakMinutes = 5
	}
	if _, err := parseClock(cfg.DndStart); err != nil {
		cfg.DndStart = "12:00"
	}
	if _, err := parseClock(cfg.DndEnd); err != nil {
		cfg.DndEnd = "13:30"
	}
	if len(cfg.Tips) == 0 {
		cfg.Tips = append([]string(nil), defaultTips...)
	}
}

func saveConfig(cfg *Config) error {
	normalizeConfig(cfg)
	f, err := os.Create(configPath() + ".tmp")
	if err != nil {
		return err
	}
	enc := toml.NewEncoder(f)
	enc.Indent = ""
	if err := enc.Encode(cfg); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(configPath()+".tmp", configPath())
}

// parseClock 将 "HH:MM" 解析为当天第几分钟。
func parseClock(s string) (int, error) {
	parts := strings.Split(strings.TrimSpace(s), ":")
	if len(parts) != 2 {
		return 0, fmt.Errorf("时间格式应为 HH:MM")
	}
	h, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
	m, err2 := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err1 != nil || err2 != nil || h < 0 || h > 23 || m < 0 || m > 59 {
		return 0, fmt.Errorf("时间格式应为 HH:MM")
	}
	return h*60 + m, nil
}

// inDndWindow 判断 now 是否落在免打扰时段内（支持跨零点）。
func inDndWindow(start, end string, now time.Time) bool {
	s, err1 := parseClock(start)
	e, err2 := parseClock(end)
	if err1 != nil || err2 != nil || s == e {
		return false
	}
	cur := now.Hour()*60 + now.Minute()
	if s < e {
		return cur >= s && cur < e
	}
	// 跨零点，例如 23:00 - 08:00
	return cur >= s || cur < e
}
