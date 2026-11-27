//go:build integration

package ym

import (
	"context"
	"os"
	"testing"
	"time"
)

func integrationClient(t *testing.T) *Client {
	t.Helper()
	return NewClient(os.Getenv("YANDEX_MUSIC_TOKEN"), Options{
		Timeout:    20 * time.Second,
		MaxTries:   2,
		RetryDelay: time.Second,
	})
}

func TestPublicCatalogEndpoints(t *testing.T) {
	ctx := context.Background()
	client := integrationClient(t)

	album, err := client.AlbumWithTracks(ctx, "294912")
	if err != nil {
		t.Fatal(err)
	}
	if album == nil || album.Title == nil || *album.Title != "Nevermind" {
		t.Fatalf("unexpected album: %+v", album)
	}
	if len(album.Volumes) == 0 || len(album.Volumes[0]) == 0 {
		t.Fatal("album has no tracks")
	}
	first := album.Volumes[0][0]
	if first.Title == nil || len(first.Albums) == 0 || first.Albums[0].TrackPosition == nil {
		t.Fatalf("unexpected first track: %+v", first)
	}

	artists, err := client.Artists(ctx, []string{"208167"})
	if err != nil {
		t.Fatal(err)
	}
	if len(artists) != 1 || artists[0].Name == nil || *artists[0].Name != "Arctic Monkeys" {
		t.Fatalf("unexpected artist: %+v", artists)
	}
	if artists[0].Counts == nil || artists[0].Counts.Tracks == nil || *artists[0].Counts.Tracks == 0 {
		t.Fatalf("artist counts were not parsed: %+v", artists[0].Counts)
	}

	page, err := client.ArtistDirectAlbums(ctx, "208167", 0)
	if err != nil {
		t.Fatal(err)
	}
	if page == nil || page.Pager == nil || page.Pager.PerPage != 20 || len(page.Albums) == 0 {
		t.Fatalf("unexpected direct albums page: %+v", page)
	}

	tracks, err := client.Tracks(ctx, []string{"53404"})
	if err != nil {
		t.Fatal(err)
	}
	if len(tracks) != 1 || tracks[0].Title == nil || *tracks[0].Title != "Smells Like Teen Spirit" {
		t.Fatalf("unexpected track: %+v", tracks)
	}
}

func TestAuthenticatedFileInfo(t *testing.T) {
	token := os.Getenv("YANDEX_MUSIC_TOKEN")
	if token == "" {
		t.Skip("set YANDEX_MUSIC_TOKEN to run this test")
	}
	ctx := context.Background()
	client := integrationClient(t)
	if err := client.Init(ctx); err != nil {
		t.Fatal(err)
	}
	info, err := client.GetFileInfo(ctx, &Track{ID: "53404"}, "lq")
	if err != nil {
		t.Fatal(err)
	}
	if len(info.URLs) == 0 {
		t.Fatal("no download urls")
	}
}
