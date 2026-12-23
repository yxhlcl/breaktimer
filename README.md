# 休息提醒（BreakTimer）

给长时间使用电脑的程序员用的番茄钟式休息提醒工具，Windows 桌面程序（Go + Wails v2）。
![alt text](image1.png)
![alt text](image2.png)
## 功能

- 番茄钟循环：专注 N 分钟 → 强制休息 M 分钟 → 循环，时长可配置
- 到点提醒：在每台显示器的右下角弹出提示卡片（倒计时、健康贴士、延长/跳过按钮）+ Windows 系统通知
- 常驻托盘：图标悬浮显示剩余时间，双击打开看板，右键菜单可暂停 / 立即休息 / 跳过休息 / 开关自启 / 退出
- 免打扰时段：在该时间段内冻结计时、不弹遮罩
- 今日统计：番茄数、专注时长、休息时长
- 开机自动启动：写入 `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`，启动时最小化到托盘

## 使用

运行 `build\bin\BreakTimer.exe`。关闭窗口不会退出程序，会继续在托盘运行。

配置文件（自动生成）：`%APPDATA%\BreakTimer\config.toml`
统计数据：`%APPDATA%\BreakTimer\stats.json`

## 开发

- 前端为纯静态页面，位于 `frontend/dist`（无需 npm 构建）
- Go 源码：`main.go` / `app.go`（业务绑定）、`engine.go`（番茄钟状态机）、`config.go`（TOML 配置）、
  `tray.go`（Win32 托盘）、`overlay.go`（全屏遮罩）、`autostart.go`（开机自启）
- 图标生成：`go run ./tools/genicon`

```bash
wails dev            # 开发调试
wails build          # 构建 build\bin\BreakTimer.exe
```
