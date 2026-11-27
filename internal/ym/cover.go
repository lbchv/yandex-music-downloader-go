package ym

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"strings"
)

type MimeType string

const (
	MimeJPEG MimeType = "image/jpeg"
	MimePNG  MimeType = "image/png"
)

var magicBytes = []struct {
	mime  MimeType
	magic []byte
}{
	{MimeJPEG, []byte{0xFF, 0xD8, 0xFF}},
	{MimePNG, []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}},
}

func GuessMIME(data []byte) (MimeType, bool) {
	for _, item := range magicBytes {
		if bytes.HasPrefix(data, item.magic) {
			return item.mime, true
		}
	}
	return "", false
}

// CoverURL builds the cover URL: "orig" for -1, otherwise NxN.
func CoverURL(coverURI string, resolution int) string {
	size := "orig"
	if resolution != -1 {
		size = fmt.Sprintf("%dx%d", resolution, resolution)
	}
	return "https://" + strings.ReplaceAll(coverURI, "%%", size)
}

// DownloadCover downloads cover bytes without OAuth headers.
func (c *Client) DownloadCover(ctx context.Context, coverURI string, resolution int) ([]byte, error) {
	return c.doBytes(ctx, http.MethodGet, CoverURL(coverURI, resolution), nil, nil, false)
}
