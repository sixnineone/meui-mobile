package hummockapp

import (
	"fmt"
	"strings"
)

// Track is one real, openly licensed item in the Hummock catalogue. The
// streams are Jamendo MP3s discovered through the Openverse API; the two
// videos are Wikimedia Commons WebM files. Cover art is downloaded from the
// provider thumbnail endpoint and embedded with the app, so playback does not
// depend on the artwork host being reachable.
type Track struct {
	Slug       string
	Title      string
	Artist     string
	Album      string
	Stream     string
	Cover      string // hummock:// resource URI
	License    string
	LicenseURL string
	SourceURL  string
	DurationMS int64
	Video      bool
}

func (t Track) Badge() string {
	if t.Video {
		return "VIDEO"
	}
	return ""
}

var playlist = []Track{
	{
		Slug: "ambient-flight", Title: "Ambient Flight (Electro Vocal Mix)", Artist: "Zeropage",
		Album: "Ambient Pills", Stream: "https://prod-1.storage.jamendo.com/?trackid=20237&format=mp32",
		Cover: "hummock://covers/ambient-flight.jpg", DurationMS: 264000,
		License: "CC BY 3.0", LicenseURL: "https://creativecommons.org/licenses/by/3.0/",
		SourceURL: "https://www.jamendo.com/track/20237",
	},
	{
		Slug: "ambient-india", Title: "Ambient India", Artist: "Zeropage",
		Album: "Ambient Pills", Stream: "https://prod-1.storage.jamendo.com/?trackid=20232&format=mp32",
		Cover: "hummock://covers/ambient-india.jpg", DurationMS: 386000,
		License: "CC BY 3.0", LicenseURL: "https://creativecommons.org/licenses/by/3.0/",
		SourceURL: "https://www.jamendo.com/track/20232",
	},
	{
		Slug: "electronic-jazz", Title: "Jazyus - Electronic Jazz", Artist: "Jazyus & EdSeGaMe",
		Album: "Fanaplayers", Stream: "https://prod-1.storage.jamendo.com/?trackid=1091301&format=mp32",
		Cover: "hummock://covers/electronic-jazz.jpg", DurationMS: 319000,
		License: "CC BY-SA 3.0", LicenseURL: "https://creativecommons.org/licenses/by-sa/3.0/",
		SourceURL: "https://www.jamendo.com/track/1091301",
	},
	{
		Slug: "island-joy", Title: "An Island of Joy (In a Sea of Electronic Dreams)", Artist: "Doc",
		Album: "An Island of Joy", Stream: "https://prod-1.storage.jamendo.com/?trackid=44952&format=mp32",
		Cover: "hummock://covers/island-joy.jpg", DurationMS: 1801000,
		License: "CC BY 3.0", LicenseURL: "https://creativecommons.org/licenses/by/3.0/",
		SourceURL: "https://www.jamendo.com/track/44952",
	},
	{
		Slug: "electronically-yours", Title: "Electronically Yours", Artist: "Groove Generator",
		Album: "Multi-Colored Soundscapes", Stream: "https://prod-1.storage.jamendo.com/?trackid=338443&format=mp32",
		Cover: "hummock://covers/electronically-yours.jpg", DurationMS: 429000,
		License: "CC BY-SA 3.0", LicenseURL: "https://creativecommons.org/licenses/by-sa/3.0/",
		SourceURL: "https://www.jamendo.com/track/338443",
	},
	{
		Slug: "jazz-cantina", Title: "Jazz Cantina", Artist: "Mazelo Nostra",
		Album: "Midnight Grooves", Stream: "https://prod-1.storage.jamendo.com/?trackid=1227396&format=mp32",
		Cover: "hummock://covers/jazz-cantina.jpg", DurationMS: 255000,
		License: "CC BY-SA 3.0", LicenseURL: "https://creativecommons.org/licenses/by-sa/3.0/",
		SourceURL: "https://www.jamendo.com/track/1227396",
	},
	{
		Slug: "midnight-jazz", Title: "Midnight Jazz Beat", Artist: "Mazelo Nostra",
		Album: "Midnight Grooves", Stream: "https://prod-1.storage.jamendo.com/?trackid=1543583&format=mp32",
		Cover: "hummock://covers/midnight-jazz.jpg", DurationMS: 258000,
		License: "CC BY-SA 3.0", LicenseURL: "https://creativecommons.org/licenses/by-sa/3.0/",
		SourceURL: "https://www.jamendo.com/track/1543583",
	},
	{
		Slug: "jingle-jazz", Title: "Jingle Jazz", Artist: "Quantum Jazz",
		Album: "Hand In Space", Stream: "https://prod-1.storage.jamendo.com/?trackid=355482&format=mp32",
		Cover: "hummock://covers/jingle-jazz.jpg", DurationMS: 538000,
		License: "CC BY-SA 3.0", LicenseURL: "https://creativecommons.org/licenses/by-sa/3.0/",
		SourceURL: "https://www.jamendo.com/track/355482",
	},
	{
		Slug: "vintage-acoustic", Title: "Vintage (Acoustic)", Artist: "Daniel Bautista",
		Album: "Madera Y Bronce", Stream: "https://prod-1.storage.jamendo.com/?trackid=283598&format=mp32",
		Cover: "hummock://covers/vintage-acoustic.jpg", DurationMS: 191000,
		License: "CC BY-SA 3.0", LicenseURL: "https://creativecommons.org/licenses/by-sa/3.0/",
		SourceURL: "https://www.jamendo.com/track/283598",
	},
	{
		Slug: "love-theme", Title: "Love Theme (Acoustic)", Artist: "Daniel Bautista",
		Album: "Madera Y Bronce", Stream: "https://prod-1.storage.jamendo.com/?trackid=283542&format=mp32",
		Cover: "hummock://covers/love-theme.jpg", DurationMS: 193000,
		License: "CC BY-SA 3.0", LicenseURL: "https://creativecommons.org/licenses/by-sa/3.0/",
		SourceURL: "https://www.jamendo.com/track/283542",
	},
	{
		Slug: "spirit-world", Title: "The Spirit World", Artist: "Josh Woodward",
		Album: "Crawford Street", Stream: "https://prod-1.storage.jamendo.com/?trackid=582244&format=mp32",
		Cover: "hummock://covers/spirit-world.jpg", DurationMS: 229000,
		License: "CC BY 3.0", LicenseURL: "https://creativecommons.org/licenses/by/3.0/",
		SourceURL: "https://www.jamendo.com/track/582244",
	},
	{
		Slug: "after-work", Title: "After Work Chillout", Artist: "Luke McKenty",
		Album: "After Work Chillout", Stream: "https://prod-1.storage.jamendo.com/?trackid=828263&format=mp32",
		Cover: "hummock://covers/after-work.jpg", DurationMS: 308000,
		License: "CC BY-SA 3.0", LicenseURL: "https://creativecommons.org/licenses/by-sa/3.0/",
		SourceURL: "https://www.jamendo.com/track/828263",
	},
	{
		Slug: "santorini", Title: "Santorini (Chillout Version)", Artist: "zero-project",
		Album: "Santorini", Stream: "https://prod-1.storage.jamendo.com/?trackid=1634731&format=mp32",
		Cover: "hummock://covers/santorini.jpg", DurationMS: 375000,
		License: "CC BY 3.0", LicenseURL: "https://creativecommons.org/licenses/by/3.0/",
		SourceURL: "https://www.jamendo.com/track/1634731",
	},
	{
		Slug: "le-piano", Title: "Le Piano", Artist: "Torley on Piano",
		Album: "Solo Piano 7", Stream: "https://prod-1.storage.jamendo.com/?trackid=150798&format=mp32",
		Cover: "hummock://covers/le-piano.jpg", DurationMS: 122000,
		License: "CC BY-SA 3.0", LicenseURL: "https://creativecommons.org/licenses/by-sa/3.0/",
		SourceURL: "https://www.jamendo.com/track/150798",
	},
	{
		Slug: "world-calling", Title: "The World Is Calling Me", Artist: "Ground & Leaves",
		Album: "Grain of Sand", Stream: "https://prod-1.storage.jamendo.com/?trackid=914766&format=mp32",
		Cover: "hummock://covers/world-calling.jpg", DurationMS: 143000,
		License: "CC BY-SA 3.0", LicenseURL: "https://creativecommons.org/licenses/by-sa/3.0/",
		SourceURL: "https://www.jamendo.com/track/914766",
	},
	{
		Slug: "sintel", Title: "Sintel — Trailer", Artist: "Blender Foundation",
		Album: "Sintel", Stream: "https://media.w3.org/2010/05/sintel/trailer.mp4",
		Cover: "hummock://covers/sintel.png", DurationMS: 52000, Video: true,
		License: "CC BY 3.0", LicenseURL: "https://creativecommons.org/licenses/by/3.0/",
		SourceURL: "https://durian.blender.org/",
	},
	{
		Slug: "bunny", Title: "Big Buck Bunny — Trailer", Artist: "Blender Foundation",
		Album: "Big Buck Bunny", Stream: "https://media.w3.org/2010/05/bunny/trailer.mp4",
		Cover: "hummock://covers/bunny.png", DurationMS: 33000, Video: true,
		License: "CC BY 3.0", LicenseURL: "https://creativecommons.org/licenses/by/3.0/",
		SourceURL: "https://peach.blender.org/",
	},
}

// playlistQML renders the catalogue as a QML model array. The Hummock QML
// keeps `__PLAYLIST__` placeholders and New substitutes this string, so the
// stream metadata and the visible list cannot drift apart.
func playlistQML() string {
	var b strings.Builder
	b.WriteByte('[')
	for i, t := range playlist {
		if i > 0 {
			b.WriteByte(',')
		}
		meta := formatDuration(t.DurationMS) + " · " + t.License
		fmt.Fprintf(&b, `{ id: %q, title: %q, artist: %q, album: %q, cover: %q, badge: %q, meta: %q }`,
			t.Slug, t.Title, t.Artist, t.Album, t.Cover, t.Badge(), meta)
	}
	b.WriteByte(']')
	return b.String()
}

func formatDuration(ms int64) string {
	if ms < 0 {
		ms = 0
	}
	sec := ms / 1000
	return fmt.Sprintf("%d:%02d", sec/60, sec%60)
}
