package mobile

import (
	"os"
	"path/filepath"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/platform"
)

// ---------------------------------------------------------------------------
// STATE-1 host persistence for the mobile shell.
//
// EnableStatePersistence(appID) turns on automatic save/restore of the
// bound window's widget state (text fields, scroll positions, toggles,
// selected tabs…) across process death:
//
//   - Restore runs in Bind (after services attach): the saved envelope
//     in the app-data dir is applied by tree path before first paint.
//   - Save runs on lifecycle background — the last reliable moment
//     before the OS may kill the process (Android) — plus an explicit
//     SaveStateNow() for apps that want checkpoint-on-demand.
//
// Storage is a single JSON file (meui-state.json) in the platform
// app-data dir, so desktop and Android share the path. Failures are
// silent by design (persistence must never crash the UI); callers who
// care can use meui's envelope API directly.
// ---------------------------------------------------------------------------

// stateFileName is the persisted-state file inside the app-data dir.
const stateFileName = "meui-state.json"

// EnableStatePersistence turns on automatic widget-state persistence
// for this shell under the given app id (the AppDataDir key). Call
// before Bind. Safe to call on desktop (stores under the user config
// dir) and a no-op until Bind attaches a window.
func (s *Shell) EnableStatePersistence(appID string) *Shell {
	s.stateAppID = appID
	return s
}

// SaveStateNow snapshots the bound windows' state to disk immediately.
// No-op when persistence is not enabled or no window is bound. With
// more than one bound window the multi-window envelope is written;
// a single bound window keeps the legacy single-envelope format.
func (s *Shell) SaveStateNow() {
	if s.stateAppID == "" || s.window == nil {
		return
	}
	var data []byte
	var err error
	if len(s.boundWindows) > 0 {
		windows := map[string]*meui.Window{"main": s.window}
		for id, w := range s.boundWindows {
			windows[id] = w
		}
		data, err = meui.MarshalPersistedMulti(meui.SnapshotMulti(s.stateAppID, windows))
	} else {
		env := s.window.SnapshotPersisted(s.stateAppID)
		data, err = meui.MarshalPersistedState(env)
	}
	if err != nil {
		return
	}
	dir, err := platform.AppDataDir(s.stateAppID)
	if err != nil {
		return
	}
	path := dir.DisplayPath()
	if path == "" {
		return
	}
	_ = os.WriteFile(filepath.Join(path, stateFileName), data, 0o644)
}

// restorePersistedState loads and applies any saved envelope. Called
// from Bind after the window is attached.
func (s *Shell) restorePersistedState() {
	if s.stateAppID == "" || s.window == nil {
		return
	}
	dir, err := platform.AppDataDir(s.stateAppID)
	if err != nil {
		return
	}
	path := dir.DisplayPath()
	if path == "" {
		return
	}
	data, err := os.ReadFile(filepath.Join(path, stateFileName))
	if err != nil {
		return // first launch: nothing saved yet
	}
	// Multi-window envelope first (written when >1 window bound);
	// fall back to the legacy single-window envelope.
	if multi, merr := meui.UnmarshalPersistedMulti(data); merr == nil && len(multi.Windows) > 0 {
		windows := map[string]*meui.Window{"main": s.window}
		for id, w := range s.boundWindows {
			windows[id] = w
		}
		_, _ = multi.RestoreMulti(windows, s.stateAppID)
		return
	}
	env, err := meui.UnmarshalPersistedState(data)
	if err != nil {
		return // corrupt/foreign version: start fresh, never crash
	}
	_, _ = s.window.RestorePersisted(env, s.stateAppID)
}

// BindWindow registers an additional window (stable app-supplied ID)
// for multi-window persistence and restores its saved slice (if
// any) before first paint. Call after App.AddWindow, like Bind.
// The primary window bound via Bind is persisted under ID "main";
// the first SaveStateNow after any BindWindow writes the
// multi-window envelope.
func (s *Shell) BindWindow(id string, w platform.Window, root *meui.Window) {
	if w == nil || root == nil || id == "" || id == "main" {
		return
	}
	if s.boundWindows == nil {
		s.boundWindows = map[string]*meui.Window{}
	}
	s.boundWindows[id] = root
	root.SetOnBack(func() bool {
		if s.OnBack != nil && s.OnBack() {
			return true
		}
		return s.Back()
	})
	// Restore this window's slice from the saved multi envelope.
	if s.stateAppID == "" {
		return
	}
	dir, err := platform.AppDataDir(s.stateAppID)
	if err != nil {
		return
	}
	path := dir.DisplayPath()
	if path == "" {
		return
	}
	data, err := os.ReadFile(filepath.Join(path, stateFileName))
	if err != nil {
		return
	}
	if multi, merr := meui.UnmarshalPersistedMulti(data); merr == nil {
		if env, ok := multi.Windows[id]; ok {
			_, _ = root.RestorePersisted(env, s.stateAppID)
		}
	}
}
