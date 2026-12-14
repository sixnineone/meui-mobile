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

// SaveStateNow snapshots the bound window's state to disk immediately.
// No-op when persistence is not enabled or no window is bound.
func (s *Shell) SaveStateNow() {
	if s.stateAppID == "" || s.window == nil {
		return
	}
	env := s.window.SnapshotPersisted(s.stateAppID)
	data, err := meui.MarshalPersistedState(env)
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
	env, err := meui.UnmarshalPersistedState(data)
	if err != nil {
		return // corrupt/foreign version: start fresh, never crash
	}
	_, _ = s.window.RestorePersisted(env, s.stateAppID)
}
