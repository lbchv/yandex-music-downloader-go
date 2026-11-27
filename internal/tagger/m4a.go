package tagger

import (
	"strings"

	"github.com/cabbagekobe/tunetag/mp4"
)

// writeM4A writes iTunes-style ilst atoms. compatibilityLevel 1 joins
// multi-value artists with "; ", level 0 writes several data atoms,
// matching mutagen's list behavior.
func writeM4A(path string, meta Meta) error {
	if err := ensureIlst(path); err != nil {
		return err
	}
	file, err := mp4.Read(path)
	if err != nil {
		return err
	}
	list := file.Tag

	setTextAlways(list, mp4.KeyTitle, meta.Title)
	setTextAlways(list, mp4.KeyAlbum, meta.Album)
	setArtists(list, mp4.KeyArtist, meta.Artists, meta.CompatibilityLevel)
	setArtists(list, mp4.KeyAlbumArtist, meta.AlbumArtists, meta.CompatibilityLevel)
	setTextAlways(list, mp4.KeyComment, meta.Comment)

	if meta.Date != "" {
		list.SetDate(meta.Date)
	}
	if meta.TrackNumber > 0 {
		list.SetTrack(uint16(meta.TrackNumber), 0)
	}
	if meta.DiscNumber > 0 {
		list.SetDisc(uint16(meta.DiscNumber), 0)
	}
	if meta.Genre != "" {
		list.SetGenreText(meta.Genre)
	}
	if meta.Lyrics != "" {
		list.SetText("\xa9lyr", meta.Lyrics)
	}
	if len(meta.Cover) > 0 {
		list.Set(mp4.KeyCover, nil)
		list.AddCover(meta.Cover)
	}
	return file.WriteFile(path)
}

func setTextAlways(list *mp4.Ilst, key, value string) {
	list.Set(key, &mp4.DataAtom{TypeCode: mp4.DataTypeUTF8, Payload: []byte(value)})
}

func setArtists(list *mp4.Ilst, key string, names []string, compatibilityLevel int) {
	list.Set(key, nil)
	if len(names) == 0 {
		if compatibilityLevel == 1 {
			// Compatibility level 1 joins values into a string, and
			// an empty join is an empty string data atom.
			list.Set(key, &mp4.DataAtom{TypeCode: mp4.DataTypeUTF8, Payload: []byte{}})
		} else {
			// Mutagen writes an empty ilst item (no data atoms) when a
			// list value is empty; readers report an empty list.
			list.Items = append(list.Items, &mp4.Item{Key: key})
		}
		return
	}
	if compatibilityLevel == 1 {
		list.SetText(key, strings.Join(names, "; "))
		return
	}
	atoms := make([]*mp4.DataAtom, 0, len(names))
	for _, name := range names {
		atoms = append(atoms, &mp4.DataAtom{TypeCode: mp4.DataTypeUTF8, Payload: []byte(name)})
	}
	list.Items = append(list.Items, &mp4.Item{Key: key, Data: atoms})
}
