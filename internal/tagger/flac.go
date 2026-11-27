package tagger

import (
	"strconv"

	"github.com/cabbagekobe/tunetag/flac"
)

// writeFLAC writes Vorbis comments and a COVER_FRONT PICTURE block.
// Existing unknown comments and pictures are preserved, like mutagen.
func writeFLAC(path string, meta Meta) error {
	file, err := flac.ReadFile(path)
	if err != nil {
		return err
	}
	comments := file.VorbisComment()

	setValues := func(key string, values []string) {
		comments.Remove(key)
		for _, value := range values {
			comments.Add(key, value)
		}
	}

	setValues("title", []string{meta.Title})
	setValues("album", []string{meta.Album})
	setValues("artist", meta.Artists)
	setValues("albumartist", meta.AlbumArtists)
	setValues("comment", []string{meta.Comment})

	if meta.Date != "" {
		setValues("date", []string{meta.Date})
	}
	if meta.TrackNumber > 0 {
		setValues("tracknumber", []string{strconv.Itoa(meta.TrackNumber)})
	}
	if meta.DiscNumber > 0 {
		setValues("discnumber", []string{strconv.Itoa(meta.DiscNumber)})
	}
	if meta.Genre != "" {
		setValues("genre", []string{meta.Genre})
	}
	if meta.Lyrics != "" {
		setValues("lyrics", []string{meta.Lyrics})
	}
	if len(meta.Cover) > 0 {
		file.AddPicture(&flac.Picture{
			PictureType: 3, // COVER_FRONT
			MIME:        string(meta.CoverMIME),
			Data:        meta.Cover,
		})
	}
	return file.WriteFile(path)
}
