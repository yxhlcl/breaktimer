package main

import (
	"os"
	"runtime"
	"sync"
	"syscall"
	"unsafe"
)

const (
	cmdShow = iota + 1
	cmdPauseToggle
	cmdStartBreak
	cmdSkipBreak
	cmdAutoStart
	cmdQuit
)

// menuInfo 是托盘右键菜单需要展示的动态信息。
type menuInfo struct {
	StatusText string
	Paused     bool
	IsBreak    bool
	AutoStart  bool
}

// Tray 是常驻系统托盘的图标，负责倒计时提示、右键菜单与 Windows 通知。
type Tray struct {
	mu        sync.Mutex
	hwnd      uintptr
	hicon     uintptr
	uid       uint32
	tooltip   string
	info      menuInfo
	ready     chan struct{}
	onCommand func(int)
}

var trayGlobal *Tray

// NewTray 创建托盘图标并启动消息循环，返回时图标已就绪。
func NewTray(iconFile string, onCommand func(int)) *Tray {
	t := &Tray{
		uid:       1,
		tooltip:   "休息提醒",
		ready:     make(chan struct{}),
		onCommand: onCommand,
	}
	trayGlobal = t
	go t.messageLoop(iconFile)
	<-t.ready
	return t
}

func (t *Tray) messageLoop(iconFile string) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	hInst := getModuleHandle()
	className := utf16Ptr("BreakTimerTrayWindow")
	title := utf16Ptr("BreakTimerTray")

	wc := wndClassEx{
		CbSize:        uint32(unsafe.Sizeof(wndClassEx{})),
		LpfnWndProc:   syscall.NewCallback(trayWndProc),
		HInstance:     hInst,
		LpszClassName: className,
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	// 屏幕外 1x1 的可见窗口：隐藏窗口无法成为前台窗口，
	// 会导致右键菜单弹出后没有输入焦点、点击无效。
	offScreen := int32(-32000)
	hwnd, _, _ := procCreateWindowExW.Call(
		wsExToolWindow,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(title)),
		wsPopup|wsVisible,
		uintptr(offScreen), uintptr(offScreen), 1, 1,
		0, 0, hInst, 0,
	)
	if hwnd == 0 {
		close(t.ready)
		return
	}

	t.mu.Lock()
	t.hwnd = hwnd
	t.hicon = loadTrayIcon(iconFile)
	t.mu.Unlock()

	t.addIcon()
	close(t.ready)

	var m msgStruct
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}

	t.deleteIcon()
}

func loadTrayIcon(path string) uintptr {
	if path != "" {
		if _, err := os.Stat(path); err == nil {
			h, _, _ := procLoadImageW.Call(0,
				uintptr(unsafe.Pointer(utf16Ptr(path))),
				imageIcon, 0, 0, lfwLoadFrom|lfwDefaults)
			if h != 0 {
				return h
			}
		}
	}
	h, _, _ := procLoadIconW.Call(0, idcArrow)
	return h
}

func (t *Tray) addIcon() {
	t.mu.Lock()
	hwnd, hicon := t.hwnd, t.hicon
	t.mu.Unlock()

	n := notifyIconData{
		CbSize:           uint32(unsafe.Sizeof(notifyIconData{})),
		HWnd:             hwnd,
		UID:              t.uid,
		UFlags:           nifMessage | nifIcon | nifTip,
		UCallbackMessage: wmTrayCallback,
		HIcon:            hicon,
	}
	copyUTF16(n.SzTip[:], t.tooltip)
	procShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(&n)))
}

func (t *Tray) deleteIcon() {
	t.mu.Lock()
	hwnd := t.hwnd
	t.mu.Unlock()
	n := notifyIconData{
		CbSize: uint32(unsafe.Sizeof(notifyIconData{})),
		HWnd:   hwnd,
		UID:    t.uid,
	}
	procShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(&n)))
}

// SetTooltip 更新托盘悬浮提示（例如 "工作中 12:34"）。
func (t *Tray) SetTooltip(text string) {
	t.mu.Lock()
	if t.hwnd == 0 || t.tooltip == text {
		t.mu.Unlock()
		return
	}
	t.tooltip = text
	hwnd, hicon := t.hwnd, t.hicon
	t.mu.Unlock()

	n := notifyIconData{
		CbSize: uint32(unsafe.Sizeof(notifyIconData{})),
		HWnd:   hwnd,
		UID:    t.uid,
		UFlags: nifTip,
		HIcon:  hicon,
	}
	copyUTF16(n.SzTip[:], text)
	procShellNotifyIconW.Call(nimModify, uintptr(unsafe.Pointer(&n)))
}

// Notify 通过托盘气泡发送 Windows 系统通知。
func (t *Tray) Notify(title, body string) {
	t.mu.Lock()
	hwnd, hicon := t.hwnd, t.hicon
	t.mu.Unlock()
	if hwnd == 0 {
		return
	}
	n := notifyIconData{
		CbSize: uint32(unsafe.Sizeof(notifyIconData{})),
		HWnd:   hwnd,
		UID:    t.uid,
		UFlags: nifInfo,
		HIcon:  hicon,
	}
	copyUTF16(n.SzInfoTitle[:], title)
	copyUTF16(n.SzInfo[:], body)
	n.DwInfoFlags = niifInfo
	n.UVersion = 10
	procShellNotifyIconW.Call(nimModify, uintptr(unsafe.Pointer(&n)))
}

// SetMenuInfo 提供给右键菜单展示的状态。
func (t *Tray) SetMenuInfo(info menuInfo) {
	t.mu.Lock()
	t.info = info
	t.mu.Unlock()
}

// Quit 结束托盘消息循环并移除图标。
func (t *Tray) Quit() {
	t.mu.Lock()
	hwnd := t.hwnd
	t.mu.Unlock()
	if hwnd != 0 {
		postMessage(hwnd, wmTrayQuit, 0, 0)
	}
}

func (t *Tray) showMenu() {
	t.mu.Lock()
	info := t.info
	hwnd := t.hwnd
	t.mu.Unlock()
	if hwnd == 0 {
		return
	}

	menu, _, _ := procCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer procDestroyMenu.Call(menu)

	appendItem := func(flags uintptr, id int, text string) {
		procAppendMenuW.Call(menu, flags, uintptr(id), uintptr(unsafe.Pointer(utf16Ptr(text))))
	}

	appendItem(mfString|mfGrayed, 0, info.StatusText)
	appendItem(mfSeparator, 0, "")
	appendItem(mfString, cmdShow, "打开看板")
	if info.Paused {
		appendItem(mfString, cmdPauseToggle, "继续计时")
	} else {
		appendItem(mfString, cmdPauseToggle, "暂停计时")
	}
	if info.IsBreak {
		appendItem(mfString, cmdSkipBreak, "跳过本次休息")
	} else {
		appendItem(mfString, cmdStartBreak, "立即休息")
	}
	appendItem(mfSeparator, 0, "")
	autoFlags := uintptr(mfString)
	if info.AutoStart {
		autoFlags |= mfChecked
	}
	appendItem(autoFlags, cmdAutoStart, "开机自动启动")
	appendItem(mfSeparator, 0, "")
	appendItem(mfString, cmdQuit, "退出")

	x, y := getCursorPos()
	forceForeground(hwnd)
	// TPM_RETURNCMD：由返回值拿到选中的命令 ID（否则不会有人处理 WM_COMMAND）
	ret, _, _ := procTrackPopupMenu.Call(menu,
		tpmRightButton|tpmLeftAlign|tpmBottomAlign|tpmReturnCmd,
		uintptr(x), uintptr(y), 0, hwnd, 0)
	postMessage(hwnd, wmNull, 0, 0)

	if id := int(ret); id != 0 {
		t.dispatch(id)
	}
}

// dispatch 在独立协程里执行菜单命令，避免阻塞托盘消息循环。
func (t *Tray) dispatch(cmd int) {
	if t.onCommand != nil {
		go t.onCommand(cmd)
	}
}

func trayWndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	switch uint32(msg) {
	case wmTrayCallback:
		t := trayGlobal
		if t == nil {
			return 0
		}
		switch uint32(lParam) {
		case wmRButtonUp, wmContextMenu:
			t.showMenu()
		case wmLButtonDblClk:
			t.dispatch(cmdShow)
		}
		return 0
	case wmCommand:
		// 兜底通道：某些情况下菜单会以 WM_COMMAND 形式回报命令
		if t := trayGlobal; t != nil {
			if id := int(wParam & 0xffff); id != 0 {
				t.dispatch(id)
			}
		}
		return 0
	case wmTrayQuit:
		procPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, msg, wParam, lParam)
	return r
}
