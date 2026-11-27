package cli

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPlaylistSourceFetchesInBatchesOfTen(t *testing.T) {
	var batches []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/playlist/owner/3":
			fmt.Fprint(w, `{"result":{"owner":{"uid":123},"kind":3,"trackCount":12,"tracks":[]}}`)
		case "/users/123/playlists/3":
			var tracks []string
			for i := 1; i <= 12; i++ {
				tracks = append(tracks, fmt.Sprintf(`{"id":"%d"}`, i))
			}
			fmt.Fprintf(w, `{"result":{"owner":{"uid":123},"kind":3,"trackCount":12,"tracks":[%s]}}`, strings.Join(tracks, ","))
		case "/tracks":
			if err := r.ParseForm(); err != nil {
				t.Errorf("ParseForm: %v", err)
			}
			ids := r.Form["track-ids"]
			batches = append(batches, strings.Join(ids, ","))
			var result []string
			for _, id := range ids {
				result = append(result, fmt.Sprintf(`{"id":%q,"title":"T","available":true}`, id))
			}
			fmt.Fprintf(w, `{"result":[%s]}`, strings.Join(result, ","))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	source, err := newSource(context.Background(), sourceClient(server.URL), &options{
		idKind:     "playlist",
		playlistID: "owner/3",
	}, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	if source.total == nil || *source.total != 12 {
		t.Fatalf("total = %v, want 12", source.total)
	}
	ids, err := collect(source)
	if err != nil {
		t.Fatal(err)
	}
	wantIDs := "1,2,3,4,5,6,7,8,9,10,11,12"
	if strings.Join(ids, ",") != wantIDs {
		t.Fatalf("tracks = %v", ids)
	}
	wantBatches := "1,2,3,4,5,6,7,8,9,10|11,12"
	if strings.Join(batches, "|") != wantBatches {
		t.Fatalf("batches = %v", batches)
	}
}

func TestTrackSourceUsesSingleTrackAndTotalOne(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/tracks" {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, `{"result":[{"id":"100","title":"Song","available":true}]}`)
	}))
	defer server.Close()

	source, err := newSource(context.Background(), sourceClient(server.URL), &options{
		idKind:  "track",
		trackID: "100",
	}, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	if source.total == nil || *source.total != 1 {
		t.Fatalf("total = %v, want 1", source.total)
	}
	ids, err := collect(source)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(ids, ",") != "100" {
		t.Fatalf("tracks = %v", ids)
	}
}
