package mobile

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/platform"
	"github.com/sixnineone/meui/widgets"
)

// stubDeepLinks is a platform.DeepLinks with a fixed initial URI.
type stubDeepLinks struct{ initial string }

func (s *stubDeepLinks) Initial() string            { return s.initial }
func (s *stubDeepLinks) OnLink(func(string)) func() { return func() {} }

func TestColdStartDeepLinkDeliveredAfterRestore(t *testing.T) {
	dir := pointAppDataAt(t)
	_ = os.MkdirAll(filepath.Join(dir, "coldapp"), 0o755)

	// Seed persisted state: a text field holding "restored".
	win1 := meui.NewWindow()
	tf1 := widgets.NewTextField()
	tf1.SetText("restored")
	win1.AddChild(tf1)
	s1 := NewShell()
	s1.EnableStatePersistence("coldapp")
	s1.window = win1
	s1.SaveStateNow()

	// Cold start: fresh tree + initial link. The handler must observe
	// the restored field text (restore ran first) and fire once.
	win2 := meui.NewWindow()
	tf2 := widgets.NewTextField()
	win2.AddChild(tf2)
	shell := NewShell()
	shell.EnableStatePersistence("coldapp")
	var gotURL, gotText string
	shell.OnDeepLink = func(url string) {
		gotURL = url
		gotText = tf2.Text // captured at delivery time
	}
	svc := &Services{DeepLinks: &stubDeepLinks{initial: "coldapp://item/42"}}
	shell.SetServices(svc)
	shell.window = win2
	shell.restorePersistedState()
	if gotURL != "" {
		t.Fatal("link must not deliver before Bind's ordered step")
	}
	// Bind's ordered step (restore already ran above).
	shell.deliverInitialDeepLink()
	if gotURL != "coldapp://item/42" {
		t.Fatalf("gotURL=%q", gotURL)
	}
	if gotText != "restored" {
		t.Fatalf("handler saw text=%q, want restored state applied first", gotText)
	}
	// Second delivery attempt must not replay.
	gotURL = ""
	shell.deliverInitialDeepLink()
	if gotURL != "" {
		t.Fatalf("initial link replayed on re-Bind: %q", gotURL)
	}
	_ = platform.LifecycleActive
}
