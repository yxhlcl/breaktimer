package main

import (
	"encoding/json"
	"os"
	"time"
)

// DayStats 记录当天的专注/休息累计数据。
type DayStats struct {
	Date         string `json:"date"`
	Pomodoros    int    `json:"pomodoros"`
	WorkSeconds  int    `json:"workSeconds"`
	BreakSeconds int    `json:"breakSeconds"`
}

func todayKey(t time.Time) string { return t.Format("2006-01-02") }

// loadStats 读取统计文件，若日期不是今天则返回空统计。
func loadStats() DayStats {
	st := DayStats{Date: todayKey(time.Now())}
	b, err := os.ReadFile(statsPath())
	if err != nil {
		return st
	}
	var saved DayStats
	if err := json.Unmarshal(b, &saved); err != nil {
		return st
	}
	if saved.Date != st.Date {
		return st
	}
	return saved
}

func saveStats(st DayStats) {
	b, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(statsPath(), b, 0o644)
}
