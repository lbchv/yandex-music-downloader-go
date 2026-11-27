package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/llistochek/yandex-music-downloader/internal/pathpattern"
)

func parseArgs(args []string, stdout, stderr io.Writer) (*options, int, bool) {
	for _, arg := range args {
		if arg == "-h" || arg == "--help" {
			fmt.Fprint(stdout, usageText)
			return nil, 0, true
		}
	}

	quality := &checkedInt{value: 0, min: 0, max: 2, hasMax: true}
	lyrics := &lyricsFormatValue{value: "none"}
	coverResolution := &coverResolutionValue{value: 400}
	delay := &checkedInt{value: 0, min: 0}
	compatibility := &checkedInt{value: 1, min: 0, max: 1, hasMax: true}
	timeout := &checkedInt{value: 20, min: 1}
	tries := &checkedInt{value: 20, min: 0}
	retryDelay := &checkedInt{value: 5, min: 0}

	var (
		skipExisting  bool
		addLyrics     bool
		embedCover    bool
		stickToArtist bool
		onlyMusic     bool
		debug         bool
		artistID      string
		albumID       string
		trackID       string
		playlistID    string
		urlValue      string
		unsafePath    bool
		dir           string
		pattern       string
		token         string
	)

	set := flag.NewFlagSet(progName, flag.ContinueOnError)
	set.SetOutput(stderr)
	set.Usage = func() { fmt.Fprint(stderr, usageText) }

	set.Var(quality, "quality", "")
	set.BoolVar(&skipExisting, "skip-existing", false, "")
	set.Var(lyrics, "lyrics-format", "")
	set.BoolVar(&addLyrics, "add-lyrics", false, "")
	set.BoolVar(&embedCover, "embed-cover", false, "")
	set.Var(coverResolution, "cover-resolution", "")
	set.Var(delay, "delay", "")
	set.BoolVar(&stickToArtist, "stick-to-artist", false, "")
	set.BoolVar(&onlyMusic, "only-music", false, "")
	set.Var(compatibility, "compatibility-level", "")
	set.Var(timeout, "timeout", "")
	set.Var(tries, "tries", "")
	set.Var(retryDelay, "retry-delay", "")
	set.BoolVar(&debug, "debug", false, "")

	set.StringVar(&artistID, "artist-id", "", "")
	set.StringVar(&albumID, "album-id", "", "")
	set.StringVar(&trackID, "track-id", "", "")
	set.StringVar(&playlistID, "playlist-id", "", "")
	set.StringVar(&urlValue, "url", "", "")
	set.StringVar(&urlValue, "u", "", "")

	set.BoolVar(&unsafePath, "unsafe-path", false, "")
	set.StringVar(&dir, "dir", ".", "")
	set.StringVar(&pattern, "path-pattern", pathpattern.DefaultPattern, "")
	set.StringVar(&token, "token", "", "")

	if err := set.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(stdout, usageText)
			return nil, 0, true
		}
		return nil, 2, true
	}
	if set.NArg() > 0 {
		usageError(stderr, "unrecognized arguments: "+strings.Join(set.Args(), " "))
		return nil, 2, true
	}

	visited := map[string]bool{}
	set.Visit(func(f *flag.Flag) { visited[f.Name] = true })
	isSet := func(names ...string) bool {
		for _, name := range names {
			if visited[name] {
				return true
			}
		}
		return false
	}

	if !isSet("token") {
		usageError(stderr, "the following arguments are required: --token")
		return nil, 2, true
	}

	groups := []struct {
		label string
		kind  string
		names []string
	}{
		{"--artist-id", "artist", []string{"artist-id"}},
		{"--album-id", "album", []string{"album-id"}},
		{"--track-id", "track", []string{"track-id"}},
		{"--playlist-id", "playlist", []string{"playlist-id"}},
		{"-u/--url", "url", []string{"url", "u"}},
	}
	selected := make([]string, 0, 1)
	selectedKind := ""
	for _, group := range groups {
		if isSet(group.names...) {
			selected = append(selected, group.label)
			selectedKind = group.kind
		}
	}
	if len(selected) == 0 {
		usageError(stderr, "one of the arguments --artist-id --album-id --track-id --playlist-id -u/--url is required")
		return nil, 2, true
	}
	if len(selected) > 1 {
		usageError(stderr, fmt.Sprintf("argument %s: not allowed with argument %s", selected[1], selected[0]))
		return nil, 2, true
	}

	return &options{
		quality:            quality.value,
		skipExisting:       skipExisting,
		lyricsFormat:       lyrics.value,
		addLyrics:          addLyrics,
		embedCover:         embedCover,
		coverResolution:    coverResolution.value,
		delay:              delay.value,
		stickToArtist:      stickToArtist,
		onlyMusic:          onlyMusic,
		compatibilityLevel: compatibility.value,
		timeout:            timeout.value,
		tries:              tries.value,
		retryDelay:         retryDelay.value,
		debug:              debug,
		artistID:           artistID,
		albumID:            albumID,
		trackID:            trackID,
		playlistID:         playlistID,
		url:                urlValue,
		idKind:             selectedKind,
		unsafePath:         unsafePath,
		dir:                pathpattern.Normalize(dir),
		pathPattern:        pathpattern.Normalize(pattern),
		token:              token,
	}, 0, false
}
