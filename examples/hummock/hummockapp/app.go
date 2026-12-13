// Package hummockapp is the QML Hummock media player.
//
// The scene is ordinary QML: Rectangles, Texts, Images, Sliders and clickable
// regions. Library and Up Next are real model/delegate ListViews. Audio and
// video are streamed by the platform player; album art is embedded with the
// app. The catalogue is openly licensed (Jamendo through Openverse, and
// Wikimedia Commons videos); the source and licence are shown in the credits
// popup and kept in tracks.go.
package hummockapp

import (
	"embed"
	"fmt"
	"strings"
	"time"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
	"github.com/sixnineone/meui/resources"
	"github.com/sixnineone/meui/view"
	"github.com/sixnineone/meui/widgets"
)

//go:embed hummock.qml covers/*
var assets embed.FS

type Screen int

const (
	Library Screen = iota
	Expanded
	Playing
	Queue
)

// App owns the parsed QML scene, the catalogue and playback state.
type App struct {
	Scene *view.Scene
	Root  *meui.Window

	player      platform.MediaPlayer
	tracks      []Track
	current     int
	playing     bool
	liked       bool
	ticking     bool
	settingSeek bool
	errShown    bool
	covers      map[string]*graphics.Image
}

// New builds the QML scene at a phone-sized viewport.
func New(width, height int) (*App, error) {
	if width <= 0 {
		width = 390
	}
	if height <= 0 {
		height = 844
	}
	if err := resources.Default().Mount("hummock", assets, ""); err != nil {
		return nil, fmt.Errorf("hummockapp: mount assets: %w", err)
	}
	raw, err := assets.ReadFile("hummock.qml")
	if err != nil {
		return nil, fmt.Errorf("hummockapp: qml: %w", err)
	}
	qml := strings.ReplaceAll(string(raw), "__PLAYLIST__", playlistQML())
	scene, err := view.Parse(qml, "web-light", width, height)
	if err != nil {
		return nil, fmt.Errorf("hummockapp: %w", err)
	}
	root, ok := scene.Root.(*meui.Window)
	if !ok {
		return nil, fmt.Errorf("hummockapp: root is %T, want *meui.Window", scene.Root)
	}
	// A fixed-design custom screen: keep the authored 390x844 coordinate
	// system and cover the real surface with it.
	root.SetViewportFit(float32(width), float32(height))
	app := &App{
		Scene: scene, Root: root, tracks: playlist, current: 0,
		covers: make(map[string]*graphics.Image),
	}
	if err := app.loadStaticCovers(); err != nil {
		return nil, err
	}
	app.updateTrackUI()
	app.wire()
	app.Show(Library)
	return app, nil
}

// SetPlayer attaches the platform streaming player. It may be nil on desktop,
// where the visual controls still work but no audio is produced.
func (a *App) SetPlayer(p platform.MediaPlayer) {
	a.player = p
	if p != nil && !a.ticking {
		a.ticking = true
		platform.InvokeTaskAfter(a.tick, 300*time.Millisecond)
	}
}

func (a *App) coverImage(slug string) *graphics.Image {
	if img := a.covers[slug]; img != nil {
		return img
	}
	data, err := assets.ReadFile("covers/" + slug + ".jpg")
	if err != nil {
		return nil
	}
	img, err := graphics.NewImageFromBytes(data)
	if err != nil {
		return nil
	}
	a.covers[slug] = img
	return img
}

func (a *App) loadStaticCovers() error {
	static := map[string]string{
		"miniCover":         "ambient-flight",
		"expandedCover":     "ambient-flight",
		"playingCover":      "ambient-flight",
		"queueCurrentCover": "ambient-flight",
	}
	for id, slug := range static {
		w, ok := a.Scene.Get(id).(*widgets.Image)
		if !ok {
			return fmt.Errorf("hummockapp: %s is %T, want *widgets.Image", id, a.Scene.Get(id))
		}
		img := a.coverImage(slug)
		if img == nil {
			return fmt.Errorf("hummockapp: cover %s missing", slug)
		}
		w.SetImage(img).SetFit(widgets.ImageFitCover).SetCornerRadius(4)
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
	if s == Playing && a.tracks[a.current].Video {
		a.setVideoRect()
	} else if a.player != nil {
		_ = a.player.SetVideoRect(0, 0, 0, 0)
	}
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

func (a *App) credits() {
	a.popup("Open media: Jamendo tracks via the Openverse API (CC BY / CC BY-SA), and Wikimedia Commons videos (CC BY / CC BY-SA). Artist, album and licence are in tracks.go. Streams are fetched by the platform player; artwork is embedded.")
}

func (a *App) setPlayingIcon() {
	icon := "Ⅱ"
	if !a.playing {
		icon = "▶"
	}
	a.Scene.SetText("miniPlayIcon", icon)
	a.Scene.SetText("playIcon", icon)
	a.Scene.SetText("queuePlayIcon", icon)
}

func (a *App) togglePlay() {
	if a.player == nil {
		a.playing = !a.playing
		a.setPlayingIcon()
		a.Root.MarkForRedraw()
		return
	}
	if a.playing {
		_ = a.player.Pause()
		a.playing = false
	} else {
		if a.player.Prepared() {
			_ = a.player.Play()
		} else {
			a.playIndex(a.current)
		}
		a.playing = true
	}
	a.setPlayingIcon()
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

func (a *App) updateTrackUI() {
	t := a.tracks[a.current]
	a.Scene.SetText("miniTitle", t.Title)
	a.Scene.SetText("miniArtist", t.Artist)
	a.Scene.SetText("playingTitleText", t.Title)
	a.Scene.SetText("playingArtistText", t.Artist)
	a.Scene.SetText("queueTitleText", t.Title)
	a.Scene.SetText("queueArtistText", t.Artist)
	a.Scene.SetText("playingSourceText", t.Album)
	a.Scene.SetText("queueSourceText", t.Album)
	if img := a.coverImage(t.Slug); img != nil {
		for _, id := range []string{"miniCover", "expandedCover", "playingCover", "queueCurrentCover"} {
			if w, ok := a.Scene.Get(id).(*widgets.Image); ok {
				w.SetImage(img).SetFit(widgets.ImageFitCover).SetCornerRadius(4)
			}
		}
	}
	if t.Video {
		a.Scene.Show("videoStage", true)
		a.Scene.Show("playingCoverBox", false)
	} else {
		a.Scene.Show("videoStage", false)
		a.Scene.Show("playingCoverBox", true)
		if a.player != nil {
			_ = a.player.SetVideoRect(0, 0, 0, 0)
		}
	}
	a.Root.MarkForRedraw()
}

func (a *App) playIndex(i int) {
	if len(a.tracks) == 0 {
		return
	}
	if i < 0 {
		i = len(a.tracks) - 1
	}
	if i >= len(a.tracks) {
		i = 0
	}
	a.current = i
	t := a.tracks[i]
	a.playing = true
	a.errShown = false
	a.updateTrackUI()
	if a.player != nil {
		kind := platform.MediaAudio
		if t.Video {
			kind = platform.MediaVideo
		}
		_ = a.player.Close()
		if err := a.player.Open(t.Stream, kind); err != nil {
			a.popup(err.Error())
		} else if err := a.player.Play(); err != nil {
			a.popup(err.Error())
		}
		_ = a.player.SetVolume(1)
		if t.Video {
			a.setVideoRect()
		}
	}
	a.setPlayingIcon()
	a.Root.MarkForRedraw()
}

func (a *App) next() { a.playIndex(a.current + 1) }
func (a *App) prev() { a.playIndex(a.current - 1) }

func (a *App) setVideoRect() {
	if a.player == nil || !a.tracks[a.current].Video {
		return
	}
	stage := a.Scene.Get("videoStage")
	if stage == nil {
		return
	}
	fr := stage.FrameRect()
	pt := graphics.NewPoint(0, 0)
	if pfr, ok := stage.(interface {
		PointToRoot(float32, float32) graphics.Point
	}); ok {
		pt = pfr.PointToRoot(0, 0)
	}
	actual := a.Root.ContentToWindow(graphics.NewRect(pt.X, pt.Y, fr.Width, fr.Height))
	aw, ah := a.Root.ActualSize()
	if aw <= 0 || ah <= 0 {
		return
	}
	_ = a.player.SetVideoRect(actual.X/aw, actual.Y/ah, actual.Width/aw, actual.Height/ah)
}

func (a *App) tick() {
	defer func() {
		if a.ticking {
			platform.InvokeTaskAfter(a.tick, 300*time.Millisecond)
		}
	}()
	if a.player == nil {
		return
	}
	pos, dur := a.player.Position(), a.player.Duration()
	if dur > 0 && !a.settingSeek {
		pct := float32(pos) / float32(dur) * 1000
		if s, ok := a.Scene.Get("seekBar").(*widgets.Slider); ok {
			a.settingSeek = true
			s.SetValue(pct)
			a.settingSeek = false
		}
		if s, ok := a.Scene.Get("queueSeek").(*widgets.Slider); ok {
			a.settingSeek = true
			s.SetValue(pct)
			a.settingSeek = false
		}
		a.Scene.SetText("seekCurrent", formatDuration(pos))
		a.Scene.SetText("seekTotal", formatDuration(dur))
		a.Scene.SetText("queueCurrentTime", formatDuration(pos))
		a.Scene.SetText("queueTotalTime", formatDuration(dur))
	}
	if errText := a.player.Error(); errText != "" && !a.errShown {
		a.errShown = true
		a.popup(errText + " — " + a.tracks[a.current].Title)
	}
	if a.player.Completed() && a.playing {
		a.next()
	}
	a.Scene.SetText("queuePlayIcon", func() string {
		if a.player.Playing() {
			return "Ⅱ"
		}
		return "▶"
	}())
	a.Root.MarkForRedraw()
}

func (a *App) seekValue(v float32) {
	if a.player == nil || a.settingSeek {
		return
	}
	dur := a.player.Duration()
	if dur <= 0 {
		return
	}
	_ = a.player.Seek(int64(float32(dur) * v / 1000))
}

func (a *App) wire() {
	if lv, ok := a.Scene.Get("libraryList").(*widgets.DelegateListView); ok {
		lv.SetOnItemSelected(func(index int, _ interface{}) {
			a.playIndex(index)
			a.Show(Playing)
		})
	}
	if lv, ok := a.Scene.Get("upNextList").(*widgets.DelegateListView); ok {
		lv.SetOnItemSelected(func(index int, _ interface{}) {
			a.playIndex(index)
			a.Show(Playing)
		})
	}
	if s, ok := a.Scene.Get("seekBar").(*widgets.Slider); ok {
		s.SetOnValueChanged(a.seekValue)
	}
	if s, ok := a.Scene.Get("queueSeek").(*widgets.Slider); ok {
		s.SetOnValueChanged(a.seekValue)
	}

	a.Scene.OnClick("miniPlayer", func() { a.Show(Playing) })
	a.Scene.OnClick("miniPlay", func() { a.togglePlay() })
	a.Scene.OnClick("miniNext", func() { a.next() })
	a.Scene.OnClick("tabHome", func() { a.popup("Home · " + fmt.Sprintf("%d tracks", len(a.tracks))) })
	a.Scene.OnClick("tabDiscover", func() { a.credits() })
	a.Scene.OnClick("tabLibrary", func() { a.Show(Library) })
	a.Scene.OnClick("libraryCredits", func() { a.credits() })
	a.Scene.OnClick("queueCredits", func() { a.credits() })
	a.Scene.OnClick("expandedOverlay", func() { a.Show(Playing) })

	a.Scene.OnClick("playingBack", func() { a.Show(Library) })
	a.Scene.OnClick("playingSource", func() { a.popup("Playing from " + a.tracks[a.current].Album) })
	a.Scene.OnClick("playingCoverBox", func() { a.popup(a.tracks[a.current].Title + " — " + a.tracks[a.current].Artist) })
	a.Scene.OnClick("playingTitle", func() { a.popup(a.tracks[a.current].Title) })
	a.Scene.OnClick("heartPlaying", func() { a.toggleHeart() })
	a.Scene.OnClick("prevTrack", func() { a.prev() })
	a.Scene.OnClick("playPause", func() { a.togglePlay() })
	a.Scene.OnClick("nextTrack", func() { a.next() })
	a.Scene.OnClick("upNextPlaying", func() { a.Show(Queue) })

	a.Scene.OnClick("queueBack", func() { a.Show(Library) })
	a.Scene.OnClick("queueSource", func() { a.popup("Playing from " + a.tracks[a.current].Album) })
	a.Scene.OnClick("queueCurrent", func() { a.popup(a.tracks[a.current].Title + " — " + a.tracks[a.current].Artist) })
	a.Scene.OnClick("heartQueue", func() { a.toggleHeart() })
	a.Scene.OnClick("queueHeader", func() { a.popup(fmt.Sprintf("Up next · %d tracks", len(a.tracks))) })
	a.Scene.OnClick("queuePrev", func() { a.prev() })
	a.Scene.OnClick("queuePlay", func() { a.togglePlay() })
	a.Scene.OnClick("queueNext", func() { a.next() })
	a.Scene.OnClick("upNextQueue", func() { a.Show(Playing) })

	a.Scene.OnClick("popupOverlay", func() { a.closePopup() })
	a.Scene.OnClick("popupClose", func() { a.closePopup() })
}
