package mobile

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/platform"
	"github.com/sixnineone/meui/widgets"
)

// pointAppDataAt redirects platform.AppDataDir at a temp dir for the test.
func pointAppDataAt(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	platform.SetAppDataDir(func(app string) (platform.FileRef, error) {
		return platform.PathRef(filepath.Join(dir, app)), nil
	})
	t.Cleanup(func() { platform.SetAppDataDir(nil) })
	return dir
}

func TestShellStatePersistenceRoundTrip(t *testing.T) {
	root := pointAppDataAt(t)
	_ = os.MkdirAll(filepath.Join(root, "testapp"), 0o755)

	// First launch: fill a field, enable persistence, save.
	win := meui.NewWindow()
	tf := widgets.NewTextField()
	tf.SetText("persist me")
	tf.CursorPos = 4
	win.AddChild(tf)

	shell := NewShell()
	shell.EnableStatePersistence("testapp")
	shell.window = win
	shell.SaveStateNow()

	if _, err := os.Stat(filepath.Join(root, "testapp", stateFileName)); err != nil {
		t.Fatalf("state file not written: %v", err)
	}

	// Second launch: fresh tree, restore must re-apply.
	win2 := meui.NewWindow()
	tf2 := widgets.NewTextField()
	win2.AddChild(tf2)
	shell2 := NewShell()
	shell2.EnableStatePersistence("testapp")
	shell2.window = win2
	shell2.restorePersistedState()
	if tf2.Text != "persist me" || tf2.CursorPos != 4 {
		t.Fatalf("restored wrong: %q cursor=%d", tf2.Text, tf2.CursorPos)
	}
}

func TestShellStatePersistenceNoFileIsFreshStart(t *testing.T) {
	root := pointAppDataAt(t)
	_ = root
	win := meui.NewWindow()
	tf := widgets.NewTextField()
	win.AddChild(tf)
	shell := NewShell()
	shell.EnableStatePersistence("never-saved-app")
	shell.window = win
	shell.restorePersistedState() // must not panic or error visibly
	if tf.Text != "" {
		t.Fatalf("fresh field gained text: %q", tf.Text)
	}
}

// Multi-window (STATE-1): two bound windows persist under stable IDs
// in one envelope and each restores its own slice.
func TestShellMultiWindowStateRoundTrip(t *testing.T) {
	root := pointAppDataAt(t)
	_ = os.MkdirAll(filepath.Join(root, "testapp"), 0o755)

	winMain := meui.NewWindow()
	tfMain := widgets.NewTextField()
	tfMain.SetText("main text")
	winMain.AddChild(tfMain)
	winAlt := meui.NewWindow()
	tfAlt := widgets.NewTextField()
	tfAlt.SetText("alt text")
	winAlt.AddChild(tfAlt)

	shell := NewShell()
	shell.EnableStatePersistence("testapp")
	shell.window = winMain
	shell.boundWindows = map[string]*meui.Window{"alt": winAlt}
	shell.SaveStateNow()

	data, err := os.ReadFile(filepath.Join(root, "testapp", stateFileName))
	if err != nil {
		t.Fatalf("state file: %v", err)
	}
	if _, err := meui.UnmarshalPersistedMulti(data); err != nil {
		t.Fatalf("expected multi-window envelope: %v", err)
	}

	// Fresh trees: main restores via restorePersistedState (multi
	// path), alt via its registered slice.
	winMain2 := meui.NewWindow()
	tfMain2 := widgets.NewTextField()
	winMain2.AddChild(tfMain2)
	winAlt2 := meui.NewWindow()
	tfAlt2 := widgets.NewTextField()
	winAlt2.AddChild(tfAlt2)

	shell2 := NewShell()
	shell2.EnableStatePersistence("testapp")
	shell2.window = winMain2
	shell2.boundWindows = map[string]*meui.Window{"alt": winAlt2}
	shell2.restorePersistedState()
	if tfMain2.Text != "main text" {
		t.Fatalf("main restored %q, want %q", tfMain2.Text, "main text")
	}
	if tfAlt2.Text != "alt text" {
		t.Fatalf("alt restored %q, want %q", tfAlt2.Text, "alt text")
	}
}
