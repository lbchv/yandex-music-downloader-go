package cli

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/llistochek/yandex-music-downloader/internal/fsutil"
	"github.com/llistochek/yandex-music-downloader/internal/pathpattern"
	"github.com/llistochek/yandex-music-downloader/internal/tagger"
	"github.com/llistochek/yandex-music-downloader/internal/ym"
)

type albumCover struct {
	data []byte
	mime ym.MimeType
}

type downloadableTrack struct {
	info  *ym.CustomDownloadInfo
	path  string
	track *ym.Track
}

func apiQuality(quality int) string {
	switch quality {
	case 0:
		return "lq"
	case 1:
		return "nq"
	case 2:
		return "lossless"
	default:
		return "nq"
	}
}

func containerSuffix(container ym.Container) (string, error) {
	switch container {
	case ym.ContainerMP3:
		return ".mp3", nil
	case ym.ContainerMP4:
		return ".m4a", nil
	case ym.ContainerFLAC:
		return ".flac", nil
	default:
		return "", fmt.Errorf("unknown codec")
	}
}

func toDownloadableTrack(ctx context.Context, client *ym.Client, track *ym.Track, quality int, basePath string) (*downloadableTrack, error) {
	info, err := client.GetFileInfo(ctx, track, apiQuality(quality))
	if err != nil {
		return nil, err
	}
	suffix, err := containerSuffix(info.FileFormat.Container)
	if err != nil {
		return nil, err
	}
	return &downloadableTrack{
		info:  info,
		path:  basePath + suffix,
		track: track,
	}, nil
}

func formatInfo(info *ym.CustomDownloadInfo) string {
	result := "[" + info.FileFormat.Codec.String()
	if info.Bitrate > 0 {
		result += " " + strconv.Itoa(info.Bitrate) + "kbps"
	}
	return result + "]"
}

func replaceExtension(path, newExtension string) string {
	base := pathpattern.Base(path)
	idx := strings.LastIndexByte(base, '.')
	if idx > 0 && idx < len(base)-1 {
		return strings.TrimSuffix(path, base[idx:]) + newExtension
	}
	return path + newExtension
}
func downloadTrack(
	ctx context.Context,
	client *ym.Client,
	downloaded *downloadableTrack,
	opts *options,
	coversCache map[string]*albumCover,
) error {
	if opts.embedCover && coversCache == nil {
		return fmt.Errorf("covers cache isn't provided")
	}

	track := downloaded.track
	targetPath := downloaded.path

	var textLyrics string
	if opts.lyricsFormat != "none" && track.LyricsInfo != nil {
		if opts.lyricsFormat == "lrc" && track.LyricsInfo.HasAvailableSyncLyrics {
			lrcPath := replaceExtension(targetPath, ".lrc")
			if !fsutil.IsFile(lrcPath) {
				lyrics, err := client.Lyrics(ctx, track, "LRC")
				if err != nil {
					return err
				}
				if lyrics != nil {
					text, err := client.FetchLyrics(ctx, lyrics.DownloadURL)
					if err != nil {
						return err
					}
					if err := fsutil.WriteAtomic(lrcPath, []byte(text), nil); err != nil {
						return err
					}
				}
			}
		} else if track.LyricsInfo.HasAvailableTextLyrics {
			lyrics, err := client.Lyrics(ctx, track, "TEXT")
			if err != nil {
				return err
			}
			if lyrics != nil {
				textLyrics, err = client.FetchLyrics(ctx, lyrics.DownloadURL)
				if err != nil {
					return err
				}
			}
		}
	}

	var cover *albumCover
	if track.CoverURI != nil {
		data, err := client.DownloadCover(ctx, *track.CoverURI, opts.coverResolution)
		if err != nil {
			return err
		}
		mime, ok := ym.GuessMIME(data)
		if !ok {
			return fmt.Errorf("Unknown cover mime type")
		}
		current := &albumCover{data: data, mime: mime}
		if opts.embedCover {
			var album ym.Album
			if len(track.Albums) > 0 {
				album = track.Albums[0]
			}
			if album.ID != nil {
				key := album.ID.String()
				if cached, found := coversCache[key]; found {
					cover = cached
				} else {
					coversCache[key] = current
					cover = current
				}
			}
		} else {
			suffix := ""
			switch mime {
			case ym.MimeJPEG:
				suffix = ".jpg"
			case ym.MimePNG:
				suffix = ".png"
			default:
				return fmt.Errorf("Unknown mime type")
			}
			coverPath := pathpattern.JoinWithDir(pathpattern.Parent(targetPath), "cover"+suffix)
			if !fsutil.IsFile(coverPath) {
				if err := fsutil.WriteAtomic(coverPath, data, nil); err != nil {
					return err
				}
			}
		}
	}

	data, err := client.DownloadTrack(ctx, downloaded.info)
	if err != nil {
		return err
	}

	meta, err := buildMeta(track, textLyrics, cover, opts.compatibilityLevel)
	if err != nil {
		return err
	}
	return fsutil.WriteAtomic(targetPath, data, func(tmpPath string) error {
		return tagger.Write(tmpPath, downloaded.info.FileFormat.Container, meta)
	})
}

func buildMeta(track *ym.Track, lyrics string, cover *albumCover, compatibilityLevel int) (tagger.Meta, error) {
	var album ym.Album
	if len(track.Albums) > 0 {
		album = track.Albums[0]
	}

	meta := tagger.Meta{
		Title:              track.FullTitle(),
		Album:              album.FullTitle(),
		Artists:            ym.ArtistsNames(track.Artists),
		AlbumArtists:       ym.ArtistsNames(album.Artists),
		Lyrics:             lyrics,
		Comment:            trackURL(&album, track.ID),
		CompatibilityLevel: compatibilityLevel,
	}
	if album.Genre != nil {
		meta.Genre = *album.Genre
	}
	if album.TrackPosition != nil {
		if album.TrackPosition.Index != nil {
			meta.TrackNumber = *album.TrackPosition.Index
		}
		if album.TrackPosition.Volume != nil {
			meta.DiscNumber = *album.TrackPosition.Volume
		}
	}
	date, err := tagDate(&album)
	if err != nil {
		return tagger.Meta{}, err
	}
	meta.Date = date
	if cover != nil {
		meta.Cover = cover.data
		meta.CoverMIME = cover.mime
	}
	return meta, nil
}

func trackURL(album *ym.Album, trackID ym.ID) string {
	return "https://music.yandex.ru/album/" + albumIDString(album) + "/track/" + trackID.String()
}

func tagDate(album *ym.Album) (string, error) {
	if album == nil {
		return "", nil
	}
	date := ""
	if album.ReleaseDate != nil {
		parsed, err := parseReleaseDate(*album.ReleaseDate)
		if err != nil {
			return "", err
		}
		date = parsed.UTC().Format("2006-01-02 15:04:05")
	}
	if date == "" && album.Year != nil && *album.Year != 0 {
		date = strconv.Itoa(*album.Year)
	}
	return date, nil
}

func parseReleaseDate(text string) (time.Time, error) {
	layouts := []string{
		time.RFC3339Nano,
		"2006-01-02T15:04:05.999999999Z0700",
		"2006-01-02T15:04:05Z0700",
		"2006-01-02T15:04:05.999999999",
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05.999999999Z07:00",
		"2006-01-02 15:04:05Z07:00",
		"2006-01-02 15:04:05.999999999",
		"2006-01-02 15:04:05",
		"2006-01-02",
	}
	for _, layout := range layouts {
		if parsed, err := time.ParseInLocation(layout, text, time.Local); err == nil {
			return parsed, nil
		}
	}
	return time.Time{}, fmt.Errorf("invalid release date: %s", text)
}

func sleepContext(ctx context.Context, duration time.Duration) error {
	if duration <= 0 {
		return nil
	}
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
