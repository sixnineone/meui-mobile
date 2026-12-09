package hummockapp

import (
	"testing"

	"github.com/sixnineone/meui/graphics"
)

func TestHummockFitsSmallerSurface(t *testing.T) {
	app, err := New(390, 844)
	if err != nil {
		t.Fatal(err)
	}
	app.Root.Paint(graphics.NewCanvas(graphics.NewTestDevice(360, 800)), graphics.NewRect(0, 0, 360, 800))
	scale, x, y := app.Root.ViewportFit()
	if scale <= 0 || scale >= 1 {
		t.Fatalf("fit scale = %v, want a shrink that covers a 360x800 surface", scale)
	}
	if x > 0 || y > 0 {
		t.Fatalf("cover fit left a gutter: offset %v,%v", x, y)
	}
	if 390*scale < 359.99 || 844*scale < 799.99 {
		t.Fatalf("fitted scene %vx%v leaves a gutter in a 360x800 surface", 390*scale, 844*scale)
	}
}
