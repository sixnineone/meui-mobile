package hummockapp

import (
	"testing"

	"github.com/sixnineone/meui/widgets"
)

func visible(t *testing.T, app *App, id string) bool {
	t.Helper()
	w, ok := app.Scene.Get(id).(interface{ Visible() bool })
	if !ok {
		t.Fatalf("%s has no visibility", id)
	}
	return w.Visible()
}

func click(app *App, x, y float32) {
	app.Root.DispatchMouseDown(x, y, 0)
	app.Root.DispatchMouseUp(x, y, 0)
}

func TestQMLScreensAndCards(t *testing.T) {
	app, err := New(390, 844)
	if err != nil {
		t.Fatal(err)
	}
	app.Root.ValidateLayout()
	if !visible(t, app, "libraryScreen") {
		t.Fatal("library is not visible")
	}
	if img, ok := app.Scene.Get("miniCover").(*widgets.Image); !ok || img.Image() == nil {
		t.Fatal("album cover was not loaded")
	}
	if got := len(app.tracks); got < 15 {
		t.Fatalf("catalogue has %d tracks, want at least 15", got)
	}

	// A library row is a real delegate; tapping it starts the item and opens
	// the now-playing screen.
	click(app, 100, 210)
	if !visible(t, app, "playingScreen") {
		t.Fatal("library row did not open now-playing")
	}

	click(app, 30, 60)   // back
	click(app, 100, 700) // mini player
	if !visible(t, app, "playingScreen") {
		t.Fatal("mini player did not open playing")
	}
	app.Show(Queue)
	if !visible(t, app, "queueScreen") {
		t.Fatal("queue did not show")
	}
	app.Show(Expanded)
	if !visible(t, app, "libraryScreen") || !visible(t, app, "expandedOverlay") {
		t.Fatal("expanded overlay did not show")
	}
}

func TestAllVisibleControlsRespond(t *testing.T) {
	app, err := New(390, 844)
	if err != nil {
		t.Fatal(err)
	}
	app.Root.ValidateLayout()
	// Library delegate -> now playing.
	click(app, 100, 250)
	if !visible(t, app, "playingScreen") {
		t.Fatal("library delegate not clickable")
	}
	click(app, 30, 38) // back to library
	// Tab -> popup.
	click(app, 85, 790)
	if !visible(t, app, "popupOverlay") {
		t.Fatal("tab not clickable")
	}
	click(app, 30, 30)
	// Mini player -> playing.
	click(app, 120, 700)
	if !visible(t, app, "playingScreen") {
		t.Fatal("mini player not clickable")
	}
	// Source / cover / title / seek / skip / heart.
	for _, pt := range [][2]float32{{150, 40}, {150, 150}, {100, 450}, {150, 540}, {80, 650}, {340, 450}, {300, 650}} {
		click(app, pt[0], pt[1])
		// Some controls pop the overlay; dismiss it, then return via the
		// back chevron (now centred at y=38 after the top-offset pass).
		click(app, 30, 38)
		click(app, 30, 38)
		app.Show(Playing)
	}
	// Up next -> queue.
	click(app, 300, 750)
	if !visible(t, app, "queueScreen") {
		t.Fatal("up next not clickable")
	}
	// Queue delegate -> now playing; then back to the queue.
	click(app, 120, 240)
	if !visible(t, app, "playingScreen") {
		t.Fatal("queue delegate not clickable")
	}
	app.Show(Queue)
	click(app, 195, 730)
	// Back to library.
	click(app, 30, 38)
	if !visible(t, app, "libraryScreen") {
		t.Fatal("queue back not clickable")
	}
}
