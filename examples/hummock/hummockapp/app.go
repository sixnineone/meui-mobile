// Package hummockapp is the QML Hummock player.
//
// The scene is ordinary QML: Rectangles, Texts, Images and clickable regions.
// Album art arrives as PNG assets; the controls, cards and popups are widgets.
// Nothing switches to a native platform widget tree, so both mobile idioms use
// the same scene and the same picture.
package hummockapp

import (
	"embed"
	"fmt"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/view"
	"github.com/sixnineone/meui/widgets"
)

//go:embed hummock.qml covers/*.png
var assets embed.FS

type Screen int

const (
	Library Screen = iota
	Expanded
	Playing
	Queue
)

// App owns the parsed QML scene and its small amount of behaviour.
type App struct {
	Scene *view.Scene
	Root  *meui.Window

	liked   bool
	playing bool
}

// New builds the QML scene at a phone-sized viewport.
func New(width, height int) (*App, error) {
	if width <= 0 {
		width = 390
	}
	if height <= 0 {
		height = 844
	}
	qml, err := assets.ReadFile("hummock.qml")
	if err != nil {
		return nil, fmt.Errorf("hummockapp: qml: %w", err)
	}
	scene, err := view.Parse(string(qml), "web-light", width, height)
	if err != nil {
		return nil, fmt.Errorf("hummockapp: %w", err)
	}
	root, ok := scene.Root.(*meui.Window)
	if !ok {
		return nil, fmt.Errorf("hummockapp: root is %T, want *meui.Window", scene.Root)
	}
	// This is a fixed-design custom screen: keep the authored 390x844
	// coordinates and let the window fit them to the real safe area uniformly.
	root.SetViewportFit(float32(width), float32(height))
	app := &App{Scene: scene, Root: root, playing: true}
	if err := app.loadCovers(); err != nil {
		return nil, err
	}
	app.wire()
	app.Show(Library)
	return app, nil
}

func (a *App) loadCovers() error {
	covers := map[string]string{
		"coverTidal":        "tidal",
		"coverArches":       "arches",
		"coverGears":        "gears",
		"coverStripes":      "stripes",
		"coverLanterns":     "lanterns",
		"coverMagnetic":     "magnetic",
		"miniCover":         "tidal",
		"expandedCover":     "tidal",
		"playingCover":      "tidal-large",
		"queueCurrentCover": "tidal",
		"queueCover1":       "arches",
		"queueCover2":       "magnetic",
		"queueCover3":       "stripes",
		"queueCover4":       "lanterns",
		"queueCover5":       "magnetic",
	}
	cache := map[string]*graphics.Image{}
	for id, name := range covers {
		img, ok := cache[name]
		if !ok {
			data, err := assets.ReadFile("covers/" + name + ".png")
			if err != nil {
				return fmt.Errorf("hummockapp: cover %s: %w", name, err)
			}
			img, err = graphics.NewImageFromBytes(data)
			if err != nil {
				return fmt.Errorf("hummockapp: cover %s: %w", name, err)
			}
			cache[name] = img
		}
		w, ok := a.Scene.Get(id).(*widgets.Image)
		if !ok {
			return fmt.Errorf("hummockapp: %s is %T, want *widgets.Image", id, a.Scene.Get(id))
		}
		w.SetImage(img).SetFit(widgets.ImageFitCover).SetCornerRadius(2)
	}
	return nil
}

// Show switches the single-window QML scene between its four states.
func (a *App) Show(s Screen) {
	a.Scene.Show("popupOverlay", false)
	a.Scene.Show("libraryScreen", false)
	a.Scene.Show("playingScreen", false)
	a.Scene.Show("queueScreen", false)
	a.Scene.Show("expandedOverlay", false)
	switch s {
	case Library:
		a.Scene.Show("libraryScreen", true)
	case Expanded:
		a.Scene.Show("libraryScreen", true)
		a.Scene.Show("expandedOverlay", true)
	case Playing:
		a.Scene.Show("playingScreen", true)
	case Queue:
		a.Scene.Show("queueScreen", true)
	}
	a.Root.MarkForRedraw()
}

func (a *App) popup(msg string) {
	a.Scene.SetText("popupMessage", msg)
	a.Scene.Show("popupOverlay", true)
	a.Root.MarkForRedraw()
}

func (a *App) closePopup() {
	a.Scene.Show("popupOverlay", false)
	a.Root.MarkForRedraw()
}

func (a *App) togglePlay() {
	a.playing = !a.playing
	icon := "Ⅱ"
	if !a.playing {
		icon = "▶"
	}
	a.Scene.SetText("miniPlayIcon", icon)
	a.Scene.SetText("playIcon", icon)
	a.Scene.SetText("queuePlayIcon", icon)
	a.Root.MarkForRedraw()
}

func (a *App) toggleHeart() {
	a.liked = !a.liked
	icon := "♡"
	if a.liked {
		icon = "♥"
	}
	a.Scene.SetText("heartPlayingIcon", icon)
	a.Scene.SetText("heartQueueIcon", icon)
	a.Root.MarkForRedraw()
}

func (a *App) wire() {
	// Every album card is interactive.
	cards := map[string]string{
		"cardTidal":    "Tidal Almanac — Low Orbit Choir",
		"cardArches":   "Weathervane Mornings — The Copper Kettle Society",
		"cardGears":    "Engine Room Hymns — Juniper & the Night Shift",
		"cardStripes":  "Condensation — Aunt Fern's Radio",
		"cardLanterns": "Lanterns on the Canal — Velvet Ferry Company",
		"cardMagnetic": "Magnetic North — Heron Cassette Club",
	}
	for id, msg := range cards {
		msg := msg
		a.Scene.OnClick(id, func() { a.popup(msg) })
	}

	a.Scene.OnClick("miniPlayer", func() { a.Show(Playing) })
	a.Scene.OnClick("miniPlay", func() { a.togglePlay() })
	a.Scene.OnClick("miniNext", func() { a.popup("Next track") })
	a.Scene.OnClick("tabHome", func() { a.popup("Home destination") })
	a.Scene.OnClick("tabDiscover", func() { a.popup("Discover destination") })
	a.Scene.OnClick("tabLibrary", func() { a.popup("Library · 6 albums") })

	a.Scene.OnClick("expandedOverlay", func() { a.Show(Playing) })

	a.Scene.OnClick("playingBack", func() { a.Show(Library) })
	a.Scene.OnClick("playingSource", func() { a.popup("Playing from Tidal Almanac") })
	a.Scene.OnClick("playingCoverBox", func() { a.popup("Sodium Lights — Low Orbit Choir") })
	a.Scene.OnClick("playingTitle", func() { a.popup("Sodium Lights") })
	a.Scene.OnClick("heartPlaying", func() { a.toggleHeart() })
	a.Scene.OnClick("seekBar", func() { a.popup("Seek — 1:18 / 3:43") })
	a.Scene.OnClick("prevTrack", func() { a.popup("Previous track") })
	a.Scene.OnClick("playPause", func() { a.togglePlay() })
	a.Scene.OnClick("nextTrack", func() { a.popup("Next track") })
	a.Scene.OnClick("upNextPlaying", func() { a.Show(Queue) })

	a.Scene.OnClick("queueBack", func() { a.Show(Library) })
	a.Scene.OnClick("queueSource", func() { a.popup("Playing from Tidal Almanac") })
	a.Scene.OnClick("queueCurrent", func() { a.popup("Sodium Lights — Low Orbit Choir") })
	a.Scene.OnClick("heartQueue", func() { a.toggleHeart() })
	a.Scene.OnClick("queueHeader", func() { a.popup("Up next · 5 tracks") })
	for id, msg := range map[string]string{
		"queueRow1": "Paper Harbour — The Copper Kettle Society",
		"queueRow2": "Slow Engine — Juniper & the Night Shift",
		"queueRow3": "Glasshouse Weather — Aunt Fern's Radio",
		"queueRow4": "Lanterns on the Canal — Velvet Ferry Company",
		"queueRow5": "Magnetic North — Heron Cassette Club",
	} {
		msg := msg
		a.Scene.OnClick(id, func() { a.popup(msg) })
	}
	a.Scene.OnClick("queueSeek", func() { a.popup("Seek — 1:20 / 3:43") })
	a.Scene.OnClick("queuePrev", func() { a.popup("Previous track") })
	a.Scene.OnClick("queuePlay", func() { a.togglePlay() })
	a.Scene.OnClick("queueNext", func() { a.popup("Next track") })
	a.Scene.OnClick("upNextQueue", func() { a.Show(Playing) })

	a.Scene.OnClick("popupOverlay", func() { a.closePopup() })
	a.Scene.OnClick("popupClose", func() { a.closePopup() })
}
