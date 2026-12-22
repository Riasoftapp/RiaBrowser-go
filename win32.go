//go:build windows

package main

import (
	"fmt"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")
	ole32    = windows.NewLazySystemDLL("ole32.dll")

	procRegisterClassExW              = user32.NewProc("RegisterClassExW")
	procCreateWindowExW               = user32.NewProc("CreateWindowExW")
	procDefWindowProcW                = user32.NewProc("DefWindowProcW")
	procDestroyWindow                 = user32.NewProc("DestroyWindow")
	procShowWindow                    = user32.NewProc("ShowWindow")
	procUpdateWindow                  = user32.NewProc("UpdateWindow")
	procGetMessageW                   = user32.NewProc("GetMessageW")
	procTranslateMessage              = user32.NewProc("TranslateMessage")
	procDispatchMessageW              = user32.NewProc("DispatchMessageW")
	procPostQuitMessage               = user32.NewProc("PostQuitMessage")
	procPostMessageW                  = user32.NewProc("PostMessageW")
	procGetClientRect                 = user32.NewProc("GetClientRect")
	procGetWindowRect                 = user32.NewProc("GetWindowRect")
	procSetWindowPos                  = user32.NewProc("SetWindowPos")
	procSetWindowTextW                = user32.NewProc("SetWindowTextW")
	procGetWindowLongPtrW             = user32.NewProc("GetWindowLongPtrW")
	procSetWindowLongPtrW             = user32.NewProc("SetWindowLongPtrW")
	procIsZoomed                      = user32.NewProc("IsZoomed")
	procIsIconic                      = user32.NewProc("IsIconic")
	procLoadCursorW                   = user32.NewProc("LoadCursorW")
	procLoadIconW                     = user32.NewProc("LoadIconW")
	procLoadImageW                    = user32.NewProc("LoadImageW")
	procCreateMenu                    = user32.NewProc("CreateMenu")
	procCreatePopupMenu               = user32.NewProc("CreatePopupMenu")
	procAppendMenuW                   = user32.NewProc("AppendMenuW")
	procSetMenu                       = user32.NewProc("SetMenu")
	procDestroyMenu                   = user32.NewProc("DestroyMenu")
	procDrawMenuBar                   = user32.NewProc("DrawMenuBar")
	procTrackPopupMenu                = user32.NewProc("TrackPopupMenu")
	procGetCursorPos                  = user32.NewProc("GetCursorPos")
	procSetForegroundWindow           = user32.NewProc("SetForegroundWindow")
	procMessageBoxW                   = user32.NewProc("MessageBoxW")
	procMonitorFromWindow             = user32.NewProc("MonitorFromWindow")
	procGetMonitorInfoW               = user32.NewProc("GetMonitorInfoW")
	procGetKeyState                   = user32.NewProc("GetKeyState")
	procSetProcessDpiAwarenessContext = user32.NewProc("SetProcessDpiAwarenessContext")
	procGetSystemMetrics              = user32.NewProc("GetSystemMetrics")
	procGetModuleHandleW              = kernel32.NewProc("GetModuleHandleW")
	procShellExecuteW                 = shell32.NewProc("ShellExecuteW")
	procCoInitializeEx                = ole32.NewProc("CoInitializeEx")
	procCoUninitialize                = ole32.NewProc("CoUninitialize")
	procCoTaskMemFree                 = ole32.NewProc("CoTaskMemFree")
)

const (
	CS_HREDRAW = 0x0002
	CS_VREDRAW = 0x0001

	WS_OVERLAPPEDWINDOW = 0x00CF0000
	WS_CLIPCHILDREN     = 0x02000000
	WS_POPUP            = 0x80000000
	WS_VISIBLE          = 0x10000000

	CW_USEDEFAULT = ^uintptr(0x7FFFFFFF) // int32(-2147483648)

	SW_SHOW        = 5
	SW_SHOWMAXIMIZ = 3

	WM_DESTROY     = 0x0002
	WM_MOVE        = 0x0003
	WM_SIZE        = 0x0005
	WM_CLOSE       = 0x0010
	WM_GETMINMAX   = 0x0024
	WM_KEYDOWN     = 0x0100
	WM_SYSKEYDOWN  = 0x0104
	WM_COMMAND     = 0x0111
	WM_APP_DISPATCH = 0x8000 + 1

	GWL_STYLE_NEG = ^uintptr(15) // -16

	SWP_NOZORDER     = 0x0004
	SWP_FRAMECHANGED = 0x0020
	SWP_NOOWNERZ     = 0x0200

	HWND_TOP = 0

	MF_STRING    = 0x00000000
	MF_SEPARATOR = 0x00000800
	MF_POPUP     = 0x00000010
	MF_CHECKED   = 0x00000008
	MF_GRAYED    = 0x00000001

	TPM_LEFTALIGN   = 0x0000
	TPM_TOPALIGN    = 0x0000
	TPM_RETURNCMD   = 0x0100
	TPM_RIGHTBUTTON = 0x0002

	IDC_ARROW       = 32512
	IDI_APPLICATION = 32512
	IMAGE_ICON      = 1
	LR_DEFAULTCOLOR = 0x00000000
	SM_CXICON       = 11
	SM_CYICON       = 12
	SM_CXSMICON     = 49
	SM_CYSMICON     = 50
	COLOR_WINDOW    = 5

	MB_OK        = 0x00000000
	MB_ICONERROR = 0x00000010

	MONITOR_DEFAULTTONEAREST = 2

	SM_CXVIRTUALSCREEN = 78
	SM_CYVIRTUALSCREEN = 79
	SM_XVIRTUALSCREEN  = 76
	SM_YVIRTUALSCREEN  = 77

	VK_CONTROL = 0x11
	VK_F5      = 0x74
	VK_F11     = 0x7A
	VK_L       = 0x4C
	VK_T       = 0x54
	VK_W       = 0x57

	COINIT_APARTMENTTHREADED = 0x2

	// Menu command IDs
	cmdFileNewTab     = 1001
	cmdFileCloseTab   = 1002
	cmdFileExit       = 1003
	cmdViewFullscreen = 1011
	cmdViewAddressBar = 1012
	cmdViewNavBar     = 1013
	cmdToolsSettings  = 1021
	cmdToolsClearCache = 1022
	cmdToolsOpenIni   = 1023
	cmdHelpAbout      = 1031
	cmdHelpCheckUpdate = 1032
	cmdStarBase       = 2000
	cmdPopupCloseTab  = 3001
)

type wndClassExW struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       uintptr
}

type winRect struct {
	Left   int32
	Top    int32
	Right  int32
	Bottom int32
}

type winPoint struct {
	X int32
	Y int32
}

type winMsg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      winPoint
}

type minMaxInfo struct {
	ptReserved     winPoint
	ptMaxSize      winPoint
	ptMaxPosition  winPoint
	ptMinTrackSize winPoint
	ptMaxTrackSize winPoint
}

type monitorInfo struct {
	cbSize    uint32
	rcMonitor winRect
	rcWork    winRect
	dwFlags   uint32
}

func enableDPIAwareness() {
	if procSetProcessDpiAwarenessContext.Find() == nil {
		// DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 = (DPI_AWARENESS_CONTEXT)-4
		ctx := ^uintptr(3)
		procSetProcessDpiAwarenessContext.Call(ctx)
	}
}

func coInitializeSTA() {
	procCoInitializeEx.Call(0, COINIT_APARTMENTTHREADED)
}

func coUninitialize() {
	procCoUninitialize.Call()
}

func getModuleHandle() uintptr {
	h, _, _ := procGetModuleHandleW.Call(0)
	return h
}

func loadEmbeddedIcon(hInst uintptr, cxMetric, cyMetric uintptr) uintptr {
	cx, _, _ := procGetSystemMetrics.Call(cxMetric)
	cy, _, _ := procGetSystemMetrics.Call(cyMetric)
	// Try standard resource IDs (wails3/winres uses 1; fallback to 3).
	for _, resID := range []uintptr{1, 3} {
		h, _, _ := procLoadImageW.Call(hInst, resID, IMAGE_ICON, cx, cy, LR_DEFAULTCOLOR)
		if h != 0 {
			return h
		}
	}
	if h, _, _ := procLoadIconW.Call(hInst, 1); h != 0 {
		return h
	}
	h, _, _ := procLoadIconW.Call(0, IDI_APPLICATION)
	return h
}

func registerWindowClass(className string, wndProc uintptr) error {
	cname, err := windows.UTF16PtrFromString(className)
	if err != nil {
		return err
	}
	hInst := getModuleHandle()
	hCursor, _, _ := procLoadCursorW.Call(0, IDC_ARROW)
	hIcon := loadEmbeddedIcon(hInst, SM_CXICON, SM_CYICON)
	hIconSm := loadEmbeddedIcon(hInst, SM_CXSMICON, SM_CYSMICON)

	wc := wndClassExW{
		cbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		style:         CS_HREDRAW | CS_VREDRAW,
		lpfnWndProc:   wndProc,
		hInstance:     hInst,
		hIcon:         hIcon,
		hCursor:       hCursor,
		hbrBackground: COLOR_WINDOW + 1,
		lpszClassName: cname,
		hIconSm:       hIconSm,
	}
	atom, _, callErr := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	if atom == 0 {
		return fmt.Errorf("RegisterClassExW failed: %w", callErr)
	}
	return nil
}

func createMainWindow(className, title string, x, y, w, h int) (uintptr, error) {
	cname, err := windows.UTF16PtrFromString(className)
	if err != nil {
		return 0, err
	}
	wtitle, err := windows.UTF16PtrFromString(title)
	if err != nil {
		return 0, err
	}

	ux, uy := uintptr(x), uintptr(y)
	if !isPositionOnScreen(x, y, w, h) {
		ux = CW_USEDEFAULT
		uy = CW_USEDEFAULT
	}

	hwnd, _, callErr := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(cname)),
		uintptr(unsafe.Pointer(wtitle)),
		WS_OVERLAPPEDWINDOW|WS_CLIPCHILDREN,
		ux, uy, uintptr(w), uintptr(h),
		0, 0, getModuleHandle(), 0,
	)
	if hwnd == 0 {
		return 0, fmt.Errorf("CreateWindowExW failed: %w", callErr)
	}
	return hwnd, nil
}

func isPositionOnScreen(x, y, w, h int) bool {
	if x < 0 && y < 0 {
		return false
	}
	vx, _, _ := procGetSystemMetrics.Call(SM_XVIRTUALSCREEN)
	vy, _, _ := procGetSystemMetrics.Call(SM_YVIRTUALSCREEN)
	vw, _, _ := procGetSystemMetrics.Call(SM_CXVIRTUALSCREEN)
	vh, _, _ := procGetSystemMetrics.Call(SM_CYVIRTUALSCREEN)

	left := int(int32(vx))
	top := int(int32(vy))
	right := left + int(int32(vw))
	bottom := top + int(int32(vh))

	return x+w > left+60 && x < right-60 && y+40 > top && y < bottom-60
}

func getClientRect(hwnd uintptr) winRect {
	var r winRect
	procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	return r
}

func getWindowRect(hwnd uintptr) winRect {
	var r winRect
	procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	return r
}

func isWindowMaximized(hwnd uintptr) bool {
	r, _, _ := procIsZoomed.Call(hwnd)
	return r != 0
}

func isWindowMinimized(hwnd uintptr) bool {
	r, _, _ := procIsIconic.Call(hwnd)
	return r != 0
}

func setWindowTitle(hwnd uintptr, title string) {
	if ptr, err := windows.UTF16PtrFromString(title); err == nil {
		procSetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(ptr)))
	}
}

func isCtrlPressed() bool {
	r, _, _ := procGetKeyState.Call(VK_CONTROL)
	return (uint16(r) & 0x8000) != 0
}

func showErrorMessageBox(title, message string) {
	tPtr, _ := windows.UTF16PtrFromString(title)
	mPtr, _ := windows.UTF16PtrFromString(message)
	procMessageBoxW.Call(0, uintptr(unsafe.Pointer(mPtr)), uintptr(unsafe.Pointer(tPtr)), MB_OK|MB_ICONERROR)
}

func shellExecute(verb, target, params string) error {
	vPtr, err := windows.UTF16PtrFromString(verb)
	if err != nil {
		return err
	}
	tPtr, err := windows.UTF16PtrFromString(target)
	if err != nil {
		return err
	}
	var pPtr *uint16
	if params != "" {
		pPtr, err = windows.UTF16PtrFromString(params)
		if err != nil {
			return err
		}
	}
	r, _, _ := procShellExecuteW.Call(
		0,
		uintptr(unsafe.Pointer(vPtr)),
		uintptr(unsafe.Pointer(tPtr)),
		uintptr(unsafe.Pointer(pPtr)),
		0,
		SW_SHOW,
	)
	if r <= 32 {
		return fmt.Errorf("ShellExecuteW returned code %d", r)
	}
	return nil
}

func appendMenuItem(menu uintptr, flags uintptr, id uintptr, label string) {
	ptr, _ := windows.UTF16PtrFromString(label)
	procAppendMenuW.Call(menu, flags, id, uintptr(unsafe.Pointer(ptr)))
}

func appendMenuSeparator(menu uintptr) {
	procAppendMenuW.Call(menu, MF_SEPARATOR, 0, 0)
}

// buildClassicMenuBar creates the native Windows Menu Bar with localized labels and starred sites.
func buildClassicMenuBar(lm *LangManager, cfg AppConfig, isFullscreen bool) uintptr {
	mainMenu, _, _ := procCreateMenu.Call()

	// File menu
	fileMenu, _, _ := procCreatePopupMenu.Call()
	appendMenuItem(fileMenu, MF_STRING, cmdFileNewTab, lm.T("MenuNewTab"))
	appendMenuItem(fileMenu, MF_STRING, cmdFileCloseTab, lm.T("MenuCloseTab"))
	appendMenuSeparator(fileMenu)
	appendMenuItem(fileMenu, MF_STRING, cmdFileExit, lm.T("MenuExit"))
	appendMenuItem(mainMenu, MF_POPUP, fileMenu, lm.T("MenuFile"))

	// View menu
	viewMenu, _, _ := procCreatePopupMenu.Call()
	fsFlags := uintptr(MF_STRING)
	if isFullscreen {
		fsFlags |= MF_CHECKED
	}
	addrFlags := uintptr(MF_STRING)
	if cfg.ShowAddressBar {
		addrFlags |= MF_CHECKED
	}
	navFlags := uintptr(MF_STRING)
	if cfg.ShowNavigationBar {
		navFlags |= MF_CHECKED
	}
	appendMenuItem(viewMenu, fsFlags, cmdViewFullscreen, lm.T("MenuFullscreen"))
	appendMenuSeparator(viewMenu)
	appendMenuItem(viewMenu, addrFlags, cmdViewAddressBar, lm.T("MenuAddressBar"))
	appendMenuItem(viewMenu, navFlags, cmdViewNavBar, lm.T("MenuNavBar"))
	appendMenuItem(mainMenu, MF_POPUP, viewMenu, lm.T("MenuView"))

	// Starred Sites menu
	starMenu, _, _ := procCreatePopupMenu.Call()
	if len(cfg.StarredSites) == 0 {
		appendMenuItem(starMenu, MF_STRING|MF_GRAYED, 0, lm.T("MenuStarredEmpty"))
	} else {
		for i, site := range cfg.StarredSites {
			appendMenuItem(starMenu, MF_STRING, uintptr(cmdStarBase+i), site.Name)
		}
	}
	appendMenuItem(mainMenu, MF_POPUP, starMenu, lm.T("MenuStarred"))

	// Tools menu
	toolsMenu, _, _ := procCreatePopupMenu.Call()
	appendMenuItem(toolsMenu, MF_STRING, cmdToolsSettings, lm.T("MenuSettings"))
	appendMenuItem(toolsMenu, MF_STRING, cmdToolsClearCache, lm.T("MenuClearCache"))
	appendMenuSeparator(toolsMenu)
	appendMenuItem(toolsMenu, MF_STRING, cmdToolsOpenIni, lm.T("MenuOpenIni"))
	appendMenuItem(mainMenu, MF_POPUP, toolsMenu, lm.T("MenuTools"))

	// Help menu
	helpMenu, _, _ := procCreatePopupMenu.Call()
	appendMenuItem(helpMenu, MF_STRING, cmdHelpCheckUpdate, lm.T("MenuCheckUpdate"))
	appendMenuSeparator(helpMenu)
	appendMenuItem(helpMenu, MF_STRING, cmdHelpAbout, lm.T("MenuAbout"))
	appendMenuItem(mainMenu, MF_POPUP, helpMenu, lm.T("MenuHelp"))

	return mainMenu
}

// showTabContextMenu displays a native popup menu at the current cursor position.
func showTabContextMenu(hwnd uintptr, closeLabel string) bool {
	pop, _, _ := procCreatePopupMenu.Call()
	defer procDestroyMenu.Call(pop)

	appendMenuItem(pop, MF_STRING, cmdPopupCloseTab, closeLabel)

	var pt winPoint
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	procSetForegroundWindow.Call(hwnd)

	cmd, _, _ := procTrackPopupMenu.Call(
		pop,
		TPM_LEFTALIGN|TPM_TOPALIGN|TPM_RETURNCMD|TPM_RIGHTBUTTON,
		uintptr(pt.X),
		uintptr(pt.Y),
		0,
		hwnd,
		0,
	)
	return cmd == cmdPopupCloseTab
}

func runMessageLoop() {
	var msg winMsg
	for {
		r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}
}

func getMonitorRect(hwnd uintptr) winRect {
	hMon, _, _ := procMonitorFromWindow.Call(hwnd, MONITOR_DEFAULTTONEAREST)
	var mi monitorInfo
	mi.cbSize = uint32(unsafe.Sizeof(mi))
	procGetMonitorInfoW.Call(hMon, uintptr(unsafe.Pointer(&mi)))
	return mi.rcMonitor
}

func setBorderlessFullscreen(hwnd uintptr, enable bool, prevStyle *uintptr, prevRect *winRect) {
	if enable {
		s, _, _ := procGetWindowLongPtrW.Call(hwnd, GWL_STYLE_NEG)
		*prevStyle = s
		*prevRect = getWindowRect(hwnd)

		mon := getMonitorRect(hwnd)
		procSetWindowLongPtrW.Call(hwnd, GWL_STYLE_NEG, WS_POPUP|WS_CLIPCHILDREN|WS_VISIBLE)
		procSetWindowPos.Call(
			hwnd, HWND_TOP,
			uintptr(mon.Left), uintptr(mon.Top),
			uintptr(mon.Right-mon.Left), uintptr(mon.Bottom-mon.Top),
			SWP_NOOWNERZ|SWP_FRAMECHANGED,
		)
	} else {
		style := *prevStyle
		if style == 0 {
			style = WS_OVERLAPPEDWINDOW | WS_CLIPCHILDREN | WS_VISIBLE
		}
		procSetWindowLongPtrW.Call(hwnd, GWL_STYLE_NEG, style)
		r := *prevRect
		w := r.Right - r.Left
		h := r.Bottom - r.Top
		if w < 480 {
			w = 1120
		}
		if h < 360 {
			h = 740
		}
		procSetWindowPos.Call(
			hwnd, HWND_TOP,
			uintptr(r.Left), uintptr(r.Top),
			uintptr(w), uintptr(h),
			SWP_NOZORDER|SWP_NOOWNERZ|SWP_FRAMECHANGED,
		)
	}
}

func utf16PtrToStringAndFree(ptr *uint16) string {
	if ptr == nil {
		return ""
	}
	s := windows.UTF16PtrToString(ptr)
	procCoTaskMemFree.Call(uintptr(unsafe.Pointer(ptr)))
	return s
}

func syscallCall(proc uintptr, args ...uintptr) uintptr {
	r, _, _ := syscall.SyscallN(proc, args...)
	return r
}
