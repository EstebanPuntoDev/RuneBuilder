//go:build windows

package singleinstance

import (
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	defaultMutexName = "Local\\RuneBuilder_SingleInstance_Mutex_v1"
	defaultClassName = "RuneBuilderSingleInstanceControlClass"
	defaultWndTitle  = "RuneBuilderSingleInstanceControl"

	wmDestroy       = 0x0002
	wmApp           = 0x8000
	wmInstanceShow  = wmApp + 20
	wmInstanceQuit  = wmApp + 21
	wmInstanceClose = wmApp + 22

	mbYesNo         = 0x00000004
	mbIconQuestion  = 0x00000020
	mbSetForeground = 0x00010000
	mbTopMost       = 0x00040000
	idYes           = 6

	swRestore = 9
)

var (
	user32                     = windows.NewLazySystemDLL("user32.dll")
	kernel32                   = windows.NewLazySystemDLL("kernel32.dll")
	procRegisterClassExW       = user32.NewProc("RegisterClassExW")
	procCreateWindowExW        = user32.NewProc("CreateWindowExW")
	procDefWindowProcW         = user32.NewProc("DefWindowProcW")
	procGetMessageW            = user32.NewProc("GetMessageW")
	procTranslateMessage       = user32.NewProc("TranslateMessage")
	procDispatchMessageW       = user32.NewProc("DispatchMessageW")
	procPostMessageW           = user32.NewProc("PostMessageW")
	procPostQuitMessage        = user32.NewProc("PostQuitMessage")
	procDestroyWindow          = user32.NewProc("DestroyWindow")
	procFindWindowW            = user32.NewProc("FindWindowW")
	procMessageBoxW            = user32.NewProc("MessageBoxW")
	procGetWindowThreadProcID  = user32.NewProc("GetWindowThreadProcessId")
	procAllowSetForegroundWnd  = user32.NewProc("AllowSetForegroundWindow")
	procSetForegroundWindow    = user32.NewProc("SetForegroundWindow")
	procShowWindow             = user32.NewProc("ShowWindow")
	procIsIconic               = user32.NewProc("IsIconic")
	procGetModuleHandleW       = kernel32.NewProc("GetModuleHandleW")
)

type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}

type point struct {
	X, Y int32
}

type msgStruct struct {
	HWnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
}

// Guard owns the OS single-instance mutex and a hidden message window that
// handles show/quit requests sent by subsequent launches.
type Guard struct {
	mu          sync.Mutex
	mutexHandle windows.Handle
	hwnd        uintptr
	closed      bool
	ready       chan struct{}
	done        chan struct{}

	onShow      func()
	onQuit      func()
	pendingQuit bool
	pendingShow bool
}

var (
	guardsMu sync.RWMutex
	guards   = map[uintptr]*Guard{}
)

// AcquireOrPrompt attempts to acquire the single-instance lock.
// If another instance is already running, it asks the user whether to close the
// existing window and launch this one, or keep the existing window and focus it.
// Returns (guard, true) when this process should continue starting, or (nil, false)
// when this process should exit immediately.
func AcquireOrPrompt(lang string) (*Guard, bool) {
	return acquireOrPromptNamed(defaultMutexName, defaultClassName, defaultWndTitle, func() bool {
		return promptClosePrevious(lang)
	})
}

func acquireOrPromptNamed(mutexName, className, wndTitle string, askClosePrevious func() bool) (*Guard, bool) {
	h, alreadyRunning, err := tryCreateMutex(mutexName)
	if err != nil {
		// If OS mutex creation unexpectedly fails, don't block app startup.
		return nil, true
	}

	if !alreadyRunning {
		return startGuard(h, className, wndTitle), true
	}

	// Another instance is already running.
	_ = windows.CloseHandle(h)

	if !askClosePrevious() {
		notifyExisting(className, wndTitle, wmInstanceShow)
		return nil, false
	}

	// User chose Yes: ask the first instance to close cleanly and wait for the lock.
	pid := notifyExisting(className, wndTitle, wmInstanceQuit)
	if h2, ok := waitForMutex(mutexName, 3*time.Second); ok {
		return startGuard(h2, className, wndTitle), true
	}

	// Fallback if the previous instance was frozen and didn't exit cleanly.
	if pid != 0 {
		terminateProcessByID(pid)
		if h2, ok := waitForMutex(mutexName, 2*time.Second); ok {
			return startGuard(h2, className, wndTitle), true
		}
	}

	return nil, false
}

func tryCreateMutex(name string) (windows.Handle, bool, error) {
	namePtr, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return 0, false, err
	}
	h, err := windows.CreateMutex(nil, false, namePtr)
	if err == windows.ERROR_ALREADY_EXISTS {
		return h, true, nil
	}
	if err != nil {
		return 0, false, err
	}
	return h, false, nil
}

func waitForMutex(name string, timeout time.Duration) (windows.Handle, bool) {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		h, alreadyRunning, err := tryCreateMutex(name)
		if err == nil && !alreadyRunning {
			return h, true
		}
		if h != 0 {
			_ = windows.CloseHandle(h)
		}
		time.Sleep(50 * time.Millisecond)
	}
	return 0, false
}

func promptClosePrevious(lang string) bool {
	title := "RuneBuilder"
	body := "RuneBuilder ya está abierto.\n\n¿Quieres cerrar la primera ventana y abrir esta?\n\n• Sí: cierra la ventana anterior y abre una nueva.\n• No: mantiene la ventana anterior y la trae al frente."
	if lang == "en_US" {
		body = "RuneBuilder is already running.\n\nDo you want to close the first window and open this one?\n\n• Yes: closes the previous window and opens a new one.\n• No: keeps the previous window and brings it to the front."
	}

	titlePtr, _ := windows.UTF16PtrFromString(title)
	bodyPtr, _ := windows.UTF16PtrFromString(body)
	ret, _, _ := procMessageBoxW.Call(
		0,
		uintptr(unsafe.Pointer(bodyPtr)),
		uintptr(unsafe.Pointer(titlePtr)),
		mbYesNo|mbIconQuestion|mbSetForeground|mbTopMost,
	)
	return ret == idYes
}

func notifyExisting(className, wndTitle string, message uint32) uint32 {
	classPtr, _ := windows.UTF16PtrFromString(className)
	titlePtr, _ := windows.UTF16PtrFromString(wndTitle)

	// Retry briefly in case the first instance just started and is creating its control window.
	var hwnd uintptr
	for i := 0; i < 20; i++ {
		hwnd, _, _ = procFindWindowW.Call(
			uintptr(unsafe.Pointer(classPtr)),
			uintptr(unsafe.Pointer(titlePtr)),
		)
		if hwnd != 0 {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if hwnd == 0 {
		return 0
	}

	var pid uint32
	procGetWindowThreadProcID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if pid != 0 && message == wmInstanceShow {
		procAllowSetForegroundWnd.Call(uintptr(pid))
	}
	procPostMessageW.Call(hwnd, uintptr(message), 0, 0)
	return pid
}

func terminateProcessByID(pid uint32) {
	if pid == 0 {
		return
	}
	h, err := windows.OpenProcess(windows.PROCESS_TERMINATE|windows.SYNCHRONIZE, false, pid)
	if err != nil {
		return
	}
	defer windows.CloseHandle(h)
	_ = windows.TerminateProcess(h, 0)
	_, _ = windows.WaitForSingleObject(h, 1500)
}

// BringWindowToFront restores and focuses a top-level window matching the given title.
func BringWindowToFront(windowTitle string) {
	titlePtr, err := windows.UTF16PtrFromString(windowTitle)
	if err != nil {
		return
	}
	hwnd, _, _ := procFindWindowW.Call(0, uintptr(unsafe.Pointer(titlePtr)))
	if hwnd == 0 {
		return
	}
	iconic, _, _ := procIsIconic.Call(hwnd)
	if iconic != 0 {
		procShowWindow.Call(hwnd, swRestore)
	}
	procSetForegroundWindow.Call(hwnd)
}

func startGuard(mutexHandle windows.Handle, className, wndTitle string) *Guard {
	g := &Guard{
		mutexHandle: mutexHandle,
		ready:       make(chan struct{}),
		done:        make(chan struct{}),
	}
	go g.runMessageLoop(className, wndTitle)
	<-g.ready
	return g
}

// SetCallbacks attaches the UI show and quit callbacks once Wails starts up.
func (g *Guard) SetCallbacks(onShow, onQuit func()) {
	if g == nil {
		return
	}
	g.mu.Lock()
	g.onShow = onShow
	g.onQuit = onQuit
	pendingQuit := g.pendingQuit
	pendingShow := g.pendingShow
	g.pendingQuit = false
	g.pendingShow = false
	g.mu.Unlock()

	if pendingQuit && onQuit != nil {
		go onQuit()
		return
	}
	if pendingShow && onShow != nil {
		go onShow()
	}
}

// Close destroys the IPC control window and releases the single-instance mutex.
func (g *Guard) Close() {
	if g == nil {
		return
	}
	g.mu.Lock()
	if g.closed {
		g.mu.Unlock()
		return
	}
	g.closed = true
	hwnd := g.hwnd
	handle := g.mutexHandle
	g.mutexHandle = 0
	g.mu.Unlock()

	if hwnd != 0 {
		procPostMessageW.Call(hwnd, wmInstanceClose, 0, 0)
		select {
		case <-g.done:
		case <-time.After(500 * time.Millisecond):
		}
	}
	if handle != 0 {
		_ = windows.CloseHandle(handle)
	}
}

func (g *Guard) runMessageLoop(className, wndTitle string) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer close(g.done)

	hInst, _, _ := procGetModuleHandleW.Call(0)
	classPtr, _ := windows.UTF16PtrFromString(className)
	titlePtr, _ := windows.UTF16PtrFromString(wndTitle)

	wc := wndClassEx{
		Size:      uint32(unsafe.Sizeof(wndClassEx{})),
		WndProc:   syscall.NewCallback(instanceWndProc),
		Instance:  hInst,
		ClassName: classPtr,
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	hwnd, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(classPtr)),
		uintptr(unsafe.Pointer(titlePtr)),
		0,
		0, 0, 0, 0,
		0, 0, hInst, 0,
	)

	if hwnd != 0 {
		g.mu.Lock()
		g.hwnd = hwnd
		g.mu.Unlock()

		guardsMu.Lock()
		guards[hwnd] = g
		guardsMu.Unlock()
	}
	close(g.ready)

	if hwnd == 0 {
		return
	}

	defer func() {
		guardsMu.Lock()
		delete(guards, hwnd)
		guardsMu.Unlock()
	}()

	var msg msgStruct
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}
}

func instanceWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case wmInstanceShow:
		guardsMu.RLock()
		g := guards[hwnd]
		guardsMu.RUnlock()
		if g != nil {
			g.mu.Lock()
			cb := g.onShow
			if cb == nil {
				g.pendingShow = true
			}
			g.mu.Unlock()
			if cb != nil {
				go cb()
			}
		}
		return 0
	case wmInstanceQuit:
		guardsMu.RLock()
		g := guards[hwnd]
		guardsMu.RUnlock()
		if g != nil {
			g.mu.Lock()
			cb := g.onQuit
			if cb == nil {
				g.pendingQuit = true
			}
			g.mu.Unlock()
			if cb != nil {
				go cb()
			}
		}
		return 0
	case wmInstanceClose:
		procDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		procPostQuitMessage.Call(0)
		return 0
	}
	ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return ret
}
