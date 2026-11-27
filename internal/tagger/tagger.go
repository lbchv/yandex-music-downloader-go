package tagger

import (
	"fmt"

	"github.com/llistochek/yandex-music-downloader/internal/ym"
)

// Meta contains the normalized tag values shared by all containers.
// Empty strings / zero numbers mean "do not write this field";
// Title, Album, Artists, AlbumArtists and Comment are always written
// (possibly empty), matching core.set_tags.
type Meta struct {
	Title              string
	Album              string
	Artists            []string
	AlbumArtists       []string
	Date               string
	TrackNumber        int
	DiscNumber         int
	Genre              string
	Lyrics             string
	Comment            string
	Cover              []byte
	CoverMIME          ym.MimeType
	CompatibilityLevel int
}

// Write writes tags into path using the tagger for container.
func Write(path string, container ym.Container, meta Meta) error {
	switch container {
	case ym.ContainerMP3:
		return writeMP3(path, meta)
	case ym.ContainerFLAC:
		return writeFLAC(path, meta)
	case ym.ContainerMP4:
		return writeM4A(path, meta)
	default:
		return fmt.Errorf("unknown container: %d", container)
	}
}
