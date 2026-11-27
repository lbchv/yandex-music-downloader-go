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

var fakeJPEG = []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 'J', 'F', 'I', 'F'}

func newCoverServer(t *testing.T) (*httptest.Server, *[]string) {
	t.Helper()
	var coverPaths []string
	var server *httptest.Server
	server = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/account/status":
			fmt.Fprint(w, `{"result":{}}`)
		case r.URL.Path == "/albums/42/with-tracks":
			coverURI := strings.TrimPrefix(server.URL, "https://") + "/cover/%%"
			fmt.Fprintf(w, `{"result":{
			  "id":42,"title":"Album","trackCount":1,"available":true,"metaType":"music",
			  "year":2020,"releaseDate":"2020-12-14T00:00:00+03:00","genre":"rock",
			  "artists":[{"id":7,"name":"Artist"}],
			  "volumes":[[{
			     "id":"100","title":"Song","available":true,"coverUri":%q,
			     "artists":[{"id":7,"name":"Artist"}],
			     "albums":[{"id":42,"title":"Album","trackCount":1,"year":2020,
			       "releaseDate":"2020-12-14T00:00:00+03:00","genre":"rock",
			       "artists":[{"id":7,"name":"Artist"}],
			       "trackPosition":{"index":1,"volume":1}}]
			  }]]
			}}`, coverURI)
		case r.URL.Path == "/get-file-info":
			fmt.Fprintf(w, `{"result":{"downloadInfo":{"quality":"nq","codec":"mp3","urls":[%q],"bitrate":320}}}`, server.URL+"/file")
		case r.URL.Path == "/file":
			fmt.Fprint(w, "not-real-mp3")
		case strings.HasPrefix(r.URL.Path, "/cover/"):
			coverPaths = append(coverPaths, r.URL.Path)
			_, _ = w.Write(fakeJPEG)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	return server, &coverPaths
}

func runWithCoverServer(t *testing.T, server *httptest.Server, dir string, extra ...string) (int, string) {
	t.Helper()
	oldNewClient := newClient
	t.Cleanup(func() { newClient = oldNewClient })
	newClient = func(token string, opts ym.Options) *ym.Client {
		opts.BaseURL = server.URL
		opts.HTTPClient = server.Client()
		return ym.NewClient(token, opts)
	}
	args := []string{"--token", "test", "--album-id", "42", "--dir", dir}
	args = append(args, extra...)
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), args, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("Run() = %d, stderr=%s", code, stderr.String())
	}
	return code, stdout.String()
}

func TestCoverSidecar(t *testing.T) {
	server, coverPaths := newCoverServer(t)
	dir := t.TempDir()
	runWithCoverServer(t, server, dir)

	trackPath := filepath.Join(dir, "Artist", "Album", "1 - Song.mp3")
	sidecar := filepath.Join(dir, "Artist", "Album", "cover.jpg")
	data, err := os.ReadFile(sidecar)
	if err != nil {
		t.Fatalf("cover sidecar: %v", err)
	}
	if !bytes.Equal(data, fakeJPEG) {
		t.Fatalf("cover sidecar data mismatch")
	}
	if strings.Join(*coverPaths, ",") != "/cover/400x400" {
		t.Fatalf("cover requests = %v", *coverPaths)
	}
	tag, err := id3v2.ReadFile(trackPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(tag.PictureFrames()) != 0 {
		t.Fatal("cover was embedded without --embed-cover")
	}
}

func TestCoverEmbedded(t *testing.T) {
	server, coverPaths := newCoverServer(t)
	dir := t.TempDir()
	runWithCoverServer(t, server, dir, "--embed-cover")

	sidecar := filepath.Join(dir, "Artist", "Album", "cover.jpg")
	if _, err := os.Stat(sidecar); !os.IsNotExist(err) {
		t.Fatalf("cover sidecar should not exist, err = %v", err)
	}
	if strings.Join(*coverPaths, ",") != "/cover/400x400" {
		t.Fatalf("cover requests = %v", *coverPaths)
	}
	trackPath := filepath.Join(dir, "Artist", "Album", "1 - Song.mp3")
	tag, err := id3v2.ReadFile(trackPath)
	if err != nil {
		t.Fatal(err)
	}
	pictures := tag.PictureFrames()
	if len(pictures) != 1 {
		t.Fatalf("pictures = %d, want 1", len(pictures))
	}
	if pictures[0].MIME != string(ym.MimeJPEG) || pictures[0].PictureType != 3 || !bytes.Equal(pictures[0].Data, fakeJPEG) {
		t.Fatalf("unexpected picture: %+v", pictures[0])
	}
}

func TestCoverOriginalResolution(t *testing.T) {
	server, coverPaths := newCoverServer(t)
	dir := t.TempDir()
	runWithCoverServer(t, server, dir, "--cover-resolution", "original")
	if strings.Join(*coverPaths, ",") != "/cover/orig" {
		t.Fatalf("cover requests = %v", *coverPaths)
	}
}
