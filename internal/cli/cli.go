package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/llistochek/yandex-music-downloader/internal/fsutil"
	"github.com/llistochek/yandex-music-downloader/internal/pathpattern"
	"github.com/llistochek/yandex-music-downloader/internal/ym"
)

// newClient is a package variable so tests can point the whole CLI at
// an httptest server.
var newClient = func(token string, opts ym.Options) *ym.Client {
	return ym.NewClient(token, opts)
}

// Run executes the CLI and returns the process exit code.
func Run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	opts, code, done := parseArgs(args, stdout, stderr)
	if done {
		return code
	}

	logger := ym.NewLogger(stderr, opts.debug)

	if opts.addLyrics {
		fmt.Fprintln(stdout, "Аргумент --add-lyrics устарел и будет удален в будущем. Используйте --lyrics-format")
		opts.lyricsFormat = "text"
	}

	if opts.idKind == "url" {
		parsed := parseMusicURL(opts.url)
		switch parsed.kind {
		case urlArtist:
			opts.artistID = parsed.id
			opts.idKind = "artist"
		case urlAlbum:
			opts.albumID = parsed.id
			opts.idKind = "album"
		case urlTrack:
			opts.trackID = parsed.id
			opts.idKind = "track"
		case urlPlaylist:
			opts.playlistID = parsed.id
			opts.idKind = "playlist"
		default:
			fmt.Fprintln(stdout, "Параметер url указан в неверном формате")
			return 1
		}
	}

	client := newClient(opts.token, ym.Options{
		Timeout:    time.Duration(opts.timeout) * time.Second,
		MaxTries:   opts.tries,
		RetryDelay: time.Duration(opts.retryDelay) * time.Second,
		Logger:     logger,
	})
	if err := client.Init(ctx); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}

	source, err := newSource(ctx, client, opts, stdout)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}

	counter := 0
	coversCache := map[string]*albumCover{}
	err = source.each(ctx, func(track *ym.Track) error {
		progress := ""
		if source.total != nil && *source.total != 0 {
			counter++
			progress = fmt.Sprintf("[%d/%d] ", counter, *source.total)
		}

		if !track.Available {
			fmt.Fprintf(stdout, "%sТрек %s - %s не доступен для скачивания\n",
				progress, ym.ArtistsString(track), ym.StrOrNone(track.Title))
			return nil
		}

		prepared := pathpattern.Prepare(opts.pathPattern, track, opts.unsafePath)
		basePath := pathpattern.JoinWithDir(opts.dir, prepared)

		if opts.skipExisting {
			for _, suffix := range []string{".mp3", ".flac", ".m4a"} {
				if fsutil.IsFile(basePath + suffix) {
					return nil
				}
			}
		}

		parent := pathpattern.Parent(basePath)
		if info, statErr := os.Stat(parent); statErr != nil || !info.IsDir() {
			if err := os.MkdirAll(parent, 0o777); err != nil {
				return err
			}
		}

		downloaded, err := toDownloadableTrack(ctx, client, track, opts.quality, basePath)
		if err != nil {
			return err
		}
		fmt.Fprintf(stdout, "%s%s Загружается %s\n", progress, formatInfo(downloaded.info), downloaded.path)
		if err := downloadTrack(ctx, client, downloaded, opts, coversCache); err != nil {
			return err
		}
		return sleepContext(ctx, time.Duration(opts.delay)*time.Second)
	})
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}
