package ym

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
)

const (
	// SignKey is the Android application signing key used by the API.
	SignKey = "p93jhgh689SBReK6ghtw62"
	// Codecs is the exact codecs query value for get-file-info.
	Codecs = "flac,flac-mp4,mp3,aac,he-aac,aac-mp4,he-aac-mp4"
	// Transports is the exact transports query value.
	Transports = "encraw"
)

// SignFileInfo reproduces ymd/api.py: the HMAC message is the
// concatenation of ts, trackId, quality, codecs and transports with
// every comma removed, and the trailing base64 character is dropped.
func SignFileInfo(ts int64, trackID, quality string) string {
	message := strconv.FormatInt(ts, 10) + trackID + quality + Codecs + Transports
	message = strings.ReplaceAll(message, ",", "")
	return sign(message, false)
}

// SignLyrics reproduces yandex_music.utils.sign_request: the track id
// is normalised to its numeric part, the message is id+timestamp and
// the base64 padding is kept.
func SignLyrics(trackID ID, ts int64) (string, error) {
	number, err := trackIDNumber(trackID)
	if err != nil {
		return "", err
	}
	return sign(strconv.FormatInt(number, 10)+strconv.FormatInt(ts, 10), true), nil
}

func trackIDNumber(trackID ID) (int64, error) {
	text := trackID.String()
	if idx := strings.IndexByte(text, ':'); idx >= 0 {
		text = text[:idx]
	}
	number, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid track id %q", trackID)
	}
	return number, nil
}

func sign(message string, keepPadding bool) string {
	mac := hmac.New(sha256.New, []byte(SignKey))
	_, _ = mac.Write([]byte(message))
	encoded := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	if !keepPadding && len(encoded) > 0 {
		encoded = encoded[:len(encoded)-1]
	}
	return encoded
}
