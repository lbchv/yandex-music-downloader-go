package cli

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/llistochek/yandex-music-downloader/internal/ym"
)

func sourceClient(serverURL string) *ym.Client {
	return ym.NewClient("token", ym.Options{
		BaseURL:    serverURL,
		MaxTries:   1,
		RetryDelay: 0,
		Timeout:    time.Second,
	})
}

func collect(source *trackSource) ([]string, error) {
	var ids []string
	err := source.each(context.Background(), func(track *ym.Track) error {
		ids = append(ids, track.ID.String())
		return nil
	})
	return ids, err
}

func TestArtistSourcePagination(t *testing.T) {
	var pages []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/artists":
			fmt.Fprint(w, `{"result":[{"id":"7","name":"Artist","counts":{"tracks":3}}]}`)
		case r.URL.Path == "/artists/7/direct-albums":
			page := r.URL.Query().Get("page")
			pages = append(pages, page)
			if page == "0" {
				fmt.Fprint(w, `{"result":{"pager":{"page":0,"perPage":2,"total":3},"albums":[
				  {"id":1,"title":"A1","available":true,"metaType":"music","trackCount":1,"artists":[{"id":"7","name":"Artist"}]},
				  {"id":2,"title":"A2","available":true,"metaType":"music","trackCount":1,"artists":[{"id":"7","name":"Artist"}]}
				]}}`)
				return
			}
			fmt.Fprint(w, `{"result":{"pager":{"page":1,"perPage":2,"total":3},"albums":[
			  {"id":3,"title":"A3","available":true,"metaType":"music","trackCount":1,"artists":[{"id":"7","name":"Artist"}]}
			]}}`)
		case strings.HasPrefix(r.URL.Path, "/albums/") && strings.HasSuffix(r.URL.Path, "/with-tracks"):
			id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/albums/"), "/with-tracks")
			fmt.Fprintf(w, `{"result":{"id":%s,"title":"A","trackCount":1,"volumes":[[{"id":"%s0","title":"T","available":true}]]}}`, id, id)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	var stdout bytes.Buffer
	source, err := newSource(context.Background(), sourceClient(server.URL), &options{
		idKind:   "artist",
		artistID: "7",
	}, &stdout)
	if err != nil {
		t.Fatal(err)
	}
	if source.total == nil || *source.total != 3 {
		t.Fatalf("total = %v, want 3", source.total)
	}
	ids, err := collect(source)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(ids, ",") != "10,20,30" {
		t.Fatalf("tracks = %v", ids)
	}
	if strings.Join(pages, ",") != "0,1" {
		t.Fatalf("pages = %v", pages)
	}
}

func TestAlbumAllowedFilters(t *testing.T) {
	availableMusic := func() *ym.Album {
		return &ym.Album{
			ID:        idPtr("1"),
			Title:     strPtr("Album"),
			Available: true,
			MetaType:  strPtr("music"),
			Artists:   []ym.Artist{{ID: idPtr("7"), Name: strPtr("Artist")}},
		}
	}
	tests := []struct {
		name       string
		album      *ym.Album
		opts       options
		want       bool
		wantOutput string
	}{
		{
			name:       "missing id",
			album:      &ym.Album{Title: strPtr("Album")},
			wantOutput: "не доступен",
		},
		{
			name: "unavailable",
			album: &ym.Album{
				ID:        idPtr("1"),
				Title:     strPtr("Album"),
				Available: false,
			},
			wantOutput: "не доступен",
		},
		{
			name: "not music",
			album: func() *ym.Album {
				album := availableMusic()
				album.MetaType = strPtr("podcast")
				return album
			}(),
			opts:       options{onlyMusic: true},
			wantOutput: "не является музыкальным",
		},
		{
			name: "missing meta type with only music",
			album: func() *ym.Album {
				album := availableMusic()
				album.MetaType = nil
				return album
			}(),
			opts:       options{onlyMusic: true},
			wantOutput: "не является музыкальным",
		},
		{
			name: "different artist",
			album: func() *ym.Album {
				album := availableMusic()
				album.Artists = []ym.Artist{{ID: idPtr("8"), Name: strPtr("Other")}}
				return album
			}(),
			opts:       options{stickToArtist: true, artistID: "7"},
			wantOutput: "--stick-to-artist",
		},
		{
			name: "missing artists with stick to artist",
			album: func() *ym.Album {
				album := availableMusic()
				album.Artists = nil
				return album
			}(),
			opts:       options{stickToArtist: true, artistID: "7"},
			wantOutput: "--stick-to-artist",
		},
		{
			name:  "allowed with stick to artist",
			album: availableMusic(),
			opts:  options{stickToArtist: true, artistID: "7"},
			want:  true,
		},
		{
			name:  "allowed music",
			album: availableMusic(),
			opts:  options{onlyMusic: true, stickToArtist: true, artistID: "7"},
			want:  true,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var stdout bytes.Buffer
			got, err := albumAllowed(test.album, &test.opts, &stdout)
			if err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Fatalf("allowed = %v, want %v (output %q)", got, test.want, stdout.String())
			}
			if test.wantOutput != "" && !strings.Contains(stdout.String(), test.wantOutput) {
				t.Fatalf("output %q does not contain %q", stdout.String(), test.wantOutput)
			}
		})
	}
}

func TestAlbumSourceFetchesTwiceAndExpandsVolumes(t *testing.T) {
	hits := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/albums/42/with-tracks" {
			http.NotFound(w, r)
			return
		}
		hits++
		fmt.Fprint(w, `{"result":{"id":42,"title":"Album","trackCount":2,"volumes":[[{"id":"1","title":"T1","available":true}],[{"id":"2","title":"T2","available":true}]]}}`)
	}))
	defer server.Close()

	source, err := newSource(context.Background(), sourceClient(server.URL), &options{
		idKind:  "album",
		albumID: "42",
	}, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	if source.total == nil || *source.total != 2 {
		t.Fatalf("total = %v, want 2", source.total)
	}
	ids, err := collect(source)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(ids, ",") != "1,2" {
		t.Fatalf("tracks = %v", ids)
	}
	if hits != 2 {
		t.Fatalf("album requests = %d, want 2", hits)
	}
}
