package cli

import (
	"context"
	"fmt"
	"io"
	"strconv"

	"github.com/llistochek/yandex-music-downloader/internal/ym"
)

const playlistBatchSize = 10

type trackSource struct {
	total *int
	each  func(ctx context.Context, yield func(*ym.Track) error) error
}

func newSource(ctx context.Context, client *ym.Client, opts *options, stdout io.Writer) (*trackSource, error) {
	switch opts.idKind {
	case "artist":
		return artistSource(ctx, client, opts, stdout)
	case "album":
		return albumSource(ctx, client, opts)
	case "track":
		return trackSourceFromTrack(ctx, client, opts)
	case "playlist":
		return playlistSource(ctx, client, opts)
	default:
		return nil, fmt.Errorf("invalid ID argument")
	}
}

func artistSource(ctx context.Context, client *ym.Client, opts *options, stdout io.Writer) (*trackSource, error) {
	artists, err := client.Artists(ctx, []string{opts.artistID})
	if err != nil {
		return nil, err
	}
	if len(artists) == 0 {
		return nil, fmt.Errorf("artist %s not found", opts.artistID)
	}
	var total *int
	if artists[0].Counts != nil {
		total = artists[0].Counts.Tracks
	}

	source := &trackSource{total: total}
	source.each = func(ctx context.Context, yield func(*ym.Track) error) error {
		page := 0
		for {
			info, err := client.ArtistDirectAlbums(ctx, opts.artistID, page)
			if err != nil {
				return err
			}
			if info == nil {
				break
			}
			for i := range info.Albums {
				album := &info.Albums[i]
				allowed, err := albumAllowed(album, opts, stdout)
				if err != nil {
					return err
				}
				if allowed {
					if err := yieldAlbumTracks(ctx, client, albumIDString(album), yield); err != nil {
						return err
					}
					continue
				}
				if album.TrackCount != nil && *album.TrackCount != 0 && total != nil {
					*total -= *album.TrackCount
				}
			}
			if info.Pager == nil {
				break
			}
			nextPage := info.Pager.Page + 1
			if info.Pager.PerPage*nextPage >= info.Pager.Total {
				break
			}
			page = nextPage
		}
		return nil
	}
	return source, nil
}

func albumIDString(album *ym.Album) string {
	if album == nil || album.ID == nil {
		return "None"
	}
	return album.ID.String()
}

func albumAllowed(album *ym.Album, opts *options, stdout io.Writer) (bool, error) {
	title := ym.StrOrNone(album.Title)
	if album.ID == nil || !album.Available {
		fmt.Fprintf(stdout, "Альбом \"%s\" не доступен для скачивания\n", title)
		return false, nil
	}
	if opts.onlyMusic && (album.MetaType == nil || *album.MetaType != "music") {
		fmt.Fprintf(stdout, "Альбом \"%s\" пропущен т.к. не является музыкальным\n", title)
		return false, nil
	}
	if opts.stickToArtist {
		artistID, err := strconv.Atoi(opts.artistID)
		if err != nil {
			return false, fmt.Errorf("invalid artist id %q", opts.artistID)
		}
		if len(album.Artists) == 0 || album.Artists[0].ID == nil {
			fmt.Fprintf(stdout, "Альбом \"%s\" пропущен из-за флага --stick-to-artist\n", title)
			return false, nil
		}
		albumArtistID, err := strconv.Atoi(album.Artists[0].ID.String())
		if err != nil || albumArtistID != artistID {
			fmt.Fprintf(stdout, "Альбом \"%s\" пропущен из-за флага --stick-to-artist\n", title)
			return false, nil
		}
	}
	return true, nil
}

func albumSource(ctx context.Context, client *ym.Client, opts *options) (*trackSource, error) {
	album, err := client.AlbumWithTracks(ctx, opts.albumID)
	if err != nil {
		return nil, err
	}
	var total *int
	if album != nil {
		total = album.TrackCount
	}
	return &trackSource{
		total: total,
		each: func(ctx context.Context, yield func(*ym.Track) error) error {
			return yieldAlbumTracks(ctx, client, opts.albumID, yield)
		},
	}, nil
}

func trackSourceFromTrack(ctx context.Context, client *ym.Client, opts *options) (*trackSource, error) {
	tracks, err := client.Tracks(ctx, []string{opts.trackID})
	if err != nil {
		return nil, err
	}
	total := 1
	return &trackSource{
		total: &total,
		each: func(ctx context.Context, yield func(*ym.Track) error) error {
			for i := range tracks {
				if err := yield(&tracks[i]); err != nil {
					return err
				}
			}
			return nil
		},
	}, nil
}

func playlistSource(ctx context.Context, client *ym.Client, opts *options) (*trackSource, error) {
	playlist, err := client.Playlist(ctx, opts.playlistID)
	if err != nil {
		return nil, err
	}
	if playlist == nil {
		return nil, fmt.Errorf("playlist %s not found", opts.playlistID)
	}
	return &trackSource{
		total: playlist.TrackCount,
		each: func(ctx context.Context, yield func(*ym.Track) error) error {
			if playlist.Owner == nil {
				return fmt.Errorf("playlist owner is missing")
			}
			full, err := client.UsersPlaylist(ctx, playlist.Owner.UID, playlist.Kind)
			if err != nil {
				return err
			}
			if full == nil {
				return fmt.Errorf("playlist %s not found", opts.playlistID)
			}
			ids := make([]string, 0, len(full.Tracks))
			for i := range full.Tracks {
				ids = append(ids, full.Tracks[i].ID.String())
			}
			for start := 0; start < len(ids); start += playlistBatchSize {
				end := start + playlistBatchSize
				if end > len(ids) {
					end = len(ids)
				}
				tracks, err := client.Tracks(ctx, ids[start:end])
				if err != nil {
					return err
				}
				for i := range tracks {
					if err := yield(&tracks[i]); err != nil {
						return err
					}
				}
			}
			return nil
		},
	}, nil
}

func yieldAlbumTracks(ctx context.Context, client *ym.Client, albumID string, yield func(*ym.Track) error) error {
	album, err := client.AlbumWithTracks(ctx, albumID)
	if err != nil {
		return err
	}
	if album == nil || len(album.Volumes) == 0 {
		return nil
	}
	for volumeIndex := range album.Volumes {
		volume := album.Volumes[volumeIndex]
		for trackIndex := range volume {
			if err := yield(&volume[trackIndex]); err != nil {
				return err
			}
		}
	}
	return nil
}
