package hummockapp

import (
	"testing"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/widgets"
)

func TestLibraryAndQueueUseDelegateRowsWithArtwork(t *testing.T) {
	app, err := New(390, 844)
	if err != nil {
		t.Fatal(err)
	}
	app.Root.ValidateLayout()
	app.Root.Paint(graphics.NewCanvas(graphics.NewTestDevice(390, 844)), graphics.NewRect(0, 0, 390, 844))
	app.Show(Queue)
	app.Root.ValidateLayout()
	app.Root.Paint(graphics.NewCanvas(graphics.NewTestDevice(390, 844)), graphics.NewRect(0, 0, 390, 844))
	for _, id := range []string{"libraryList", "upNextList"} {
		lv, ok := app.Scene.Get(id).(*widgets.DelegateListView)
		if !ok {
			t.Fatalf("%s = %T, want *widgets.DelegateListView", id, app.Scene.Get(id))
		}
		if len(lv.Children()) == 0 {
			t.Fatalf("%s built no delegate rows", id)
		}
		row := lv.Children()[0]
		if !hasLoadedImage(row) {
			t.Fatalf("%s first row has no loaded cover art", id)
		}
	}
}

func hasLoadedImage(w interface{}) bool {
	if img, ok := w.(*widgets.Image); ok {
		return img.Image() != nil
	}
	if c, ok := w.(interface{ Children() []meui.Widget }); ok {
		for _, ch := range c.Children() {
			if hasLoadedImage(ch) {
				return true
			}
		}
	}
	return false
}
