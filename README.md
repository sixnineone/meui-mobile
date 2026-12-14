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

## Android readiness

Android is the supported mobile target. The table is deliberately blunt: **Ready**
means a working Android path exists, **Partial** means it works but has a material
limitation, and **Not yet** means there is no Android implementation.

| Area | Status | Notes |
|---|---|---|
| Shell, pages, app bar/large title, FAB, snackbar | **Ready** | Android and iOS idioms; bottom bar or tablet rail |
| Safe area, inset handling, density | **Ready** | Logical coordinates at 411×914 on a 1080×2400 phone |
| Keyboard / IME avoidance | **Ready** | Focus-driven; page and bar lift above the keyboard |
| APK build | **Ready** | `meui new --ui mobile` + `meui apk`; no Gradle |
| Text input, mouse, touch, back key | **Ready** | Touch drives the same widgets as mouse |
| Clipboard (text) | **Ready** | Through SDL |
| Power, battery, charging | **Ready** | Through SDL |
| System theme query | **Ready** | Query only; no change stream yet |
| App lifecycle | **Ready** | Background/foreground/low-memory through the Activity and `mobile.Services` |
| Orientation | **Ready** | Query plus change events; `Screen` can lock orientation |
| Device / OS / locale info | **Ready** | Manufacturer, model, OS, locale, app id/version |
| Permissions | **Ready** | API-level mapping, not-determined, rationale, notification fallback |
| Connectivity | **Ready** | Online, metered, transport, and change events |
| Share | **Ready** | Text/URL and one `content://` file |
| Notifications | **Ready** | Channels, importance, actions, deep-link data, cancel; local only |
| Location | **Ready** | Last-known, foreground stream and a foreground-service background stream; permissions are the app's to request |
| Biometrics | **Partial** | Android prompt; iOS bridge not implemented |
| System bars | **Ready** | Visible by default; edge-to-edge on by default in `AddWindow`; appearance API |
| File picker and app data | **Ready** | SDL picker + ContentResolver read/write; `AppDataDir` on the app-private path |
| Sensors | **Ready** | Accelerometer, gyroscope, magnetometer, barometer, step counter; `SensorsWithRate` controls cadence |
| Haptics | **Ready** | Android predefined effects/strong fallback |
| Photo picker and camera | **Ready** | Android photo picker and FileProvider camera capture |
| Secure storage | **Ready** | Android Keystore AES/GCM |
| Keep awake | **Ready** | `Screen.SetKeepAwake` |
| Deep links / app links | **Ready** | `meui.json` links generate intent filters; delivered through `mobile.Services` |
| Audio | **Ready** | Signed 16-bit PCM playback and microphone capture; no decoder/mixer |
| Accessibility | **Partial** | Shell navigation and app-published nodes are exposed; arbitrary GL content still needs labels |
| Push notifications | **App-owned** | Local transport and deep links are framework; FCM/APNs stay in the app |
| Back stack | **Ready** | `PushPage`/`Back` history in addition to tab fallback |
| iOS device integration | **Build-verified, runtime unverified** | `sixnineone/meui-ios` builds the c-archive, SDL3 xcframework and Xcode app in CI. Simulator install/launch was reached; the launch crash is fixed but the fixed run is blocked on GitHub macOS runner scheduling. Device services are still partial |

The detailed evidence and sequencing live in the core
[mobile feature-set assessment](https://github.com/sixnineone/meui/blob/main/docs/mobile-featureset.md).

## Push notifications are app-owned

The shell transports local notifications and their deep-link payloads. Remote
push is deliberately not an abstraction: FCM and APNs require provider
credentials, a server, token rotation and per-app consent, and a
lowest-common-denominator wrapper would hide the part that actually fails. Add
the provider SDK to the app, register the token with your backend, and hand the
received payload to the same `mobile.Services.OnDeepLink` route used by normal

## Install

```sh
go get github.com/sixnineone/meui-mobile@v0.5.4
```

Go 1.25 or later. The module depends on `github.com/sixnineone/meui` v0.9.16 and `github.com/sixnineone/meui-gl` v0.5.40. Current release: v0.5.4.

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

## Hummock

[`examples/hummock`](examples/hummock) is the all-QML showcase: a music player
built from QML Rectangles, Texts, Images and clickable regions. Every card and
control opens a popup or navigates, and the same scene is used on both idioms
and on desktop.

```sh
go run ./examples/hummock
go run ./examples/hummock -montage -shot hummock-states.png
```

![Hummock states](examples/hummock/screens/montage.png)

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
- `Shell.AddChild(*Page)`, `ShowPage`, `PushPage`, `Back`, `Pages`, `Current`, `HistoryDepth`.
- `Shell.Bind(platform.Window, *meui.Window, ...*mobile.Services)` — connect size, insets, keyboard; optional services add lifecycle, orientation and deep links.
- `Shell.SetCompactWidth`, `SetSafeArea`, `SetKeyboardAvoidance`, `RevealFocused`.
- `mobile.NewServices(platform.App)`, `Services.OnLifecycle`, `InitialDeepLink`, `PickImage`, `CaptureImage`, `PlayPCM`, `RecordPCM`, `Announce`.
- `Shell.AccessibilityNodes` and `Shell.OnAccessibilityAction` — publish app-owned GL nodes and handle activation.
- `Shell.SetFABVisible`, `SetFABLabel`, `Toast`.
- `Shell.ShowSheet`, `ShowActionSheet`, `ShowAlert`, `ShowSearch`.
- `Page` — a destination with `title`, `label`, `icon` and children.

## Status

**v0.5.4** — current mobile shell release. It depends on core v0.9.16 and the
GL adapter v0.5.40; the Android host is `meui-android` v0.2.2. The `mobile`
package in core remains a compatibility surface while consumers move.

## Licence

MIT — see [`LICENSE`](LICENSE).
