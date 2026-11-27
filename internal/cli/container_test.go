package cli

import (
	"testing"

	"github.com/llistochek/yandex-music-downloader/internal/ym"
)

func TestAPIQualityMapping(t *testing.T) {
	tests := map[int]string{0: "lq", 1: "nq", 2: "lossless", 99: "nq"}
	for quality, want := range tests {
		if got := apiQuality(quality); got != want {
			t.Fatalf("apiQuality(%d) = %q, want %q", quality, got, want)
		}
	}
}

func TestContainerSuffix(t *testing.T) {
	tests := []struct {
		container ym.Container
		want      string
	}{
		{ym.ContainerMP3, ".mp3"},
		{ym.ContainerMP4, ".m4a"},
		{ym.ContainerFLAC, ".flac"},
	}
	for _, test := range tests {
		got, err := containerSuffix(test.container)
		if err != nil {
			t.Fatal(err)
		}
		if got != test.want {
			t.Fatalf("containerSuffix(%v) = %q, want %q", test.container, got, test.want)
		}
	}
}
