//go:build windows

package hotkey

import (
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	wmDestroy     = 0x0002
	wmHotkey      = 0x0312
	wmApp         = 0x8000
	wmUpdateKey   = wmApp + 30
	wmShutdownKey = wmApp + 31

	hotkeyID = 1

	modAlt      = 0x0001
	modControl  = 0x0002
	modShift    = 0x0004
	modNoRepeat = 0x4000

	vkShift   = 0x10
	vkControl = 0x11
	vkMenu    = 0x12 // Alt
	vkX       = 0x58
	vkF9      = 0x78

	hwndTopMost   = ^uintptr(0) // (HWND)-1
	swpNoSize     = 0x0001
	swpNoMove     = 0x0002
	swpShowWindow = 0x0040
	swShow        = 5
	swRestore     = 9
)

var (
	user32                       = windows.NewLazySystemDLL("user32.dll")
	kernel32                     = windows.NewLazySystemDLL("kernel32.dll")
	procRegisterClassExW         = user32.NewProc("RegisterClassExW")
	procCreateWindowExW          = user32.NewProc("CreateWindowExW")
	procDefWindowProcW           = user32.NewProc("DefWindowProcW")
	procGetMessageW              = user32.NewProc("GetMessageW")
	procTranslateMessage         = user32.NewProc("TranslateMessage")
	procDispatchMessageW         = user32.NewProc("DispatchMessageW")
	procPostMessageW             = user32.NewProc("PostMessageW")
	procPostQuitMessage          = user32.NewProc("PostQuitMessage")
	procDestroyWindow            = user32.NewProc("DestroyWindow")
	procFindWindowW              = user32.NewProc("FindWindowW")
	procRegisterHotKey           = user32.NewProc("RegisterHotKey")
	procUnregisterHotKey         = user32.NewProc("UnregisterHotKey")
	procGetAsyncKeyState         = user32.NewProc("GetAsyncKeyState")
	procGetForegroundWindow      = user32.NewProc("GetForegroundWindow")
	procSetForegroundWindow      = user32.NewProc("SetForegroundWindow")
	procBringWindowToTop         = user32.NewProc("BringWindowToTop")
	procSetWindowPos             = user32.NewProc("SetWindowPos")
	procShowWindow               = user32.NewProc("ShowWindow")
	procIsIconic                 = user32.NewProc("IsIconic")
	procIsWindow                 = user32.NewProc("IsWindow")
	procGetWindowThreadProcessId = user32.NewProc("GetWindowThreadProcessId")
	procAttachThreadInput        = user32.NewProc("AttachThreadInput")
	procGetModuleHandleW         = kernel32.NewProc("GetModuleHandleW")
	procGetCurrentThreadId       = kernel32.NewProc("GetCurrentThreadId")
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

// Manager listens for a configured overlay hotkey using Windows RegisterHotKey
// plus a lightweight GetAsyncKeyState fallback while active so games that swallow
// WM_HOTKEY (such as League of Legends in borderless mode) still trigger reliably,
// without using keyboard hooks or touching the game process.
type Manager struct {
	mu          sync.Mutex
	hwnd        uintptr
	ready       chan struct{}
	stopPoll    chan struct{}
	closed      bool
	enabled     bool
	combo       string
	registered  bool
	lastTrigger time.Time
	onTriggered func()
}

var (
	managersMu sync.RWMutex
	managers   = map[uintptr]*Manager{}
)

func Start(onTriggered func()) *Manager {
	m := &Manager{
		ready:       make(chan struct{}),
		stopPoll:    make(chan struct{}),
		onTriggered: onTriggered,
	}
	go m.run()
	<-m.ready
	go m.pollKeyStateLoop()
	return m
}

// Update enables/disables or changes the registered hotkey combo.
func (m *Manager) Update(enabled bool, combo string) {
	if m == nil {
		return
	}
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return
	}
	m.enabled = enabled
	m.combo = combo
	hwnd := m.hwnd
	m.mu.Unlock()

	if hwnd != 0 {
		procPostMessageW.Call(hwnd, wmUpdateKey, 0, 0)
	}
}

func (m *Manager) Stop() {
	if m == nil {
		return
	}
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return
	}
	m.closed = true
	hwnd := m.hwnd
	close(m.stopPoll)
	m.mu.Unlock()

	if hwnd != 0 {
		procPostMessageW.Call(hwnd, wmShutdownKey, 0, 0)
	}
}

func (m *Manager) triggerDebounced() {
	m.mu.Lock()
	now := time.Now()
	if now.Sub(m.lastTrigger) < 350*time.Millisecond {
		m.mu.Unlock()
		return
	}
	m.lastTrigger = now
	cb := m.onTriggered
	m.mu.Unlock()

	if cb != nil {
		go cb()
	}
}

func isKeyDown(vk uint32) bool {
	ret, _, _ := procGetAsyncKeyState.Call(uintptr(vk))
	return (ret & 0x8000) != 0
}

func isComboCurrentlyPressed(combo string) bool {
	switch strings.ToLower(strings.TrimSpace(combo)) {
	case "alt+x":
		return isKeyDown(vkMenu) && isKeyDown(vkX) && !isKeyDown(vkControl)
	case "ctrl+shift+x":
		return isKeyDown(vkControl) && isKeyDown(vkShift) && isKeyDown(vkX) && !isKeyDown(vkMenu)
	case "f9":
		return isKeyDown(vkF9) && !isKeyDown(vkControl) && !isKeyDown(vkMenu)
	default: // Ctrl+X
		return isKeyDown(vkControl) && isKeyDown(vkX) && !isKeyDown(vkMenu) && !isKeyDown(vkShift)
	}
}

func (m *Manager) pollKeyStateLoop() {
	ticker := time.NewTicker(35 * time.Millisecond)
	defer ticker.Stop()

	wasPressed := false
	for {
		select {
		case <-m.stopPoll:
			return
		case <-ticker.C:
			m.mu.Lock()
			enabled := m.enabled
			combo := m.combo
			m.mu.Unlock()

			if !enabled {
				wasPressed = false
				continue
			}

			pressed := isComboCurrentlyPressed(combo)
			if pressed && !wasPressed {
				m.triggerDebounced()
			}
			wasPressed = pressed
		}
	}
}

func GetForegroundWindow() uintptr {
	hwnd, _, _ := procGetForegroundWindow.Call()
	return hwnd
}

func RestoreForegroundWindow(hwnd uintptr) {
	if hwnd == 0 {
		return
	}
	valid, _, _ := procIsWindow.Call(hwnd)
	if valid == 0 {
		return
	}
	fg, _, _ := procGetForegroundWindow.Call()
	curTid, _, _ := procGetCurrentThreadId.Call()
	var fgTid uintptr
	if fg != 0 && fg != hwnd {
		fgTid, _, _ = procGetWindowThreadProcessId.Call(fg, 0)
	}
	attached := false
	if fgTid != 0 && fgTid != curTid {
		ret, _, _ := procAttachThreadInput.Call(curTid, fgTid, 1)
		attached = ret != 0
	}
	procSetForegroundWindow.Call(hwnd)
	if attached {
		procAttachThreadInput.Call(curTid, fgTid, 0)
	}
}

// IsLeagueGameRunning checks whether the League of Legends game client window
// is currently open (works in Practice Tool and even if the LCU client closed during game).
func IsLeagueGameRunning() bool {
	titlePtr, err := windows.UTF16PtrFromString("League of Legends (TM) Client")
	if err != nil {
		return false
	}
	hwnd, _, _ := procFindWindowW.Call(0, uintptr(unsafe.Pointer(titlePtr)))
	return hwnd != 0
}

// FocusLeagueGame restores keyboard/mouse focus directly to the League of Legends game window.
func FocusLeagueGame() {
	titlePtr, err := windows.UTF16PtrFromString("League of Legends (TM) Client")
	if err != nil {
		return
	}
	hwnd, _, _ := procFindWindowW.Call(0, uintptr(unsafe.Pointer(titlePtr)))
	if hwnd != 0 {
		RestoreForegroundWindow(hwnd)
	}
}

// ForceTopMost ensures the overlay window is visible and focused above borderless game windows.
func ForceTopMost(windowTitle string) {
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
	} else {
		procShowWindow.Call(hwnd, swShow)
	}

	fg, _, _ := procGetForegroundWindow.Call()
	curTid, _, _ := procGetCurrentThreadId.Call()
	var fgTid uintptr
	if fg != 0 && fg != hwnd {
		fgTid, _, _ = procGetWindowThreadProcessId.Call(fg, 0)
	}
	attached := false
	if fgTid != 0 && fgTid != curTid {
		ret, _, _ := procAttachThreadInput.Call(curTid, fgTid, 1)
		attached = ret != 0
	}

	procSetWindowPos.Call(hwnd, hwndTopMost, 0, 0, 0, 0, swpNoMove|swpNoSize|swpShowWindow)
	procBringWindowToTop.Call(hwnd)
	procSetForegroundWindow.Call(hwnd)

	if attached {
		procAttachThreadInput.Call(curTid, fgTid, 0)
	}
}

func parseCombo(combo string) (uint32, uint32) {
	switch strings.ToLower(strings.TrimSpace(combo)) {
	case "alt+x":
		return modAlt | modNoRepeat, vkX
	case "ctrl+shift+x":
		return modControl | modShift | modNoRepeat, vkX
	case "f9":
		return modNoRepeat, vkF9
	default:
		return modControl | modNoRepeat, vkX
	}
}

func (m *Manager) applyRegistrationOnThread(hwnd uintptr) {
	m.mu.Lock()
	enabled := m.enabled
	combo := m.combo
	wasRegistered := m.registered
	m.mu.Unlock()

	if wasRegistered {
		procUnregisterHotKey.Call(hwnd, hotkeyID)
		m.mu.Lock()
		m.registered = false
		m.mu.Unlock()
	}

	if !enabled {
		return
	}

	mods, vk := parseCombo(combo)
	ret, _, _ := procRegisterHotKey.Call(hwnd, hotkeyID, uintptr(mods), uintptr(vk))
	if ret != 0 {
		m.mu.Lock()
		m.registered = true
		m.mu.Unlock()
	}
}

func (m *Manager) run() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	hInst, _, _ := procGetModuleHandleW.Call(0)
	className, _ := windows.UTF16PtrFromString("RuneBuilderHotkeyWindowClass")
	wndName, _ := windows.UTF16PtrFromString("RuneBuilderHotkey")

	wc := wndClassEx{
		Size:      uint32(unsafe.Sizeof(wndClassEx{})),
		WndProc:   syscall.NewCallback(hotkeyWndProc),
		Instance:  hInst,
		ClassName: className,
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	hwnd, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(wndName)),
		0,
		0, 0, 0, 0,
		0, 0, hInst, 0,
	)

	if hwnd != 0 {
		m.mu.Lock()
		m.hwnd = hwnd
		m.mu.Unlock()

		managersMu.Lock()
		managers[hwnd] = m
		managersMu.Unlock()
	}
	close(m.ready)

	if hwnd == 0 {
		return
	}

	defer func() {
		procUnregisterHotKey.Call(hwnd, hotkeyID)
		managersMu.Lock()
		delete(managers, hwnd)
		managersMu.Unlock()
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

func hotkeyWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case wmUpdateKey:
		managersMu.RLock()
		m := managers[hwnd]
		managersMu.RUnlock()
		if m != nil {
			m.applyRegistrationOnThread(hwnd)
		}
		return 0
	case wmHotkey:
		if wParam == hotkeyID {
			managersMu.RLock()
			m := managers[hwnd]
			managersMu.RUnlock()
			if m != nil {
				m.triggerDebounced()
			}
		}
		return 0
	case wmShutdownKey:
		procUnregisterHotKey.Call(hwnd, hotkeyID)
		procDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		procPostQuitMessage.Call(0)
		return 0
	}
	ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return ret
}
