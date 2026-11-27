package tagger

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/cabbagekobe/tunetag/id3v1"
	"github.com/llistochek/yandex-music-downloader/internal/ym"
)

func mp3WithV1(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "song.mp3")
	if err := os.WriteFile(path, []byte("audio"), 0o666); err != nil {
		t.Fatal(err)
	}
	old := &id3v1.Tag{
		Title:   "Old",
		Artist:  "Old Artist",
		Album:   "Old Album",
		Year:    "1999",
		Comment: "Old Comment",
		Track:   9,
		Genre:   17,
	}
	if err := old.WriteFile(path); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestUpdateExistingID3v1(t *testing.T) {
	path := mp3WithV1(t)
	if err := Write(path, ym.ContainerMP3, Meta{
		Title:       "New",
		Album:       "New Album",
		Artists:     []string{"Artist 1", "Artist 2"},
		Date:        "2011-09-26 20:00:00",
		TrackNumber: 3,
		Genre:       "Rock",
		Comment:     "https://example.invalid/track",
	}); err != nil {
		t.Fatal(err)
	}
	tag, err := id3v1.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if tag.Title != "New" || tag.Artist != "Artist 1" || tag.Album != "New Album" {
		t.Fatalf("unexpected ID3v1 text: %+v", tag)
	}
	if tag.Year != "2011" || tag.Track != 3 || tag.Genre != 17 {
		t.Fatalf("unexpected ID3v1 year/track/genre: %+v", tag)
	}
	if tag.Comment != "" {
		t.Fatalf("comment = %q, want empty (no COMM frame)", tag.Comment)
	}
}

func TestNoNewID3v1IsCreated(t *testing.T) {
	path := filepath.Join(t.TempDir(), "song.mp3")
	if err := os.WriteFile(path, nil, 0o666); err != nil {
		t.Fatal(err)
	}
	if err := Write(path, ym.ContainerMP3, Meta{Title: "Title", Comment: "https://example.invalid/track"}); err != nil {
		t.Fatal(err)
	}
	if _, err := id3v1.ReadFile(path); !errors.Is(err, id3v1.ErrNoTag) {
		t.Fatalf("ID3v1 tag should not be created, err = %v", err)
	}
}

func TestID3v1GenreAndLatin1(t *testing.T) {
	if got := id3v1Genre("Rock"); got != 17 {
		t.Fatalf("id3v1Genre(Rock) = %d, want 17", got)
	}
	if got := id3v1Genre("17"); got != 17 {
		t.Fatalf("id3v1Genre(17) = %d, want 17", got)
	}
	if got := id3v1Genre("(17)"); got != 17 {
		t.Fatalf("id3v1Genre((17)) = %d, want 17", got)
	}
	if got := id3v1Genre("rock"); got != id3v1.GenreNone {
		t.Fatalf("id3v1Genre(rock) = %d, want %d", got, id3v1.GenreNone)
	}
	if got := id3v1Genre("255"); got != id3v1.GenreNone {
		t.Fatalf("id3v1Genre(255) = %d, want %d", got, id3v1.GenreNone)
	}
	if got := id3v1Genre("17 "); got != id3v1.GenreNone {
		t.Fatalf("id3v1Genre(17 ) = %d, want %d", got, id3v1.GenreNone)
	}
	if got := latin1String("Привет", 30); got != "??????" {
		t.Fatalf("latin1String = %q", got)
	}
	if got := latin1String("abcdef", 3); got != "abc" {
		t.Fatalf("latin1String truncation = %q", got)
	}
}
