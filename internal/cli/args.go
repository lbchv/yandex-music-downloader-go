package cli

import (
	"fmt"
	"io"
	"strconv"
)

const progName = "yandex-music-downloader"

type options struct {
	quality            int
	skipExisting       bool
	lyricsFormat       string
	addLyrics          bool
	embedCover         bool
	coverResolution    int
	delay              int
	stickToArtist      bool
	onlyMusic          bool
	compatibilityLevel int
	timeout            int
	tries              int
	retryDelay         int
	debug              bool

	artistID   string
	albumID    string
	trackID    string
	playlistID string
	url        string
	idKind     string

	unsafePath  bool
	dir         string
	pathPattern string

	token string
}

type checkedInt struct {
	value  int
	min    int
	max    int
	hasMax bool
}

func (v *checkedInt) String() string { return strconv.Itoa(v.value) }

func (v *checkedInt) Set(text string) error {
	value, err := strconv.Atoi(text)
	if err != nil {
		return fmt.Errorf("invalid integer value: %q", text)
	}
	if value < v.min || (v.hasMax && value > v.max) {
		if v.hasMax {
			return fmt.Errorf("Значение должен быть >= %d и <= %d", v.min, v.max)
		}
		return fmt.Errorf("Значение должен быть >= %d", v.min)
	}
	v.value = value
	return nil
}

type coverResolutionValue struct {
	value int
}

func (v *coverResolutionValue) String() string { return strconv.Itoa(v.value) }

func (v *coverResolutionValue) Set(text string) error {
	if text == "original" {
		v.value = -1
		return nil
	}
	value, err := strconv.Atoi(text)
	if err != nil || value < 100 {
		return fmt.Errorf("Значение должен быть >= 100 или \"original\"")
	}
	v.value = value
	return nil
}

type lyricsFormatValue struct {
	value string
}

func (v *lyricsFormatValue) String() string { return v.value }

func (v *lyricsFormatValue) Set(text string) error {
	switch text {
	case "none", "text", "lrc":
		v.value = text
		return nil
	default:
		return fmt.Errorf("Допустимые значения: none,text,lrc")
	}
}

func usageError(w io.Writer, message string) {
	fmt.Fprint(w, usageText)
	fmt.Fprintf(w, "%s: error: %s\n", progName, message)
}
