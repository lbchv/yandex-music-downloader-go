package cli

import (
	"testing"
	"time"

	"github.com/llistochek/yandex-music-downloader/internal/ym"
)

func TestTagDate(t *testing.T) {
	tests := []struct {
		name  string
		album ym.Album
		want  string
	}{
		{
			name: "offset release date is converted to UTC",
			album: ym.Album{
				ReleaseDate: strPtr("2011-09-27T00:00:00+04:00"),
				Year:        intPtr(1991),
			},
			want: "2011-09-26 20:00:00",
		},
		{
			name:  "year fallback",
			album: ym.Album{Year: intPtr(1991)},
			want:  "1991",
		},
		{
			name:  "empty album",
			album: ym.Album{},
			want:  "",
		},
		{
			name:  "naive fractional date",
			album: ym.Album{ReleaseDate: strPtr("2011-09-27T00:00:00.123")},
			want:  time.Date(2011, 9, 27, 0, 0, 0, 123000000, time.Local).UTC().Format("2006-01-02 15:04:05"),
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := tagDate(&test.album)
			if err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Fatalf("tagDate() = %q, want %q", got, test.want)
			}
		})
	}
	if _, err := tagDate(&ym.Album{ReleaseDate: strPtr("not-a-date")}); err == nil {
		t.Fatal("expected an error for an invalid release date")
	}
}

func TestBuildMeta(t *testing.T) {
	track := &ym.Track{
		ID:      "100",
		Title:   strPtr("Song"),
		Version: strPtr("Remix"),
		Artists: []ym.Artist{{ID: idPtr("7"), Name: strPtr("Artist")}},
		Albums: []ym.Album{{
			ID:          idPtr("42"),
			Title:       strPtr("Album"),
			Version:     strPtr("Deluxe"),
			Year:        intPtr(2020),
			ReleaseDate: strPtr("2020-12-14T00:00:00+03:00"),
			Genre:       strPtr("rock"),
			TrackCount:  intPtr(10),
			Artists:     []ym.Artist{{ID: idPtr("7"), Name: strPtr("Artist")}},
			TrackPosition: &ym.TrackPosition{
				Index:  intPtr(3),
				Volume: intPtr(2),
			},
		}},
	}
	cover := &albumCover{data: []byte{1, 2, 3}, mime: ym.MimeJPEG}
	meta, err := buildMeta(track, "lyrics", cover, 0)
	if err != nil {
		t.Fatal(err)
	}
	if meta.Title != "Song (Remix)" || meta.Album != "Album (Deluxe)" {
		t.Fatalf("titles = %q/%q", meta.Title, meta.Album)
	}
	if len(meta.Artists) != 1 || meta.Artists[0] != "Artist" || len(meta.AlbumArtists) != 1 {
		t.Fatalf("artists = %v / %v", meta.Artists, meta.AlbumArtists)
	}
	if meta.TrackNumber != 3 || meta.DiscNumber != 2 || meta.Genre != "rock" || meta.Lyrics != "lyrics" {
		t.Fatalf("unexpected meta: %+v", meta)
	}
	if meta.Date != "2020-12-13 21:00:00" {
		t.Fatalf("date = %q", meta.Date)
	}
	if meta.Comment != "https://music.yandex.ru/album/42/track/100" {
		t.Fatalf("comment = %q", meta.Comment)
	}
	if len(meta.Cover) != 3 || meta.CoverMIME != ym.MimeJPEG || meta.CompatibilityLevel != 0 {
		t.Fatalf("cover meta = %+v", meta)
	}

	empty, err := buildMeta(&ym.Track{ID: "1", Title: strPtr("T")}, "", nil, 1)
	if err != nil {
		t.Fatal(err)
	}
	if empty.Album != "" || empty.Comment != "https://music.yandex.ru/album/None/track/1" {
		t.Fatalf("empty album meta = %+v", empty)
	}
	if empty.Date != "" || empty.TrackNumber != 0 || empty.DiscNumber != 0 {
		t.Fatalf("empty album numbers/date = %+v", empty)
	}
}

func TestReplaceExtension(t *testing.T) {
	tests := map[string]string{
		"a/b/song.m4a":     "a/b/song.lrc",
		"a/b/song.tar.m4a": "a/b/song.tar.lrc",
		"a/b/.hidden.m4a":  "a/b/.hidden.lrc",
		"a/b/song":         "a/b/song.lrc",
		"a/b/.hidden":      "a/b/.hidden.lrc",
	}
	for input, want := range tests {
		if got := replaceExtension(input, ".lrc"); got != want {
			t.Fatalf("replaceExtension(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestFormatInfo(t *testing.T) {
	tests := []struct {
		info *ym.CustomDownloadInfo
		want string
	}{
		{&ym.CustomDownloadInfo{FileFormat: ym.FileFormat{Codec: ym.CodecFLAC}, Bitrate: 1411}, "[FLAC 1411kbps]"},
		{&ym.CustomDownloadInfo{FileFormat: ym.FileFormat{Codec: ym.CodecAAC}, Bitrate: 0}, "[AAC]"},
	}
	for _, test := range tests {
		if got := formatInfo(test.info); got != test.want {
			t.Fatalf("formatInfo() = %q, want %q", got, test.want)
		}
	}
}

func strPtr(value string) *string { return &value }
func intPtr(value int) *int       { return &value }
func idPtr(value string) *ym.ID {
	id := ym.ID(value)
	return &id
}
