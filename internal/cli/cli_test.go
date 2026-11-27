package cli

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cabbagekobe/tunetag/id3v2"
	"github.com/llistochek/yandex-music-downloader/internal/ym"
)

const fakeAlbumJSON = `{"result":{
  "id":42,"title":"Album","trackCount":1,"available":true,"metaType":"music",
  "year":2020,"releaseDate":"2020-12-14T00:00:00+03:00","genre":"rock",
  "artists":[{"id":7,"name":"Artist"}],
  "volumes":[[{
     "id":"100","title":"Song","available":true,
     "artists":[{"id":7,"name":"Artist"}],
     "albums":[{"id":42,"title":"Album","trackCount":1,"year":2020,
       "releaseDate":"2020-12-14T00:00:00+03:00","genre":"rock",
       "artists":[{"id":7,"name":"Artist"}],
       "trackPosition":{"index":1,"volume":1}}]
  }]]
}}`

func TestRunEndToEnd(t *testing.T) {
	hits := map[string]int{}
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits[r.URL.Path]++
		switch r.URL.Path {
		case "/account/status":
			fmt.Fprint(w, `{"result":{}}`)
		case "/albums/42/with-tracks":
			fmt.Fprint(w, fakeAlbumJSON)
		case "/get-file-info":
			fmt.Fprintf(w, `{"result":{"downloadInfo":{"quality":"nq","codec":"mp3","urls":[%q],"bitrate":320}}}`, server.URL+"/file")
		case "/file":
			fmt.Fprint(w, "not-real-mp3")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	oldNewClient := newClient
	defer func() { newClient = oldNewClient }()
	newClient = func(token string, opts ym.Options) *ym.Client {
		opts.BaseURL = server.URL
		return ym.NewClient(token, opts)
	}

	dir := t.TempDir()
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), []string{
		"--token", "test",
		"--album-id", "42",
		"--quality", "1",
		"--dir", dir,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("Run() = %d, stderr=%s", code, stderr.String())
	}
	expectedPath := filepath.Join(dir, "Artist", "Album", "1 - Song.mp3")
	if !strings.Contains(stdout.String(), "[1/1] [MP3 320kbps] Загружается "+expectedPath) {
		t.Fatalf("unexpected stdout:\n%s", stdout.String())
	}
	if _, err := os.Stat(expectedPath); err != nil {
		t.Fatalf("output file missing: %v", err)
	}

	tag, err := id3v2.ReadFile(expectedPath)
	if err != nil {
		t.Fatal(err)
	}
	if tag.Title() != "Song" || tag.Album() != "Album" || tag.Artist() != "Artist" || tag.AlbumArtist() != "Artist" {
		t.Fatalf("unexpected tags: title=%q album=%q artist=%q albumartist=%q",
			tag.Title(), tag.Album(), tag.Artist(), tag.AlbumArtist())
	}
	if tag.Genre() != "rock" || tag.Year() != 2020 {
		t.Fatalf("unexpected genre/year: %q/%d", tag.Genre(), tag.Year())
	}
	if hits["/get-file-info"] != 1 || hits["/file"] != 1 || hits["/albums/42/with-tracks"] != 2 {
		t.Fatalf("unexpected request counts: %v", hits)
	}

	// Second run with --skip-existing: the album metadata is still
	// fetched (twice), but no download-info or file requests are made.
	beforeDownloadInfo := hits["/get-file-info"]
	beforeFile := hits["/file"]
	stdout.Reset()
	stderr.Reset()
	code = Run(context.Background(), []string{
		"--token", "test",
		"--album-id", "42",
		"--quality", "1",
		"--dir", dir,
		"--skip-existing",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("second Run() = %d, stderr=%s", code, stderr.String())
	}
	if hits["/get-file-info"] != beforeDownloadInfo || hits["/file"] != beforeFile {
		t.Fatalf("skip-existing made extra requests: %v", hits)
	}
	if hits["/albums/42/with-tracks"] != 4 {
		t.Fatalf("album requests = %d, want 4", hits["/albums/42/with-tracks"])
	}
}
