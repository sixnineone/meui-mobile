# Hummock

A custom-drawn mobile music player. It is deliberately not a Material or
Cupertino widget tree: every background, album cover, waveform and control is
painted by MeUI on a 390×844 canvas. The same picture therefore renders on iOS,
Android, desktop and headless runs.

![Hummock states](screens/montage.png)

## Run

```sh
go run ./examples/hummock
go run ./examples/hummock -screen playing
go run ./examples/hummock -screen queue
```

`-ui ios` and `-ui android` produce the same pixels by design.

Tap the mini player to open the player, use the chevron to return to the
library, and tap **Up next** to open the queue.

## Screenshots

The four reference states can be rendered directly:

```sh
go run ./examples/hummock -screen library -shot library.png
go run ./examples/hummock -screen expanded -shot expanded.png
go run ./examples/hummock -screen playing -shot playing.png
go run ./examples/hummock -screen queue -shot queue.png
go run ./examples/hummock -montage -shot hummock-states.png
```

The montage is exactly 1800×923, matching the reference sheet;

| State | Image |
|---|---|
| Library | ![Library](screens/library.png) |
| Player transition | ![Player transition](screens/expanded.png) |
| Now playing | ![Now playing](screens/playing.png) |
| Up next | ![Up next](screens/queue.png) |

## Design notes

- The status bar and home indicator are part of the artwork, not platform
  chrome. They are intentionally simple and identical on both platforms.
- Album art is generated from a small set of reusable cover painters (orbit,
  arches, gears, stripes, dots, compass).
- Text is drawn on the same canvas as the shapes; the example does not switch
  to native labels or controls when the idiom changes.
