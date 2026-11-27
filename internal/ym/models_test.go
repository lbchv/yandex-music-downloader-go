package ym

import (
	"encoding/json"
	"testing"
)

func TestIDUnmarshalStringAndNumber(t *testing.T) {
	var stringCase struct {
		ID ID `json:"id"`
	}
	if err := json.Unmarshal([]byte(`{"id":"53404"}`), &stringCase); err != nil {
		t.Fatal(err)
	}
	if stringCase.ID.String() != "53404" {
		t.Fatalf("id = %q", stringCase.ID)
	}

	var numberCase struct {
		ID ID `json:"id"`
	}
	if err := json.Unmarshal([]byte(`{"id":53404}`), &numberCase); err != nil {
		t.Fatal(err)
	}
	if numberCase.ID.String() != "53404" {
		t.Fatalf("id = %q", numberCase.ID)
	}
}

func TestAlbumJSONShape(t *testing.T) {
	const payload = `{
		"id": 294912,
		"title": "Nevermind",
		"version": "Super Deluxe Edition",
		"year": 1991,
		"releaseDate": "2011-09-27T00:00:00+04:00",
		"genre": "alternative",
		"trackCount": 70,
		"available": true,
		"metaType": "music",
		"artists": [{"id": 9262, "name": "Nirvana"}],
		"trackPosition": {"index": 1, "volume": 2},
		"volumes": [[{"id": "53404", "title": "Smells Like Teen Spirit", "available": true}]]
	}`
	var album Album
	if err := json.Unmarshal([]byte(payload), &album); err != nil {
		t.Fatal(err)
	}
	if album.ID == nil || album.ID.String() != "294912" {
		t.Fatalf("album id = %v", album.ID)
	}
	if album.TrackCount == nil || *album.TrackCount != 70 {
		t.Fatalf("track count = %v", album.TrackCount)
	}
	if album.TrackPosition == nil || album.TrackPosition.Volume == nil || *album.TrackPosition.Volume != 2 {
		t.Fatalf("track position = %+v", album.TrackPosition)
	}
	if len(album.Volumes) != 1 || len(album.Volumes[0]) != 1 || album.Volumes[0][0].ID.String() != "53404" {
		t.Fatalf("volumes = %+v", album.Volumes)
	}
	if got := album.FullTitle(); got != "Nevermind (Super Deluxe Edition)" {
		t.Fatalf("full title = %q", got)
	}
}

func TestArtistsNamesAndString(t *testing.T) {
	track := &Track{
		Artists: []Artist{
			{Name: strPtr("A")},
			{Name: nil},
			{Name: strPtr("")},
			{Name: strPtr("B")},
		},
	}
	names := ArtistsNames(track.Artists)
	if len(names) != 2 || names[0] != "A" || names[1] != "B" {
		t.Fatalf("names = %v", names)
	}
	if got := ArtistsString(track); got != "A, , , B" {
		t.Fatalf("artists string = %q", got)
	}
}

func strPtr(value string) *string { return &value }
