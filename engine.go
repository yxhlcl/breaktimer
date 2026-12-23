package main

import (
	"sync"
	"time"
)

const (
	phaseFocus = "focus"
	phaseBreak = "break"
)

// State 是推送给前端与托盘的一帧运行时状态。
type State struct {
	Phase          string `json:"phase"`  // focus / break
	Paused         bool   `json:"paused"` // 是否被手动暂停
	DndActive      bool   `json:"dndActive"`
	DndText        string `json:"dndText"`
	Remaining      int    `json:"remaining"` // 当前阶段剩余秒数
	Total          int    `json:"total"`     // 当前阶段总秒数
	Pomodoros      int    `json:"pomodoros"`
	WorkSeconds    int    `json:"workSeconds"`
	BreakSeconds   int    `json:"breakSeconds"`
	FocusMinutes   int    `json:"focusMinutes"`
	BreakMinutes   int    `json:"breakMinutes"`
	Tip            string `json:"tip"`
	OverlayVisible bool   `json:"overlayVisible"`
}

type engineHooks struct {
	OnState      func(State)
	OnBreakStart func(State)
	OnBreakEnd   func(State)
}

// Engine 是番茄钟状态机：专注 N 分钟 -> 休息 M 分钟 -> 循环。
type Engine struct {
	mu             sync.Mutex
	cfg            Config
	phase          string
	remaining      int
	total          int
	paused         bool
	dnd            bool
	overlayVisible bool
	tip            string
	tipCursor      int
	today          DayStats
	hooks          engineHooks
	stopCh         chan struct{}
	lastSavedAt    int64
}

func NewEngine(cfg Config, hooks engineHooks) *Engine {
	today := loadStats()
	e := &Engine{
		cfg:       cfg,
		phase:     phaseFocus,
		remaining: cfg.FocusMinutes * 60,
		total:     cfg.FocusMinutes * 60,
		today:     today,
		hooks:     hooks,
		lastSavedAt: time.Now().Unix(),
	}
	e.tip = e.pickTip()
	e.dnd = cfg.DndEnabled && inDndWindow(cfg.DndStart, cfg.DndEnd, time.Now())
	return e
}

func (e *Engine) Start() {
	e.stopCh = make(chan struct{})
	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-e.stopCh:
				return
			case <-ticker.C:
				e.tick()
			}
		}
	}()
}

func (e *Engine) Stop() {
	if e.stopCh != nil {
		close(e.stopCh)
		e.stopCh = nil
	}
}

func (e *Engine) tick() {
	e.mu.Lock()

	now := time.Now()
	rolled := false
	if e.today.Date != todayKey(now) {
		e.today = DayStats{Date: todayKey(now)}
		rolled = true
	}

	dndNow := e.cfg.DndEnabled && inDndWindow(e.cfg.DndStart, e.cfg.DndEnd, now)
	dndChanged := dndNow != e.dnd
	e.dnd = dndNow

	var breakStart, breakEnd bool

	if dndChanged && e.phase == phaseBreak {
		// 进入免打扰时收起遮罩，离开时恢复（计时在免打扰期间冻结）
		if dndNow && e.overlayVisible {
			e.overlayVisible = false
			breakEnd = true
		} else if !dndNow && !e.overlayVisible && !e.paused {
			e.overlayVisible = true
			breakStart = true
		}
	}

	if !e.paused && !dndNow {
		if e.remaining > 0 {
			e.remaining--
		}
		if e.phase == phaseFocus {
			e.today.WorkSeconds++
		} else {
			e.today.BreakSeconds++
		}
		if e.remaining <= 0 {
			if e.phase == phaseFocus {
				e.phase = phaseBreak
				e.remaining = e.cfg.BreakMinutes * 60
				e.total = e.remaining
				e.today.Pomodoros++
				e.overlayVisible = e.cfg.OverlayEnabled
				e.tip = e.pickTip()
				breakStart = true
			} else {
				e.phase = phaseFocus
				e.remaining = e.cfg.FocusMinutes * 60
				e.total = e.remaining
				e.overlayVisible = false
				breakEnd = true
			}
		}
	}

	st := e.snapshotLocked()
	today := e.today
	needSave := rolled || breakStart || breakEnd
	e.mu.Unlock()

	if breakStart && e.hooks.OnBreakStart != nil {
		e.hooks.OnBreakStart(st)
	}
	if breakEnd && e.hooks.OnBreakEnd != nil {
		e.hooks.OnBreakEnd(st)
	}
	if e.hooks.OnState != nil {
		e.hooks.OnState(st)
	}

	if needSave || now.Unix()-e.lastSavedAt >= 15 {
		e.lastSavedAt = now.Unix()
		saveStats(today)
	}
}

func (e *Engine) snapshotLocked() State {
	return State{
		Phase:          e.phase,
		Paused:         e.paused,
		DndActive:      e.dnd,
		DndText:        e.cfg.DndStart + " - " + e.cfg.DndEnd,
		Remaining:      e.remaining,
		Total:          e.total,
		Pomodoros:      e.today.Pomodoros,
		WorkSeconds:    e.today.WorkSeconds,
		BreakSeconds:   e.today.BreakSeconds,
		FocusMinutes:   e.cfg.FocusMinutes,
		BreakMinutes:   e.cfg.BreakMinutes,
		Tip:            e.tip,
		OverlayVisible: e.overlayVisible,
	}
}

func (e *Engine) Snapshot() State {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.snapshotLocked()
}

func (e *Engine) Config() Config {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.cfg
}

func (e *Engine) pickTip() string {
	tips := e.cfg.Tips
	if len(tips) == 0 || !e.cfg.TipsEnabled {
		return ""
	}
	e.tipCursor++
	if e.tipCursor >= len(tips) {
		e.tipCursor = 0
	}
	return tips[e.tipCursor]
}

// PauseToggle 暂停/继续计时。
func (e *Engine) PauseToggle() State {
	e.mu.Lock()
	e.paused = !e.paused
	st := e.snapshotLocked()
	today := e.today
	e.mu.Unlock()
	saveStats(today)
	e.emitState(st)
	return st
}

// StartBreakNow 立即进入休息阶段。
func (e *Engine) StartBreakNow() State {
	e.mu.Lock()
	already := e.phase == phaseBreak
	e.phase = phaseBreak
	e.remaining = e.cfg.BreakMinutes * 60
	e.total = e.remaining
	e.paused = false
	e.overlayVisible = e.cfg.OverlayEnabled
	if !already {
		e.tip = e.pickTip()
	}
	st := e.snapshotLocked()
	e.mu.Unlock()

	if e.hooks.OnBreakStart != nil {
		e.hooks.OnBreakStart(st)
	}
	e.emitState(st)
	return st
}

// SkipBreak 提前结束休息，回到专注阶段。
func (e *Engine) SkipBreak() State {
	e.mu.Lock()
	if e.phase != phaseBreak {
		st := e.snapshotLocked()
		e.mu.Unlock()
		return st
	}
	e.phase = phaseFocus
	e.remaining = e.cfg.FocusMinutes * 60
	e.total = e.remaining
	e.overlayVisible = false
	st := e.snapshotLocked()
	e.mu.Unlock()

	if e.hooks.OnBreakEnd != nil {
		e.hooks.OnBreakEnd(st)
	}
	e.emitState(st)
	return st
}

// ExtendBreak 延长当前休息时间。
func (e *Engine) ExtendBreak(seconds int) State {
	e.mu.Lock()
	if e.phase == phaseBreak {
		e.remaining += seconds
		e.total += seconds
	}
	st := e.snapshotLocked()
	e.mu.Unlock()
	e.emitState(st)
	return st
}

// ApplyConfig 应用新配置；当前阶段按新时长重新开始。
func (e *Engine) ApplyConfig(cfg Config) State {
	e.mu.Lock()
	oldFocus, oldBreak := e.cfg.FocusMinutes, e.cfg.BreakMinutes
	oldTipsOn := e.cfg.TipsEnabled
	e.cfg = cfg
	if cfg.FocusMinutes != oldFocus || cfg.BreakMinutes != oldBreak {
		if e.phase == phaseFocus {
			e.remaining = cfg.FocusMinutes * 60
			e.total = e.remaining
		} else {
			e.remaining = cfg.BreakMinutes * 60
			e.total = e.remaining
		}
	}
	if !cfg.OverlayEnabled {
		e.overlayVisible = false
	} else if e.phase == phaseBreak {
		e.overlayVisible = true
	}
	if cfg.TipsEnabled && !oldTipsOn {
		e.tip = e.pickTip()
	}
	st := e.snapshotLocked()
	today := e.today
	e.mu.Unlock()

	saveStats(today)
	e.emitState(st)
	return st
}

// SnapshotStats 返回今日统计快照，用于退出前落盘。
func (e *Engine) SnapshotStats() DayStats {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.today
}

// ResetToday 清空今日统计。
func (e *Engine) ResetToday() State {
	e.mu.Lock()
	e.today = DayStats{Date: todayKey(time.Now())}
	st := e.snapshotLocked()
	today := e.today
	e.mu.Unlock()
	saveStats(today)
	e.emitState(st)
	return st
}

func (e *Engine) emitState(st State) {
	if e.hooks.OnState != nil {
		e.hooks.OnState(st)
	}
}
