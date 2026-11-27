package tagger

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/cabbagekobe/tunetag/id3v2"
	"github.com/llistochek/yandex-music-downloader/internal/ym"
)

func TestWriteMP3RoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "song.mp3")
	if err := os.WriteFile(path, nil, 0o666); err != nil {
		t.Fatal(err)
	}

	meta := Meta{
		Title:        "Title",
		Album:        "Album",
		Artists:      []string{"Artist 1", "Artist 2"},
		AlbumArtists: []string{"Album Artist"},
		Date:         "2011-09-26 20:00:00",
		TrackNumber:  3,
		DiscNumber:   2,
		Genre:        "rock",
		Lyrics:       "line one\nline two",
		Comment:      "https://music.yandex.ru/album/1/track/2",
		Cover:        []byte{0x89, 'P', 'N', 'G'},
		CoverMIME:    ym.MimePNG,
	}
	if err := Write(path, ym.ContainerMP3, meta); err != nil {
		t.Fatal(err)
	}

	tag, err := id3v2.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if tag.Title() != meta.Title || tag.Album() != meta.Album || tag.AlbumArtist() != "Album Artist" {
		t.Fatalf("unexpected text tags: %+v", tag)
	}
	if trackNumber, _ := tag.TrackNumber(); trackNumber != 3 {
		t.Fatalf("track number = %d, want 3", trackNumber)
	}
	if discNumber, _ := tag.DiscNumber(); discNumber != 2 {
		t.Fatalf("disc number = %d, want 2", discNumber)
	}
	if tag.Genre() != meta.Genre || tag.Year() != 2011 {
		t.Fatalf("unexpected genre/year: %q/%d", tag.Genre(), tag.Year())
	}

	var artists []string
	var urlFrame bool
	var lyricsOK, pictureOK bool
	for _, frame := range tag.Frames {
		switch typed := frame.(type) {
		case *id3v2.TextFrame:
			if typed.FrameID == "TPE1" {
				artists = typed.Text
			}
		case *id3v2.URLFrame:
			if typed.FrameID == "WOAF" && typed.URL == meta.Comment {
				urlFrame = true
			}
		case *id3v2.UnsynchronisedLyricsFrame:
			lyricsOK = typed.Text == meta.Lyrics
		case *id3v2.PictureFrame:
			pictureOK = typed.MIME == string(ym.MimePNG) && typed.PictureType == 3 && len(typed.Data) == len(meta.Cover)
		}
	}
	if len(artists) != 2 || artists[0] != "Artist 1" || artists[1] != "Artist 2" {
		t.Fatalf("artists = %v", artists)
	}
	if !urlFrame || !lyricsOK || !pictureOK {
		t.Fatalf("missing frames: url=%v lyrics=%v picture=%v", urlFrame, lyricsOK, pictureOK)
	}
}

func TestWriteMP3EmptyValuesAreRemoved(t *testing.T) {
	path := filepath.Join(t.TempDir(), "song.mp3")
	if err := os.WriteFile(path, nil, 0o666); err != nil {
		t.Fatal(err)
	}
	if err := Write(path, ym.ContainerMP3, Meta{
		Title:   "",
		Album:   "",
		Comment: "https://example.invalid/track",
	}); err != nil {
		t.Fatal(err)
	}
	tag, err := id3v2.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if tag.Title() != "" || tag.Album() != "" || tag.Artist() != "" || tag.AlbumArtist() != "" {
		t.Fatalf("empty text frames were written: %+v", tag)
	}
	for _, frame := range tag.Frames {
		if typed, ok := frame.(*id3v2.TextFrame); ok {
			if typed.FrameID == "TIT2" || typed.FrameID == "TALB" || typed.FrameID == "TPE1" || typed.FrameID == "TPE2" {
				t.Fatalf("unexpected empty frame %s", typed.FrameID)
			}
		}
	}
}
