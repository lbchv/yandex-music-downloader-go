package cli

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/llistochek/yandex-music-downloader/internal/ym"
)

func TestRunUnavailableTrack(t *testing.T) {
	hits := map[string]int{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits[r.URL.Path]++
		switch r.URL.Path {
		case "/account/status":
			fmt.Fprint(w, `{"result":{}}`)
		case "/albums/42/with-tracks":
			fmt.Fprint(w, `{"result":{
			  "id":42,"title":"Album","trackCount":1,"available":true,"metaType":"music",
			  "artists":[{"id":7,"name":"Artist"}],
			  "volumes":[[{
			     "id":"100","title":"Song","available":false,
			     "artists":[{"id":7,"name":"Artist"}],
			     "albums":[{"id":42,"title":"Album","trackCount":1,
			       "artists":[{"id":7,"name":"Artist"}],
			       "trackPosition":{"index":1,"volume":1}}]
			  }]]
			}}`)
		case "/get-file-info", "/file":
			t.Errorf("unexpected request to %s", r.URL.Path)
			http.Error(w, "unexpected", http.StatusInternalServerError)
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

	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), []string{
		"--token", "test", "--album-id", "42", "--dir", t.TempDir(),
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("Run() = %d, stderr=%s", code, stderr.String())
	}
	want := "[1/1] Трек Artist - Song не доступен для скачивания"
	if !strings.Contains(stdout.String(), want) {
		t.Fatalf("stdout = %q, want contains %q", stdout.String(), want)
	}
	if hits["/get-file-info"] != 0 || hits["/file"] != 0 {
		t.Fatalf("unexpected download requests: %v", hits)
	}
}
