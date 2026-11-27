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

func newLyricsServer(t *testing.T) *httptest.Server {
	t.Helper()
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/account/status":
			fmt.Fprint(w, `{"result":{}}`)
		case r.URL.Path == "/albums/42/with-tracks":
			fmt.Fprint(w, `{"result":{
			  "id":42,"title":"Album","trackCount":1,"available":true,"metaType":"music",
			  "year":2020,"releaseDate":"2020-12-14T00:00:00+03:00","genre":"rock",
			  "artists":[{"id":7,"name":"Artist"}],
			  "volumes":[[{
			     "id":"100","title":"Song","available":true,
			     "lyricsInfo":{"hasAvailableSyncLyrics":true,"hasAvailableTextLyrics":true},
			     "artists":[{"id":7,"name":"Artist"}],
			     "albums":[{"id":42,"title":"Album","trackCount":1,"year":2020,
			       "releaseDate":"2020-12-14T00:00:00+03:00","genre":"rock",
			       "artists":[{"id":7,"name":"Artist"}],
			       "trackPosition":{"index":1,"volume":1}}]
			  }]]
			}}`)
		case r.URL.Path == "/get-file-info":
			fmt.Fprintf(w, `{"result":{"downloadInfo":{"quality":"nq","codec":"mp3","urls":[%q],"bitrate":320}}}`, server.URL+"/file")
		case r.URL.Path == "/file":
			fmt.Fprint(w, "not-real-mp3")
		case r.URL.Path == "/tracks/100/lyrics":
			switch r.URL.Query().Get("format") {
			case "LRC":
				fmt.Fprintf(w, `{"result":{"downloadUrl":%q}}`, server.URL+"/lyrics.lrc")
			case "TEXT":
				fmt.Fprintf(w, `{"result":{"downloadUrl":%q}}`, server.URL+"/lyrics.txt")
			default:
				http.Error(w, "bad format", http.StatusBadRequest)
			}
		case r.URL.Path == "/lyrics.lrc":
			fmt.Fprint(w, "[00:00.00]line one")
		case r.URL.Path == "/lyrics.txt":
			fmt.Fprint(w, "text lyrics")
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	return server
}

func runWithLyricsServer(t *testing.T, server *httptest.Server, dir string, extra ...string) string {
	t.Helper()
	oldNewClient := newClient
	t.Cleanup(func() { newClient = oldNewClient })
	newClient = func(token string, opts ym.Options) *ym.Client {
		opts.BaseURL = server.URL
		return ym.NewClient(token, opts)
	}
	args := []string{"--token", "test", "--album-id", "42", "--dir", dir}
	args = append(args, extra...)
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), args, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("Run() = %d, stderr=%s", code, stderr.String())
	}
	return stdout.String()
}

func usltText(t *testing.T, path string) (string, bool) {
	t.Helper()
	tag, err := id3v2.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, frame := range tag.Frames {
		if lyrics, ok := frame.(*id3v2.UnsynchronisedLyricsFrame); ok {
			return lyrics.Text, true
		}
	}
	return "", false
}

func TestLyricsLRC(t *testing.T) {
	server := newLyricsServer(t)
	dir := t.TempDir()
	runWithLyricsServer(t, server, dir, "--lyrics-format", "lrc")

	lrcPath := filepath.Join(dir, "Artist", "Album", "1 - Song.lrc")
	data, err := os.ReadFile(lrcPath)
	if err != nil {
		t.Fatalf("lrc file: %v", err)
	}
	if string(data) != "[00:00.00]line one" {
		t.Fatalf("lrc content = %q", data)
	}
	if _, found := usltText(t, filepath.Join(dir, "Artist", "Album", "1 - Song.mp3")); found {
		t.Fatal("LRC mode should not write text lyrics into tags")
	}
}

func TestLyricsText(t *testing.T) {
	server := newLyricsServer(t)
	dir := t.TempDir()
	runWithLyricsServer(t, server, dir, "--lyrics-format", "text")

	lrcPath := filepath.Join(dir, "Artist", "Album", "1 - Song.lrc")
	if _, err := os.Stat(lrcPath); !os.IsNotExist(err) {
		t.Fatalf("lrc file should not exist, err = %v", err)
	}
	text, found := usltText(t, filepath.Join(dir, "Artist", "Album", "1 - Song.mp3"))
	if !found || text != "text lyrics" {
		t.Fatalf("USLT = %q, found=%v", text, found)
	}
}

func TestLyricsAddLyricsDeprecatedFlag(t *testing.T) {
	server := newLyricsServer(t)
	dir := t.TempDir()
	stdout := runWithLyricsServer(t, server, dir, "--add-lyrics")
	if !strings.Contains(stdout, "Аргумент --add-lyrics устарел") {
		t.Fatalf("warning missing: %s", stdout)
	}
	text, found := usltText(t, filepath.Join(dir, "Artist", "Album", "1 - Song.mp3"))
	if !found || text != "text lyrics" {
		t.Fatalf("USLT = %q, found=%v", text, found)
	}
}
