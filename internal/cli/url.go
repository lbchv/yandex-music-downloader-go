package cli

import (
	"net/url"
	"regexp"
)

var (
	artistRe   = regexp.MustCompile(`artist/(\d+)$`)
	albumRe    = regexp.MustCompile(`album/(\d+)$`)
	trackRe    = regexp.MustCompile(`track/(\d+)`)
	playlistRe = regexp.MustCompile(`playlists/(.+)$`)
)

type urlKind int

const (
	urlInvalid urlKind = iota
	urlArtist
	urlAlbum
	urlTrack
	urlPlaylist
)

type parsedURL struct {
	kind urlKind
	id   string
}

// parseMusicURL mirrors the Python order: artist, album, track,
// playlist. TRACK_RE intentionally has no "$" so /album/1/track/2 is a
// track. The path is kept percent-encoded, like urllib.parse.urlparse.
func parseMusicURL(raw string) parsedURL {
	parsed, err := url.Parse(raw)
	if err != nil {
		return parsedURL{}
	}
	path := parsed.EscapedPath()
	if match := artistRe.FindStringSubmatch(path); match != nil {
		return parsedURL{kind: urlArtist, id: match[1]}
	}
	if match := albumRe.FindStringSubmatch(path); match != nil {
		return parsedURL{kind: urlAlbum, id: match[1]}
	}
	if match := trackRe.FindStringSubmatch(path); match != nil {
		return parsedURL{kind: urlTrack, id: match[1]}
	}
	if match := playlistRe.FindStringSubmatch(path); match != nil {
		return parsedURL{kind: urlPlaylist, id: match[1]}
	}
	return parsedURL{}
}
