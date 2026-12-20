//go:build windows

package main

import (
	"fmt"
	"syscall"
	"unsafe"

	"github.com/wailsapp/go-webview2/pkg/combridge"
	"github.com/wailsapp/go-webview2/webviewloader"
	"golang.org/x/sys/windows"
)

// GetWebView2RuntimeVersion returns the installed Microsoft Edge WebView2 Runtime version string, or empty if missing.
func GetWebView2RuntimeVersion() string {
	ver, err := webviewloader.GetAvailableCoreWebView2BrowserVersionString("")
	if err != nil {
		return ""
	}
	return ver
}

type comIUnknownVtbl struct {
	QueryInterface uintptr
	AddRef         uintptr
	Release        uintptr
}

type comEnvironmentVtbl struct {
	comIUnknownVtbl
	CreateCoreWebView2Controller     uintptr
	CreateWebResourceResponse        uintptr
	GetBrowserVersionString          uintptr
	AddNewBrowserVersionAvailable    uintptr
	RemoveNewBrowserVersionAvailable uintptr
}

type comEnvironment struct {
	vtbl *comEnvironmentVtbl
}

func (e *comEnvironment) AddRef() {
	syscallCall(e.vtbl.AddRef, uintptr(unsafe.Pointer(e)))
}

func (e *comEnvironment) Release() {
	syscallCall(e.vtbl.Release, uintptr(unsafe.Pointer(e)))
}

type comControllerVtbl struct {
	comIUnknownVtbl
	GetIsVisible                      uintptr
	PutIsVisible                      uintptr
	GetBounds                         uintptr
	PutBounds                         uintptr
	GetZoomFactor                     uintptr
	PutZoomFactor                     uintptr
	AddZoomFactorChanged              uintptr
	RemoveZoomFactorChanged           uintptr
	SetBoundsAndZoomFactor            uintptr
	MoveFocus                         uintptr
	AddMoveFocusRequested             uintptr
	RemoveMoveFocusRequested          uintptr
	AddGotFocus                       uintptr
	RemoveGotFocus                    uintptr
	AddLostFocus                      uintptr
	RemoveLostFocus                   uintptr
	AddAcceleratorKeyPressed          uintptr
	RemoveAcceleratorKeyPressed       uintptr
	GetParentWindow                   uintptr
	PutParentWindow                   uintptr
	NotifyParentWindowPositionChanged uintptr
	Close                             uintptr
	GetCoreWebView2                   uintptr
}

type comController struct {
	vtbl *comControllerVtbl
}

type comWebViewVtbl struct {
	comIUnknownVtbl
	GetSettings                            uintptr
	GetSource                              uintptr
	Navigate                               uintptr
	NavigateToString                       uintptr
	AddNavigationStarting                  uintptr
	RemoveNavigationStarting               uintptr
	AddContentLoading                      uintptr
	RemoveContentLoading                   uintptr
	AddSourceChanged                       uintptr
	RemoveSourceChanged                    uintptr
	AddHistoryChanged                      uintptr
	RemoveHistoryChanged                   uintptr
	AddNavigationCompleted                 uintptr
	RemoveNavigationCompleted              uintptr
	AddFrameNavigationStarting             uintptr
	RemoveFrameNavigationStarting          uintptr
	AddFrameNavigationCompleted            uintptr
	RemoveFrameNavigationCompleted         uintptr
	AddScriptDialogOpening                 uintptr
	RemoveScriptDialogOpening              uintptr
	AddPermissionRequested                 uintptr
	RemovePermissionRequested              uintptr
	AddProcessFailed                       uintptr
	RemoveProcessFailed                    uintptr
	AddScriptToExecuteOnDocumentCreated    uintptr
	RemoveScriptToExecuteOnDocumentCreated uintptr
	ExecuteScript                          uintptr
	CapturePreview                         uintptr
	Reload                                 uintptr
	PostWebMessageAsJSON                   uintptr
	PostWebMessageAsString                 uintptr
	AddWebMessageReceived                  uintptr
	RemoveWebMessageReceived               uintptr
	CallDevToolsProtocolMethod             uintptr
	GetBrowserProcessID                    uintptr
	GetCanGoBack                           uintptr
	GetCanGoForward                        uintptr
	GoBack                                 uintptr
	GoForward                              uintptr
	GetDevToolsProtocolEventReceiver       uintptr
	Stop                                   uintptr
	AddNewWindowRequested                  uintptr
	RemoveNewWindowRequested               uintptr
	AddDocumentTitleChanged                uintptr
	RemoveDocumentTitleChanged             uintptr
	GetDocumentTitle                       uintptr
	AddHostObjectToScript                  uintptr
	RemoveHostObjectFromScript             uintptr
	OpenDevToolsWindow                     uintptr
	AddContainsFullScreenElementChanged    uintptr
	RemoveContainsFullScreenElementChanged uintptr
	GetContainsFullScreenElement           uintptr
	AddWebResourceRequested                uintptr
	RemoveWebResourceRequested             uintptr
	AddWebResourceRequestedFilter          uintptr
	RemoveWebResourceRequestedFilter       uintptr
	AddWindowCloseRequested                uintptr
	RemoveWindowCloseRequested             uintptr
}

type comWebView struct {
	vtbl *comWebViewVtbl
}

type comWebView2Vtbl struct {
	comWebViewVtbl
	// ICoreWebView2_2 (7)
	_v2 [7]uintptr
	// ICoreWebView2_3 (5)
	_v3 [5]uintptr
	// ICoreWebView2_4 (4)
	_v4 [4]uintptr
	// ICoreWebView2_5 (2)
	_v5 [2]uintptr
	// ICoreWebView2_6 (1)
	_v6 [1]uintptr
	// ICoreWebView2_7 (1)
	_v7 [1]uintptr
	// ICoreWebView2_8 (7)
	_v8 [7]uintptr
	// ICoreWebView2_9 (9)
	_v9 [9]uintptr
	// ICoreWebView2_10 (2)
	_v10 [2]uintptr
	// ICoreWebView2_11 (3)
	_v11 [3]uintptr
	// ICoreWebView2_12 (3)
	_v12 [3]uintptr
	// ICoreWebView2_13 (1)
	GetProfile uintptr
	// ICoreWebView2_14 (3)
	AddServerCertificateErrorDetected    uintptr
	RemoveServerCertificateErrorDetected uintptr
	ClearServerCertificateErrorActions   uintptr
}

type comWebView14 struct {
	vtbl *comWebView2Vtbl
}

type comProfile2Vtbl struct {
	comIUnknownVtbl
	// ICoreWebView2Profile (7)
	_profile [7]uintptr
	// ICoreWebView2Profile2 (3)
	ClearBrowsingData            uintptr
	ClearBrowsingDataInTimeRange uintptr
	ClearBrowsingDataAll         uintptr
}

type comProfile2 struct {
	vtbl *comProfile2Vtbl
}

type comSettingsVtbl struct {
	comIUnknownVtbl
	GetIsScriptEnabled                uintptr
	PutIsScriptEnabled                uintptr
	GetIsWebMessageEnabled            uintptr
	PutIsWebMessageEnabled            uintptr
	GetAreDefaultScriptDialogsEnabled uintptr
	PutAreDefaultScriptDialogsEnabled uintptr
	GetIsStatusBarEnabled             uintptr
	PutIsStatusBarEnabled             uintptr
	GetAreDevToolsEnabled             uintptr
	PutAreDevToolsEnabled             uintptr
	GetAreDefaultContextMenusEnabled  uintptr
	PutAreDefaultContextMenusEnabled  uintptr
	GetAreHostObjectsAllowed          uintptr
	PutAreHostObjectsAllowed          uintptr
	GetIsZoomControlEnabled           uintptr
	PutIsZoomControlEnabled           uintptr
	GetIsBuiltInErrorPageEnabled      uintptr
	PutIsBuiltInErrorPageEnabled      uintptr
}

type comSettings struct {
	vtbl *comSettingsVtbl
}

type comSettings4Vtbl struct {
	comSettingsVtbl
	GetUserAgent                        uintptr
	PutUserAgent                        uintptr
	GetAreBrowserAcceleratorKeysEnabled uintptr
	PutAreBrowserAcceleratorKeysEnabled uintptr
	GetIsPasswordAutosaveEnabled        uintptr
	PutIsPasswordAutosaveEnabled        uintptr
	GetIsGeneralAutofillEnabled         uintptr
	PutIsGeneralAutofillEnabled         uintptr
}

type comSettings4 struct {
	vtbl *comSettings4Vtbl
}

type comWebMessageArgsVtbl struct {
	comIUnknownVtbl
	GetSource                uintptr
	GetWebMessageAsJson      uintptr
	TryGetWebMessageAsString uintptr
}

type comWebMessageArgs struct {
	vtbl *comWebMessageArgsVtbl
}

type comAccelArgsVtbl struct {
	comIUnknownVtbl
	GetKeyEventKind      uintptr
	GetVirtualKey        uintptr
	GetKeyEventLParam    uintptr
	GetPhysicalKeyStatus uintptr
	GetHandled           uintptr
	PutHandled           uintptr
}

type comAccelArgs struct {
	vtbl *comAccelArgsVtbl
}

type comNewWindowArgsVtbl struct {
	comIUnknownVtbl
	GetUri             uintptr
	PutNewWindow       uintptr
	GetNewWindow       uintptr
	PutHandled         uintptr
	GetHandled         uintptr
	GetIsUserInitiated uintptr
	GetDeferral        uintptr
	GetWindowFeatures  uintptr
}

type comNewWindowArgs struct {
	vtbl *comNewWindowArgsVtbl
}

type comCertErrorArgsVtbl struct {
	comIUnknownVtbl
	GetErrorStatus       uintptr
	GetRequestUri        uintptr
	GetServerCertificate uintptr
	GetAction            uintptr
	PutAction            uintptr
	GetDeferral          uintptr
}

type comCertErrorArgs struct {
	vtbl *comCertErrorArgsVtbl
}

type comNavCompletedArgsVtbl struct {
	comIUnknownVtbl
	GetIsSuccess      uintptr
	GetWebErrorStatus uintptr
	GetNavigationId   uintptr
}

type comNavCompletedArgs struct {
	vtbl *comNavCompletedArgsVtbl
}

// Generic COM callback interface types registered with combridge.
type comGenericHandler interface {
	combridge.IUnknown
	Invoke(arg1, arg2 uintptr) uintptr
}

type comCtrlCompletedHandler interface {
	combridge.IUnknown
	Invoke(hr, ctrl uintptr) uintptr
}

type comWebMsgHandler interface {
	combridge.IUnknown
	Invoke(sender, args uintptr) uintptr
}

type comSourceChangedHandler interface {
	combridge.IUnknown
	Invoke(sender, args uintptr) uintptr
}

type comTitleChangedHandler interface {
	combridge.IUnknown
	Invoke(sender, args uintptr) uintptr
}

type comHistoryChangedHandler interface {
	combridge.IUnknown
	Invoke(sender, args uintptr) uintptr
}

type comNavStartingHandler interface {
	combridge.IUnknown
	Invoke(sender, args uintptr) uintptr
}

type comNavCompletedHandler interface {
	combridge.IUnknown
	Invoke(sender, args uintptr) uintptr
}

type comNewWindowHandler interface {
	combridge.IUnknown
	Invoke(sender, args uintptr) uintptr
}

type comAccelHandler interface {
	combridge.IUnknown
	Invoke(sender, args uintptr) uintptr
}

type comCertErrorHandler interface {
	combridge.IUnknown
	Invoke(sender, args uintptr) uintptr
}

type comClearBrowsingHandler interface {
	combridge.IUnknown
	Invoke(hr uintptr) uintptr
}

type callbackFunc2 func(a1, a2 uintptr) uintptr

func (f callbackFunc2) Invoke(a1, a2 uintptr) uintptr {
	return f(a1, a2)
}

type callbackFunc1 func(a1 uintptr) uintptr

func (f callbackFunc1) Invoke(a1 uintptr) uintptr {
	return f(a1)
}

func init() {
	combridge.RegisterVTable[combridge.IUnknown, comCtrlCompletedHandler](
		"{6c4819f3-c9b7-4260-8127-c9f5bde7f68c}",
		func(this, hr, ctrl uintptr) uintptr {
			return combridge.Resolve[comCtrlCompletedHandler](this).Invoke(hr, ctrl)
		},
	)
	combridge.RegisterVTable[combridge.IUnknown, comWebMsgHandler](
		"{57213f19-00e6-49fa-8e07-898ea01ecbd2}",
		func(this, sender, args uintptr) uintptr {
			return combridge.Resolve[comWebMsgHandler](this).Invoke(sender, args)
		},
	)
	combridge.RegisterVTable[combridge.IUnknown, comSourceChangedHandler](
		"{3c067f9f-5388-4772-8b48-79f7ef1ab37c}",
		func(this, sender, args uintptr) uintptr {
			return combridge.Resolve[comSourceChangedHandler](this).Invoke(sender, args)
		},
	)
	combridge.RegisterVTable[combridge.IUnknown, comTitleChangedHandler](
		"{f5f2b923-953e-4042-9f95-f3a118e1afd4}",
		func(this, sender, args uintptr) uintptr {
			return combridge.Resolve[comTitleChangedHandler](this).Invoke(sender, args)
		},
	)
	combridge.RegisterVTable[combridge.IUnknown, comHistoryChangedHandler](
		"{c79a420c-efd9-40dc-811b-006b7f36544e}",
		func(this, sender, args uintptr) uintptr {
			return combridge.Resolve[comHistoryChangedHandler](this).Invoke(sender, args)
		},
	)
	combridge.RegisterVTable[combridge.IUnknown, comNavStartingHandler](
		"{9adbe429-f36d-432b-9ddc-f8881fbd76e3}",
		func(this, sender, args uintptr) uintptr {
			return combridge.Resolve[comNavStartingHandler](this).Invoke(sender, args)
		},
	)
	combridge.RegisterVTable[combridge.IUnknown, comNavCompletedHandler](
		"{d33a35bf-1c49-4f98-93ab-006e0533fe1c}",
		func(this, sender, args uintptr) uintptr {
			return combridge.Resolve[comNavCompletedHandler](this).Invoke(sender, args)
		},
	)
	combridge.RegisterVTable[combridge.IUnknown, comNewWindowHandler](
		"{d4c185fe-c81c-4989-97af-2d3fa7ab5651}",
		func(this, sender, args uintptr) uintptr {
			return combridge.Resolve[comNewWindowHandler](this).Invoke(sender, args)
		},
	)
	combridge.RegisterVTable[combridge.IUnknown, comAccelHandler](
		"{b29c7e28-fa79-41a8-8e44-65811c76dcb2}",
		func(this, sender, args uintptr) uintptr {
			return combridge.Resolve[comAccelHandler](this).Invoke(sender, args)
		},
	)
	combridge.RegisterVTable[combridge.IUnknown, comCertErrorHandler](
		"{96107512-0c3b-4239-8486-f613275a1088}",
		func(this, sender, args uintptr) uintptr {
			return combridge.Resolve[comCertErrorHandler](this).Invoke(sender, args)
		},
	)
	combridge.RegisterVTable[combridge.IUnknown, comClearBrowsingHandler](
		"{e9710a06-1d1d-49b2-8234-226f35846ae5}",
		func(this, hr uintptr) uintptr {
			return combridge.Resolve[comClearBrowsingHandler](this).Invoke(hr)
		},
	)
}

var (
	iidICoreWebView2_13      = mustGUID("{f75f09a8-667e-4983-88d6-c8773f315e84}")
	iidICoreWebView2_14      = mustGUID("{6daa4f10-4a90-4753-8898-77c5df534165}")
	iidICoreWebView2Profile2 = mustGUID("{fa740d4b-5eae-4344-a8ad-74be31925397}")
	iidICoreWebView2Settings4 = mustGUID("{cb56846c-4168-4d53-b04f-03b6d6796ff2}")
)

func mustGUID(s string) windows.GUID {
	g, err := windows.GUIDFromString(s)
	if err != nil {
		panic(err)
	}
	return g
}

// WebViewEnvironment owns the single shared WebView2 browser environment backed by a temporary user data folder.
type WebViewEnvironment struct {
	env *comEnvironment
}

type envCompletedAdapter struct {
	onReady func(env *comEnvironment, err error)
}

func (a *envCompletedAdapter) EnvironmentCompleted(errorCode webviewloader.HRESULT, createdEnvironment *webviewloader.ICoreWebView2Environment) webviewloader.HRESULT {
	if errorCode < 0 || createdEnvironment == nil {
		a.onReady(nil, fmt.Errorf("WebView2 environment creation failed: HRESULT 0x%08x", uint32(errorCode)))
		return 0
	}
	env := (*comEnvironment)(unsafe.Pointer(createdEnvironment))
	env.AddRef()
	a.onReady(env, nil)
	return 0
}

// CreateWebViewEnvironment creates a single shared WebView2 environment in the given userDataDir.
func CreateWebViewEnvironment(userDataDir string, disableTranslate bool, onReady func(*WebViewEnvironment, error)) error {
	adapter := &envCompletedAdapter{
		onReady: func(env *comEnvironment, err error) {
			if err != nil {
				onReady(nil, err)
				return
			}
			onReady(&WebViewEnvironment{env: env}, nil)
		},
	}
	if disableTranslate {
		return webviewloader.CreateCoreWebView2EnvironmentWithOptions(
			adapter,
			webviewloader.WithUserDataFolder(userDataDir),
			webviewloader.WithAdditionalBrowserArguments("--disable-features=Translate,msEdgeTranslate"),
		)
	}
	return webviewloader.CreateCoreWebView2EnvironmentWithOptions(
		adapter,
		webviewloader.WithUserDataFolder(userDataDir),
	)
}

// Release frees the underlying COM environment pointer.
func (we *WebViewEnvironment) Release() {
	if we != nil && we.env != nil {
		we.env.Release()
		we.env = nil
	}
}

// WebViewEvents groups optional callbacks for a WebViewInstance.
type WebViewEvents struct {
	OnWebMessage         func(msg string)
	OnSourceChanged      func(url string)
	OnTitleChanged       func(title string)
	OnHistoryChanged     func(canGoBack, canGoForward bool)
	OnNavigationStarting func()
	OnNavigationCompleted func(success bool)
	OnNewWindowRequested func(url string) bool
	OnAcceleratorKey     func(vkey uint32) bool
	OnCertError          func(requestURI string) bool
}

// WebViewInstance wraps a single ICoreWebView2Controller + ICoreWebView2 pair.
type WebViewInstance struct {
	controller *comController
	webview    *comWebView
	events     WebViewEvents
	comHandles []interface{ Close() error }
	closed     bool
}

// CreateWebView creates a new WebView2 controller attached to parentHWND.
func (we *WebViewEnvironment) CreateWebView(parentHWND uintptr, isChrome bool, ev WebViewEvents, onReady func(*WebViewInstance, error)) error {
	if we == nil || we.env == nil {
		return fmt.Errorf("WebView2 environment is not initialized")
	}

	var ctrlHandler *combridge.ComObject[comCtrlCompletedHandler]
	ctrlHandler = combridge.New[comCtrlCompletedHandler](callbackFunc2(func(hr, ctrlPtr uintptr) uintptr {
		defer ctrlHandler.Close()
		if int32(hr) < 0 || ctrlPtr == 0 {
			onReady(nil, fmt.Errorf("CreateCoreWebView2Controller failed: 0x%08x", uint32(hr)))
			return 0
		}

		ctrl := (*comController)(unsafe.Pointer(ctrlPtr))
		syscallCall(ctrl.vtbl.AddRef, ctrlPtr)

		var wv *comWebView
		ghr := syscallCall(ctrl.vtbl.GetCoreWebView2, ctrlPtr, uintptr(unsafe.Pointer(&wv)))
		if int32(ghr) < 0 || wv == nil {
			syscallCall(ctrl.vtbl.Close, ctrlPtr)
			syscallCall(ctrl.vtbl.Release, ctrlPtr)
			onReady(nil, fmt.Errorf("GetCoreWebView2 failed: 0x%08x", uint32(ghr)))
			return 0
		}

		inst := &WebViewInstance{
			controller: ctrl,
			webview:    wv,
			events:     ev,
		}
		inst.configureSettings(isChrome)
		inst.attachEvents()
		onReady(inst, nil)
		return 0
	}))

	hr := syscallCall(
		we.env.vtbl.CreateCoreWebView2Controller,
		uintptr(unsafe.Pointer(we.env)),
		parentHWND,
		ctrlHandler.Ref(),
	)
	if int32(hr) < 0 {
		ctrlHandler.Close()
		return syscall.Errno(hr)
	}
	return nil
}

func (w *WebViewInstance) configureSettings(isChrome bool) {
	var settings *comSettings
	hr := syscallCall(w.webview.vtbl.GetSettings, uintptr(unsafe.Pointer(w.webview)), uintptr(unsafe.Pointer(&settings)))
	if int32(hr) < 0 || settings == nil {
		return
	}
	defer syscallCall(settings.vtbl.Release, uintptr(unsafe.Pointer(settings)))

	if isChrome {
		// Keep chrome UI clean: no browser context menu, no status bar, no DevTools.
		syscallCall(settings.vtbl.PutAreDefaultContextMenusEnabled, uintptr(unsafe.Pointer(settings)), 0)
		syscallCall(settings.vtbl.PutAreDevToolsEnabled, uintptr(unsafe.Pointer(settings)), 0)
		syscallCall(settings.vtbl.PutIsStatusBarEnabled, uintptr(unsafe.Pointer(settings)), 0)
	} else {
		syscallCall(settings.vtbl.PutIsStatusBarEnabled, uintptr(unsafe.Pointer(settings)), 1)
		syscallCall(settings.vtbl.PutAreDefaultContextMenusEnabled, uintptr(unsafe.Pointer(settings)), 1)
	}
}

// ApplyPasswordManager toggles WebView2 native password autosave and general autofill live.
func (w *WebViewInstance) ApplyPasswordManager(enabled bool) {
	if w == nil || w.closed || w.webview == nil {
		return
	}
	var settings *comSettings
	hr := syscallCall(w.webview.vtbl.GetSettings, uintptr(unsafe.Pointer(w.webview)), uintptr(unsafe.Pointer(&settings)))
	if int32(hr) < 0 || settings == nil {
		return
	}
	defer syscallCall(settings.vtbl.Release, uintptr(unsafe.Pointer(settings)))

	var settings4 *comSettings4
	qhr := syscallCall(
		settings.vtbl.QueryInterface,
		uintptr(unsafe.Pointer(settings)),
		uintptr(unsafe.Pointer(&iidICoreWebView2Settings4)),
		uintptr(unsafe.Pointer(&settings4)),
	)
	if int32(qhr) != 0 || settings4 == nil {
		return
	}
	defer syscallCall(settings4.vtbl.Release, uintptr(unsafe.Pointer(settings4)))

	var v uintptr
	if enabled {
		v = 1
	}
	syscallCall(settings4.vtbl.PutIsPasswordAutosaveEnabled, uintptr(unsafe.Pointer(settings4)), v)
	syscallCall(settings4.vtbl.PutIsGeneralAutofillEnabled, uintptr(unsafe.Pointer(settings4)), v)
}

func (w *WebViewInstance) attachEvents() {
	wvPtr := uintptr(unsafe.Pointer(w.webview))
	ctrlPtr := uintptr(unsafe.Pointer(w.controller))
	var token int64

	if w.events.OnWebMessage != nil {
		h := combridge.New[comWebMsgHandler](callbackFunc2(func(_, argsPtr uintptr) uintptr {
			args := (*comWebMessageArgs)(unsafe.Pointer(argsPtr))
			var msgPtr *uint16
			hr := syscallCall(args.vtbl.TryGetWebMessageAsString, argsPtr, uintptr(unsafe.Pointer(&msgPtr)))
			if int32(hr) == 0 && msgPtr != nil {
				msg := utf16PtrToStringAndFree(msgPtr)
				w.events.OnWebMessage(msg)
			}
			return 0
		}))
		w.comHandles = append(w.comHandles, h)
		syscallCall(w.webview.vtbl.AddWebMessageReceived, wvPtr, h.Ref(), uintptr(unsafe.Pointer(&token)))
	}

	if w.events.OnSourceChanged != nil {
		h := combridge.New[comSourceChangedHandler](callbackFunc2(func(_, _ uintptr) uintptr {
			w.events.OnSourceChanged(w.GetSource())
			return 0
		}))
		w.comHandles = append(w.comHandles, h)
		syscallCall(w.webview.vtbl.AddSourceChanged, wvPtr, h.Ref(), uintptr(unsafe.Pointer(&token)))
	}

	if w.events.OnTitleChanged != nil {
		h := combridge.New[comTitleChangedHandler](callbackFunc2(func(_, _ uintptr) uintptr {
			w.events.OnTitleChanged(w.GetDocumentTitle())
			return 0
		}))
		w.comHandles = append(w.comHandles, h)
		syscallCall(w.webview.vtbl.AddDocumentTitleChanged, wvPtr, h.Ref(), uintptr(unsafe.Pointer(&token)))
	}

	if w.events.OnHistoryChanged != nil {
		h := combridge.New[comHistoryChangedHandler](callbackFunc2(func(_, _ uintptr) uintptr {
			w.events.OnHistoryChanged(w.CanGoBack(), w.CanGoForward())
			return 0
		}))
		w.comHandles = append(w.comHandles, h)
		syscallCall(w.webview.vtbl.AddHistoryChanged, wvPtr, h.Ref(), uintptr(unsafe.Pointer(&token)))
	}

	if w.events.OnNavigationStarting != nil {
		h := combridge.New[comNavStartingHandler](callbackFunc2(func(_, _ uintptr) uintptr {
			w.events.OnNavigationStarting()
			return 0
		}))
		w.comHandles = append(w.comHandles, h)
		syscallCall(w.webview.vtbl.AddNavigationStarting, wvPtr, h.Ref(), uintptr(unsafe.Pointer(&token)))
	}

	if w.events.OnNavigationCompleted != nil {
		h := combridge.New[comNavCompletedHandler](callbackFunc2(func(_, argsPtr uintptr) uintptr {
			args := (*comNavCompletedArgs)(unsafe.Pointer(argsPtr))
			var ok int32
			syscallCall(args.vtbl.GetIsSuccess, argsPtr, uintptr(unsafe.Pointer(&ok)))
			w.events.OnNavigationCompleted(ok != 0)
			return 0
		}))
		w.comHandles = append(w.comHandles, h)
		syscallCall(w.webview.vtbl.AddNavigationCompleted, wvPtr, h.Ref(), uintptr(unsafe.Pointer(&token)))
	}

	if w.events.OnNewWindowRequested != nil {
		h := combridge.New[comNewWindowHandler](callbackFunc2(func(_, argsPtr uintptr) uintptr {
			args := (*comNewWindowArgs)(unsafe.Pointer(argsPtr))
			var uriPtr *uint16
			hr := syscallCall(args.vtbl.GetUri, argsPtr, uintptr(unsafe.Pointer(&uriPtr)))
			if int32(hr) == 0 && uriPtr != nil {
				uri := utf16PtrToStringAndFree(uriPtr)
				if w.events.OnNewWindowRequested(uri) {
					syscallCall(args.vtbl.PutHandled, argsPtr, 1)
				}
			}
			return 0
		}))
		w.comHandles = append(w.comHandles, h)
		syscallCall(w.webview.vtbl.AddNewWindowRequested, wvPtr, h.Ref(), uintptr(unsafe.Pointer(&token)))
	}

	if w.events.OnAcceleratorKey != nil {
		h := combridge.New[comAccelHandler](callbackFunc2(func(_, argsPtr uintptr) uintptr {
			args := (*comAccelArgs)(unsafe.Pointer(argsPtr))
			var kind uint32
			syscallCall(args.vtbl.GetKeyEventKind, argsPtr, uintptr(unsafe.Pointer(&kind)))
			// 0 = KEY_DOWN, 2 = SYSTEM_KEY_DOWN
			if kind == 0 || kind == 2 {
				var vkey uint32
				syscallCall(args.vtbl.GetVirtualKey, argsPtr, uintptr(unsafe.Pointer(&vkey)))
				if w.events.OnAcceleratorKey(vkey) {
					syscallCall(args.vtbl.PutHandled, argsPtr, 1)
				}
			}
			return 0
		}))
		w.comHandles = append(w.comHandles, h)
		syscallCall(w.controller.vtbl.AddAcceleratorKeyPressed, ctrlPtr, h.Ref(), uintptr(unsafe.Pointer(&token)))
	}

	if w.events.OnCertError != nil {
		var wv14 *comWebView14
		qhr := syscallCall(
			w.webview.vtbl.QueryInterface,
			wvPtr,
			uintptr(unsafe.Pointer(&iidICoreWebView2_14)),
			uintptr(unsafe.Pointer(&wv14)),
		)
		if int32(qhr) == 0 && wv14 != nil {
			h := combridge.New[comCertErrorHandler](callbackFunc2(func(_, argsPtr uintptr) uintptr {
				args := (*comCertErrorArgs)(unsafe.Pointer(argsPtr))
				var uriPtr *uint16
				var uri string
				if int32(syscallCall(args.vtbl.GetRequestUri, argsPtr, uintptr(unsafe.Pointer(&uriPtr)))) == 0 && uriPtr != nil {
					uri = utf16PtrToStringAndFree(uriPtr)
				}
				if w.events.OnCertError(uri) {
					// 0 = COREWEBVIEW2_SERVER_CERTIFICATE_ERROR_ACTION_ALWAYS_ALLOW
					syscallCall(args.vtbl.PutAction, argsPtr, 0)
				}
				return 0
			}))
			w.comHandles = append(w.comHandles, h)
			syscallCall(wv14.vtbl.AddServerCertificateErrorDetected, uintptr(unsafe.Pointer(wv14)), h.Ref(), uintptr(unsafe.Pointer(&token)))
			syscallCall(wv14.vtbl.Release, uintptr(unsafe.Pointer(wv14)))
		}
	}
}

func (w *WebViewInstance) SetBounds(r winRect) {
	if w == nil || w.closed || w.controller == nil {
		return
	}
	syscallCall(w.controller.vtbl.PutBounds, uintptr(unsafe.Pointer(w.controller)), uintptr(unsafe.Pointer(&r)))
}

func (w *WebViewInstance) SetVisible(visible bool) {
	if w == nil || w.closed || w.controller == nil {
		return
	}
	var v uintptr
	if visible {
		v = 1
	}
	syscallCall(w.controller.vtbl.PutIsVisible, uintptr(unsafe.Pointer(w.controller)), v)
}

func (w *WebViewInstance) Focus() {
	if w == nil || w.closed || w.controller == nil {
		return
	}
	// 0 = COREWEBVIEW2_MOVE_FOCUS_REASON_PROGRAMMATIC
	syscallCall(w.controller.vtbl.MoveFocus, uintptr(unsafe.Pointer(w.controller)), 0)
}

func (w *WebViewInstance) NotifyParentWindowPositionChanged() {
	if w == nil || w.closed || w.controller == nil {
		return
	}
	syscallCall(w.controller.vtbl.NotifyParentWindowPositionChanged, uintptr(unsafe.Pointer(w.controller)))
}

func (w *WebViewInstance) Navigate(rawURL string) {
	if w == nil || w.closed || w.webview == nil || rawURL == "" {
		return
	}
	if ptr, err := windows.UTF16PtrFromString(rawURL); err == nil {
		syscallCall(w.webview.vtbl.Navigate, uintptr(unsafe.Pointer(w.webview)), uintptr(unsafe.Pointer(ptr)))
	}
}

func (w *WebViewInstance) NavigateToString(html string) {
	if w == nil || w.closed || w.webview == nil {
		return
	}
	if ptr, err := windows.UTF16PtrFromString(html); err == nil {
		syscallCall(w.webview.vtbl.NavigateToString, uintptr(unsafe.Pointer(w.webview)), uintptr(unsafe.Pointer(ptr)))
	}
}

func (w *WebViewInstance) AddInitScript(script string) {
	if w == nil || w.closed || w.webview == nil {
		return
	}
	if ptr, err := windows.UTF16PtrFromString(script); err == nil {
		syscallCall(w.webview.vtbl.AddScriptToExecuteOnDocumentCreated, uintptr(unsafe.Pointer(w.webview)), uintptr(unsafe.Pointer(ptr)), 0)
	}
}

func (w *WebViewInstance) Eval(script string) {
	if w == nil || w.closed || w.webview == nil {
		return
	}
	if ptr, err := windows.UTF16PtrFromString(script); err == nil {
		syscallCall(w.webview.vtbl.ExecuteScript, uintptr(unsafe.Pointer(w.webview)), uintptr(unsafe.Pointer(ptr)), 0)
	}
}

func (w *WebViewInstance) PostMessage(msg string) {
	if w == nil || w.closed || w.webview == nil {
		return
	}
	if ptr, err := windows.UTF16PtrFromString(msg); err == nil {
		syscallCall(w.webview.vtbl.PostWebMessageAsString, uintptr(unsafe.Pointer(w.webview)), uintptr(unsafe.Pointer(ptr)))
	}
}

func (w *WebViewInstance) GoBack() {
	if w == nil || w.closed || w.webview == nil {
		return
	}
	syscallCall(w.webview.vtbl.GoBack, uintptr(unsafe.Pointer(w.webview)))
}

func (w *WebViewInstance) GoForward() {
	if w == nil || w.closed || w.webview == nil {
		return
	}
	syscallCall(w.webview.vtbl.GoForward, uintptr(unsafe.Pointer(w.webview)))
}

func (w *WebViewInstance) Reload() {
	if w == nil || w.closed || w.webview == nil {
		return
	}
	syscallCall(w.webview.vtbl.Reload, uintptr(unsafe.Pointer(w.webview)))
}

func (w *WebViewInstance) GetSource() string {
	if w == nil || w.closed || w.webview == nil {
		return ""
	}
	var ptr *uint16
	hr := syscallCall(w.webview.vtbl.GetSource, uintptr(unsafe.Pointer(w.webview)), uintptr(unsafe.Pointer(&ptr)))
	if int32(hr) != 0 || ptr == nil {
		return ""
	}
	return utf16PtrToStringAndFree(ptr)
}

func (w *WebViewInstance) GetDocumentTitle() string {
	if w == nil || w.closed || w.webview == nil {
		return ""
	}
	var ptr *uint16
	hr := syscallCall(w.webview.vtbl.GetDocumentTitle, uintptr(unsafe.Pointer(w.webview)), uintptr(unsafe.Pointer(&ptr)))
	if int32(hr) != 0 || ptr == nil {
		return ""
	}
	return utf16PtrToStringAndFree(ptr)
}

func (w *WebViewInstance) CanGoBack() bool {
	if w == nil || w.closed || w.webview == nil {
		return false
	}
	var v int32
	hr := syscallCall(w.webview.vtbl.GetCanGoBack, uintptr(unsafe.Pointer(w.webview)), uintptr(unsafe.Pointer(&v)))
	return int32(hr) == 0 && v != 0
}

func (w *WebViewInstance) CanGoForward() bool {
	if w == nil || w.closed || w.webview == nil {
		return false
	}
	var v int32
	hr := syscallCall(w.webview.vtbl.GetCanGoForward, uintptr(unsafe.Pointer(w.webview)), uintptr(unsafe.Pointer(&v)))
	return int32(hr) == 0 && v != 0
}

// ClearBrowsingDataAll invokes ICoreWebView2Profile2::ClearBrowsingDataAll for on-demand cache clearing.
func (w *WebViewInstance) ClearBrowsingDataAll(onDone func()) {
	if w == nil || w.closed || w.webview == nil {
		if onDone != nil {
			onDone()
		}
		return
	}
	wvPtr := uintptr(unsafe.Pointer(w.webview))
	var wv13 *comWebView14
	qhr := syscallCall(w.webview.vtbl.QueryInterface, wvPtr, uintptr(unsafe.Pointer(&iidICoreWebView2_13)), uintptr(unsafe.Pointer(&wv13)))
	if int32(qhr) != 0 || wv13 == nil {
		if onDone != nil {
			onDone()
		}
		return
	}
	defer syscallCall(wv13.vtbl.Release, uintptr(unsafe.Pointer(wv13)))

	var profilePtr uintptr
	phr := syscallCall(wv13.vtbl.GetProfile, uintptr(unsafe.Pointer(wv13)), uintptr(unsafe.Pointer(&profilePtr)))
	if int32(phr) != 0 || profilePtr == 0 {
		if onDone != nil {
			onDone()
		}
		return
	}
	profileUnknown := (*comEnvironment)(unsafe.Pointer(profilePtr))
	defer syscallCall(profileUnknown.vtbl.Release, profilePtr)

	var profile2 *comProfile2
	p2hr := syscallCall(profileUnknown.vtbl.QueryInterface, profilePtr, uintptr(unsafe.Pointer(&iidICoreWebView2Profile2)), uintptr(unsafe.Pointer(&profile2)))
	if int32(p2hr) != 0 || profile2 == nil {
		if onDone != nil {
			onDone()
		}
		return
	}
	defer syscallCall(profile2.vtbl.Release, uintptr(unsafe.Pointer(profile2)))

	var doneHandler *combridge.ComObject[comClearBrowsingHandler]
	doneHandler = combridge.New[comClearBrowsingHandler](callbackFunc1(func(_ uintptr) uintptr {
		defer doneHandler.Close()
		if onDone != nil {
			onDone()
		}
		return 0
	}))
	hr := syscallCall(profile2.vtbl.ClearBrowsingDataAll, uintptr(unsafe.Pointer(profile2)), doneHandler.Ref())
	if int32(hr) < 0 {
		doneHandler.Close()
		if onDone != nil {
			onDone()
		}
	}
}

// Close shuts down the WebView2 controller and releases COM references.
func (w *WebViewInstance) Close() {
	if w == nil || w.closed {
		return
	}
	w.closed = true
	if w.controller != nil {
		syscallCall(w.controller.vtbl.Close, uintptr(unsafe.Pointer(w.controller)))
		syscallCall(w.controller.vtbl.Release, uintptr(unsafe.Pointer(w.controller)))
		w.controller = nil
	}
	if w.webview != nil {
		syscallCall(w.webview.vtbl.Release, uintptr(unsafe.Pointer(w.webview)))
		w.webview = nil
	}
	for _, h := range w.comHandles {
		_ = h.Close()
	}
	w.comHandles = nil
}
