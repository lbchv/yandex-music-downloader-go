package cli

import (
	"bytes"
	"testing"

	"github.com/llistochek/yandex-music-downloader/internal/pathpattern"
)

func TestParseArgsDefaults(t *testing.T) {
	var stdout, stderr bytes.Buffer
	opts, code, done := parseArgs([]string{"--token", "x", "--track-id", "1"}, &stdout, &stderr)
	if done || code != 0 {
		t.Fatalf("done=%v code=%d stderr=%s", done, code, stderr.String())
	}
	if opts.quality != 0 || opts.lyricsFormat != "none" || opts.coverResolution != 400 ||
		opts.compatibilityLevel != 1 || opts.timeout != 20 || opts.tries != 20 || opts.retryDelay != 5 ||
		opts.delay != 0 || opts.dir != "." || opts.pathPattern != pathpattern.DefaultPattern ||
		opts.skipExisting || opts.embedCover || opts.stickToArtist || opts.onlyMusic || opts.debug {
		t.Fatalf("unexpected defaults: %+v", opts)
	}
	if opts.idKind != "track" || opts.trackID != "1" {
		t.Fatalf("unexpected id: kind=%q id=%q", opts.idKind, opts.trackID)
	}
}

func TestParseArgsValuesAndNormalization(t *testing.T) {
	var stdout, stderr bytes.Buffer
	opts, code, done := parseArgs([]string{
		"--token", "x",
		"--artist-id", "7",
		"--quality", "2",
		"--skip-existing",
		"--lyrics-format", "lrc",
		"--embed-cover",
		"--cover-resolution", "original",
		"--delay", "3",
		"--stick-to-artist",
		"--only-music",
		"--compatibility-level", "0",
		"--timeout", "60",
		"--tries", "0",
		"--retry-delay", "0",
		"--debug",
		"--dir", "./music//",
		"--path-pattern", "./a//b/",
	}, &stdout, &stderr)
	if done || code != 0 {
		t.Fatalf("done=%v code=%d stderr=%s", done, code, stderr.String())
	}
	if opts.quality != 2 || !opts.skipExisting || opts.lyricsFormat != "lrc" || !opts.embedCover ||
		opts.coverResolution != -1 || opts.delay != 3 || !opts.stickToArtist || !opts.onlyMusic ||
		opts.compatibilityLevel != 0 || opts.timeout != 60 || opts.tries != 0 || opts.retryDelay != 0 ||
		!opts.debug {
		t.Fatalf("unexpected values: %+v", opts)
	}
	if opts.dir != "music" || opts.pathPattern != "a/b" {
		t.Fatalf("normalization: dir=%q pattern=%q", opts.dir, opts.pathPattern)
	}
	if opts.idKind != "artist" || opts.artistID != "7" {
		t.Fatalf("unexpected id: kind=%q id=%q", opts.idKind, opts.artistID)
	}
}

func TestParseArgsURLShortFlag(t *testing.T) {
	var stdout, stderr bytes.Buffer
	opts, code, done := parseArgs([]string{"--token", "x", "-u", "https://music.yandex.ru/artist/1"}, &stdout, &stderr)
	if done || code != 0 {
		t.Fatalf("done=%v code=%d stderr=%s", done, code, stderr.String())
	}
	if opts.idKind != "url" || opts.url != "https://music.yandex.ru/artist/1" {
		t.Fatalf("kind=%q url=%q", opts.idKind, opts.url)
	}
}

func TestParseArgsErrors(t *testing.T) {
	cases := [][]string{
		{"--quality", "3", "--token", "x", "--track-id", "1"},
		{"--quality", "abc", "--token", "x", "--track-id", "1"},
		{"--compatibility-level", "2", "--token", "x", "--track-id", "1"},
		{"--timeout", "0", "--token", "x", "--track-id", "1"},
		{"--tries", "-1", "--token", "x", "--track-id", "1"},
		{"--retry-delay", "-1", "--token", "x", "--track-id", "1"},
		{"--delay", "-1", "--token", "x", "--track-id", "1"},
		{"--cover-resolution", "99", "--token", "x", "--track-id", "1"},
		{"--lyrics-format", "bad", "--token", "x", "--track-id", "1"},
		{"--token", "x"},
		{"--track-id", "1"},
		{"--token", "x", "--artist-id", "1", "--album-id", "2"},
		{"--token", "x", "--track-id", "1", "positional"},
	}
	for _, args := range cases {
		var stdout, stderr bytes.Buffer
		_, code, done := parseArgs(args, &stdout, &stderr)
		if !done || code != 2 {
			t.Fatalf("args %v: done=%v code=%d stderr=%s", args, done, code, stderr.String())
		}
	}
}

func TestParseArgsHelp(t *testing.T) {
	var stdout, stderr bytes.Buffer
	_, code, done := parseArgs([]string{"--help"}, &stdout, &stderr)
	if !done || code != 0 {
		t.Fatalf("done=%v code=%d", done, code)
	}
	if !bytes.Contains(stdout.Bytes(), []byte("usage: yandex-music-downloader")) {
		t.Fatalf("help was not printed to stdout: %s", stdout.String())
	}
}

func TestParseArgsEmptyValuesCountAsProvided(t *testing.T) {
	var stdout, stderr bytes.Buffer
	opts, code, done := parseArgs([]string{"--token", "", "--artist-id", ""}, &stdout, &stderr)
	if done || code != 0 {
		t.Fatalf("done=%v code=%d stderr=%s", done, code, stderr.String())
	}
	if opts.idKind != "artist" || opts.artistID != "" || opts.token != "" {
		t.Fatalf("unexpected options: %+v", opts)
	}
}
