package main

import (
	"syscall"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
)

var (
	procRegisterClassExW  = user32.NewProc("RegisterClassExW")
	procCreateWindowExW   = user32.NewProc("CreateWindowExW")
	procDefWindowProcW    = user32.NewProc("DefWindowProcW")
	procDestroyWindow     = user32.NewProc("DestroyWindow")
	procGetMessageW       = user32.NewProc("GetMessageW")
	procTranslateMessage  = user32.NewProc("TranslateMessage")
	procDispatchMessageW  = user32.NewProc("DispatchMessageW")
	procPostMessageW      = user32.NewProc("PostMessageW")
	procPostQuitMessage   = user32.NewProc("PostQuitMessage")
	procSendMessageW      = user32.NewProc("SendMessageW")
	procShowWindow        = user32.NewProc("ShowWindow")
	procSetForegroundWin  = user32.NewProc("SetForegroundWindow")
	procGetForegroundWin  = user32.NewProc("GetForegroundWindow")
	procGetWindowThreadID = user32.NewProc("GetWindowThreadProcessId")
	procAttachThreadInput = user32.NewProc("AttachThreadInput")
	procGetCurrentThreadID = kernel32.NewProc("GetCurrentThreadId")
	procGetCursorPos      = user32.NewProc("GetCursorPos")
	procCreatePopupMenu   = user32.NewProc("CreatePopupMenu")
	procAppendMenuW       = user32.NewProc("AppendMenuW")
	procDestroyMenu       = user32.NewProc("DestroyMenu")
	procTrackPopupMenu    = user32.NewProc("TrackPopupMenu")
	procSetTimer          = user32.NewProc("SetTimer")
	procKillTimer         = user32.NewProc("KillTimer")
	procInvalidateRect    = user32.NewProc("InvalidateRect")
	procBeginPaint        = user32.NewProc("BeginPaint")
	procEndPaint          = user32.NewProc("EndPaint")
	procFillRect          = user32.NewProc("FillRect")
	procDrawTextW         = user32.NewProc("DrawTextW")
	procGetSystemMetrics  = user32.NewProc("GetSystemMetrics")
	procGetClientRect     = user32.NewProc("GetClientRect")
	procLoadImageW        = user32.NewProc("LoadImageW")
	procLoadIconW         = user32.NewProc("LoadIconW")
	procEnumDisplayMon    = user32.NewProc("EnumDisplayMonitors")
	procGetMonitorInfoW   = user32.NewProc("GetMonitorInfoW")
	procSetLayeredWinAttr = user32.NewProc("SetLayeredWindowAttributes")
	procFindWindowW       = user32.NewProc("FindWindowW")
	procSetBkMode         = gdi32.NewProc("SetBkMode")
	procSetTextColor      = gdi32.NewProc("SetTextColor")
	procCreateFontW       = gdi32.NewProc("CreateFontW")
	procCreateSolidBrush  = gdi32.NewProc("CreateSolidBrush")
	procSelectObject      = gdi32.NewProc("SelectObject")
	procDeleteObject      = gdi32.NewProc("DeleteObject")
	procShellNotifyIconW  = shell32.NewProc("Shell_NotifyIconW")
	procGetModuleHandleW  = kernel32.NewProc("GetModuleHandleW")
	procCreateMutexW      = kernel32.NewProc("CreateMutexW")
	procGetDpiForSystem   = user32.NewProc("GetDpiForSystem")
	procMoveWindow        = user32.NewProc("MoveWindow")
	procSetWindowRgn      = user32.NewProc("SetWindowRgn")
	procCreateRoundRectRgn = gdi32.NewProc("CreateRoundRectRgn")
)

// ---- 基础结构 ----

type point struct {
	X, Y int32
}

type rect struct {
	Left, Top, Right, Bottom int32
}

type msgStruct struct {
	HWnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
	Private uint32
}

type wndClassEx struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       uintptr
}

type paintStruct struct {
	Hdc         uintptr
	FErase      int32
	RcPaint     rect
	FRestore    int32
	FIncUpdate  int32
	RgbReserved [32]byte
}

type monitorInfo struct {
	CbSize    uint32
	RcMonitor rect
	RcWork    rect
	DwFlags   uint32
}

type guid struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

// notifyIconData 对应 NOTIFYICONDATAW（64 位下 976 字节）。
type notifyIconData struct {
	CbSize           uint32
	HWnd             uintptr
	UID              uint32
	UFlags           uint32
	UCallbackMessage uint32
	HIcon            uintptr
	SzTip            [128]uint16
	DwState          uint32
	DwStateMask      uint32
	SzInfo           [256]uint16
	UVersion         uint32
	SzInfoTitle      [64]uint16
	DwInfoFlags      uint32
	GuidItem         guid
	HBalloonIcon     uintptr
}

const (
	nimAdd    = 0
	nimModify = 1
	nimDelete = 2

	nifMessage = 0x1
	nifIcon    = 0x2
	nifTip     = 0x4
	nifInfo    = 0x10

	niifInfo  = 0x1
	niifWarn  = 0x2
	niifError = 0x3

	wmApp           = 0x8000
	wmTrayCallback  = wmApp + 1
	wmTrayQuit      = wmApp + 2
	wmOverlayShow   = wmApp + 11
	wmOverlayHide   = wmApp + 12
	wmOverlayUpdate = wmApp + 13

	wmLButtonUp       = 0x0202
	wmLButtonDblClk   = 0x0203
	wmRButtonUp       = 0x0205
	wmContextMenu     = 0x007B
	wmTimer           = 0x0113
	wmPaint           = 0x000F
	wmClose           = 0x0010
	wmDestroy         = 0x0002
	wmCommand         = 0x0111
	wmSetFont         = 0x0030
	wmNull            = 0x0000
	wmMouseActivate   = 0x0021

	wsPopup   = 0x80000000
	wsChild   = 0x40000000
	wsVisible = 0x10000000

	wsExTopmost    = 0x00000008
	wsExToolWindow = 0x00000080
	wsExLayered    = 0x00080000

	lwaAlpha = 0x2

	lfwDefaults = 0x00000040
	lfwLoadFrom = 0x00000010
	imageIcon   = 1

	smXVirtualScreen  = 76
	smYVirtualScreen  = 77
	smCxVirtualScreen = 78
	smCyVirtualScreen = 79

	swShow    = 5
	swHide    = 0
	swRestore = 9
	swShowNoActivate = 4

	monitorDefaultToPrimary = 1

	idcArrow = 32512

	mfString    = 0x00000000
	mfSeparator = 0x00000800
	mfGrayed    = 0x00000001
	mfChecked   = 0x00000008

	tpmLeftAlign   = 0x0000
	tpmBottomAlign = 0x0020
	tpmRightButton = 0x0002
	tpmReturnCmd   = 0x0100

	dtLeft       = 0x0000
	dtTop        = 0x0000
	dtCenter     = 0x0001
	dtVCenter    = 0x0004
	dtSingleLine = 0x0020
	dtWordBreak  = 0x0010
	dtNoPrefix   = 0x0800

	fwNormal = 400
	fwBold   = 700

	bkTransparent = 1
)

// utf16Ptr 便于把 Go 字符串转为 Win32 需要的宽字符指针。
func utf16Ptr(s string) *uint16 {
	p, err := syscall.UTF16PtrFromString(s)
	if err != nil {
		empty, _ := syscall.UTF16PtrFromString("")
		return empty
	}
	return p
}

func copyUTF16(dst []uint16, s string) {
	src, err := syscall.UTF16FromString(s)
	if err != nil {
		src = []uint16{0}
	}
	n := len(src)
	if n > len(dst) {
		n = len(dst)
	}
	copy(dst[:n], src[:n])
	// 保证以 0 结尾
	if n > 0 {
		dst[n-1] = 0
	}
}

func getModuleHandle() uintptr {
	h, _, _ := procGetModuleHandleW.Call(0)
	return h
}

// displayWorkRects 返回所有显示器的工作区矩形（已排除任务栏），用于右下角卡片定位。
func displayWorkRects() []rect {
	var out []rect
	cb := syscall.NewCallback(func(hMonitor, hdc, lprc uintptr, data uintptr) uintptr {
		mi := monitorInfo{CbSize: uint32(unsafe.Sizeof(monitorInfo{}))}
		if ok, _, _ := procGetMonitorInfoW.Call(hMonitor, uintptr(unsafe.Pointer(&mi))); ok != 0 {
			out = append(out, mi.RcWork)
			return 1
		}
		if lprc != 0 {
			out = append(out, *(*rect)(unsafe.Pointer(lprc)))
		}
		return 1
	})
	procEnumDisplayMon.Call(0, 0, cb, 0)
	if len(out) == 0 {
		out = append(out, rect{
			Right:  getSystemMetric(smCxVirtualScreen),
			Bottom: getSystemMetric(smCyVirtualScreen),
		})
	}
	return out
}

func getSystemMetric(idx int) int32 {
	r, _, _ := procGetSystemMetrics.Call(uintptr(idx))
	return int32(r)
}

func getCursorPos() (int32, int32) {
	var p point
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&p)))
	return p.X, p.Y
}

func showWindow(hwnd uintptr, cmd int) {
	procShowWindow.Call(hwnd, uintptr(cmd))
}

func setForegroundWindow(hwnd uintptr) {
	procSetForegroundWin.Call(hwnd)
}

// forceForeground 在前台锁定策略下强制把 hwnd 设为前台窗口。
// 托盘菜单必须在有输入焦点的窗口上弹出，否则点击菜单项会被系统吞掉。
func forceForeground(hwnd uintptr) {
	fg, _, _ := procGetForegroundWin.Call()
	fgThread, _, _ := procGetWindowThreadID.Call(fg, 0)
	curThread, _, _ := procGetCurrentThreadID.Call()
	if fgThread != 0 && fgThread != curThread {
		procAttachThreadInput.Call(curThread, fgThread, 1)
		procSetForegroundWin.Call(hwnd)
		procAttachThreadInput.Call(curThread, fgThread, 0)
		return
	}
	procSetForegroundWin.Call(hwnd)
}

func invalidate(hwnd uintptr) {
	procInvalidateRect.Call(hwnd, 0, 0)
}

func sendMessage(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	r, _, _ := procSendMessageW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}

func postMessage(hwnd uintptr, msg uint32, wParam, lParam uintptr) {
	procPostMessageW.Call(hwnd, uintptr(msg), wParam, lParam)
}

func createFont(height int32, weight int32, face string) uintptr {
	h, _, _ := procCreateFontW.Call(
		uintptr(height), 0, 0, 0,
		uintptr(weight),
		0, 0, 0,
		1, // DEFAULT_CHARSET
		0, 0, 5, // CLEARTYPE_QUALITY
		0,
		uintptr(unsafe.Pointer(utf16Ptr(face))),
	)
	return h
}

func drawText(hdc uintptr, text string, area *rect, format uint32) {
	if text == "" {
		return
	}
	p, err := syscall.UTF16FromString(text)
	if err != nil || len(p) == 0 {
		return
	}
	procDrawTextW.Call(hdc, uintptr(unsafe.Pointer(&p[0])), uintptr(len(p)-1), uintptr(unsafe.Pointer(area)), uintptr(format))
}

func color(r, g, b uint32) uintptr {
	return uintptr(r | (g << 8) | (b << 16))
}

// dpiScale 返回系统 DPI 缩放比例（96 DPI 为 1.0）。
func dpiScale() float64 {
	if err := procGetDpiForSystem.Find(); err != nil {
		return 1
	}
	r, _, _ := procGetDpiForSystem.Call()
	dpi := int32(r)
	if dpi <= 0 {
		return 1
	}
	return float64(dpi) / 96.0
}
