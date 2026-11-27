package tagger

import (
	"errors"
	"strconv"
	"strings"

	"github.com/cabbagekobe/tunetag/id3v1"
	"github.com/cabbagekobe/tunetag/id3v2"
)

// writeMP3 writes ID3v2.4 frames with UTF-8 encoding, matching
// mutagen's default version. Existing unrelated frames are preserved.
func writeMP3(path string, meta Meta) error {
	tag, err := id3v2.ReadFile(path)
	if err != nil {
		if !errors.Is(err, id3v2.ErrNoTag) {
			return err
		}
		tag = &id3v2.Tag{Version: id3v2.V24, Padding: id3v2.DefaultPadding}
	}
	tag.Version = id3v2.V24

	setTextFrame(tag, "TIT2", []string{meta.Title})
	setTextFrame(tag, "TALB", []string{meta.Album})
	setTextFrame(tag, "TPE1", meta.Artists)
	setTextFrame(tag, "TPE2", meta.AlbumArtists)
	setURLFrame(tag, "WOAF", meta.Comment)

	if meta.Date != "" {
		setTextFrame(tag, "TDRC", []string{meta.Date})
	}
	if meta.TrackNumber > 0 {
		setTextFrame(tag, "TRCK", []string{strconv.Itoa(meta.TrackNumber)})
	}
	if meta.DiscNumber > 0 {
		setTextFrame(tag, "TPOS", []string{strconv.Itoa(meta.DiscNumber)})
	}
	if meta.Genre != "" {
		setTextFrame(tag, "TCON", []string{meta.Genre})
	}
	if meta.Lyrics != "" {
		tag.RemoveFrames("USLT")
		tag.AddFrame(&id3v2.UnsynchronisedLyricsFrame{
			Encoding: id3v2.EncUTF8,
			Language: "XXX",
			Text:     meta.Lyrics,
		})
	}
	if len(meta.Cover) > 0 {
		tag.RemoveFrames("APIC")
		tag.AddFrame(&id3v2.PictureFrame{
			Encoding:    id3v2.EncUTF8,
			MIME:        string(meta.CoverMIME),
			PictureType: 3, // COVER_FRONT
			Data:        meta.Cover,
		})
	}
	if err := tag.WriteFile(path); err != nil {
		return err
	}
	return updateID3v1(path, tag)
}

// updateID3v1 mirrors mutagen's default v1=1: an existing ID3v1
// trailer is updated, but no new one is created.
func updateID3v1(path string, tag *id3v2.Tag) error {
	if _, err := id3v1.ReadFile(path); err != nil {
		if errors.Is(err, id3v1.ErrNoTag) {
			return nil
		}
		return err
	}

	track := uint8(0)
	if number, _ := tag.TrackNumber(); number > 0 && number <= 255 {
		track = uint8(number)
	}
	existing := &id3v1.Tag{
		Title:   latin1String(tag.Title(), 30),
		Artist:  latin1String(tag.Artist(), 30),
		Album:   latin1String(tag.Album(), 30),
		Year:    id3v1Year(tag),
		Comment: latin1String(tag.Comment(), 30),
		Track:   track,
		Genre:   id3v1Genre(tag.Genre()),
	}
	return existing.WriteFile(path)
}

func id3v1Year(tag *id3v2.Tag) string {
	for _, id := range []string{"TDRC", "TYER"} {
		for _, frame := range tag.Frames {
			text, ok := frame.(*id3v2.TextFrame)
			if !ok || text.FrameID != id || len(text.Text) == 0 {
				continue
			}
			year := text.Text[0]
			if len(year) > 4 {
				year = year[:4]
			}
			return latin1String(year, 4)
		}
	}
	return ""
}

func id3v1Genre(value string) uint8 {
	trimmed := value
	if strings.HasPrefix(trimmed, "(") && strings.HasSuffix(trimmed, ")") && len(trimmed) > 2 {
		trimmed = trimmed[1 : len(trimmed)-1]
	}
	if number, err := strconv.Atoi(trimmed); err == nil {
		if number >= 0 && number < len(id3v1.Genres) {
			return uint8(number)
		}
		return id3v1.GenreNone
	}
	for index, name := range id3v1.Genres {
		if name == value {
			return uint8(index)
		}
	}
	return id3v1.GenreNone
}

func latin1String(value string, max int) string {
	out := make([]byte, 0, len(value))
	for _, char := range value {
		if char <= 0xFF {
			out = append(out, byte(char))
		} else {
			out = append(out, '?')
		}
	}
	if len(out) > max {
		out = out[:max]
	}
	return string(out)
}

func setTextFrame(tag *id3v2.Tag, id string, values []string) {
	tag.RemoveFrames(id)
	nonEmpty := false
	for _, value := range values {
		if value != "" {
			nonEmpty = true
			break
		}
	}
	if !nonEmpty {
		return
	}
	tag.AddFrame(&id3v2.TextFrame{FrameID: id, Encoding: id3v2.EncUTF8, Text: values})
}

func setURLFrame(tag *id3v2.Tag, id, rawURL string) {
	tag.RemoveFrames(id)
	tag.AddFrame(&id3v2.URLFrame{FrameID: id, URL: rawURL})
}
