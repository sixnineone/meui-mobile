# MeUI Mobile

The reusable mobile shell for [MeUI](https://github.com/sixnineone/meui): Android
app bar or iOS large title, a bottom bar that becomes a tablet rail, FAB,
snackbar, safe-area layout, keyboard avoidance and the common presentations.

It is a widget, not a layout helper. A QML scene and a Go scene get the same
`MobileShell`/`MobilePage` API; the application supplies pages and behaviour and
never positions the shell.

## Features

- **Android and iOS idioms** from one scene — Material top app bar and FAB, or an
  iOS large title and grouped page.
- **Adaptive navigation** — bottom destinations on a phone, a navigation rail at
  tablet widths (`SetCompactWidth` controls the breakpoint).
- **Safe area and IME** — `Bind` tracks the platform window and insets, shrinks
  the page viewport for the keyboard, lifts the bar and can reveal the focused
  field.
- **Chrome** — FAB with label, snackbar, back handling, avatar/actions and
  prompt helpers for bottom sheets, action sheets, alerts and search.
- **QML or Go** — the same `MobileShell`/`MobilePage` types and the same
  `phoneapp` kitchen sink on the desktop or Android.

## Install

```sh
go get github.com/sixnineone/meui-mobile@v0.1.0
```

Go 1.25 or later. The module depends on `github.com/sixnineone/meui` v0.2.3.

## Use

QML scene:

```qml
Window {
  MobileShell {
    id: shell
    title: "Portfolio"
    style: "auto"

    MobilePage {
      title: "Portfolio"
      label: "Home"
      icon: "grid"
      ScrollView {
        // page content
      }
    }
  }
}
```

Go:

```go
import (
    "github.com/sixnineone/meui"
    "github.com/sixnineone/meui-mobile"
    "github.com/sixnineone/meui/view"
)

scene, err := view.Parse(qml, "web-light", 360, 640)
if err != nil { return err }

shell := scene.Get("shell").(*mobile.Shell)
shell.SetStyle(mobile.Android)
wnd, err := app.AddWindow(scene.Root, meui.WindowOptions{NoChrome: true})
if err != nil { return err }
shell.Bind(wnd, scene.Root)
```

Importing `meui-mobile` also registers the `MobileShell` and `MobilePage` QML
types; no separate registration call is needed.

## Example

The four-page kitchen sink lives in [`examples/phone`](examples/phone), with the
importable app in [`examples/phone/phoneapp`](examples/phone/phoneapp):

```sh
go run ./examples/phone
go run ./examples/phone -ui ios -dark
go run ./examples/phone -page 3
go run ./examples/phone -w 800 -h 900        # rail + wide cards
go run ./examples/phone -shot phone.png
```

It covers a portfolio page, search/watchlist, profile, and a Kit page with
buttons, selection controls, fields, swipe rows, pull-to-refresh, banner and
token swatches.

## Screenshots

| Android | iOS | Tablet rail | Kit |
|---|---|---|---|
| <img src="docs/screens/phone-android.png" width="230"> | <img src="docs/screens/phone-ios.png" width="230"> | <img src="docs/screens/phone-tablet-android.png" width="320"> | <img src="docs/screens/phone-android-kit.png" width="230"> |

| Dark | Bottom sheet | Actions | Explore |
|---|---|---|---|
| <img src="docs/screens/phone-android-dark.png" width="230"> | <img src="docs/screens/phone-android-sheet.png" width="230"> | <img src="docs/screens/phone-ios-actions.png" width="230"> | <img src="docs/screens/phone-android-explore.png" width="230"> |

## Android host

The shell is platform-neutral; the Android host supplies the SDL3/MeUI GL window
and passes it to `Bind`. The host owns edge-to-edge, system-bar appearance and
the APK. See the [MeUI Android build notes](https://github.com/sixnineone/meui-gl)
for the adapter side.

## API

- `mobile.Style` — `Auto`, `Android`, `IOS`; `Preset`, `ParseStyle`.
- `mobile.New(Options)` / `NewShell` — build a shell.
- `Shell.AddChild(*Page)`, `ShowPage`, `Back`, `Pages`, `Current`.
- `Shell.Bind(platform.Window, *meui.Window)` — connect size, insets, keyboard.
- `Shell.SetCompactWidth`, `SetSafeArea`, `SetKeyboardAvoidance`, `RevealFocused`.
- `Shell.SetFABVisible`, `SetFABLabel`, `Toast`.
- `Shell.ShowSheet`, `ShowActionSheet`, `ShowAlert`, `ShowSearch`.
- `Page` — a destination with `title`, `label`, `icon` and children.

## Status

**v0.1.0** — the mobile shell extracted from `meui` as its own module. The
`mobile` package in the core module remains for compatibility while consumers
move; new work belongs here.

## Licence

MIT — see [`LICENSE`](LICENSE).
