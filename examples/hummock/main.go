// Hummock — a QML mobile music player.
//
//	go run ./examples/hummock
//	go run ./examples/hummock -screen playing -shot /tmp/playing.png
//	go run ./examples/hummock -montage -shot /tmp/hummock-states.png
package main

import (
	"bytes"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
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
	montage := flag.Bool("montage", false, "render the four reference states side by side")
	width := flag.Int("w", 390, "window width")
	height := flag.Int("h", 844, "window height")
	uiFlag := flag.String("ui", "auto", "android, ios or auto (the QML scene is identical)")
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
		if *shot == "" {
			fmt.Fprintln(os.Stderr, "hummock: -montage needs -shot")
			os.Exit(2)
		}
		if err := writeMontage(*shot); err != nil {
			fmt.Fprintf(os.Stderr, "hummock: montage: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("hummock: wrote %s (1800x923)\n", *shot)
		return
	}

	app, err := hummockapp.New(*width, *height)
	if err != nil {
		fmt.Fprintf(os.Stderr, "hummock: %v\n", err)
		os.Exit(1)
	}
	app.Show(screen)

	if *shot != "" {
		if err := view.Shot(app.Root, *width, *height, *shot); err != nil {
			fmt.Fprintf(os.Stderr, "hummock: shot: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("hummock: wrote %s (%dx%d)\n", *shot, *width, *height)
		return
	}

	sdlApp := meui.NewApp(sdl3.NewApp(), meui.AppOptions{Title: "meui · hummock"})
	wnd, err := sdlApp.AddWindow(app.Root, meui.WindowOptions{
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

func writeMontage(path string) error {
	const w, hgt = 1800, 923
	out := image.NewRGBA(image.Rect(0, 0, w, hgt))
	draw.Draw(out, out.Bounds(), &image.Uniform{C: mustColor(0xE7E4DE)}, image.Point{}, draw.Src)
	for i, screen := range []hummockapp.Screen{hummockapp.Library, hummockapp.Expanded, hummockapp.Playing, hummockapp.Queue} {
		app, err := hummockapp.New(390, 844)
		if err != nil {
			return err
		}
		app.Show(screen)
		tmp := path + fmt.Sprintf(".%d.png", i)
		if err := view.Shot(app.Root, 390, 844, tmp); err != nil {
			return err
		}
		data, err := os.ReadFile(tmp)
		_ = os.Remove(tmp)
		if err != nil {
			return err
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			return err
		}
		x := 30 + i*440
		y := 40
		// Simple dark phone bezel; the QML screen itself supplies the picture.
		draw.Draw(out, image.Rect(x-8, y-8, x+390+8, y+844+8), &image.Uniform{C: mustColor(0x0C0C0E)}, image.Point{}, draw.Src)
		draw.Draw(out, image.Rect(x, y, x+390, y+844), img, image.Point{}, draw.Src)
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, out)
}

func mustColor(rgb uint32) color.Color {
	return color.RGBA{R: uint8(rgb >> 16), G: uint8(rgb >> 8), B: uint8(rgb), A: 0xFF}
}
