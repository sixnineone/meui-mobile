# Hummock

A QML mobile music player. The screens are real QML `Rectangle`, `Text` and
`Image` widgets with `clickable` regions; the album art is a set of PNG assets.
The scene does not switch to Material or Cupertino widgets, so the same QML and
the same picture are used on iOS, Android and the desktop preview.

![Hummock states](screens/montage.png)

## Run

```sh
go run ./examples/hummock
go run ./examples/hummock -screen playing
go run ./examples/hummock -screen queue
```

The scene is a fixed-design fitted viewport (cover-fit, top-anchored):
authored coordinates are scaled over the real surface and stay clear of
the visible status bar by authored top margins — keep title offsets
small because Android shows its system bars by default.

Tap a card or any control to open a QML popup with that item's label. The mini
player opens Now Playing, **Up next** opens the queue, and the chevron returns
to the library. `-ui ios` and `-ui android` produce the same scene.

## Screenshots

```sh
go run ./examples/hummock -screen library -shot library.png
go run ./examples/hummock -screen expanded -shot expanded.png
go run ./examples/hummock -screen playing -shot playing.png
go run ./examples/hummock -screen queue -shot queue.png
go run ./examples/hummock -montage -shot hummock-states.png
```

Every card, tab, transport button, heart, seek row, queue row, drag handle and
**Up next** button has a click target. A click opens a popup:

![Popup](screens/popup.png)

| State | Image |
|---|---|
| Library | ![Library](screens/library.png) |
| Player transition | ![Player transition](screens/expanded.png) |
| Now playing | ![Playing](screens/playing.png) |
| Up next | ![Queue](screens/queue.png) |

## Files

- `hummock.qml` — the four screens and the popup.
- `app.go` — loads QML and cover assets, wires every click target.
- `covers/` — album artwork used by the QML `Image` widgets.
- `app_test.go` — parses the QML scene and drives the cards, tabs, player and
  queue through the same window-level pointer path as a user.
