package mobile

import (
	"testing"

	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
)

func platformAccessibilityRect() graphics.Rect { return graphics.NewRect(0, 0, 10, 10) }

type fakeA11y struct {
	nodes []platform.AccessibilityNode
	subs  []func(string)
}

func (f *fakeA11y) Enabled() bool                                 { return true }
func (f *fakeA11y) Announce(string) error                         { return nil }
func (f *fakeA11y) SetNodes(n []platform.AccessibilityNode) error { f.nodes = n; return nil }
func (f *fakeA11y) OnAction(fn func(string)) func() {
	f.subs = append(f.subs, fn)
	return func() {}
}

func TestShellPublishesAccessibilityNavigation(t *testing.T) {
	s := build(t, Android, 360, 640, platform.Insets{})
	a := &fakeA11y{}
	s.SetServices(&Services{Accessibility: a})
	if len(a.nodes) == 0 {
		t.Fatal("no accessibility nodes published")
	}
	var sawTab bool
	for _, n := range a.nodes {
		if n.ID == "nav:1" {
			sawTab = true
		}
	}
	if !sawTab {
		t.Fatalf("nodes = %+v, want nav:1", a.nodes)
	}
	for _, fn := range a.subs {
		fn("nav:1")
	}
	if s.Current() != 1 {
		t.Fatalf("current = %d, want 1", s.Current())
	}
}

func TestShellAppOwnedAccessibilityNodes(t *testing.T) {
	s := build(t, Android, 360, 640, platform.Insets{})
	a := &fakeA11y{}
	var clicked string
	s.AccessibilityNodes = func() []platform.AccessibilityNode {
		return []platform.AccessibilityNode{{ID: "app:card", Label: "Portfolio card", Role: "button", Clickable: true, Bounds: platformAccessibilityRect()}}
	}
	s.OnAccessibilityAction = func(id string) bool { clicked = id; return true }
	s.SetServices(&Services{Accessibility: a})
	var saw bool
	for _, n := range a.nodes {
		if n.ID == "app:card" {
			saw = true
		}
	}
	if !saw {
		t.Fatalf("app node missing from %+v", a.nodes)
	}
	for _, fn := range a.subs {
		fn("app:card")
	}
	if clicked != "app:card" {
		t.Fatalf("clicked = %q", clicked)
	}
}
