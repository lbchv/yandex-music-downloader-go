package ym

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

func TestPlaylistEndpoints(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/playlist/owner/3":
			fmt.Fprint(w, `{"result":{"owner":{"uid":123},"kind":3,"trackCount":2,"tracks":[{"id":"1"},{"id":"2"}]}}`)
		case "/users/123/playlists/3":
			fmt.Fprint(w, `{"result":{"owner":{"uid":123},"kind":3,"trackCount":2,"tracks":[{"id":"10"},{"id":"20"}]}}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	client := testClient(server.URL, 1)

	playlist, err := client.Playlist(context.Background(), "owner/3")
	if err != nil {
		t.Fatal(err)
	}
	if playlist == nil || playlist.Owner == nil || playlist.Owner.UID.String() != "123" || playlist.Kind.String() != "3" {
		t.Fatalf("unexpected playlist: %+v", playlist)
	}
	if playlist.TrackCount == nil || *playlist.TrackCount != 2 || len(playlist.Tracks) != 2 {
		t.Fatalf("unexpected playlist tracks: %+v", playlist)
	}

	full, err := client.UsersPlaylist(context.Background(), "123", "3")
	if err != nil {
		t.Fatal(err)
	}
	if full == nil || len(full.Tracks) != 2 || full.Tracks[0].ID.String() != "10" {
		t.Fatalf("unexpected users playlist: %+v", full)
	}
}

func TestLyricsEndpointAndDownload(t *testing.T) {
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/tracks/123/lyrics":
			query := r.URL.Query()
			if query.Get("format") != "LRC" {
				t.Errorf("format = %q", query.Get("format"))
			}
			ts, err := strconv.ParseInt(query.Get("timeStamp"), 10, 64)
			if err != nil {
				t.Errorf("timeStamp: %v", err)
			}
			want, err := SignLyrics("123", ts)
			if err != nil {
				t.Errorf("SignLyrics: %v", err)
			}
			if query.Get("sign") != want {
				t.Errorf("sign = %q, want %q", query.Get("sign"), want)
			}
			fmt.Fprintf(w, `{"result":{"downloadUrl":%q}}`, server.URL+"/lyrics.txt")
		case "/lyrics.txt":
			if got := r.Header.Get("Authorization"); got != "" {
				t.Errorf("lyrics download has Authorization: %q", got)
			}
			fmt.Fprint(w, "line one\nline two")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := testClient(server.URL, 1)
	lyrics, err := client.Lyrics(context.Background(), &Track{ID: "123"}, "LRC")
	if err != nil {
		t.Fatal(err)
	}
	if lyrics == nil || lyrics.DownloadURL == "" {
		t.Fatalf("unexpected lyrics: %+v", lyrics)
	}
	text, err := client.FetchLyrics(context.Background(), lyrics.DownloadURL)
	if err != nil {
		t.Fatal(err)
	}
	if text != "line one\nline two" {
		t.Fatalf("text = %q", text)
	}
}

func TestCoverURLAndMIME(t *testing.T) {
	tests := []struct {
		uri        string
		resolution int
		want       string
	}{
		{"avatars.yandex.net/x/%%", 400, "https://avatars.yandex.net/x/400x400"},
		{"avatars.yandex.net/x/%%", -1, "https://avatars.yandex.net/x/orig"},
	}
	for _, test := range tests {
		if got := CoverURL(test.uri, test.resolution); got != test.want {
			t.Fatalf("CoverURL(%q, %d) = %q, want %q", test.uri, test.resolution, got, test.want)
		}
	}

	jpeg := []byte{0xFF, 0xD8, 0xFF, 0xE0}
	png := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}
	if mime, ok := GuessMIME(jpeg); !ok || mime != MimeJPEG {
		t.Fatalf("JPEG detection = %q, %v", mime, ok)
	}
	if mime, ok := GuessMIME(png); !ok || mime != MimePNG {
		t.Fatalf("PNG detection = %q, %v", mime, ok)
	}
	if _, ok := GuessMIME([]byte("not an image")); ok {
		t.Fatal("unknown data was detected as an image")
	}
}
