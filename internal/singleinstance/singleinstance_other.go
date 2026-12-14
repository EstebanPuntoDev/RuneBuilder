//go:build !windows

package singleinstance

type Guard struct{}

func AcquireOrPrompt(lang string) (*Guard, bool) {
	return &Guard{}, true
}

func BringWindowToFront(windowTitle string) {}

func (g *Guard) SetCallbacks(onShow, onQuit func()) {}

func (g *Guard) Close() {}
