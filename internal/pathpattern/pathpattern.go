package pathpattern

import (
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/llistochek/yandex-music-downloader/internal/ym"
)

const (
	// DefaultPattern is the default --path-pattern value.
	DefaultPattern = "#album-artist/#album/#number - #title"
	// MaxFileNameBytes is 255 minus the longest audio suffix (".flac").
	MaxFileNameBytes = 255 - 5
)

// safePathClearRe is the Go equivalent of Python's
//
//	re.compile(r"([^\w\-'() ]|^\s+|\s+$)")
//
// Python's \w is Unicode-aware and does NOT include combining marks
// (str.isalnum() is false for them), so the class is L + N + "_".
// Python's \s includes \p{Z} as well as \x1c-\x1f and \x85.
var safePathClearRe = regexp.MustCompile(`[^\p{L}\p{N}_\-'() ]|^[\s\p{Z}\x{000B}\x{001C}-\x{001F}\x{0085}]+|[\s\p{Z}\x{000B}\x{001C}-\x{001F}\x{0085}]+\z`)

// unsafePathClearRe is the Go equivalent of re.compile(r"[/\\]+").
var unsafePathClearRe = regexp.MustCompile(`[/\\]+`)

// Normalize reproduces pathlib.Path's POSIX normalization: repeated
// separators are collapsed, "." components are dropped, ".." is kept,
// a single leading slash or exactly two leading slashes are preserved,
// and an empty path becomes ".".
func Normalize(p string) string {
	root, parts := splitNormalized(filepath.ToSlash(p))
	return filepath.FromSlash(joinNormalized(root, parts))
}

func splitNormalized(p string) (string, []string) {
	leading := 0
	for leading < len(p) && p[leading] == '/' {
		leading++
	}
	root := ""
	switch {
	case leading == 1:
		root = "/"
	case leading == 2:
		root = "//"
	case leading >= 3:
		root = "/"
	}
	rest := p[leading:]
	parts := make([]string, 0)
	for _, part := range strings.Split(rest, "/") {
		if part == "" || part == "." {
			continue
		}
		parts = append(parts, part)
	}
	return root, parts
}

func joinNormalized(root string, parts []string) string {
	if root == "" && len(parts) == 0 {
		return "."
	}
	var b strings.Builder
	b.WriteString(root)
	for i, part := range parts {
		if i > 0 {
			b.WriteByte('/')
		}
		b.WriteString(part)
	}
	return b.String()
}

// Prepare substitutes the ten placeholders, sanitizes every value and
// truncates each path component to 250 bytes. The behavior, including
// the literal "None" replacement, matches core.prepare_base_path.
func Prepare(pattern string, track *ym.Track, unsafePath bool) string {
	pathStr := filepath.ToSlash(Normalize(pattern))

	var album *ym.Album
	var albumArtist, trackArtist *ym.Artist
	var position *ym.TrackPosition
	if len(track.Albums) > 0 {
		album = &track.Albums[0]
		position = album.TrackPosition
		if len(album.Artists) > 0 {
			albumArtist = &album.Artists[0]
		}
	}
	if len(track.Artists) > 0 {
		trackArtist = &track.Artists[0]
	}

	values := []struct {
		placeholder string
		value       string
	}{
		{"#number-padded", numberPadded(position, album)},
		{"#album-artist", artistName(albumArtist)},
		{"#track-artist", artistName(trackArtist)},
		{"#artist-id", artistID(trackArtist)},
		{"#album-id", albumID(album)},
		{"#track-id", track.ID.String()},
		{"#number", positionIndex(position)},
		{"#title", track.FullTitle()},
		{"#album", albumFullTitle(album)},
		{"#year", albumYear(album)},
	}

	clearRe := safePathClearRe
	if unsafePath {
		clearRe = unsafePathClearRe
	}
	for _, item := range values {
		replacement := clearRe.ReplaceAllString(item.value, "_")
		pathStr = strings.ReplaceAll(pathStr, item.placeholder, replacement)
	}

	root, parts := splitNormalized(pathStr)
	for i := range parts {
		parts[i] = truncateBytes(parts[i], MaxFileNameBytes)
	}
	return filepath.FromSlash(joinNormalized(root, parts))
}

func numberPadded(position *ym.TrackPosition, album *ym.Album) string {
	if position == nil || album == nil {
		return "None"
	}
	width := 4 // len(str(None))
	if album.TrackCount != nil {
		width = len(strconv.Itoa(*album.TrackCount))
	}
	return zfill(ym.IntOrNone(position.Index), width)
}

func zfill(value string, width int) string {
	if len(value) >= width {
		return value
	}
	sign := ""
	if strings.HasPrefix(value, "+") || strings.HasPrefix(value, "-") {
		sign = value[:1]
		value = value[1:]
	}
	return sign + strings.Repeat("0", width-len(sign)-len(value)) + value
}

func artistName(artist *ym.Artist) string {
	if artist == nil || artist.Name == nil {
		return "None"
	}
	return *artist.Name
}

func artistID(artist *ym.Artist) string {
	if artist == nil || artist.ID == nil {
		return "None"
	}
	return artist.ID.String()
}

func albumID(album *ym.Album) string {
	if album == nil || album.ID == nil {
		return "None"
	}
	return album.ID.String()
}

func positionIndex(position *ym.TrackPosition) string {
	if position == nil {
		return "None"
	}
	return ym.IntOrNone(position.Index)
}

func albumFullTitle(album *ym.Album) string {
	if album == nil {
		return "None"
	}
	return album.FullTitle()
}

func albumYear(album *ym.Album) string {
	if album == nil || album.Year == nil {
		return "None"
	}
	return strconv.Itoa(*album.Year)
}

func truncateBytes(value string, max int) string {
	for len(value) > max {
		_, size := utf8.DecodeLastRuneInString(value)
		if size <= 0 {
			break
		}
		value = value[:len(value)-size]
	}
	return value
}
