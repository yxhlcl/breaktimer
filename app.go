package main

import (
	"context"
	"fmt"
	"os"
	"sync"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App 是暴露给前端（JS）与托盘逻辑的应用主体。
type App struct {
	mu      sync.Mutex
	ctx     context.Context
	cfg     Config
	engine  *Engine
	tray    *Tray
	overlay *Overlay

	overlayShown bool
	quitting     bool
}

// AppInfo 是前端需要的环境信息。
type AppInfo struct {
	Version    string `json:"version"`
	ConfigPath string `json:"configPath"`
	AutoStart  bool   `json:"autoStart"`
}

func NewApp() *App { return &App{} }

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.cfg = loadConfig()

	// 以注册表实际状态为准，修正配置里的自启开关
	if enabled := isAutoStartEnabled(); enabled != a.cfg.AutoStart {
		if err := applyAutoStart(a.cfg.AutoStart); err != nil {
			a.cfg.AutoStart = enabled
		}
	}

	hooks := engineHooks{
		OnState:      a.onState,
		OnBreakStart: a.onBreakStart,
	}

	a.engine = NewEngine(a.cfg, hooks)
	a.overlay = NewOverlay(a.handleSkipBreak, func() { a.engine.ExtendBreak(300) })
	a.tray = NewTray(extractTrayIcon(), a.handleTrayCommand)
	a.engine.Start()

	if len(os.Args) > 1 && os.Args[1] == "--minimized" {
		runtime.WindowHide(ctx)
	}
}

// ---- 对外绑定方法（前端调用）----

func (a *App) GetState() State {
	if a.engine == nil {
		return State{}
	}
	return a.engine.Snapshot()
}

func (a *App) GetConfig() Config {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.cfg
}

func (a *App) GetInfo() AppInfo {
	a.mu.Lock()
	cfg := a.cfg
	a.mu.Unlock()
	return AppInfo{
		Version:    "1.0.0",
		ConfigPath: configPath(),
		AutoStart:  cfg.AutoStart,
	}
}

// SaveConfig 保存用户设置并立即生效。
func (a *App) SaveConfig(cfg Config) State {
	normalizeConfig(&cfg)

	a.mu.Lock()
	oldAuto := a.cfg.AutoStart
	a.mu.Unlock()

	if cfg.AutoStart != oldAuto || cfg.AutoStart != isAutoStartEnabled() {
		if err := applyAutoStart(cfg.AutoStart); err != nil {
			cfg.AutoStart = isAutoStartEnabled()
		}
	}
	_ = saveConfig(&cfg)

	a.mu.Lock()
	a.cfg = cfg
	a.mu.Unlock()

	return a.engine.ApplyConfig(cfg)
}

func (a *App) PauseToggle() State    { return a.engine.PauseToggle() }
func (a *App) StartBreakNow() State  { return a.engine.StartBreakNow() }
func (a *App) SkipBreak() State      { return a.engine.SkipBreak() }
func (a *App) ResetToday() State     { return a.engine.ResetToday() }
func (a *App) ExtendBreak(s int) State { return a.engine.ExtendBreak(s) }

func (a *App) HideToTray() {
	if a.ctx != nil {
		runtime.WindowHide(a.ctx)
	}
}

func (a *App) QuitApp() {
	a.quit()
}

// ---- 内部：状态与遮罩 ----

func (a *App) onState(st State) {
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "state", st)
	}
	a.mu.Lock()
	autoStart := a.cfg.AutoStart
	a.mu.Unlock()
	if a.tray != nil {
		a.tray.SetTooltip(tooltipText(st))
		a.tray.SetMenuInfo(menuInfo{
			StatusText: tooltipText(st),
			Paused:     st.Paused,
			IsBreak:    st.Phase == phaseBreak,
			AutoStart:  autoStart,
		})
	}
	a.syncOverlay(st)
}

func tooltipText(st State) string {
	clock := formatClock(st.Remaining)
	switch {
	case st.DndActive:
		return "免打扰中 " + st.DndText
	case st.Paused:
		return "已暂停 " + clock
	case st.Phase == phaseBreak:
		return "休息中 " + clock
	default:
		return "专注中 " + clock
	}
}

func formatClock(seconds int) string {
	if seconds < 0 {
		seconds = 0
	}
	return fmt.Sprintf("%02d:%02d", seconds/60, seconds%60)
}

// syncOverlay 根据当前状态决定是否展示全屏遮罩。
func (a *App) syncOverlay(st State) {
	if a.overlay == nil {
		return
	}
	a.mu.Lock()
	cfg := a.cfg
	a.mu.Unlock()

	want := st.Phase == phaseBreak && !st.Paused && !st.DndActive && cfg.OverlayEnabled
	clock := formatClock(st.Remaining)

	if want && !a.overlayShown {
		a.overlayShown = true
		a.overlay.Show("该休息了", clock, st.Tip, cfg.AllowSkip)
		return
	}
	if want {
		a.overlay.Update(clock, st.Tip)
		return
	}
	if a.overlayShown {
		a.overlayShown = false
		a.overlay.Hide()
	}
}

func (a *App) onBreakStart(st State) {
	a.mu.Lock()
	notify := a.cfg.NotifyEnabled
	a.mu.Unlock()
	if a.tray != nil && notify {
		a.tray.Notify("该休息了", fmt.Sprintf("已经专注 %d 分钟，起来活动一下，休息 %d 分钟。",
			st.FocusMinutes, st.BreakMinutes))
	}
}

func (a *App) handleSkipBreak() {
	a.engine.SkipBreak()
}

// ---- 内部：托盘命令 ----

func (a *App) handleTrayCommand(cmd int) {
	switch cmd {
	case cmdShow:
		a.showMainWindow()
	case cmdPauseToggle:
		a.engine.PauseToggle()
	case cmdStartBreak:
		a.engine.StartBreakNow()
	case cmdSkipBreak:
		a.engine.SkipBreak()
	case cmdAutoStart:
		a.toggleAutoStart()
	case cmdQuit:
		a.quit()
	}
}

func (a *App) toggleAutoStart() {
	a.mu.Lock()
	cfg := a.cfg
	cfg.AutoStart = !cfg.AutoStart
	a.mu.Unlock()

	if err := applyAutoStart(cfg.AutoStart); err != nil {
		cfg.AutoStart = isAutoStartEnabled()
	}
	_ = saveConfig(&cfg)
	a.mu.Lock()
	a.cfg = cfg
	a.mu.Unlock()
	a.engine.ApplyConfig(cfg)
}

func (a *App) showMainWindow() {
	if a.ctx == nil {
		return
	}
	runtime.WindowShow(a.ctx)
	runtime.WindowUnminimise(a.ctx)
}

func (a *App) quit() {
	a.mu.Lock()
	if a.quitting {
		a.mu.Unlock()
		return
	}
	a.quitting = true
	cfg := a.cfg
	a.mu.Unlock()

	_ = saveConfig(&cfg)
	saveStats(a.engine.SnapshotStats())
	if a.engine != nil {
		a.engine.Stop()
	}
	if a.tray != nil {
		a.tray.Quit()
	}
	if a.ctx != nil {
		runtime.Quit(a.ctx)
	}
}
