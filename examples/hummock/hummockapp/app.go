// Package hummockapp is a custom-drawn mobile music player.
//
// The point of the example is that none of its look comes from the host toolkit:
// every pixel is drawn by meui on a 390x844 canvas. The same app therefore looks
// identical on iOS and Android, and on desktop previews.
package hummockapp

import (
	"math"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/graphics/enums/slant"
	"github.com/sixnineone/meui/graphics/enums/spacing"
	"github.com/sixnineone/meui/graphics/enums/weight"
	"github.com/sixnineone/meui/theme"
)

type Screen int

const (
	Library Screen = iota
	Expanded
	Playing
	Queue
)

const (
	w = 390.0
	h = 844.0
)

var (
	cream   = graphics.RGB(0xF7, 0xF3, 0xE9)
	paper   = graphics.RGB(0xF3, 0xEE, 0xE0)
	ink     = graphics.RGB(0x11, 0x10, 0x0E)
	muted   = graphics.RGB(0x6C, 0x6A, 0x63)
	navy    = graphics.RGB(0x08, 0x39, 0x63)
	navy2   = graphics.RGB(0x0D, 0x47, 0x78)
	navy3   = graphics.RGB(0x14, 0x55, 0x88)
	blue    = graphics.RGB(0x1F, 0x7F, 0xB8)
	sky     = graphics.RGB(0xA9, 0xCF, 0xE8)
	pink    = graphics.RGB(0xF2, 0x3F, 0x8B)
	teal    = graphics.RGB(0x00, 0x86, 0x8B)
	green   = graphics.RGB(0x2D, 0xA5, 0x6F)
	orange  = graphics.RGB(0xF3, 0xA2, 0x22)
	purple  = graphics.RGB(0x70, 0x4C, 0x9A)
	red     = graphics.RGB(0xE9, 0x6B, 0x4A)
	white   = graphics.RGBA(0xFF, 0xFF, 0xFF, 0xFF)
	white70 = graphics.RGBA(0xFF, 0xFF, 0xFF, 0xB8)
	white35 = graphics.RGBA(0xFF, 0xFF, 0xFF, 0x59)
)

// Phone is the interactive root. All hit testing is in its 390x844 local space.
type Phone struct {
	meui.BaseWidget
	Screen  Screen
	Liked   bool
	Playing bool
	Tab     int
}

func New(screen Screen) *Phone {
	return &Phone{BaseWidget: *meui.NewBaseWidget(), Screen: screen, Playing: true, Tab: 2}
}

func (p *Phone) SetScreen(s Screen) *Phone { p.Screen = s; p.MarkForRedraw(); return p }

func (p *Phone) Paint(canvas *graphics.Canvas, rect graphics.Rect) {
	if !p.Visible() {
		return
	}
	canvas.DrawRect(graphics.NewRect(0, 0, rect.Width, rect.Height), fill(graphics.RGB(0xE8, 0xE6, 0xE1)))
	paintPhone(canvas, rect.X, rect.Y, 1, p.Screen, p.Liked, p.Playing, p.Tab)

}

func (p *Phone) Focusable() bool { return false }

func (p *Phone) OnMouseDown(x, y float32, button int) bool {
	if button != 0 {
		return false
	}
	switch p.Screen {
	case Library:
		if in(x, y, 24, 688, 342, 56) {
			p.Screen = Playing
			p.MarkForRedraw()
			return true
		}
		// Bottom tabs: only give them visible feedback by re-selecting Library.
		if y >= 764 && y <= 820 {
			p.Tab = int((x - 24) / 114)
			if p.Tab < 0 {
				p.Tab = 0
			}
			if p.Tab > 2 {
				p.Tab = 2
			}
			p.MarkForRedraw()
			return true
		}
	case Expanded:
		p.Screen = Playing
		p.MarkForRedraw()
		return true
	case Playing:
		if in(x, y, 16, 38, 52, 44) {
			p.Screen = Library
			p.MarkForRedraw()
			return true
		}
		if in(x, y, 314, 420, 56, 52) {
			p.Liked = !p.Liked
			p.MarkForRedraw()
			return true
		}
		if in(x, y, 268, 735, 105, 42) {
			p.Screen = Queue
			p.MarkForRedraw()
			return true
		}
		if in(x, y, 150, 610, 90, 90) {
			p.Playing = !p.Playing
			p.MarkForRedraw()
			return true
		}
		if in(x, y, 70, 625, 60, 60) {
			return true
		}
		if in(x, y, 260, 625, 60, 60) {
			return true
		}
	case Queue:
		if in(x, y, 16, 38, 52, 44) {
			p.Screen = Library
			p.MarkForRedraw()
			return true
		}
		if in(x, y, 146, 770, 100, 40) {
			p.Screen = Playing
			p.MarkForRedraw()
			return true
		}
		if y >= 230 && y <= 620 {
			p.MarkForRedraw()
			return true
		}
	}
	return false
}

func in(x, y, rx, ry, rw, rh float32) bool {
	return x >= rx && x <= rx+rw && y >= ry && y <= ry+rh
}

// Montage draws the four reference states side by side at 1800x923.
type Montage struct{ meui.BaseWidget }

func NewMontage() *Montage { return &Montage{BaseWidget: *meui.NewBaseWidget()} }

func (m *Montage) Paint(canvas *graphics.Canvas, rect graphics.Rect) {
	canvas.DrawRect(graphics.NewRect(0, 0, rect.Width, rect.Height), fill(graphics.RGB(0xE7, 0xE4, 0xDE)))
	for i, s := range []Screen{Library, Expanded, Playing, Queue} {
		x := 30 + float32(i)*440
		// Phone bezel.
		fillRound(canvas, graphics.NewRect(x-8, 32, 406, 860), 52, graphics.RGB(0x0C, 0x0C, 0x0E))
		paintPhone(canvas, x, 40, 1, s, s == Playing || s == Queue, true, 2)
	}
}

func paintPhone(canvas *graphics.Canvas, x, y, scale float32, screen Screen, liked, playing bool, tab int) {
	canvas.Save()
	canvas.Translate(x, y)
	if scale != 1 {
		canvas.Scale(scale, scale)
	}
	// Draw the screen un-clipped. GL scissor/path clipping is not consistent
	// across backends, so all of this example's geometry is bounded by hand and
	// the outer bezel stroke masks the edges.
	canvas.DrawRect(graphics.NewRect(0, 0, w, h), fill(cream))
	paintScreen(canvas, screen, liked, playing, tab)
	strokeRound(canvas, graphics.NewRect(-6, -6, w+12, h+12), 46, graphics.RGB(0x0C, 0x0C, 0x0E), 12)
	canvas.Restore()
}

func paintScreen(canvas *graphics.Canvas, screen Screen, liked, playing bool, tab int) {
	switch screen {
	case Library:
		paintLibrary(canvas, liked)
	case Expanded:
		paintLibrary(canvas, liked)
		paintExpanded(canvas)
	case Playing:
		paintPlaying(canvas, liked, playing)
	case Queue:
		paintQueue(canvas, playing)
	}
}

func paintStatus(canvas *graphics.Canvas, dark bool) {
	inkc := ink
	if dark {
		inkc = white
	}
	text(canvas, "10:08", 32, 31, 15, true, inkc)
	// signal bars
	for i := 0; i < 4; i++ {
		bh := float32(4 + i*3)
		fillRound(canvas, graphics.NewRect(292+float32(i)*5, 32-bh, 3, bh), 1, inkc)
	}
	// wifi
	p := stroke(inkc, 2)
	canvas.DrawArc(graphics.NewRect(312, 20, 16, 16), 315, 90, p)
	canvas.DrawArc(graphics.NewRect(315, 24, 10, 10), 315, 90, p)
	dot(canvas, 320, 32, 1.5, inkc)
	// battery
	strokeRound(canvas, graphics.NewRect(338, 20, 24, 12), 3, inkc, 1.5)
	fillRound(canvas, graphics.NewRect(341, 23, 16, 6), 1.5, inkc)
	fillRound(canvas, graphics.NewRect(362, 24, 3, 4), 1, inkc)
	// island
	fillRound(canvas, graphics.NewRect(132, 10, 126, 34), 17, graphics.RGB(0x08, 0x08, 0x09))
	dot(canvas, 244, 24, 5, graphics.RGB(0x11, 0x14, 0x1A))
	dot(canvas, 244, 24, 2, graphics.RGB(0x22, 0x2A, 0x38))
}

func paintLibrary(canvas *graphics.Canvas, liked bool) {
	canvas.DrawRect(graphics.NewRect(0, 0, w, h), fill(cream))
	paintStatus(canvas, false)
	text(canvas, "Library", 24, 108, 38, true, ink)
	text(canvas, "Recently played", 24, 148, 17, true, ink)

	albums := []struct {
		title, artist string
		style         cover
	}{
		{"Tidal Almanac", "Low Orbit Choir", coverTidal},
		{"Weathervane Mornings", "The Copper Kettle Society", coverArches},
		{"Engine Room Hymns", "Juniper & the Night Shift", coverGears},
		{"Condensation", "Aunt Fern's Radio", coverStripes},
		{"Lanterns on the Canal", "Velvet Ferry Company", coverDots},
		{"Magnetic North", "Heron Cassette Club", coverCompass},
	}
	for i, a := range albums {
		col := i % 2
		row := i / 2
		x := float32(24 + col*179)
		y := float32(190 + row*220)
		paintCover(canvas, graphics.NewRect(x, y, 163, 163), a.style)
		textEllipsis(canvas, a.title, x, y+182, 11, true, ink, 163)
		text(canvas, a.artist, x, y+200, 10, false, muted)
	}
	// Tab bar sits above the cards; the third row is deliberately clipped by it
	// and by the mini player, as in the reference.
	canvas.DrawRect(graphics.NewRect(0, 750, w, 94), fill(cream))
	// Mini player.
	fillRound(canvas, graphics.NewRect(24, 688, 342, 56), 8, navy)
	paintCover(canvas, graphics.NewRect(28, 694, 44, 44), coverTidalSmall)
	text(canvas, "Sodium Lights", 82, 713, 13, true, white)
	text(canvas, "Low Orbit Choir", 82, 731, 10, false, white70)
	// pause icon
	fillRound(canvas, graphics.NewRect(272, 705, 6, 22), 2, white)
	fillRound(canvas, graphics.NewRect(283, 705, 6, 22), 2, white)
	// skip glyph
	triangle(canvas, 320, 705, 10, 22, white)
	triangle(canvas, 332, 705, 10, 22, white)
	fillRound(canvas, graphics.NewRect(344, 705, 3, 22), 1.5, white)

	// Tab bar.
	tabs := []struct {
		label string
		kind  int
	}{{"Home", 0}, {"Discover", 1}, {"Library", 2}}
	for i, t := range tabs {
		cx := float32(84 + i*114)
		c := muted
		if i == 2 && liked {
			c = muted
		}
		if i == 2 {
			c = navy
		}
		switch t.kind {
		case 0:
			paintHomeIcon(canvas, cx, 788, c)
		case 1:
			paintCompassIcon(canvas, cx, 788, c)
		case 2:
			paintLibraryIcon(canvas, cx, 788, c)
		}
		centerText(canvas, t.label, cx, 818, 10, i == 2, c)
	}
	paintHomeIndicator(canvas, false)
}

func paintExpanded(canvas *graphics.Canvas) {
	// Dim the library, then raise the dark player sheet.
	canvas.DrawRect(graphics.NewRect(0, 0, w, h), fill(graphics.RGBA(0x04, 0x2A, 0x4E, 0x88)))
	fillRound(canvas, graphics.NewRect(0, 390, w, 454), 30, navy)
	paintCover(canvas, graphics.NewRect(96, 444, 198, 198), coverTidal)
}

func paintPlaying(canvas *graphics.Canvas, liked, playing bool) {
	canvas.DrawRect(graphics.NewRect(0, 0, w, h), fill(navy))
	paintStatus(canvas, true)
	chevronDown(canvas, 24, 60, white)

	centerText(canvas, "Playing from", w/2, 60, 10, false, white70)
	centerText(canvas, "Tidal Almanac", w/2, 79, 13, true, white)

	fillRound(canvas, graphics.NewRect(24, 118, 342, 300), 9, graphics.RGBA(0x00, 0x00, 0x00, 0x55))
	paintCover(canvas, graphics.NewRect(24, 112, 342, 300), coverTidal)
	text(canvas, "Sodium Lights", 24, 452, 30, true, white)
	paintHeart(canvas, 342, 432, 20, liked)
	text(canvas, "Low Orbit Choir", 24, 480, 12, false, white70)

	paintWaveform(canvas, 24, 530, 342, 32, .42)
	text(canvas, "1:18", 24, 590, 10, false, white70)
	rightText(canvas, "-2:25", 366, 590, 10, white70)

	// transport
	skipBack(canvas, 92, 646, white)
	center := float32(w / 2)
	dot(canvas, center, 675, 35, white)
	if playing {
		fillRound(canvas, graphics.NewRect(center-9, 660, 6, 30), 2, navy)
		fillRound(canvas, graphics.NewRect(center+3, 660, 6, 30), 2, navy)
	} else {
		triangle(canvas, center-7, 659, 14, 32, navy)
	}
	skipForward(canvas, 298, 646, white)

	// Up next pill
	fillRound(canvas, graphics.NewRect(268, 735, 98, 42), 21, navy3)
	paintListIcon(canvas, 285, 751, white)
	text(canvas, "Up next", 300, 760, 11, true, white)
	paintHomeIndicator(canvas, true)
}

func paintQueue(canvas *graphics.Canvas, playing bool) {
	canvas.DrawRect(graphics.NewRect(0, 0, w, h), fill(navy))
	paintStatus(canvas, true)
	chevronDown(canvas, 24, 60, white)
	centerText(canvas, "Playing from", w/2, 60, 10, false, white70)
	centerText(canvas, "Tidal Almanac", w/2, 79, 13, true, white)

	// Currently playing row.
	paintCover(canvas, graphics.NewRect(24, 108, 54, 54), coverTidalSmall)
	text(canvas, "Sodium Lights", 92, 130, 16, true, white)
	text(canvas, "Low Orbit Choir", 92, 149, 11, false, white70)
	paintHeart(canvas, 342, 120, 18, true)

	text(canvas, "Up next", 24, 204, 18, true, white)
	rightText(canvas, "Drag to reorder", 366, 204, 10, white70)

	rows := []struct {
		title, artist string
		style         cover
	}{
		{"Paper Harbour", "The Copper Kettle Society", coverWaves},
		{"Slow Engine", "Juniper & the Night Shift", coverCompass},
		{"Glasshouse Weather", "Aunt Fern's Radio", coverStripes},
		{"Lanterns on the Canal", "Velvet Ferry Company", coverDots},
		{"Magnetic North", "Heron Cassette Club", coverCompass},
	}
	for i, r := range rows {
		y := float32(228 + i*74)
		paintCover(canvas, graphics.NewRect(24, y, 48, 48), r.style)
		text(canvas, r.title, 86, y+20, 14, true, white)
		text(canvas, r.artist, 86, y+37, 10, false, white70)
		// drag handle
		for k := 0; k < 2; k++ {
			fillRound(canvas, graphics.NewRect(346, y+20+float32(k)*5, 16, 2), 1, white35)
		}
	}

	paintWaveform(canvas, 24, 626, 342, 30, .48)
	text(canvas, "1:20", 24, 682, 10, false, white70)
	rightText(canvas, "-2:23", 366, 682, 10, white70)
	skipBack(canvas, 92, 728, white)
	dot(canvas, w/2, 750, 28, white)
	if playing {
		fillRound(canvas, graphics.NewRect(w/2-7, 736, 5, 28), 2, navy)
		fillRound(canvas, graphics.NewRect(w/2+3, 736, 5, 28), 2, navy)
	} else {
		triangle(canvas, w/2-6, 736, 12, 28, navy)
	}
	skipForward(canvas, 298, 728, white)
	// Up next pill, matching the reference's bottom affordance.
	fillRound(canvas, graphics.NewRect(268, 780, 98, 34), 17, navy3)
	paintListIcon(canvas, 284, 791, white)
	text(canvas, "Up next", 300, 799, 10, true, white)
	paintHomeIndicator(canvas, true)
}

type cover int

const (
	coverTidal cover = iota
	coverTidalSmall
	coverArches
	coverGears
	coverStripes
	coverDots
	coverCompass
	coverWaves
)

func paintCover(canvas *graphics.Canvas, r graphics.Rect, c cover) {
	clipRound(canvas, r, 3, func() {
		canvas.DrawRect(r, fill(paper))
		switch c {
		case coverTidal, coverTidalSmall:
			coverTidalArt(canvas, r)
		case coverArches:
			coverArchesArt(canvas, r)
		case coverGears:
			coverGearsArt(canvas, r)
		case coverStripes:
			coverStripesArt(canvas, r)
		case coverDots:
			coverDotsArt(canvas, r)
		case coverCompass:
			coverCompassArt(canvas, r)
		case coverWaves:
			coverWavesArt(canvas, r)
		}
	})
}

func coverTidalArt(canvas *graphics.Canvas, r graphics.Rect) {
	cx := r.X + r.Width*.53
	cy := r.Y + r.Height*.35
	rad := r.Width * .205
	// stars
	for i, p := range [][2]float32{{.12, .15}, {.78, .10}, {.88, .27}, {.18, .55}, {.70, .48}, {.48, .12}} {
		_ = i
		dot(canvas, r.X+p[0]*r.Width, r.Y+p[1]*r.Height, 1.3, teal)
	}
	dot(canvas, cx, cy, rad, pink)
	// The orbit crosses in front of the planet, as in the reference.
	canvas.Save()
	canvas.Translate(cx, cy)
	canvas.Rotate(-16)
	strokeOval(canvas, graphics.NewRect(-r.Width*.45, -r.Height*.13, r.Width*.90, r.Height*.26), teal, 2.2)
	dot(canvas, r.Width*.40, -r.Height*.03, 3.8, teal)
	canvas.Restore()
	// subtle reflection halftone
	halftone(canvas, graphics.NewRect(r.X+r.Width*.20, r.Y+r.Height*.58, r.Width*.58, r.Height*.24), pink, 4.5, .38)
	// waves
	for i := 0; i < 5; i++ {
		wave(canvas, r, r.Y+r.Height*.67+float32(i)*r.Height*.065, r.Height*.025, blue, 2.2)
	}
}

func coverArchesArt(canvas *graphics.Canvas, r graphics.Rect) {
	cx := r.X + r.Width/2
	base := r.Y + r.Height*.90
	for i := 0; i < 6; i++ {
		rad := r.Width*.12 + float32(i)*r.Width*.075
		arch(canvas, cx, base, rad, teal, r.Width*.045)
	}
	// Upper half of the orange sun at the bottom.
	p := graphics.NewPath()
	p.MoveTo(graphics.NewPoint(cx-r.Width*.12, base))
	p.CubicTo(graphics.NewPoint(cx-r.Width*.11, base-r.Width*.20), graphics.NewPoint(cx+r.Width*.11, base-r.Width*.20), graphics.NewPoint(cx+r.Width*.12, base))
	p.Close()
	canvas.DrawPath(p, fill(orange))
	halftone(canvas, graphics.NewRect(r.X+r.Width*.03, r.Y+r.Height*.03, r.Width*.30, r.Height*.30), orange, 4, .24)
}

func arch(canvas *graphics.Canvas, cx, base, rad float32, c graphics.Color, width float32) {
	p := graphics.NewPath()
	p.MoveTo(graphics.NewPoint(cx-rad, base))
	p.CubicTo(graphics.NewPoint(cx-rad*.55, base-rad*1.33), graphics.NewPoint(cx+rad*.55, base-rad*1.33), graphics.NewPoint(cx+rad, base))
	canvas.DrawPath(p, stroke(c, width))
}

func coverGearsArt(canvas *graphics.Canvas, r graphics.Rect) {
	cx := r.X + r.Width*.46
	cy := r.Y + r.Height*.47
	canvas.Save()
	canvas.Translate(cx, cy)
	canvas.Rotate(8)
	for i := 0; i < 10; i++ {
		canvas.Save()
		canvas.Rotate(float32(i) * 36)
		fillRound(canvas, graphics.NewRect(-r.Width*.035, -r.Height*.36, r.Width*.07, r.Height*.12), 2, purple)
		canvas.Restore()
	}
	canvas.Restore()
	strokeOval(canvas, graphics.NewRect(cx-r.Width*.24, cy-r.Height*.24, r.Width*.48, r.Height*.48), purple, r.Width*.07)
	dot(canvas, cx, cy, r.Width*.13, orange)
	dot(canvas, cx, cy, r.Width*.055, purple)
	halftone(canvas, graphics.NewRect(r.X, r.Y+r.Height*.66, r.Width*.44, r.Height*.32), purple, 4, .28)
}

func coverStripesArt(canvas *graphics.Canvas, r graphics.Rect) {
	// Diagonal teal stripes with cream gaps, manually clipped to the cover.
	for i := -8; i < 10; i++ {
		x := r.X + float32(i)*r.Width*.145
		x1, y1 := x-r.Height, r.Y
		x2, y2 := x, r.Y+r.Height
		if ax, ay, bx, by, ok := clipSeg(x1, y1, x2, y2, r); ok {
			canvas.DrawLine(ax, ay, bx, by, stroke(teal, r.Width*.062))
		}
	}
	canvas.Save()
	canvas.Translate(r.X+r.Width*.58, r.Y+r.Height*.54)
	canvas.Rotate(45)
	canvas.DrawRect(graphics.NewRect(-r.Width*.25, -r.Width*.25, r.Width*.50, r.Width*.50), fill(green))
	canvas.Restore()
	halftone(canvas, graphics.NewRect(r.X, r.Y, r.Width*.30, r.Height*.25), green, 4, .35)
}

func clipSeg(x1, y1, x2, y2 float32, r graphics.Rect) (float32, float32, float32, float32, bool) {
	// Liang-Barsky: returns the part of the segment inside r.
	dx, dy := x2-x1, y2-y1
	t0, t1 := float32(0), float32(1)
	clip := func(p, q float32) bool {
		if p == 0 {
			return q >= 0
		}
		t := q / p
		if p < 0 {
			if t > t1 {
				return false
			}
			if t > t0 {
				t0 = t
			}
		} else {
			if t < t0 {
				return false
			}
			if t < t1 {
				t1 = t
			}
		}
		return true
	}
	if !clip(-dx, x1-r.X) || !clip(dx, r.X+r.Width-x1) || !clip(-dy, y1-r.Y) || !clip(dy, r.Y+r.Height-y1) || t0 > t1 {
		return 0, 0, 0, 0, false
	}
	return x1 + t0*dx, y1 + t0*dy, x1 + t1*dx, y1 + t1*dy, true
}

func coverDotsArt(canvas *graphics.Canvas, r graphics.Rect) {
	for y := 0; y < 8; y++ {
		for x := 0; x < 7; x++ {
			rr := 2.2 + float32((x+y)%3)
			dot(canvas, r.X+r.Width*.10+float32(x)*r.Width*.12, r.Y+r.Height*.18+float32(y)*r.Height*.09, rr, orange)
		}
	}
	canvas.DrawRect(graphics.NewRect(r.X, r.Y+r.Height*.80, r.Width, r.Height*.20), fill(graphics.RGB(0x6B, 0x4C, 0x9A)))
}

func coverCompassArt(canvas *graphics.Canvas, r graphics.Rect) {
	cx := r.X + r.Width*.5
	cy := r.Y + r.Height*.48
	for i := 0; i < 4; i++ {
		strokeOval(canvas, graphics.NewRect(cx-r.Width*.36, cy-r.Height*.36, r.Width*.72, r.Height*.72), red, r.Width*.025)
		canvas.Save()
		canvas.Translate(cx, cy)
		canvas.Rotate(float32(i) * 45)
		fillRound(canvas, graphics.NewRect(-r.Width*.025, -r.Height*.36, r.Width*.05, r.Height*.25), 2, orange)
		canvas.Restore()
	}
	dot(canvas, cx, cy, r.Width*.10, red)
	dot(canvas, cx, cy, r.Width*.035, orange)
	halftone(canvas, graphics.NewRect(r.X, r.Y, r.Width*.35, r.Height*.22), red, 4, .3)
}

func coverWavesArt(canvas *graphics.Canvas, r graphics.Rect) {
	canvas.DrawRect(graphics.NewRect(r.X, r.Y, r.Width, r.Height*.45), fill(graphics.RGB(0xF2, 0x9F, 0x30)))
	halftone(canvas, graphics.NewRect(r.X, r.Y, r.Width, r.Height*.5), orange, 4, .35)
	for i := 0; i < 5; i++ {
		wave(canvas, r, r.Y+r.Height*.55+float32(i)*r.Height*.08, r.Height*.035, teal, 2)
	}
}

func paintWaveform(canvas *graphics.Canvas, x, y, width, height, progress float32) {
	// The reference uses a dense bar spectrum, played bars brighter.
	n := 48
	gap := width / float32(n)
	for i := 0; i < n; i++ {
		frac := float32(i) / float32(n)
		amp := float32(.18 + .62*float64(math.Abs(math.Sin(float64(i)*1.7))))
		if i%7 == 0 {
			amp = .95
		}
		if i%11 == 0 {
			amp = .45
		}
		bh := height * amp
		c := white35
		if frac <= progress {
			c = sky
		}
		fillRound(canvas, graphics.NewRect(x+float32(i)*gap, y+(height-bh)/2, gap*.42, bh), 1, c)
	}
}

// drawing primitives

func font(size float32, bold bool) graphics.Font {
	base := theme.DefaultTheme.BaseFont
	if base == nil {
		base = graphics.SystemFont
	}
	face := base.Face()
	if face != nil {
		wgt := weight.Regular
		if bold {
			wgt = weight.Bold
		}
		if m := graphics.MatchFontFace(face.Family(), wgt, spacing.Standard, slant.Upright); m != nil {
			return m.Font(size)
		}
		return face.Font(size)
	}
	return base
}

func text(canvas *graphics.Canvas, s string, x, baseline float32, size float32, bold bool, c graphics.Color) {
	canvas.DrawText(s, x, baseline, font(size, bold), fill(c))
}

func centerText(canvas *graphics.Canvas, s string, cx, baseline, size float32, bold bool, c graphics.Color) {
	f := font(size, bold)
	canvas.DrawText(s, cx-f.TextWidth(s)/2, baseline, f, fill(c))
}

func rightText(canvas *graphics.Canvas, s string, right, baseline, size float32, c graphics.Color) {
	f := font(size, false)
	canvas.DrawText(s, right-f.TextWidth(s), baseline, f, fill(c))
}

func fill(c graphics.Color) *graphics.Paint { p := graphics.NewPaint(); p.SetColor(c); return p }
func stroke(c graphics.Color, width float32) *graphics.Paint {
	p := graphics.NewPaint()
	p.SetColor(c)
	p.SetStyle(1)
	p.SetStrokeWidth(width)
	return p
}

func dot(canvas *graphics.Canvas, x, y, r float32, c graphics.Color) {
	canvas.DrawCircle(x, y, r, fill(c))
}

func fillRound(canvas *graphics.Canvas, r graphics.Rect, rad float32, c graphics.Color) {
	canvas.DrawRoundedRect(r, rad, rad, fill(c))
}

func strokeRound(canvas *graphics.Canvas, r graphics.Rect, rad float32, c graphics.Color, width float32) {
	canvas.DrawRoundedRect(r, rad, rad, stroke(c, width))
}

func triangle(canvas *graphics.Canvas, x, y, ww, hh float32, c graphics.Color) {
	p := graphics.NewPath()
	p.MoveTo(graphics.NewPoint(x, y))
	p.LineTo(graphics.NewPoint(x, y+hh))
	p.LineTo(graphics.NewPoint(x+ww, y+hh/2))
	p.Close()
	canvas.DrawPath(p, fill(c))
}

func strokeOval(canvas *graphics.Canvas, r graphics.Rect, c graphics.Color, width float32) {
	canvas.DrawOval(r, stroke(c, width))
}

func wave(canvas *graphics.Canvas, r graphics.Rect, y, amp float32, c graphics.Color, width float32) {
	p := graphics.NewPath()
	first := true
	for x := r.X; x <= r.X+r.Width; x += 2 {
		yy := y + float32(math.Sin(float64((x-r.X)/r.Width*MathPI*3)))*amp
		if first {
			p.MoveTo(graphics.NewPoint(x, yy))
			first = false
		} else {
			p.LineTo(graphics.NewPoint(x, yy))
		}
	}
	canvas.DrawPath(p, stroke(c, width))
}

const MathPI = 3.141592653589793

func halftone(canvas *graphics.Canvas, r graphics.Rect, c graphics.Color, step, alpha float32) {
	// Color alpha is in the high byte; dots fade toward the bottom.
	base := uint32(c)
	for y := r.Y; y < r.Y+r.Height; y += step {
		for x := r.X; x < r.X+r.Width; x += step {
			edge := (y - r.Y) / maxf(r.Height, 1)
			a := uint32(alpha * 255 * (1 - edge*.55))
			dot(canvas, x, y, step*.22, graphics.Color((base&0x00FFFFFF)|(a<<24)))
		}
	}
}

func maxf(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}

func clipRound(canvas *graphics.Canvas, r graphics.Rect, rad float32, fn func()) {
	// Intentionally no clip: see paintPhone. Every cover painter keeps its
	// strokes inside r so the same drawing works on every backend.
	fn()
}

func chevronDown(canvas *graphics.Canvas, x, y float32, c graphics.Color) {
	p := stroke(c, 2.2)
	canvas.DrawLine(x, y-5, x+9, y+4, p)
	canvas.DrawLine(x+9, y+4, x+18, y-5, p)
}

func paintHeart(canvas *graphics.Canvas, x, y, s float32, filled bool) {
	p := graphics.NewPath()
	p.MoveTo(graphics.NewPoint(x+s*.50, y+s*.92))
	p.CubicTo(graphics.NewPoint(x+s*.08, y+s*.62), graphics.NewPoint(x+s*.00, y+s*.34), graphics.NewPoint(x+s*.18, y+s*.17))
	p.CubicTo(graphics.NewPoint(x+s*.34, y+s*.02), graphics.NewPoint(x+s*.50, y+s*.17), graphics.NewPoint(x+s*.50, y+s*.17))
	p.CubicTo(graphics.NewPoint(x+s*.50, y+s*.17), graphics.NewPoint(x+s*.66, y+s*.02), graphics.NewPoint(x+s*.82, y+s*.17))
	p.CubicTo(graphics.NewPoint(x+s*1.00, y+s*.34), graphics.NewPoint(x+s*.92, y+s*.62), graphics.NewPoint(x+s*.50, y+s*.92))
	p.Close()
	if filled {
		canvas.DrawPath(p, fill(white))
	} else {
		canvas.DrawPath(p, stroke(white, 1.8))
	}
}

func skipBack(canvas *graphics.Canvas, x, y float32, c graphics.Color) {
	fillRound(canvas, graphics.NewRect(x, y, 4, 30), 1, c)
	triangle(canvas, x+5, y, 22, 30, c)
	triangle(canvas, x+27, y, 22, 30, c)
}

func skipForward(canvas *graphics.Canvas, x, y float32, c graphics.Color) {
	triangle(canvas, x, y, 22, 30, c)
	triangle(canvas, x+22, y, 22, 30, c)
	fillRound(canvas, graphics.NewRect(x+45, y, 4, 30), 1, c)
}

func paintListIcon(canvas *graphics.Canvas, x, y float32, c graphics.Color) {
	for i := 0; i < 3; i++ {
		yy := y + float32(i)*8
		dot(canvas, x, yy, 1.7, c)
		strokeLine(canvas, x+5, yy, x+14, yy, c, 1.6)
	}
}

func strokeLine(canvas *graphics.Canvas, x1, y1, x2, y2 float32, c graphics.Color, width float32) {
	canvas.DrawLine(x1, y1, x2, y2, stroke(c, width))
}

func paintHomeIcon(canvas *graphics.Canvas, cx, cy float32, c graphics.Color) {
	p := stroke(c, 1.8)
	canvas.DrawLine(cx-10, cy+1, cx, cy-9, p)
	canvas.DrawLine(cx, cy-9, cx+10, cy+1, p)
	canvas.DrawLine(cx-7, cy, cx-7, cy+11, p)
	canvas.DrawLine(cx+7, cy, cx+7, cy+11, p)
	canvas.DrawLine(cx-7, cy+11, cx+7, cy+11, p)
	canvas.DrawLine(cx-2, cy+11, cx-2, cy+5, p)
	canvas.DrawLine(cx+2, cy+5, cx+2, cy+11, p)
}

func paintCompassIcon(canvas *graphics.Canvas, cx, cy float32, c graphics.Color) {
	canvas.DrawCircle(cx, cy, 10, stroke(c, 1.8))
	triangle(canvas, cx-2, cy-7, 7, 14, c)
	triangle(canvas, cx-3, cy+6, 7, -14, c)
}

func paintLibraryIcon(canvas *graphics.Canvas, cx, cy float32, c graphics.Color) {
	p := stroke(c, 2)
	canvas.DrawLine(cx-8, cy-9, cx-8, cy+9, p)
	canvas.DrawLine(cx-2, cy-13, cx-2, cy+9, p)
	canvas.DrawLine(cx+4, cy-6, cx+4, cy+9, p)
	canvas.DrawLine(cx+9, cy-11, cx+9, cy+9, p)
}

func paintHomeIndicator(canvas *graphics.Canvas, dark bool) {
	c := ink
	if dark {
		c = white
	}
	fillRound(canvas, graphics.NewRect(132, 832, 126, 5), 2.5, c)
}

func textEllipsis(canvas *graphics.Canvas, s string, x, baseline, size float32, bold bool, c graphics.Color, maxWidth float32) {
	f := font(size, bold)
	if f.TextWidth(s) > maxWidth {
		r := []rune(s)
		for len(r) > 0 && f.TextWidth(string(r)+"…") > maxWidth {
			r = r[:len(r)-1]
		}
		s = string(r) + "…"
	}
	canvas.DrawText(s, x, baseline, f, fill(c))
}
