//go:build !windows

package hotkey

type Manager struct{}

func Start(onTriggered func()) *Manager { return &Manager{} }
func (m *Manager) Update(enabled bool, combo string) {}
func (m *Manager) Stop() {}
func GetForegroundWindow() uintptr { return 0 }
func RestoreForegroundWindow(hwnd uintptr) {}
func IsLeagueGameRunning() bool { return false }
func FocusLeagueGame() {}
func ForceTopMost(windowTitle string) {}
