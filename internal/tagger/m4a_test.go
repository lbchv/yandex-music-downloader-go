package tagger

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/cabbagekobe/tunetag/mp4"
	"github.com/llistochek/yandex-music-downloader/internal/ym"
)

func minimalM4A() []byte {
	ftyp := makeBox("ftyp", []byte("M4A \x00\x00\x00\x00M4A "))
	moov := makeBox("moov", makeBox("udta", makeBox("meta", newMetaBody())))
	return append(ftyp, moov...)
}

func valuesForKey(list *mp4.Ilst, key string) []string {
	var values []string
	for _, item := range list.Items {
		if item.Key != key {
			continue
		}
		for _, atom := range item.Data {
			values = append(values, atom.String())
		}
	}
	return values
}

func writeM4ATestFile(t *testing.T, compatibilityLevel int) (*mp4.File, Meta) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "song.m4a")
	if err := os.WriteFile(path, minimalM4A(), 0o666); err != nil {
		t.Fatal(err)
	}
	meta := Meta{
		Title:              "Title",
		Album:              "Album",
		Artists:            []string{"Artist 1", "Artist 2"},
		AlbumArtists:       []string{"Album Artist"},
		Date:               "2011-09-26 20:00:00",
		TrackNumber:        3,
		DiscNumber:         2,
		Genre:              "rock",
		Lyrics:             "lyrics",
		Comment:            "https://music.yandex.ru/album/1/track/2",
		Cover:              []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A},
		CoverMIME:          ym.MimePNG,
		CompatibilityLevel: compatibilityLevel,
	}
	if err := Write(path, ym.ContainerMP4, meta); err != nil {
		t.Fatal(err)
	}
	file, err := mp4.Read(path)
	if err != nil {
		t.Fatal(err)
	}
	return file, meta
}

func TestWriteM4ARoundTripCompatibilityZero(t *testing.T) {
	file, meta := writeM4ATestFile(t, 0)
	list := file.Tag
	if list.Title() != meta.Title || list.Album() != meta.Album {
		t.Fatalf("title/album = %q/%q", list.Title(), list.Album())
	}
	if got := valuesForKey(list, mp4.KeyArtist); len(got) != 2 || got[0] != "Artist 1" || got[1] != "Artist 2" {
		t.Fatalf("artist values = %v", got)
	}
	if got := valuesForKey(list, mp4.KeyAlbumArtist); len(got) != 1 || got[0] != "Album Artist" {
		t.Fatalf("album artist values = %v", got)
	}
	if track, total := list.Track(); track != 3 || total != 0 {
		t.Fatalf("track = %d/%d", track, total)
	}
	if disc, total := list.Disc(); disc != 2 || total != 0 {
		t.Fatalf("disc = %d/%d", disc, total)
	}
	if list.Date() != meta.Date || list.GenreText() != meta.Genre || list.Comment() != meta.Comment {
		t.Fatalf("date/genre/comment = %q/%q/%q", list.Date(), list.GenreText(), list.Comment())
	}
	if got := valuesForKey(list, "\xa9lyr"); len(got) != 1 || got[0] != meta.Lyrics {
		t.Fatalf("lyrics = %v", got)
	}
	pictures := list.Pictures()
	if len(pictures) != 1 || pictures[0].TypeCode != mp4.DataTypePNG || !bytes.Equal(pictures[0].Payload, meta.Cover) {
		t.Fatalf("unexpected cover: %+v", pictures)
	}
}

func TestWriteM4ARoundTripCompatibilityOne(t *testing.T) {
	file, _ := writeM4ATestFile(t, 1)
	if got := valuesForKey(file.Tag, mp4.KeyArtist); len(got) != 1 || got[0] != "Artist 1; Artist 2" {
		t.Fatalf("artist values = %v", got)
	}
}

func TestWriteM4AEmptyArtistsCompatibilityOne(t *testing.T) {
	path := filepath.Join(t.TempDir(), "song.m4a")
	if err := os.WriteFile(path, minimalM4A(), 0o666); err != nil {
		t.Fatal(err)
	}
	if err := Write(path, ym.ContainerMP4, Meta{
		Title:              "Title",
		Album:              "Album",
		Comment:            "https://example.invalid/track",
		CompatibilityLevel: 1,
	}); err != nil {
		t.Fatal(err)
	}
	file, err := mp4.Read(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := valuesForKey(file.Tag, mp4.KeyArtist); len(got) != 1 || got[0] != "" {
		t.Fatalf("artist values = %v, want one empty string", got)
	}
}

func TestWriteM4AEmptyArtists(t *testing.T) {
	path := filepath.Join(t.TempDir(), "song.m4a")
	if err := os.WriteFile(path, minimalM4A(), 0o666); err != nil {
		t.Fatal(err)
	}
	if err := Write(path, ym.ContainerMP4, Meta{
		Title:   "Title",
		Album:   "Album",
		Comment: "https://example.invalid/track",
	}); err != nil {
		t.Fatal(err)
	}
	file, err := mp4.Read(path)
	if err != nil {
		t.Fatal(err)
	}
	list := file.Tag
	if got := valuesForKey(list, mp4.KeyArtist); len(got) != 0 {
		t.Fatalf("artist values = %v, want empty", got)
	}
	if got := valuesForKey(list, mp4.KeyAlbumArtist); len(got) != 0 {
		t.Fatalf("album artist values = %v, want empty", got)
	}
	found := false
	for _, item := range list.Items {
		if item.Key == mp4.KeyArtist {
			found = true
			if len(item.Data) != 0 {
				t.Fatalf("empty artist item has %d data atoms", len(item.Data))
			}
		}
	}
	if !found {
		t.Fatal("artist item was not written")
	}
}
