# Changelog

## [0.5.2] — 2026-12-13

- Updated the module to `meui` v0.8.2 (delegate row-height parsing and
  per-paint row clipping/frame re-assertion, fixing overlapping cover art).


## [0.5.1] — 2026-12-13

- Updated the module to `meui` v0.8.1, and padded the Hummock Library/Up Next
  delegate rows (92/86px with separators) so cover art no longer bleeds
  between rows.


## [0.5.0] — 2026-12-13

- Hummock is now a real streaming media player: 15 Jamendo/Openverse audio
  tracks plus Sintel and Big Buck Bunny trailers from W3C/Blender (CC BY),
  with embedded cover art, in Library and Up Next model/delegate ListViews.
  Playback uses the new `meui v0.8.0` platform media player (Android
  MediaPlayer for audio, VideoView for video), with play/pause, seek,
  previous/next and live position/duration. See `tracks.go` for the
  per-track licences and attribution shown in the app's credits popup.

## [0.4.12] — 2026-12-09

- Updated the module to `meui` v0.7.3 (50% fling cap).

## [0.4.11] — 2026-12-09

- Updated the module to `meui` v0.7.2 (pause-safe fling).

## [0.4.10] — 2026-12-09

- Updated the module to `meui` v0.7.1 (cover-fitted Hummock viewport, no
  letterbox gutters).

## [0.4.9] — 2026-12-09

- Updated the module to `meui` v0.7.0 (delegate list views, capped flings,
  fitted-viewport background colour).

## [0.4.8] — 2026-12-09

- Removed the QML-drawn simulated status bar (clock, camera cutout, signal,
  battery) from all Hummock screens. System chrome belongs to the OS, not the
  app.

## [0.4.7] — 2026-12-09

- Hummock now calls `Window.SetViewportFit`: the fixed 390×844 QML design is
  uniformly scaled/centred in the real surface with 3px bottom breathing room.
- Updated the module to `meui` v0.6.6.

## [0.4.6] — 2026-12-07

- Reworked `examples/hummock` into a QML scene with real clickable cards,
  transport controls, tabs, queue rows and a popup for every control. Album art
  remains PNG assets; the layout and interaction are QML widgets.

## [0.4.5] — 2026-12-07

- Added `examples/hummock`, a custom-drawn music player with library, expanded
  player, now-playing and up-next states plus a 1800×923 montage.
- Updated the module to `meui` v0.5.90 and `meui-gl` v0.5.22.

## [0.1.0] — 2026-12-03

- Initial standalone release of the MeUI mobile shell.
- `MobileShell` / `MobilePage` QML types, registered by importing the module.
- Android/iOS idioms, bottom bar or tablet rail, FAB, snackbar, safe-area layout,
  keyboard avoidance and reveal, back handling, and sheet/action-sheet/alert/search
  helpers.
- The four-page `examples/phone` kitchen sink and importable `phoneapp`.
