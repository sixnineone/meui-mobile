// Hummock — a custom-drawn mobile music player.
//
//	go run ./examples/hummock
//	go run ./examples/hummock -screen playing -shot /tmp/playing.png
//	go run ./examples/hummock -montage -shot /tmp/hummock-montage.png
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui-gl/sdl3"
	"github.com/sixnineone/meui-mobile/examples/hummock/hummockapp"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/view"
)

func main() {
	shot := flag.String("shot", "", "render one frame to this PNG and exit")
	screenFlag := flag.String("screen", "library", "library, expanded, playing or queue")
	montage := flag.Bool("montage", false, "draw the four reference states side by side")
	width := flag.Int("w", 390, "window width")
	height := flag.Int("h", 844, "window height")
	uiFlag := flag.String("ui", "auto", "android, ios or auto (this app is custom-drawn, so all are identical)")
	flag.Parse()
	_ = uiFlag

	screen := hummockapp.Library
	switch *screenFlag {
	case "library", "":
		screen = hummockapp.Library
	case "expanded":
		screen = hummockapp.Expanded
	case "playing":
		screen = hummockapp.Playing
	case "queue":
		screen = hummockapp.Queue
	default:
		fmt.Fprintf(os.Stderr, "hummock: -screen must be library, expanded, playing or queue\n")
		os.Exit(2)
	}

	if *montage {
		*width, *height = 1800, 923
	}

	if *shot != "" {
		var content meui.Widget
		if *montage {
			content = hummockapp.NewMontage()
		} else {
			content = hummockapp.New(screen)
		}
		win := meui.NewWindow()
		win.SetFrameRect(graphics.NewRect(0, 0, float32(*width), float32(*height)))
		win.AddChild(content)
		content.SetFrameRect(graphics.NewRect(0, 0, float32(*width), float32(*height)))
		if err := view.Shot(win, *width, *height, *shot); err != nil {
			fmt.Fprintf(os.Stderr, "hummock: shot: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("hummock: wrote %s (%dx%d)\n", *shot, *width, *height)
		return
	}

	var widget meui.Widget = hummockapp.New(screen)
	if *montage {
		widget = hummockapp.NewMontage()
	}
	widget.SetFrameRect(graphics.NewRect(0, 0, float32(*width), float32(*height)))
	win := meui.NewWindow()
	win.SetFrameRect(graphics.NewRect(0, 0, float32(*width), float32(*height)))
	win.AddChild(widget)
	widget.SetFrameRect(graphics.NewRect(0, 0, float32(*width), float32(*height)))
	sdlApp := meui.NewApp(sdl3.NewApp(), meui.AppOptions{Title: "meui · hummock"})
	wnd, err := sdlApp.AddWindow(win, meui.WindowOptions{
		Title:    "meui · hummock",
		Size:     graphics.NewSize(float32(*width), float32(*height)),
		NoChrome: true,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "hummock: add window: %v\n", err)
		os.Exit(1)
	}
	_ = wnd
	if err := sdlApp.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "hummock: run: %v\n", err)
		os.Exit(1)
	}
}
