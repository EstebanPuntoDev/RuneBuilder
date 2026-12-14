//go:build windows

package singleinstance

import (
	"fmt"
	"testing"
	"time"
)

func TestSingleInstanceKeepFirstAndShow(t *testing.T) {
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	mutexName := "Local\\RuneBuilder_Test_Keep_" + suffix
	className := "RuneBuilderTestKeepClass_" + suffix
	wndTitle := "RuneBuilderTestKeepWnd_" + suffix

	g1, ok := acquireOrPromptNamed(mutexName, className, wndTitle, func() bool {
		t.Fatal("first instance should not prompt")
		return false
	})
	if !ok || g1 == nil {
		t.Fatal("expected first instance to acquire lock")
	}
	defer g1.Close()

	shown := make(chan struct{}, 1)
	g1.SetCallbacks(func() {
		shown <- struct{}{}
	}, func() {
		t.Error("first instance should not receive quit when user answers No")
	})

	prompted := false
	g2, ok2 := acquireOrPromptNamed(mutexName, className, wndTitle, func() bool {
		prompted = true
		return false // User answers "No"
	})
	if !prompted {
		t.Fatal("expected second instance to prompt user")
	}
	if ok2 || g2 != nil {
		t.Fatal("expected second instance to abort when user answers No")
	}

	select {
	case <-shown:
	case <-time.After(2 * time.Second):
		t.Fatal("expected first instance to receive show notification")
	}
}

func TestSingleInstanceCloseFirstAndTakeOver(t *testing.T) {
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	mutexName := "Local\\RuneBuilder_Test_Takeover_" + suffix
	className := "RuneBuilderTestTakeoverClass_" + suffix
	wndTitle := "RuneBuilderTestTakeoverWnd_" + suffix

	g1, ok := acquireOrPromptNamed(mutexName, className, wndTitle, func() bool {
		t.Fatal("first instance should not prompt")
		return false
	})
	if !ok || g1 == nil {
		t.Fatal("expected first instance to acquire lock")
	}

	quitReceived := make(chan struct{}, 1)
	g1.SetCallbacks(nil, func() {
		quitReceived <- struct{}{}
		g1.Close()
	})

	g2, ok2 := acquireOrPromptNamed(mutexName, className, wndTitle, func() bool {
		return true // User answers "Yes" to close the first instance
	})
	if !ok2 || g2 == nil {
		t.Fatal("expected second instance to acquire lock after closing first")
	}
	defer g2.Close()

	select {
	case <-quitReceived:
	case <-time.After(2 * time.Second):
		t.Fatal("expected first instance to receive quit notification")
	}
}
