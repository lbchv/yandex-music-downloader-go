package tagger

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"github.com/cabbagekobe/tunetag/flac"
	"github.com/llistochek/yandex-music-downloader/internal/ym"
)

func minimalFLAC() []byte {
	info := make([]byte, 34)
	binary.BigEndian.PutUint16(info[0:2], 4096)
	binary.BigEndian.PutUint16(info[2:4], 4096)
	packed := uint64(44100)<<44 | uint64(1)<<41 | uint64(15)<<36 // 44.1kHz, 2 channels, 16 bps
	binary.BigEndian.PutUint64(info[10:18], packed)

	data := []byte("fLaC")
	data = append(data, 0x80, 0x00, 0x00, 34) // last block, STREAMINFO, 34 bytes
	data = append(data, info...)
	return data
}

func TestWriteFLACRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "song.flac")
	if err := os.WriteFile(path, minimalFLAC(), 0o666); err != nil {
		t.Fatal(err)
	}

	meta := Meta{
		Title:        "Title",
		Album:        "Album",
		Artists:      []string{"Artist 1", "Artist 2"},
		AlbumArtists: []string{"Album Artist"},
		Date:         "2011",
		TrackNumber:  3,
		DiscNumber:   2,
		Genre:        "rock",
		Lyrics:       "lyrics",
		Comment:      "https://music.yandex.ru/album/1/track/2",
		Cover:        []byte{0x89, 'P', 'N', 'G'},
		CoverMIME:    ym.MimePNG,
	}
	if err := Write(path, ym.ContainerFLAC, meta); err != nil {
		t.Fatal(err)
	}

	file, err := flac.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	comments := file.VorbisComment()
	checks := map[string]string{
		"title":       meta.Title,
		"album":       meta.Album,
		"date":        meta.Date,
		"tracknumber": "3",
		"discnumber":  "2",
		"genre":       meta.Genre,
		"lyrics":      meta.Lyrics,
		"comment":     meta.Comment,
	}
	for key, want := range checks {
		if got := comments.First(key); got != want {
			t.Fatalf("%s = %q, want %q", key, got, want)
		}
	}
	if got := comments.Get("artist"); len(got) != 2 || got[0] != "Artist 1" || got[1] != "Artist 2" {
		t.Fatalf("artist = %v", got)
	}
	if got := comments.First("albumartist"); got != "Album Artist" {
		t.Fatalf("albumartist = %q", got)
	}

	pictures := file.Pictures()
	if len(pictures) != 1 {
		t.Fatalf("pictures = %d, want 1", len(pictures))
	}
	if pictures[0].PictureType != 3 || pictures[0].MIME != string(ym.MimePNG) || !bytes.Equal(pictures[0].Data, meta.Cover) {
		t.Fatalf("unexpected picture: %+v", pictures[0])
	}
}
