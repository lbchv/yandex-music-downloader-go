package tagger

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/cabbagekobe/tunetag/mp4"
	"github.com/llistochek/yandex-music-downloader/internal/ym"
)

// TestRealM4AOptIn validates the writer against a real Yandex Music
// file. It is skipped unless both paths are provided:
//
//	YMD_REAL_M4A=/path/to/source.m4a YMD_REAL_M4A_OUT=/tmp/out.m4a \
//	  go test ./internal/tagger -run TestRealM4AOptIn -v
func TestRealM4AOptIn(t *testing.T) {
	source := os.Getenv("YMD_REAL_M4A")
	output := os.Getenv("YMD_REAL_M4A_OUT")
	if source == "" || output == "" {
		t.Skip("set YMD_REAL_M4A and YMD_REAL_M4A_OUT to run this test")
	}
	data, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(output), 0o777); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(output, data, 0o666); err != nil {
		t.Fatal(err)
	}

	meta := Meta{
		Title:        "Liquid Rhapsody",
		Album:        "Liquid Rhapsody",
		Artists:      []string{"Metronome", "Shinouda"},
		AlbumArtists: []string{"Metronome", "Shinouda"},
		Date:         "2020-12-13 21:00:00",
		TrackNumber:  1,
		DiscNumber:   1,
		Genre:        "trance",
		Lyrics:       "test lyrics",
		Comment:      "https://music.yandex.ru/album/12703206/track/73277307",
	}
	if coverPath := os.Getenv("YMD_REAL_COVER"); coverPath != "" {
		cover, err := os.ReadFile(coverPath)
		if err != nil {
			t.Fatal(err)
		}
		meta.Cover = cover
		meta.CoverMIME = ym.MimeJPEG
	}

	// The real file already has tags; force a larger ilst so the full
	// rewrite path with cover art is exercised.
	meta.CompatibilityLevel = 0
	if err := Write(output, ym.ContainerMP4, meta); err != nil {
		t.Fatal(err)
	}

	file, err := mp4.Read(output)
	if err != nil {
		t.Fatal(err)
	}
	list := file.Tag
	if list.Title() != meta.Title || list.Album() != meta.Album {
		t.Fatalf("title/album = %q/%q", list.Title(), list.Album())
	}
	if got := valuesForKey(list, mp4.KeyArtist); len(got) != 2 || got[0] != "Metronome" || got[1] != "Shinouda" {
		t.Fatalf("artists = %v", got)
	}
	if list.Date() != meta.Date || list.GenreText() != meta.Genre || list.Comment() != meta.Comment {
		t.Fatalf("date/genre/comment = %q/%q/%q", list.Date(), list.GenreText(), list.Comment())
	}
	if got := valuesForKey(list, "\xa9lyr"); len(got) != 1 || got[0] != meta.Lyrics {
		t.Fatalf("lyrics = %v", got)
	}
	if len(meta.Cover) > 0 {
		pictures := list.Pictures()
		if len(pictures) != 1 || pictures[0].TypeCode != mp4.DataTypeJPEG {
			t.Fatalf("cover was not embedded: %+v", pictures)
		}
	}
}
