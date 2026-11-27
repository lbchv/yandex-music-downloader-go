package ym

import (
	"context"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

type Container int

const (
	ContainerFLAC Container = iota
	ContainerMP3
	ContainerMP4
)

type Codec int

const (
	CodecFLAC Codec = iota
	CodecMP3
	CodecAAC
)

func (c Codec) String() string {
	switch c {
	case CodecFLAC:
		return "FLAC"
	case CodecMP3:
		return "MP3"
	case CodecAAC:
		return "AAC"
	default:
		return "UNKNOWN"
	}
}

type FileFormat struct {
	Container Container
	Codec     Codec
}

var fileFormats = map[string]FileFormat{
	"flac":       {Container: ContainerFLAC, Codec: CodecFLAC},
	"flac-mp4":   {Container: ContainerMP4, Codec: CodecFLAC},
	"mp3":        {Container: ContainerMP3, Codec: CodecMP3},
	"aac":        {Container: ContainerMP4, Codec: CodecAAC},
	"he-aac":     {Container: ContainerMP4, Codec: CodecAAC},
	"aac-mp4":    {Container: ContainerMP4, Codec: CodecAAC},
	"he-aac-mp4": {Container: ContainerMP4, Codec: CodecAAC},
}

type CustomDownloadInfo struct {
	Quality       string
	FileFormat    FileFormat
	URLs          []string
	DecryptionKey *string
	Bitrate       int
}

type fileInfoResult struct {
	DownloadInfo *DownloadInfo `json:"downloadInfo"`
}

// GetFileInfo calls /get-file-info with the Android HMAC signature.
func (c *Client) GetFileInfo(ctx context.Context, track *Track, quality string) (*CustomDownloadInfo, error) {
	timestamp := time.Now().Unix()
	query := url.Values{}
	query.Set("ts", strconv.FormatInt(timestamp, 10))
	query.Set("trackId", track.ID.String())
	query.Set("quality", quality)
	query.Set("codecs", Codecs)
	query.Set("transports", Transports)
	query.Set("sign", SignFileInfo(timestamp, track.ID.String(), quality))

	result, err := getResult[fileInfoResult](ctx, c, http.MethodGet, "/get-file-info", query, nil, true)
	if err != nil {
		return nil, err
	}
	if result == nil || result.DownloadInfo == nil {
		return nil, fmt.Errorf("download info is missing from the response")
	}

	info := result.DownloadInfo
	format, ok := fileFormats[info.Codec]
	if !ok {
		return nil, fmt.Errorf("unknown codec: %s", info.Codec)
	}
	return &CustomDownloadInfo{
		Quality:       info.Quality,
		FileFormat:    format,
		URLs:          info.URLs,
		DecryptionKey: info.Key,
		Bitrate:       info.Bitrate,
	}, nil
}

// DownloadTrack downloads one of the randomly selected URLs and
// decrypts the result when a key is present.
func (c *Client) DownloadTrack(ctx context.Context, info *CustomDownloadInfo) ([]byte, error) {
	if len(info.URLs) == 0 {
		return nil, fmt.Errorf("no download urls")
	}
	rawURL := info.URLs[rand.IntN(len(info.URLs))]
	data, err := c.doBytes(ctx, http.MethodGet, rawURL, nil, nil, false)
	if err != nil {
		return nil, err
	}
	if info.DecryptionKey != nil && *info.DecryptionKey != "" {
		return Decrypt(data, *info.DecryptionKey)
	}
	return data, nil
}
