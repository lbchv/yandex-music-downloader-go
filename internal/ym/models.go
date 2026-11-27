package ym

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"
)

// ID accepts both JSON numbers and JSON strings. Yandex Music returns
// track ids as strings but other ids as numbers; keeping the textual
// representation avoids float formatting surprises.
type ID string

func (id *ID) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if len(data) == 0 || string(data) == "null" {
		*id = ""
		return nil
	}
	if data[0] == '"' {
		var s string
		if err := json.Unmarshal(data, &s); err != nil {
			return err
		}
		*id = ID(s)
		return nil
	}
	*id = ID(string(data))
	return nil
}

func (id ID) String() string { return string(id) }

type Artist struct {
	ID     *ID           `json:"id"`
	Name   *string       `json:"name"`
	Counts *ArtistCounts `json:"counts"`
}

type ArtistCounts struct {
	Tracks *int `json:"tracks"`
}

type TrackPosition struct {
	Index  *int `json:"index"`
	Volume *int `json:"volume"`
}

type LyricsInfo struct {
	HasAvailableSyncLyrics bool `json:"hasAvailableSyncLyrics"`
	HasAvailableTextLyrics bool `json:"hasAvailableTextLyrics"`
}

type Track struct {
	ID         ID          `json:"id"`
	Title      *string     `json:"title"`
	Version    *string     `json:"version"`
	Available  bool        `json:"available"`
	Artists    []Artist    `json:"artists"`
	Albums     []Album     `json:"albums"`
	CoverURI   *string     `json:"coverUri"`
	LyricsInfo *LyricsInfo `json:"lyricsInfo"`
}

type Album struct {
	ID            *ID            `json:"id"`
	Title         *string        `json:"title"`
	Version       *string        `json:"version"`
	Year          *int           `json:"year"`
	ReleaseDate   *string        `json:"releaseDate"`
	Genre         *string        `json:"genre"`
	TrackCount    *int           `json:"trackCount"`
	Available     bool           `json:"available"`
	MetaType      *string        `json:"metaType"`
	Artists       []Artist       `json:"artists"`
	TrackPosition *TrackPosition `json:"trackPosition"`
	Volumes       [][]Track      `json:"volumes"`
}

type User struct {
	UID ID `json:"uid"`
}

type TrackShort struct {
	ID ID `json:"id"`
}

type Playlist struct {
	Owner      *User        `json:"owner"`
	Kind       ID           `json:"kind"`
	TrackCount *int         `json:"trackCount"`
	Tracks     []TrackShort `json:"tracks"`
}

type Pager struct {
	Page    int `json:"page"`
	PerPage int `json:"perPage"`
	Total   int `json:"total"`
}

type ArtistAlbums struct {
	Albums []Album `json:"albums"`
	Pager  *Pager  `json:"pager"`
}

type TrackLyrics struct {
	DownloadURL string `json:"downloadUrl"`
}

type DownloadInfo struct {
	Quality string   `json:"quality"`
	Codec   string   `json:"codec"`
	URLs    []string `json:"urls"`
	Bitrate int      `json:"bitrate"`
	Key     *string  `json:"key"`
}

// FullTitle mirrors the Python full_title helper: a nil title renders
// as an empty string, a non-empty version is appended in parentheses.
func FullTitle(title, version *string) string {
	if title == nil {
		return ""
	}
	result := *title
	if version != nil && *version != "" {
		result += " (" + *version + ")"
	}
	return result
}

func (t *Track) FullTitle() string { return FullTitle(t.Title, t.Version) }

func (a *Album) FullTitle() string { return FullTitle(a.Title, a.Version) }

// StrOrNone and IntOrNone reproduce Python's str(value) for optional
// values where None is rendered literally as "None".
func StrOrNone(value *string) string {
	if value == nil {
		return "None"
	}
	return *value
}

func IntOrNone(value *int) string {
	if value == nil {
		return "None"
	}
	return strconv.Itoa(*value)
}

// ArtistsNames returns non-empty artist names, matching the Python
// list comprehension `[a.name for a in artists if a.name]`.
func ArtistsNames(artists []Artist) []string {
	names := make([]string, 0, len(artists))
	for i := range artists {
		if artists[i].Name != nil && *artists[i].Name != "" {
			names = append(names, *artists[i].Name)
		}
	}
	return names
}

// ArtistsString joins every artist name with ", ". Unlike Python's
// get_artists it tolerates nil names (they render as empty strings).
func ArtistsString(track *Track) string {
	names := make([]string, 0, len(track.Artists))
	for i := range track.Artists {
		if track.Artists[i].Name != nil {
			names = append(names, *track.Artists[i].Name)
		} else {
			names = append(names, "")
		}
	}
	return strings.Join(names, ", ")
}
