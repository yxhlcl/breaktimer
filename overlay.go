package main

import (
	"runtime"
	"sync"
	"syscall"
	"unsafe"
)

const (
	btnIDSkip   = 1
	btnIDExtend = 2

	// 卡片设计尺寸（96 DPI 下的像素），实际按系统 DPI 缩放
	cardWidth  = 420
	cardHeight = 232
)

// overlayWindow 对应一个显示器上的右下角提示卡片。
type overlayWindow struct {
	hwnd      uintptr
	btnSkip   uintptr
	btnExtend uintptr
}

// Overlay 在每台显示器的工作区右下角显示休息提示卡片。
type Overlay struct {
	mu        sync.Mutex
	windows   []*overlayWindow
	title     string
	countdown string
	tip       string
	allowSkip bool
	ready     chan struct{}
	onSkip    func()
	onExtend  func()
}

var (
	overlayGlobal *Overlay
	overlayWinMap sync.Map // hwnd -> *overlayWindow
)

// NewOverlay 为每个显示器创建一张卡片窗口（初始不可见），并启动窗口线程。
func NewOverlay(onSkip, onExtend func()) *Overlay {
	o := &Overlay{
		title:     "该休息了",
		countdown: "00:00",
		ready:     make(chan struct{}),
		onSkip:    onSkip,
		onExtend:  onExtend,
	}
	overlayGlobal = o
	go o.messageLoop()
	<-o.ready
	return o
}

func (o *Overlay) messageLoop() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	hInst := getModuleHandle()
	className := utf16Ptr("BreakTimerOverlayWindow")
	title := utf16Ptr("BreakTimerOverlay")

	wc := wndClassEx{
		CbSize:        uint32(unsafe.Sizeof(wndClassEx{})),
		LpfnWndProc:   syscall.NewCallback(overlayWndProc),
		HInstance:     hInst,
		LpszClassName: className,
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	scale := dpiScale()
	w := int32(float64(cardWidth) * scale)
	h := int32(float64(cardHeight) * scale)
	margin := int32(24 * scale)
	radius := int32(14 * scale)

	for _, work := range displayWorkRects() {
		x := work.Right - w - margin
		y := work.Bottom - h - margin
		if x < work.Left {
			x = work.Left
		}
		if y < work.Top {
			y = work.Top
		}
		hwnd, _, _ := procCreateWindowExW.Call(
			wsExTopmost|wsExLayered|wsExToolWindow,
			uintptr(unsafe.Pointer(className)),
			uintptr(unsafe.Pointer(title)),
			wsPopup,
			uintptr(x), uintptr(y), uintptr(w), uintptr(h),
			0, 0, hInst, 0,
		)
		if hwnd == 0 {
			continue
		}
		procSetLayeredWinAttr.Call(hwnd, 0, 246, lwaAlpha)

		// 圆角卡片外观
		region, _, _ := procCreateRoundRectRgn.Call(
			0, 0, uintptr(w+1), uintptr(h+1),
			uintptr(radius*2), uintptr(radius*2))
		if region != 0 {
			procSetWindowRgn.Call(hwnd, region, 1)
		}

		win := &overlayWindow{hwnd: hwnd}
		overlayWinMap.Store(hwnd, win)

		o.mu.Lock()
		o.windows = append(o.windows, win)
		o.mu.Unlock()
	}

	close(o.ready)

	if len(o.windows) == 0 {
		// 没有可用显示器时保持空实现，程序其余功能不受影响
		return
	}

	var m msgStruct
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}

func (o *Overlay) hwnds() []uintptr {
	o.mu.Lock()
	defer o.mu.Unlock()
	out := make([]uintptr, 0, len(o.windows))
	for _, w := range o.windows {
		out = append(out, w.hwnd)
	}
	return out
}

// Show 在所有显示器的右下角显示提示卡片。
func (o *Overlay) Show(title, countdown, tip string, allowSkip bool) {
	o.mu.Lock()
	o.title = title
	o.countdown = countdown
	o.tip = tip
	o.allowSkip = allowSkip
	o.mu.Unlock()

	for _, hwnd := range o.hwnds() {
		postMessage(hwnd, wmOverlayShow, 0, 0)
	}
}

// Update 刷新卡片上的倒计时与贴士。
func (o *Overlay) Update(countdown, tip string) {
	o.mu.Lock()
	changed := o.countdown != countdown || o.tip != tip
	o.countdown = countdown
	o.tip = tip
	o.mu.Unlock()
	if !changed {
		return
	}
	for _, hwnd := range o.hwnds() {
		postMessage(hwnd, wmOverlayUpdate, 0, 0)
	}
}

// Hide 隐藏所有提示卡片。
func (o *Overlay) Hide() {
	for _, hwnd := range o.hwnds() {
		postMessage(hwnd, wmOverlayHide, 0, 0)
	}
}

// ensureButtons 按卡片客户区布局创建/摆放「延长 5 分钟」「跳过休息」按钮。
func (o *Overlay) ensureButtons(hwnd uintptr) {
	val, ok := overlayWinMap.Load(hwnd)
	if !ok {
		return
	}
	win := val.(*overlayWindow)

	var client rect
	procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&client)))
	if client.Right <= 0 || client.Bottom <= 0 {
		return
	}

	o.mu.Lock()
	allowSkip := o.allowSkip
	o.mu.Unlock()

	scale := dpiScale()
	pad := int32(20 * scale)
	gap := int32(12 * scale)
	btnH := int32(44 * scale)
	btnY := client.Bottom - pad - btnH
	availW := client.Right - 2*pad
	if availW <= 0 {
		return
	}

	hInst := getModuleHandle()
	font := createFont(-int32(15*scale), fwNormal, "Microsoft YaHei UI")

	if win.btnExtend == 0 {
		h, _, _ := procCreateWindowExW.Call(0,
			uintptr(unsafe.Pointer(utf16Ptr("BUTTON"))),
			uintptr(unsafe.Pointer(utf16Ptr("延长 5 分钟"))),
			wsChild|wsVisible,
			uintptr(pad), uintptr(btnY), uintptr(availW), uintptr(btnH),
			hwnd, btnIDExtend, hInst, 0)
		if h != 0 {
			sendMessage(h, wmSetFont, font, 1)
			win.btnExtend = h
		}
	}
	if win.btnSkip == 0 {
		h, _, _ := procCreateWindowExW.Call(0,
			uintptr(unsafe.Pointer(utf16Ptr("BUTTON"))),
			uintptr(unsafe.Pointer(utf16Ptr("跳过休息"))),
			wsChild|wsVisible,
			uintptr(pad), uintptr(btnY), uintptr(availW), uintptr(btnH),
			hwnd, btnIDSkip, hInst, 0)
		if h != 0 {
			sendMessage(h, wmSetFont, font, 1)
			win.btnSkip = h
		}
	}

	// 允许跳过时两个按钮各占一半；否则「延长」独占整行
	if allowSkip {
		btnW := (availW - gap) / 2
		procMoveWindow.Call(win.btnExtend, uintptr(pad), uintptr(btnY), uintptr(btnW), uintptr(btnH), 1)
		procMoveWindow.Call(win.btnSkip, uintptr(pad+btnW+gap), uintptr(btnY), uintptr(btnW), uintptr(btnH), 1)
		showWindow(win.btnSkip, swShow)
	} else {
		procMoveWindow.Call(win.btnExtend, uintptr(pad), uintptr(btnY), uintptr(availW), uintptr(btnH), 1)
		showWindow(win.btnSkip, swHide)
	}
}

func (o *Overlay) paint(hwnd uintptr) {
	var ps paintStruct
	hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	if hdc == 0 {
		return
	}
	defer procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))

	var client rect
	procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&client)))

	brush, _, _ := procCreateSolidBrush.Call(color(18, 20, 26))
	procFillRect.Call(hdc, uintptr(unsafe.Pointer(&client)), brush)
	procDeleteObject.Call(brush)

	procSetBkMode.Call(hdc, bkTransparent)

	o.mu.Lock()
	title, countdown, tip := o.title, o.countdown, o.tip
	o.mu.Unlock()

	scale := dpiScale()
	pad := int32(20 * scale)
	contentW := client.Right - 2*pad

	// 标题
	titleFont := createFont(-int32(15*scale), fwNormal, "Microsoft YaHei UI")
	old, _, _ := procSelectObject.Call(hdc, titleFont)
	procSetTextColor.Call(hdc, color(150, 162, 180))
	area := rect{Left: pad, Top: pad - int32(4*scale), Right: client.Right - pad, Bottom: pad + int32(24*scale)}
	drawText(hdc, title, &area, dtLeft|dtVCenter|dtSingleLine|dtNoPrefix)
	procSelectObject.Call(hdc, old)
	procDeleteObject.Call(titleFont)

	// 大号倒计时
	bigFont := createFont(-int32(46*scale), fwBold, "Microsoft YaHei UI")
	old, _, _ = procSelectObject.Call(hdc, bigFont)
	procSetTextColor.Call(hdc, color(236, 241, 248))
	area = rect{
		Left:   pad,
		Top:    pad + int32(24*scale),
		Right:  client.Right - pad,
		Bottom: pad + int32(88*scale),
	}
	drawText(hdc, countdown, &area, dtLeft|dtVCenter|dtSingleLine|dtNoPrefix)
	procSelectObject.Call(hdc, old)
	procDeleteObject.Call(bigFont)

	// 健康贴士（最多两行）
	if tip != "" {
		tipFont := createFont(-int32(13*scale), fwNormal, "Microsoft YaHei UI")
		old, _, _ = procSelectObject.Call(hdc, tipFont)
		procSetTextColor.Call(hdc, color(96, 196, 170))
		area = rect{
			Left:   pad,
			Top:    pad + int32(88*scale),
			Right:  pad + contentW,
			Bottom: client.Bottom - pad - int32(44*scale) - int32(12*scale),
		}
		drawText(hdc, tip, &area, dtLeft|dtTop|dtWordBreak|dtNoPrefix)
		procSelectObject.Call(hdc, old)
		procDeleteObject.Call(tipFont)
	}
}

func overlayWndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	switch uint32(msg) {
	case wmOverlayShow:
		o := overlayGlobal
		if o == nil {
			return 0
		}
		o.ensureButtons(hwnd)
		// 不抢焦点，避免打断正在进行的输入
		showWindow(hwnd, swShowNoActivate)
		invalidate(hwnd)
		return 0
	case wmOverlayHide:
		showWindow(hwnd, swHide)
		return 0
	case wmOverlayUpdate:
		invalidate(hwnd)
		return 0
	case wmPaint:
		if overlayGlobal != nil {
			overlayGlobal.paint(hwnd)
		}
		return 0
	case wmCommand:
		id := int(wParam & 0xffff)
		o := overlayGlobal
		if o != nil {
			switch id {
			case btnIDSkip:
				if o.onSkip != nil {
					go o.onSkip()
				}
			case btnIDExtend:
				if o.onExtend != nil {
					go o.onExtend()
				}
			}
		}
		return 0
	case wmClose:
		// 休息期间不允许关闭提示卡片
		return 0
	case 0x0014: // WM_ERASEBKGND
		return 1
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, msg, wParam, lParam)
	return r
}
