package ym

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
	"unicode/utf8"
)

const directAlbumsPageSize = 20

// Init performs GET /account/status, which validates the token and
// mirrors Client.init() from the Python library.
func (c *Client) Init(ctx context.Context) error {
	_, err := c.doBytes(ctx, http.MethodGet, c.baseURL+"/account/status", nil, nil, true)
	return err
}

func (c *Client) Artists(ctx context.Context, ids []string) ([]Artist, error) {
	form := url.Values{}
	for _, id := range ids {
		form.Add("artist-ids", id)
	}
	value, err := getResult[[]Artist](ctx, c, http.MethodPost, "/artists", nil, form, true)
	if err != nil {
		return nil, err
	}
	if value == nil {
		return nil, nil
	}
	return *value, nil
}

func (c *Client) ArtistDirectAlbums(ctx context.Context, artistID string, page int) (*ArtistAlbums, error) {
	query := url.Values{}
	query.Set("sort-by", "year")
	query.Set("page", strconv.Itoa(page))
	query.Set("page-size", strconv.Itoa(directAlbumsPageSize))
	return getResult[ArtistAlbums](ctx, c, http.MethodGet, "/artists/"+artistID+"/direct-albums", query, nil, true)
}

func (c *Client) AlbumWithTracks(ctx context.Context, albumID string) (*Album, error) {
	return getResult[Album](ctx, c, http.MethodGet, "/albums/"+albumID+"/with-tracks", nil, nil, true)
}

func (c *Client) Tracks(ctx context.Context, ids []string) ([]Track, error) {
	form := url.Values{}
	form.Set("with-positions", "true")
	for _, id := range ids {
		form.Add("track-ids", id)
	}
	value, err := getResult[[]Track](ctx, c, http.MethodPost, "/tracks", nil, form, true)
	if err != nil {
		return nil, err
	}
	if value == nil {
		return nil, nil
	}
	return *value, nil
}

// Playlist fetches /playlist/{uuid}. The uuid is passed through
// verbatim, so "owner/kind" works exactly like in the Python client.
func (c *Client) Playlist(ctx context.Context, uuid string) (*Playlist, error) {
	return getResult[Playlist](ctx, c, http.MethodGet, "/playlist/"+uuid, nil, nil, true)
}

func (c *Client) UsersPlaylist(ctx context.Context, uid, kind ID) (*Playlist, error) {
	path := "/users/" + uid.String() + "/playlists/" + kind.String()
	return getResult[Playlist](ctx, c, http.MethodGet, path, nil, nil, true)
}

// Lyrics requests the signed lyrics endpoint. format must be TEXT or LRC.
func (c *Client) Lyrics(ctx context.Context, track *Track, format string) (*TrackLyrics, error) {
	timestamp := time.Now().Unix()
	sign, err := SignLyrics(track.ID, timestamp)
	if err != nil {
		return nil, err
	}
	query := url.Values{}
	query.Set("format", format)
	query.Set("timeStamp", strconv.FormatInt(timestamp, 10))
	query.Set("sign", sign)
	path := "/tracks/" + track.ID.String() + "/lyrics"
	lyrics, err := getResult[TrackLyrics](ctx, c, http.MethodGet, path, query, nil, true)
	if err != nil {
		return nil, err
	}
	if lyrics == nil {
		return nil, nil
	}
	return lyrics, nil
}

// FetchLyrics downloads the lyrics file without OAuth headers and
// validates that it is valid UTF-8, like Python's bytes.decode("UTF-8").
func (c *Client) FetchLyrics(ctx context.Context, rawURL string) (string, error) {
	data, err := c.doBytes(ctx, http.MethodGet, rawURL, nil, nil, false)
	if err != nil {
		return "", err
	}
	if !utf8.Valid(data) {
		return "", fmt.Errorf("lyrics are not valid UTF-8")
	}
	return string(data), nil
}
