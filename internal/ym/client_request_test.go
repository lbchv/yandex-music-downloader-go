package ym

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync/atomic"
	"testing"
	"time"
)

func TestPostFormAndHeaders(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if got := r.Header.Get("Authorization"); got != "OAuth token" {
			t.Errorf("Authorization = %q", got)
		}
		if got := r.Header.Get("X-Yandex-Music-Client"); got != musicClient {
			t.Errorf("X-Yandex-Music-Client = %q", got)
		}
		if got := r.Header.Get("User-Agent"); got != userAgent {
			t.Errorf("User-Agent = %q", got)
		}
		if err := r.ParseForm(); err != nil {
			t.Errorf("ParseForm: %v", err)
		}
		if got := r.Form["track-ids"]; len(got) != 2 || got[0] != "10" || got[1] != "20" {
			t.Errorf("track-ids = %v", got)
		}
		if got := r.Form.Get("with-positions"); got != "true" {
			t.Errorf("with-positions = %q", got)
		}
		fmt.Fprint(w, `{"result":[]}`)
	}))
	defer server.Close()

	if _, err := testClient(server.URL, 1).Tracks(context.Background(), []string{"10", "20"}); err != nil {
		t.Fatal(err)
	}
}

func TestDownloadTrackHasNoAuthHeaders(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "" {
			t.Errorf("Authorization = %q, want empty", got)
		}
		if got := r.Header.Get("X-Yandex-Music-Client"); got != "" {
			t.Errorf("X-Yandex-Music-Client = %q, want empty", got)
		}
		if got := r.Header.Get("User-Agent"); got != userAgent {
			t.Errorf("User-Agent = %q", got)
		}
		fmt.Fprint(w, "audio-bytes")
	}))
	defer server.Close()

	data, err := testClient(server.URL, 1).DownloadTrack(context.Background(), &CustomDownloadInfo{URLs: []string{server.URL}})
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "audio-bytes" {
		t.Fatalf("data = %q", data)
	}
}

func TestGetFileInfoSignatureAndFormat(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/get-file-info" {
			t.Errorf("path = %q", r.URL.Path)
		}
		query := r.URL.Query()
		if query.Get("trackId") != "123" || query.Get("quality") != "lossless" {
			t.Errorf("unexpected query: %v", query)
		}
		if query.Get("codecs") != Codecs || query.Get("transports") != Transports {
			t.Errorf("unexpected codecs/transports: %v", query)
		}
		ts, err := strconv.ParseInt(query.Get("ts"), 10, 64)
		if err != nil {
			t.Errorf("invalid ts: %v", err)
		}
		if want := SignFileInfo(ts, "123", "lossless"); query.Get("sign") != want {
			t.Errorf("sign = %q, want %q", query.Get("sign"), want)
		}
		if got := r.Header.Get("Authorization"); got != "OAuth token" {
			t.Errorf("Authorization = %q", got)
		}
		fmt.Fprint(w, `{"result":{"downloadInfo":{"quality":"lossless","codec":"flac","urls":["http://x/file"],"bitrate":1411,"key":"00"}}}`)
	}))
	defer server.Close()

	info, err := testClient(server.URL, 1).GetFileInfo(context.Background(), &Track{ID: "123"}, "lossless")
	if err != nil {
		t.Fatal(err)
	}
	if info.FileFormat.Container != ContainerFLAC || info.FileFormat.Codec != CodecFLAC {
		t.Fatalf("unexpected format: %+v", info.FileFormat)
	}
	if info.Bitrate != 1411 || info.DecryptionKey == nil || *info.DecryptionKey != "00" {
		t.Fatalf("unexpected info: %+v", info)
	}
}

func TestGetFileInfoUnknownCodec(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"result":{"downloadInfo":{"codec":"weird","urls":[]}}}`)
	}))
	defer server.Close()

	if _, err := testClient(server.URL, 1).GetFileInfo(context.Background(), &Track{ID: "1"}, "lq"); err == nil {
		t.Fatal("expected an unknown codec error")
	}
}

func TestIdleTimeoutIsRetried(t *testing.T) {
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hits.Add(1) == 1 {
			time.Sleep(300 * time.Millisecond)
		}
		fmt.Fprint(w, `{"result":[]}`)
	}))
	defer server.Close()

	client := NewClient("token", Options{
		BaseURL:    server.URL,
		MaxTries:   1,
		RetryDelay: 0,
		Timeout:    50 * time.Millisecond,
	})
	if _, err := client.Artists(context.Background(), []string{"1"}); err != nil {
		t.Fatal(err)
	}
	if got := hits.Load(); got != 2 {
		t.Fatalf("hits = %d, want 2", got)
	}
}
