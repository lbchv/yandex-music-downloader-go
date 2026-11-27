package tagger

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/llistochek/yandex-music-downloader/internal/ym"
)

// TestSyntheticOutputsOptIn writes one MP3 and one FLAC file to
// YMD_SYNTH_OUT_DIR so they can be inspected with mutagen.
func TestSyntheticOutputsOptIn(t *testing.T) {
	dir := os.Getenv("YMD_SYNTH_OUT_DIR")
	if dir == "" {
		t.Skip("set YMD_SYNTH_OUT_DIR to run this test")
	}
	if err := os.MkdirAll(dir, 0o777); err != nil {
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
		Lyrics:       "lyrics",
		Comment:      "https://music.yandex.ru/album/1/track/2",
		Cover:        []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10},
		CoverMIME:    ym.MimeJPEG,
	}

	mp3Path := filepath.Join(dir, "out.mp3")
	if err := os.WriteFile(mp3Path, []byte("not-real-mp3"), 0o666); err != nil {
		t.Fatal(err)
	}
	if err := Write(mp3Path, ym.ContainerMP3, meta); err != nil {
		t.Fatal(err)
	}

	flacPath := filepath.Join(dir, "out.flac")
	if err := os.WriteFile(flacPath, minimalFLAC(), 0o666); err != nil {
		t.Fatal(err)
	}
	if err := Write(flacPath, ym.ContainerFLAC, meta); err != nil {
		t.Fatal(err)
	}

	for _, level := range []int{0, 1} {
		path := filepath.Join(dir, fmt.Sprintf("empty-%d.m4a", level))
		if err := os.WriteFile(path, minimalM4A(), 0o666); err != nil {
			t.Fatal(err)
		}
		empty := meta
		empty.Artists = nil
		empty.AlbumArtists = nil
		empty.CompatibilityLevel = level
		if err := Write(path, ym.ContainerMP4, empty); err != nil {
			t.Fatal(err)
		}
	}
}
